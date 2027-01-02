package font

import (
	"encoding/binary"
	"errors"
)

// GlyphIndex maps a Unicode scalar to a glyph ID using a Unicode cmap table.
// Missing characters map to glyph zero. Formats 4, 10, 12, and 13 are supported.
// glyphCount is the maxp.numGlyphs value for the same font.
func GlyphIndex(cmap []byte, r rune, glyphCount uint16) (uint16, error) {
	if r < 0 || r > 0x10ffff || (r >= 0xd800 && r <= 0xdfff) {
		return 0, errors.New("font: invalid Unicode scalar")
	}
	if glyphCount == 0 {
		return 0, errors.New("font: invalid glyph count")
	}
	b := cmap
	if len(b) < 4 {
		return 0, errors.New("font: invalid cmap")
	}
	u16 := func(p []byte) uint16 { return binary.BigEndian.Uint16(p) }
	if u16(b[:2]) != 0 {
		return 0, errors.New("font: unsupported cmap version")
	}
	n := int(u16(b[2:4]))
	if n > (len(b)-4)/8 {
		return 0, errors.New("font: invalid cmap directory")
	}
	directoryEnd := uint64(4 + 8*n)
	var sub []byte
	var subOffset uint64
	offsets := make([]uint64, 0, n)
	best := 0
	var previousPlatform, previousEncoding uint16
	for i := 0; i < n; i++ {
		e := b[4+i*8:]
		platform, enc := u16(e), u16(e[2:])
		if i > 0 && (platform < previousPlatform || (platform == previousPlatform && enc <= previousEncoding)) {
			return 0, errors.New("font: invalid cmap encoding record order")
		}
		previousPlatform, previousEncoding = platform, enc
		off := uint64(binary.BigEndian.Uint32(e[4:]))
		offsets = append(offsets, off)
		if off < directoryEnd || off+2 > uint64(len(b)) {
			return 0, errors.New("font: invalid cmap offset")
		}
		s := b[int(off):]
		format := u16(s)
		// Only consider subtable formats permitted for this platform/encoding
		// pair. An incompatible higher-priority format must not mask a valid map.
		supported := false
		switch platform {
		case 0:
			switch enc {
			case 3:
				supported = format == 4
			case 4:
				supported = format == 10 || format == 12
			case 6:
				supported = format == 13
			}
		case 3:
			switch enc {
			case 1:
				supported = format == 4
			case 10:
				supported = format == 12
			}
		}
		if !supported {
			continue
		}
		score := 0
		if format == 4 {
			score = 1
		}
		if format == 10 {
			score = 2
		}
		if format == 13 {
			score = 3
		}
		if format == 12 {
			score = 4
		}
		if score > best {
			best = score
			sub = s
			subOffset = off
		}
	}
	if best == 0 {
		return 0, errors.New("font: no supported Unicode cmap")
	}
	subLimit := uint64(len(b)) - subOffset
	for _, off := range offsets {
		if off > subOffset && off-subOffset < subLimit {
			subLimit = off - subOffset
		}
	}
	var glyph uint32
	if best == 4 || best == 3 {
		format := u16(sub)
		if len(sub) < 16 {
			return 0, errors.New("font: invalid cmap full-repertoire subtable")
		}
		if u16(sub[2:]) != 0 {
			return 0, errors.New("font: invalid cmap full-repertoire reserved field")
		}
		if binary.BigEndian.Uint32(sub[8:]) != 0 {
			return 0, errors.New("font: invalid cmap full-repertoire language")
		}
		size := uint64(binary.BigEndian.Uint32(sub[4:]))
		groups := uint64(binary.BigEndian.Uint32(sub[12:]))
		if size < 16 || size > uint64(len(sub)) || size > subLimit || groups > (size-16)/12 || size != 16+12*groups {
			return 0, errors.New("font: invalid cmap full-repertoire groups")
		}
		var previousEnd uint32
		for i := uint64(0); i < groups; i++ {
			p := sub[16+i*12:]
			start, end, base := binary.BigEndian.Uint32(p), binary.BigEndian.Uint32(p[4:]), binary.BigEndian.Uint32(p[8:])
			if start > end || end > 0x10ffff || (start <= 0xdfff && end >= 0xd800) || (i > 0 && start <= previousEnd) {
				return 0, errors.New("font: invalid cmap full-repertoire range")
			}
			lastGlyph := uint64(base)
			if format == 12 {
				lastGlyph += uint64(end - start)
			}
			if lastGlyph >= uint64(glyphCount) {
				return 0, errors.New("font: invalid cmap full-repertoire glyph range")
			}
			previousEnd = end
			if uint32(r) >= start && uint32(r) <= end {
				if format == 12 {
					glyph = base + (uint32(r) - start)
				} else {
					glyph = base
				}
			}
		}
	} else if best == 2 {
		if len(sub) < 20 {
			return 0, errors.New("font: invalid cmap 10")
		}
		if u16(sub[2:]) != 0 {
			return 0, errors.New("font: invalid cmap 10 reserved field")
		}
		if binary.BigEndian.Uint32(sub[8:]) != 0 {
			return 0, errors.New("font: invalid cmap 10 language")
		}
		size := uint64(binary.BigEndian.Uint32(sub[4:]))
		start := binary.BigEndian.Uint32(sub[12:])
		count := uint64(binary.BigEndian.Uint32(sub[16:]))
		end := uint64(start) + count
		if size < 20 || size > uint64(len(sub)) || size > subLimit || count > (size-20)/2 || size != 20+2*count || end > 0x110000 {
			return 0, errors.New("font: invalid cmap 10 glyph array")
		}
		if count > 0 && start <= 0xdfff && end > 0xd800 {
			return 0, errors.New("font: invalid cmap 10 scalar range")
		}
		for i := uint64(0); i < count; i++ {
			mapped := uint32(u16(sub[20+2*i:]))
			if mapped >= uint32(glyphCount) {
				return 0, errors.New("font: invalid cmap 10 glyph range")
			}
			if uint64(uint32(r)) == uint64(start)+i {
				glyph = mapped
			}
		}
	} else {
		if len(sub) < 16 {
			return 0, errors.New("font: invalid cmap 4")
		}
		if u16(sub[4:]) != 0 {
			return 0, errors.New("font: invalid cmap 4 language")
		}
		size := int(u16(sub[2:]))
		seg2 := int(u16(sub[6:]))
		n := seg2 / 2
		if size > len(sub) || uint64(size) > subLimit || size < 16 || seg2%2 != 0 || n == 0 || 16+8*n > size || (size-(16+8*n))%2 != 0 {
			return 0, errors.New("font: invalid cmap 4 segments")
		}
		searchRange := int(u16(sub[8:]))
		entrySelector := int(u16(sub[10:]))
		rangeShift := int(u16(sub[12:]))
		searchPower := 1
		searchSelector := 0
		for searchPower*2 <= n {
			searchPower *= 2
			searchSelector++
		}
		if searchRange != 2*searchPower || entrySelector != searchSelector || rangeShift != 2*n-searchRange {
			return 0, errors.New("font: invalid cmap 4 search parameters")
		}
		sub = sub[:size]
		// The reservedPad separates endCode and startCode and must be zero.
		if u16(sub[14+2*n:]) != 0 {
			return 0, errors.New("font: invalid cmap 4 reserved pad")
		}
		endBase, startBase, deltaBase, rangeBase := 14, 16+2*n, 16+4*n, 16+6*n
		glyphArrayBase := 16 + 8*n
		var previousEnd uint16
		for i := 0; i < n; i++ {
			endCode := u16(sub[endBase+2*i:])
			startCode := u16(sub[startBase+2*i:])
			delta := u16(sub[deltaBase+2*i:])
			rangePos := rangeBase + 2*i
			rangeOffset := int(u16(sub[rangePos:]))
			if startCode > endCode || (startCode <= 0xdfff && endCode >= 0xd800) || (i > 0 && startCode <= previousEnd) {
				return 0, errors.New("font: invalid cmap 4 segment range")
			}
			if i == n-1 && (startCode != 0xffff || endCode != 0xffff || delta != 1 || rangeOffset != 0) {
				return 0, errors.New("font: invalid cmap 4 sentinel segment")
			}
			previousEnd = endCode
			if rangeOffset != 0 {
				if rangeOffset%2 != 0 {
					return 0, errors.New("font: invalid cmap 4 glyph offset")
				}
				first := rangePos + rangeOffset
				last := first + 2*(int(endCode)-int(startCode))
				if first < glyphArrayBase || last < first || last+2 > size {
					return 0, errors.New("font: invalid cmap 4 glyph array range")
				}
			}
			for code := uint32(startCode); code <= uint32(endCode); code++ {
				var mapped uint32
				if rangeOffset == 0 {
					mapped = uint32(uint16(code + uint32(delta)))
				} else {
					p := rangePos + rangeOffset + 2*(int(code)-int(startCode))
					raw := u16(sub[p:])
					if raw != 0 {
						mapped = uint32(uint16(uint32(raw) + uint32(delta)))
					}
				}
				if mapped >= uint32(glyphCount) {
					return 0, errors.New("font: invalid cmap 4 glyph range")
				}
				if code == uint32(r) {
					glyph = mapped
				}
			}
		}
	}
	if glyph >= uint32(glyphCount) {
		return 0, errors.New("font: invalid glyph index")
	}
	return uint16(glyph), nil
}

