package font

import (
	"encoding/binary"
	"errors"
)

// GlyphHorizontalMetrics reads one glyph's advance width and left side
// bearing from validated hhea/hmtx table payloads. Composite USE_MY_METRICS
// resolution is intentionally left to the outline-aware caller.
func GlyphHorizontalMetrics(hhea, hmtx []byte, glyph, glyphCount uint16) (uint16, int16, error) {
	if glyphCount == 0 || glyph >= glyphCount {
		return 0, 0, errors.New("font: invalid glyph index")
	}
	if len(hhea) != 36 {
		return 0, 0, errors.New("font: invalid horizontal header")
	}
	for _, value := range hhea[24:34] {
		if value != 0 {
			return 0, 0, errors.New("font: invalid horizontal header reserved fields")
		}
	}
	longMetrics := int(binary.BigEndian.Uint16(hhea[34:36]))
	if longMetrics == 0 || longMetrics > int(glyphCount) {
		return 0, 0, errors.New("font: invalid horizontal metric count")
	}
	if len(hmtx) != 4*longMetrics+2*(int(glyphCount)-longMetrics) {
		return 0, 0, errors.New("font: invalid horizontal metrics")
	}
	index := int(glyph)
	if index < longMetrics {
		return binary.BigEndian.Uint16(hmtx[4*index:]), int16(binary.BigEndian.Uint16(hmtx[4*index+2:])), nil
	}
	return binary.BigEndian.Uint16(hmtx[4*(longMetrics-1):]),
		int16(binary.BigEndian.Uint16(hmtx[4*longMetrics+2*(index-longMetrics):])), nil
}
