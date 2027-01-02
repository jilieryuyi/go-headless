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
// Kerning returns the legacy horizontal kern format-0 adjustment in design units.
// Missing tables and pairs have zero adjustment. GPOS is not applied.
func (f *FontContainer) Kerning(left, right uint16) (int, error) {
	metrics, err := f.Metrics()
	if err != nil {
		return 0, err
	}
	kern, _ := f.Table("kern")
	adjustment, err := fontengine.Kerning(kern, left, right, metrics.GlyphCount)
	if err != nil {
		return 0, errors.New(strings.Replace(err.Error(), "font:", "goheadless:", 1))
	}
	return adjustment, nil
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
