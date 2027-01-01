package goheadless

import (
	"encoding/binary"
	"errors"
	"sort"
)

// FontMetrics contains unscaled font design units.
type FontMetrics struct {
	UnitsPerEm               uint16
	Ascent, Descent, LineGap int16
	GlyphCount               uint16
}

// Metrics reads the horizontal font-wide metrics from head, hhea and maxp.
func (f *FontContainer) Metrics() (FontMetrics, error) {
	var m FontMetrics
	head, ok := f.Table("head")
	if !ok || len(head) < 20 {
		return m, errors.New("goheadless: invalid head table")
	}
	hhea, ok := f.Table("hhea")
	if !ok || len(hhea) < 10 {
		return m, errors.New("goheadless: invalid hhea table")
	}
	maxp, ok := f.Table("maxp")
	if !ok || len(maxp) < 6 {
		return m, errors.New("goheadless: invalid maxp table")
	}
	m.UnitsPerEm = binary.BigEndian.Uint16(head[18:20])
	m.Ascent = int16(binary.BigEndian.Uint16(hhea[4:6]))
	m.Descent = int16(binary.BigEndian.Uint16(hhea[6:8]))
	m.LineGap = int16(binary.BigEndian.Uint16(hhea[8:10]))
	m.GlyphCount = binary.BigEndian.Uint16(maxp[4:6])
	if m.UnitsPerEm < 16 || m.UnitsPerEm > 16384 || m.GlyphCount == 0 {
		return FontMetrics{}, errors.New("goheadless: invalid font metrics")
	}
	return m, nil
}

// GlyphIndex maps a Unicode scalar to a glyph ID using a Unicode cmap.
// Missing characters map to glyph zero. Formats 4, 10, 12, and 13 are supported.
func (f *FontContainer) GlyphIndex(r rune) (uint16, error) {
	if r < 0 || r > 0x10ffff || (r >= 0xd800 && r <= 0xdfff) {
		return 0, errors.New("goheadless: invalid Unicode scalar")
	}
	m, err := f.Metrics()
	if err != nil {
		return 0, err
	}
	b, ok := f.Table("cmap")
	if !ok || len(b) < 4 {
		return 0, errors.New("goheadless: invalid cmap")
	}
	u16 := func(p []byte) uint16 { return binary.BigEndian.Uint16(p) }
	if u16(b[:2]) != 0 {
		return 0, errors.New("goheadless: unsupported cmap version")
	}
	n := int(u16(b[2:4]))
	if n > (len(b)-4)/8 {
		return 0, errors.New("goheadless: invalid cmap directory")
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
			return 0, errors.New("goheadless: invalid cmap encoding record order")
		}
		previousPlatform, previousEncoding = platform, enc
		off := uint64(binary.BigEndian.Uint32(e[4:]))
		offsets = append(offsets, off)
		if off < directoryEnd || off+2 > uint64(len(b)) {
			return 0, errors.New("goheadless: invalid cmap offset")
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
		return 0, errors.New("goheadless: no supported Unicode cmap")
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
			return 0, errors.New("goheadless: invalid cmap full-repertoire subtable")
		}
		if u16(sub[2:]) != 0 {
			return 0, errors.New("goheadless: invalid cmap full-repertoire reserved field")
		}
		if binary.BigEndian.Uint32(sub[8:]) != 0 {
			return 0, errors.New("goheadless: invalid cmap full-repertoire language")
		}
		size := uint64(binary.BigEndian.Uint32(sub[4:]))
		groups := uint64(binary.BigEndian.Uint32(sub[12:]))
		if size < 16 || size > uint64(len(sub)) || size > subLimit || groups > (size-16)/12 || size != 16+12*groups {
			return 0, errors.New("goheadless: invalid cmap full-repertoire groups")
		}
		var previousEnd uint32
		for i := uint64(0); i < groups; i++ {
			p := sub[16+i*12:]
			start, end, base := binary.BigEndian.Uint32(p), binary.BigEndian.Uint32(p[4:]), binary.BigEndian.Uint32(p[8:])
			if start > end || end > 0x10ffff || (start <= 0xdfff && end >= 0xd800) || (i > 0 && start <= previousEnd) {
				return 0, errors.New("goheadless: invalid cmap full-repertoire range")
			}
			lastGlyph := uint64(base)
			if format == 12 {
				lastGlyph += uint64(end - start)
			}
			if lastGlyph >= uint64(m.GlyphCount) {
				return 0, errors.New("goheadless: invalid cmap full-repertoire glyph range")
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
			return 0, errors.New("goheadless: invalid cmap 10")
		}
		if u16(sub[2:]) != 0 {
			return 0, errors.New("goheadless: invalid cmap 10 reserved field")
		}
		if binary.BigEndian.Uint32(sub[8:]) != 0 {
			return 0, errors.New("goheadless: invalid cmap 10 language")
		}
		size := uint64(binary.BigEndian.Uint32(sub[4:]))
		start := binary.BigEndian.Uint32(sub[12:])
		count := uint64(binary.BigEndian.Uint32(sub[16:]))
		end := uint64(start) + count
		if size < 20 || size > uint64(len(sub)) || size > subLimit || count > (size-20)/2 || size != 20+2*count || end > 0x110000 {
			return 0, errors.New("goheadless: invalid cmap 10 glyph array")
		}
		if count > 0 && start <= 0xdfff && end > 0xd800 {
			return 0, errors.New("goheadless: invalid cmap 10 scalar range")
		}
		for i := uint64(0); i < count; i++ {
			mapped := uint32(u16(sub[20+2*i:]))
			if mapped >= uint32(m.GlyphCount) {
				return 0, errors.New("goheadless: invalid cmap 10 glyph range")
			}
			if uint64(uint32(r)) == uint64(start)+i {
				glyph = mapped
			}
		}
	} else {
		if len(sub) < 16 {
			return 0, errors.New("goheadless: invalid cmap 4")
		}
		if u16(sub[4:]) != 0 {
			return 0, errors.New("goheadless: invalid cmap 4 language")
		}
		size := int(u16(sub[2:]))
		seg2 := int(u16(sub[6:]))
		n := seg2 / 2
		if size > len(sub) || uint64(size) > subLimit || size < 16 || seg2%2 != 0 || n == 0 || 16+8*n > size || (size-(16+8*n))%2 != 0 {
			return 0, errors.New("goheadless: invalid cmap 4 segments")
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
			return 0, errors.New("goheadless: invalid cmap 4 search parameters")
		}
		sub = sub[:size]
		// The reservedPad separates endCode and startCode and must be zero.
		if u16(sub[14+2*n:]) != 0 {
			return 0, errors.New("goheadless: invalid cmap 4 reserved pad")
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
				return 0, errors.New("goheadless: invalid cmap 4 segment range")
			}
			if i == n-1 && (startCode != 0xffff || endCode != 0xffff || delta != 1 || rangeOffset != 0) {
				return 0, errors.New("goheadless: invalid cmap 4 sentinel segment")
			}
			previousEnd = endCode
			if rangeOffset != 0 {
				if rangeOffset%2 != 0 {
					return 0, errors.New("goheadless: invalid cmap 4 glyph offset")
				}
				first := rangePos + rangeOffset
				last := first + 2*(int(endCode)-int(startCode))
				if first < glyphArrayBase || last < first || last+2 > size {
					return 0, errors.New("goheadless: invalid cmap 4 glyph array range")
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
				if mapped >= uint32(m.GlyphCount) {
					return 0, errors.New("goheadless: invalid cmap 4 glyph range")
				}
				if code == uint32(r) {
					glyph = mapped
				}
			}
		}
	}
	if glyph >= uint32(m.GlyphCount) {
		return 0, errors.New("goheadless: invalid glyph index")
	}
	return uint16(glyph), nil
}

// Kerning returns the legacy horizontal kern format-0 adjustment in design
// units. Missing tables and pairs have zero adjustment. GPOS is not applied.
func (f *FontContainer) Kerning(left, right uint16) (int, error) {
	m, err := f.Metrics()
	if err != nil {
		return 0, err
	}
	if left >= m.GlyphCount || right >= m.GlyphCount {
		return 0, errors.New("goheadless: invalid kerning glyph")
	}
	b, ok := f.Table("kern")
	if !ok {
		return 0, nil
	}
	bad := errors.New("goheadless: invalid kern table")
	if len(b) < 4 {
		return 0, bad
	}
	u := binary.BigEndian.Uint16
	if u(b) != 0 {
		return 0, errors.New("goheadless: unsupported kern version")
	}
	count := int(u(b[2:]))
	pos := 4
	result := 0
	for i := 0; i < count; i++ {
		if len(b)-pos < 6 {
			return 0, bad
		}
		length := int(u(b[pos+2:]))
		coverage := u(b[pos+4:])
		if length < 6 || length > len(b)-pos {
			return 0, bad
		}
		sub := b[pos : pos+length]
		pos += length
		// Only horizontal, non-cross-stream, non-minimum format 0.
		if coverage>>8 != 0 || coverage&1 == 0 || coverage&6 != 0 {
			continue
		}
		if len(sub) < 14 {
			return 0, bad
		}
		n := int(u(sub[6:]))
		if n > (len(sub)-14)/6 || 14+6*n != len(sub) {
			return 0, bad
		}
		// Format 0 search parameters describe the pair array's binary-search layout.
		searchPower, searchSelector := 0, 0
		if n > 0 {
			searchPower = 1
			for searchPower*2 <= n {
				searchPower *= 2
				searchSelector++
			}
		}
		if int(u(sub[8:])) != 6*searchPower || int(u(sub[10:])) != searchSelector || int(u(sub[12:])) != 6*n-6*searchPower {
			return 0, bad
		}
		var previousKey uint32
		for i := 0; i < n; i++ {
			p := sub[14+6*i:]
			pairKey := binary.BigEndian.Uint32(p)
			pairLeft, pairRight := uint16(pairKey>>16), uint16(pairKey)
			if (i > 0 && pairKey <= previousKey) || pairLeft >= m.GlyphCount || pairRight >= m.GlyphCount {
				return 0, bad
			}
			previousKey = pairKey
		}
		key := uint32(left)<<16 | uint32(right)
		lo, hi := 0, n
		for lo < hi {
			mid := (lo + hi) / 2
			p := sub[14+6*mid:]
			k := binary.BigEndian.Uint32(p)
			if k < key {
				lo = mid + 1
			} else {
				hi = mid
			}
		}
		if lo < n {
			p := sub[14+6*lo:]
			if binary.BigEndian.Uint32(p) == key {
				v := int(int16(u(p[4:])))
				if coverage&8 != 0 {
					result = v
				} else {
					result += v
				}
			}
		}
	}
	if pos != len(b) {
		return 0, bad
	}
	return result, nil
}

// GlyphIndexForVariation maps a Unicode variation sequence through cmap format 14.
// A default UVS uses the ordinary GlyphIndex mapping; a non-default UVS uses
// its explicit glyph mapping. Unsupported sequences map to glyph zero.
func (f *FontContainer) GlyphIndexForVariation(r, selector rune) (uint16, error) {
	if !(selector >= 0x180b && selector <= 0x180d || selector == 0x180f ||
		selector >= 0xfe00 && selector <= 0xfe0f || selector >= 0xe0100 && selector <= 0xe01ef) {
		return 0, errors.New("goheadless: invalid Unicode variation selector")
	}
	base, err := f.GlyphIndex(r)
	if err != nil {
		return 0, err
	}
	b, ok := f.Table("cmap")
	if !ok || len(b) < 4 {
		return 0, errors.New("goheadless: invalid cmap")
	}
	u16 := func(p []byte) uint16 { return binary.BigEndian.Uint16(p) }
	u24 := func(p []byte) uint32 { return uint32(p[0])<<16 | uint32(p[1])<<8 | uint32(p[2]) }
	if u16(b[:2]) != 0 {
		return 0, errors.New("goheadless: unsupported cmap version")
	}
	count := int(u16(b[2:4]))
	if count > (len(b)-4)/8 {
		return 0, errors.New("goheadless: invalid cmap directory")
	}
	directoryEnd := 4 + count*8
	var sub []byte
	var subOffset uint64
	offsets := make([]uint64, 0, count)
	var previousPlatform, previousEncoding uint16
	for i := 0; i < count; i++ {
		record := b[4+i*8 : 4+(i+1)*8]
		platform, encoding := u16(record), u16(record[2:])
		if i > 0 && (platform < previousPlatform || (platform == previousPlatform && encoding <= previousEncoding)) {
			return 0, errors.New("goheadless: invalid cmap encoding record order")
		}
		previousPlatform, previousEncoding = platform, encoding
		offset := uint64(binary.BigEndian.Uint32(record[4:]))
		offsets = append(offsets, offset)
		if offset < uint64(directoryEnd) || offset+2 > uint64(len(b)) {
			return 0, errors.New("goheadless: invalid cmap offset")
		}
		if platform == 0 && encoding == 5 && u16(b[int(offset):]) == 14 {
			if sub != nil {
				return 0, errors.New("goheadless: duplicate cmap format 14")
			}
			sub = b[int(offset):]
			subOffset = offset
		}
	}
	if sub == nil {
		return 0, nil
	}
	if len(sub) < 10 {
		return 0, errors.New("goheadless: invalid cmap 14")
	}
	subLimit := uint64(len(b)) - subOffset
	for _, offset := range offsets {
		if offset > subOffset && offset-subOffset < subLimit {
			subLimit = offset - subOffset
		}
	}
	length := uint64(binary.BigEndian.Uint32(sub[2:6]))
	records := uint64(binary.BigEndian.Uint32(sub[6:10]))
	if length < 10 || length > uint64(len(sub)) || length > subLimit || records > (length-10)/11 || length < 10+11*records {
		return 0, errors.New("goheadless: invalid cmap 14 records")
	}
	sub = sub[:int(length)]
	metrics, err := f.Metrics()
	if err != nil {
		return 0, err
	}
	// UVS payloads are separate offset-addressed tables. Bound each payload
	// by the next payload offset so a malformed count cannot consume a
	// neighboring table as if it were part of the current one.
	recordsEnd := uint64(10) + 11*records
	dataOffsets := make([]uint64, 0, 2*records)
	// Format 14 offsets identify payloads, not unique ownership slots. Multiple
	// selector records may share an identical default or non-default table.
	// Sharing an offset across the two different payload formats is ambiguous
	// and remains invalid.
	seenDataOffsets := make(map[uint64]bool, 2*records)
	for i := uint64(0); i < records; i++ {
		record := sub[10+i*11 : 10+(i+1)*11]
		for kind, rawOffset := range []uint32{
			binary.BigEndian.Uint32(record[3:7]),
			binary.BigEndian.Uint32(record[7:11]),
		} {
			offset := uint64(rawOffset)
			if offset == 0 {
				continue
			}
			if offset < recordsEnd || offset+4 > length {
				return 0, errors.New("goheadless: invalid cmap 14 UVS data offset")
			}
			isNonDefault := kind == 1
			if previousKind, exists := seenDataOffsets[offset]; exists {
				if previousKind != isNonDefault {
					return 0, errors.New("goheadless: conflicting cmap 14 UVS payload types at shared offset")
				}
				continue
			}
			seenDataOffsets[offset] = isNonDefault
			dataOffsets = append(dataOffsets, offset)
		}
	}
	sort.Slice(dataOffsets, func(i, j int) bool {
		return dataOffsets[i] < dataOffsets[j]
	})
	uvsData := func(offset uint64) []byte {
		next := sort.Search(len(dataOffsets), func(i int) bool {
			return dataOffsets[i] > offset
		})
		limit := length
		if next < len(dataOffsets) {
			limit = dataOffsets[next]
		}
		return sub[int(offset):int(limit)]
	}

	var previousSelector uint32
	var result uint16
	foundSelector, foundMapping := false, false
	for i := uint64(0); i < records; i++ {
		record := sub[10+i*11 : 10+(i+1)*11]
		currentSelector := u24(record)
		defaultOffset := uint64(binary.BigEndian.Uint32(record[3:7]))
		nonDefaultOffset := uint64(binary.BigEndian.Uint32(record[7:11]))
		validSelector := currentSelector >= 0xfe00 && currentSelector <= 0xfe0f || currentSelector >= 0xe0100 && currentSelector <= 0xe01ef
		if !validSelector || (i > 0 && currentSelector <= previousSelector) {
			return 0, errors.New("goheadless: invalid cmap 14 selector order")
		}
		previousSelector = currentSelector
		isRequested := currentSelector == uint32(selector)
		if isRequested {
			foundSelector = true
		}
		var defaultRanges [][2]uint32
		if defaultOffset != 0 {
			p := uvsData(defaultOffset)
			if len(p) < 4 {
				return 0, errors.New("goheadless: truncated cmap 14 default UVS data")
			}
			n := uint64(binary.BigEndian.Uint32(p))
			if n > (uint64(len(p))-4)/4 {
				return 0, errors.New("goheadless: invalid cmap 14 default UVS ranges")
			}
			var previousEnd uint32
			for j := uint64(0); j < n; j++ {
				entry := p[4+j*4 : 8+j*4]
				start := u24(entry)
				end := start + uint32(entry[3])
				if end > 0x10ffff || (start <= 0xdfff && end >= 0xd800) || (j > 0 && start <= previousEnd) {
					return 0, errors.New("goheadless: invalid cmap 14 default UVS range")
				}
				previousEnd = end
				defaultRanges = append(defaultRanges, [2]uint32{start, end})
				if isRequested && uint32(r) >= start && uint32(r) <= end {
					foundMapping = true
					result = base
				}
			}
		}
		if nonDefaultOffset != 0 {
			p := uvsData(nonDefaultOffset)
			if len(p) < 4 {
				return 0, errors.New("goheadless: truncated cmap 14 non-default UVS data")
			}
			n := uint64(binary.BigEndian.Uint32(p))
			if n > (uint64(len(p))-4)/5 {
				return 0, errors.New("goheadless: invalid cmap 14 non-default UVS mappings")
			}
			var previousScalar uint32
			defaultRangeIndex := 0
			for j := uint64(0); j < n; j++ {
				entry := p[4+j*5 : 9+j*5]
				scalar, glyph := u24(entry), u16(entry[3:])
				if scalar > 0x10ffff || (scalar >= 0xd800 && scalar <= 0xdfff) || (j > 0 && scalar <= previousScalar) || glyph >= metrics.GlyphCount {
					return 0, errors.New("goheadless: invalid cmap 14 non-default UVS mapping")
				}
				for defaultRangeIndex < len(defaultRanges) && defaultRanges[defaultRangeIndex][1] < scalar {
					defaultRangeIndex++
				}
				if defaultRangeIndex < len(defaultRanges) {
					r := defaultRanges[defaultRangeIndex]
					if scalar >= r[0] && scalar <= r[1] {
						return 0, errors.New("goheadless: overlapping cmap 14 default and non-default UVS mappings")
					}
				}
				previousScalar = scalar
				if isRequested && scalar == uint32(r) {
					foundMapping = true
					result = glyph
				}
			}
		}
	}
	if foundSelector && foundMapping {
		return result, nil
	}
	return 0, nil
}
