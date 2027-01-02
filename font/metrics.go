package font

import (
	"encoding/binary"
	"errors"
)

// Metrics contains unscaled horizontal font-wide metrics in design units.
type Metrics struct {
	UnitsPerEm               uint16
	Ascent, Descent, LineGap int16
	GlyphCount               uint16
}

// VerticalMetrics contains unscaled vertical font-wide metrics in design units.
type VerticalMetrics struct {
	Ascent, Descent, LineGap int16
	GlyphCount               uint16
}

// ParseMetrics reads and validates the head, hhea, and maxp tables.
func ParseMetrics(head, hhea, maxp []byte) (Metrics, error) {
	var result Metrics
	if len(head) < 20 {
		return result, errors.New("font: invalid head table")
	}
	if len(hhea) < 10 {
		return result, errors.New("font: invalid hhea table")
	}
	if len(maxp) < 6 {
		return result, errors.New("font: invalid maxp table")
	}
	result.UnitsPerEm = binary.BigEndian.Uint16(head[18:20])
	result.Ascent = int16(binary.BigEndian.Uint16(hhea[4:6]))
	result.Descent = int16(binary.BigEndian.Uint16(hhea[6:8]))
	result.LineGap = int16(binary.BigEndian.Uint16(hhea[8:10]))
	result.GlyphCount = binary.BigEndian.Uint16(maxp[4:6])
	if result.UnitsPerEm < 16 || result.UnitsPerEm > 16384 || result.GlyphCount == 0 {
		return Metrics{}, errors.New("font: invalid font metrics")
	}
	return result, nil
}

// ParseVerticalMetrics reads and validates the vhea and vmtx tables.
func ParseVerticalMetrics(vhea, vmtx []byte, glyphCount uint16) (VerticalMetrics, error) {
	var result VerticalMetrics
	if len(vhea) != 36 {
		return result, errors.New("font: invalid vertical header")
	}
	for _, value := range vhea[24:34] {
		if value != 0 {
			return VerticalMetrics{}, errors.New("font: invalid vertical header reserved fields")
		}
	}
	longMetrics := int(binary.BigEndian.Uint16(vhea[34:36]))
	if glyphCount == 0 || longMetrics == 0 || longMetrics > int(glyphCount) {
		return VerticalMetrics{}, errors.New("font: invalid vertical metric count")
	}
	if len(vmtx) != 4*longMetrics+2*(int(glyphCount)-longMetrics) {
		return VerticalMetrics{}, errors.New("font: invalid vertical metrics")
	}
	result.Ascent = int16(binary.BigEndian.Uint16(vhea[4:6]))
	result.Descent = int16(binary.BigEndian.Uint16(vhea[6:8]))
	result.LineGap = int16(binary.BigEndian.Uint16(vhea[8:10]))
	result.GlyphCount = glyphCount
	return result, nil
}
