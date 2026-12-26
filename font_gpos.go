package goheadless

import (
	"encoding/binary"
	"errors"
	"fmt"
	"math/bits"
	"sort"
)

// gposPairAdjustment contains the four scalar positioning values from a
// PairPos ValueRecord. Device/VariationIndex tables are parsed structurally by
// the enclosing GPOS validator but are not evaluated by this initial path.
type gposPairAdjustment struct {
	XPlacement int16
	YPlacement int16
	XAdvance   int16
	YAdvance   int16
	SecondXPlacement int16
	SecondYPlacement int16
	SecondXAdvance int16
	SecondYAdvance int16
}

func (f *FontContainer) parseSelectedGPOSPairLookups(overrides map[string]float64) ([]map[uint32]gposPairAdjustment, error) {
	layout, err := f.parseOpenTypeLayoutTable("GPOS")
	if err != nil {
		if _, ok := f.Table("GPOS"); !ok {
			return nil, nil
		}
		return nil, err
	}
	data, _ := f.Table("GPOS")
	metrics, err := f.Metrics()
	if err != nil {
		return nil, err
	}
	featureIndices, err := selectOpenTypePositioningFeatures(data, int(layout.ScriptListOffset), int(layout.FeatureListOffset))
	if err != nil {
		return nil, err
	}
	axes, err := f.VariationAxes()
	if err != nil {
		return nil, err
	}
	coordinates, err := f.NormalizeVariationCoordinates(overrides)
	if err != nil {
		return nil, err
	}
	featureCount := int(binary.BigEndian.Uint16(data[int(layout.FeatureListOffset):]))
	alternates, err := selectOpenTypeFeatureVariations(data, int(layout.FeatureVariationsOffset), axes, coordinates, featureCount, "GPOS")
	if err != nil {
		return nil, err
	}
	lookupIndices := make([]int, 0)
	seen := make(map[int]bool)
	for _, featureIndex := range featureIndices {
		record := data[int(layout.FeatureListOffset)+2+featureIndex*6 : int(layout.FeatureListOffset)+8+featureIndex*6]
		feature := data[int(layout.FeatureListOffset)+int(binary.BigEndian.Uint16(record[4:6])):]
		if alternate, ok := alternates[featureIndex]; ok {
			feature = alternate
		}
		if len(feature) < 4 {
			return nil, errors.New("goheadless: selected GPOS feature is truncated")
		}
		count := int(binary.BigEndian.Uint16(feature[2:4]))
		if count > (len(feature)-4)/2 {
			return nil, errors.New("goheadless: selected GPOS feature lookup indices are truncated")
		}
		for i := 0; i < count; i++ {
			index := int(binary.BigEndian.Uint16(feature[4+i*2:]))
			if index >= len(layout.LookupOffsets) {
				return nil, errors.New("goheadless: selected GPOS lookup index out of range")
			}
			if !seen[index] {
				seen[index] = true
				lookupIndices = append(lookupIndices, index)
			}
		}
	}
	lookupBase := int(layout.LookupListOffset)
	starts := make([]int, len(layout.LookupOffsets))
	for i, offset := range layout.LookupOffsets {
		starts[i] = lookupBase + int(offset)
	}
	orderedStarts := append([]int(nil), starts...)
	sort.Ints(orderedStarts)
	var result []map[uint32]gposPairAdjustment
	for _, index := range lookupIndices {
		start := starts[index]
		end := len(data)
		for _, next := range orderedStarts {
			if next > start {
				end = next
				break
			}
		}
		if start < 0 || start > end-6 {
			return nil, errors.New("goheadless: invalid selected GPOS lookup bounds")
		}
		lookup := data[start:end]
		lookupType := binary.BigEndian.Uint16(lookup[0:2])
		lookupFlag := binary.BigEndian.Uint16(lookup[2:4])
		count := int(binary.BigEndian.Uint16(lookup[4:6]))
		extra := 0
		if lookupFlag&0x0010 != 0 {
			extra = 2
		}
		headerEnd := 6 + 2*count + extra
		if headerEnd > len(lookup) {
			return nil, errors.New("goheadless: truncated selected GPOS lookup header")
		}
		if lookupType != 2 {
			continue
		}
		offsets := make([]int, count)
		for i := range offsets {
			offsets[i] = int(binary.BigEndian.Uint16(lookup[6+i*2:]))
			if offsets[i] < headerEnd || offsets[i] > len(lookup)-2 {
				return nil, errors.New("goheadless: selected GPOS PairPos offset out of bounds")
			}
		}
		ordered := append([]int(nil), offsets...)
		sort.Ints(ordered)
		for i := 1; i < len(ordered); i++ {
			if ordered[i] == ordered[i-1] {
				return nil, errors.New("goheadless: duplicate selected GPOS PairPos offset")
			}
		}
		for _, offset := range offsets {
			subEnd := len(lookup)
			for _, next := range ordered {
				if next > offset {
					subEnd = next
					break
				}
			}
			pairs, parseErr := parseOpenTypePairPositionFormat1(lookup[offset:subEnd], metrics.GlyphCount)
			if parseErr != nil {
				return nil, parseErr
			}
			result = append(result, pairs)
		}
	}
	return result, nil
}

func selectOpenTypePositioningFeatures(data []byte, scriptOffset, featureOffset int) ([]int, error) {
	if scriptOffset < 0 || scriptOffset > len(data)-2 || featureOffset < 0 || featureOffset > len(data)-2 {
		return nil, errors.New("goheadless: invalid GPOS ScriptList or FeatureList offset")
	}
	scriptCount := int(binary.BigEndian.Uint16(data[scriptOffset:]))
	selectedScript := -1
	for _, wanted := range []string{"DFLT", "latn"} {
		if scriptCount > (len(data)-scriptOffset-2)/6 {
			return nil, errors.New("goheadless: truncated GPOS ScriptList")
		}
		for i := 0; i < scriptCount; i++ {
			record := data[scriptOffset+2+i*6 : scriptOffset+8+i*6]
			if string(record[:4]) == wanted {
				selectedScript = scriptOffset + int(binary.BigEndian.Uint16(record[4:6]))
				break
			}
		}
		if selectedScript >= 0 {
			break
		}
	}
	if selectedScript < 0 || selectedScript > len(data)-2 {
		return nil, nil
	}
	script := data[selectedScript:]
	if len(script) < 4 {
		return nil, errors.New("goheadless: truncated selected GPOS Script")
	}
	defaultOffset := int(binary.BigEndian.Uint16(script[:2]))
	if defaultOffset == 0 {
		return nil, nil
	}
	if defaultOffset > len(script)-6 {
		return nil, errors.New("goheadless: selected GPOS default LangSys out of bounds")
	}
	lang := script[defaultOffset:]
	if binary.BigEndian.Uint16(lang[:2]) != 0 {
		return nil, errors.New("goheadless: selected GPOS LangSys lookupOrder is nonzero")
	}
	required := int(binary.BigEndian.Uint16(lang[2:4]))
	count := int(binary.BigEndian.Uint16(lang[4:6]))
	if count > (len(lang)-6)/2 {
		return nil, errors.New("goheadless: truncated selected GPOS feature indices")
	}
	featureCount := int(binary.BigEndian.Uint16(data[featureOffset:]))
	indices := make([]int, 0, count+1)
	if required != 0xffff {
		indices = append(indices, required)
	}
	for i := 0; i < count; i++ {
		indices = append(indices, int(binary.BigEndian.Uint16(lang[6+i*2:])))
	}
	result := make([]int, 0, len(indices))
	seen := make(map[int]bool)
	for _, index := range indices {
		if index < 0 || index >= featureCount {
			return nil, errors.New("goheadless: selected GPOS feature index out of range")
		}
		if seen[index] {
			continue
		}
		seen[index] = true
		record := data[featureOffset+2+index*6 : featureOffset+8+index*6]
		tag := string(record[:4])
		if tag == "kern" || tag == "dist" || tag == "vkrn" {
			result = append(result, index)
		}
	}
	return result, nil
}

// parseOpenTypePairPositionFormat1 parses PairPos Format 1 and retains the
// first four scalar fields of each ValueRecord. All glyph IDs and record
// boundaries are checked before a pair is exposed to the shaper.
func parseOpenTypePairPositionFormat1(data []byte, glyphCount uint16) (map[uint32]gposPairAdjustment, error) {
	result := make(map[uint32]gposPairAdjustment)
	if len(data) < 10 || binary.BigEndian.Uint16(data[:2]) != 1 {
		return nil, errors.New("goheadless: unsupported or truncated GPOS PairPos format")
	}
	coverageOffset := int(binary.BigEndian.Uint16(data[2:4]))
	valueFormat1 := binary.BigEndian.Uint16(data[4:6])
	valueFormat2 := binary.BigEndian.Uint16(data[6:8])
	pairSetCount := int(binary.BigEndian.Uint16(data[8:10]))
	if valueFormat1&^uint16(0x00ff) != 0 || valueFormat2&^uint16(0x00ff) != 0 {
		return nil, errors.New("goheadless: GPOS ValueRecord has reserved format bits")
	}
	if pairSetCount > (len(data)-10)/2 {
		return nil, errors.New("goheadless: truncated GPOS PairSet offsets")
	}
	coverage, err := parseOpenTypeCoverageAt(data, coverageOffset, glyphCount)
	if err != nil {
		return nil, err
	}
	if len(coverage) != pairSetCount {
		return nil, errors.New("goheadless: GPOS PairSet count does not match Coverage")
	}
	recordSize1 := bits.OnesCount16(valueFormat1) * 2
	recordSize2 := bits.OnesCount16(valueFormat2) * 2
	pairSetOffsets := make([]int, pairSetCount)
	for i := range pairSetOffsets {
		pairSetOffsets[i] = int(binary.BigEndian.Uint16(data[10+i*2:]))
		if pairSetOffsets[i] < 10+pairSetCount*2 || pairSetOffsets[i] > len(data)-2 {
			return nil, errors.New("goheadless: GPOS PairSet offset out of bounds")
		}
	}
	orderedPairSetOffsets := append([]int(nil), pairSetOffsets...)
	sort.Ints(orderedPairSetOffsets)
	for i := 1; i < len(orderedPairSetOffsets); i++ {
		if orderedPairSetOffsets[i] == orderedPairSetOffsets[i-1] {
			return nil, errors.New("goheadless: duplicate GPOS PairSet offset")
		}
	}
	for i, offset := range pairSetOffsets {
		end := len(data)
		for _, next := range pairSetOffsets {
			if next > offset && next < end {
				end = next
			}
		}
		pairSet := data[offset:end]
		count := int(binary.BigEndian.Uint16(pairSet[:2]))
		entrySize := 2 + recordSize1 + recordSize2
		if entrySize < 2 || count > (len(pairSet)-2)/entrySize {
			return nil, errors.New("goheadless: truncated GPOS PairValueRecords")
		}
		var previous uint16
		for j := 0; j < count; j++ {
			entry := pairSet[2+j*entrySize:]
			second := binary.BigEndian.Uint16(entry[:2])
			if second >= glyphCount || (j > 0 && second <= previous) {
				return nil, errors.New("goheadless: invalid GPOS PairValueRecord second glyph order or range")
			}
			firstValue, parseErr := parseOpenTypeValueRecord(entry[2:2+recordSize1], valueFormat1)
			if parseErr != nil {
				return nil, parseErr
			}
			secondValue, parseErr := parseOpenTypeValueRecord(entry[2+recordSize1:2+recordSize1+recordSize2], valueFormat2)
			if parseErr != nil {
				return nil, parseErr
			}
			firstValue.SecondXPlacement = secondValue.XPlacement
			firstValue.SecondYPlacement = secondValue.YPlacement
			firstValue.SecondXAdvance = secondValue.XAdvance
			firstValue.SecondYAdvance = secondValue.YAdvance
			key := uint32(coverage[i])<<16 | uint32(second)
			result[key] = firstValue
			previous = second
		}
	}
	return result, nil
}

func parseOpenTypeCoverageAt(data []byte, offset int, glyphCount uint16) ([]uint16, error) {
	if offset < 0 || offset > len(data)-4 {
		return nil, errors.New("goheadless: GPOS Coverage offset out of bounds")
	}
	return parseOpenTypeCoverage(data[offset:], glyphCount)
}

func parseOpenTypeValueRecord(data []byte, format uint16) (gposPairAdjustment, error) {
	var value gposPairAdjustment
	if len(data) != bits.OnesCount16(format)*2 {
		return value, errors.New("goheadless: invalid GPOS ValueRecord length")
	}
	position := 0
	fields := []*int16{&value.XPlacement, &value.YPlacement, &value.XAdvance, &value.YAdvance}
	for bit := uint(0); bit < 8; bit++ {
		if format&(1<<bit) == 0 {
			continue
		}
		v := int16(binary.BigEndian.Uint16(data[position:]))
		position += 2
		if bit < 4 {
			*fields[bit] = v
		}
	}
	return value, nil
}

func (s SFNTShaper) applyGPOSPairAdjustments(shaped *ShapedText, scale float64) error {
	if shaped == nil || len(shaped.Clusters) < 2 {
		return nil
	}
	lookups, err := s.Font.parseSelectedGPOSPairLookups(s.VariationCoordinates)
	if err != nil {
		return err
	}
	for _, pairs := range lookups {
		for i := 0; i+1 < len(shaped.Clusters); i++ {
			left, right := &shaped.Clusters[i], &shaped.Clusters[i+1]
			if !left.HasGlyph || !right.HasGlyph {
				continue
			}
			value, ok := pairs[uint32(left.GlyphID)<<16|uint32(right.GlyphID)]
			if !ok {
				continue
			}
			left.XOffset += float64(value.XPlacement) * scale
			left.YOffset += float64(value.YPlacement) * scale
			left.Advance += float64(value.XAdvance) * scale
			left.YAdvance += float64(value.YAdvance) * scale
			right.XOffset += float64(value.SecondXPlacement) * scale
			right.YOffset += float64(value.SecondYPlacement) * scale
			right.Advance += float64(value.SecondXAdvance) * scale
			right.YAdvance += float64(value.SecondYAdvance) * scale
			if left.Advance < 0 || right.Advance < 0 {
				return fmt.Errorf("goheadless: GPOS pair adjustment produced negative horizontal advance")
			}
		}
	}
	return nil
}
