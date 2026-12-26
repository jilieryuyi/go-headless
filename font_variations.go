package goheadless

import (
	"encoding/binary"
	"fmt"
	"math"
)

const (
	fvarHeaderSize = 16
	fvarAxisSize   = 20
	maxFvarAxes    = 64
)

// FontVariationAxis describes one axis from the OpenType fvar table.
// Coordinates use the font's design-space units (for example, weight 400).
type FontVariationAxis struct {
	Tag          string
	MinValue     float64
	DefaultValue float64
	MaxValue     float64
	Flags        uint16
	NameID       uint16
}

// VariationAxes parses and returns the fvar axis records.
// A font without fvar is a static font and returns an empty, non-nil slice.
func (f *FontContainer) VariationAxes() ([]FontVariationAxis, error) {
	if f == nil {
		return nil, fmt.Errorf("goheadless: nil font")
	}
	table, ok := f.Table("fvar")
	if !ok {
		return []FontVariationAxis{}, nil
	}
	if len(table) < fvarHeaderSize {
		return nil, fmt.Errorf("goheadless: truncated fvar header")
	}
	major := binary.BigEndian.Uint16(table[0:2])
	minor := binary.BigEndian.Uint16(table[2:4])
	if major != 1 || minor != 0 {
		return nil, fmt.Errorf("goheadless: unsupported fvar version %d.%d", major, minor)
	}
	axesOffset := int(binary.BigEndian.Uint16(table[4:6]))
	reserved := binary.BigEndian.Uint16(table[6:8])
	axisCount := int(binary.BigEndian.Uint16(table[8:10]))
	axisSize := int(binary.BigEndian.Uint16(table[10:12]))
	instanceCount := int(binary.BigEndian.Uint16(table[12:14]))
	instanceSize := int(binary.BigEndian.Uint16(table[14:16]))
	if reserved != 2 {
		return nil, fmt.Errorf("goheadless: invalid fvar reserved field")
	}
	if axisCount == 0 || axisCount > maxFvarAxes {
		return nil, fmt.Errorf("goheadless: invalid fvar axis count %d", axisCount)
	}
	if axisSize != fvarAxisSize {
		return nil, fmt.Errorf("goheadless: invalid fvar axis record size %d", axisSize)
	}
	if axesOffset < fvarHeaderSize || axesOffset > len(table) {
		return nil, fmt.Errorf("goheadless: invalid fvar axes offset")
	}
	axesEnd := axesOffset + axisCount*axisSize
	if axesEnd < axesOffset || axesEnd > len(table) {
		return nil, fmt.Errorf("goheadless: truncated fvar axis records")
	}
	if instanceCount > 0 {
		minimumInstanceSize := 4 + axisCount*4
		if instanceSize != minimumInstanceSize && instanceSize != minimumInstanceSize+2 {
			return nil, fmt.Errorf("goheadless: invalid fvar instance record size %d", instanceSize)
		}
		if instanceCount > (len(table)-axesEnd)/instanceSize {
			return nil, fmt.Errorf("goheadless: truncated fvar instance records")
		}
	} else if instanceSize != 0 {
		return nil, fmt.Errorf("goheadless: nonzero fvar instance size without instances")
	}

	axes := make([]FontVariationAxis, axisCount)
	seen := make(map[string]struct{}, axisCount)
	for i := 0; i < axisCount; i++ {
		record := table[axesOffset+i*axisSize : axesOffset+(i+1)*axisSize]
		tag := string(record[:4])
		for _, b := range record[:4] {
			if b < 0x20 || b > 0x7e {
				return nil, fmt.Errorf("goheadless: invalid fvar axis tag %q", tag)
			}
		}
		if _, exists := seen[tag]; exists {
			return nil, fmt.Errorf("goheadless: duplicate fvar axis tag %q", tag)
		}
		seen[tag] = struct{}{}
		flags := binary.BigEndian.Uint16(record[16:18])
		if flags&^uint16(1) != 0 {
			return nil, fmt.Errorf("goheadless: invalid flags for fvar axis %q", tag)
		}
		axis := FontVariationAxis{
			Tag:          tag,
			MinValue:     float64(int32(binary.BigEndian.Uint32(record[4:8]))) / 65536,
			DefaultValue: float64(int32(binary.BigEndian.Uint32(record[8:12]))) / 65536,
			MaxValue:     float64(int32(binary.BigEndian.Uint32(record[12:16]))) / 65536,
			Flags:        flags,
			NameID:       binary.BigEndian.Uint16(record[18:20]),
		}
		if axis.MinValue > axis.DefaultValue || axis.DefaultValue > axis.MaxValue {
			return nil, fmt.Errorf("goheadless: invalid min/default/max range for fvar axis %q", tag)
		}
		axes[i] = axis
	}

	// Validate every named instance coordinate while parsing the directory.
	// This prevents a malformed instance from being silently retained.
	for i := 0; i < instanceCount; i++ {
		recordStart := axesEnd + i*instanceSize
		record := table[recordStart : recordStart+instanceSize]
		for axisIndex, axis := range axes {
			offset := 4 + axisIndex*4
			value := float64(int32(binary.BigEndian.Uint32(record[offset:offset+4]))) / 65536
			if value < axis.MinValue || value > axis.MaxValue {
				return nil, fmt.Errorf("goheadless: fvar instance %d coordinate for axis %q is out of range", i, axis.Tag)
			}
		}
	}
	return axes, nil
}

// NormalizeVariationCoordinates returns normalized [-1, +1] coordinates for
// every fvar axis. Missing overrides use the axis default. Explicit values are
// clamped to the axis range; unknown tags and non-finite values are errors.
// The returned map is newly allocated and is not retained by FontContainer.
func (f *FontContainer) NormalizeVariationCoordinates(overrides map[string]float64) (map[string]float64, error) {
	axes, err := f.VariationAxes()
	if err != nil {
		return nil, err
	}
	known := make(map[string]struct{}, len(axes))
	normalized := make(map[string]float64, len(axes))
	for _, axis := range axes {
		known[axis.Tag] = struct{}{}
		value := axis.DefaultValue
		if override, ok := overrides[axis.Tag]; ok {
			if math.IsNaN(override) || math.IsInf(override, 0) {
				return nil, fmt.Errorf("goheadless: non-finite coordinate for axis %q", axis.Tag)
			}
			value = override
		}
		if value < axis.MinValue {
			value = axis.MinValue
		} else if value > axis.MaxValue {
			value = axis.MaxValue
		}
		switch {
		case value == axis.DefaultValue:
			normalized[axis.Tag] = 0
		case value < axis.DefaultValue:
			if axis.DefaultValue == axis.MinValue {
				normalized[axis.Tag] = 0
			} else {
				normalized[axis.Tag] = (value - axis.DefaultValue) / (axis.DefaultValue - axis.MinValue)
			}
		default:
			if axis.MaxValue == axis.DefaultValue {
				normalized[axis.Tag] = 0
			} else {
				normalized[axis.Tag] = (value - axis.DefaultValue) / (axis.MaxValue - axis.DefaultValue)
			}
		}
	}
	for tag, value := range overrides {
		if _, ok := known[tag]; !ok {
			return nil, fmt.Errorf("goheadless: unknown fvar axis %q", tag)
		}
		if math.IsNaN(value) || math.IsInf(value, 0) {
			return nil, fmt.Errorf("goheadless: non-finite coordinate for axis %q", tag)
		}
	}
	return normalized, nil
}
