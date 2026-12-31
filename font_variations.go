package goheadless

import (
	"encoding/binary"
	"fmt"
	"math"
	"math/big"
	"sort"
)

// deltaSetIndexMapEncodedLength validates the bounded map header and computes
// its encoded extent without allocating or decoding entries. Variation metric
// tables use this preflight to reject maps that cross into an ItemVariationStore
// before malformed entry payloads can obscure the structural overlap.
func deltaSetIndexMapEncodedLength(data []byte) (int, error) {
	return deltaSetIndexMapEncodedLengthWithLimit(data, maxDeltaSetIndexMapEntries)
}

// deltaSetIndexMapEncodedLengthWithLimit validates a DeltaSetIndexMap using
// the entry-count limit imposed by its consuming OpenType structure. HVAR/VVAR
// maps use the full 16-bit glyph-index domain. avar axis maps may contain
// unused trailing entries beyond fvar's axis count, so they use the same
// encoded-entry safety limit and validate store references only when consumed.
func deltaSetIndexMapEncodedLengthWithLimit(data []byte, maxEntries uint64) (int, error) {
	if len(data) < 4 {
		return 0, fmt.Errorf("goheadless: truncated DeltaSetIndexMap")
	}
	format, entryFormat := data[0], data[1]
	if format > 1 || entryFormat&0xc0 != 0 {
		return 0, fmt.Errorf("goheadless: unsupported DeltaSetIndexMap format or reserved bits")
	}
	entrySize := int((entryFormat>>4)&0x03) + 1
	innerBits := int(entryFormat&0x0f) + 1
	if innerBits > entrySize*8 {
		return 0, fmt.Errorf("goheadless: invalid DeltaSetIndexMap inner index bit count")
	}
	pos := 4
	var count uint64
	if format == 0 {
		count = uint64(binary.BigEndian.Uint16(data[2:4]))
	} else {
		if len(data) < 6 {
			return 0, fmt.Errorf("goheadless: truncated DeltaSetIndexMap format 1 count")
		}
		count = uint64(binary.BigEndian.Uint32(data[2:6]))
		pos = 6
	}
	if count == 0 || count > maxEntries || count > uint64((len(data)-pos)/entrySize) {
		return 0, fmt.Errorf("goheadless: invalid DeltaSetIndexMap entry count")
	}
	return pos + int(count)*entrySize, nil
}

// validateVariationMapStoreHeaderOverlap rejects DeltaSetIndexMaps whose
// encoded extent crosses into the ItemVariationStore, including maps whose
// headers begin before the store but whose count or entries alias its header.
// The caller validates the enclosing table header and Store offset first.
func validateVariationMapStoreHeaderOverlap(tag string, data []byte, tableHeaderSize int, storeOffset uint64, mapOffsets []uint64) error {
	storeDataCount := uint64(binary.BigEndian.Uint16(data[int(storeOffset)+6 : int(storeOffset)+8]))
	storeHeaderEnd := storeOffset + 8 + storeDataCount*4
	if storeHeaderEnd > uint64(len(data)) {
		return fmt.Errorf("goheadless: invalid %s ItemVariationStore header extent", tag)
	}
	for i, offset := range mapOffsets {
		if offset == 0 {
			continue
		}
		if offset >= storeOffset && offset < storeHeaderEnd {
			return fmt.Errorf("goheadless: overlapping %s ItemVariationStore and DeltaSetIndexMap %d", tag, i)
		}
		if offset < uint64(tableHeaderSize) || offset >= storeOffset {
			continue
		}
		// Every map needs at least four header bytes; format 1 needs six.
		// Check this before parsing the format so even an invalid format byte
		// cannot mask a header that physically crosses the Store boundary.
		minimumHeader := uint64(4)
		if offset < uint64(len(data)) && data[int(offset)] == 1 {
			minimumHeader = 6
		}
		if minimumHeader > storeOffset-offset {
			return fmt.Errorf("goheadless: overlapping %s ItemVariationStore and DeltaSetIndexMap %d", tag, i)
		}
		length, err := deltaSetIndexMapEncodedLength(data[int(offset):])
		if err != nil {
			return fmt.Errorf("goheadless: invalid %s DeltaSetIndexMap %d: %w", tag, i, err)
		}
		if uint64(length) > storeOffset-offset {
			return fmt.Errorf("goheadless: overlapping %s ItemVariationStore and DeltaSetIndexMap %d", tag, i)
		}
	}
	return nil
}

// itemVariationStoreEncodedLength returns the encoded byte extent of a validated
// ItemVariationStore. Callers use it to keep sibling structures from aliasing
// the store's physical storage.
func itemVariationStoreEncodedLength(data []byte) (int, error) {
	if len(data) < 8 {
		return 0, fmt.Errorf("goheadless: truncated ItemVariationStore")
	}
	if binary.BigEndian.Uint16(data[:2]) != itemVariationStoreFormat {
		return 0, fmt.Errorf("goheadless: unsupported ItemVariationStore format")
	}
	dataCount := int(binary.BigEndian.Uint16(data[6:8]))
	headerEnd := 8 + dataCount*4
	regionOffset := uint64(binary.BigEndian.Uint32(data[2:6]))
	if headerEnd > len(data) || regionOffset < uint64(headerEnd) || regionOffset > uint64(len(data)-4) {
		return 0, fmt.Errorf("goheadless: invalid ItemVariationStore extent")
	}
	regionStart := int(regionOffset)
	axisCount := uint64(binary.BigEndian.Uint16(data[regionStart : regionStart+2]))
	regionCount := uint64(binary.BigEndian.Uint16(data[regionStart+2 : regionStart+4]))
	if axisCount > uint64(maxVariationAxes) || regionCount >= uint64(maxVariationRegions) {
		return 0, fmt.Errorf("goheadless: invalid VariationRegionList dimensions")
	}
	decodedValues := uint64(dataCount) * 2
	regionValues := regionCount + regionCount*axisCount
	if regionValues > uint64(maxItemVariationStoreDecodedValues) ||
		decodedValues > uint64(maxItemVariationStoreDecodedValues)-regionValues {
		return 0, fmt.Errorf("goheadless: ItemVariationStore decoded value budget exceeded")
	}
	decodedValues += regionValues
	regionEnd := uint64(regionStart+4) + axisCount*regionCount*6
	if regionEnd > uint64(len(data)) {
		return 0, fmt.Errorf("goheadless: truncated VariationRegionList")
	}
	// Validate support coordinates during the lightweight extent pass.
	// This lets callers reject malformed region metadata before the full
	// decoder allocates one axis slice per region.
	for region := uint64(0); region < regionCount; region++ {
		for axis := uint64(0); axis < axisCount; axis++ {
			pos := uint64(regionStart+4) + (region*axisCount+axis)*6
			start := int16(binary.BigEndian.Uint16(data[int(pos):int(pos+2)]))
			peak := int16(binary.BigEndian.Uint16(data[int(pos+2):int(pos+4)]))
			end := int16(binary.BigEndian.Uint16(data[int(pos+4):int(pos+6)]))
			if !validVariationRegionSupport(start, peak, end) {
				return 0, fmt.Errorf("goheadless: invalid support coordinates in VariationRegion %d axis %d", region, axis)
			}
		}
	}
	type dataExtent struct {
		start, end uint64
		index      int
	}
	ranges := make([]dataExtent, 0, dataCount)
	end := regionEnd
	for i := 0; i < dataCount; i++ {
		offset := uint64(binary.BigEndian.Uint32(data[8+i*4 : 12+i*4]))
		if offset < uint64(headerEnd) || offset > uint64(len(data)-6) {
			return 0, fmt.Errorf("goheadless: invalid ItemVariationData extent")
		}
		if offset < regionEnd && offset+6 > uint64(regionStart) {
			return 0, fmt.Errorf("goheadless: ItemVariationData overlaps VariationRegionList")
		}
		pos := int(offset)
		itemCount := uint64(binary.BigEndian.Uint16(data[pos : pos+2]))
		wordRaw := binary.BigEndian.Uint16(data[pos+2 : pos+4])
		wordCount := uint64(wordRaw & 0x7fff)
		regionIndices := uint64(binary.BigEndian.Uint16(data[pos+4 : pos+6]))
		if wordCount > regionIndices {
			return 0, fmt.Errorf("goheadless: invalid ItemVariationData word count")
		}
		pos += 6
		indexBytes := regionIndices * 2
		if indexBytes > uint64(len(data)-pos) {
			return 0, fmt.Errorf("goheadless: truncated ItemVariationData indices")
		}
		for j := uint64(0); j < regionIndices; j++ {
			index := binary.BigEndian.Uint16(data[pos+int(j*2) : pos+int(j*2)+2])
			if uint64(index) >= regionCount {
				return 0, fmt.Errorf("goheadless: ItemVariationData references missing region %d", index)
			}
		}
		pos += int(indexBytes)
		itemValues := itemCount + regionIndices + itemCount*regionIndices
		if itemValues > uint64(maxItemVariationStoreDecodedValues) ||
			decodedValues > uint64(maxItemVariationStoreDecodedValues)-itemValues {
			return 0, fmt.Errorf("goheadless: ItemVariationStore decoded value budget exceeded")
		}
		decodedValues += itemValues
		rowBytes := wordCount*2 + (regionIndices - wordCount)
		if wordRaw&0x8000 != 0 {
			rowBytes = wordCount*4 + (regionIndices-wordCount)*2
		}
		total := itemCount * rowBytes
		if total > uint64(len(data)-pos) {
			return 0, fmt.Errorf("goheadless: truncated ItemVariationData rows")
		}
		dataEnd := uint64(pos) + total
		if offset < regionEnd && dataEnd > uint64(regionStart) {
			return 0, fmt.Errorf("goheadless: ItemVariationData overlaps VariationRegionList")
		}
		ranges = append(ranges, dataExtent{start: offset, end: dataEnd, index: i})
		if dataEnd > end {
			end = dataEnd
		}
	}
	sort.Slice(ranges, func(i, j int) bool {
		if ranges[i].start == ranges[j].start {
			return ranges[i].end < ranges[j].end
		}
		return ranges[i].start < ranges[j].start
	})
	for i := 1; i < len(ranges); i++ {
		if ranges[i].start < ranges[i-1].end {
			return 0, fmt.Errorf("goheadless: ItemVariationData %d overlaps ItemVariationData %d", ranges[i].index, ranges[i-1].index)
		}
	}
	return int(end), nil
}

// validateItemVariationStoreRegionIndices checks the semantic references in
// each ItemVariationData header before callers collapse extent failures into
// table-specific diagnostics. It performs bounded reads only and allocates
// no decoded variation data.
func validateItemVariationStoreRegionIndices(data []byte) error {
	if len(data) < 8 || binary.BigEndian.Uint16(data[:2]) != itemVariationStoreFormat {
		return fmt.Errorf("goheadless: invalid ItemVariationStore header")
	}
	dataCount := uint64(binary.BigEndian.Uint16(data[6:8]))
	headerEnd := uint64(8) + dataCount*4
	regionStart := uint64(binary.BigEndian.Uint32(data[2:6]))
	if headerEnd > uint64(len(data)) || regionStart < headerEnd || regionStart > uint64(len(data))-4 {
		return fmt.Errorf("goheadless: invalid ItemVariationStore extent")
	}
	axisCount := uint64(binary.BigEndian.Uint16(data[int(regionStart) : int(regionStart)+2]))
	regionCount := uint64(binary.BigEndian.Uint16(data[int(regionStart)+2 : int(regionStart)+4]))
	// Region-index validation is also a structural preflight: it must not
	// accept valid-looking ItemVariationData references when the referenced
	// VariationRegion axis records are physically truncated.
	regionEnd := regionStart + 4 + axisCount*regionCount*6
	if regionEnd > uint64(len(data)) {
		return fmt.Errorf("goheadless: truncated VariationRegionList")
	}
	for i := uint64(0); i < dataCount; i++ {
		offset := uint64(binary.BigEndian.Uint32(data[8+i*4 : 12+i*4]))
		if offset < headerEnd || offset > uint64(len(data))-6 {
			return fmt.Errorf("goheadless: invalid ItemVariationData extent")
		}
		if offset < regionEnd && offset+6 > regionStart {
			return fmt.Errorf("goheadless: ItemVariationData overlaps VariationRegionList")
		}
		indexCount := uint64(binary.BigEndian.Uint16(data[int(offset)+4 : int(offset)+6]))
		indicesStart := offset + 6
		indexBytes := indexCount * 2
		if indexBytes > uint64(len(data))-indicesStart {
			return fmt.Errorf("goheadless: truncated ItemVariationData indices")
		}
		indicesEnd := indicesStart + indexBytes
		if offset < regionEnd && indicesEnd > regionStart {
			return fmt.Errorf("goheadless: ItemVariationData overlaps VariationRegionList")
		}
		for j := uint64(0); j < indexCount; j++ {
			index := binary.BigEndian.Uint16(data[int(indicesStart+j*2):int(indicesStart+j*2+2)])
			if uint64(index) >= regionCount {
				return fmt.Errorf("goheadless: ItemVariationData references missing region %d", index)
			}
		}

		// This preflight validates the complete ItemVariationData payload,
		// not only its region references. LONG_WORDS changes both the wide
		// prefix and the narrow suffix to 32-bit and 16-bit values.
		itemCount := uint64(binary.BigEndian.Uint16(data[int(offset) : int(offset)+2]))
		wordRaw := binary.BigEndian.Uint16(data[int(offset)+2 : int(offset)+4])
		wordCount := uint64(wordRaw & 0x7fff)
		if wordCount > indexCount {
			return fmt.Errorf("goheadless: invalid ItemVariationData word count")
		}
		rowBytes := wordCount*2 + (indexCount - wordCount)
		if wordRaw&0x8000 != 0 {
			rowBytes = wordCount*4 + (indexCount-wordCount)*2
		}
		rowsStart := indicesEnd
		rowBytesTotal := itemCount * rowBytes
		if rowBytesTotal > uint64(len(data))-rowsStart {
			return fmt.Errorf("goheadless: truncated ItemVariationData rows")
		}
		// The enclosing table may contain a VariationRegionList immediately
		// after this child. Do not let those bytes complete a truncated delta
		// row: the ItemVariationData payload must end before the region list.
		rowsEnd := rowsStart + rowBytesTotal
		if offset < regionEnd && rowsEnd > regionStart {
			return fmt.Errorf("goheadless: ItemVariationData overlaps VariationRegionList")
		}
	}
	return nil
}

// itemVariationStoreRegionListRange returns the declared physical range of a
// store's VariationRegionList without interpreting its coordinate payload.
// Sibling structures can therefore be rejected as overlaps even when their
// bytes corrupt the region records and would make the full extent pass fail.
func itemVariationStoreRegionListRange(data []byte) (uint64, uint64, error) {
	if len(data) < 8 {
		return 0, 0, fmt.Errorf("goheadless: truncated ItemVariationStore")
	}
	if binary.BigEndian.Uint16(data[:2]) != itemVariationStoreFormat {
		return 0, 0, fmt.Errorf("goheadless: unsupported ItemVariationStore format")
	}
	dataCount := uint64(binary.BigEndian.Uint16(data[6:8]))
	headerEnd := uint64(8) + dataCount*4
	regionStart := uint64(binary.BigEndian.Uint32(data[2:6]))
	if headerEnd > uint64(len(data)) || regionStart < headerEnd || regionStart > uint64(len(data))-4 {
		return 0, 0, fmt.Errorf("goheadless: invalid ItemVariationStore extent")
	}
	// Even though this probe only returns the VariationRegionList range,
	// validate that every declared child begins after the complete fixed
	// header and offset array. Otherwise an aliased offset can make this
	// reader accept a malformed store that the full decoder rejects.
	for i := uint64(0); i < dataCount; i++ {
		offset := uint64(binary.BigEndian.Uint32(data[8+i*4 : 12+i*4]))
		if offset < headerEnd {
			return 0, 0, fmt.Errorf("goheadless: invalid ItemVariationData extent")
		}
	}
	axisCount := uint64(binary.BigEndian.Uint16(data[int(regionStart) : int(regionStart)+2]))
	regionCount := uint64(binary.BigEndian.Uint16(data[int(regionStart)+2 : int(regionStart)+4]))
	// This is an overlap-only probe. Do not apply semantic axis/region
	// limits here: a sibling map may occupy the region payload, and overlap
	// must take precedence over interpreting the aliased bytes as dimensions.
	// uint16 dimensions keep this multiplication safely within uint64.
	regionEnd := regionStart + 4 + axisCount*regionCount*6
	if regionEnd > uint64(len(data)) {
		return 0, 0, fmt.Errorf("goheadless: truncated VariationRegionList")
	}
	childRanges := make([]variationStorageRange, 0, int(dataCount))
	for i := uint64(0); i < dataCount; i++ {
		offset := uint64(binary.BigEndian.Uint32(data[8+i*4 : 12+i*4]))
		if offset < headerEnd || offset > uint64(len(data))-6 {
			return 0, 0, fmt.Errorf("goheadless: invalid ItemVariationData extent")
		}
		if offset < regionEnd && offset+6 > regionStart {
			return 0, 0, fmt.Errorf("goheadless: ItemVariationData overlaps VariationRegionList")
		}
		indexCount := uint64(binary.BigEndian.Uint16(data[int(offset)+4 : int(offset)+6]))
		indicesStart := offset + 6
		indexBytes := indexCount * 2
		if indexBytes > uint64(len(data))-indicesStart {
			return 0, 0, fmt.Errorf("goheadless: truncated ItemVariationData indices")
		}
		if offset < regionEnd && indicesStart+indexBytes > regionStart {
			return 0, 0, fmt.Errorf("goheadless: ItemVariationData overlaps VariationRegionList")
		}
		itemCount := uint64(binary.BigEndian.Uint16(data[int(offset) : int(offset)+2]))
		wordRaw := binary.BigEndian.Uint16(data[int(offset)+2 : int(offset)+4])
		wordCount := uint64(wordRaw & 0x7fff)
		if wordCount > indexCount {
			return 0, 0, fmt.Errorf("goheadless: invalid ItemVariationData word count")
		}
		rowBytes := wordCount*2 + (indexCount - wordCount)
		if wordRaw&0x8000 != 0 {
			rowBytes = wordCount*4 + (indexCount-wordCount)*2
		}
		rowsStart := indicesStart + indexBytes
		rowsLength := itemCount * rowBytes
		if rowsLength > uint64(len(data))-rowsStart {
			return 0, 0, fmt.Errorf("goheadless: truncated ItemVariationData rows")
		}
		rowsEnd := rowsStart + rowsLength
		if offset < regionEnd && rowsEnd > regionStart {
			return 0, 0, fmt.Errorf("goheadless: ItemVariationData overlaps VariationRegionList")
		}
		childRanges = append(childRanges, variationStorageRange{start: offset, end: rowsEnd, kind: variationRangeStore})
	}
	sort.Slice(childRanges, func(i, j int) bool {
		if childRanges[i].start == childRanges[j].start {
			return childRanges[i].end < childRanges[j].end
		}
		return childRanges[i].start < childRanges[j].start
	})
	// Compare each range against the furthest end reached so far. Comparing
	// only with the immediately preceding range misses a later interval that
	// is nested inside an earlier, longer child.
	maxEnd := uint64(0)
	for i := range childRanges {
		if i > 0 && childRanges[i].start < maxEnd {
			return 0, 0, fmt.Errorf("goheadless: overlapping ItemVariationData subtables")
		}
		if childRanges[i].end > maxEnd {
			maxEnd = childRanges[i].end
		}
	}
	return regionStart, regionEnd, nil
}

type variationStorageRangeKind uint8

const (
	variationRangeHeader variationStorageRangeKind = iota
	variationRangeStore
	variationRangeMap
)

type variationStorageRange struct {
	start, end uint64
	kind       variationStorageRangeKind
}

// itemVariationStoreItemDataRanges returns bounded physical ranges for each
// ItemVariationData subtable. It reads only the fixed subtable header and the
// encoded row dimensions needed to determine the end; it does not decode or
// allocate delta rows. This lets metric-table parsers identify a sibling map
// embedded in ItemVariationData before interpreting the aliased bytes as a map.
func itemVariationStoreItemDataRanges(data []byte) ([]variationStorageRange, error) {
	if len(data) < 8 || binary.BigEndian.Uint16(data[:2]) != itemVariationStoreFormat {
		return nil, fmt.Errorf("goheadless: invalid ItemVariationStore header")
	}
	dataCount := uint64(binary.BigEndian.Uint16(data[6:8]))
	headerEnd := uint64(8) + dataCount*4
	regionOffset := uint64(binary.BigEndian.Uint32(data[2:6]))
	if headerEnd > uint64(len(data)) || regionOffset < headerEnd || regionOffset > uint64(len(data))-4 {
		return nil, fmt.Errorf("goheadless: invalid ItemVariationStore extent")
	}
	axisCount := uint64(binary.BigEndian.Uint16(data[int(regionOffset) : int(regionOffset)+2]))
	regionCount := uint64(binary.BigEndian.Uint16(data[int(regionOffset)+2 : int(regionOffset)+4]))
	if axisCount > uint64(maxVariationAxes) || regionCount >= uint64(maxVariationRegions) {
		return nil, fmt.Errorf("goheadless: invalid VariationRegionList dimensions")
	}
	regionEnd := regionOffset + 4 + axisCount*regionCount*6
	if regionEnd > uint64(len(data)) {
		return nil, fmt.Errorf("goheadless: truncated VariationRegionList")
	}
	ranges := make([]variationStorageRange, 0, int(dataCount))
	for i := uint64(0); i < dataCount; i++ {
		offset := uint64(binary.BigEndian.Uint32(data[8+i*4 : 12+i*4]))
		if offset < headerEnd || offset > uint64(len(data))-6 {
			return nil, fmt.Errorf("goheadless: invalid ItemVariationData extent")
		}
		// Reject even a partial fixed-header intrusion before interpreting
		// VariationRegionList bytes as ItemVariationData dimensions.
		if offset < regionEnd && offset+6 > regionOffset {
			return nil, fmt.Errorf("goheadless: ItemVariationData overlaps VariationRegionList")
		}
		itemCount := uint64(binary.BigEndian.Uint16(data[int(offset) : int(offset)+2]))
		wordRaw := binary.BigEndian.Uint16(data[int(offset)+2 : int(offset)+4])
		wordCount := uint64(wordRaw & 0x7fff)
		regionIndices := uint64(binary.BigEndian.Uint16(data[int(offset)+4 : int(offset)+6]))
		if wordCount > regionIndices {
			return nil, fmt.Errorf("goheadless: invalid ItemVariationData word count")
		}
		indicesStart := offset + 6
		indexBytes := regionIndices * 2
		if indexBytes > uint64(len(data))-indicesStart {
			return nil, fmt.Errorf("goheadless: truncated ItemVariationData indices")
		}
		rowBytes := wordCount*2 + (regionIndices - wordCount)
		if wordRaw&0x8000 != 0 {
			rowBytes = wordCount*4 + (regionIndices-wordCount)*2
		}
		rowStart := indicesStart + indexBytes
		rowLength := itemCount * rowBytes
		if rowLength > uint64(len(data))-rowStart {
			return nil, fmt.Errorf("goheadless: truncated ItemVariationData rows")
		}
		end := rowStart + rowLength
		if offset < regionEnd && end > regionOffset {
			return nil, fmt.Errorf("goheadless: ItemVariationData overlaps VariationRegionList")
		}
		ranges = append(ranges, variationStorageRange{
			start: offset,
			end:   end,
			kind:  variationRangeStore,
		})
	}
	sort.Slice(ranges, func(i, j int) bool {
		if ranges[i].start == ranges[j].start {
			return ranges[i].end < ranges[j].end
		}
		return ranges[i].start < ranges[j].start
	})
	// Preserve the furthest end seen so nested child ranges cannot hide
	// behind a shorter immediately preceding interval.
	maxEnd := uint64(0)
	for i := range ranges {
		if i > 0 && ranges[i].start < maxEnd {
			return nil, fmt.Errorf("goheadless: overlapping ItemVariationData subtables")
		}
		if ranges[i].end > maxEnd {
			maxEnd = ranges[i].end
		}
	}
	return ranges, nil
}

// validateVariationStorageRanges allows exact aliases only between sibling
// DeltaSetIndexMaps. Headers, ItemVariationStores, and maps are distinct
// structures; partial overlaps and cross-structure aliases are always invalid.
func validateVariationStorageRanges(tableTag string, ranges []variationStorageRange) error {
	// Every range represents a non-empty encoded structure. Reject malformed
	// extents before sorting so empty or reversed intervals cannot disappear
	// from the overlap scan and accidentally make an invalid table acceptable.
	for _, current := range ranges {
		if current.start >= current.end {
			return fmt.Errorf("goheadless: invalid %s storage range", tableTag)
		}
	}
	for _, current := range ranges {
		switch current.kind {
		case variationRangeHeader, variationRangeStore, variationRangeMap:
		default:
			return fmt.Errorf("goheadless: invalid %s storage range kind", tableTag)
		}
	}
	// Work on a private copy so callers retain their declared range order.
	// Sorting reduces the overlap check from quadratic pairwise comparisons
	// to O(n log n) sorting plus a single linear scan.
	ordered := append([]variationStorageRange(nil), ranges...)
	sort.Slice(ordered, func(i, j int) bool {
		if ordered[i].start == ordered[j].start {
			return ordered[i].end < ordered[j].end
		}
		return ordered[i].start < ordered[j].start
	})

	var maxRange variationStorageRange
	maxEnd := uint64(0)
	for i, current := range ordered {
		if i > 0 && current.start < maxEnd {
			identicalMapStorage := current.start == maxRange.start &&
				current.end == maxRange.end &&
				current.kind == variationRangeMap && maxRange.kind == variationRangeMap
			if !identicalMapStorage {
				return fmt.Errorf("goheadless: overlapping %s header, ItemVariationStore, or DeltaSetIndexMap", tableTag)
			}
		}
		if i == 0 || current.end > maxEnd {
			maxEnd = current.end
			maxRange = current
		}
	}
	return nil
}

const (
	fvarHeaderSize = 16
	fvarAxisSize   = 20
	maxFvarAxes    = 64

	// Keep generic DeltaSetIndexMap decoding bounded while allowing avar maps
	// to contain unused entries beyond the number of fvar axes.
	maxDeltaSetIndexMapEntries = 1 << 16

	// Bound decoded ItemVariationStore allocations independently of the
	// encoded table size. Empty delta rows still allocate slice headers.
	maxItemVariationStoreDecodedValues = 1 << 20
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
	// The fvar 1.x record layout is prefix-compatible: later minor
	// revisions may append fields to axis and instance records. Keep the
	// major version strict, while accepting newer minor versions and using
	// the declared record sizes to skip extensions below.
	if major != 1 {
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
	if axisCount > maxFvarAxes {
		return nil, fmt.Errorf("goheadless: invalid fvar axis count %d", axisCount)
	}
	// OpenType specifies that an fvar table with no axes does not define a
	// functional variable font. Treat it as a static font and ignore all
	// variation-specific records and tables.
	if axisCount == 0 {
		return []FontVariationAxis{}, nil
	}
	// Minor-version revisions may append fields to variation records.
	// Read the fields defined by this version and skip any declared tail bytes.
	if axisSize < fvarAxisSize {
		return nil, fmt.Errorf("goheadless: invalid fvar axis record size %d", axisSize)
	}
	if minor == 0 && axisSize != fvarAxisSize {
		return nil, fmt.Errorf("goheadless: invalid fvar 1.0 axis record size %d", axisSize)
	}
	if axesOffset < fvarHeaderSize || axesOffset > len(table) {
		return nil, fmt.Errorf("goheadless: invalid fvar axes offset")
	}
	axesEnd := axesOffset + axisCount*axisSize
	if axesEnd < axesOffset || axesEnd > len(table) {
		return nil, fmt.Errorf("goheadless: truncated fvar axis records")
	}
	minimumInstanceRecordSize := 4 + axisCount*4
	if instanceCount > 0 {
		if instanceSize < minimumInstanceRecordSize {
			return nil, fmt.Errorf("goheadless: invalid fvar instance record size %d", instanceSize)
		}
		// fvar 1.0 permits exactly the coordinate payload plus its
		// four-byte header, optionally followed by a two-byte
		// PostScriptNameID. Compatible extension bytes are only defined
		// by later minor versions.
		if minor == 0 && instanceSize != minimumInstanceRecordSize &&
			instanceSize != minimumInstanceRecordSize+2 {
			return nil, fmt.Errorf("goheadless: invalid fvar 1.0 instance record size %d", instanceSize)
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
		nameID := binary.BigEndian.Uint16(record[18:20])
		if nameID <= 255 || nameID >= 32768 {
			return nil, fmt.Errorf("goheadless: invalid name ID %d for fvar axis %q", nameID, tag)
		}
		axis := FontVariationAxis{
			Tag:          tag,
			MinValue:     float64(int32(binary.BigEndian.Uint32(record[4:8]))) / 65536,
			DefaultValue: float64(int32(binary.BigEndian.Uint32(record[8:12]))) / 65536,
			MaxValue:     float64(int32(binary.BigEndian.Uint32(record[12:16]))) / 65536,
			Flags:        flags,
			NameID:       nameID,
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
		subfamilyNameID := binary.BigEndian.Uint16(record[0:2])
		if subfamilyNameID != 2 && subfamilyNameID != 17 && (subfamilyNameID <= 255 || subfamilyNameID >= 32768) {
			return nil, fmt.Errorf("goheadless: fvar instance %d has invalid subfamily name ID %d", i, subfamilyNameID)
		}
		if flags := binary.BigEndian.Uint16(record[2:4]); flags != 0 {
			return nil, fmt.Errorf("goheadless: fvar instance %d has nonzero reserved flags", i)
		}
		minimumInstanceRecordSize := 4 + len(axes)*4
		if instanceSize >= minimumInstanceRecordSize+2 {
			postScriptNameID := binary.BigEndian.Uint16(record[minimumInstanceRecordSize : minimumInstanceRecordSize+2])
			if postScriptNameID != 6 && postScriptNameID != 0xffff && (postScriptNameID <= 255 || postScriptNameID >= 32768) {
				return nil, fmt.Errorf("goheadless: fvar instance %d has invalid PostScript name ID %d", i, postScriptNameID)
			}
		}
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
// clamped to the axis range, then remapped through avar when present. Unknown
// tags and non-finite values are errors.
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
	if len(axes) == 0 {
		return normalized, nil
	}
	if err := f.applyAvarSegmentMaps(normalized, axes); err != nil {
		return nil, err
	}
	return normalized, nil
}

// avarSegmentPoint is one F2DOT14 input/output coordinate pair.
type avarSegmentPoint struct {
	from float64
	to   float64
}

// variationIndex identifies one delta set in an ItemVariationStore.
type variationIndex struct {
	outer uint16
	inner uint16
}

// parseOpenTypeDeltaSetIndexMap parses a DeltaSetIndexMap and returns its
// decoded entries and encoded size. The map is bounded by the caller's table.
func parseOpenTypeDeltaSetIndexMap(data []byte) ([]variationIndex, int, error) {
	if len(data) < 4 {
		return nil, 0, fmt.Errorf("goheadless: truncated avar axis index map")
	}
	encodedLength, err := deltaSetIndexMapEncodedLength(data)
	if err != nil {
		return nil, 0, err
	}
	format := data[0]
	entryFormat := data[1]
	if format > 1 || entryFormat&0xc0 != 0 {
		return nil, 0, fmt.Errorf("goheadless: unsupported avar axis index map format")
	}
	entrySize := int((entryFormat>>4)&0x03) + 1
	innerBits := uint(entryFormat&0x0f) + 1
	if innerBits > uint(entrySize*8) {
		return nil, 0, fmt.Errorf("goheadless: invalid avar axis index map inner bit count")
	}
	var count uint64
	headerSize := 4
	if format == 0 {
		count = uint64(binary.BigEndian.Uint16(data[2:4]))
	} else {
		if len(data) < 6 {
			return nil, 0, fmt.Errorf("goheadless: truncated avar axis index map count")
		}
		count = uint64(binary.BigEndian.Uint32(data[2:6]))
		headerSize = 6
	}

	entries := make([]variationIndex, int(count))
	var mask uint32
	if innerBits == 32 {
		mask = ^uint32(0)
	} else {
		mask = (uint32(1) << innerBits) - 1
	}
	for i := range entries {
		var packed uint32
		for j := 0; j < entrySize; j++ {
			packed = packed<<8 | uint32(data[headerSize+i*entrySize+j])
		}
		outer := packed >> innerBits
		inner := packed & mask
		if outer > 65535 || inner > 65535 {
			return nil, 0, fmt.Errorf("goheadless: avar axis index map entry %d exceeds VariationIndex range", i)
		}
		entries[i] = variationIndex{outer: uint16(outer), inner: uint16(inner)}
	}
	return entries, encodedLength, nil
}

// applyAvarSegmentMaps applies avar segment maps and, for version 2.0,
// cross-axis variation deltas. Fonts without avar retain identity coordinates.
func (f *FontContainer) applyAvarSegmentMaps(normalized map[string]float64, axes []FontVariationAxis) error {
	table, ok := f.Table("avar")
	if !ok {
		return nil
	}
	if len(axes) == 0 {
		return fmt.Errorf("goheadless: avar table requires fvar variation axes")
	}
	if len(table) < 8 {
		return fmt.Errorf("goheadless: truncated avar header")
	}
	major := binary.BigEndian.Uint16(table[0:2])
	minor := binary.BigEndian.Uint16(table[2:4])
	if (major != 1 && major != 2) || minor != 0 {
		return fmt.Errorf("goheadless: unsupported avar version %d.%d", major, minor)
	}
	if reserved := binary.BigEndian.Uint16(table[4:6]); reserved != 0 {
		return fmt.Errorf("goheadless: invalid avar reserved field")
	}
	segmentMapCount := int(binary.BigEndian.Uint16(table[6:8]))
	if (major == 1 && segmentMapCount != len(axes)) ||
		(major == 2 && segmentMapCount != 0 && segmentMapCount != len(axes)) {
		return fmt.Errorf("goheadless: avar axis segment map count %d does not match fvar axis count %d", segmentMapCount, len(axes))
	}
	cursor := 8
	maps := make([][]avarSegmentPoint, segmentMapCount)
	for axisIndex := 0; axisIndex < segmentMapCount; axisIndex++ {
		axis := axes[axisIndex]
		if cursor > len(table)-2 {
			return fmt.Errorf("goheadless: truncated avar segment map for axis %q", axis.Tag)
		}
		pointCount := int(binary.BigEndian.Uint16(table[cursor : cursor+2]))
		cursor += 2
		// An empty map means identity normalization for this axis. If a
		// map contains any records, OpenType requires the three identity
		// anchors (-1,-1), (0,0), and (1,1).
		if pointCount > 4096 || (pointCount != 0 && pointCount < 3) {
			return fmt.Errorf("goheadless: invalid avar segment map point count %d for axis %q", pointCount, axis.Tag)
		}
		if pointCount > (len(table)-cursor)/4 {
			return fmt.Errorf("goheadless: truncated avar segment map for axis %q", axis.Tag)
		}
		points := make([]avarSegmentPoint, pointCount)
		if pointCount == 0 {
			// An absent segment map leaves this axis unchanged.
			maps[axisIndex] = points
			continue
		}
		for i := 0; i < pointCount; i++ {
			from := float64(int16(binary.BigEndian.Uint16(table[cursor:cursor+2]))) / 16384
			to := float64(int16(binary.BigEndian.Uint16(table[cursor+2:cursor+4]))) / 16384
			cursor += 4
			if from < -1 || from > 1 || to < -1 || to > 1 {
				return fmt.Errorf("goheadless: avar coordinate outside [-1,1] for axis %q", axis.Tag)
			}
			points[i] = avarSegmentPoint{from: from, to: to}
		}
		// Validate the completed point array in a separate pass. Keeping the
		// ordering check independent of decoding avoids accidentally comparing
		// against an uninitialized predecessor when this parser is refactored.
		for i := 1; i < len(points); i++ {
			if points[i].from <= points[i-1].from {
				return fmt.Errorf("goheadless: unordered avar input coordinates for axis %q", axis.Tag)
			}
			if points[i].to < points[i-1].to {
				return fmt.Errorf("goheadless: non-monotonic avar output coordinates for axis %q", axis.Tag)
			}
		}
		if points[0] != (avarSegmentPoint{from: -1, to: -1}) ||
			points[pointCount-1] != (avarSegmentPoint{from: 1, to: 1}) {
			return fmt.Errorf("goheadless: avar segment map for axis %q is missing required endpoints", axis.Tag)
		}
		zeroFound := false
		for _, point := range points {
			if point.from == 0 {
				zeroFound = point.to == 0
				break
			}
		}
		if !zeroFound {
			return fmt.Errorf("goheadless: avar segment map for axis %q is missing identity origin", axis.Tag)
		}
		maps[axisIndex] = points
	}
	if segmentMapCount != 0 {
		for axisIndex, axis := range axes {
			coordinate, ok := normalized[axis.Tag]
			if !ok {
				return fmt.Errorf("goheadless: missing normalized coordinate for avar axis %q", axis.Tag)
			}
			points := maps[axisIndex]
			if len(points) == 0 {
				continue
			}
			mapped := points[len(points)-1].to
			for i := 1; i < len(points); i++ {
				if coordinate <= points[i].from {
					left, right := points[i-1], points[i]
					ratio := (coordinate - left.from) / (right.from - left.from)
					mapped = left.to + ratio*(right.to-left.to)
					break
				}
			}
			normalized[axis.Tag] = mapped
		}
	}
	if major == 1 {
		if cursor != len(table) {
			return fmt.Errorf("goheadless: unexpected trailing avar table data")
		}
		return nil
	}
	if cursor > len(table)-8 {
		return fmt.Errorf("goheadless: truncated avar 2.0 offsets")
	}
	axisIndexMapOffset := uint64(binary.BigEndian.Uint32(table[cursor : cursor+4]))
	varStoreOffset := uint64(binary.BigEndian.Uint32(table[cursor+4 : cursor+8]))
	tailEnd := uint64(cursor + 8)
	var axisIndices []variationIndex
	var axisMapEnd uint64
	axisMapParsed := false
	if axisIndexMapOffset != 0 && (axisIndexMapOffset < tailEnd || axisIndexMapOffset >= uint64(len(table))) {
		return fmt.Errorf("goheadless: avar axis index map offset out of bounds")
	}
	if varStoreOffset != 0 && (varStoreOffset < tailEnd || varStoreOffset > uint64(len(table)-8)) {
		return fmt.Errorf("goheadless: avar variation store offset out of bounds")
	}
	// Check the map's leading format byte before even measuring the store.
	// The full map parser below validates the remaining header and entries.
	if axisIndexMapOffset != 0 && table[int(axisIndexMapOffset)] > 1 {
		return fmt.Errorf("goheadless: unsupported avar axis index map format")
	}
	var storeData []byte
	var storeEnd uint64
	parseAxisIndexMap := func() error {
		if axisIndexMapOffset == 0 || axisMapParsed {
			return nil
		}
		entries, mapLength, err := parseOpenTypeDeltaSetIndexMap(table[int(axisIndexMapOffset):])
		if err != nil {
			return err
		}
		axisIndices = entries
		axisMapEnd = axisIndexMapOffset + uint64(mapLength)
		axisMapParsed = true
		return nil
	}
	// Decode the map first only when it physically precedes the store.
	// If the map offset points into a preceding store, parse the store's
	// lightweight encoded extent first so store bytes are never mistaken
	// for a DeltaSetIndexMap header.
	if axisIndexMapOffset != 0 && (varStoreOffset == 0 || axisIndexMapOffset < varStoreOffset) {
		if err := parseAxisIndexMap(); err != nil {
			return err
		}
		if varStoreOffset != 0 && varStoreOffset < axisMapEnd {
			return fmt.Errorf("goheadless: avar axis index map overlaps variation store")
		}
	}
	if axisIndexMapOffset != 0 && varStoreOffset != 0 &&
		axisIndexMapOffset >= varStoreOffset && axisIndexMapOffset-varStoreOffset < 8 {
		// The map points into the fixed ItemVariationStore header. Reject
		// this unambiguously before attempting to interpret those bytes as
		// either a complete store extent or a DeltaSetIndexMap header.
		return fmt.Errorf("goheadless: avar axis index map overlaps variation store")
	}
	if varStoreOffset != 0 {
		storeData = table[int(varStoreOffset):]
		storeLength, lengthErr := itemVariationStoreEncodedLength(storeData)
		if lengthErr != nil || storeLength < 8 || uint64(storeLength) > uint64(len(table))-varStoreOffset {
			return fmt.Errorf("goheadless: invalid avar variation store extent")
		}
		storeEnd = varStoreOffset + uint64(storeLength)
	}
	if axisIndexMapOffset != 0 && axisIndexMapOffset >= varStoreOffset && varStoreOffset != 0 {
		if axisIndexMapOffset < storeEnd {
			return fmt.Errorf("goheadless: avar axis index map overlaps variation store")
		}
		if err := parseAxisIndexMap(); err != nil {
			return err
		}
	}
	var store *itemVariationStore
	if varStoreOffset != 0 {
		var err error
		store, err = parseOpenTypeItemVariationStore(storeData)
		if err != nil {
			return fmt.Errorf("goheadless: invalid avar variation store: %w", err)
		}
		if int(store.AxisCount) != len(axes) {
			return fmt.Errorf("goheadless: avar variation store axis count %d does not match fvar axis count %d", store.AxisCount, len(axes))
		}
	}
	if varStoreOffset == 0 {
		return nil
	}
	coordinates := make([]float64, len(axes))
	variationCoordinates := make([]float64, len(axes))
	for i, axis := range axes {
		coordinate, ok := normalized[axis.Tag]
		if !ok {
			return fmt.Errorf("goheadless: missing normalized coordinate for avar axis %q", axis.Tag)
		}
		// HarfBuzz's 16.16 coordinate path rounds the intermediate avar
		// result to 16.16, then converts it to F2DOT14 for region evaluation.
		coordinates[i] = math.Round(coordinate*65536) / 65536
		variationCoordinates[i] = math.Round(coordinates[i]*16384) / 16384
	}
	for axisIndex, axis := range axes {
		index := variationIndex{outer: 0, inner: uint16(axisIndex)}
		if len(axisIndices) != 0 {
			mapIndex := axisIndex
			if mapIndex >= len(axisIndices) {
				mapIndex = len(axisIndices) - 1
			}
			index = axisIndices[mapIndex]
		}
		// DeltaSetIndexMap uses 0xFFFF/0xFFFF to indicate that an
		// item has no variation data. For avar 2.0 this axis therefore
		// keeps its intermediate coordinate unchanged.
		if index.outer == 0xffff && index.inner == 0xffff {
			continue
		}
		delta, err := store.evaluateDelta(index.outer, index.inner, variationCoordinates)
		if err != nil {
			return fmt.Errorf("goheadless: avar axis %q variation delta: %w", axis.Tag, err)
		}
		// ItemVariationStore interpolation consumes F2DOT14 coordinates,
		// but its resulting delta is added to the 16.16 intermediate value.
		// Convert the delta to 16.16 and round there; rounding it first to
		// a whole F2DOT14 unit would discard valid interpolation precision.
		mapped := coordinates[axisIndex] + math.Round(delta*4)/65536
		if mapped < -1 {
			mapped = -1
		} else if mapped > 1 {
			mapped = 1
		}
		normalized[axis.Tag] = mapped
	}
	return nil
}

const (
	itemVariationStoreFormat = 1
	maxVariationAxes         = 64
	maxVariationRegions      = 1 << 15
)

// variationRegionAxis stores one normalized F2DOT14 support region.
type variationRegionAxis struct {
	Start float64
	Peak  float64
	End   float64
}

// variationRegion describes the support region for one ItemVariationStore
// region index. Axis order follows the font's fvar axis order.
type variationRegion struct {
	Axes []variationRegionAxis
}

// itemVariationData contains the delta rows associated with a set of region
// indices. Deltas are retained as signed design-unit values.
type itemVariationData struct {
	RegionIndices []uint16
	Deltas        [][]int32
}

// itemVariationStore is the parsed GDEF ItemVariationStore used by
// VariationIndex references in GPOS Device tables.
type itemVariationStore struct {
	AxisCount uint16
	Regions   []variationRegion
	Data      []itemVariationData
}

func readVariationF2DOT14(data []byte, offset int) (float64, error) {
	if offset < 0 || offset > len(data)-2 {
		return 0, fmt.Errorf("goheadless: truncated ItemVariationStore F2DOT14 value")
	}
	return float64(int16(binary.BigEndian.Uint16(data[offset:offset+2]))) / 16384, nil
}

// validVariationRegionSupport applies the OpenType F2DOT14 domain and ordering
// constraints to one VariationRegion axis. Keep the raw-integer check shared
// by the extent preflight and the allocating decoder.
func validVariationRegionSupport(start, peak, end int16) bool {
	return start >= -16384 && start <= 16384 &&
		peak >= -16384 && peak <= 16384 &&
		end >= -16384 && end <= 16384 &&
		start <= peak && peak <= end
}

// parseOpenTypeItemVariationStore parses an OpenType ItemVariationStore
// including its VariationRegionList and ItemVariationData subtables.
func parseOpenTypeItemVariationStore(data []byte) (*itemVariationStore, error) {
	if len(data) < 8 {
		return nil, fmt.Errorf("goheadless: truncated ItemVariationStore header")
	}
	if binary.BigEndian.Uint16(data[:2]) != itemVariationStoreFormat {
		return nil, fmt.Errorf("goheadless: unsupported ItemVariationStore format")
	}
	regionOffset := uint64(binary.BigEndian.Uint32(data[2:6]))
	dataCount := int(binary.BigEndian.Uint16(data[6:8]))
	headerEnd := 8 + dataCount*4
	if headerEnd < 8 || headerEnd > len(data) {
		return nil, fmt.Errorf("goheadless: truncated ItemVariationStore data offsets")
	}
	if regionOffset < uint64(headerEnd) || regionOffset > uint64(len(data)-4) {
		return nil, fmt.Errorf("goheadless: invalid ItemVariationStore region list offset")
	}
	regionStart := int(regionOffset)
	axisCount := int(binary.BigEndian.Uint16(data[regionStart : regionStart+2]))
	regionCount := int(binary.BigEndian.Uint16(data[regionStart+2 : regionStart+4]))
	if axisCount > maxVariationAxes || regionCount >= maxVariationRegions {
		return nil, fmt.Errorf("goheadless: ItemVariationStore dimensions exceed limits")
	}
	// Bound the top-level region/axis and subtable-header allocations as
	// well as the delta rows accounted for below. A compact encoded region
	// list can otherwise expand into many separately allocated axis slices.
	decodedValues := uint64(dataCount) * 2
	regionValues := uint64(regionCount) + uint64(regionCount)*uint64(axisCount)
	if regionValues > uint64(maxItemVariationStoreDecodedValues) || decodedValues > uint64(maxItemVariationStoreDecodedValues)-regionValues {
		return nil, fmt.Errorf("goheadless: ItemVariationStore decoded value budget exceeded")
	}
	decodedValues += regionValues
	regionBytes := uint64(regionCount) * uint64(axisCount) * 6
	regionEnd := uint64(regionStart+4) + regionBytes
	if regionEnd > uint64(len(data)) {
		return nil, fmt.Errorf("goheadless: truncated VariationRegionList")
	}
	// Preflight every ItemVariationData extent before allocating decoded
	// region axes or delta rows. Invalid offsets into the region list or
	// another subtable must be rejected before any large decoded allocations.
	type variationDataRange struct {
		start, end uint64
		index      int
	}
	dataRanges := make([]variationDataRange, 0, dataCount)
	for i := 0; i < dataCount; i++ {
		offset := uint64(binary.BigEndian.Uint32(data[8+i*4 : 12+i*4]))
		if offset < uint64(headerEnd) || offset > uint64(len(data)-6) {
			return nil, fmt.Errorf("goheadless: invalid ItemVariationData offset %d", i)
		}
		// Even a truncated ItemVariationData header is an overlap when
		// its first bytes intrude into the VariationRegionList. Detect that
		// before interpreting region bytes as a subtable header.
		if offset < regionEnd && offset+6 > uint64(regionStart) {
			return nil, fmt.Errorf("goheadless: ItemVariationData %d overlaps VariationRegionList", i)
		}
		pos := int(offset)
		itemCount := uint64(binary.BigEndian.Uint16(data[pos : pos+2]))
		wordDeltaCountRaw := binary.BigEndian.Uint16(data[pos+2 : pos+4])
		longWords := wordDeltaCountRaw&0x8000 != 0
		wordDeltaCount := uint64(wordDeltaCountRaw & 0x7fff)
		regionIndexCount := uint64(binary.BigEndian.Uint16(data[pos+4 : pos+6]))
		if wordDeltaCount > regionIndexCount {
			return nil, fmt.Errorf("goheadless: ItemVariationData word delta count exceeds region count")
		}
		indicesEnd := offset + 6 + regionIndexCount*2
		if indicesEnd > uint64(len(data)) {
			return nil, fmt.Errorf("goheadless: truncated ItemVariationData region indices")
		}
		// Validate all region references before allocating the decoded
		// VariationRegion axis slices.
		for j := uint64(0); j < regionIndexCount; j++ {
			index := binary.BigEndian.Uint16(data[int(offset+6+j*2):int(offset+8+j*2)])
			if int(index) >= regionCount {
				return nil, fmt.Errorf("goheadless: ItemVariationData references missing region %d", index)
			}
		}
		var rowBytes uint64
		if longWords {
			rowBytes = wordDeltaCount*4 + (regionIndexCount-wordDeltaCount)*2
		} else {
			rowBytes = wordDeltaCount*2 + (regionIndexCount - wordDeltaCount)
		}
		if itemCount != 0 && rowBytes > (uint64(len(data))-indicesEnd)/itemCount {
			return nil, fmt.Errorf("goheadless: truncated ItemVariationData delta rows")
		}
		dataEnd := indicesEnd + itemCount*rowBytes
		if offset < regionEnd && dataEnd > uint64(regionStart) {
			return nil, fmt.Errorf("goheadless: ItemVariationData %d overlaps VariationRegionList", i)
		}
		itemValues := itemCount + regionIndexCount + itemCount*regionIndexCount
		if itemValues > uint64(maxItemVariationStoreDecodedValues) || decodedValues > uint64(maxItemVariationStoreDecodedValues)-itemValues {
			return nil, fmt.Errorf("goheadless: ItemVariationStore decoded value budget exceeded")
		}
		decodedValues += itemValues
		dataRanges = append(dataRanges, variationDataRange{start: offset, end: dataEnd, index: i})
	}
	// Physical subtable order is independent of offset-table order.
	sort.Slice(dataRanges, func(i, j int) bool {
		if dataRanges[i].start == dataRanges[j].start {
			return dataRanges[i].end < dataRanges[j].end
		}
		return dataRanges[i].start < dataRanges[j].start
	})
	for i := 1; i < len(dataRanges); i++ {
		previous, current := dataRanges[i-1], dataRanges[i]
		if current.start < previous.end {
			return nil, fmt.Errorf("goheadless: ItemVariationData %d overlaps ItemVariationData %d", current.index, previous.index)
		}
	}
	store := &itemVariationStore{AxisCount: uint16(axisCount), Regions: make([]variationRegion, regionCount), Data: make([]itemVariationData, dataCount)}
	cursor := regionStart + 4
	for regionIndex := 0; regionIndex < regionCount; regionIndex++ {
		region := variationRegion{Axes: make([]variationRegionAxis, axisCount)}
		for axisIndex := 0; axisIndex < axisCount; axisIndex++ {
			startRaw := int16(binary.BigEndian.Uint16(data[cursor : cursor+2]))
			peakRaw := int16(binary.BigEndian.Uint16(data[cursor+2 : cursor+4]))
			endRaw := int16(binary.BigEndian.Uint16(data[cursor+4 : cursor+6]))
			if !validVariationRegionSupport(startRaw, peakRaw, endRaw) {
				return nil, fmt.Errorf("goheadless: invalid support coordinates in VariationRegion %d axis %d", regionIndex, axisIndex)
			}
			start := float64(startRaw) / 16384
			peak := float64(peakRaw) / 16384
			end := float64(endRaw) / 16384
			cursor += 6
			region.Axes[axisIndex] = variationRegionAxis{Start: start, Peak: peak, End: end}
		}
		store.Regions[regionIndex] = region
	}

	for i := 0; i < dataCount; i++ {
		offset := uint64(binary.BigEndian.Uint32(data[8+i*4 : 12+i*4]))
		if offset < uint64(headerEnd) || offset > uint64(len(data)-6) {
			return nil, fmt.Errorf("goheadless: invalid ItemVariationData offset %d", i)
		}
		pos := int(offset)
		itemCount := int(binary.BigEndian.Uint16(data[pos : pos+2]))
		wordDeltaCountRaw := binary.BigEndian.Uint16(data[pos+2 : pos+4])
		longWords := wordDeltaCountRaw&0x8000 != 0
		wordDeltaCount := int(wordDeltaCountRaw & 0x7fff)
		regionIndexCount := int(binary.BigEndian.Uint16(data[pos+4 : pos+6]))
		if wordDeltaCount > regionIndexCount {
			return nil, fmt.Errorf("goheadless: ItemVariationData word delta count exceeds region count")
		}
		indicesEnd := uint64(pos+6) + uint64(regionIndexCount)*2
		if indicesEnd > uint64(len(data)) {
			return nil, fmt.Errorf("goheadless: truncated ItemVariationData region indices")
		}
		entry := itemVariationData{RegionIndices: make([]uint16, regionIndexCount), Deltas: make([][]int32, itemCount)}
		for j := 0; j < regionIndexCount; j++ {
			entry.RegionIndices[j] = binary.BigEndian.Uint16(data[pos+6+j*2 : pos+8+j*2])
		}
		rowBytes := 0
		if longWords {
			rowBytes = wordDeltaCount*4 + (regionIndexCount-wordDeltaCount)*2
		} else {
			rowBytes = wordDeltaCount*2 + (regionIndexCount - wordDeltaCount)
		}
		remaining := len(data) - int(indicesEnd)
		if itemCount != 0 && rowBytes > remaining/itemCount {
			return nil, fmt.Errorf("goheadless: truncated ItemVariationData delta rows")
		}
		pos = int(indicesEnd)
		for row := 0; row < itemCount; row++ {
			deltas := make([]int32, regionIndexCount)
			for column := 0; column < regionIndexCount; column++ {
				if longWords {
					if column < wordDeltaCount {
						deltas[column] = int32(binary.BigEndian.Uint32(data[pos : pos+4]))
						pos += 4
					} else {
						deltas[column] = int32(int16(binary.BigEndian.Uint16(data[pos : pos+2])))
						pos += 2
					}
				} else if column < wordDeltaCount {
					deltas[column] = int32(int16(binary.BigEndian.Uint16(data[pos : pos+2])))
					pos += 2
				} else {
					deltas[column] = int32(int8(data[pos]))
					pos++
				}
			}
			entry.Deltas[row] = deltas
		}
		store.Data[i] = entry
	}
	return store, nil
}

// variationRegionScalar evaluates one support region against normalized
// fvar coordinates. A zero peak means that axis does not participate.
func variationRegionScalar(region variationRegion, coordinates []float64) (float64, error) {
	if len(coordinates) != len(region.Axes) {
		return 0, fmt.Errorf("goheadless: variation coordinate count %d does not match region axis count %d", len(coordinates), len(region.Axes))
	}
	// Validate the complete region before allowing an out-of-support axis to
	// short-circuit evaluation. Otherwise malformed later axes can be hidden
	// by an earlier coordinate that already produces a zero scalar.
	for i, axis := range region.Axes {
		coordinate := coordinates[i]
		if math.IsNaN(coordinate) || math.IsInf(coordinate, 0) || coordinate < -1 || coordinate > 1 {
			return 0, fmt.Errorf("goheadless: invalid normalized variation coordinate at axis %d", i)
		}
		if math.IsNaN(axis.Start) || math.IsInf(axis.Start, 0) ||
			math.IsNaN(axis.Peak) || math.IsInf(axis.Peak, 0) ||
			math.IsNaN(axis.End) || math.IsInf(axis.End, 0) ||
			axis.Start < -1 || axis.Start > 1 ||
			axis.Peak < -1 || axis.Peak > 1 ||
			axis.End < -1 || axis.End > 1 ||
			axis.Start > axis.Peak || axis.Peak > axis.End {
			return 0, fmt.Errorf("goheadless: invalid variation support coordinates at axis %d", i)
		}
	}

	scalar := 1.0
	for i, axis := range region.Axes {
		coordinate := coordinates[i]
		// A non-zero peak cannot describe a support region whose start
		// and end straddle the normalized origin. OpenType treats that axis
		// definition as invalid for scalar evaluation and ignores the axis,
		// rather than interpolating across zero.
		if axis.Peak == 0 || axis.Start < 0 && axis.End > 0 {
			continue
		}
		if coordinate < axis.Start || coordinate > axis.End {
			return 0, nil
		}
		axisScalar := 1.0
		if coordinate < axis.Peak {
			if axis.Peak == axis.Start {
				return 0, nil
			}
			axisScalar = (coordinate - axis.Start) / (axis.Peak - axis.Start)
		} else if coordinate > axis.Peak {
			if axis.End == axis.Peak {
				return 0, nil
			}
			axisScalar = (axis.End - coordinate) / (axis.End - axis.Peak)
		}
		if axisScalar <= 0 {
			return 0, nil
		}
		scalar *= axisScalar
	}
	return scalar, nil
}

// variationRegionScalarExact recomputes a scalar whose float64 product
// underflowed. Keeping the product in big.Float matters because a later
// int32 delta can scale that otherwise-unrepresentable scalar back into the
// float64 subnormal range.
func variationRegionScalarExact(region variationRegion, coordinates []float64) (*big.Float, error) {
	zero := new(big.Float).SetPrec(exactFloat64SumPrecision).SetMode(big.ToNearestEven)
	if len(coordinates) != len(region.Axes) {
		return nil, fmt.Errorf("goheadless: variation coordinate count %d does not match region axis count %d", len(coordinates), len(region.Axes))
	}
	for i, axis := range region.Axes {
		coordinate := coordinates[i]
		if math.IsNaN(coordinate) || math.IsInf(coordinate, 0) || coordinate < -1 || coordinate > 1 {
			return nil, fmt.Errorf("goheadless: invalid normalized variation coordinate at axis %d", i)
		}
		if math.IsNaN(axis.Start) || math.IsInf(axis.Start, 0) ||
			math.IsNaN(axis.Peak) || math.IsInf(axis.Peak, 0) ||
			math.IsNaN(axis.End) || math.IsInf(axis.End, 0) ||
			axis.Start < -1 || axis.Start > 1 ||
			axis.Peak < -1 || axis.Peak > 1 ||
			axis.End < -1 || axis.End > 1 ||
			axis.Start > axis.Peak || axis.Peak > axis.End {
			return nil, fmt.Errorf("goheadless: invalid variation support coordinates at axis %d", i)
		}
	}

	scalar := new(big.Float).SetPrec(exactFloat64SumPrecision).SetMode(big.ToNearestEven).SetFloat64(1)
	for i, axis := range region.Axes {
		coordinate := coordinates[i]
		if axis.Peak == 0 || axis.Start < 0 && axis.End > 0 {
			continue
		}
		if coordinate < axis.Start || coordinate > axis.End {
			return zero, nil
		}
		axisScalar := 1.0
		if coordinate < axis.Peak {
			if axis.Peak == axis.Start {
				return zero, nil
			}
			axisScalar = (coordinate - axis.Start) / (axis.Peak - axis.Start)
		} else if coordinate > axis.Peak {
			if axis.End == axis.Peak {
				return zero, nil
			}
			axisScalar = (axis.End - coordinate) / (axis.End - axis.Peak)
		}
		if axisScalar <= 0 {
			return zero, nil
		}
		var factor big.Float
		factor.SetPrec(exactFloat64SumPrecision).SetMode(big.ToNearestEven).SetFloat64(axisScalar)
		scalar.Mul(scalar, &factor)
	}
	return scalar, nil
}

// evaluateDelta returns the interpolated design-unit delta identified by an
// ItemVariationStore outer/inner index pair.
func validateNormalizedVariationCoordinates(axisCount uint16, coordinates []float64) error {
	if len(coordinates) != int(axisCount) {
		return fmt.Errorf("goheadless: variation coordinate count %d does not match ItemVariationStore axis count %d", len(coordinates), axisCount)
	}
	for axisIndex, coordinate := range coordinates {
		if math.IsNaN(coordinate) || math.IsInf(coordinate, 0) || coordinate < -1 || coordinate > 1 {
			return fmt.Errorf("goheadless: invalid normalized variation coordinate at axis %d", axisIndex)
		}
	}
	return nil
}

func (store *itemVariationStore) evaluateDelta(outerIndex, innerIndex uint16, coordinates []float64) (float64, error) {
	if store == nil {
		return 0, fmt.Errorf("goheadless: missing ItemVariationStore")
	}
	if int(outerIndex) >= len(store.Data) {
		return 0, fmt.Errorf("goheadless: VariationIndex outer index %d out of range", outerIndex)
	}
	data := store.Data[outerIndex]
	if int(innerIndex) >= len(data.Deltas) {
		return 0, fmt.Errorf("goheadless: VariationIndex inner index %d out of range", innerIndex)
	}
	if err := validateNormalizedVariationCoordinates(store.AxisCount, coordinates); err != nil {
		return 0, fmt.Errorf("goheadless: ItemVariationData outer index %d inner index %d coordinates: %w", outerIndex, innerIndex, err)
	}
	var result, compensation float64
	var compensationCompensation, compensationTerm big.Float
	compensationCompensationInitialized := false
	if len(data.Deltas[innerIndex]) != len(data.RegionIndices) {
		return 0, fmt.Errorf("goheadless: ItemVariationData outer index %d inner index %d delta row has %d values for %d region indices", outerIndex, innerIndex, len(data.Deltas[innerIndex]), len(data.RegionIndices))
	}
	for i, regionIndex := range data.RegionIndices {
		if int(regionIndex) >= len(store.Regions) {
			return 0, fmt.Errorf("goheadless: ItemVariationData region index %d out of range (outer index %d inner index %d region slot %d)", regionIndex, outerIndex, innerIndex, i)
		}
		scalar, err := variationRegionScalar(store.Regions[regionIndex], coordinates)
		if err != nil {
			return 0, fmt.Errorf("goheadless: ItemVariationData outer index %d inner index %d region index %d slot %d: %w", outerIndex, innerIndex, regionIndex, i, err)
		}
		delta := float64(data.Deltas[innerIndex][i])
		if scalar == 0 && delta != 0 {
			// A multi-axis scalar can underflow before multiplication by the
			// int32 delta, even when the final contribution is representable.
			// Recover that contribution directly into the exact residual sum.
			exactScalar, err := variationRegionScalarExact(store.Regions[regionIndex], coordinates)
			if err != nil {
				return 0, fmt.Errorf("goheadless: ItemVariationData outer index %d inner index %d region index %d slot %d: %w", outerIndex, innerIndex, regionIndex, i, err)
			}
			if exactScalar.Sign() != 0 {
				var exactContribution big.Float
				exactContribution.SetPrec(exactFloat64SumPrecision).SetMode(big.ToNearestEven).SetInt64(int64(data.Deltas[innerIndex][i]))
				exactContribution.Mul(&exactContribution, exactScalar)
				if !compensationCompensationInitialized {
					compensationCompensation.SetPrec(exactFloat64SumPrecision).SetMode(big.ToNearestEven).Set(&exactContribution)
					compensationTerm.SetPrec(exactFloat64SumPrecision).SetMode(big.ToNearestEven)
					compensationCompensationInitialized = true
				} else {
					compensationCompensation.Add(&compensationCompensation, &exactContribution)
				}
				continue
			}
		}
		contribution := delta * scalar
		productCorrection := math.FMA(delta, scalar, -contribution)
		if productCorrection != 0 {
			// Preserve the multiplication residual as well as the subsequent
			// summation residual; otherwise a rounded product can land exactly
			// on a midpoint and discard a residual that decides the final tie.
			if !compensationCompensationInitialized {
				compensationCompensation.SetPrec(exactFloat64SumPrecision).
					SetMode(big.ToNearestEven).
					SetFloat64(productCorrection)
				compensationTerm.SetPrec(exactFloat64SumPrecision).SetMode(big.ToNearestEven)
				compensationCompensationInitialized = true
			} else {
				compensationTerm.SetFloat64(productCorrection)
				compensationCompensation.Add(&compensationCompensation, &compensationTerm)
			}
		}
		next := result + contribution
		var correction float64
		if math.Abs(result) >= math.Abs(contribution) {
			correction = (result - next) + contribution
		} else {
			correction = (contribution - next) + result
		}
		nextCompensation := compensation + correction
		var compensationCorrection float64
		if math.Abs(compensation) >= math.Abs(correction) {
			compensationCorrection = (compensation - nextCompensation) + correction
		} else {
			compensationCorrection = (correction - nextCompensation) + compensation
		}
		if compensationCorrection != 0 {
			// A float64 accumulator can lose a low-order residual when later
			// correction terms cancel its rounded high part. Accumulate product
			// and summation residuals exactly; 2200 bits cover 65,535 float64
			// terms across the complete normal/subnormal exponent range.
			if !compensationCompensationInitialized {
				compensationCompensation.SetPrec(exactFloat64SumPrecision).
					SetMode(big.ToNearestEven).
					SetFloat64(compensationCorrection)
				compensationTerm.SetPrec(exactFloat64SumPrecision).SetMode(big.ToNearestEven)
				compensationCompensationInitialized = true
			} else {
				compensationTerm.SetFloat64(compensationCorrection)
				compensationCompensation.Add(&compensationCompensation, &compensationTerm)
			}
		}
		compensation = nextCompensation
		result = next
	}
	if !compensationCompensationInitialized || compensationCompensation.Sign() == 0 {
		return result + compensation, nil
	}
	return exactFloat64Sum(result, compensation, &compensationCompensation), nil
}

// exactFloat64Sum rounds the exact sum of two float64 accumulators and
// the exact multi-term second-level correction accumulator once. The
// precision covers up to 131,070 product/summation residual terms plus
// the two final accumulators across the full normal/subnormal exponent span.
const exactFloat64SumPrecision = 2200

func exactFloat64Sum(a, b float64, correction *big.Float) float64 {
	// Preserve negative zero only when every exact-zero input is negative.
	// Exact cancellation of nonzero terms (or mixed-signed zero terms) rounds
	// to positive zero under the nearest-even summation semantics used here.
	if a == 0 && b == 0 && correction.Sign() == 0 {
		if math.Signbit(a) && math.Signbit(b) && correction.Signbit() {
			return math.Copysign(0, -1)
		}
		return 0
	}
	var sum, term big.Float
	sum.SetPrec(exactFloat64SumPrecision).SetMode(big.ToNearestEven).SetFloat64(a)
	term.SetPrec(exactFloat64SumPrecision).SetMode(big.ToNearestEven).SetFloat64(b)
	sum.Add(&sum, &term)
	sum.Add(&sum, correction)
	return roundExactFloat64Sum(&sum)
}

// roundExactFloat64Sum converts an exact sum to float64. math/big.Float's
// Float64 conversion does not correctly round every subnormal midpoint, so
// handle that narrow exponent range as an integer number of 2^-1074 units.
func roundExactFloat64Sum(sum *big.Float) float64 {
	if sum.Sign() == 0 {
		if sum.Signbit() {
			return math.Copysign(0, -1)
		}
		return 0
	}
	var mantissa big.Float
	if exponent := sum.MantExp(&mantissa); exponent <= -1022 {
		rational, _ := sum.Rat(nil)
		negative := rational.Sign() < 0
		numerator := new(big.Int).Abs(rational.Num())
		numerator.Lsh(numerator, 1074)

		units, remainder := new(big.Int), new(big.Int)
		units.QuoRem(numerator, rational.Denom(), remainder)
		twiceRemainder := new(big.Int).Lsh(remainder, 1)
		comparison := twiceRemainder.Cmp(rational.Denom())
		if comparison > 0 || comparison == 0 && units.Bit(0) == 1 {
			units.Add(units, big.NewInt(1))
		}

		bits := units.Uint64()
		if negative {
			bits |= uint64(1) << 63
		}
		return math.Float64frombits(bits)
	}
	result, _ := sum.Float64()
	return result
}

// normalizedVariationCoordinatesInAxisOrder returns normalized coordinates in
// the exact fvar axis order required by ItemVariationStore region vectors.
func (f *FontContainer) normalizedVariationCoordinatesInAxisOrder(overrides map[string]float64) ([]float64, error) {
	axes, err := f.VariationAxes()
	if err != nil {
		return nil, err
	}
	normalized, err := f.NormalizeVariationCoordinates(overrides)
	if err != nil {
		return nil, err
	}
	coordinates := make([]float64, len(axes))
	for i, axis := range axes {
		coordinate, ok := normalized[axis.Tag]
		if !ok {
			return nil, fmt.Errorf("goheadless: missing normalized coordinate for fvar axis %q", axis.Tag)
		}
		coordinates[i] = coordinate
	}
	return coordinates, nil
}
