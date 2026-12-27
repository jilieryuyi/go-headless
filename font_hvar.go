package goheadless

import (
	"encoding/binary"
	"errors"
	"fmt"
	"math"
)

type deltaSetIndex struct {
	outer uint16
	inner uint16
}

type deltaSetIndexMap struct {
	entries []deltaSetIndex
}

// parseDeltaSetIndexMap parses OpenType DeltaSetIndexMap formats 0 and 1.
// Entries beyond the encoded map use the final entry, as specified by OpenType.
func parseDeltaSetIndexMap(data []byte) (*deltaSetIndexMap, int, error) {
	if len(data) < 4 {
		return nil, 0, errors.New("goheadless: truncated DeltaSetIndexMap")
	}
	format, entryFormat := data[0], data[1]
	if format > 1 || entryFormat&0xc0 != 0 {
		return nil, 0, errors.New("goheadless: unsupported DeltaSetIndexMap format or reserved bits")
	}
	entrySize := int((entryFormat>>4)&0x03) + 1
	innerBits := int(entryFormat&0x0f) + 1
	if innerBits > entrySize*8 {
		return nil, 0, errors.New("goheadless: invalid DeltaSetIndexMap inner index bit count")
	}
	pos := 2
	var count uint64
	if format == 0 {
		count = uint64(binary.BigEndian.Uint16(data[pos : pos+2]))
		pos += 2
	} else {
		if len(data) < 6 {
			return nil, 0, errors.New("goheadless: truncated DeltaSetIndexMap format 1 count")
		}
		count = uint64(binary.BigEndian.Uint32(data[pos : pos+4]))
		pos += 4
	}
	if count == 0 || count > 1<<16 || count > uint64((len(data)-pos)/entrySize) {
		return nil, 0, errors.New("goheadless: invalid DeltaSetIndexMap entry count")
	}
	mapping := &deltaSetIndexMap{entries: make([]deltaSetIndex, int(count))}
	mask := uint64(1<<innerBits) - 1
	for i := range mapping.entries {
		var packed uint64
		for j := 0; j < entrySize; j++ {
			packed = packed<<8 | uint64(data[pos])
			pos++
		}
		inner := packed & mask
		outer := packed >> innerBits
		if outer > uint64(^uint16(0)) || inner > uint64(^uint16(0)) {
			return nil, 0, errors.New("goheadless: DeltaSetIndexMap index exceeds supported range")
		}
		mapping.entries[i] = deltaSetIndex{outer: uint16(outer), inner: uint16(inner)}
	}
	return mapping, pos, nil
}

func (m *deltaSetIndexMap) index(glyph uint16) deltaSetIndex {
	if m == nil {
		return deltaSetIndex{outer: 0, inner: glyph}
	}
	i := int(glyph)
	if i >= len(m.entries) {
		i = len(m.entries) - 1
	}
	return m.entries[i]
}

type hvarTable struct {
	store *itemVariationStore
	advanceMap *deltaSetIndexMap
	lsbMap *deltaSetIndexMap
	rsbMap *deltaSetIndexMap
}

// itemVariationStoreEncodedLength returns the byte extent of a validated store.
// parseOpenTypeItemVariationStore performs the authoritative structural checks;
// this helper is used to prevent HVAR's sibling maps from aliasing the store.

func parseHVARTable(data []byte, axisCount int) (*hvarTable, error) {
	if len(data) < 20 {
		return nil, errors.New("goheadless: truncated HVAR header")
	}
	if binary.BigEndian.Uint16(data[:2]) != 1 || binary.BigEndian.Uint16(data[2:4]) != 0 {
		return nil, errors.New("goheadless: unsupported HVAR version")
	}
	storeOffset := uint64(binary.BigEndian.Uint32(data[4:8]))
	mapOffsets := []uint64{
		uint64(binary.BigEndian.Uint32(data[8:12])),
		uint64(binary.BigEndian.Uint32(data[12:16])),
		uint64(binary.BigEndian.Uint32(data[16:20])),
	}
	if storeOffset < 20 || storeOffset > uint64(len(data)-8) {
		return nil, errors.New("goheadless: invalid HVAR ItemVariationStore offset")
	}
	ranges := []variationStorageRange{{start: 0, end: 20, kind: variationRangeHeader}}
	var maps [3]*deltaSetIndexMap
	// Reuse decoded entries when independent metric slots point to the exact
	// same encoded map. Besides reflecting the shared storage, this avoids
	// multiplying allocations for legal aliases.
	type decodedMap struct {
		mapping *deltaSetIndexMap
		size int
	}
	// Reject map ranges that cross the Store boundary before decoding their
	// entries; malformed aliased bytes must not mask the structural overlap.
	if err := validateVariationMapStoreHeaderOverlap("HVAR", data, 20, storeOffset, mapOffsets[:]); err != nil {
		return nil, err
	}
	decodedMaps := make(map[uint64]decodedMap, 3)
	// If the Store signature itself is malformed, its extent cannot be used
	// to classify later sibling offsets. Decode those maps first so a bad map
	// is not hidden by the Store-format error. With a valid signature, maps
	// at/after the Store are deferred until overlap checks establish ownership.
	storeSignatureValid := binary.BigEndian.Uint16(data[int(storeOffset):int(storeOffset)+2]) == itemVariationStoreFormat
	for i, offset := range mapOffsets {
		if offset == 0 || (storeSignatureValid && offset >= storeOffset) {
			continue
		}
		if offset < 20 || offset > uint64(len(data)-4) {
			return nil, fmt.Errorf("goheadless: invalid HVAR DeltaSetIndexMap %d offset", i)
		}
		mapping, size, mapErr := parseDeltaSetIndexMap(data[int(offset):])
		if mapErr != nil {
			return nil, fmt.Errorf("goheadless: invalid HVAR DeltaSetIndexMap %d: %w", i, mapErr)
		}
		maps[i] = mapping
		decodedMaps[offset] = decodedMap{mapping: mapping, size: size}
		ranges = append(ranges, variationStorageRange{start: offset, end: offset + uint64(size), kind: variationRangeMap})
	}
	// Classify map offsets already inside the declared region payload before
	// interpreting aliased coordinate bytes as a DeltaSetIndexMap header.
	regionStart, regionEnd, rangeErr := itemVariationStoreRegionListRange(data[int(storeOffset):])
	if rangeErr != nil {
		return nil, errors.New("goheadless: invalid HVAR ItemVariationStore extent")
	}
	regionStartAbsolute := storeOffset + regionStart
	regionEndAbsolute := storeOffset + regionEnd
	for i, offset := range mapOffsets {
		if offset != 0 && offset >= regionStartAbsolute && offset < regionEndAbsolute {
			return nil, fmt.Errorf("goheadless: overlapping HVAR ItemVariationStore and DeltaSetIndexMap %d", i)
		}
	}
	// The ItemVariationStore header was validated by the shared preflight;
	// retain its ItemVariationData count for the per-subtable overlap checks.
	storeDataCount := uint64(binary.BigEndian.Uint16(data[int(storeOffset)+6 : int(storeOffset)+8]))
	// Reject maps embedded in ItemVariationData before interpreting their
	// bytes as map headers. First protect the six-byte subtable headers, whose
	// dimensions would otherwise be corrupted by the alias itself.
	for i := uint64(0); i < storeDataCount; i++ {
		itemOffset := storeOffset + uint64(binary.BigEndian.Uint32(data[int(storeOffset)+8+int(i)*4:int(storeOffset)+12+int(i)*4]))
		for mapIndex, mapOffset := range mapOffsets {
			if mapOffset != 0 && mapOffset >= itemOffset && mapOffset < itemOffset+6 {
				return nil, fmt.Errorf("goheadless: overlapping HVAR ItemVariationStore and DeltaSetIndexMap %d", mapIndex)
			}
		}
	}
	itemDataRanges, itemDataErr := itemVariationStoreItemDataRanges(data[int(storeOffset):])
	if itemDataErr != nil {
		return nil, errors.New("goheadless: invalid HVAR ItemVariationStore extent")
	}
	for i, mapOffset := range mapOffsets {
		if mapOffset == 0 || mapOffset < storeOffset {
			continue
		}
		relativeOffset := mapOffset - storeOffset
		for _, itemRange := range itemDataRanges {
			if relativeOffset >= itemRange.start && relativeOffset < itemRange.end {
				return nil, fmt.Errorf("goheadless: overlapping HVAR ItemVariationStore and DeltaSetIndexMap %d", i)
			}
		}
	}
	for i, offset := range mapOffsets {
		if offset == 0 {
			continue
		}
		if offset < 20 || offset > uint64(len(data)-4) {
			return nil, fmt.Errorf("goheadless: invalid HVAR DeltaSetIndexMap %d offset", i)
		}
		if cached, ok := decodedMaps[offset]; ok {
			maps[i] = cached.mapping
			ranges = append(ranges, variationStorageRange{start: offset, end: offset + uint64(cached.size), kind: variationRangeMap})
			continue
		}
		mapping, size, mapErr := parseDeltaSetIndexMap(data[int(offset):])
		if mapErr != nil {
			return nil, fmt.Errorf("goheadless: invalid HVAR DeltaSetIndexMap %d: %w", i, mapErr)
		}
		maps[i] = mapping
		decodedMaps[offset] = decodedMap{mapping: mapping, size: size}
		ranges = append(ranges, variationStorageRange{start: offset, end: offset + uint64(size), kind: variationRangeMap})
	}
	// Reject maps that begin inside the declared VariationRegionList before
	// interpreting their bytes as region coordinates. A malformed region
	// payload must not hide the more fundamental sibling-structure overlap.
	for i, offset := range mapOffsets {
		if offset == 0 {
			continue
		}
		mapRange := decodedMaps[offset]
		mapEnd := offset + uint64(mapRange.size)
		if offset < regionEndAbsolute && mapEnd > regionStartAbsolute {
			return nil, fmt.Errorf("goheadless: overlapping HVAR ItemVariationStore and DeltaSetIndexMap %d", i)
		}
	}
	// Determine the store's physical extent and reject sibling aliases before
	// decoding its potentially large region and delta allocations.
	storeLength, err := itemVariationStoreEncodedLength(data[int(storeOffset):])
	if err != nil || storeLength < 8 || uint64(storeLength) > uint64(len(data))-storeOffset {
		return nil, errors.New("goheadless: invalid HVAR ItemVariationStore extent")
	}
	ranges = append(ranges, variationStorageRange{start: storeOffset, end: storeOffset + uint64(storeLength), kind: variationRangeStore})
	if err := validateVariationStorageRanges("HVAR", ranges); err != nil {
		return nil, err
	}
	store, err := parseOpenTypeItemVariationStore(data[int(storeOffset):])
	if err != nil {
		return nil, fmt.Errorf("goheadless: invalid HVAR ItemVariationStore: %w", err)
	}
	if int(store.AxisCount) != axisCount {
		return nil, fmt.Errorf("goheadless: HVAR axis count %d does not match fvar axis count %d", store.AxisCount, axisCount)
	}
	for mapIndex, mapping := range maps {
		if mapping == nil {
			continue
		}
		for entryIndex, index := range mapping.entries {
			if int(index.outer) >= len(store.Data) || int(index.inner) >= len(store.Data[index.outer].Deltas) {
				return nil, fmt.Errorf("goheadless: HVAR DeltaSetIndexMap %d entry %d references missing delta set (%d, %d)", mapIndex, entryIndex, index.outer, index.inner)
			}
		}
	}
	return &hvarTable{store: store, advanceMap: maps[0], lsbMap: maps[1], rsbMap: maps[2]}, nil
}

// GlyphHorizontalMetricsWithVariations returns variation-aware horizontal
// metrics in design units. HVAR is authoritative when present; otherwise
// TrueType simple glyphs use gvar phantom points. The static method is unchanged.
func (f *FontContainer) GlyphHorizontalMetricsWithVariations(glyph uint16, overrides map[string]float64) (float64, int16, error) {
	advance, bearing, err := f.GlyphHorizontalMetrics(glyph)
	if err != nil {
		return 0, 0, err
	}
	hvarData, hasHVAR := f.Table("HVAR")
	if !hasHVAR {
		if _, hasGVAR := f.Table("gvar"); !hasGVAR {
			return float64(advance), bearing, nil
		}
		metricGlyph := glyph
		if _, hasGlyf := f.Table("glyf"); hasGlyf {
			metricGlyph, err = f.compositeMetricGlyph(glyph, make(map[uint16]bool), 0)
			if err != nil {
				return 0, 0, err
			}
		}
		base, varied, phantom, variationErr := f.glyphOutlineAndPhantomAtVariation(metricGlyph, overrides)
		if variationErr != nil {
			return 0, 0, variationErr
		}
		return applyGvarHorizontalPhantomMetrics(float64(advance), bearing, base, varied, phantom)
	}
	axes, err := f.VariationAxes()
	if err != nil {
		return 0, 0, fmt.Errorf("goheadless: HVAR requires valid fvar axes: %w", err)
	}
	coordinates, err := f.normalizedVariationCoordinatesInAxisOrder(overrides)
	if err != nil {
		return 0, 0, err
	}
	parsed, err := parseHVARTable(hvarData, len(axes))
	if err != nil {
		return 0, 0, err
	}
	index := parsed.advanceMap.index(glyph)
	delta, err := parsed.store.evaluateDelta(index.outer, index.inner, coordinates)
	if err != nil {
		return 0, 0, fmt.Errorf("goheadless: HVAR advance width delta: %w", err)
	}
	adjusted := float64(advance) + delta
	if math.IsNaN(adjusted) || math.IsInf(adjusted, 0) || adjusted < 0 {
		return 0, 0, errors.New("goheadless: invalid HVAR-adjusted advance width")
	}
	return adjusted, bearing, nil
}

// GlyphHorizontalRightSideBearingWithVariations returns the right side bearing
// in design units. The static value is advanceWidth - leftSideBearing - glyphWidth;
// HVAR's optional RightSideBearing DeltaSetIndexMap adjusts that value directly.
// When HVAR is absent, TrueType GVAR phantom metrics and the varied outline width
// are used instead. This API does not apply GPOS positioning.
func (f *FontContainer) GlyphHorizontalRightSideBearingWithVariations(glyph uint16, overrides map[string]float64) (float64, error) {
	advance, leftBearing, err := f.GlyphHorizontalMetrics(glyph)
	if err != nil {
		return 0, err
	}
	glyphData, err := f.glyphData(glyph)
	if err != nil {
		return 0, err
	}
	var glyphWidth int64
	if len(glyphData) != 0 {
		if len(glyphData) < 10 {
			return 0, errors.New("goheadless: truncated glyph header for right side bearing")
		}
		xMin := int64(int16(binary.BigEndian.Uint16(glyphData[2:4])))
		xMax := int64(int16(binary.BigEndian.Uint16(glyphData[6:8])))
		if xMax < xMin {
			return 0, errors.New("goheadless: invalid glyph bounds for right side bearing")
		}
		glyphWidth = xMax - xMin
	}
	result := float64(advance) - float64(leftBearing) - float64(glyphWidth)
	hvarData, hasHVAR := f.Table("HVAR")
	if !hasHVAR {
		if _, hasGVAR := f.Table("gvar"); !hasGVAR {
			return result, nil
		}
		variedAdvance, variedBearing, variationErr := f.GlyphHorizontalMetricsWithVariations(glyph, overrides)
		if variationErr != nil {
			return 0, variationErr
		}
		variedOutline, variationErr := f.GlyphOutlineAtVariation(glyph, overrides)
		if variationErr != nil {
			return 0, variationErr
		}
		minX, maxX, _, _, hasBounds := glyphOutlineBounds(variedOutline)
		variedWidth := 0.0
		if hasBounds {
			variedWidth = float64(maxX) - float64(minX)
		}
		result = variedAdvance - float64(variedBearing) - variedWidth
		if math.IsNaN(result) || math.IsInf(result, 0) {
			return 0, errors.New("goheadless: invalid gvar-adjusted right side bearing")
		}
		return result, nil
	}
	axes, err := f.VariationAxes()
	if err != nil {
		return 0, fmt.Errorf("goheadless: HVAR requires valid fvar axes: %w", err)
	}
	coordinates, err := f.normalizedVariationCoordinatesInAxisOrder(overrides)
	if err != nil {
		return 0, err
	}
	parsed, err := parseHVARTable(hvarData, len(axes))
	if err != nil {
		return 0, err
	}
	if parsed.rsbMap == nil {
		return result, nil
	}
	index := parsed.rsbMap.index(glyph)
	delta, err := parsed.store.evaluateDelta(index.outer, index.inner, coordinates)
	if err != nil {
		return 0, fmt.Errorf("goheadless: HVAR right side bearing delta: %w", err)
	}
	result += delta
	if math.IsNaN(result) || math.IsInf(result, 0) {
		return 0, errors.New("goheadless: invalid HVAR-adjusted right side bearing")
	}
	return result, nil
}

// GlyphHorizontalSideBearingWithVariations returns the HVAR-adjusted left
// side bearing in design units. Unlike the legacy int16 metric API, the
// floating-point result preserves fractional ItemVariationStore deltas.
// This method evaluates HVAR data only; when HVAR or its optional LSB map is
// absent, it returns the static hmtx bearing. TrueType gvar phantom-point
// metrics remain available through GlyphHorizontalMetricsWithVariations.
func (f *FontContainer) GlyphHorizontalSideBearingWithVariations(glyph uint16, overrides map[string]float64) (float64, error) {
	_, bearing, err := f.GlyphHorizontalMetrics(glyph)
	if err != nil {
		return 0, err
	}
	hvarData, ok := f.Table("HVAR")
	if !ok {
		return float64(bearing), nil
	}
	axes, err := f.VariationAxes()
	if err != nil {
		return 0, fmt.Errorf("goheadless: HVAR requires valid fvar axes: %w", err)
	}
	coordinates, err := f.normalizedVariationCoordinatesInAxisOrder(overrides)
	if err != nil {
		return 0, err
	}
	parsed, err := parseHVARTable(hvarData, len(axes))
	if err != nil {
		return 0, err
	}
	// HVAR side-bearing variation data is optional, but unlike the
	// advance-width map it has no implicit glyph-index mapping.
	if parsed.lsbMap == nil {
		return float64(bearing), nil
	}
	index := parsed.lsbMap.index(glyph)
	delta, err := parsed.store.evaluateDelta(index.outer, index.inner, coordinates)
	if err != nil {
		return 0, fmt.Errorf("goheadless: HVAR left side bearing delta: %w", err)
	}
	adjusted := float64(bearing) + delta
	if math.IsNaN(adjusted) || math.IsInf(adjusted, 0) || adjusted < -32768 || adjusted > 32767 {
		return 0, errors.New("goheadless: invalid HVAR-adjusted left side bearing")
	}
	return adjusted, nil
}
