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
	lookupCount := int(binary.BigEndian.Uint16(data[int(lookupOffset):]))
	featureCount, err := validateOpenTypeFeatureList(data, int(featureOffset), lookupCount, tag)
	if err != nil {
		return nil, err
	}
	if err := validateOpenTypeScriptList(data, int(scriptOffset), featureCount, tag); err != nil {
		return nil, err
	}
	if lookupCount > (len(data)-int(lookupOffset)-2)/2 {
		return nil, fmt.Errorf("goheadless: invalid %s table: truncated LookupList offsets", tag)
	}
	offsets := make([]uint16, lookupCount)
	for i := 0; i < lookupCount; i++ {
		offset := binary.BigEndian.Uint16(data[int(lookupOffset)+2+i*2:])
		absolute := int(lookupOffset) + int(offset)
		if int(offset) < 2+2*lookupCount || absolute < int(lookupOffset) || absolute > len(data)-6 {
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
			if int(subOffset) < 6+2*subtableCount+extra || int(subOffset) > len(lookup)-2 {
				return nil, fmt.Errorf("goheadless: invalid %s table: lookup %d subtable %d offset out of bounds", tag, i, j)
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

// validateOpenTypeFeatureList validates FeatureRecords, Feature tables, and
// every lookup index referenced by a feature. FeatureParams remains opaque.
func validateOpenTypeFeatureList(data []byte, offset, lookupCount int, tag string) (int, error) {
	if offset < 0 || offset > len(data)-2 {
		return 0, fmt.Errorf("goheadless: invalid %s table: FeatureList offset out of bounds", tag)
	}
	count := int(binary.BigEndian.Uint16(data[offset:]))
	if count > (len(data)-offset-2)/6 {
		return 0, fmt.Errorf("goheadless: invalid %s table: truncated FeatureList records", tag)
	}
	headerEnd := offset + 2 + 6*count
	for i := 0; i < count; i++ {
		record := data[offset+2+i*6 : offset+8+i*6]
		relative := int(binary.BigEndian.Uint16(record[4:6]))
		absolute := offset + relative
		if relative < 2+6*count || absolute < headerEnd || absolute > len(data)-4 {
			return 0, fmt.Errorf("goheadless: invalid %s table: FeatureRecord %d offset out of bounds", tag, i)
		}
		feature := data[absolute:]
		paramsOffset := int(binary.BigEndian.Uint16(feature[0:2]))
		featureLookupCount := int(binary.BigEndian.Uint16(feature[2:4]))
		if featureLookupCount > (len(feature)-4)/2 {
			return 0, fmt.Errorf("goheadless: invalid %s table: Feature %d lookup indices are truncated", tag, i)
		}
		if paramsOffset != 0 && (paramsOffset < 4+2*featureLookupCount || paramsOffset > len(feature)-2) {
			return 0, fmt.Errorf("goheadless: invalid %s table: Feature %d parameters offset out of bounds", tag, i)
		}
		for j := 0; j < featureLookupCount; j++ {
			index := int(binary.BigEndian.Uint16(feature[4+j*2:]))
			if index >= lookupCount {
				return 0, fmt.Errorf("goheadless: invalid %s table: Feature %d lookup index %d out of range", tag, i, index)
			}
		}
	}
	return count, nil
}

// validateOpenTypeScriptList validates ScriptRecords, Script tables, LangSys
// records, and all required/optional feature references.
func validateOpenTypeScriptList(data []byte, offset, featureCount int, tag string) error {
	if offset < 0 || offset > len(data)-2 {
		return fmt.Errorf("goheadless: invalid %s table: ScriptList offset out of bounds", tag)
	}
	count := int(binary.BigEndian.Uint16(data[offset:]))
	if count > (len(data)-offset-2)/6 {
		return fmt.Errorf("goheadless: invalid %s table: truncated ScriptList records", tag)
	}
	headerEnd := offset + 2 + 6*count
	for i := 0; i < count; i++ {
		record := data[offset+2+i*6 : offset+8+i*6]
		relative := int(binary.BigEndian.Uint16(record[4:6]))
		absolute := offset + relative
		if relative < 2+6*count || absolute < headerEnd || absolute > len(data)-4 {
			return fmt.Errorf("goheadless: invalid %s table: ScriptRecord %d offset out of bounds", tag, i)
		}
		script := data[absolute:]
		defaultOffset := int(binary.BigEndian.Uint16(script[0:2]))
		languageCount := int(binary.BigEndian.Uint16(script[2:4]))
		if languageCount > (len(script)-4)/6 {
			return fmt.Errorf("goheadless: invalid %s table: Script %d language records are truncated", tag, i)
		}
		scriptHeaderEnd := 4 + 6*languageCount
		if defaultOffset != 0 {
			if defaultOffset < scriptHeaderEnd || defaultOffset > len(script)-6 {
				return fmt.Errorf("goheadless: invalid %s table: Script %d default LangSys offset out of bounds", tag, i)
			}
			if err := validateOpenTypeLangSys(script[defaultOffset:], featureCount); err != nil {
				return fmt.Errorf("goheadless: invalid %s table: Script %d default LangSys: %w", tag, i, err)
			}
		}
		for j := 0; j < languageCount; j++ {
			languageRecord := script[4+j*6 : 10+j*6]
			languageOffset := int(binary.BigEndian.Uint16(languageRecord[4:6]))
			if languageOffset < scriptHeaderEnd || languageOffset > len(script)-6 {
				return fmt.Errorf("goheadless: invalid %s table: Script %d LangSys %d offset out of bounds", tag, i, j)
			}
			if err := validateOpenTypeLangSys(script[languageOffset:], featureCount); err != nil {
				return fmt.Errorf("goheadless: invalid %s table: Script %d LangSys %d: %w", tag, i, j, err)
			}
		}
	}
	return nil
}

func validateOpenTypeLangSys(data []byte, featureCount int) error {
	if len(data) < 6 {
		return errors.New("truncated LangSys table")
	}
	if binary.BigEndian.Uint16(data[0:2]) != 0 {
		return errors.New("reserved lookupOrder field is nonzero")
	}
	required := int(binary.BigEndian.Uint16(data[2:4]))
	count := int(binary.BigEndian.Uint16(data[4:6]))
	if count > (len(data)-6)/2 {
		return errors.New("truncated feature index array")
	}
	if required != 0xffff && required >= featureCount {
		return errors.New("required feature index out of range")
	}
	for i := 0; i < count; i++ {
		index := int(binary.BigEndian.Uint16(data[6+i*2:]))
		if index >= featureCount {
			return errors.New("feature index out of range")
		}
	}
	return nil
}
