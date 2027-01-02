package goheadless

import (
	"encoding/binary"

	fontengine "github.com/jilieryuyi/go-headless/font"
	"errors"
)

// FontVerticalMetrics is the browser-facing alias for the reusable vertical metrics type.
type FontVerticalMetrics = fontengine.VerticalMetrics

// VerticalMetrics reads the vertical font-wide metrics from vhea, maxp and vmtx.
func (f *FontContainer) VerticalMetrics() (FontVerticalMetrics, error) {
	var metrics FontVerticalMetrics
	fontMetrics, err := f.Metrics()
	if err != nil {
		return metrics, err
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
	glyphCount := fontMetrics.GlyphCount
	longMetrics := int(binary.BigEndian.Uint16(vhea[34:36]))
	if longMetrics == 0 || longMetrics > int(glyphCount) {
		return FontVerticalMetrics{}, errors.New("goheadless: invalid vertical metric count")
	}
	metrics.Ascent = int16(binary.BigEndian.Uint16(vhea[4:6]))
	metrics.Descent = int16(binary.BigEndian.Uint16(vhea[6:8]))
	metrics.LineGap = int16(binary.BigEndian.Uint16(vhea[8:10]))
	metrics.GlyphCount = glyphCount
	vmtx, ok := f.Table("vmtx")
	wantLength := 4*longMetrics + 2*(int(glyphCount)-longMetrics)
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
	fontMetrics, err := f.Metrics()
	if err != nil {
		return 0, err
	}
	if glyph >= fontMetrics.GlyphCount {
		return 0, errors.New("goheadless: invalid vertical origin glyph index")
	}
	// TrueType outlines carry their vertical-origin data in the glyph
	// bounding box and vmtx top side bearing. A VORG table is defined for
	// CFF outlines and must be ignored when glyf data is present.
	if _, hasGlyf := f.Table("glyf"); hasGlyf {
		_, topBearing, metricErr := f.GlyphVerticalMetrics(glyph)
		if metricErr != nil {
			return 0, metricErr
		}
		glyphData, glyphErr := f.glyphData(glyph)
		if glyphErr != nil {
			return 0, glyphErr
		}
		var yMax int64
		if len(glyphData) != 0 {
			if len(glyphData) < 10 {
				return 0, errors.New("goheadless: truncated glyph header for vertical origin")
			}
			yMin := int64(int16(binary.BigEndian.Uint16(glyphData[4:6])))
			yMax = int64(int16(binary.BigEndian.Uint16(glyphData[8:10])))
			if yMax < yMin {
				return 0, errors.New("goheadless: invalid glyph bounds for vertical origin")
			}
		}
		origin := yMax + int64(topBearing)
		if origin < -32768 || origin > 32767 {
			return 0, errors.New("goheadless: vertical origin exceeds design-unit range")
		}
		return int16(origin), nil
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
	origin := defaultOrigin
	for i := 0; i < count; i++ {
		record := table[8+4*i : 12+4*i]
		index := int(binary.BigEndian.Uint16(record[:2]))
		if index <= previous || index >= int(fontMetrics.GlyphCount) {
			return 0, errors.New("goheadless: invalid VORG glyph index order or range")
		}
		previous = index
		if index == int(glyph) {
			origin = int16(binary.BigEndian.Uint16(record[2:4]))
		}
	}
	return origin, nil
}
