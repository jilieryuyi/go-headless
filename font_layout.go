package goheadless

import (
	"encoding/binary"
	"errors"
	"fmt"
)

// openTypeLayoutTable is the validated common directory shared by GSUB and
// GPOS. Subtable payloads are intentionally left opaque until a lookup type
// is implemented by the shaping engine.
type openTypeLayoutTable struct {
	Tag string
	Major uint16
	Minor uint16
	ScriptListOffset uint16
	FeatureListOffset uint16
	LookupListOffset uint16
	LookupOffsets []uint16
}

func (f *FontContainer) parseOpenTypeLayoutTable(tag string) (*openTypeLayoutTable, error) {
	data, ok := f.Table(tag)
	if !ok {
		return nil, fmt.Errorf("goheadless: missing %s table", tag)
	}
	if tag != "GSUB" && tag != "GPOS" {
		return nil, errors.New("goheadless: unsupported OpenType layout table tag")
	}
	if len(data) < 10 {
		return nil, fmt.Errorf("goheadless: invalid %s table: truncated header", tag)
	}
	major := binary.BigEndian.Uint16(data[0:2])
	minor := binary.BigEndian.Uint16(data[2:4])
	if major != 1 || minor > 1 {
		return nil, fmt.Errorf("goheadless: invalid %s table version", tag)
	}
	headerLength := 10
	if minor == 1 {
		headerLength = 14
		if len(data) < headerLength {
			return nil, fmt.Errorf("goheadless: invalid %s table: truncated version 1.1 header", tag)
		}
	}
	scriptOffset := binary.BigEndian.Uint16(data[4:6])
	featureOffset := binary.BigEndian.Uint16(data[6:8])
	lookupOffset := binary.BigEndian.Uint16(data[8:10])
	for name, offset := range map[string]uint16{
		"ScriptList": scriptOffset, "FeatureList": featureOffset, "LookupList": lookupOffset,
	} {
		if offset < uint16(headerLength) || int(offset) > len(data)-2 {
			return nil, fmt.Errorf("goheadless: invalid %s table: %s offset out of bounds", tag, name)
		}
	}
	if minor == 1 {
		variations := binary.BigEndian.Uint32(data[10:14])
		if variations != 0 && (uint64(variations) < uint64(headerLength) || uint64(variations) > uint64(len(data)-8)) {
			return nil, fmt.Errorf("goheadless: invalid %s table: FeatureVariations offset out of bounds", tag)
		}
	}
	if err := validateOpenTypeLayoutRecordList(data, int(scriptOffset), "ScriptList", tag); err != nil {
		return nil, err
	}
	if err := validateOpenTypeLayoutRecordList(data, int(featureOffset), "FeatureList", tag); err != nil {
		return nil, err
	}
	lookupCount := int(binary.BigEndian.Uint16(data[int(lookupOffset):]))
	if lookupCount > (len(data)-int(lookupOffset)-2)/2 {
		return nil, fmt.Errorf("goheadless: invalid %s table: truncated LookupList offsets", tag)
	}
	offsets := make([]uint16, lookupCount)
	for i := 0; i < lookupCount; i++ {
		offset := binary.BigEndian.Uint16(data[int(lookupOffset)+2+i*2:])
		absolute := int(lookupOffset) + int(offset)
		if offset < 2+2*lookupCount || absolute < int(lookupOffset) || absolute > len(data)-6 {
			return nil, fmt.Errorf("goheadless: invalid %s table: lookup %d offset out of bounds", tag, i)
		}
		lookup := data[absolute:]
		lookupType := binary.BigEndian.Uint16(lookup[0:2])
		lookupFlag := binary.BigEndian.Uint16(lookup[2:4])
		subtableCount := int(binary.BigEndian.Uint16(lookup[4:6]))
		if lookupType == 0 {
			return nil, fmt.Errorf("goheadless: invalid %s table: lookup %d has reserved type zero", tag, i)
		}
		extra := 0
		if lookupFlag&0x0010 != 0 {
			extra = 2
		}
		if subtableCount > (len(lookup)-6-extra)/2 {
			return nil, fmt.Errorf("goheadless: invalid %s table: lookup %d has truncated subtable offsets", tag, i)
		}
		for j := 0; j < subtableCount; j++ {
			subOffset := binary.BigEndian.Uint16(lookup[6+j*2:])
			if subOffset < uint16(6+2*subtableCount+extra) || int(subOffset) > len(lookup)-2 {
				return nil, fmt.Errorf("goheadless: invalid %s table: lookup %d subtable %d offset out of bounds", tag, i, j)
			}
		}
		if extra != 0 {
			markSet := binary.BigEndian.Uint16(lookup[6+2*subtableCount:])
			if int(markSet) > len(lookup)-2 {
				return nil, fmt.Errorf("goheadless: invalid %s table: lookup %d mark filtering set out of bounds", tag, i)
			}
		}
		offsets[i] = offset
	}
	return &openTypeLayoutTable{
		Tag: tag, Major: major, Minor: minor,
		ScriptListOffset: scriptOffset, FeatureListOffset: featureOffset,
		LookupListOffset: lookupOffset, LookupOffsets: offsets,
	}, nil
}

// validateOpenTypeLayoutRecordList validates the count and record-array
// envelope for ScriptList and FeatureList. Individual script/feature payloads
// are validated when their respective layout support is implemented.
func validateOpenTypeLayoutRecordList(data []byte, offset int, name, tag string) error {
	if offset < 0 || offset > len(data)-2 {
		return fmt.Errorf("goheadless: invalid %s table: %s offset out of bounds", tag, name)
	}
	count := int(binary.BigEndian.Uint16(data[offset:]))
	if count > (len(data)-offset-2)/6 {
		return fmt.Errorf("goheadless: invalid %s table: truncated %s records", tag, name)
	}
	for i := 0; i < count; i++ {
		record := data[offset+2+i*6 : offset+8+i*6]
		relative := binary.BigEndian.Uint16(record[4:6])
		absolute := offset + int(relative)
		if relative < uint16(2+6*count) || absolute < offset || absolute > len(data)-2 {
			return fmt.Errorf("goheadless: invalid %s table: %s record %d offset out of bounds", tag, name, i)
		}
	}
	return nil
}
