package goheadless

import (
	"encoding/binary"

	fontengine "github.com/jilieryuyi/go-headless/font"
	"errors"
	"sort"
	"strings"
)

// FontMetrics is the browser-facing alias for the reusable font metrics type.
type FontMetrics = fontengine.Metrics

// Metrics reads the horizontal font-wide metrics from head, hhea and maxp.
func (f *FontContainer) Metrics() (FontMetrics, error) {
	head, hasHead := f.Table("head")
	hhea, hasHhea := f.Table("hhea")
	maxp, hasMaxp := f.Table("maxp")
	if !hasHead {
		return FontMetrics{}, errors.New("goheadless: invalid head table")
	}
	if !hasHhea {
		return FontMetrics{}, errors.New("goheadless: invalid hhea table")
	}
	if !hasMaxp {
		return FontMetrics{}, errors.New("goheadless: invalid maxp table")
	}
	metrics, err := fontengine.ParseMetrics(head, hhea, maxp)
	if err != nil {
		return FontMetrics{}, errors.New(strings.Replace(err.Error(), "font:", "goheadless:", 1))
	}
	return metrics, nil
}

// GlyphIndex maps a Unicode scalar to a glyph ID using this font's Unicode cmap.
// Missing characters map to glyph zero. Formats 4, 10, 12, and 13 are supported.
func (f *FontContainer) GlyphIndex(r rune) (uint16, error) {
	metrics, err := f.Metrics()
	if err != nil {
		return 0, err
	}
	cmap, ok := f.Table("cmap")
	if !ok {
		return 0, errors.New("goheadless: invalid cmap")
	}
	glyph, err := fontengine.GlyphIndex(cmap, r, metrics.GlyphCount)
	if err != nil {
		return 0, errors.New(strings.Replace(err.Error(), "font:", "goheadless:", 1))
	}
	return glyph, nil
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
// GlyphIndexForVariation maps a Unicode variation sequence through cmap format 14.
func (f *FontContainer) GlyphIndexForVariation(r, selector rune) (uint16, error) {
	metrics, err := f.Metrics()
	if err != nil {
		return 0, err
	}
	cmap, ok := f.Table("cmap")
	if !ok {
		return 0, errors.New("goheadless: invalid cmap")
	}
	glyph, err := fontengine.GlyphIndexForVariation(cmap, r, selector, metrics.GlyphCount)
	if err != nil {
		return 0, errors.New(strings.Replace(err.Error(), "font:", "goheadless:", 1))
	}
	return glyph, nil
}
