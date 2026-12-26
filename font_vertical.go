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
	longMetrics := int(binary.BigEndian.Uint16(vhea[34:36]))
	if metrics.GlyphCount == 0 || longMetrics == 0 || longMetrics > int(metrics.GlyphCount) {
		return FontVerticalMetrics{}, errors.New("goheadless: invalid vertical metric count")
	}
	vmtx, ok := f.Table("vmtx")
	wantLength := 4*longMetrics + 2*(int(metrics.GlyphCount)-longMetrics)
	if !ok || len(vmtx) != wantLength {
		return FontVerticalMetrics{}, errors.New("goheadless: invalid vertical metrics")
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


// GlyphVerticalOriginY returns the VORG vertical origin for a glyph in design units.
func (f *FontContainer) GlyphVerticalOriginY(glyph uint16) (int16, error) {
	metrics, err := f.VerticalMetrics()
	if err != nil {
		return 0, err
	}
	if glyph >= metrics.GlyphCount {
		return 0, errors.New("goheadless: invalid vertical origin glyph index")
	}
	table, ok := f.Table("VORG")
	if !ok || len(table) < 8 {
		return 0, errors.New("goheadless: missing or truncated VORG table")
	}
	if binary.BigEndian.Uint16(table[0:2]) != 1 || binary.BigEndian.Uint16(table[2:4]) != 0 {
		return 0, errors.New("goheadless: unsupported VORG version")
	}
	defaultOrigin := int16(binary.BigEndian.Uint16(table[4:6]))
	count := int(binary.BigEndian.Uint16(table[6:8]))
	if len(table) != 8+4*count {
		return 0, errors.New("goheadless: invalid VORG record array length")
	}
	previous := -1
	for i := 0; i < count; i++ {
		record := table[8+4*i:]
		index := int(binary.BigEndian.Uint16(record[:2]))
		if index <= previous || index >= int(metrics.GlyphCount) {
			return 0, errors.New("goheadless: invalid VORG glyph index order or range")
		}
		previous = index
		if index == int(glyph) {
			return int16(binary.BigEndian.Uint16(record[2:4])), nil
		}
		if index > int(glyph) {
			break
		}
	}
	return defaultOrigin, nil
}
