package goheadless

import (
	"encoding/binary"
	"errors"
	"fmt"
	"math"
)

type vvarTable struct {
	store *itemVariationStore
	maps [4]*deltaSetIndexMap
}

// parseVVARTable parses the VVAR 1.0 header and all four metric maps.
func parseVVARTable(data []byte, axisCount int) (*vvarTable, error) {
	if len(data) < 24 {
		return nil, errors.New("goheadless: truncated VVAR header")
	}
	if binary.BigEndian.Uint16(data[:2]) != 1 || binary.BigEndian.Uint16(data[2:4]) != 0 {
		return nil, errors.New("goheadless: unsupported VVAR version")
	}
	storeOffset := uint64(binary.BigEndian.Uint32(data[4:8]))
	mapOffsets := [4]uint64{
		uint64(binary.BigEndian.Uint32(data[8:12])),
		uint64(binary.BigEndian.Uint32(data[12:16])),
		uint64(binary.BigEndian.Uint32(data[16:20])),
		uint64(binary.BigEndian.Uint32(data[20:24])),
	}
	if storeOffset < 24 || storeOffset > uint64(len(data)-8) {
		return nil, errors.New("goheadless: invalid VVAR ItemVariationStore offset")
	}
	ranges := []variationStorageRange{{start: 0, end: 24, kind: variationRangeHeader}}
	var maps [4]*deltaSetIndexMap
	// Reuse decoded entries when independent metric slots point to the exact
	// same encoded map. Besides reflecting the shared storage, this avoids
	// multiplying allocations for legal aliases.
	type decodedMap struct {
		mapping *deltaSetIndexMap
		size int
	}
	// Reject map ranges that cross the Store boundary before decoding their
	// entries; malformed aliased bytes must not mask the structural overlap.
	if err := validateVariationMapStoreHeaderOverlap("VVAR", data, 24, storeOffset, mapOffsets[:]); err != nil {
		return nil, err
	}
	decodedMaps := make(map[uint64]decodedMap, 4)
	// If the Store signature itself is malformed, its extent cannot be used
	// to classify later sibling offsets. Decode those maps first so a bad map
	// is not hidden by the Store-format error. With a valid signature, maps
	// at/after the Store are deferred until overlap checks establish ownership.
	storeSignatureValid := binary.BigEndian.Uint16(data[int(storeOffset):int(storeOffset)+2]) == itemVariationStoreFormat
	for i, offset := range mapOffsets {
		if offset == 0 || (storeSignatureValid && offset >= storeOffset) {
			continue
		}
		if offset < 24 || offset > uint64(len(data)-4) {
			return nil, fmt.Errorf("goheadless: invalid VVAR DeltaSetIndexMap %d offset", i)
		}
		if data[int(offset)] != 0 {
			return nil, fmt.Errorf("goheadless: unsupported VVAR DeltaSetIndexMap %d format", i)
		}
		mapping, size, mapErr := parseDeltaSetIndexMap(data[int(offset):])
		if mapErr != nil {
			return nil, fmt.Errorf("goheadless: invalid VVAR DeltaSetIndexMap %d: %w", i, mapErr)
		}
		maps[i] = mapping
		decodedMaps[offset] = decodedMap{mapping: mapping, size: size}
		ranges = append(ranges, variationStorageRange{start: offset, end: offset + uint64(size), kind: variationRangeMap})
	}
	// Classify map offsets already inside the declared region payload before
	// interpreting aliased coordinate bytes as a DeltaSetIndexMap header.
	regionStart, regionEnd, rangeErr := itemVariationStoreRegionListRange(data[int(storeOffset):])
	if rangeErr != nil {
		return nil, errors.New("goheadless: invalid VVAR ItemVariationStore extent")
	}
	regionStartAbsolute := storeOffset + regionStart
	regionEndAbsolute := storeOffset + regionEnd
	for i, offset := range mapOffsets {
		if offset != 0 && offset >= regionStartAbsolute && offset < regionEndAbsolute {
			return nil, fmt.Errorf("goheadless: overlapping VVAR ItemVariationStore and DeltaSetIndexMap %d", i)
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
				return nil, fmt.Errorf("goheadless: overlapping VVAR ItemVariationStore and DeltaSetIndexMap %d", mapIndex)
			}
		}
	}
	itemDataRanges, itemDataErr := itemVariationStoreItemDataRanges(data[int(storeOffset):])
	if itemDataErr != nil {
		return nil, errors.New("goheadless: invalid VVAR ItemVariationStore extent")
	}
	for i, mapOffset := range mapOffsets {
		if mapOffset == 0 || mapOffset < storeOffset {
			continue
		}
		relativeOffset := mapOffset - storeOffset
		for _, itemRange := range itemDataRanges {
			if relativeOffset >= itemRange.start && relativeOffset < itemRange.end {
				return nil, fmt.Errorf("goheadless: overlapping VVAR ItemVariationStore and DeltaSetIndexMap %d", i)
			}
		}
	}
	for i, offset := range mapOffsets {
		if offset == 0 {
			continue
		}
		if offset < 24 || offset > uint64(len(data)-4) {
			return nil, fmt.Errorf("goheadless: invalid VVAR DeltaSetIndexMap %d offset", i)
		}
		if cached, ok := decodedMaps[offset]; ok {
			maps[i] = cached.mapping
			ranges = append(ranges, variationStorageRange{start: offset, end: offset + uint64(cached.size), kind: variationRangeMap})
			continue
		}
		// OpenType VVAR specifies DeltaSetIndexMap format 0 only. The
		// shared parser also supports format 1 for tables that permit it.
		if data[int(offset)] != 0 {
			return nil, fmt.Errorf("goheadless: unsupported VVAR DeltaSetIndexMap %d format", i)
		}
		mapping, size, mapErr := parseDeltaSetIndexMap(data[int(offset):])
		if mapErr != nil {
			return nil, fmt.Errorf("goheadless: invalid VVAR DeltaSetIndexMap %d: %w", i, mapErr)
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
			return nil, fmt.Errorf("goheadless: overlapping VVAR ItemVariationStore and DeltaSetIndexMap %d", i)
		}
	}
	// Determine the store's physical extent and reject sibling aliases before
	// decoding its potentially large region and delta allocations.
	storeLength, err := itemVariationStoreEncodedLength(data[int(storeOffset):])
	if err != nil || storeLength < 8 || uint64(storeLength) > uint64(len(data))-storeOffset {
		return nil, errors.New("goheadless: invalid VVAR ItemVariationStore extent")
	}
	ranges = append(ranges, variationStorageRange{start: storeOffset, end: storeOffset + uint64(storeLength), kind: variationRangeStore})
	if err := validateVariationStorageRanges("VVAR", ranges); err != nil {
		return nil, err
	}
	store, err := parseOpenTypeItemVariationStore(data[int(storeOffset):])
	if err != nil {
		return nil, fmt.Errorf("goheadless: invalid VVAR ItemVariationStore: %w", err)
	}
	if int(store.AxisCount) != axisCount {
		return nil, fmt.Errorf("goheadless: VVAR axis count %d does not match fvar axis count %d", store.AxisCount, axisCount)
	}
	for mapIndex, mapping := range maps {
		if mapping == nil {
			continue
		}
		for entryIndex, index := range mapping.entries {
			if int(index.outer) >= len(store.Data) || int(index.inner) >= len(store.Data[index.outer].Deltas) {
				return nil, fmt.Errorf("goheadless: VVAR DeltaSetIndexMap %d entry %d references missing delta set (%d, %d)", mapIndex, entryIndex, index.outer, index.inner)
			}
		}
	}
	return &vvarTable{store: store, maps: maps}, nil
}

func (v *vvarTable) delta(mapIndex int, glyph uint16, coordinates []float64) (float64, error) {
	if v == nil || v.store == nil || mapIndex < 0 || mapIndex >= len(v.maps) {
		return 0, errors.New("goheadless: invalid VVAR delta request")
	}
	// Advance-height variation data is required by VVAR and uses the
	// glyph ID as an implicit delta-set index when its map is absent.
	// Side-bearing and vertical-origin variation data are optional; when
	// their maps are absent there is no implicit mapping and no delta.
	if v.maps[mapIndex] == nil && mapIndex != 0 {
		return 0, nil
	}
	index := v.maps[mapIndex].index(glyph)
	return v.store.evaluateDelta(index.outer, index.inner, coordinates)
}

func (f *FontContainer) parsedVVAR(overrides map[string]float64) (*vvarTable, []float64, error) {
	data, ok := f.Table("VVAR")
	if !ok {
		return nil, nil, nil
	}
	axes, err := f.VariationAxes()
	if err != nil {
		return nil, nil, fmt.Errorf("goheadless: VVAR requires valid fvar axes: %w", err)
	}
	coordinates, err := f.normalizedVariationCoordinatesInAxisOrder(overrides)
	if err != nil {
		return nil, nil, err
	}
	parsed, err := parseVVARTable(data, len(axes))
	if err != nil {
		return nil, nil, err
	}
	return parsed, coordinates, nil
}

// GlyphVerticalMetricsWithVariations returns variation-aware vertical metrics
// in design units. VVAR is authoritative when present; otherwise TrueType
// simple/composite glyphs use gvar phantom points. Composite metrics follow USE_MY_METRICS. The static API remains unchanged.
func (f *FontContainer) GlyphVerticalMetricsWithVariations(glyph uint16, overrides map[string]float64) (float64, float64, error) {
	advance, bearing, err := f.GlyphVerticalMetrics(glyph)
	if err != nil {
		return 0, 0, err
	}
	parsed, coordinates, err := f.parsedVVAR(overrides)
	if err != nil {
		return 0, 0, err
	}
	if parsed == nil {
		if _, hasGVAR := f.Table("gvar"); !hasGVAR {
			return float64(advance), float64(bearing), nil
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
		return applyGvarVerticalPhantomMetrics(float64(advance), float64(bearing), base, varied, phantom)
	}
	advanceDelta, err := parsed.delta(0, glyph, coordinates)
	if err != nil {
		return 0, 0, fmt.Errorf("goheadless: VVAR advance height delta: %w", err)
	}
	bearingDelta, err := parsed.delta(1, glyph, coordinates)
	if err != nil {
		return 0, 0, fmt.Errorf("goheadless: VVAR top side bearing delta: %w", err)
	}
	adjustedAdvance := float64(advance) + advanceDelta
	adjustedBearing := float64(bearing) + bearingDelta
	if math.IsNaN(adjustedAdvance) || math.IsInf(adjustedAdvance, 0) || adjustedAdvance < 0 ||
		math.IsNaN(adjustedBearing) || math.IsInf(adjustedBearing, 0) ||
		adjustedBearing < -32768 || adjustedBearing > 32767 {
		return 0, 0, errors.New("goheadless: invalid VVAR-adjusted vertical metrics")
	}
	return adjustedAdvance, adjustedBearing, nil
}

// GlyphVerticalTopSideBearingWithVariations returns the VVAR-adjusted top
// side bearing in design units. Unlike the legacy int16 metric API, the
// floating-point result preserves fractional ItemVariationStore deltas.
// VVAR's top-side-bearing map is optional and has no implicit glyph-index
// mapping; when VVAR or that map is absent, the static vmtx bearing is returned.
func (f *FontContainer) GlyphVerticalTopSideBearingWithVariations(glyph uint16, overrides map[string]float64) (float64, error) {
	_, bearing, err := f.GlyphVerticalMetrics(glyph)
	if err != nil {
		return 0, err
	}
	parsed, coordinates, err := f.parsedVVAR(overrides)
	if err != nil {
		return 0, err
	}
	if parsed == nil || parsed.maps[1] == nil {
		return float64(bearing), nil
	}
	delta, err := parsed.delta(1, glyph, coordinates)
	if err != nil {
		return 0, fmt.Errorf("goheadless: VVAR top side bearing delta: %w", err)
	}
	adjusted := float64(bearing) + delta
	if math.IsNaN(adjusted) || math.IsInf(adjusted, 0) || adjusted < -32768 || adjusted > 32767 {
		return 0, errors.New("goheadless: invalid VVAR-adjusted top side bearing")
	}
	return adjusted, nil
}

// GlyphVerticalBottomSideBearingWithVariations returns the bottom side
// bearing in design units. Its static value is advanceHeight - topSideBearing
// - glyphHeight; VVAR's optional BottomSideBearing map adjusts that value
// directly. When VVAR is absent, TrueType GVAR phantom metrics and the varied
// outline height are used instead.
func (f *FontContainer) GlyphVerticalBottomSideBearingWithVariations(glyph uint16, overrides map[string]float64) (float64, error) {
	advance, topBearing, err := f.GlyphVerticalMetrics(glyph)
	if err != nil {
		return 0, err
	}
	glyphData, err := f.glyphData(glyph)
	if err != nil {
		return 0, err
	}
	var glyphHeight int64
	if len(glyphData) != 0 {
		if len(glyphData) < 10 {
			return 0, errors.New("goheadless: truncated glyph header for bottom side bearing")
		}
		yMin := int64(int16(binary.BigEndian.Uint16(glyphData[4:6])))
		yMax := int64(int16(binary.BigEndian.Uint16(glyphData[8:10])))
		if yMax < yMin {
			return 0, errors.New("goheadless: invalid glyph bounds for bottom side bearing")
		}
		glyphHeight = yMax - yMin
	}
	result := float64(advance) - float64(topBearing) - float64(glyphHeight)
	parsed, coordinates, err := f.parsedVVAR(overrides)
	if err != nil {
		return 0, err
	}
	if parsed == nil {
		if _, hasGVAR := f.Table("gvar"); !hasGVAR {
			return result, nil
		}
		variedAdvance, variedBearing, variationErr := f.GlyphVerticalMetricsWithVariations(glyph, overrides)
		if variationErr != nil {
			return 0, variationErr
		}
		variedOutline, variationErr := f.GlyphOutlineAtVariation(glyph, overrides)
		if variationErr != nil {
			return 0, variationErr
		}
		_, _, minY, maxY, hasBounds := glyphOutlineBounds(variedOutline)
		variedHeight := 0.0
		if hasBounds {
			variedHeight = float64(maxY) - float64(minY)
		}
		result = variedAdvance - variedBearing - variedHeight
		if math.IsNaN(result) || math.IsInf(result, 0) {
			return 0, errors.New("goheadless: invalid gvar-adjusted bottom side bearing")
		}
		return result, nil
	}
	if parsed.maps[2] == nil {
		return result, nil
	}
	delta, err := parsed.delta(2, glyph, coordinates)
	if err != nil {
		return 0, fmt.Errorf("goheadless: VVAR bottom side bearing delta: %w", err)
	}
	result += delta
	if math.IsNaN(result) || math.IsInf(result, 0) {
		return 0, errors.New("goheadless: invalid VVAR-adjusted bottom side bearing")
	}
	return result, nil
}

// GlyphVerticalOriginYWithVariations returns the VORG origin adjusted by the
// VVAR VerticalOrigin DeltaSetIndexMap when that map is present.
func (f *FontContainer) GlyphVerticalOriginYWithVariations(glyph uint16, overrides map[string]float64) (float64, error) {
	origin, err := f.GlyphVerticalOriginY(glyph)
	if err != nil {
		return 0, err
	}
	// VVAR vertical-origin mappings are not used for TrueType outlines.
	// Their instance origin is derived from the varied outline's yMax and
	// the top side bearing obtained from gvar phantom points.
	if _, hasGlyf := f.Table("glyf"); hasGlyf {
		_, topBearing, metricErr := f.GlyphVerticalMetricsWithVariations(glyph, overrides)
		if metricErr != nil {
			return 0, metricErr
		}
		outline, outlineErr := f.GlyphOutlineAtVariation(glyph, overrides)
		if outlineErr != nil {
			return 0, outlineErr
		}
		var yMax float64
		hasBounds := false
		for _, contour := range outline.Contours {
			for _, point := range contour {
				if !hasBounds || float64(point.Y) > yMax {
					yMax = float64(point.Y)
					hasBounds = true
				}
			}
		}
		// Empty or point-less outlines have no enumerable contour bounds.
		// Preserve the glyf header's validated yMax in that case rather than
		// silently treating the missing point set as a zero-height outline.
		if !hasBounds {
			glyphData, dataErr := f.glyphData(glyph)
			if dataErr != nil {
				return 0, dataErr
			}
			if len(glyphData) != 0 {
				if len(glyphData) < 10 {
					return 0, errors.New("goheadless: truncated glyph header for vertical origin")
				}
				yMin := int16(binary.BigEndian.Uint16(glyphData[4:6]))
				headerYMax := int16(binary.BigEndian.Uint16(glyphData[8:10]))
				if headerYMax < yMin {
					return 0, errors.New("goheadless: invalid glyph bounds for vertical origin")
				}
				yMax = float64(headerYMax)
			}
		}
		adjusted := yMax + topBearing
		if math.IsNaN(adjusted) || math.IsInf(adjusted, 0) {
			return 0, errors.New("goheadless: invalid gvar-adjusted vertical origin")
		}
		return adjusted, nil
	}
	parsed, coordinates, err := f.parsedVVAR(overrides)
	if err != nil || parsed == nil {
		return float64(origin), err
	}
	delta, err := parsed.delta(3, glyph, coordinates)
	if err != nil {
		return 0, fmt.Errorf("goheadless: VVAR vertical origin delta: %w", err)
	}
	adjusted := float64(origin) + delta
	if math.IsNaN(adjusted) || math.IsInf(adjusted, 0) || adjusted < -32768 || adjusted > 32767 {
		return 0, errors.New("goheadless: invalid VVAR-adjusted vertical origin")
	}
	return adjusted, nil
}
