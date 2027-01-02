package font

import (
	"encoding/binary"
	"errors"
)

// ParseVerticalOrigin reads the OpenType VORG table's default and per-glyph
// vertical origins. The glyph records must be strictly increasing and within
// the supplied glyph domain.
func ParseVerticalOrigin(table []byte, glyph, glyphCount uint16) (int16, error) {
	if glyphCount == 0 || glyph >= glyphCount {
		return 0, errors.New("font: invalid vertical origin glyph index")
	}
	if len(table) < 8 {
		return 0, errors.New("font: missing or truncated VORG table")
	}
	if binary.BigEndian.Uint16(table[0:2]) != 1 || binary.BigEndian.Uint16(table[2:4]) != 0 {
		return 0, errors.New("font: unsupported VORG version")
	}
	defaultOrigin := int16(binary.BigEndian.Uint16(table[4:6]))
	count := int(binary.BigEndian.Uint16(table[6:8]))
	if len(table) != 8+4*count {
		return 0, errors.New("font: invalid VORG record array length")
	}
	previous := -1
	origin := defaultOrigin
	for i := 0; i < count; i++ {
		record := table[8+4*i : 12+4*i]
		index := int(binary.BigEndian.Uint16(record[:2]))
		if index <= previous || index >= int(glyphCount) {
			return 0, errors.New("font: invalid VORG glyph index order or range")
		}
		previous = index
		if index == int(glyph) {
			origin = int16(binary.BigEndian.Uint16(record[2:4]))
		}
	}
	return origin, nil
}
