package goheadless

import (
	"encoding/binary"
	"errors"
)

// FontVerticalMetrics contains unscaled vertical font-wide metrics.
type FontVerticalMetrics struct {
	Ascent, Descent, LineGap int16
	GlyphCount uint16
}

// VerticalMetrics reads the vertical font-wide metrics from vhea and maxp.
func (f *FontContainer) VerticalMetrics() (FontVerticalMetrics, error) {
	var metrics FontVerticalMetrics
	head, ok := f.Table("head")
	if !ok || len(head) < 20 {
		return metrics, errors.New("goheadless: invalid head table")
	}
	vhea, ok := f.Table("vhea")
	if !ok || len(vhea) != 36 {
		return metrics, errors.New("goheadless: invalid vertical header")
	}
	for _, value := range vhea[24:34] {
		if value != 0 {
			return metrics, errors.New("goheadless: invalid vertical header reserved fields")
		}
	}
	maxp, ok := f.Table("maxp")
	if !ok || len(maxp) < 6 {
		return metrics, errors.New("goheadless: invalid maxp table")
	}
	metrics.Ascent = int16(binary.BigEndian.Uint16(vhea[4:6]))
	metrics.Descent = int16(binary.BigEndian.Uint16(vhea[6:8]))
	metrics.LineGap = int16(binary.BigEndian.Uint16(vhea[8:10]))
	metrics.GlyphCount = binary.BigEndian.Uint16(maxp[4:6])
	if metrics.GlyphCount == 0 {
		return FontVerticalMetrics{}, errors.New("goheadless: invalid vertical glyph count")
	}
	return metrics, nil
}

// GlyphVerticalMetrics returns advance height and top side bearing in design units.
func (f *FontContainer) GlyphVerticalMetrics(glyph uint16) (uint16, int16, error) {
	metrics, err := f.VerticalMetrics()
	if err != nil {
		return 0, 0, err
	}
	if glyph >= metrics.GlyphCount {
		return 0, 0, errors.New("goheadless: invalid vertical metric glyph index")
	}
	vhea, _ := f.Table("vhea")
	longMetrics := int(binary.BigEndian.Uint16(vhea[34:36]))
	if longMetrics == 0 || longMetrics > int(metrics.GlyphCount) {
		return 0, 0, errors.New("goheadless: invalid vertical metric count")
	}
	vmtx, ok := f.Table("vmtx")
	if !ok || len(vmtx) != 4*longMetrics+2*(int(metrics.GlyphCount)-longMetrics) {
		return 0, 0, errors.New("goheadless: invalid vertical metrics")
	}
	index := int(glyph)
	if index < longMetrics {
		return binary.BigEndian.Uint16(vmtx[4*index:]), int16(binary.BigEndian.Uint16(vmtx[4*index+2:])), nil
	}
	return binary.BigEndian.Uint16(vmtx[4*(longMetrics-1):]),
		int16(binary.BigEndian.Uint16(vmtx[4*longMetrics+2*(index-longMetrics):])), nil
}
