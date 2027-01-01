package goheadless

import (
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"math/bits"
	"slices"
	"sort"
)

// gposPairAdjustment contains the scalar positioning values from both
// ValueRecords in a PairPos pair, together with their corresponding
// Device/VariationIndex references. The first record occupies Device slots
// 0–3 and the second record occupies slots 4–7.
type gposPairAdjustment struct {
	XPlacement       int16
	YPlacement       int16
	XAdvance         int16
	YAdvance         int16
	SecondXPlacement int16
	SecondYPlacement int16
	SecondXAdvance   int16
	SecondYAdvance   int16
	Devices          [8]*gposDeviceTable
	DeviceOffsets    [8]uint16
	// SecondValueRecordPresent distinguishes a null ValueRecord2 (format 2 == 0),
	// which permits the second glyph to be reused as the next first glyph.
	SecondValueRecordPresent bool
}

type gposMarkBaseAnchor struct {
	X, Y             int16
	AnchorFormat     uint16
	PointIndex       uint16
	XDevice, YDevice *gposDeviceTable
}
type gposMarkBaseRecord struct {
	Class  uint16
	Anchor gposMarkBaseAnchor
}
type gposMarkBaseLookup struct {
	marks      map[uint16]gposMarkBaseRecord
	bases      map[uint16][]*gposMarkBaseAnchor
	classCount uint16
}
type gposMarkLigatureAttach struct{ Components [][]*gposMarkBaseAnchor }
type gposMarkLigatureLookup struct {
	marks      map[uint16]gposMarkBaseRecord
	ligatures  map[uint16]gposMarkLigatureAttach
	classCount uint16
}
type gposMarkMarkLookup struct {
	marks      map[uint16]gposMarkBaseRecord
	mark2      map[uint16][]*gposMarkBaseAnchor
	classCount uint16
}
type gposCursiveRecord struct{ Entry, Exit *gposMarkBaseAnchor }
type gposCursiveLookup struct{ records map[uint16]gposCursiveRecord }

type gposGlyphDefinition struct {
	glyphClasses          []uint16
	markAttachClasses     []uint16
	markGlyphSets         [][]uint16
	variationStore        *itemVariationStore
	hasGlyphClassDef      bool
	hasMarkAttachClassDef bool
}

// parseOpenTypeGDEF reads the GDEF data needed to interpret GPOS LookupFlags.
// Attachment lists and ligature carets are retained as bounded sibling regions;
// the GDEF 1.3 ItemVariationStore is parsed for GPOS VariationIndex resolution.
func parseOpenTypeGDEF(data []byte, glyphCount uint16) (*gposGlyphDefinition, error) {
	if len(data) < 12 {
		return nil, errors.New("goheadless: truncated GDEF header")
	}
	major, minor := binary.BigEndian.Uint16(data[:2]), binary.BigEndian.Uint16(data[2:4])
	// OpenType defines GDEF versions 1.0, 1.2, and 1.3. Minor
	// version 1 is not a defined table version and must not be treated as
	// the 1.0 header merely because its prefix has the same length.
	if major != 1 || (minor != 0 && minor != 2 && minor != 3) {
		return nil, fmt.Errorf("goheadless: unsupported GDEF version %d.%d", major, minor)
	}
	headerEnd := 12
	if minor >= 2 {
		headerEnd = 14
	}
	if minor >= 3 {
		headerEnd = 18
	}
	if len(data) < headerEnd {
		return nil, errors.New("goheadless: truncated versioned GDEF header")
	}
	// A GDEF header has at most six child offsets. Keep this small
	// directory in a fixed array instead of allocating separate offset and
	// sorted slices for every parsed font.
	var offsets [6]int
	for i := 0; i < 4; i++ {
		offsets[i] = int(binary.BigEndian.Uint16(data[4+i*2:]))
	}
	offsetCount := 4
	markGlyphSetsOffset := 0
	if minor >= 2 {
		markGlyphSetsOffset = int(binary.BigEndian.Uint16(data[12:14]))
		if markGlyphSetsOffset != 0 {
			offsets[offsetCount] = markGlyphSetsOffset
			offsetCount++
		}
	}
	itemVariationStoreOffset := 0
	if minor >= 3 {
		itemVariationStoreOffset = int(binary.BigEndian.Uint32(data[14:18]))
		if itemVariationStoreOffset != 0 {
			if itemVariationStoreOffset < headerEnd || itemVariationStoreOffset > len(data)-8 {
				return nil, errors.New("goheadless: GDEF ItemVariationStore offset out of bounds")
			}
			offsets[offsetCount] = itemVariationStoreOffset
			offsetCount++
		}
	}
	orderedCount := 0
	for _, offset := range offsets[:offsetCount] {
		if offset == 0 {
			continue
		}
		if offset < headerEnd || offset > len(data)-4 {
			return nil, errors.New("goheadless: GDEF child table offset out of bounds")
		}
		offsets[orderedCount] = offset
		orderedCount++
	}
	ordered := offsets[:orderedCount]
	sort.Ints(ordered)
	for i := 1; i < len(ordered); i++ {
		if ordered[i] == ordered[i-1] {
			return nil, errors.New("goheadless: duplicate GDEF child table offset")
		}
	}
	bounded := func(offset int) []byte {
		end := len(data)
		if nextIndex := sort.SearchInts(ordered, offset+1); nextIndex < len(ordered) {
			end = ordered[nextIndex]
		}
		return data[offset:end]
	}
	// AttachList and LigCaretList are not expanded by this parser, but their
	// offset directories must still fit within their bounded sibling regions.
	for _, child := range []struct {
		name   string
		offset int
	}{
		{name: "AttachList", offset: int(binary.BigEndian.Uint16(data[6:8]))},
		{name: "LigCaretList", offset: int(binary.BigEndian.Uint16(data[8:10]))},
	} {
		if child.offset == 0 {
			continue
		}
		if err := validateOpenTypeGDEFOpaqueOffsetDirectory(bounded(child.offset), child.name); err != nil {
			return nil, err
		}
	}
	result := &gposGlyphDefinition{}
	if offset := int(binary.BigEndian.Uint16(data[4:6])); offset != 0 {
		classes, err := parseOpenTypeContextClassDefinition(bounded(offset), glyphCount, 5)
		if err != nil {
			return nil, fmt.Errorf("goheadless: invalid GDEF GlyphClassDef: %w", err)
		}
		result.glyphClasses = classes
		result.hasGlyphClassDef = true
	}
	if offset := int(binary.BigEndian.Uint16(data[10:12])); offset != 0 {
		classes, err := parseOpenTypeContextClassDefinition(bounded(offset), glyphCount, 0)
		if err != nil {
			return nil, fmt.Errorf("goheadless: invalid GDEF MarkAttachClassDef: %w", err)
		}
		result.markAttachClasses = classes
		result.hasMarkAttachClassDef = true
	}
	if markGlyphSetsOffset != 0 {
		sets, err := parseOpenTypeGDEFMarkGlyphSets(bounded(markGlyphSetsOffset), glyphCount)
		if err != nil {
			return nil, err
		}
		result.markGlyphSets = sets
	}
	if itemVariationStoreOffset != 0 {
		store, err := parseOpenTypeItemVariationStore(bounded(itemVariationStoreOffset))
		if err != nil {
			return nil, fmt.Errorf("goheadless: invalid GDEF ItemVariationStore: %w", err)
		}
		result.variationStore = store
	}
	return result, nil
}

// parseOpenTypeGDEFMarkGlyphSets expands the version 1 MarkGlyphSetsDef table
// into glyph membership maps. Coverage offsets are 32-bit and relative to the
// MarkGlyphSetsDef table, not to the enclosing GDEF table.
func parseOpenTypeGDEFMarkGlyphSets(data []byte, glyphCount uint16) ([][]uint16, error) {
	if len(data) < 4 || binary.BigEndian.Uint16(data[:2]) != 1 {
		return nil, errors.New("goheadless: unsupported or truncated GDEF MarkGlyphSetsDef")
	}
	count := int(binary.BigEndian.Uint16(data[2:4]))
	headerEnd := 4 + count*4
	if headerEnd > len(data) {
		return nil, errors.New("goheadless: truncated GDEF MarkGlyphSetsDef offsets")
	}
	type indexedCoverageOffset struct {
		offset int
		set    int
	}
	offsets := make([]indexedCoverageOffset, count)
	for i := range offsets {
		offset := int(binary.BigEndian.Uint32(data[4+i*4:]))
		if offset < headerEnd || offset > len(data)-4 {
			return nil, fmt.Errorf("goheadless: invalid GDEF MarkGlyphSet %d Coverage: GDEF MarkGlyphSet Coverage offset out of bounds", i)
		}
		offsets[i] = indexedCoverageOffset{offset: offset, set: i}
	}
	// Keep the encoded set index beside each offset so one sorted index can
	// provide sibling bounds and restore results to their original order.
	slices.SortFunc(offsets, func(a, b indexedCoverageOffset) int {
		if a.offset < b.offset {
			return -1
		}
		if a.offset > b.offset {
			return 1
		}
		return a.set - b.set
	})
	for i := 1; i < len(offsets); i++ {
		if offsets[i].offset == offsets[i-1].offset {
			return nil, fmt.Errorf("goheadless: duplicate GDEF MarkGlyphSet Coverage offset shared by sets %d and %d", offsets[i-1].set, offsets[i].set)
		}
	}
	sets := make([][]uint16, count)
	for i, entry := range offsets {
		end := len(data)
		if i+1 < len(offsets) {
			end = offsets[i+1].offset
		}
		glyphs, err := parseOpenTypeCoverage(data[entry.offset:end], glyphCount)
		if err != nil {
			return nil, fmt.Errorf("goheadless: invalid GDEF MarkGlyphSet %d Coverage: %w", entry.set, err)
		}
		sets[entry.set] = glyphs
	}
	return sets, nil
}

// gdefMarkGlyphSetContains checks membership in a Coverage-expanded set.
// Coverage glyph IDs are sorted, so binary search avoids a glyphCount-sized
// bitmap allocation for every set.
func gdefMarkGlyphSetContains(gdef *gposGlyphDefinition, setIndex int, glyph uint16) bool {
	if gdef == nil || setIndex < 0 || setIndex >= len(gdef.markGlyphSets) {
		return false
	}
	set := gdef.markGlyphSets[setIndex]
	index := sort.Search(len(set), func(i int) bool { return set[i] >= glyph })
	return index < len(set) && set[index] == glyph
}

// gposLookupIgnoresGlyph applies the GDEF-dependent filtering portion of a
// lookup's LookupFlag. Non-mark glyphs are affected only by IgnoreBaseGlyphs
// and IgnoreLigatures; mark-specific filters never suppress bases/ligatures.
func gposLookupIgnoresGlyph(lookup gposPairLookup, glyph uint16) bool {
	gdef := lookup.glyphDefinition
	if gdef == nil || int(glyph) >= len(gdef.glyphClasses) {
		return false
	}
	class := gdef.glyphClasses[glyph]
	switch class {
	case 1: // Base glyph.
		return lookup.lookupFlag&0x0002 != 0
	case 2: // Ligature glyph.
		return lookup.lookupFlag&0x0004 != 0
	case 3: // Mark glyph.
		if lookup.lookupFlag&0x0008 != 0 {
			return true
		}
		// MarkFilteringSet takes precedence over MarkAttachmentType. IgnoreMarks
		// takes precedence over both and is handled above.
		if lookup.lookupFlag&0x0010 != 0 {
			return !gdefMarkGlyphSetContains(gdef, int(lookup.markFilteringSet), glyph)
		}
		attachmentType := lookup.lookupFlag >> 8
		if attachmentType != 0 && (int(glyph) >= len(gdef.markAttachClasses) || gdef.markAttachClasses[glyph] != attachmentType) {
			return true
		}
	}
	return false
}

// gposGlyphHasMarkClass reports whether a glyph is classified as a mark by
// the GDEF table associated with this lookup. This is intentionally independent
// of the lookup's filtering flags: an unfiltered mark remains an intervening
// glyph even when it is not covered by a particular MarkToBase subtable.
func gposGlyphHasMarkClass(lookup *gposPairLookup, glyph uint16) bool {
	if lookup == nil || lookup.glyphDefinition == nil || int(glyph) >= len(lookup.glyphDefinition.glyphClasses) {
		return false
	}
	return lookup.glyphDefinition.glyphClasses[glyph] == 3
}

// nextGPOSLookupGlyph finds the next glyph participating in a lookup, skipping
// clusters excluded by its LookupFlag while preserving their source positions.
func nextGPOSLookupGlyph(clusters []ShapedCluster, start int, lookup gposPairLookup) int {
	for i := start; i < len(clusters); i++ {
		if clusters[i].HasGlyph && !gposLookupIgnoresGlyph(lookup, clusters[i].GlyphID) {
			return i
		}
	}
	return -1
}

// previousGPOSLookupGlyph finds the previous glyph participating in a lookup.
// PosLookupRecords target the glyph at SequenceIndex, which may be the right
// endpoint of a CursivePos pair; that case must inspect the preceding visible
// glyph rather than requiring a following glyph.
func previousGPOSLookupGlyph(clusters []ShapedCluster, start int, lookup gposPairLookup) int {
	for i := start; i >= 0; i-- {
		if clusters[i].HasGlyph && !gposLookupIgnoresGlyph(lookup, clusters[i].GlyphID) {
			return i
		}
	}
	return -1
}

// validateGPOSLookupFlag checks the reserved LookupFlag bits and resolves the
// MarkFilteringSet reference against the GDEF table associated with the font.
func validateOpenTypeLookupFlag(tag string, flag, markFilteringSet uint16, gdef *gposGlyphDefinition) error {
	if tag != "GSUB" && tag != "GPOS" {
		return errors.New("goheadless: unsupported OpenType lookup table tag")
	}
	if flag&0x00e0 != 0 {
		return fmt.Errorf("goheadless: %s LookupFlag has reserved bits set: 0x%04x", tag, flag)
	}
	if flag&0x000e != 0 && (gdef == nil || !gdef.hasGlyphClassDef) {
		return fmt.Errorf("goheadless: %s IgnoreBaseGlyphs, IgnoreLigatures, and IgnoreMarks require a GDEF GlyphClassDef", tag)
	}
	if flag&0xff00 != 0 && (gdef == nil || !gdef.hasMarkAttachClassDef) {
		return fmt.Errorf("goheadless: %s MarkAttachmentType requires a GDEF MarkAttachClassDef", tag)
	}
	if flag&0x0010 != 0 {
		if gdef == nil {
			return fmt.Errorf("goheadless: %s UseMarkFilteringSet requires a GDEF table", tag)
		}
		if int(markFilteringSet) >= len(gdef.markGlyphSets) {
			return fmt.Errorf("goheadless: %s MarkFilteringSet index %d out of range", tag, markFilteringSet)
		}
	}
	return nil
}

func validateGPOSLookupFlag(flag, markFilteringSet uint16, gdef *gposGlyphDefinition) error {
	return validateOpenTypeLookupFlag("GPOS", flag, markFilteringSet, gdef)
}

type gposPairLookup struct {
	// lookupListIndex is the source LookupList entry, not the position in the
	// selected-feature result slice. Contextual PosLookupRecords use this index.
	lookupListIndex  int
	lookupFlag       uint16
	markFilteringSet uint16
	glyphDefinition  *gposGlyphDefinition
	featureSelected  bool
	unsupported      bool
	// Occurrence-keyed match state shared by subtables from the same Lookup.
	matchedAttachmentGlyphs map[int]bool
	// priorMarkToBaseAttachments tracks marks attached by an earlier distinct MarkToBase Lookup.
	// Subsequent MarkToBase anchors add their anchor delta without subtracting the run advance again.
	priorMarkToBaseAttachments map[int]bool
	matchedCursivePairs        map[uint64]bool
	markBase                   *gposMarkBaseLookup
	markLigature               *gposMarkLigatureLookup
	markMark                   *gposMarkMarkLookup
	cursive                    *gposCursiveLookup
	contextual                 []gposContextRule
	chainedContextual          []gposContextRule
	single                     map[uint16]gposPairAdjustment
	format1                    map[uint32]gposPairAdjustment
	coverage                   []bool
	class1                     []uint16
	class2                     []uint16
	class1Count                uint16
	class2Count                uint16
	classMatrix                []gposPairAdjustment
}

// appendGPOSContextLookupReferences extends a lookup worklist with exact
// LookupList indices referenced by ContextPos and ChainContextPos records.
// It only discovers entries; callers keep featureSelected false for these
// dependencies so they are never applied as ordinary run-wide features.
// parseGPOSMarkFilteringSet reads the optional trailing LookupList field.
func parseGPOSMarkFilteringSet(lookup []byte, lookupFlag uint16, subtableCount int) (uint16, error) {
	if lookupFlag&0x0010 == 0 {
		return 0, nil
	}
	offset := 6 + 2*subtableCount
	if subtableCount < 0 || offset < 6 || offset+2 > len(lookup) {
		return 0, errors.New("goheadless: truncated GPOS MarkFilteringSet field")
	}
	return binary.BigEndian.Uint16(lookup[offset : offset+2]), nil
}

func appendGPOSContextLookupReferences(queue []int, seen map[int]bool, rules []gposContextRule) []int {
	for _, rule := range rules {
		for _, record := range rule.Records {
			index := int(record.LookupListIndex)
			if !seen[index] {
				seen[index] = true
				queue = append(queue, index)
			}
		}
	}
	return queue
}

// gposLookupSubtables returns every parsed subtable belonging to one
// original LookupList entry. A lookup may contain multiple subtables, so the
// compact parsed slice index must never be used as a LookupList index.
func gposLookupSubtables(lookups []gposPairLookup, lookupListIndex int) []gposPairLookup {
	var result []gposPairLookup
	for _, lookup := range lookups {
		if lookup.lookupListIndex == lookupListIndex {
			result = append(result, lookup)
		}
	}
	return result
}

func applyOpenTypeGPOSValueRecord(cluster *ShapedCluster, value gposPairAdjustment, scale float64, context *gposDeviceContext) error {
	if cluster == nil {
		return nil
	}
	var localCache gposVariationDeviceCache
	cache := &localCache
	if context != nil && context.variationCache != nil {
		cache = context.variationCache
	}
	// A SinglePos ValueRecord can evaluate several Device fields. Keep its
	// memoization writes atomic with the cluster update: a later malformed
	// VariationIndex must not leave an earlier field cached after this record
	// fails. PairPos applies the same rule across both ValueRecords below.
	cacheSnapshot := *cache
	if err := applyOpenTypeGPOSValueRecordFields(cluster, [4]float64{
		float64(value.XPlacement), float64(value.YPlacement),
		float64(value.XAdvance), float64(value.YAdvance),
	}, [4]*gposDeviceTable{value.Devices[0], value.Devices[1], value.Devices[2], value.Devices[3]}, scale, context, cache); err != nil {
		*cache = cacheSnapshot
		return err
	}
	return nil
}

// applyOpenTypeGPOSValueRecordFields applies one four-coordinate ValueRecord
// without constructing an intermediate gposPairAdjustment. PairPos uses this
// directly for its second glyph while retaining the two-cluster transaction.
func applyOpenTypeGPOSValueRecordFields(cluster *ShapedCluster, values [4]float64, devices [4]*gposDeviceTable, scale float64, context *gposDeviceContext, variationCache *gposVariationDeviceCache) error {
	if cluster == nil {
		return nil
	}
	if math.IsNaN(scale) || math.IsInf(scale, 0) {
		return errors.New("goheadless: GPOS ValueRecord scale must be finite")
	}
	// Apply to a local copy so malformed Device data or an invalid resulting
	// advance cannot leave the caller's shaped cluster partially modified.
	updated := *cluster
	// Fixed-size stack arrays avoid constructing temporary slice backing
	// storage on this hot path; the four ValueRecord fields are always present.
	baseDeltas := [4]float64{
		values[0] * scale, values[1] * scale,
		values[2] * scale, values[3] * scale,
	}
	for i, delta := range baseDeltas {
		if math.IsNaN(delta) || math.IsInf(delta, 0) {
			return errors.New("goheadless: GPOS ValueRecord scaled adjustment overflow")
		}
		switch i {
		case 0:
			updated.XOffset += delta
		case 1:
			updated.YOffset += delta
		case 2:
			updated.Advance += delta
		case 3:
			updated.YAdvance += delta
		}
		if math.IsNaN(updated.XOffset) || math.IsInf(updated.XOffset, 0) ||
			math.IsNaN(updated.YOffset) || math.IsInf(updated.YOffset, 0) ||
			math.IsNaN(updated.Advance) || math.IsInf(updated.Advance, 0) ||
			math.IsNaN(updated.YAdvance) || math.IsInf(updated.YAdvance, 0) {
			return errors.New("goheadless: GPOS ValueRecord base adjustment overflow")
		}
	}
	for i, device := range devices {
		if device == nil {
			continue
		}
		if context == nil {
			return errors.New("goheadless: GPOS ValueRecord Device requires a positioning device context")
		}
		adjustment, err := variationCache.evaluate(device, context)
		if err != nil {
			return err
		}
		delta := adjustment.Delta
		if adjustment.Variation {
			delta *= scale
		}
		if math.IsNaN(delta) || math.IsInf(delta, 0) {
			return errors.New("goheadless: GPOS ValueRecord Device adjustment overflow")
		}
		switch i {
		case 0:
			updated.XOffset += delta
		case 1:
			updated.YOffset += delta
		case 2:
			updated.Advance += delta
		case 3:
			updated.YAdvance += delta
		}
		if math.IsNaN(updated.XOffset) || math.IsInf(updated.XOffset, 0) ||
			math.IsNaN(updated.YOffset) || math.IsInf(updated.YOffset, 0) ||
			math.IsNaN(updated.Advance) || math.IsInf(updated.Advance, 0) ||
			math.IsNaN(updated.YAdvance) || math.IsInf(updated.YAdvance, 0) {
			return errors.New("goheadless: GPOS ValueRecord Device accumulation overflow")
		}
	}
	if updated.Advance < 0 {
		return errors.New("goheadless: GPOS ValueRecord produced negative horizontal advance")
	}
	if math.IsNaN(updated.XOffset) || math.IsInf(updated.XOffset, 0) ||
		math.IsNaN(updated.YOffset) || math.IsInf(updated.YOffset, 0) ||
		math.IsNaN(updated.Advance) || math.IsInf(updated.Advance, 0) ||
		math.IsNaN(updated.YAdvance) || math.IsInf(updated.YAdvance, 0) {
		return errors.New("goheadless: GPOS ValueRecord produced a non-finite positioning value")
	}
	*cluster = updated
	return nil
}

// gposVariationDeviceCache reuses expensive VariationIndex evaluations within
// one GPOS Lookup execution. Its bounded fixed capacity avoids map allocation
// while allowing reuse across multiple glyph positions and nested lookups.
type gposVariationDeviceCache struct {
	outerIndices [32]uint16
	innerIndices [32]uint16
	values       [32]gposDeviceAdjustment
	count        int
	store        *itemVariationStore
	coordinates  []float64
	contextSet   bool
}

func (cache *gposVariationDeviceCache) resetForContext(context *gposDeviceContext) {
	*cache = gposVariationDeviceCache{
		store: context.Store, coordinates: append([]float64(nil), context.Coordinates...),
		contextSet: true,
	}
}

func (cache *gposVariationDeviceCache) matchesContext(context *gposDeviceContext) bool {
	if !cache.contextSet || cache.store != context.Store || len(cache.coordinates) != len(context.Coordinates) {
		return false
	}
	for i, coordinate := range context.Coordinates {
		if math.Float64bits(cache.coordinates[i]) != math.Float64bits(coordinate) {
			return false
		}
	}
	return true
}

func (cache *gposVariationDeviceCache) evaluate(device *gposDeviceTable, context *gposDeviceContext) (gposDeviceAdjustment, error) {
	// Check the receiver before any context access. A nil Device remains a
	// no-op even when no cache is available, preserving the optional-Device
	// contract without dereferencing a nil cache receiver.
	if cache == nil {
		if device == nil {
			return gposDeviceAdjustment{}, nil
		}
		return gposDeviceAdjustment{}, errors.New("goheadless: GPOS VariationIndex cache is unavailable")
	}
	if device == nil {
		return gposDeviceAdjustment{}, nil
	}
	if context == nil {
		return gposDeviceAdjustment{}, errors.New("goheadless: GPOS Device evaluation requires a positioning device context")
	}
	if !device.VariationIndex {
		return evaluateOpenTypeDeviceAdjustment(device, context.PPEM, context.Store, context.Coordinates)
	}
	if context.Store != nil {
		// A cache hit bypasses itemVariationStore.evaluateDelta, so validate
		// normalized coordinates before consulting memoized values as well.
		if err := validateNormalizedVariationCoordinates(context.Store.AxisCount, context.Coordinates); err != nil {
			return gposDeviceAdjustment{}, fmt.Errorf("goheadless: GPOS VariationIndex outer index %d inner index %d coordinates: %w", device.OuterIndex, device.InnerIndex, err)
		}
	}
	if cache.count < 0 || cache.count > len(cache.outerIndices) ||
		(!cache.contextSet && (cache.count != 0 || cache.store != nil || cache.coordinates != nil)) ||
		(cache.contextSet && (cache.count == 0 || cache.store == nil)) {
		return gposDeviceAdjustment{}, errors.New("goheadless: invalid GPOS VariationIndex cache state")
	}
	if cache.contextSet {
		// The cache's coordinate snapshot is part of its identity. Treat
		// malformed retained metadata as corruption instead of silently
		// discarding and rebinding it to the caller's current context.
		if err := validateNormalizedVariationCoordinates(cache.store.AxisCount, cache.coordinates); err != nil {
			return gposDeviceAdjustment{}, errors.New("goheadless: invalid GPOS VariationIndex cache coordinates")
		}
	}
	for i := 0; i < cache.count; i++ {
		if !cache.values[i].Variation || math.IsNaN(cache.values[i].Delta) || math.IsInf(cache.values[i].Delta, 0) {
			return gposDeviceAdjustment{}, errors.New("goheadless: invalid GPOS VariationIndex cache entry")
		}
		if i > 0 && (cache.outerIndices[i-1] > cache.outerIndices[i] ||
			(cache.outerIndices[i-1] == cache.outerIndices[i] && cache.innerIndices[i-1] >= cache.innerIndices[i])) {
			return gposDeviceAdjustment{}, errors.New("goheadless: unsorted or duplicate GPOS VariationIndex cache entries")
		}
	}
	// Outer/inner indices are meaningful only within one ItemVariationStore
	// and one normalized coordinate vector. Do not bind a new context until
	// its first VariationIndex evaluation succeeds: callers may roll back a
	// failed ValueRecord/Anchor operation by restoring the cache snapshot.
	matchesContext := cache.matchesContext(context)
	if matchesContext {
		for i := 0; i < cache.count; i++ {
			if cache.outerIndices[i] == device.OuterIndex && cache.innerIndices[i] == device.InnerIndex {
				return cache.values[i], nil
			}
		}
	}
	value, err := evaluateOpenTypeDeviceAdjustment(device, context.PPEM, context.Store, context.Coordinates)
	if err != nil {
		return gposDeviceAdjustment{}, err
	}
	// Commit the context and memoized value together, only after successful
	// evaluation. A changed coordinate vector starts a fresh cache generation.
	if !matchesContext {
		cache.resetForContext(context)
	}
	if cache.count < len(cache.outerIndices) {
		// Keep the fixed-size cache ordered by its composite key. VariationIndex
		// references are encountered in font-defined order, which is not
		// necessarily numeric order; sorted insertion makes later validation
		// independent of encounter order.
		low, high := 0, cache.count
		for low < high {
			middle := low + (high-low)/2
			if cache.outerIndices[middle] < device.OuterIndex ||
				(cache.outerIndices[middle] == device.OuterIndex && cache.innerIndices[middle] < device.InnerIndex) {
				low = middle + 1
			} else {
				high = middle
			}
		}
		copy(cache.outerIndices[low+1:cache.count+1], cache.outerIndices[low:cache.count])
		copy(cache.innerIndices[low+1:cache.count+1], cache.innerIndices[low:cache.count])
		copy(cache.values[low+1:cache.count+1], cache.values[low:cache.count])
		cache.outerIndices[low] = device.OuterIndex
		cache.innerIndices[low] = device.InnerIndex
		cache.values[low] = value
		cache.count++
	}
	return value, nil
}

func applyOpenTypeGPOSPairValueRecords(left, right *ShapedCluster, value gposPairAdjustment, scale float64, context *gposDeviceContext) error {
	if left == nil || right == nil {
		return errors.New("goheadless: GPOS PairPos requires two glyph clusters")
	}
	updatedLeft, updatedRight := *left, *right
	var localCache gposVariationDeviceCache
	cache := &localCache
	if context != nil && context.variationCache != nil {
		cache = context.variationCache
	}
	// PairPos updates both glyphs as one transaction. Stage cache writes too:
	// a failure in the second ValueRecord must not leave the lookup cache
	// reflecting a partially applied pair.
	cacheSnapshot := *cache
	if err := applyOpenTypeGPOSValueRecordFields(&updatedLeft, [4]float64{
		float64(value.XPlacement), float64(value.YPlacement),
		float64(value.XAdvance), float64(value.YAdvance),
	}, [4]*gposDeviceTable{value.Devices[0], value.Devices[1], value.Devices[2], value.Devices[3]}, scale, context, cache); err != nil {
		*cache = cacheSnapshot
		return err
	}
	if err := applyOpenTypeGPOSValueRecordFields(&updatedRight, [4]float64{
		float64(value.SecondXPlacement), float64(value.SecondYPlacement),
		float64(value.SecondXAdvance), float64(value.SecondYAdvance),
	}, [4]*gposDeviceTable{value.Devices[4], value.Devices[5], value.Devices[6], value.Devices[7]}, scale, context, cache); err != nil {
		*cache = cacheSnapshot
		return err
	}
	*left, *right = updatedLeft, updatedRight
	return nil
}

func applyOpenTypeGPOSPairMatch(left, right *ShapedCluster, value gposPairAdjustment, scale float64, context *gposDeviceContext, pairKey uint64, rightIndex int, matchedPairs, matchedPairConsumesSecond map[uint64]bool, consumedGlyphs map[int]bool) (bool, error) {
	if err := applyOpenTypeGPOSPairValueRecords(left, right, value, scale, context); err != nil {
		return false, err
	}
	matchedPairs[pairKey] = true
	matchedPairConsumesSecond[pairKey] = value.SecondValueRecordPresent
	if value.SecondValueRecordPresent {
		consumedGlyphs[rightIndex] = true
	}
	return value.SecondValueRecordPresent, nil
}

func secondOpenTypeGPOSValueRecord(value gposPairAdjustment) gposPairAdjustment {
	return gposPairAdjustment{
		XPlacement: value.SecondXPlacement, YPlacement: value.SecondYPlacement,
		XAdvance: value.SecondXAdvance, YAdvance: value.SecondYAdvance,
		Devices: [8]*gposDeviceTable{value.Devices[4], value.Devices[5], value.Devices[6], value.Devices[7]},
	}
}

func (lookup gposPairLookup) adjustment(first, second uint16) (gposPairAdjustment, bool) {
	if lookup.format1 != nil {
		value, ok := lookup.format1[uint32(first)<<16|uint32(second)]
		return value, ok
	}
	if int(first) >= len(lookup.coverage) || !lookup.coverage[first] {
		return gposPairAdjustment{}, false
	}
	class1, class2 := uint16(0), uint16(0)
	if int(first) < len(lookup.class1) {
		class1 = lookup.class1[first]
	}
	if int(second) < len(lookup.class2) {
		class2 = lookup.class2[second]
	}
	if class1 >= lookup.class1Count || class2 >= lookup.class2Count {
		return gposPairAdjustment{}, false
	}
	index := int(class1)*int(lookup.class2Count) + int(class2)
	if len(lookup.classMatrix) == 0 {
		return gposPairAdjustment{}, true
	}
	if index < 0 || index >= len(lookup.classMatrix) {
		return gposPairAdjustment{}, false
	}
	return lookup.classMatrix[index], true
}

func (f *FontContainer) parseSelectedGPOSPairLookups(overrides map[string]float64) ([]gposPairLookup, error) {
	return f.parseSelectedGPOSPairLookupsForScriptLanguage(overrides, "", "")
}

func (f *FontContainer) parseSelectedGPOSPairLookupsForScriptLanguage(overrides map[string]float64, scriptTag, languageTag string) ([]gposPairLookup, error) {
	return f.parseSelectedGPOSPairLookupsForScriptLanguageWithDisabledFeatures(overrides, scriptTag, languageTag, nil)
}

func (f *FontContainer) parseSelectedGPOSPairLookupsForScriptLanguageWithDisabledFeatures(overrides map[string]float64, scriptTag, languageTag string, disabledFeatures map[string]bool) ([]gposPairLookup, error) {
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
	var glyphDefinition *gposGlyphDefinition
	if gdefData, ok := f.Table("GDEF"); ok {
		glyphDefinition, err = parseOpenTypeGDEF(gdefData, metrics.GlyphCount)
		if err != nil {
			return nil, err
		}
	}
	featureIndices, err := selectOpenTypePositioningFeaturesForScriptLanguage(data, int(layout.ScriptListOffset), int(layout.FeatureListOffset), scriptTag, languageTag)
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
	featureListOffset := int(layout.FeatureListOffset)
	featureCount := int(binary.BigEndian.Uint16(data[featureListOffset:]))
	orderedFeatureOffsets, featureOffsetErr := openTypeFeatureTableOffsets(data, featureListOffset)
	if featureOffsetErr != nil {
		return nil, featureOffsetErr
	}
	alternates, err := selectOpenTypeFeatureVariations(data, int(layout.FeatureVariationsOffset), axes, coordinates, featureCount, "GPOS")
	if err != nil {
		return nil, err
	}
	lookupIndices := make([]int, 0)
	seen := make(map[int]bool)
	// A dense marker is cheaper than a second map for the subset of lookups
	// selected directly by features. The seen map also tracks contextual
	// dependencies appended later in this pass.
	featureSelected := make([]bool, len(layout.LookupOffsets))
	for _, featureIndex := range featureIndices {
		if len(disabledFeatures) != 0 {
			recordOffset := featureListOffset + 2 + featureIndex*6
			if featureIndex < 0 || recordOffset < featureListOffset+2 || recordOffset > len(data)-6 {
				return nil, errors.New("goheadless: selected GPOS feature record out of bounds")
			}
			if disabledFeatures[string(data[recordOffset:recordOffset+4])] { continue }
		}
		feature, featureErr := openTypeFeatureTableWithOffsets(data, featureListOffset, featureIndex, orderedFeatureOffsets)
		if featureErr != nil {
			return nil, featureErr
		}
		if alternate, ok := alternates[featureIndex]; ok {
			feature = alternate
		}
		featureLookups, featureErr := openTypePositioningFeatureLookupIndices(feature)
		if featureErr != nil {
			return nil, featureErr
		}
		for _, index := range featureLookups {
			if index >= len(layout.LookupOffsets) {
				return nil, errors.New("goheadless: selected GPOS lookup index out of range")
			}
			if !seen[index] {
				seen[index] = true
				featureSelected[index] = true
				lookupIndices = append(lookupIndices, index)
			}
		}
	}
	// Features reference LookupList entries by index, but LangSys feature order
	// does not define execution order. Apply directly selected lookups in the
	// LookupList's canonical order; contextual dependencies are appended later.
	sort.Ints(lookupIndices)
	lookupBase := int(layout.LookupListOffset)
	lookupListEnd := layout.LookupListEnd
	if lookupListEnd <= lookupBase || lookupListEnd > len(data) {
		return nil, errors.New("goheadless: invalid selected GPOS LookupList bounds")
	}
	// Keep only the sorted sibling-boundary index. The original-order
	// start for a selected Lookup is available directly from LookupOffsets,
	// so a second starts slice would duplicate information already in the
	// parsed LookupList header.
	orderedStarts := make([]int, len(layout.LookupOffsets))
	for i, offset := range layout.LookupOffsets {
		orderedStarts[i] = lookupBase + int(offset)
	}
	sort.Ints(orderedStarts)
	var result []gposPairLookup
	for workIndex := 0; workIndex < len(lookupIndices); workIndex++ {
		index := lookupIndices[workIndex]
		start := lookupBase + int(layout.LookupOffsets[index])
		end := contextualSiblingEnd(start, orderedStarts, lookupListEnd)
		if start < 0 || start > end-6 {
			return nil, errors.New("goheadless: invalid selected GPOS lookup bounds")
		}
		// Lookup subtable offsets are relative to this Lookup, but payloads
		// may be stored after later sibling Lookup records. Bound the header
		// locally and resolve payloads against the complete LookupList region.
		lookupRecord := data[start:end]
		lookupType := binary.BigEndian.Uint16(lookupRecord[0:2])
		lookupFlag := binary.BigEndian.Uint16(lookupRecord[2:4])
		count := int(binary.BigEndian.Uint16(lookupRecord[4:6]))
		extra := 0
		if lookupFlag&0x0010 != 0 {
			extra = 2
		}
		headerEnd := 6 + 2*count + extra
		if headerEnd > len(lookupRecord) {
			return nil, errors.New("goheadless: truncated selected GPOS lookup header")
		}
		markFilteringSet, markSetErr := parseGPOSMarkFilteringSet(lookupRecord, lookupFlag, count)
		if markSetErr != nil {
			return nil, markSetErr
		}
		if flagErr := validateGPOSLookupFlag(lookupFlag, markFilteringSet, glyphDefinition); flagErr != nil {
			return nil, flagErr
		}
		// Preserve unknown lookup kinds only when they are dependencies of
		// contextual rules. A directly selected feature lookup must never be
		// silently skipped, because that would produce incomplete positioning.
		if lookupType != 1 && lookupType != 2 && lookupType != 3 && lookupType != 4 && lookupType != 5 && lookupType != 6 && lookupType != 7 && lookupType != 8 && lookupType != 9 {
			if featureSelected[index] {
				return nil, fmt.Errorf("goheadless: unsupported selected GPOS lookup type %d", lookupType)
			}
			result = append(result, gposPairLookup{
				lookupListIndex:  index,
				lookupFlag:       lookupFlag,
				markFilteringSet: markFilteringSet,
				featureSelected:  featureSelected[index],
				unsupported:      true,
			})
			continue
		}
		offsets := make([]int, count)
		for i := range offsets {
			offsets[i] = int(binary.BigEndian.Uint16(lookupRecord[6+i*2:]))
			target := start + offsets[i]
			if offsets[i] < headerEnd || target < start || target > lookupListEnd-2 {
				return nil, fmt.Errorf(
					"goheadless: selected GPOS positioning subtable offset out of bounds: lookup=%d type=%d subtable=%d offset=%d headerEnd=%d lookupListRemaining=%d",
					index, lookupType, i, offsets[i], headerEnd, lookupListEnd-start,
				)
			}
		}
		ordered := append([]int(nil), offsets...)
		sort.Ints(ordered)
		for i := 1; i < len(ordered); i++ {
			if ordered[i] == ordered[i-1] {
				return nil, errors.New("goheadless: duplicate selected GPOS positioning subtable offset")
			}
		}
		for _, offset := range offsets {
			target := start + offset
			subEnd := start + contextualSiblingEnd(offset, ordered, lookupListEnd-start)
			// Do not let a subtable slice consume a later sibling Lookup header.
			if siblingEnd := contextualSiblingEnd(target, orderedStarts, lookupListEnd); siblingEnd < subEnd {
				subEnd = siblingEnd
			}
			if target > subEnd-2 {
				return nil, errors.New("goheadless: truncated selected GPOS positioning subtable")
			}
			subtable := data[target:subEnd]
			effectiveLookupType := lookupType
			if lookupType == 9 {
				if len(subtable) < 8 {
					return nil, errors.New("goheadless: truncated selected GPOS ExtensionPos header")
				}
				effectiveLookupType = binary.BigEndian.Uint16(subtable[2:4])
				var extensionErr error
				subtable, extensionErr = parseOpenTypeExtensionPositioningSubtable(subtable)
				if extensionErr != nil {
					return nil, extensionErr
				}
			}
			var parsed gposPairLookup
			var parseErr error
			switch effectiveLookupType {
			case 1:
				parsed.single, parseErr = parseOpenTypeSinglePositioning(subtable, metrics.GlyphCount)
			case 2:
				switch binary.BigEndian.Uint16(subtable[:2]) {
				case 1:
					parsed.format1, parseErr = parseOpenTypePairPositionFormat1(subtable, metrics.GlyphCount)
				case 2:
					parsed, parseErr = parseOpenTypePairPositionFormat2(subtable, metrics.GlyphCount)
				default:
					parseErr = fmt.Errorf("goheadless: unsupported GPOS PairPos format %d", binary.BigEndian.Uint16(subtable[:2]))
				}
			case 3:
				parsed.cursive, parseErr = parseOpenTypeCursivePositioning(subtable, metrics.GlyphCount)
			case 4:
				parsed.markBase, parseErr = parseOpenTypeMarkToBasePositioning(subtable, metrics.GlyphCount)
			case 5:
				parsed.markLigature, parseErr = parseOpenTypeMarkToLigaturePositioning(subtable, metrics.GlyphCount)
			case 6:
				parsed.markMark, parseErr = parseOpenTypeMarkToMarkPositioning(subtable, metrics.GlyphCount)
			case 7:
				switch binary.BigEndian.Uint16(subtable[:2]) {
				case 1:
					parsed.contextual, parseErr = parseOpenTypeContextPositionFormat1(subtable, metrics.GlyphCount, uint16(len(layout.LookupOffsets)))
				case 2:
					parsed.contextual, parseErr = parseOpenTypeContextPositionFormat2(subtable, metrics.GlyphCount, uint16(len(layout.LookupOffsets)))
				case 3:
					parsed.contextual, parseErr = parseOpenTypeContextPositionFormat3(subtable, metrics.GlyphCount, uint16(len(layout.LookupOffsets)))
				default:
					parseErr = errors.New("goheadless: unsupported GPOS ContextPos format")
				}
			case 8:
				switch binary.BigEndian.Uint16(subtable[:2]) {
				case 1:
					parsed.chainedContextual, parseErr = parseOpenTypeChainContextPositionFormat1(subtable, metrics.GlyphCount, uint16(len(layout.LookupOffsets)))
				case 2:
					parsed.chainedContextual, parseErr = parseOpenTypeChainContextPositionFormat2(subtable, metrics.GlyphCount, uint16(len(layout.LookupOffsets)))
				case 3:
					parsed.chainedContextual, parseErr = parseOpenTypeChainContextPositionFormat3(subtable, metrics.GlyphCount, uint16(len(layout.LookupOffsets)))
				default:
					parseErr = fmt.Errorf(
						"goheadless: unsupported GPOS ChainContextPos format %d (lookup=%d subtableOffset=%d subtableLength=%d)",
						binary.BigEndian.Uint16(subtable[:2]), index, offset, len(subtable),
					)
				}
			default:
				return nil, errors.New("goheadless: unsupported selected GPOS ExtensionPos lookup type")
			}
			if parseErr != nil {
				return nil, parseErr
			}
			parsed.lookupListIndex = index
			parsed.glyphDefinition = glyphDefinition
			parsed.lookupFlag = lookupFlag
			parsed.markFilteringSet = markFilteringSet
			parsed.featureSelected = featureSelected[index]
			result = append(result, parsed)
			lookupIndices = appendGPOSContextLookupReferences(lookupIndices, seen, parsed.contextual)
			lookupIndices = appendGPOSContextLookupReferences(lookupIndices, seen, parsed.chainedContextual)
		}
	}
	return result, nil
}

// openTypeFeatureTableOffsets validates the complete FeatureList offset
// directory once and returns a sorted sibling-boundary index. A selected
// record's own offset is read directly from the FeatureRecord when needed.
func openTypeFeatureTableOffsets(data []byte, featureListOffset int) ([]int, error) {
	if featureListOffset < 0 || featureListOffset > len(data)-2 {
		return nil, errors.New("goheadless: invalid GPOS FeatureList offset")
	}
	count := int(binary.BigEndian.Uint16(data[featureListOffset:]))
	recordsEnd := 2 + count*6
	if recordsEnd > len(data)-featureListOffset {
		return nil, errors.New("goheadless: truncated GPOS FeatureList records")
	}
	available := len(data) - featureListOffset
	ordered := make([]int, count)
	for i := range ordered {
		record := data[featureListOffset+2+i*6 : featureListOffset+8+i*6]
		offset := int(binary.BigEndian.Uint16(record[4:6]))
		if offset < recordsEnd || offset > available-4 {
			return nil, errors.New("goheadless: GPOS FeatureList contains an invalid Feature offset")
		}
		ordered[i] = offset
	}
	sort.Ints(ordered)
	return ordered, nil
}

// openTypeFeatureTableWithOffsets resolves one Feature table using its
// validated FeatureRecord offset and the sorted sibling-boundary index.
func openTypeFeatureTableWithOffsets(data []byte, featureListOffset, featureIndex int, ordered []int) ([]byte, error) {
	if featureListOffset < 0 || featureListOffset > len(data)-2 {
		return nil, errors.New("goheadless: invalid GPOS FeatureList offset")
	}
	count := int(binary.BigEndian.Uint16(data[featureListOffset:]))
	if featureIndex < 0 || featureIndex >= count || len(ordered) != count {
		return nil, errors.New("goheadless: selected GPOS feature index out of range")
	}
	recordOffset := featureListOffset + 2 + featureIndex*6
	if recordOffset < 0 || recordOffset > len(data)-6 {
		return nil, errors.New("goheadless: truncated GPOS FeatureList records")
	}
	relative := int(binary.BigEndian.Uint16(data[recordOffset+4 : recordOffset+6]))
	available := len(data) - featureListOffset
	end := available
	if next := sort.Search(len(ordered), func(i int) bool { return ordered[i] > relative }); next < len(ordered) {
		end = ordered[next]
	}
	return data[featureListOffset+relative : featureListOffset+end], nil
}

// openTypeFeatureTable resolves a FeatureList index without allowing its
// relative offset to point into the FeatureRecord array or beyond the table.
func openTypeFeatureTable(data []byte, featureListOffset, featureIndex int) ([]byte, error) {
	ordered, err := openTypeFeatureTableOffsets(data, featureListOffset)
	if err != nil {
		return nil, err
	}
	return openTypeFeatureTableWithOffsets(data, featureListOffset, featureIndex, ordered)
}

// openTypePositioningFeatureLookupIndices validates the GPOS Feature header
// and returns its LookupList indices. Optional FeatureParams offsets are
// checked against the bounded payload so they cannot overlap lookup indices.
func openTypePositioningFeatureLookupIndices(feature []byte) ([]int, error) {
	if len(feature) < 4 {
		return nil, errors.New("goheadless: selected GPOS feature is truncated")
	}
	paramsOffset := int(binary.BigEndian.Uint16(feature[:2]))
	count := int(binary.BigEndian.Uint16(feature[2:4]))
	if count > (len(feature)-4)/2 {
		return nil, errors.New("goheadless: selected GPOS feature lookup indices are truncated")
	}
	if paramsOffset != 0 && (paramsOffset < 4+2*count || paramsOffset > len(feature)-2) {
		return nil, errors.New("goheadless: selected GPOS FeatureParams offset is invalid")
	}
	indices := make([]int, count)
	for i := range indices {
		indices[i] = int(binary.BigEndian.Uint16(feature[4+i*2:]))
	}
	return indices, nil
}

func selectOpenTypePositioningFeatures(data []byte, scriptOffset, featureOffset int) ([]int, error) {
	return selectOpenTypePositioningFeaturesForScriptLanguage(data, scriptOffset, featureOffset, "", "")
}

func selectOpenTypePositioningFeaturesForScriptLanguage(data []byte, scriptOffset, featureOffset int, requestedScriptTag, requestedLanguageTag string) ([]int, error) {
	if err := validateOpenTypeScriptLanguageTags(requestedScriptTag, requestedLanguageTag); err != nil {
		return nil, err
	}
	if scriptOffset < 0 || scriptOffset > len(data)-2 || featureOffset < 0 || featureOffset > len(data)-2 {
		return nil, errors.New("goheadless: invalid GPOS ScriptList or FeatureList offset")
	}

	scriptCount := int(binary.BigEndian.Uint16(data[scriptOffset:]))
	scriptRecordsEnd := 2 + scriptCount*6
	if scriptRecordsEnd > len(data)-scriptOffset {
		return nil, errors.New("goheadless: truncated GPOS ScriptList")
	}
	// OpenType ScriptRecords are sorted by unique ScriptTag. Validate the
	// complete directory before choosing DFLT/latn so duplicate or reordered
	// records cannot make selection depend on file order.
	previousTag := ""
	scriptOffsets := make(map[int]bool, scriptCount)
	for i := 0; i < scriptCount; i++ {
		record := data[scriptOffset+2+i*6 : scriptOffset+8+i*6]
		tag := string(record[:4])
		if i > 0 && tag <= previousTag {
			return nil, errors.New("goheadless: GPOS ScriptRecords are not sorted by unique ScriptTag")
		}
		previousTag = tag
		relative := int(binary.BigEndian.Uint16(record[4:6]))
		if relative < scriptRecordsEnd || relative > len(data)-scriptOffset-4 {
			return nil, fmt.Errorf("goheadless: GPOS ScriptRecord %q has an invalid or truncated offset", tag)
		}
		if scriptOffsets[relative] {
			return nil, errors.New("goheadless: GPOS ScriptRecords share a Script table offset")
		}
		scriptOffsets[relative] = true
	}
	selectedScript := -1
	wantedScripts := []string{requestedScriptTag}
	if requestedScriptTag == "" {
		wantedScripts = []string{"DFLT", "latn"}
	}
	for _, wanted := range wantedScripts {
		if wanted == "" {
			continue
		}
		for i := 0; i < scriptCount; i++ {
			record := data[scriptOffset+2+i*6 : scriptOffset+8+i*6]
			if string(record[:4]) != wanted {
				continue
			}
			relative := int(binary.BigEndian.Uint16(record[4:6]))
			if relative < scriptRecordsEnd || relative > len(data)-scriptOffset-4 {
				return nil, errors.New("goheadless: selected GPOS Script offset is invalid or truncated")
			}
			selectedScript = scriptOffset + relative
			break
		}
		if selectedScript >= 0 {
			break
		}
	}
	if requestedScriptTag != "" && selectedScript < 0 {
		return nil, fmt.Errorf("goheadless: GPOS requested ScriptTag %q is not present", requestedScriptTag)
	}
	if selectedScript < 0 {
		return nil, nil
	}
	script := data[selectedScript:]
	if len(script) < 4 {
		return nil, errors.New("goheadless: truncated selected GPOS Script")
	}
	defaultOffset := int(binary.BigEndian.Uint16(script[:2]))
	langSysCount := int(binary.BigEndian.Uint16(script[2:4]))
	scriptHeaderEnd := 4 + langSysCount*6
	if scriptHeaderEnd > len(script) {
		return nil, errors.New("goheadless: truncated selected GPOS Script LangSys records")
	}

	// LangSysRecords are a sorted, unique directory just like ScriptRecords.
	// Validate every named language entry, including entries not selected by
	// this shaper, before using the default LangSys.
	type langSysRange struct {
		tag   string
		start int
		end   int
	}
	ranges := make([]langSysRange, 0, langSysCount+1)
	validateLangSys := func(tag string, offset int) error {
		if offset < scriptHeaderEnd || offset > len(script)-6 {
			return fmt.Errorf("goheadless: GPOS LangSysRecord %q has an invalid or truncated offset", tag)
		}
		// Multiple language records may legally alias the same immutable
		// LangSys table. Keep every record's tag so explicit language
		// selection can resolve aliases independently.
		lang := script[offset:]
		if lookupOrder := binary.BigEndian.Uint16(lang[:2]); lookupOrder != 0 {
			return fmt.Errorf("goheadless: GPOS LangSysRecord %q lookupOrder is nonzero (%d at byte offset %d)", tag, lookupOrder, selectedScript+offset)
		}
		count := int(binary.BigEndian.Uint16(lang[4:6]))
		size := 6 + count*2
		if size > len(lang) {
			return fmt.Errorf("goheadless: GPOS LangSysRecord %q has truncated feature indices", tag)
		}
		ranges = append(ranges, langSysRange{tag: tag, start: offset, end: offset + size})
		return nil
	}
	if defaultOffset != 0 {
		if err := validateLangSys("<default>", defaultOffset); err != nil {
			return nil, err
		}
	}
	previousLangSysTag := ""
	for i := 0; i < langSysCount; i++ {
		record := script[4+i*6 : 10+i*6]
		tag := string(record[:4])
		if i > 0 && tag <= previousLangSysTag {
			return nil, errors.New("goheadless: GPOS LangSysRecords are not sorted by unique LangSysTag")
		}
		previousLangSysTag = tag
		offset := int(binary.BigEndian.Uint16(record[4:6]))
		if err := validateLangSys(tag, offset); err != nil {
			return nil, err
		}
	}
	sort.Slice(ranges, func(i, j int) bool {
		if ranges[i].start != ranges[j].start {
			return ranges[i].start < ranges[j].start
		}
		return ranges[i].end < ranges[j].end
	})
	if len(ranges) > 1 {
		maxEnd := ranges[0].end
		maxRange := ranges[0]
		for _, entry := range ranges[1:] {
			// Equal ranges are legal aliases; partial or nested overlap is not.
			if entry.start < maxEnd && (entry.start != maxRange.start || entry.end != maxRange.end) {
				return nil, fmt.Errorf("goheadless: GPOS LangSys tables %q and %q overlap", maxRange.tag, entry.tag)
			}
			if entry.end > maxEnd {
				maxEnd = entry.end
				maxRange = entry
			}
		}
	}
	selectedLangOffset := defaultOffset
	if requestedLanguageTag != "" {
		for _, entry := range ranges {
			if entry.tag == requestedLanguageTag {
				selectedLangOffset = entry.start
				break
			}
		}
	}
	if selectedLangOffset == 0 {
		return nil, nil
	}
	lang := script[selectedLangOffset:]
	lookupOrder := binary.BigEndian.Uint16(lang[:2])
	if lookupOrder != 0 {
		return nil, fmt.Errorf("goheadless: selected GPOS LangSys lookupOrder is nonzero (%d at byte offset %d)", lookupOrder, selectedScript+defaultOffset)
	}
	required := int(binary.BigEndian.Uint16(lang[2:4]))
	count := int(binary.BigEndian.Uint16(lang[4:6]))
	if count > (len(lang)-6)/2 {
		return nil, errors.New("goheadless: truncated selected GPOS feature indices")
	}
	featureCount := int(binary.BigEndian.Uint16(data[featureOffset:]))
	if featureCount > (len(data)-featureOffset-2)/6 {
		return nil, errors.New("goheadless: truncated GPOS FeatureList records")
	}
	featureRecordsEnd := 2 + featureCount*6
	type featureRange struct {
		tag   string
		start int
		end   int
	}
	featureRanges := make([]featureRange, 0, featureCount)
	featureOffsets := make(map[int]bool, featureCount)
	previousFeatureTag := ""
	for i := 0; i < featureCount; i++ {
		record := data[featureOffset+2+i*6 : featureOffset+8+i*6]
		tag := string(record[:4])
		if i > 0 && tag < previousFeatureTag {
			return nil, errors.New("goheadless: GPOS FeatureRecords are not sorted by FeatureTag")
		}
		previousFeatureTag = tag
		relative := int(binary.BigEndian.Uint16(record[4:6]))
		if relative < featureRecordsEnd || relative > len(data)-featureOffset-4 {
			return nil, fmt.Errorf("goheadless: GPOS FeatureRecord %q has an invalid or truncated offset", tag)
		}
		if featureOffsets[relative] {
			return nil, errors.New("goheadless: GPOS FeatureRecords share a Feature table offset")
		}
		featureOffsets[relative] = true
		feature := data[featureOffset+relative:]
		lookupCount := int(binary.BigEndian.Uint16(feature[2:4]))
		featureSize := 4 + lookupCount*2
		if featureSize > len(feature) {
			return nil, fmt.Errorf("goheadless: GPOS FeatureRecord %q has truncated lookup indices", tag)
		}
		paramsOffset := int(binary.BigEndian.Uint16(feature[:2]))
		if paramsOffset != 0 && (paramsOffset < featureSize || paramsOffset >= len(feature)) {
			return nil, fmt.Errorf("goheadless: GPOS FeatureRecord %q has an invalid FeatureParams offset", tag)
		}
		featureRanges = append(featureRanges, featureRange{tag: tag, start: relative, end: relative + featureSize})
	}
	sort.Slice(featureRanges, func(i, j int) bool {
		if featureRanges[i].start != featureRanges[j].start {
			return featureRanges[i].start < featureRanges[j].start
		}
		return featureRanges[i].end < featureRanges[j].end
	})
	if len(featureRanges) > 1 {
		maxEnd := featureRanges[0].end
		maxRange := featureRanges[0]
		for _, entry := range featureRanges[1:] {
			if entry.start < maxEnd {
				return nil, fmt.Errorf("goheadless: GPOS Feature tables %q and %q overlap", maxRange.tag, entry.tag)
			}
			if entry.end > maxEnd {
				maxEnd = entry.end
				maxRange = entry
			}
		}
	}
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
		if (required != 0xffff && index == required) || tag == "kern" || tag == "dist" || tag == "vkrn" || tag == "mark" || tag == "mkmk" || tag == "curs" || tag == "abvm" || tag == "blwm" || tag == "halt" || tag == "vhal" || tag == "vpal" || tag == "valt" || tag == "palt" || tag == "lfbd" || tag == "rtbd" || tag == "opbd" {
			result = append(result, index)
		}
	}
	return result, nil
}

// parseOpenTypeSinglePositioning parses SinglePos formats 1 and 2, including
// bounded Device/VariationIndex references in each ValueRecord. The shaper
// evaluates those adjustments later using DevicePPEM and the GDEF variation store.
func openTypeCoverageTableSize(data []byte) (int, error) {
	if len(data) < 4 {
		return 0, errors.New("goheadless: truncated GPOS Coverage header")
	}
	count := int(binary.BigEndian.Uint16(data[2:4]))
	switch binary.BigEndian.Uint16(data[:2]) {
	case 1:
		if count > (len(data)-4)/2 {
			return 0, errors.New("goheadless: truncated GPOS Coverage format 1 glyph array")
		}
		return 4 + count*2, nil
	case 2:
		if count > (len(data)-4)/6 {
			return 0, errors.New("goheadless: truncated GPOS Coverage format 2 range records")
		}
		return 4 + count*6, nil
	default:
		return 0, errors.New("goheadless: unsupported GPOS Coverage format")
	}
}

// deviceCache is scoped to one subtable and its fixed sibling boundaries.
// Decoded Device tables are immutable and may be shared by ValueRecords.
func resolveOpenTypeValueRecordDevicesBounded(subtable []byte, value *gposPairAdjustment, minimumOffset, coverageOffset int, deviceOffsets []int, deviceCache map[uint16]*gposDeviceTable) error {
	if value == nil {
		return nil
	}
	for i, rawOffset := range value.DeviceOffsets {
		if rawOffset == 0 {
			continue
		}
		offset := int(rawOffset)
		if offset < minimumOffset || offset > len(subtable)-6 || offset == coverageOffset {
			return fmt.Errorf("goheadless: GPOS ValueRecord Device offset %d overlaps inline data or Coverage", offset)
		}
		if device, ok := deviceCache[rawOffset]; ok {
			value.Devices[i] = device
			continue
		}
		end := len(subtable)
		if coverageOffset > offset {
			end = coverageOffset
		}
		// Callers supply sorted sibling offsets; aliases may be present.
		end = contextualSiblingEnd(offset, deviceOffsets, end)
		size, err := openTypeDeviceTableSize(subtable[offset:end])
		if err != nil {
			return err
		}
		if size > end-offset {
			return errors.New("goheadless: GPOS ValueRecord Device table crosses its next sibling")
		}
		device, err := parseOpenTypeDeviceTable(subtable[offset : offset+size])
		if err != nil {
			return err
		}
		value.Devices[i] = &device
		deviceCache[rawOffset] = &device
	}
	return nil
}

func parseOpenTypeSinglePositioning(data []byte, glyphCount uint16) (map[uint16]gposPairAdjustment, error) {
	result := make(map[uint16]gposPairAdjustment)
	if len(data) < 6 {
		return nil, errors.New("goheadless: truncated GPOS SinglePos header")
	}
	format := binary.BigEndian.Uint16(data[:2])
	coverageOffset := int(binary.BigEndian.Uint16(data[2:4]))
	valueFormat := binary.BigEndian.Uint16(data[4:6])
	if valueFormat&^uint16(0x00ff) != 0 {
		return nil, errors.New("goheadless: GPOS SinglePos ValueRecord has reserved format bits")
	}
	recordSize := bits.OnesCount16(valueFormat) * 2
	var values []gposPairAdjustment
	var recordEnd int
	switch format {
	case 1:
		recordEnd = 6 + recordSize
		if recordEnd > len(data) {
			return nil, errors.New("goheadless: truncated GPOS SinglePos format 1 ValueRecord")
		}
		value, err := parseOpenTypeValueRecord(data[6:recordEnd], valueFormat)
		if err != nil {
			return nil, err
		}
		values = []gposPairAdjustment{value}
	case 2:
		if len(data) < 8 {
			return nil, errors.New("goheadless: truncated GPOS SinglePos format 2 header")
		}
		count := int(binary.BigEndian.Uint16(data[6:8]))
		if recordSize != 0 && count > (len(data)-8)/recordSize {
			return nil, errors.New("goheadless: truncated GPOS SinglePos ValueRecords")
		}
		recordEnd = 8 + count*recordSize
		values = make([]gposPairAdjustment, count)
		for i := range values {
			start := 8 + i*recordSize
			value, err := parseOpenTypeValueRecord(data[start:start+recordSize], valueFormat)
			if err != nil {
				return nil, err
			}
			values[i] = value
		}
	default:
		return nil, errors.New("goheadless: unsupported GPOS SinglePos format")
	}
	if coverageOffset < recordEnd || coverageOffset > len(data)-4 {
		return nil, errors.New("goheadless: GPOS SinglePos Coverage overlaps inline ValueRecords or is out of bounds")
	}

	deviceOffsets := make([]int, 0, len(values)*4)
	for _, value := range values {
		for _, rawOffset := range value.DeviceOffsets {
			if rawOffset == 0 {
				continue
			}
			offset := int(rawOffset)
			if offset < recordEnd || offset > len(data)-6 || offset == coverageOffset {
				return nil, errors.New("goheadless: GPOS SinglePos Device offset out of bounds or overlaps Coverage")
			}
			deviceOffsets = append(deviceOffsets, offset)
		}
	}
	sort.Ints(deviceOffsets)
	uniqueDeviceOffsets := deviceOffsets[:0]
	for _, offset := range deviceOffsets {
		if len(uniqueDeviceOffsets) == 0 || uniqueDeviceOffsets[len(uniqueDeviceOffsets)-1] != offset {
			uniqueDeviceOffsets = append(uniqueDeviceOffsets, offset)
		}
	}
	deviceOffsets = uniqueDeviceOffsets

	coverageEnd := contextualSiblingEnd(coverageOffset, deviceOffsets, len(data))
	coverageData := data[coverageOffset:coverageEnd]
	coverageSize, err := openTypeCoverageTableSize(coverageData)
	if err != nil {
		return nil, err
	}
	if coverageSize > len(coverageData) {
		return nil, errors.New("goheadless: GPOS SinglePos Coverage crosses its next sibling")
	}
	coverage, err := parseOpenTypeCoverageAt(coverageData[:coverageSize], 0, glyphCount)
	if err != nil {
		return nil, err
	}
	if format == 2 && len(coverage) != len(values) {
		return nil, errors.New("goheadless: GPOS SinglePos ValueRecord count differs from Coverage")
	}

	deviceCache := make(map[uint16]*gposDeviceTable, len(deviceOffsets))
	for i := range values {
		if err := resolveOpenTypeValueRecordDevicesBounded(data, &values[i], recordEnd, coverageOffset, deviceOffsets, deviceCache); err != nil {
			return nil, err
		}
		if format == 1 {
			for _, glyph := range coverage {
				result[glyph] = values[i]
			}
		} else {
			result[coverage[i]] = values[i]
		}
	}
	return result, nil
}

// parseOpenTypePairPositionFormat1 parses PairPos Format 1 and retains both
// ValueRecords, including bounded Device/VariationIndex references. All glyph
// IDs, pair ordering, and referenced table boundaries are checked before a pair
// is exposed to the shaper.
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
	headerEnd := 10 + pairSetCount*2
	if coverageOffset < headerEnd || coverageOffset > len(data)-4 {
		return nil, errors.New("goheadless: GPOS PairPos Coverage offset out of bounds")
	}
	pairSetOffsets := make([]int, pairSetCount)
	baseOffsets := []int{coverageOffset}
	for i := range pairSetOffsets {
		offset := int(binary.BigEndian.Uint16(data[10+i*2:]))
		if offset < headerEnd || offset > len(data)-2 {
			return nil, errors.New("goheadless: GPOS PairSet offset out of bounds")
		}
		pairSetOffsets[i] = offset
		baseOffsets = append(baseOffsets, offset)
	}
	sort.Ints(baseOffsets)
	for i := 1; i < len(baseOffsets); i++ {
		if baseOffsets[i] == baseOffsets[i-1] {
			return nil, errors.New("goheadless: duplicate GPOS PairPos Coverage or PairSet offset")
		}
	}
	// baseOffsets and allOffsets are sorted, so each sibling boundary can
	// be found without rescanning every PairSet or Device offset.
	siblingData := func(offset int, offsets []int) []byte {
		return data[offset:contextualSiblingEnd(offset, offsets, len(data))]
	}

	recordSize1 := bits.OnesCount16(valueFormat1) * 2
	recordSize2 := bits.OnesCount16(valueFormat2) * 2
	entrySize := 2 + recordSize1 + recordSize2
	type parsedPair struct {
		key    uint32
		first  gposPairAdjustment
		second gposPairAdjustment
	}
	pairs := make([]parsedPair, 0)
	pairRanges := make([][2]int, 0, pairSetCount)
	deviceOffsets := make([]int, 0)
	for i, offset := range pairSetOffsets {
		pairSet := siblingData(offset, baseOffsets)
		if len(pairSet) < 2 {
			return nil, errors.New("goheadless: truncated GPOS PairSet header")
		}
		count := int(binary.BigEndian.Uint16(pairSet[:2]))
		if count > (len(pairSet)-2)/entrySize {
			return nil, errors.New("goheadless: truncated GPOS PairValueRecords")
		}
		pairEnd := offset + 2 + count*entrySize
		pairRanges = append(pairRanges, [2]int{offset, pairEnd})
		var previous uint16
		for j := 0; j < count; j++ {
			entry := pairSet[2+j*entrySize : 2+(j+1)*entrySize]
			secondGlyph := binary.BigEndian.Uint16(entry[:2])
			if secondGlyph >= glyphCount || (j > 0 && secondGlyph <= previous) {
				return nil, errors.New("goheadless: invalid GPOS PairValueRecord second glyph order or range")
			}
			firstValue, parseErr := parseOpenTypeValueRecord(entry[2:2+recordSize1], valueFormat1)
			if parseErr != nil {
				return nil, parseErr
			}
			secondValue, parseErr := parseOpenTypeValueRecord(entry[2+recordSize1:], valueFormat2)
			if parseErr != nil {
				return nil, parseErr
			}
			for _, value := range []*gposPairAdjustment{&firstValue, &secondValue} {
				for _, rawOffset := range value.DeviceOffsets {
					if rawOffset != 0 {
						deviceOffsets = append(deviceOffsets, int(rawOffset))
					}
				}
			}
			pairs = append(pairs, parsedPair{
				key: uint32(0), first: firstValue, second: secondValue,
			})
			pairs[len(pairs)-1].key = uint32(i)<<16 | uint32(secondGlyph)
			previous = secondGlyph
		}
	}

	sort.Ints(deviceOffsets)
	uniqueDeviceOffsets := deviceOffsets[:0]
	for _, offset := range deviceOffsets {
		if offset < headerEnd || offset > len(data)-6 {
			return nil, errors.New("goheadless: GPOS PairPos Device offset out of bounds or overlaps header")
		}
		if len(uniqueDeviceOffsets) == 0 || uniqueDeviceOffsets[len(uniqueDeviceOffsets)-1] != offset {
			uniqueDeviceOffsets = append(uniqueDeviceOffsets, offset)
		}
	}
	deviceOffsets = uniqueDeviceOffsets
	allOffsets, hasOverlappingOffset := mergeSortedOpenTypeOffsets(baseOffsets, deviceOffsets)
	if hasOverlappingOffset {
		return nil, errors.New("goheadless: GPOS PairPos Device offset overlaps Coverage or PairSet")
	}
	// PairSets can be stored in any physical order. Their inline ranges
	// are disjoint because each was parsed within its next sibling boundary.
	// Sweep sorted ranges and sorted Device offsets once to detect overlap.
	slices.SortFunc(pairRanges, func(a, b [2]int) int {
		switch {
		case a[0] < b[0]:
			return -1
		case a[0] > b[0]:
			return 1
		default:
			return 0
		}
	})
	rangeIndex := 0
	for _, offset := range deviceOffsets {
		for rangeIndex < len(pairRanges) && pairRanges[rangeIndex][1] <= offset {
			rangeIndex++
		}
		if rangeIndex < len(pairRanges) && offset >= pairRanges[rangeIndex][0] {
			return nil, errors.New("goheadless: GPOS PairPos Device overlaps PairSet records")
		}
	}

	coverageEnd := contextualSiblingEnd(coverageOffset, allOffsets, len(data))
	coverageData := data[coverageOffset:coverageEnd]
	coverageSize, err := openTypeCoverageTableSize(coverageData)
	if err != nil {
		return nil, err
	}
	if coverageSize > len(coverageData) {
		return nil, errors.New("goheadless: GPOS PairPos Coverage crosses its next sibling")
	}
	coverage, err := parseOpenTypeCoverageAt(coverageData[:coverageSize], 0, glyphCount)
	if err != nil {
		return nil, err
	}
	if len(coverage) != pairSetCount {
		return nil, errors.New("goheadless: GPOS PairSet count does not match Coverage")
	}
	deviceCache := make(map[uint16]*gposDeviceTable, len(deviceOffsets))
	for i := range pairs {
		pairs[i].key = uint32(coverage[pairs[i].key>>16])<<16 | uint32(uint16(pairs[i].key))
		for _, value := range []*gposPairAdjustment{&pairs[i].first, &pairs[i].second} {
			if err := resolveOpenTypeValueRecordDevicesBounded(data, value, headerEnd, coverageOffset, allOffsets, deviceCache); err != nil {
				return nil, err
			}
		}
		firstValue, secondValue := pairs[i].first, pairs[i].second
		firstValue.SecondValueRecordPresent = valueFormat2 != 0
		copy(firstValue.Devices[4:], secondValue.Devices[:4])
		copy(firstValue.DeviceOffsets[4:], secondValue.DeviceOffsets[:4])
		firstValue.SecondXPlacement = secondValue.XPlacement
		firstValue.SecondYPlacement = secondValue.YPlacement
		firstValue.SecondXAdvance = secondValue.XAdvance
		firstValue.SecondYAdvance = secondValue.YAdvance
		result[pairs[i].key] = firstValue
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
	for bit := uint(0); bit < 8; bit++ {
		if format&(1<<bit) == 0 {
			continue
		}
		v := binary.BigEndian.Uint16(data[position:])
		position += 2
		switch bit {
		case 0:
			value.XPlacement = int16(v)
		case 1:
			value.YPlacement = int16(v)
		case 2:
			value.XAdvance = int16(v)
		case 3:
			value.YAdvance = int16(v)
		default:
			value.DeviceOffsets[bit-4] = v
		}
	}
	return value, nil
}

func resolveOpenTypeValueRecordDevices(subtable []byte, value *gposPairAdjustment, minimumOffset int) error {
	if value == nil {
		return nil
	}
	for i, offset := range value.DeviceOffsets {
		if offset == 0 {
			continue
		}
		deviceOffset := int(offset)
		if deviceOffset < minimumOffset || deviceOffset > len(subtable)-6 {
			return fmt.Errorf("goheadless: GPOS ValueRecord Device offset %d out of bounds", deviceOffset)
		}
		device, err := parseOpenTypeDeviceTable(subtable[deviceOffset:])
		if err != nil {
			return err
		}
		value.Devices[i] = &device
	}
	return nil
}

func parseOpenTypeValueRecordAt(subtable []byte, offset int, format uint16, minimumDeviceOffset int) (gposPairAdjustment, error) {
	size := bits.OnesCount16(format) * 2
	if offset < 0 || offset > len(subtable)-size {
		return gposPairAdjustment{}, errors.New("goheadless: GPOS ValueRecord offset out of bounds")
	}
	value, err := parseOpenTypeValueRecord(subtable[offset:offset+size], format)
	if err != nil {
		return value, err
	}
	if err := resolveOpenTypeValueRecordDevices(subtable, &value, minimumDeviceOffset); err != nil {
		return value, err
	}
	return value, nil
}

// applyGPOSReferencedLookupAt applies the supported non-contextual
// positioning subtables of one referenced LookupList entry at a single
// matched input position. It deliberately does not scan the complete run.
const maxGPOSContextualLookupDepth = 32

type gposContextualExecutionKey struct {
	lookupListIndex int
	position        int
}

// validateGPOSLookupExecutionFlag applies the same LookupFlag/GDEF
// compatibility checks at execution time as SFNT parsing. Synthetic lookup
// graphs can bypass parsing, so execution must fail closed as well.
func validateGPOSLookupExecutionFlag(lookup gposPairLookup) error {
	// RightToLeft is a defined LookupFlag bit for all lookup types. It changes
	// cursive attachment direction only; non-cursive lookups must still accept
	// it rather than treating the bit as an unsupported flag.
	return validateGPOSLookupFlag(lookup.lookupFlag, lookup.markFilteringSet, lookup.glyphDefinition)
}

func applyGPOSReferencedLookupAtWithContexts(clusters []ShapedCluster, allLookups []gposPairLookup, lookupListIndex, target int, scale float64, active map[gposContextualExecutionKey]bool, depth int, lookupContexts map[int]*gposDeviceContext, deviceContexts ...*gposDeviceContext) error {
	if depth > maxGPOSContextualLookupDepth {
		return fmt.Errorf("goheadless: contextual GPOS lookup recursion exceeds depth %d", maxGPOSContextualLookupDepth)
	}
	for _, lookup := range allLookups {
		if lookup.lookupListIndex == lookupListIndex {
			if err := validateGPOSLookupExecutionFlag(lookup); err != nil {
				return err
			}
		}
	}
	entry := collectGPOSLookupEntry(allLookups, lookupListIndex)
	return applyGPOSReferencedLookupAtValidatedEntryWithContexts(clusters, allLookups, entry, lookupListIndex, target, scale, active, depth, lookupContexts, deviceContexts...)
}

func applyGPOSReferencedLookupAt(clusters []ShapedCluster, allLookups []gposPairLookup, lookupListIndex, target int, scale float64, active map[gposContextualExecutionKey]bool, depth int, deviceContexts ...*gposDeviceContext) error {
	if depth > maxGPOSContextualLookupDepth {
		return fmt.Errorf("goheadless: contextual GPOS lookup recursion exceeds depth %d", maxGPOSContextualLookupDepth)
	}
	// Validate the complete referenced LookupList entry even when this
	// invocation's target is absent or filtered out. A missing target is a
	// no-op for execution, but it must not hide malformed LookupFlag metadata
	// on the referenced entry (including a malformed sibling subtable).
	for _, lookup := range allLookups {
		if lookup.lookupListIndex != lookupListIndex {
			continue
		}
		if err := validateGPOSLookupExecutionFlag(lookup); err != nil {
			return err
		}
	}
	if target < 0 || target >= len(clusters) || !clusters[target].HasGlyph {
		return nil
	}
	return applyGPOSReferencedLookupAtValidated(clusters, allLookups, lookupListIndex, target, scale, active, depth, deviceContexts...)
}

// applyGPOSReferencedLookupAtValidated is used only after the complete
// referenced LookupList entry has passed LookupFlag validation. The sparse
// contextual transaction preflights each distinct dependency once per rule.
func applyGPOSReferencedLookupAtValidated(clusters []ShapedCluster, allLookups []gposPairLookup, lookupListIndex, target int, scale float64, active map[gposContextualExecutionKey]bool, depth int, deviceContexts ...*gposDeviceContext) error {
	var lookupEntry []gposPairLookup
	for _, lookup := range allLookups {
		if lookup.lookupListIndex == lookupListIndex {
			lookupEntry = append(lookupEntry, lookup)
		}
	}
	return applyGPOSReferencedLookupAtValidatedEntry(clusters, allLookups, lookupEntry, lookupListIndex, target, scale, active, depth, deviceContexts...)
}

// applyGPOSReferencedLookupAtValidatedEntry executes one already-validated
// LookupList entry without rescanning the complete lookup slice. allLookups is
// retained for resolving nested PosLookupRecords; lookupEntry is the compact
// ordered set of subtables belonging to the current entry.
func applyGPOSReferencedLookupAtValidatedEntry(clusters []ShapedCluster, allLookups, lookupEntry []gposPairLookup, lookupListIndex, target int, scale float64, active map[gposContextualExecutionKey]bool, depth int, deviceContexts ...*gposDeviceContext) error {
	return applyGPOSReferencedLookupAtValidatedEntryWithContexts(clusters, allLookups, lookupEntry, lookupListIndex, target, scale, active, depth, nil, deviceContexts...)
}

// validateGPOSLookupDependencyGraph validates the structural dependency graph
// of a referenced Lookup before executing it. A descendant Lookup can be
// filtered at its target glyph, so validating only rules reached during
// execution can hide malformed sibling references in that descendant.
func validateGPOSLookupDependencyGraph(allLookups, entry []gposPairLookup, visiting map[int]bool, validatedAtDepth map[int]int, depth int) error {
	if depth > maxGPOSContextualLookupDepth {
		return fmt.Errorf("goheadless: contextual GPOS lookup recursion exceeds depth %d", maxGPOSContextualLookupDepth)
	}
	if len(entry) == 0 {
		return nil
	}
	lookupIndex := entry[0].lookupListIndex
	if visiting[lookupIndex] {
		return nil
	}
	// A Lookup validated at a deeper (or equal) depth has already exercised
	// a stricter remaining-depth budget. A shallower prior visit must not
	// suppress this traversal: reaching the same node through a longer path
	// can make one of its descendants exceed the recursion limit.
	if previousDepth, ok := validatedAtDepth[lookupIndex]; ok && previousDepth >= depth {
		return nil
	}
	visiting[lookupIndex] = true
	defer delete(visiting, lookupIndex)
	for _, lookup := range entry {
		if err := validateGPOSLookupExecutionFlag(lookup); err != nil {
			return err
		}
		if lookup.unsupported {
			return fmt.Errorf("goheadless: contextual GPOS lookup %d has an unsupported lookup type", lookup.lookupListIndex)
		}
		for ruleSetIndex := 0; ruleSetIndex < 2; ruleSetIndex++ {
			rules := lookup.contextual
			if ruleSetIndex == 1 {
				rules = lookup.chainedContextual
			}
			for _, rule := range rules {
				for _, record := range rule.Records {
					childIndex := int(record.LookupListIndex)
					childEntry := collectGPOSLookupEntry(allLookups, childIndex)
					if len(childEntry) == 0 {
						return fmt.Errorf("goheadless: contextual GPOS LookupList index %d was not parsed", childIndex)
					}
					if err := validateGPOSLookupDependencyGraph(allLookups, childEntry, visiting, validatedAtDepth, depth+1); err != nil {
						return err
					}
				}
			}
		}
	}
	validatedAtDepth[lookupIndex] = depth
	return nil
}

// validateMatchedGPOSContextualDependencies preflights the first rule that
// the referenced Lookup would execute at target. Doing this at the recursive
// dispatch boundary ensures a filtered grandchild cannot hide a malformed
// sibling PosLookupRecord in its matched parent rule.
func validateMatchedGPOSContextualDependencies(clusters []ShapedCluster, allLookups, lookupEntry []gposPairLookup, target int) error {
	if target < 0 || target >= len(clusters) || !clusters[target].HasGlyph {
		return nil
	}
	for parentIndex := range lookupEntry {
		parent := &lookupEntry[parentIndex]
		if len(parent.contextual) == 0 && len(parent.chainedContextual) == 0 {
			continue
		}
		if gposLookupIgnoresGlyph(*parent, clusters[target].GlyphID) {
			continue
		}
		for ruleSetIndex := 0; ruleSetIndex < 2; ruleSetIndex++ {
			rules := parent.contextual
			if ruleSetIndex == 1 {
				rules = parent.chainedContextual
			}
			for _, rule := range rules {
				inputIndices, _, matched := matchOpenTypeContextRuleWithLookupMode(clusters, target, rule, parent, len(rule.Records) != 0)
				if !matched {
					continue
				}
				for _, record := range rule.Records {
					sequence := int(record.SequenceIndex)
					if sequence >= len(inputIndices) {
						return fmt.Errorf("goheadless: contextual GPOS SequenceIndex %d exceeds matched input", sequence)
					}
				}
				for _, record := range rule.Records {
					childIndex := int(record.LookupListIndex)
					childEntry := collectGPOSLookupEntry(allLookups, childIndex)
					if len(childEntry) == 0 {
						return fmt.Errorf("goheadless: contextual GPOS LookupList index %d was not parsed", childIndex)
					}
					for _, child := range childEntry {
						if err := validateGPOSLookupExecutionFlag(child); err != nil {
							return err
						}
						if child.unsupported {
							return fmt.Errorf("goheadless: contextual GPOS lookup %d has an unsupported lookup type", child.lookupListIndex)
						}
					}
				}
				// Execution stops at the first matching rule in this Lookup.
				return nil
			}
		}
	}
	return nil
}
func applyGPOSReferencedLookupAtValidatedEntryWithContexts(clusters []ShapedCluster, allLookups, lookupEntry []gposPairLookup, lookupListIndex, target int, scale float64, active map[gposContextualExecutionKey]bool, depth int, lookupContexts map[int]*gposDeviceContext, deviceContexts ...*gposDeviceContext) (resultErr error) {
	if depth > maxGPOSContextualLookupDepth {
		return fmt.Errorf("goheadless: contextual GPOS lookup recursion exceeds depth %d", maxGPOSContextualLookupDepth)
	}
	// Resolve and validate the complete child Lookup entry before treating
	// an absent target as a no-op. Invalid metadata belongs to the Lookup, not
	// to a particular glyph position, and must not be hidden by target absence.
	if len(lookupEntry) == 0 {
		return fmt.Errorf("goheadless: contextual GPOS LookupList index %d was not parsed", lookupListIndex)
	}
	for _, lookup := range lookupEntry {
		if err := validateGPOSLookupExecutionFlag(lookup); err != nil {
			return err
		}
	}
	for _, lookup := range lookupEntry {
		if lookup.unsupported {
			return fmt.Errorf("goheadless: contextual GPOS lookup %d has an unsupported lookup type", lookup.lookupListIndex)
		}
	}
	validatedDependencies := make(map[int]int)
	if err := validateGPOSLookupDependencyGraph(allLookups, lookupEntry, make(map[int]bool), validatedDependencies, depth); err != nil {
		return err
	}
	if target < 0 || target >= len(clusters) || !clusters[target].HasGlyph {
		return nil
	}
	if err := validateMatchedGPOSContextualDependencies(clusters, allLookups, lookupEntry, target); err != nil {
		return err
	}
	// Every referenced LookupList entry owns a cache distinct from its parent.
	// The rule-scoped registry retains that context across repeated
	// PosLookupRecords targeting the same child entry; a nil registry preserves
	// the one-call isolation used by direct callers.
	lookupDeviceContext, hasLookupContext := lookupContexts[lookupListIndex]
	// A nil registry value is equivalent to an absent entry for execution,
	// but preserve the caller's original map shape if this attempt fails.
	hadNilLookupContext := hasLookupContext && lookupDeviceContext == nil
	if !hasLookupContext || lookupDeviceContext == nil {
		lookupDeviceContext = gposLookupDeviceContext(firstGPOSDeviceContext(deviceContexts))
		if lookupDeviceContext == nil {
			// A child Lookup still needs match-state ownership when no
			// VariationIndex device context is required.
			lookupDeviceContext = &gposDeviceContext{}
		}
		if lookupContexts != nil {
			lookupContexts[lookupListIndex] = lookupDeviceContext
			// A child context is published optimistically so nested records in
			// this execution can reuse it. If execution fails, remove only the
			// context created by this call; previously retained successful
			// contexts remain owned by their caller.
			defer func() {
				if resultErr != nil {
					if hadNilLookupContext {
						lookupContexts[lookupListIndex] = nil
					} else {
						delete(lookupContexts, lookupListIndex)
					}
				}
			}()
		}
	} else {
		// Re-entering a child Lookup can update its VariationIndex memoization
		// and cursive pair-consumption state before a later sibling subtable
		// fails. Preserve the pre-call state so a failed re-entry is atomic
		// without replacing the caller-owned context or its backing storage.
		var cacheBefore gposVariationDeviceCache
		hasCache := lookupDeviceContext.variationCache != nil
		if hasCache {
			cacheBefore = *lookupDeviceContext.variationCache
		}
		cursiveStateBefore := lookupDeviceContext.cursiveMatchState
		var cursiveEntriesBefore map[uint64]bool
		if cursiveStateBefore != nil {
			cursiveEntriesBefore = make(map[uint64]bool, len(cursiveStateBefore))
			for pair, matched := range cursiveStateBefore {
				cursiveEntriesBefore[pair] = matched
			}
		}
		defer func() {
			if resultErr == nil {
				return
			}
			if hasCache {
				*lookupDeviceContext.variationCache = cacheBefore
			} else {
				// A previously retained context may not yet own a cache.
				// Attachment helpers can lazily publish one during this
				// execution; failed re-entry must restore the original nil
				// ownership state rather than leaking that partial cache.
				lookupDeviceContext.variationCache = nil
			}
			if cursiveStateBefore == nil {
				lookupDeviceContext.cursiveMatchState = nil
				return
			}
			clear(cursiveStateBefore)
			for pair, matched := range cursiveEntriesBefore {
				cursiveStateBefore[pair] = matched
			}
			lookupDeviceContext.cursiveMatchState = cursiveStateBefore
		}()
	}
	for _, lookup := range lookupEntry {
		if len(lookup.contextual) != 0 || len(lookup.chainedContextual) != 0 {
			matched, _, err := applyGPOSContextualLookupAt(clusters, allLookups, lookup.lookupListIndex, target, scale, active, depth, lookupDeviceContext)
			if err != nil {
				return err
			}
			if matched {
				return nil
			}
			continue
		}
		if lookup.single != nil {
			if gposLookupIgnoresGlyph(lookup, clusters[target].GlyphID) {
				continue
			}
			if value, ok := lookup.single[clusters[target].GlyphID]; ok {
				cluster := &clusters[target]
				return applyOpenTypeGPOSValueRecord(cluster, value, scale, lookupDeviceContext)
			}
		}
		if lookup.format1 != nil || lookup.classMatrix != nil {
			if gposLookupIgnoresGlyph(lookup, clusters[target].GlyphID) {
				continue
			}
			rightIndex := nextGPOSLookupGlyph(clusters, target+1, lookup)
			if rightIndex < 0 {
				continue
			}
			value, ok := lookup.adjustment(clusters[target].GlyphID, clusters[rightIndex].GlyphID)
			if !ok {
				continue
			}
			left, right := &clusters[target], &clusters[rightIndex]
			return applyOpenTypeGPOSPairValueRecords(left, right, value, scale, lookupDeviceContext)
		}
		// Attachment lookups operate on a run because their anchor search
		// needs neighboring glyphs. Restrict their match state to this one
		// PosLookupRecord target while retaining the complete cluster stream
		// for base/mark traversal and ligature component metadata.
		if lookup.markBase != nil || lookup.markLigature != nil || lookup.markMark != nil {
			matched := make(map[int]bool, len(clusters))
			for i := range clusters {
				if i != target {
					matched[i] = true
				}
			}
			lookup.matchedAttachmentGlyphs = matched
			shaped := &ShapedText{Clusters: clusters}
			// The enclosing contextual Lookup already owns the staged run and
			// child Lookup context. Execute in place so a successful target
			// match is visible to the shared per-record match-state map and
			// later subtables cannot incorrectly run after the first match.
			if lookup.markBase != nil {
				if err := applyOpenTypeMarkToBaseWithLookupInPlace(shaped, lookup.markBase, &lookup, scale, lookupDeviceContext); err != nil {
					return err
				}
			}
			if lookup.markLigature != nil {
				if err := applyOpenTypeMarkToLigatureWithLookupInPlace(shaped, lookup.markLigature, &lookup, scale, lookupDeviceContext); err != nil {
					return err
				}
			}
			if lookup.markMark != nil {
				if err := applyOpenTypeMarkToMarkWithLookupInPlace(shaped, lookup.markMark, &lookup, scale, lookupDeviceContext); err != nil {
					return err
				}
			}
			if matched[target] {
				return nil
			}
			continue
		}
		if lookup.cursive != nil {
			leftIndex := target
			if gposLookupIgnoresGlyph(lookup, clusters[leftIndex].GlyphID) {
				continue
			}
			rightIndex := nextGPOSLookupGlyph(clusters, leftIndex+1, lookup)
			if rightIndex < 0 {
				// A PosLookupRecord applies at its target glyph. For CursivePos
				// that target can be the second glyph of an attachment pair, so
				// fall back to the preceding glyph in the child's visible stream.
				leftIndex = previousGPOSLookupGlyph(clusters, target-1, lookup)
				if leftIndex < 0 {
					continue
				}
				rightIndex = target
			}
			pairKey := uint64(uint32(leftIndex))<<32 | uint64(uint32(rightIndex))
			// Keep only successfully consumed target pairs in the child
			// Lookup context. The temporary map masks every other pair for
			// this PosLookupRecord, while the persistent map prevents a later
			// sibling record from applying the same pair a second time.
			processed := lookupDeviceContext.cursiveMatchState
			matched := make(map[uint64]bool, len(processed)+len(clusters))
			for key, wasMatched := range processed {
				if wasMatched {
					matched[key] = true
				}
			}
			for i := 0; i < len(clusters); i++ {
				left := nextGPOSLookupGlyph(clusters, i, lookup)
				if left < 0 {
					break
				}
				right := nextGPOSLookupGlyph(clusters, left+1, lookup)
				if right < 0 {
					break
				}
				key := uint64(uint32(left))<<32 | uint64(uint32(right))
				if key != pairKey {
					matched[key] = true
				}
				i = left
			}
			lookup.matchedCursivePairs = matched
			// This is already inside a parent contextual transaction. Execute the child
			// Lookup in place so repeated PosLookupRecords reuse its Lookup-scoped
			// VariationIndex cache; the public wrapper deliberately isolates direct
			// callers and would discard these child-cache writes.
			if err := applySelectedGPOSCursiveSubtableInPlace(&ShapedText{Clusters: clusters}, lookup.cursive, &lookup, scale, lookupDeviceContext); err != nil {
				return err
			}
			if matched[pairKey] {
				if lookupDeviceContext.cursiveMatchState == nil {
					lookupDeviceContext.cursiveMatchState = make(map[uint64]bool)
				}
				lookupDeviceContext.cursiveMatchState[pairKey] = true
				return nil
			}
			continue
		}
	}
	return nil
}

// applyGPOSContextualSparseRecords executes SinglePos and PairPos-only
// dependency graphs with a sparse rollback journal. SinglePos mutates its
// target cluster; PairPos mutates the target and the next non-ignored glyph.
// The caller retains full staging for attachment, cursive, and nested
// contextual dependencies.
func gposLookupEntryIsSparsePositioningOnly(lookups []gposPairLookup, lookupListIndex int) (bool, error) {
	found := false
	for _, lookup := range lookups {
		if lookup.lookupListIndex != lookupListIndex {
			continue
		}
		found = true
		pairPos := lookup.format1 != nil || lookup.coverage != nil || lookup.classMatrix != nil
		if lookup.unsupported || (lookup.single == nil && !pairPos) ||
			lookup.markBase != nil || lookup.markLigature != nil || lookup.markMark != nil || lookup.cursive != nil ||
			len(lookup.contextual) != 0 || len(lookup.chainedContextual) != 0 {
			return false, nil
		}
	}
	return found, nil
}

func gposContextualLookupSparsePositioningOnly(lookups []gposPairLookup, lookupListIndex int) (singleOnly, hasRecords bool, err error) {
	entry := collectGPOSLookupEntry(lookups, lookupListIndex)
	return gposContextualLookupSparsePositioningOnlyEntry(lookups, entry)
}

// gposContextualLookupSparsePositioningOnlyEntry classifies dependencies for
// an already collected parent Lookup entry. The whole-Lookup executor reuses
// its entry slice here instead of scanning all parsed lookups a second time.
func gposContextualLookupSparsePositioningOnlyEntry(lookups, entry []gposPairLookup) (singleOnly, hasRecords bool, err error) {
	// Most rules reference only a few distinct dependencies. Keep those keys
	// inline and promote to a map only when the ninth unique dependency is
	// encountered; repeated records then avoid rescanning the same LookupList
	// entry without imposing a map allocation on the common small-rule path.
	var classifiedSmall [8]int
	classifiedCount := 0
	var classifiedLarge map[int]struct{}
	for _, parent := range entry {
		for ruleSetIndex := 0; ruleSetIndex < 2; ruleSetIndex++ {
			rules := parent.contextual
			if ruleSetIndex == 1 {
				rules = parent.chainedContextual
			}
			for _, rule := range rules {
				for _, record := range rule.Records {
					hasRecords = true
					dependencyIndex := int(record.LookupListIndex)
					classified := false
					if classifiedLarge != nil {
						_, classified = classifiedLarge[dependencyIndex]
					} else {
						for i := 0; i < classifiedCount; i++ {
							if classifiedSmall[i] == dependencyIndex {
								classified = true
								break
							}
						}
					}
					if classified {
						continue
					}
					ok, validationErr := gposLookupEntryIsSparsePositioningOnly(lookups, dependencyIndex)
					if validationErr != nil {
						return false, true, validationErr
					}
					if !ok {
						return false, true, nil
					}
					if classifiedLarge != nil {
						classifiedLarge[dependencyIndex] = struct{}{}
					} else if classifiedCount < len(classifiedSmall) {
						classifiedSmall[classifiedCount] = dependencyIndex
						classifiedCount++
					} else {
						classifiedLarge = make(map[int]struct{}, classifiedCount*2)
						for i := 0; i < classifiedCount; i++ {
							classifiedLarge[classifiedSmall[i]] = struct{}{}
						}
						classifiedLarge[dependencyIndex] = struct{}{}
					}
				}
			}
		}
	}
	return true, hasRecords, nil
}

// gposContextualDependencyHashSlot mixes the low, bounded LookupList index
// bits before selecting a power-of-two probe-table bucket. This avoids
// clustering when valid indices share the table's low-bit pattern.
func gposContextualDependencyHashSlot(lookupListIndex, tableMask, hashShift int) int {
	key := uint32(lookupListIndex)
	key ^= key >> 8
	key *= uint32(2654435761)
	return int(key>>uint(hashShift)) & tableMask
}

type gposContextualDependency struct {
	lookupListIndex int
	entry           []gposPairLookup
	validated       bool
	hasPairPos      bool
}

const gposContextualLinearDependencyLimit = 8

func buildGPOSContextualDependencies(records []gposLookupRecord) ([]gposContextualDependency, []uint16, []uint32, int, int) {
	// Tiny contextual rules are common and cheaper to resolve with a short
	// linear scan than to allocate a probe table. Larger uint16-bounded record
	// lists use open addressing to avoid quadratic dependency discovery.
	useDependencyIndex := len(records) > gposContextualLinearDependencyLimit
	dependencyCapacity := len(records)
	if useDependencyIndex && dependencyCapacity > 16 {
		// The record-to-dependency mapping is record-sized, but the unique
		// dependency descriptors often are not. Let this slice grow with the
		// number of distinct LookupList indices instead of reserving per record.
		dependencyCapacity = 16
	}
	dependencies := make([]gposContextualDependency, 0, dependencyCapacity)
	recordDependencies := make([]uint16, len(records))
	var dependencySlots []uint32
	tableMask := 0
	hashShift := 0
	if useDependencyIndex {
		// Start small: many records commonly reuse the same one or two
		// LookupList entries. Grow only when the unique dependency count
		// requires it, rather than sizing from the record count up front.
		const initialDependencyTableSize = 16
		dependencySlots = make([]uint32, initialDependencyTableSize)
		tableMask = initialDependencyTableSize - 1
		hashShift = 32 - (bits.Len(uint(initialDependencyTableSize)) - 1)
	}
	for recordIndex, record := range records {
		lookupListIndex := int(record.LookupListIndex)
		dependencyIndex := -1
		if useDependencyIndex {
			slot := gposContextualDependencyHashSlot(lookupListIndex, tableMask, hashShift)
			for dependencySlots[slot] != 0 {
				dependencyIndex = int(dependencySlots[slot]) - 1
				if dependencies[dependencyIndex].lookupListIndex == lookupListIndex {
					break
				}
				slot = (slot + 1) & tableMask
			}
			if dependencySlots[slot] == 0 {
				dependencyIndex = len(dependencies)
				dependencies = append(dependencies, gposContextualDependency{lookupListIndex: lookupListIndex})
				dependencySlots[slot] = uint32(dependencyIndex + 1)
				if len(dependencies)*2 > len(dependencySlots) {
					newSlots := make([]uint32, len(dependencySlots)*2)
					newMask := len(newSlots) - 1
					newShift := 32 - (bits.Len(uint(len(newSlots))) - 1)
					for index := range dependencies {
						newSlot := gposContextualDependencyHashSlot(dependencies[index].lookupListIndex, newMask, newShift)
						for newSlots[newSlot] != 0 {
							newSlot = (newSlot + 1) & newMask
						}
						newSlots[newSlot] = uint32(index + 1)
					}
					dependencySlots = newSlots
					tableMask = newMask
					hashShift = newShift
				}
			}
		} else {
			for i := range dependencies {
				if dependencies[i].lookupListIndex == lookupListIndex {
					dependencyIndex = i
					break
				}
			}
			if dependencyIndex < 0 {
				dependencyIndex = len(dependencies)
				dependencies = append(dependencies, gposContextualDependency{lookupListIndex: lookupListIndex})
			}
		}
		recordDependencies[recordIndex] = uint16(dependencyIndex)
	}
	return dependencies, recordDependencies, dependencySlots, tableMask, hashShift
}

func applyGPOSContextualSparseRecords(clusters []ShapedCluster, lookups []gposPairLookup, records []gposLookupRecord, inputIndices []int, scale float64, active map[gposContextualExecutionKey]bool, depth int, deviceContext *gposDeviceContext, transactionJournal map[int]ShapedCluster, childLookupContextRegistries ...map[int]*gposDeviceContext) (bool, error) {
	var childLookupContexts map[int]*gposDeviceContext
	if len(childLookupContextRegistries) != 0 {
		childLookupContexts = childLookupContextRegistries[0]
	}
	if childLookupContexts == nil {
		childLookupContexts = make(map[int]*gposDeviceContext)
	}
	// Keep dependency descriptors in first-record order; parsed lookups are
	// attached below in source order.
	dependencies, recordDependencies, dependencySlots, tableMask, hashShift := buildGPOSContextualDependencies(records)
	useDependencyIndex := len(records) > gposContextualLinearDependencyLimit
	// Attach parsed lookups in source order. Large rules use the same probe
	// index; tiny rules avoid the index allocation and use bounded linear work.
	for _, lookup := range lookups {
		dependencyIndex := -1
		if useDependencyIndex {
			slot := gposContextualDependencyHashSlot(lookup.lookupListIndex, tableMask, hashShift)
			for dependencySlots[slot] != 0 {
				candidate := int(dependencySlots[slot]) - 1
				if dependencies[candidate].lookupListIndex == lookup.lookupListIndex {
					dependencyIndex = candidate
					break
				}
				slot = (slot + 1) & tableMask
			}
		} else {
			for i := range dependencies {
				if dependencies[i].lookupListIndex == lookup.lookupListIndex {
					dependencyIndex = i
					break
				}
			}
		}
		if dependencyIndex >= 0 {
			dependencies[dependencyIndex].entry = append(dependencies[dependencyIndex].entry, lookup)
		}
	}
	hasPairPos := false
	for recordIndex := range records {
		dependency := &dependencies[recordDependencies[recordIndex]]
		if len(dependency.entry) == 0 {
			return false, nil
		}
		if dependency.validated {
			hasPairPos = hasPairPos || dependency.hasPairPos
			continue
		}
		// Preserve the original error precedence: validate every subtable's
		// LookupFlag before classifying whether the entry is sparse-safe.
		for _, lookup := range dependency.entry {
			if err := validateGPOSLookupExecutionFlag(lookup); err != nil {
				return false, err
			}
		}
		for _, lookup := range dependency.entry {
			pairPos := lookup.format1 != nil || lookup.coverage != nil || lookup.classMatrix != nil
			dependency.hasPairPos = dependency.hasPairPos || pairPos
			if lookup.unsupported || (lookup.single == nil && !pairPos) ||
				lookup.markBase != nil || lookup.markLigature != nil || lookup.markMark != nil || lookup.cursive != nil ||
				len(lookup.contextual) != 0 || len(lookup.chainedContextual) != 0 {
				return false, nil
			}
		}
		hasPairPos = hasPairPos || dependency.hasPairPos
		dependency.validated = true
	}
	// Save each target immediately before its record. Repeated targets are
	// intentional: reverse replay restores the exact pre-transaction value.
	type undoEntry struct {
		index int
		value ShapedCluster
	}
	// PairPos only changes positioning fields, never glyph identity. Resolve
	// each subtable's accepted right neighbor before execution so the journal
	// can reserve its exact size without overallocating when no neighbor exists.
	// SinglePos-only transactions do not need either PairPos index slice.
	// hasPairPos was accumulated during dependency preflight, avoiding another
	// traversal of the matched records and their resolved subtable entries.
	var recordPairOffsets, pairRightIndices []int
	if hasPairPos {
		recordPairOffsets = make([]int, len(records)+1)
		for recordIndex, record := range records {
			target := inputIndices[int(record.SequenceIndex)]
			dependency := &dependencies[recordDependencies[recordIndex]]
			for _, lookup := range dependency.entry {
				if lookup.format1 == nil && lookup.coverage == nil && lookup.classMatrix == nil {
					continue
				}
				if right := nextGPOSLookupGlyph(clusters, target+1, lookup); right >= 0 {
					pairRightIndices = append(pairRightIndices, right)
				}
			}
			recordPairOffsets[recordIndex+1] = len(pairRightIndices)
		}
	}
	// A matched rule is one transaction for both glyph positioning and
	// its rule-scoped child Lookup contexts. Successful earlier records may
	// have populated caches before a later child fails; discard only contexts
	// created by this invocation, preserving contexts owned by its caller.
	type createdLookupContext struct {
		lookupIndex int
		hadNilEntry bool
	}
	createdLookupContexts := make([]createdLookupContext, 0, len(records))
	type retainedLookupContextSnapshot struct {
		lookupIndex int
		context     *gposDeviceContext
		cache       *gposVariationDeviceCache
		cacheValue  gposVariationDeviceCache
		coordinates []float64
	}
	retainedLookupContexts := make([]retainedLookupContextSnapshot, 0, len(records))
	seenRetainedLookupContexts := make(map[int]struct{}, len(records))
	rollbackLookupContexts := func() {
		// Restore contexts that were already owned by the caller before this
		// rule began. Per-record rollback only reaches the state immediately
		// before the failing record; it cannot undo successful earlier records
		// in this same sparse transaction.
		for i := len(retainedLookupContexts) - 1; i >= 0; i-- {
			snapshot := retainedLookupContexts[i]
			if snapshot.cache != nil {
				copy(snapshot.coordinates, snapshot.cacheValue.coordinates)
				snapshot.cacheValue.coordinates = snapshot.coordinates
				*snapshot.cache = snapshot.cacheValue
			}
			snapshot.context.variationCache = snapshot.cache
			childLookupContexts[snapshot.lookupIndex] = snapshot.context
		}
		for _, created := range createdLookupContexts {
			if created.hadNilEntry {
				childLookupContexts[created.lookupIndex] = nil
			} else {
				delete(childLookupContexts, created.lookupIndex)
			}
		}
	}
	undo := make([]undoEntry, 0, len(records)+len(pairRightIndices))
	for recordIndex, record := range records {
		target := inputIndices[int(record.SequenceIndex)]
		dependency := &dependencies[recordDependencies[recordIndex]]
		if transactionJournal != nil {
			if _, exists := transactionJournal[target]; !exists {
				transactionJournal[target] = clusters[target]
			}
		}
		undo = append(undo, undoEntry{index: target, value: clusters[target]})
		// PairPos may also update the accepted right neighbor. Keep duplicate
		// snapshots in subtable order so reverse replay restores intermediate
		// values exactly, without a per-record deduplication map.
		if hasPairPos {
			for _, right := range pairRightIndices[recordPairOffsets[recordIndex]:recordPairOffsets[recordIndex+1]] {
				if transactionJournal != nil {
					if _, exists := transactionJournal[right]; !exists {
						transactionJournal[right] = clusters[right]
					}
				}
				undo = append(undo, undoEntry{index: right, value: clusters[right]})
			}
		}
		retainedContext, registryEntryExists := childLookupContexts[dependency.lookupListIndex]
		// A present nil entry is uninitialized, not a retained context. Keep
		// its original map shape so a later sparse-rule rollback can restore it.
		hadNilLookupContext := registryEntryExists && retainedContext == nil
		hadLookupContext := retainedContext != nil
		if hadLookupContext {
			if _, captured := seenRetainedLookupContexts[dependency.lookupListIndex]; !captured {
				snapshot := retainedLookupContextSnapshot{
					lookupIndex: dependency.lookupListIndex,
					context:     retainedContext,
					cache:       retainedContext.variationCache,
				}
				if snapshot.cache != nil {
					snapshot.cacheValue = *snapshot.cache
					snapshot.coordinates = snapshot.cache.coordinates
					// Preserve both the original backing storage and its contents
					// if a future cache operation mutates the slice in place.
					snapshot.cacheValue.coordinates = append([]float64(nil), snapshot.coordinates...)
				}
				retainedLookupContexts = append(retainedLookupContexts, snapshot)
				seenRetainedLookupContexts[dependency.lookupListIndex] = struct{}{}
			}
		}
		if err := applyGPOSReferencedLookupAtValidatedEntryWithContexts(clusters, lookups, dependency.entry, dependency.lookupListIndex, target, scale, active, depth+1, childLookupContexts, deviceContext); err != nil {
			for i := len(undo) - 1; i >= 0; i-- {
				clusters[undo[i].index] = undo[i].value
			}
			rollbackLookupContexts()
			return true, err
		}
		if !hadLookupContext {
			if _, exists := childLookupContexts[dependency.lookupListIndex]; exists {
				createdLookupContexts = append(createdLookupContexts, createdLookupContext{
					lookupIndex: dependency.lookupListIndex,
					hadNilEntry: hadNilLookupContext,
				})
			}
		}
	}
	return true, nil
}

func applyGPOSContextualLookupAt(clusters []ShapedCluster, lookups []gposPairLookup, lookupListIndex, position int, scale float64, active map[gposContextualExecutionKey]bool, depth int, deviceContexts ...*gposDeviceContext) (bool, int, error) {
	return applyGPOSContextualLookupAtWithJournal(clusters, lookups, lookupListIndex, position, scale, active, depth, firstGPOSDeviceContext(deviceContexts), nil)
}

func firstGPOSDeviceContext(deviceContexts []*gposDeviceContext) *gposDeviceContext {
	if len(deviceContexts) == 0 {
		return nil
	}
	return deviceContexts[0]
}

func applyGPOSContextualLookupAtWithJournal(clusters []ShapedCluster, lookups []gposPairLookup, lookupListIndex, position int, scale float64, active map[gposContextualExecutionKey]bool, depth int, deviceContext *gposDeviceContext, transactionJournal map[int]ShapedCluster) (bool, int, error) {
	if depth > maxGPOSContextualLookupDepth {
		return false, position, fmt.Errorf("goheadless: contextual GPOS lookup recursion exceeds depth %d", maxGPOSContextualLookupDepth)
	}
	// Every parsed subtable belonging to one LookupList entry shares the
	// same LookupFlag. Validate the complete entry before considering its
	// contextual subtables so synthetic lookup graphs cannot hide an invalid
	// flag on a sibling subtable.
	for _, lookup := range lookups {
		if lookup.lookupListIndex != lookupListIndex {
			continue
		}
		if err := validateGPOSLookupExecutionFlag(lookup); err != nil {
			return false, position, err
		}
	}
	return applyGPOSContextualLookupAtWithJournalValidated(clusters, lookups, lookupListIndex, position, scale, active, depth, deviceContext, transactionJournal)
}

// applyGPOSContextualLookupAtWithJournalValidated executes a lookup after its
// complete LookupList entry has had LookupFlags validated by the caller. The
// whole-Lookup path validates once before scanning cluster positions, while
// recursive references continue to use the validating wrapper above.
func applyGPOSContextualLookupAtWithJournalValidated(clusters []ShapedCluster, lookups []gposPairLookup, lookupListIndex, position int, scale float64, active map[gposContextualExecutionKey]bool, depth int, deviceContext *gposDeviceContext, transactionJournal map[int]ShapedCluster) (bool, int, error) {
	// The single-position path scans the original lookup slice directly.
	// Materializing a filtered entry here allocated once even for a
	// record-free rule, whose successful execution otherwise needs no
	// temporary storage. Whole-Lookup execution still preselects its entry
	// once because it reuses that entry across every cluster position.
	return applyGPOSContextualLookupAtWithJournalValidatedEntry(clusters, lookups, nil, lookupListIndex, position, scale, active, depth, deviceContext, transactionJournal)
}

// collectGPOSLookupEntry returns the ordered subtables for one LookupList
// entry. The two-pass allocation avoids growing a temporary slice while
// preserving parsed subtable order.
func collectGPOSLookupEntry(lookups []gposPairLookup, lookupListIndex int) []gposPairLookup {
	count := 0
	for _, lookup := range lookups {
		if lookup.lookupListIndex == lookupListIndex {
			count++
		}
	}
	if count == 0 {
		return nil
	}
	entry := make([]gposPairLookup, count)
	next := 0
	for _, lookup := range lookups {
		if lookup.lookupListIndex == lookupListIndex {
			entry[next] = lookup
			next++
		}
	}
	return entry
}

// applyGPOSContextualLookupAtWithJournalValidatedEntry scans only the
// preselected subtables for the current LookupList entry. allLookups remains
// available for resolving nested PosLookupRecords.
func applyGPOSContextualLookupAtWithJournalValidatedEntry(clusters []ShapedCluster, allLookups, entry []gposPairLookup, lookupListIndex, position int, scale float64, active map[gposContextualExecutionKey]bool, depth int, deviceContext *gposDeviceContext, transactionJournal map[int]ShapedCluster) (bool, int, error) {
	if depth > maxGPOSContextualLookupDepth {
		return false, position, fmt.Errorf("goheadless: contextual GPOS lookup recursion exceeds depth %d", maxGPOSContextualLookupDepth)
	}
	if active == nil {
		// A nil map represents an empty invocation-local execution path.
		// Initialize it before recording the current Lookup to avoid a panic.
		active = make(map[gposContextualExecutionKey]bool)
	}
	key := gposContextualExecutionKey{lookupListIndex: lookupListIndex, position: position}
	if active[key] {
		return false, position, fmt.Errorf("goheadless: cyclic contextual GPOS lookup reference at lookup %d position %d", lookupListIndex, position)
	}
	active[key] = true
	defer delete(active, key)
	matched, lastInput, err := applyGPOSContextualLookupAtWithJournalValidatedEntryBody(clusters, allLookups, entry, lookupListIndex, position, scale, active, depth, deviceContext, transactionJournal)
	return matched, lastInput, err
}

func applyGPOSContextualLookupAtWithJournalValidatedEntryBody(clusters []ShapedCluster, allLookups, entry []gposPairLookup, lookupListIndex, position int, scale float64, active map[gposContextualExecutionKey]bool, depth int, deviceContext *gposDeviceContext, transactionJournal map[int]ShapedCluster) (bool, int, error) {

	parents := entry
	if parents == nil {
		parents = allLookups
	}
	for parentIndex := range parents {
		parent := parents[parentIndex]
		if parent.lookupListIndex != lookupListIndex {
			continue
		}
		if len(parent.contextual) == 0 && len(parent.chainedContextual) == 0 {
			continue
		}
		// LookupFlag applies to the glyph at the PosLookupRecord target too.
		// The contextual matcher intentionally keeps its starting glyph in
		// the visible stream, so reject an ignored start glyph here before
		// attempting any rule (the matcher filters only surrounding glyphs).
		if position < 0 || position >= len(clusters) || !clusters[position].HasGlyph {
			continue
		}
		// LookupFlag applies to every glyph processed by this Lookup, including
		// the first input glyph. The matcher filters only surrounding glyphs,
		// so reject an ignored start/target glyph before attempting any rule.
		if gposLookupIgnoresGlyph(parent, clusters[position].GlyphID) {
			continue
		}
		// Keep the encoded rule-set precedence without constructing a
		// temporary slice for every parent lookup at every cluster position.
		for ruleSetIndex := 0; ruleSetIndex < 2; ruleSetIndex++ {
			rules := parent.contextual
			if ruleSetIndex == 1 {
				rules = parent.chainedContextual
			}
			for _, rule := range rules {
				inputIndices, lastInput, matched := matchOpenTypeContextRuleWithLookupMode(clusters, position, rule, &parents[parentIndex], len(rule.Records) != 0)
				if !matched {
					continue
				}
				// A matched rule without PosLookupRecords only consumes its
				// input sequence; it needs neither Input indices nor a staged
				// cluster copy.
				if len(rule.Records) == 0 {
					return true, lastInput, nil
				}
				// Validate every record's SequenceIndex before staging the full
				// run. A malformed later record must not force a cluster clone or
				// leave earlier records partially applied.
				for _, record := range rule.Records {
					sequence := int(record.SequenceIndex)
					if sequence >= len(inputIndices) {
						return false, position, fmt.Errorf("goheadless: contextual GPOS SequenceIndex %d exceeds matched input", sequence)
					}
				}
				// Resolve every PosLookupRecord dependency before executing any
				// child. A malformed later LookupList reference is a property of
				// the matched rule and must not be hidden by an earlier child
				// whose target glyph is filtered by that child's LookupFlag.
				// Preflight also keeps LookupFlag/unsupported-entry errors ahead
				// of all staged descendant mutations.
				for _, record := range rule.Records {
					lookupListIndex := int(record.LookupListIndex)
					childEntry := collectGPOSLookupEntry(allLookups, lookupListIndex)
					if len(childEntry) == 0 {
						return false, position, fmt.Errorf("goheadless: contextual GPOS LookupList index %d was not parsed", lookupListIndex)
					}
					for _, child := range childEntry {
						if err := validateGPOSLookupExecutionFlag(child); err != nil {
							return false, position, err
						}
						if child.unsupported {
							return false, position, fmt.Errorf("goheadless: contextual GPOS lookup %d has an unsupported lookup type", child.lookupListIndex)
						}
					}
					// Validate descendants here, while the parent rule is
					// already known to match and before sparse/full execution
					// classification can route around recursive dispatch.
					if err := validateGPOSLookupDependencyGraph(allLookups, childEntry, make(map[int]bool), make(map[int]int), depth+1); err != nil {
						return false, position, err
					}
				}
				// SinglePos-only dependency graphs touch only their record
				// targets; use a compact undo journal instead of cloning the run.
				childLookupContexts := make(map[int]*gposDeviceContext)
				handledSingle, journalErr := applyGPOSContextualSparseRecords(clusters, allLookups, rule.Records, inputIndices, scale, active, depth, deviceContext, transactionJournal, childLookupContexts)
				if journalErr != nil {
					return false, position, journalErr
				}
				if handledSingle {
					return true, lastInput, nil
				}
				// Pair, attachment, cursive, and nested contextual dependencies
				// retain full-run staging because they may touch neighboring glyphs.
				staged := append([]ShapedCluster(nil), clusters...)
				// Repeated PosLookupRecords that reference the same child
				// Lookup within this matched parent rule share one child cache.
				// The map is local to the rule, so parent/child and separate
				// parent-rule executions remain isolated.
				for _, record := range rule.Records {
					sequence := int(record.SequenceIndex)
					target := inputIndices[sequence]
					if err := applyGPOSReferencedLookupAtWithContexts(staged, allLookups, int(record.LookupListIndex), target, scale, active, depth+1, childLookupContexts, deviceContext); err != nil {
						return false, position, err
					}
				}
				copy(clusters, staged)
				// The outer lookup cursor advances beyond the final glyph in the
				// matched input sequence. Chained lookahead is deliberately not
				// consumed; the caller will visit it as a possible next start.
				return true, lastInput, nil
			}
		}
	}
	return false, position, nil
}

func applyGPOSContextualLookup(clusters []ShapedCluster, lookups []gposPairLookup, lookupListIndex int, scale float64, deviceContexts ...*gposDeviceContext) (resultErr error) {
	deviceContext := firstGPOSDeviceContext(deviceContexts)
	// Share VariationIndex results across every position and recursive
	// PosLookupRecord in this one Lookup execution, without retaining them
	// beyond the lookup or mutating the caller-owned context.
	var lookupCache gposVariationDeviceCache
	if deviceContext != nil {
		lookupContext := *deviceContext
		lookupContext.variationCache = &lookupCache
		deviceContext = &lookupContext
		// The complete contextual Lookup is atomic, including nested
		// PosLookupRecord executions and every position visited by this pass.
		// Roll back memoized VariationIndex results whenever glyph staging or
		// the sparse undo journal is rolled back by an error.
		defer func() {
			if resultErr != nil {
				lookupCache = gposVariationDeviceCache{}
			}
		}()
	}
	// Collect and validate the complete LookupList entry even for an
	// empty run. An absent glyph stream is an execution no-op, but it must not
	// suppress malformed LookupFlag metadata on a selected contextual lookup.
	// Collect the parent Lookup once and share it between sparse-path
	// classification, flag validation, and the per-position executor.
	entry := collectGPOSLookupEntry(lookups, lookupListIndex)
	sparseOnly, hasRecords, err := gposContextualLookupSparsePositioningOnlyEntry(lookups, entry)
	if err != nil {
		return err
	}
	// LookupFlags are invariant for a LookupList entry. Validate them once
	// per complete Lookup instead of rescanning every sibling subtable at
	// every cluster position.
	for _, lookup := range entry {
		if err := validateGPOSLookupExecutionFlag(lookup); err != nil {
			return err
		}
	}
	if len(clusters) == 0 {
		return nil
	}
	if sparseOnly {
		var journal map[int]ShapedCluster
		if hasRecords {
			journal = make(map[int]ShapedCluster)
		}
		active := make(map[gposContextualExecutionKey]bool)
		for position := 0; position < len(clusters); position++ {
			matched, lastInput, err := applyGPOSContextualLookupAtWithJournalValidatedEntry(clusters, lookups, entry, lookupListIndex, position, scale, active, 0, deviceContext, journal)
			if err != nil {
				for index, original := range journal {
					clusters[index] = original
				}
				return err
			}
			if matched && lastInput > position {
				position = lastInput
			}
		}
		return nil
	}
	// Complex dependencies can mutate neighboring clusters; retain full-run
	// staging to preserve all-or-nothing semantics for those lookup graphs.
	staged := append([]ShapedCluster(nil), clusters...)
	active := make(map[gposContextualExecutionKey]bool)
	for position := 0; position < len(staged); position++ {
		matched, lastInput, err := applyGPOSContextualLookupAtWithJournalValidatedEntry(staged, lookups, entry, lookupListIndex, position, scale, active, 0, deviceContext, nil)
		if err != nil {
			return err
		}
		if matched && lastInput > position {
			position = lastInput
		}
	}
	copy(clusters, staged)
	return nil
}
func applyGPOSContextualRecords(clusters []ShapedCluster, lookups []gposPairLookup, scale float64) error {
	seen := make(map[int]bool)
	for _, lookup := range lookups {
		if !lookup.featureSelected || seen[lookup.lookupListIndex] {
			continue
		}
		seen[lookup.lookupListIndex] = true
		if err := applyGPOSContextualLookup(clusters, lookups, lookup.lookupListIndex, scale); err != nil {
			return err
		}
	}
	return nil
}

// applyGPOSBaseMarkAttachments resolves base and ligature anchors before
// MarkToMark. A MarkToMark child depends on the already-positioned parent
// mark, even when the font's selected Feature records list "mkmk" first.
func applyGPOSBaseMarkAttachments(shaped *ShapedText, lookups []gposPairLookup, scale float64, deviceContext *gposDeviceContext) error {
	if shaped == nil || len(shaped.Clusters) == 0 {
		return nil
	}
	// The base/ligature phase spans multiple LookupList entries. Keep the
	// entire phase private until every selected Lookup succeeds so callers
	// outside the outer GPOS transaction receive the same all-or-nothing
	// guarantee as the MarkToMark phase.
	staged := &ShapedText{Clusters: append([]ShapedCluster(nil), shaped.Clusters...)}
	if err := applyGPOSBaseMarkAttachmentsInPlace(staged, lookups, scale, deviceContext); err != nil {
		return err
	}
	copy(shaped.Clusters, staged.Clusters)
	return nil
}

func applyGPOSBaseMarkAttachmentsInPlace(shaped *ShapedText, lookups []gposPairLookup, scale float64, deviceContext *gposDeviceContext) error {
	if shaped == nil {
		return nil
	}
	// Validate every selected LookupList entry before the first attachment
	// mutation. MarkToBase/MarkToLigature can run before the contextual phase
	// in the outer positioning pass, so relying on the later contextual
	// executor would allow a reserved LookupFlag on a sibling subtable to be
	// observed only after this phase had already positioned glyphs.
	for _, lookup := range lookups {
		if !lookup.featureSelected {
			continue
		}
		if err := validateGPOSLookupExecutionFlag(lookup); err != nil {
			return err
		}
	}
	type markOrigin struct{ x, y float64 }
	initial := make([]markOrigin, len(shaped.Clusters))
	previous := make([]markOrigin, len(shaped.Clusters))
	for i := range shaped.Clusters {
		initial[i] = markOrigin{shaped.Clusters[i].XOffset, shaped.Clusters[i].YOffset}
	}

	// A Lookup's subtables share one first-match journal. MarkToBase offsets
	// accumulate across distinct Lookups, while a later MarkToLigature Lookup
	// replaces the prior ligature attachment for a mark it covers. Execute
	// the in-place helpers here so match state and offset changes share one
	// transaction boundary; the snapshot below restores offsets on error.
	processedLookups := make(map[int]bool)
	priorMarkToBaseAttachments := make(map[int]bool)
	lookupDeviceContexts := make(map[int]*gposDeviceContext)
	for first := range lookups {
		lookupIndex := lookups[first].lookupListIndex
		if processedLookups[lookupIndex] {
			continue
		}
		processedLookups[lookupIndex] = true
		lookupContext := lookupDeviceContexts[lookupIndex]
		if _, exists := lookupDeviceContexts[lookupIndex]; !exists {
			lookupContext = gposLookupDeviceContext(deviceContext)
			lookupDeviceContexts[lookupIndex] = lookupContext
		}
		for i := range shaped.Clusters {
			// A distinct Lookup accumulates its attachment adjustment on the
			// result produced by earlier Lookups. The snapshot is retained only
			// for rollback if this Lookup fails.
			previous[i] = markOrigin{shaped.Clusters[i].XOffset, shaped.Clusters[i].YOffset}
		}
		matched := make(map[int]bool)
		for i := range lookups {
			if lookups[i].lookupListIndex != lookupIndex {
				continue
			}
			pairs := lookups[i]
			pairs.priorMarkToBaseAttachments = priorMarkToBaseAttachments
			if !pairs.featureSelected || (pairs.markBase == nil && pairs.markLigature == nil) {
				continue
			}
			pairs.matchedAttachmentGlyphs = matched
			if pairs.markBase != nil {
				if err := applySelectedGPOSMarkToBaseSubtableInPlace(shaped, pairs.markBase, &pairs, scale, lookupContext); err != nil {
					for j := range shaped.Clusters {
						shaped.Clusters[j].XOffset = previous[j].x
						shaped.Clusters[j].YOffset = previous[j].y
					}
					return err
				}
			}
			if pairs.markLigature != nil {
				// A MarkToLigature match replaces an attachment from an earlier
				// Lookup, but it must not erase a MarkToBase match already made
				// by an earlier subtable in this same Lookup. Rebase lazily,
				// immediately before this subtable, and only for still-unmatched
				// covered marks; this preserves OpenType first-match precedence.
				for clusterIndex := range shaped.Clusters {
					if matched[clusterIndex] {
						continue
					}
					if _, covered := pairs.markLigature.marks[shaped.Clusters[clusterIndex].GlyphID]; !covered {
						continue
					}
					shaped.Clusters[clusterIndex].XOffset = initial[clusterIndex].x
					shaped.Clusters[clusterIndex].YOffset = initial[clusterIndex].y
				}
				matchedBeforeLigature := make(map[int]bool, len(matched))
				for markIndex := range matched {
					matchedBeforeLigature[markIndex] = true
				}
				if err := applySelectedGPOSMarkToLigatureSubtableInPlace(shaped, pairs.markLigature, &pairs, scale, lookupContext); err != nil {
					for j := range shaped.Clusters {
						shaped.Clusters[j].XOffset = previous[j].x
						shaped.Clusters[j].YOffset = previous[j].y
					}
					return err
				}
				// A successful MarkToLigature attachment replaces an earlier
				// MarkToBase attachment, so a later MarkToBase Lookup starts a
				// fresh attachment origin and subtracts the run advance once.
				// Only marks newly matched by this MarkToLigature subtable
				// replace the previous MarkToBase attachment. Marks already
				// claimed by a MarkToBase subtable in this same Lookup retain
				// first-subtable precedence.
				for markIndex := range matched {
					if !matchedBeforeLigature[markIndex] {
						delete(priorMarkToBaseAttachments, markIndex)
					}
				}
			}
		}
		for i := range shaped.Clusters {
			if !matched[i] {
				shaped.Clusters[i].XOffset = previous[i].x
				shaped.Clusters[i].YOffset = previous[i].y
			}
		}
	}
	return nil
}

// applyGPOSMarkToMarkAttachments runs after base/ligature attachment so each
// parent mark's final origin is available when positioning its child.
// applySelectedGPOSMarkToBaseSubtableInPlace executes one selected MarkToBase
// subtable with the Lookup-scoped context owned by the base-attachment phase.
func applySelectedGPOSMarkToBaseSubtableInPlace(shaped *ShapedText, lookup *gposMarkBaseLookup, flags *gposPairLookup, scale float64, deviceContext *gposDeviceContext) error {
	return applyOpenTypeMarkToBaseWithLookupInPlace(shaped, lookup, flags, scale, deviceContext)
}

// applySelectedGPOSMarkToLigatureSubtableInPlace executes one selected
// MarkToLigature subtable with the same Lookup-scoped context and journal.
func applySelectedGPOSMarkToLigatureSubtableInPlace(shaped *ShapedText, lookup *gposMarkLigatureLookup, flags *gposPairLookup, scale float64, deviceContext *gposDeviceContext) error {
	return applyOpenTypeMarkToLigatureWithLookupInPlace(shaped, lookup, flags, scale, deviceContext)
}

func applyGPOSMarkToMarkAttachments(shaped *ShapedText, lookups []gposPairLookup, scale float64, deviceContext *gposDeviceContext) error {
	if shaped == nil || len(shaped.Clusters) == 0 {
		return nil
	}
	// This phase is also callable independently of the outer selected GPOS
	// pass. Preflight all selected subtables before the first MarkToMark
	// attachment so a malformed sibling LookupFlag cannot follow a mutation.
	for _, lookup := range lookups {
		if !lookup.featureSelected {
			continue
		}
		if err := validateGPOSLookupExecutionFlag(lookup); err != nil {
			return err
		}
	}

	// Keep the complete MarkToMark pass atomic, not merely each individual
	// Lookup subtable. A later malformed anchor must not leave earlier marks
	// positioned when this helper is used independently of the outer GPOS
	// transaction in applyGPOSPairAdjustments. Use the in-place subtable helper
	// so its first-match updates remain in the shared per-Lookup journal; the
	// staged run itself supplies the transaction boundary.
	staged := &ShapedText{Clusters: append([]ShapedCluster(nil), shaped.Clusters...)}
	matchedByLookup := make(map[int]map[int]bool)
	deviceContextsByLookup := make(map[int]*gposDeviceContext)
	for _, pairs := range lookups {
		if !pairs.featureSelected || pairs.markMark == nil {
			continue
		}
		matched := matchedByLookup[pairs.lookupListIndex]
		if matched == nil {
			matched = make(map[int]bool)
			matchedByLookup[pairs.lookupListIndex] = matched
		}
		pairs.matchedAttachmentGlyphs = matched
		lookupContext, exists := deviceContextsByLookup[pairs.lookupListIndex]
		if !exists {
			lookupContext = gposLookupDeviceContext(deviceContext)
			deviceContextsByLookup[pairs.lookupListIndex] = lookupContext
		}
		if err := applySelectedGPOSMarkToMarkSubtableInPlace(staged, pairs.markMark, &pairs, scale, lookupContext); err != nil {
			return err
		}
	}
	copy(shaped.Clusters, staged.Clusters)
	return nil
}

func (s SFNTShaper) applyGPOSPairAdjustments(shaped *ShapedText, scale float64) error {
	if shaped == nil || len(shaped.Clusters) == 0 {
		return nil
	}
	if s.Font == nil {
		return errors.New("goheadless: GPOS positioning requires a font")
	}
	disabledFeatures := map[string]bool(nil)
	if s.DisableKerning { disabledFeatures = map[string]bool{"kern": true} }
	lookups, err := s.Font.parseSelectedGPOSPairLookupsForScriptLanguageWithDisabledFeatures(s.VariationCoordinates, s.ScriptTag, s.LanguageTag, disabledFeatures)
	if err != nil {
		return err
	}
	deviceContext := &gposDeviceContext{Font: s.Font, PPEM: s.DevicePPEM, VariationCoordinates: s.VariationCoordinates}
	for _, lookup := range lookups {
		if lookup.glyphDefinition != nil && lookup.glyphDefinition.variationStore != nil {
			deviceContext.Store = lookup.glyphDefinition.variationStore
			break
		}
	}
	coordinates, coordinateErr := s.Font.normalizedVariationCoordinatesInAxisOrder(s.VariationCoordinates)
	if coordinateErr != nil {
		return coordinateErr
	}
	deviceContext.Coordinates = coordinates

	return applySelectedGPOSPositioningPass(shaped, lookups, scale, deviceContext)
}

// applySelectedGPOSPositioningPass executes the selected positioning phases as
// one transaction. Keeping the parsed Lookup input separate makes the outer
// transaction independently testable with focused synthetic lookup fixtures.
func applySelectedGPOSPositioningPass(shaped *ShapedText, lookups []gposPairLookup, scale float64, deviceContext *gposDeviceContext) error {
	if shaped == nil || len(shaped.Clusters) == 0 {
		return nil
	}
	// A positioning pass is atomic across selected LookupList entries. Keep
	// every successful earlier lookup private until all later lookups succeed.
	original := shaped
	staged := &ShapedText{Clusters: append([]ShapedCluster(nil), shaped.Clusters...)}
	shaped = staged

	processedContextLookups := make(map[int]bool)
	// OpenType Lookup subtables are alternatives: for a given glyph pair,
	// only the first subtable in a Lookup that matches may contribute an
	// adjustment. Different LookupList entries still accumulate in order.
	matchedPairsByLookup := make(map[int]map[uint64]bool)
	matchedPairConsumesSecondByLookup := make(map[int]map[uint64]bool)
	// A non-null ValueRecord2 consumes the second glyph for the remainder
	// of this Lookup, including later subtables that do not match the same
	// pair. Such a glyph must not become a new first glyph (for example B
	// in a later B/C pair after an earlier A/B match).
	consumedPairSecondGlyphsByLookup := make(map[int]map[int]bool)
	matchedGlyphsByLookup := make(map[int]map[int]bool)
	matchedCursivePairsByLookup := make(map[int]map[uint64]bool)
	// Ordinary ValueRecord execution shares one isolated VariationIndex cache
	// across all subtables and glyph positions in a LookupList entry. A new
	// cache is created for each distinct Lookup so memoized values cannot leak
	// across lookup boundaries or into the caller-owned device context.
	lookupDeviceContexts := make(map[int]*gposDeviceContext)
	if err := applyGPOSBaseMarkAttachments(shaped, lookups, scale, deviceContext); err != nil {
		return err
	}
	for _, pairs := range lookups {
		// Contextual dependencies are parsed for exact PosLookupRecord
		// resolution, but are not ordinary feature lookups and must not run
		// across the complete glyph run.
		if !pairs.featureSelected {
			continue
		}
		lookupDeviceContext, hasLookupContext := lookupDeviceContexts[pairs.lookupListIndex]
		if !hasLookupContext {
			lookupDeviceContext = gposLookupDeviceContext(deviceContext)
			lookupDeviceContexts[pairs.lookupListIndex] = lookupDeviceContext
		}
		if !processedContextLookups[pairs.lookupListIndex] && (len(pairs.contextual) != 0 || len(pairs.chainedContextual) != 0) {
			if err := applyGPOSContextualLookup(shaped.Clusters, lookups, pairs.lookupListIndex, scale, lookupDeviceContext); err != nil {
				return err
			}
			processedContextLookups[pairs.lookupListIndex] = true
		}
		if pairs.cursive != nil {
			matched := matchedCursivePairsByLookup[pairs.lookupListIndex]
			if matched == nil {
				matched = make(map[uint64]bool)
				matchedCursivePairsByLookup[pairs.lookupListIndex] = matched
			}
			pairs.matchedCursivePairs = matched
			if err := applySelectedGPOSCursiveSubtableInPlace(shaped, pairs.cursive, &pairs, scale, lookupDeviceContext); err != nil {
				return err
			}
		}
		if pairs.single != nil {
			for i := range shaped.Clusters {
				cluster := &shaped.Clusters[i]
				if !cluster.HasGlyph || gposLookupIgnoresGlyph(pairs, cluster.GlyphID) {
					continue
				}
				matchedGlyphs := matchedGlyphsByLookup[pairs.lookupListIndex]
				if matchedGlyphs != nil && matchedGlyphs[i] {
					continue
				}
				value, ok := pairs.single[cluster.GlyphID]
				if !ok {
					continue
				}
				if matchedGlyphs == nil {
					matchedGlyphs = make(map[int]bool)
					matchedGlyphsByLookup[pairs.lookupListIndex] = matchedGlyphs
				}
				// The first SinglePos subtable matching this glyph occurrence
				// wins, including when its ValueRecord contains only zeroes.
				matchedGlyphs[i] = true
				if err := applyOpenTypeGPOSValueRecord(cluster, value, scale, lookupDeviceContext); err != nil {
					return err
				}
			}
		}
		for i := 0; i < len(shaped.Clusters); i++ {
			leftIndex := nextGPOSLookupGlyph(shaped.Clusters, i, pairs)
			if leftIndex < 0 {
				break
			}
			i = leftIndex
			rightIndex := nextGPOSLookupGlyph(shaped.Clusters, leftIndex+1, pairs)
			if rightIndex < 0 {
				break
			}
			consumedPairSecondGlyphs := consumedPairSecondGlyphsByLookup[pairs.lookupListIndex]
			if consumedPairSecondGlyphs[leftIndex] {
				// This glyph was consumed as the second member of a prior
				// matched pair in this Lookup; later subtables cannot restart here.
				i = leftIndex
				continue
			}
			left, right := &shaped.Clusters[leftIndex], &shaped.Clusters[rightIndex]
			// Match state is per glyph-pair occurrence, not per glyph-ID
			// combination: repeated pairs at different run positions each
			// need their own first-matching-subtable decision.
			pairKey := uint64(uint32(leftIndex))<<32 | uint64(uint32(rightIndex))
			matchedPairs := matchedPairsByLookup[pairs.lookupListIndex]
			if matchedPairs == nil {
				matchedPairs = make(map[uint64]bool)
				matchedPairsByLookup[pairs.lookupListIndex] = matchedPairs
			}
			matchedPairConsumesSecond := matchedPairConsumesSecondByLookup[pairs.lookupListIndex]
			if matchedPairs[pairKey] {
				// Repeated subtables must preserve the cursor decision made by
				// the first matching subtable for this pair occurrence.
				if matchedPairConsumesSecond[pairKey] {
					i = rightIndex
				} else {
					i = rightIndex - 1
				}
				continue
			}
			value, ok := pairs.adjustment(left.GlyphID, right.GlyphID)
			if !ok {
				continue
			}
			// Commit glyph adjustments and Lookup match/consumption state
			// together only after both ValueRecords have succeeded.
			if matchedPairConsumesSecond == nil {
				matchedPairConsumesSecond = make(map[uint64]bool)
				matchedPairConsumesSecondByLookup[pairs.lookupListIndex] = matchedPairConsumesSecond
			}
			if consumedPairSecondGlyphs == nil {
				consumedPairSecondGlyphs = make(map[int]bool)
				consumedPairSecondGlyphsByLookup[pairs.lookupListIndex] = consumedPairSecondGlyphs
			}
			consumesSecond, err := applyOpenTypeGPOSPairMatch(left, right, value, scale, lookupDeviceContext, pairKey, rightIndex, matchedPairs, matchedPairConsumesSecond, consumedPairSecondGlyphs)
			if err != nil {
				return err
			}
			if consumesSecond {
				i = rightIndex
			} else {
				i = rightIndex - 1
			}
		}
	}
	if err := applyGPOSMarkToMarkAttachments(shaped, lookups, scale, deviceContext); err != nil {
		return err
	}
	copy(original.Clusters, staged.Clusters)
	return nil
}

// applyOpenTypeMarkToLigature attaches marks after a GSUB ligature to its
// final source component. The shaper records component boundaries during GSUB;
// marks are never attached when that metadata is absent or inconsistent.
func applyOpenTypeMarkToLigature(shaped *ShapedText, lookup *gposMarkLigatureLookup, scale float64) error {
	return applyOpenTypeMarkToLigatureWithLookup(shaped, lookup, nil, scale)
}

func validateGPOSMarkOffsets(x, y float64) error {
	if math.IsNaN(x) || math.IsInf(x, 0) || math.IsNaN(y) || math.IsInf(y, 0) {
		return errors.New("goheadless: GPOS mark positioning produced a non-finite offset")
	}
	return nil
}

// cloneGPOSAttachmentLookupFlags stages occurrence-level attachment matches
// together with the cluster positions they describe. A failed later anchor
// must not leave earlier marks marked as attached in the caller's lookup state.
func cloneGPOSAttachmentLookupFlags(flags *gposPairLookup) *gposPairLookup {
	if flags == nil {
		return nil
	}
	staged := *flags
	if flags.matchedAttachmentGlyphs != nil {
		staged.matchedAttachmentGlyphs = make(map[int]bool, len(flags.matchedAttachmentGlyphs))
		for index, matched := range flags.matchedAttachmentGlyphs {
			staged.matchedAttachmentGlyphs[index] = matched
		}
	}
	if flags.priorMarkToBaseAttachments != nil {
		staged.priorMarkToBaseAttachments = make(map[int]bool, len(flags.priorMarkToBaseAttachments))
		for index, matched := range flags.priorMarkToBaseAttachments {
			staged.priorMarkToBaseAttachments[index] = matched
		}
	}
	if flags.matchedCursivePairs != nil {
		staged.matchedCursivePairs = make(map[uint64]bool, len(flags.matchedCursivePairs))
		for pair, matched := range flags.matchedCursivePairs {
			staged.matchedCursivePairs[pair] = matched
		}
	}
	return &staged
}

func commitGPOSAttachmentLookupFlags(destination, staged *gposPairLookup) {
	if destination == nil || staged == nil {
		return
	}
	// Commit each journal as an independent replacement. Cloning preserves
	// nil as the cleared state and prevents the committed destination from
	// aliasing a still-live staging map.
	committed := cloneGPOSAttachmentLookupFlags(staged)
	destination.matchedAttachmentGlyphs = committed.matchedAttachmentGlyphs
	destination.priorMarkToBaseAttachments = committed.priorMarkToBaseAttachments
}

// gposAttachmentOperationDeviceContext stages a new cache allocation until
// the public attachment operation commits. Existing Lookup-owned caches keep
// their identity so successful calls can reuse memoized VariationIndex values.
func gposAttachmentOperationDeviceContext(context *gposDeviceContext) (*gposDeviceContext, *gposVariationDeviceCache, bool) {
	if context == nil {
		return nil, nil, false
	}
	if context.variationCache != nil {
		return context, context.variationCache, false
	}
	operationContext := *context
	cache := &gposVariationDeviceCache{}
	operationContext.variationCache = cache
	return &operationContext, cache, true
}

func applyOpenTypeMarkToLigatureWithLookup(shaped *ShapedText, lookup *gposMarkLigatureLookup, flags *gposPairLookup, scale float64, deviceContexts ...*gposDeviceContext) error {
	if shaped == nil || lookup == nil {
		return nil
	}
	staged := &ShapedText{Clusters: append([]ShapedCluster(nil), shaped.Clusters...)}
	stagedFlags := cloneGPOSAttachmentLookupFlags(flags)
	deviceContext := firstGPOSDeviceContext(deviceContexts)
	operationContext, cache, publishCache := gposAttachmentOperationDeviceContext(deviceContext)
	var cacheSnapshot gposVariationDeviceCache
	if cache != nil {
		cacheSnapshot = *cache
	}
	if err := applyOpenTypeMarkToLigatureWithLookupInPlace(staged, lookup, stagedFlags, scale, operationContext); err != nil {
		if cache != nil {
			*cache = cacheSnapshot
		}
		return err
	}
	if publishCache {
		deviceContext.variationCache = cache
	}
	copy(shaped.Clusters, staged.Clusters)
	commitGPOSAttachmentLookupFlags(flags, stagedFlags)
	return nil
}

func applyOpenTypeMarkToLigatureWithLookupInPlace(shaped *ShapedText, lookup *gposMarkLigatureLookup, flags *gposPairLookup, scale float64, deviceContexts ...*gposDeviceContext) error {
	if shaped == nil || lookup == nil {
		return nil
	}
	var deviceContext *gposDeviceContext
	if len(deviceContexts) > 0 {
		deviceContext = deviceContexts[0]
	}
	for i := 0; i < len(shaped.Clusters); i++ {
		mark := &shaped.Clusters[i]
		if flags != nil && flags.matchedAttachmentGlyphs != nil && flags.matchedAttachmentGlyphs[i] {
			continue
		}
		if !mark.HasGlyph || (flags != nil && gposLookupIgnoresGlyph(*flags, mark.GlyphID)) {
			continue
		}
		markRecord, isMark := lookup.marks[mark.GlyphID]
		if !isMark {
			continue
		}
		baseIndex := -1
		for j := i - 1; j >= 0; j-- {
			candidate := &shaped.Clusters[j]
			if candidate.LigatureSpanContinuation {
				continue
			}
			if !candidate.HasGlyph {
				break
			}
			if flags != nil && gposLookupIgnoresGlyph(*flags, candidate.GlyphID) {
				continue
			}
			if _, anotherMark := lookup.marks[candidate.GlyphID]; anotherMark {
				// Marks covered by this subtable may form a normal attachment stack.
				continue
			}
			if gposGlyphHasMarkClass(flags, candidate.GlyphID) {
				// Do not cross a visible mark outside this subtable's Mark Coverage.
				break
			}
			if _, ok := lookup.ligatures[candidate.GlyphID]; ok {
				baseIndex = j
				break
			}
			break
		}
		if baseIndex < 0 {
			continue
		}
		base := &shaped.Clusters[baseIndex]
		attach := lookup.ligatures[base.GlyphID]
		if len(base.LigatureComponents) == 0 || len(base.LigatureComponents) != len(attach.Components) {
			continue
		}
		// A mark retained inside a non-contiguous GSUB ligature span belongs
		// to the component immediately preceding it in source order. The
		// source-only continuation clusters preserve those component boundaries.
		// Marks after the complete span (and compact contiguous ligatures) use
		// the final component, matching the usual post-ligature attachment case.
		componentIndex := len(attach.Components) - 1
		if mark.LigatureSpanContinuation {
			componentIndex = 0
			componentMappingValid := true
			for k := baseIndex + 1; k < i; k++ {
				candidate := &shaped.Clusters[k]
				if candidate.HasGlyph || !candidate.LigatureSpanContinuation {
					continue
				}
				components := candidate.LigatureComponents
				if len(components) == 0 {
					// A source-only continuation without flattened metadata
					// represents exactly one source component. Compare its
					// selector-stripped text directly with the next ligature
					// component instead of routing it through the multi-
					// component metadata path.
					sourceText, _ := splitTrailingVariationSelectors(candidate.Text)
					if sourceText == "" || isOnlyUnicodeVariationSelectors(sourceText) {
						continue
					}
					if componentIndex+1 >= len(base.LigatureComponents) {
						componentMappingValid = false
						break
					}
					nextText, _ := splitTrailingVariationSelectors(base.LigatureComponents[componentIndex+1])
					if sourceText != nextText {
						componentMappingValid = false
						break
					}
					componentIndex++
					continue
				}
				// Flattened component metadata must still describe the exact
				// source text carried by this continuation cluster. Otherwise
				// stale metadata could select an unrelated ligature component.
				var sourceComponentsText string
				for _, sourceComponent := range components {
					sourceComponentsText += sourceComponent
				}
				if sourceComponentsText != candidate.Text {
					componentMappingValid = false
					break
				}
				nextIndex := componentIndex
				for _, sourceComponent := range components {
					if nextIndex+1 >= len(base.LigatureComponents) {
						componentMappingValid = false
						break
					}
					nextComponentText, _ := splitTrailingVariationSelectors(base.LigatureComponents[nextIndex+1])
					sourceComponentText, _ := splitTrailingVariationSelectors(sourceComponent)
					if sourceComponentText == "" || sourceComponentText != nextComponentText {
						componentMappingValid = false
						break
					}
					nextIndex++
				}
				if !componentMappingValid {
					break
				}
				componentIndex = nextIndex
			}
			if !componentMappingValid {
				continue
			}
		}
		component := attach.Components[componentIndex]
		if int(markRecord.Class) >= len(component) || component[markRecord.Class] == nil {
			continue
		}
		precedingAdvance := 0.0
		for j := baseIndex; j < i; j++ {
			precedingAdvance += shaped.Clusters[j].Advance
			if err := validateGPOSMarkOffsets(precedingAdvance, 0); err != nil {
				return errors.New("goheadless: GPOS MarkToLigature advance accumulation overflow")
			}
		}
		anchor := component[markRecord.Class]
		baseX, baseY, err := effectiveGPOSAnchorPositionForGlyph(anchor, deviceContext, scale, base.GlyphID)
		if err != nil {
			return err
		}
		markX, markY, err := effectiveGPOSAnchorPositionForGlyph(&markRecord.Anchor, deviceContext, scale, mark.GlyphID)
		if err != nil {
			return err
		}
		// Preserve both glyph origins while resolving this attachment. The
		// outer Lookup executor rebases covered marks to the phase-entry
		// snapshot before a later MarkToLigature Lookup, so replacement across
		// Lookups does not require dropping the mark's original local offset.
		newXOffset := mark.XOffset + base.XOffset
		newYOffset := mark.YOffset + base.YOffset
		if err := validateGPOSMarkOffsets(newXOffset, newYOffset); err != nil {
			return errors.New("goheadless: GPOS MarkToLigature parent-offset validation overflow")
		}
		newXOffset += baseX
		newYOffset += baseY
		if err := validateGPOSMarkOffsets(newXOffset, newYOffset); err != nil {
			return errors.New("goheadless: GPOS MarkToLigature base-anchor addition overflow")
		}
		newXOffset -= markX
		newYOffset -= markY
		if err := validateGPOSMarkOffsets(newXOffset, newYOffset); err != nil {
			return errors.New("goheadless: GPOS MarkToLigature mark-anchor subtraction overflow")
		}
		newXOffset -= precedingAdvance
		if err := validateGPOSMarkOffsets(newXOffset, newYOffset); err != nil {
			return errors.New("goheadless: GPOS MarkToLigature advance adjustment overflow")
		}
		mark.XOffset, mark.YOffset = newXOffset, newYOffset
		if flags != nil && flags.matchedAttachmentGlyphs != nil {
			flags.matchedAttachmentGlyphs[i] = true
		}
	}
	return nil
}

// gposDeviceTable retains either packed PPEM deltas or a VariationIndex
// reference. VariationIndex values are resolved later through GDEF's
// ItemVariationStore; they must not be decoded as packed Device deltas.
type gposDeviceTable struct {
	StartSize      uint16
	EndSize        uint16
	DeltaFormat    uint16
	Deltas         []int16
	VariationIndex bool
	OuterIndex     uint16
	InnerIndex     uint16
}

// parseOpenTypeDeviceTable parses a Device table (or preserves the two indices
// of a VariationIndex table) after the caller has bounded its containing table.
func parseOpenTypeDeviceTable(data []byte) (gposDeviceTable, error) {
	var result gposDeviceTable
	if len(data) < 6 {
		return result, errors.New("goheadless: truncated GPOS Device table")
	}
	result.StartSize = binary.BigEndian.Uint16(data[0:2])
	result.EndSize = binary.BigEndian.Uint16(data[2:4])
	result.DeltaFormat = binary.BigEndian.Uint16(data[4:6])
	if result.DeltaFormat == 0x8000 {
		result.VariationIndex = true
		result.OuterIndex = result.StartSize
		result.InnerIndex = result.EndSize
		return result, nil
	}
	if result.StartSize > result.EndSize {
		return gposDeviceTable{}, errors.New("goheadless: GPOS Device start size exceeds end size")
	}
	bitsPerDelta := 0
	switch result.DeltaFormat {
	case 1:
		bitsPerDelta = 2
	case 2:
		bitsPerDelta = 4
	case 3:
		bitsPerDelta = 8
	default:
		return gposDeviceTable{}, errors.New("goheadless: invalid GPOS Device delta format")
	}
	count := int(result.EndSize-result.StartSize) + 1
	wordCount := (count*bitsPerDelta + 15) / 16
	if wordCount > (len(data)-6)/2 {
		return gposDeviceTable{}, errors.New("goheadless: truncated GPOS Device delta values")
	}
	result.Deltas = make([]int16, count)
	mask := uint16((1 << bitsPerDelta) - 1)
	for i := 0; i < count; i++ {
		bitOffset := i * bitsPerDelta
		word := binary.BigEndian.Uint16(data[6+(bitOffset/16)*2:])
		shift := 16 - bitsPerDelta - (bitOffset % 16)
		value := (word >> shift) & mask
		if value&(1<<(bitsPerDelta-1)) != 0 {
			value |= ^mask
		}
		result.Deltas[i] = int16(value)
	}
	return result, nil
}

// parseOpenTypeAnchor reads an Anchor table relative to its containing mark
// attachment array. Device tables are bounds-checked but not evaluated.
func parseOpenTypeAnchor(data []byte, offset int) (*gposMarkBaseAnchor, error) {
	if offset == 0 {
		return nil, nil
	}
	if offset < 0 || offset > len(data)-6 {
		return nil, errors.New("goheadless: GPOS mark attachment anchor offset out of bounds")
	}
	return parseOpenTypeAnchorData(data[offset:])
}

// parseOpenTypeAnchorData parses an Anchor table already sliced to its own
// bounded region. Unlike parseOpenTypeAnchor, it does not interpret offset 0
// as a missing anchor: the first byte is the Anchor format field.
func openTypeDeviceTableSize(data []byte) (int, error) {
	if len(data) < 6 {
		return 0, errors.New("goheadless: truncated GPOS Device table")
	}
	start := binary.BigEndian.Uint16(data[0:2])
	end := binary.BigEndian.Uint16(data[2:4])
	format := binary.BigEndian.Uint16(data[4:6])
	if format == 0x8000 {
		return 6, nil
	}
	if start > end {
		return 0, errors.New("goheadless: GPOS Device start size exceeds end size")
	}
	bitsPerDelta := 0
	switch format {
	case 1:
		bitsPerDelta = 2
	case 2:
		bitsPerDelta = 4
	case 3:
		bitsPerDelta = 8
	default:
		return 0, errors.New("goheadless: invalid GPOS Device delta format")
	}
	count := int(end-start) + 1
	wordCount := (count*bitsPerDelta + 15) / 16
	return 6 + wordCount*2, nil
}

func parseOpenTypeAnchorData(anchor []byte) (*gposMarkBaseAnchor, error) {
	if len(anchor) < 6 {
		return nil, errors.New("goheadless: GPOS mark attachment anchor out of bounds")
	}
	format := binary.BigEndian.Uint16(anchor[:2])
	result := &gposMarkBaseAnchor{
		X:            int16(binary.BigEndian.Uint16(anchor[2:4])),
		Y:            int16(binary.BigEndian.Uint16(anchor[4:6])),
		AnchorFormat: format,
	}
	switch format {
	case 1:
	case 2:
		if len(anchor) < 8 {
			return nil, errors.New("goheadless: truncated GPOS Anchor format 2")
		}
		result.PointIndex = binary.BigEndian.Uint16(anchor[6:8])
	case 3:
		if len(anchor) < 10 {
			return nil, errors.New("goheadless: truncated GPOS Anchor format 3")
		}
		xDeviceOffset := int(binary.BigEndian.Uint16(anchor[6:8]))
		yDeviceOffset := int(binary.BigEndian.Uint16(anchor[8:10]))
		for _, offset := range [...]int{xDeviceOffset, yDeviceOffset} {
			if offset != 0 && (offset < 10 || offset > len(anchor)-6) {
				return nil, errors.New("goheadless: GPOS Anchor device offset out of bounds")
			}
		}
		parseDevice := func(deviceOffset, siblingOffset int) (*gposDeviceTable, error) {
			if deviceOffset == 0 {
				return nil, nil
			}
			end := len(anchor)
			if siblingOffset > deviceOffset && siblingOffset < end {
				end = siblingOffset
			}
			size, sizeErr := openTypeDeviceTableSize(anchor[deviceOffset:end])
			if sizeErr != nil {
				return nil, sizeErr
			}
			if size > end-deviceOffset {
				return nil, errors.New("goheadless: GPOS Anchor Device table crosses its next sibling")
			}
			device, parseErr := parseOpenTypeDeviceTable(anchor[deviceOffset : deviceOffset+size])
			if parseErr != nil {
				return nil, parseErr
			}
			return &device, nil
		}
		var err error
		result.XDevice, err = parseDevice(xDeviceOffset, yDeviceOffset)
		if err != nil {
			return nil, err
		}
		if yDeviceOffset != 0 && yDeviceOffset == xDeviceOffset {
			// XDevice and YDevice may legally alias the same immutable table.
			// Reuse the decoded value rather than parsing the same bytes twice.
			result.YDevice = result.XDevice
		} else {
			result.YDevice, err = parseDevice(yDeviceOffset, xDeviceOffset)
			if err != nil {
				return nil, err
			}
		}
	default:
		return nil, errors.New("goheadless: unsupported GPOS Anchor format")
	}
	return result, nil
}

// parseOpenTypeCursivePositioning parses CursivePos Format 1. Entry/Exit
// offsets are relative to the subtable; zero means that anchor is absent.
func parseOpenTypeCursivePositioning(data []byte, glyphCount uint16) (*gposCursiveLookup, error) {
	if len(data) < 6 || binary.BigEndian.Uint16(data[:2]) != 1 {
		return nil, errors.New("goheadless: invalid or truncated GPOS CursivePos header")
	}
	coverageOffset := int(binary.BigEndian.Uint16(data[2:4]))
	count := int(binary.BigEndian.Uint16(data[4:6]))
	if coverageOffset < 6 || coverageOffset > len(data)-4 || count > (len(data)-6)/4 {
		return nil, errors.New("goheadless: invalid GPOS CursivePos coverage or record array")
	}
	recordsEnd := 6 + count*4
	if coverageOffset < recordsEnd {
		return nil, errors.New("goheadless: GPOS CursivePos Coverage overlaps EntryExitRecords")
	}

	anchorOffsets := make([]int, 0, count*2)
	for i := 0; i < count; i++ {
		base := 6 + i*4
		for _, offset := range []int{
			int(binary.BigEndian.Uint16(data[base:])),
			int(binary.BigEndian.Uint16(data[base+2:])),
		} {
			if offset == 0 {
				continue
			}
			if offset < recordsEnd || offset > len(data)-6 {
				return nil, errors.New("goheadless: GPOS CursivePos Anchor offset out of bounds")
			}
			anchorOffsets = append(anchorOffsets, offset)
		}
	}
	sort.Ints(anchorOffsets)
	uniqueAnchorOffsets := anchorOffsets[:0]
	for _, offset := range anchorOffsets {
		if len(uniqueAnchorOffsets) == 0 || uniqueAnchorOffsets[len(uniqueAnchorOffsets)-1] != offset {
			uniqueAnchorOffsets = append(uniqueAnchorOffsets, offset)
		}
	}
	anchorOffsets = uniqueAnchorOffsets

	coverageEnd := contextualSiblingEnd(coverageOffset, anchorOffsets, len(data))
	coverageData := data[coverageOffset:coverageEnd]
	if len(coverageData) < 4 {
		return nil, errors.New("goheadless: truncated GPOS CursivePos Coverage")
	}
	coverageCount := int(binary.BigEndian.Uint16(coverageData[2:4]))
	coverageSize := 4
	switch binary.BigEndian.Uint16(coverageData[:2]) {
	case 1:
		coverageSize += coverageCount * 2
	case 2:
		coverageSize += coverageCount * 6
	default:
		return nil, errors.New("goheadless: unsupported GPOS CursivePos Coverage format")
	}
	if coverageSize > len(coverageData) {
		return nil, errors.New("goheadless: GPOS CursivePos Coverage crosses its next sibling")
	}
	coverage, err := parseOpenTypeCursiveCoverage(coverageData[:coverageSize], glyphCount)
	if err != nil {
		return nil, err
	}
	if len(coverage) != count {
		return nil, errors.New("goheadless: GPOS CursivePos record count differs from Coverage")
	}

	result := &gposCursiveLookup{records: make(map[uint16]gposCursiveRecord, count)}
	for i, glyph := range coverage {
		base := 6 + i*4
		entryOffset := int(binary.BigEndian.Uint16(data[base:]))
		exitOffset := int(binary.BigEndian.Uint16(data[base+2:]))
		record := gposCursiveRecord{}
		for _, item := range []struct {
			offset int
			target **gposMarkBaseAnchor
		}{{entryOffset, &record.Entry}, {exitOffset, &record.Exit}} {
			if item.offset == 0 {
				continue
			}
			end := contextualSiblingEnd(item.offset, anchorOffsets, len(data))
			if coverageOffset > item.offset && coverageOffset < end {
				end = coverageOffset
			}
			if item.offset < coverageOffset+coverageSize && item.offset >= coverageOffset {
				return nil, errors.New("goheadless: GPOS CursivePos Anchor overlaps Coverage")
			}
			anchor, anchorErr := parseOpenTypeAnchorData(data[item.offset:end])
			if anchorErr != nil {
				return nil, anchorErr
			}
			*item.target = anchor
		}
		result.records[glyph] = record
	}
	return result, nil
}

// parseOpenTypeCursiveCoverage expands Coverage formats 1 and 2 and verifies
// sorted glyph/range order, contiguous coverage indices, and glyph bounds.
func parseOpenTypeCursiveCoverage(data []byte, glyphCount uint16) ([]uint16, error) {
	if len(data) < 4 {
		return nil, errors.New("goheadless: truncated GPOS CursivePos Coverage")
	}
	format := binary.BigEndian.Uint16(data[:2])
	count := int(binary.BigEndian.Uint16(data[2:4]))
	var glyphs []uint16
	switch format {
	case 1:
		if count > (len(data)-4)/2 {
			return nil, errors.New("goheadless: truncated GPOS CursivePos Coverage glyphs")
		}
		glyphs = make([]uint16, count)
		for i := 0; i < count; i++ {
			g := binary.BigEndian.Uint16(data[4+i*2:])
			if g >= glyphCount || i > 0 && g <= glyphs[i-1] {
				return nil, errors.New("goheadless: invalid GPOS CursivePos Coverage glyph order or range")
			}
			glyphs[i] = g
		}
	case 2:
		if count > (len(data)-4)/6 {
			return nil, errors.New("goheadless: truncated GPOS CursivePos Coverage ranges")
		}
		nextIndex := 0
		for i := 0; i < count; i++ {
			r := data[4+i*6:]
			start, end, index := binary.BigEndian.Uint16(r), binary.BigEndian.Uint16(r[2:]), int(binary.BigEndian.Uint16(r[4:]))
			if start > end || end >= glyphCount || index != nextIndex || i > 0 && start <= glyphs[len(glyphs)-1] {
				return nil, errors.New("goheadless: invalid GPOS CursivePos Coverage range")
			}
			for g := uint32(start); g <= uint32(end); g++ {
				glyphs = append(glyphs, uint16(g))
			}
			nextIndex += int(end-start) + 1
		}
	default:
		return nil, errors.New("goheadless: unsupported GPOS CursivePos Coverage format")
	}
	return glyphs, nil
}

// applyOpenTypeCursivePositioning connects adjacent covered glyphs in the
// supported horizontal LTR model. It preserves advances and source clusters.
func applyOpenTypeCursivePositioning(shaped *ShapedText, lookup *gposCursiveLookup, scale float64) error {
	return applyOpenTypeCursivePositioningWithLookup(shaped, lookup, nil, scale)
}

// applySelectedGPOSCursiveSubtableInPlace executes one selected CursivePos
// subtable using the selected pass's already isolated Lookup-scoped context.
// The outer selected-pass transaction owns cluster/cache rollback; unlike the
// public wrapper this boundary must not clone the context per subtable.
func applySelectedGPOSCursiveSubtableInPlace(shaped *ShapedText, lookup *gposCursiveLookup, flags *gposPairLookup, scale float64, deviceContext *gposDeviceContext) error {
	return applyOpenTypeCursivePositioningWithLookupInPlace(shaped, lookup, flags, scale, deviceContext)
}

func applyOpenTypeCursivePositioningWithLookup(shaped *ShapedText, lookup *gposCursiveLookup, flags *gposPairLookup, scale float64, deviceContexts ...*gposDeviceContext) error {
	if shaped == nil || lookup == nil {
		return nil
	}
	// Direct callers may bypass the selected-pass preflight. Validate the
	// lookup's filtering metadata before staging or mutating glyph positions.
	if flags != nil {
		if err := validateGPOSLookupExecutionFlag(*flags); err != nil {
			return err
		}
	}
	staged := &ShapedText{Clusters: append([]ShapedCluster(nil), shaped.Clusters...)}
	// Match bookkeeping is part of the operation's observable state. Stage it
	// alongside glyph positions so a later pair failure cannot leave earlier
	// pairs marked as applied while the shaped clusters are rolled back.
	var stagedFlags *gposPairLookup
	if flags != nil {
		flagCopy := *flags
		stagedFlags = &flagCopy
		if flags.matchedCursivePairs != nil {
			flagCopy.matchedCursivePairs = make(map[uint64]bool, len(flags.matchedCursivePairs))
			for key, matched := range flags.matchedCursivePairs {
				flagCopy.matchedCursivePairs[key] = matched
			}
		}
	}
	parentDeviceContext := firstGPOSDeviceContext(deviceContexts)
	// The public wrapper is an operation boundary: it may use memoized
	// VariationIndex values while resolving this CursivePos call, but it must
	// not publish cache writes (or allocate a cache) into caller-owned state.
	// Selected-pass execution uses the in-place subtable entry point instead,
	// where the enclosing Lookup owns and commits the shared cache.
	var operationDeviceContext *gposDeviceContext
	if parentDeviceContext != nil {
		contextCopy := *parentDeviceContext
		contextCopy.Coordinates = append([]float64(nil), parentDeviceContext.Coordinates...)
		localCache := gposVariationDeviceCache{}
		if parentDeviceContext.variationCache != nil {
			localCache = *parentDeviceContext.variationCache
		}
		contextCopy.variationCache = &localCache
		operationDeviceContext = &contextCopy
	}
	if err := applyOpenTypeCursivePositioningWithLookupInPlace(staged, lookup, stagedFlags, scale, operationDeviceContext); err != nil {
		return err
	}
	copy(shaped.Clusters, staged.Clusters)
	if flags != nil && flags.matchedCursivePairs != nil && stagedFlags != nil {
		for key, matched := range stagedFlags.matchedCursivePairs {
			flags.matchedCursivePairs[key] = matched
		}
	}
	return nil
}

func applyOpenTypeCursivePositioningWithLookupInPlace(shaped *ShapedText, lookup *gposCursiveLookup, flags *gposPairLookup, scale float64, deviceContexts ...*gposDeviceContext) error {
	if shaped == nil || lookup == nil {
		return nil
	}
	var deviceContext *gposDeviceContext
	if len(deviceContexts) > 0 {
		deviceContext = deviceContexts[0]
	}

	// RIGHT_TO_LEFT changes which glyph receives cross-stream placement.
	// Build the eligible sequence once so RTL chains can be resolved from the
	// final glyph backwards, leaving that final glyph on its original baseline.
	eligible := make([]int, 0, len(shaped.Clusters))
	for i := 0; i < len(shaped.Clusters); {
		index := i
		if flags != nil {
			index = nextGPOSLookupGlyph(shaped.Clusters, i, *flags)
		} else {
			for index < len(shaped.Clusters) && !shaped.Clusters[index].HasGlyph {
				index++
			}
			if index >= len(shaped.Clusters) {
				index = -1
			}
		}
		if index < 0 {
			break
		}
		eligible = append(eligible, index)
		i = index + 1
	}

	rightToLeft := flags != nil && flags.lookupFlag&0x0001 != 0
	appliedPairs := make(map[uint64]bool)
	for pair := 0; pair+1 < len(eligible); pair++ {
		pairIndex := pair
		if rightToLeft {
			pairIndex = len(eligible) - 2 - pair
		}
		leftIndex, rightIndex := eligible[pairIndex], eligible[pairIndex+1]
		left, right := &shaped.Clusters[leftIndex], &shaped.Clusters[rightIndex]
		pairKey := uint64(uint32(leftIndex))<<32 | uint64(uint32(rightIndex))
		if flags != nil && flags.matchedCursivePairs != nil && flags.matchedCursivePairs[pairKey] {
			continue
		}
		exit, ok := lookup.records[left.GlyphID]
		if !ok || exit.Exit == nil {
			continue
		}
		entry, ok := lookup.records[right.GlyphID]
		if !ok || entry.Entry == nil {
			continue
		}

		leftPenX, leftPenY := 0.0, 0.0
		if !rightToLeft {
			leftPenX = left.XOffset + left.Advance
			leftPenY = left.YOffset
			if err := validateGPOSMarkOffsets(leftPenX, leftPenY); err != nil {
				return errors.New("goheadless: GPOS CursivePos received a non-finite source offset")
			}
			// The right glyph origin includes all intervening advances, including
			// glyphs skipped by LookupFlag and clusters without glyph output.
			for skipped := leftIndex + 1; skipped < rightIndex; skipped++ {
				leftPenX += shaped.Clusters[skipped].Advance
				if err := validateGPOSMarkOffsets(leftPenX, leftPenY); err != nil {
					return errors.New("goheadless: GPOS CursivePos intervening advance overflow")
				}
			}
		}
		var exitX, entryX, exitY, entryY float64
		var err error
		if rightToLeft {
			exitY, err = effectiveGPOSAnchorYPositionForGlyph(exit.Exit, deviceContext, scale, left.GlyphID)
			if err != nil {
				return err
			}
			entryY, err = effectiveGPOSAnchorYPositionForGlyph(entry.Entry, deviceContext, scale, right.GlyphID)
		} else {
			exitX, exitY, err = effectiveGPOSAnchorPositionForGlyph(exit.Exit, deviceContext, scale, left.GlyphID)
			if err != nil {
				return err
			}
			entryX, entryY, err = effectiveGPOSAnchorPositionForGlyph(entry.Entry, deviceContext, scale, right.GlyphID)
		}
		if err != nil {
			return err
		}
		if rightToLeft {
			// The reverse pass is exclusively responsible for cross-stream
			// alignment. Horizontal origins are resolved in the dedicated
			// left-to-right pass below; computing them here can overflow on an
			// intermediate value that is never used by the RTL algorithm.
			// For RTL attachment, the second glyph keeps its original
			// cross-stream position; adjust the first glyph to meet it.
			newYOffset := right.YOffset + entryY - exitY
			if err := validateGPOSMarkOffsets(0, newYOffset); err != nil {
				return errors.New("goheadless: GPOS CursivePos RTL anchor alignment overflow")
			}
			left.YOffset = newYOffset
		} else {
			newXOffset := leftPenX + exitX - entryX
			if err := validateGPOSMarkOffsets(newXOffset, 0); err != nil {
				return errors.New("goheadless: GPOS CursivePos horizontal anchor alignment overflow")
			}
			newYOffset := leftPenY + exitY - entryY
			if err := validateGPOSMarkOffsets(0, newYOffset); err != nil {
				return errors.New("goheadless: GPOS CursivePos anchor alignment overflow")
			}
			right.XOffset = newXOffset
			right.YOffset = newYOffset
		}
		appliedPairs[pairKey] = true
		if flags != nil && flags.matchedCursivePairs != nil {
			flags.matchedCursivePairs[pairKey] = true
		}
	}
	if rightToLeft {
		// Resolve horizontal origins from left to right after the reverse
		// cross-stream pass. Each pair computes an absolute XOffset from the
		// source glyph's pre-lookup origin; generated offsets from an earlier
		// pair must not be accumulated a second time. Skipped glyphs and
		// no-glyph source clusters still contribute their advances to the
		// pair that crosses them.
		originalXOffsets := make([]float64, len(shaped.Clusters))
		for i := range shaped.Clusters {
			originalXOffsets[i] = shaped.Clusters[i].XOffset
		}
		for pair := 0; pair+1 < len(eligible); pair++ {
			leftIndex, rightIndex := eligible[pair], eligible[pair+1]
			pairKey := uint64(uint32(leftIndex))<<32 | uint64(uint32(rightIndex))
			if !appliedPairs[pairKey] {
				continue
			}
			left, right := &shaped.Clusters[leftIndex], &shaped.Clusters[rightIndex]
			exit, ok := lookup.records[left.GlyphID]
			if !ok || exit.Exit == nil {
				continue
			}
			entry, ok := lookup.records[right.GlyphID]
			if !ok || entry.Entry == nil {
				continue
			}
			// Base and ligature glyphs use their pre-lookup origin so a
			// connected cursive chain does not count a prior pair correction
			// twice. A participating mark is different: its positioned origin
			// is the source pen for the next pair in the mark-filtered chain.
			sourceXOffset := originalXOffsets[leftIndex]
			if gposGlyphHasMarkClass(flags, left.GlyphID) {
				sourceXOffset = left.XOffset
			}
			leftPenX := sourceXOffset + left.Advance
			if err := validateGPOSMarkOffsets(leftPenX, 0); err != nil {
				return errors.New("goheadless: GPOS CursivePos source pen overflow")
			}
			for skipped := leftIndex + 1; skipped < rightIndex; skipped++ {
				leftPenX += shaped.Clusters[skipped].Advance
				if err := validateGPOSMarkOffsets(leftPenX, 0); err != nil {
					return errors.New("goheadless: GPOS CursivePos intervening advance overflow")
				}
			}
			exitX, err := effectiveGPOSAnchorXPositionForGlyph(exit.Exit, deviceContext, scale, left.GlyphID)
			if err != nil {
				return err
			}
			entryX, err := effectiveGPOSAnchorXPositionForGlyph(entry.Entry, deviceContext, scale, right.GlyphID)
			if err != nil {
				return err
			}
			newXOffset := leftPenX + exitX - entryX
			if err := validateGPOSMarkOffsets(newXOffset, 0); err != nil {
				return errors.New("goheadless: GPOS CursivePos horizontal anchor alignment overflow")
			}
			right.XOffset = newXOffset
		}
	}
	return nil
}

// parseOpenTypeMarkToBasePositioning parses MarkToBasePos Format 1. Anchor
// point indices are retained only as validated metadata; point resolution is
// not available in the current outline-positioning pipeline.
func parseOpenTypeMarkToBasePositioning(data []byte, glyphCount uint16) (*gposMarkBaseLookup, error) {
	if len(data) < 12 || binary.BigEndian.Uint16(data[:2]) != 1 {
		return nil, errors.New("goheadless: unsupported or truncated GPOS MarkToBase format")
	}
	markCoverageOffset := int(binary.BigEndian.Uint16(data[2:4]))
	baseCoverageOffset := int(binary.BigEndian.Uint16(data[4:6]))
	classCount := binary.BigEndian.Uint16(data[6:8])
	markArrayOffset := int(binary.BigEndian.Uint16(data[8:10]))
	baseArrayOffset := int(binary.BigEndian.Uint16(data[10:12]))
	if classCount == 0 {
		return nil, errors.New("goheadless: invalid GPOS MarkToBase class count")
	}
	type sibling struct {
		name   string
		offset int
	}
	siblings := []sibling{
		{name: "MarkCoverage", offset: markCoverageOffset},
		{name: "BaseCoverage", offset: baseCoverageOffset},
		{name: "MarkArray", offset: markArrayOffset},
		{name: "BaseArray", offset: baseArrayOffset},
	}
	ordered := make([]int, len(siblings))
	for i, item := range siblings {
		if item.offset < 12 || item.offset > len(data)-2 {
			return nil, fmt.Errorf("goheadless: GPOS MarkToBase %s offset out of bounds", item.name)
		}
		ordered[i] = item.offset
	}
	sort.Ints(ordered)
	for i := 1; i < len(ordered); i++ {
		if ordered[i] == ordered[i-1] {
			return nil, errors.New("goheadless: duplicate GPOS MarkToBase sibling offset")
		}
	}
	bounded := func(offset int) []byte {
		end := contextualSiblingEnd(offset, ordered, len(data))
		return data[offset:end]
	}
	markCoverage, err := parseOpenTypeCoverage(bounded(markCoverageOffset), glyphCount)
	if err != nil {
		return nil, err
	}
	baseCoverage, err := parseOpenTypeCoverage(bounded(baseCoverageOffset), glyphCount)
	if err != nil {
		return nil, err
	}
	markArray, baseArray := bounded(markArrayOffset), bounded(baseArrayOffset)
	if len(markArray) < 2 || len(baseArray) < 2 {
		return nil, errors.New("goheadless: truncated GPOS Mark/Base array")
	}
	markCount := int(binary.BigEndian.Uint16(markArray[:2]))
	baseCount := int(binary.BigEndian.Uint16(baseArray[:2]))
	if markCount != len(markCoverage) || baseCount != len(baseCoverage) || markCount > (len(markArray)-2)/4 {
		return nil, errors.New("goheadless: GPOS Mark/Base array count does not match Coverage")
	}
	recordSize := 2 * int(classCount)
	if baseCount > (len(baseArray)-2)/recordSize {
		return nil, errors.New("goheadless: truncated GPOS BaseArray records")
	}

	markRecordEnd := 2 + markCount*4
	markOffsets := make([]int, 0, markCount)
	for i := 0; i < markCount; i++ {
		offset := int(binary.BigEndian.Uint16(markArray[2+i*4+2:]))
		if offset < markRecordEnd || offset > len(markArray)-6 {
			return nil, errors.New("goheadless: invalid GPOS MarkRecord anchor offset")
		}
		markOffsets = append(markOffsets, offset)
	}
	sort.Ints(markOffsets)
	orderedMarks := markOffsets
	for i := 1; i < len(orderedMarks); i++ {
		if orderedMarks[i] == orderedMarks[i-1] {
			return nil, errors.New("goheadless: duplicate GPOS MarkArray anchor offset")
		}
	}
	markAnchor := func(offset int) []byte {
		end := contextualSiblingEnd(offset, orderedMarks, len(markArray))
		return markArray[offset:end]
	}

	baseRecordEnd := 2 + baseCount*recordSize
	baseOffsets := make([]int, 0, baseCount*int(classCount))
	for i := 0; i < baseCount; i++ {
		record := baseArray[2+i*recordSize : 2+(i+1)*recordSize]
		for class := 0; class < int(classCount); class++ {
			offset := int(binary.BigEndian.Uint16(record[class*2:]))
			if offset == 0 {
				continue
			}
			if offset < baseRecordEnd || offset > len(baseArray)-6 {
				return nil, errors.New("goheadless: GPOS BaseAnchor offset out of bounds")
			}
			baseOffsets = append(baseOffsets, offset)
		}
	}
	sort.Ints(baseOffsets)
	orderedBases := baseOffsets
	for i := 1; i < len(orderedBases); i++ {
		if orderedBases[i] == orderedBases[i-1] {
			return nil, errors.New("goheadless: duplicate GPOS BaseArray anchor offset")
		}
	}
	baseAnchor := func(offset int) []byte {
		end := contextualSiblingEnd(offset, orderedBases, len(baseArray))
		return baseArray[offset:end]
	}

	result := &gposMarkBaseLookup{marks: make(map[uint16]gposMarkBaseRecord, markCount), bases: make(map[uint16][]*gposMarkBaseAnchor, baseCount), classCount: classCount}
	for i, glyph := range markCoverage {
		record := markArray[2+i*4 : 2+(i+1)*4]
		class := binary.BigEndian.Uint16(record[:2])
		offset := int(binary.BigEndian.Uint16(record[2:]))
		if class >= classCount {
			return nil, errors.New("goheadless: invalid GPOS MarkRecord class")
		}
		anchor, anchorErr := parseOpenTypeAnchorData(markAnchor(offset))
		if anchorErr != nil {
			return nil, fmt.Errorf("goheadless: invalid GPOS MarkToBase MarkRecord anchor for glyph %d at MarkArray offset %d: %w", glyph, offset, anchorErr)
		}
		if anchor == nil {
			return nil, errors.New("goheadless: missing GPOS MarkRecord anchor")
		}
		result.marks[glyph] = gposMarkBaseRecord{Class: class, Anchor: *anchor}
	}
	for i, glyph := range baseCoverage {
		record := baseArray[2+i*recordSize : 2+(i+1)*recordSize]
		anchors := make([]*gposMarkBaseAnchor, int(classCount))
		for class := 0; class < int(classCount); class++ {
			offset := int(binary.BigEndian.Uint16(record[class*2:]))
			if offset == 0 {
				continue
			}
			anchor, anchorErr := parseOpenTypeAnchorData(baseAnchor(offset))
			if anchorErr != nil {
				return nil, fmt.Errorf("goheadless: invalid GPOS MarkToBase BaseAnchor for glyph %d class %d at BaseArray offset %d: %w", glyph, class, offset, anchorErr)
			}
			if anchor == nil {
				return nil, errors.New("goheadless: missing GPOS BaseAnchor")
			}
			anchors[class] = anchor
		}
		result.bases[glyph] = anchors
	}
	return result, nil
}

// applyOpenTypeMarkToBase aligns each combining mark with the matching
// anchor class on the nearest preceding base glyph. Intervening marks are
// skipped so a run can contain multiple marks attached to the same base.
func applyOpenTypeMarkToBase(shaped *ShapedText, lookup *gposMarkBaseLookup, scale float64) error {
	return applyOpenTypeMarkToBaseWithLookup(shaped, lookup, nil, scale)
}

func applyOpenTypeMarkToBaseWithLookup(shaped *ShapedText, lookup *gposMarkBaseLookup, flags *gposPairLookup, scale float64, deviceContexts ...*gposDeviceContext) error {
	if shaped == nil || lookup == nil {
		return nil
	}
	staged := &ShapedText{Clusters: append([]ShapedCluster(nil), shaped.Clusters...)}
	stagedFlags := cloneGPOSAttachmentLookupFlags(flags)
	parentDeviceContext := firstGPOSDeviceContext(deviceContexts)
	operationContext, cache, publishCache := gposAttachmentOperationDeviceContext(parentDeviceContext)
	var cacheSnapshot gposVariationDeviceCache
	if cache != nil {
		// Keep an existing child Lookup cache pointer stable across repeated
		// PosLookupRecords, but publish a newly allocated cache only on commit.
		cacheSnapshot = *cache
	}
	if err := applyOpenTypeMarkToBaseWithLookupInPlace(staged, lookup, stagedFlags, scale, operationContext); err != nil {
		if cache != nil {
			*cache = cacheSnapshot
		}
		return err
	}
	if publishCache {
		parentDeviceContext.variationCache = cache
	}
	copy(shaped.Clusters, staged.Clusters)
	commitGPOSAttachmentLookupFlags(flags, stagedFlags)
	return nil
}

func applyOpenTypeMarkToBaseWithLookupInPlace(shaped *ShapedText, lookup *gposMarkBaseLookup, flags *gposPairLookup, scale float64, deviceContexts ...*gposDeviceContext) error {
	if shaped == nil || lookup == nil {
		return nil
	}
	var deviceContext *gposDeviceContext
	if len(deviceContexts) > 0 {
		deviceContext = deviceContexts[0]
	}
	for i := 0; i < len(shaped.Clusters); i++ {
		mark := &shaped.Clusters[i]
		if flags != nil && flags.matchedAttachmentGlyphs != nil && flags.matchedAttachmentGlyphs[i] {
			continue
		}
		if !mark.HasGlyph || (flags != nil && gposLookupIgnoresGlyph(*flags, mark.GlyphID)) {
			continue
		}
		markRecord, isMark := lookup.marks[mark.GlyphID]
		if !isMark {
			continue
		}

		baseIndex := -1
		for j := i - 1; j >= 0; j-- {
			candidate := &shaped.Clusters[j]
			if candidate.LigatureSpanContinuation {
				continue
			}
			if !candidate.HasGlyph {
				break
			}
			if flags != nil && gposLookupIgnoresGlyph(*flags, candidate.GlyphID) {
				continue
			}
			if _, anotherMark := lookup.marks[candidate.GlyphID]; anotherMark {
				// A mark covered by this MarkToBase subtable may already have
				// been attached to the same base; allow normal mark stacking.
				continue
			}
			if gposGlyphHasMarkClass(flags, candidate.GlyphID) {
				// A visible GDEF mark outside this subtable's Mark Coverage
				// blocks attachment through it. LookupFlag-filtered marks
				// were skipped above.
				break
			}
			if _, isBase := lookup.bases[candidate.GlyphID]; isBase {
				baseIndex = j
			}
			break
		}
		if baseIndex < 0 {
			continue
		}
		baseAnchors := lookup.bases[shaped.Clusters[baseIndex].GlyphID]
		if int(markRecord.Class) >= len(baseAnchors) || baseAnchors[markRecord.Class] == nil {
			continue
		}

		// Compute the complete attachment into locals. A malformed offset must
		// not partially update the mark or consume its one-time attachment slot.
		precedingAdvance := 0.0
		for j := baseIndex; j < i; j++ {
			precedingAdvance += shaped.Clusters[j].Advance
			if err := validateGPOSMarkOffsets(precedingAdvance, 0); err != nil {
				return errors.New("goheadless: GPOS MarkToBase advance accumulation overflow")
			}
		}
		base := &shaped.Clusters[baseIndex]
		baseGlyphID := shaped.Clusters[baseIndex].GlyphID
		baseAnchor := baseAnchors[markRecord.Class]
		baseX, baseY, err := effectiveGPOSAnchorPositionForGlyph(baseAnchor, deviceContext, scale, baseGlyphID)
		if err != nil {
			return err
		}
		markX, markY, err := effectiveGPOSAnchorPositionForGlyph(&markRecord.Anchor, deviceContext, scale, mark.GlyphID)
		if err != nil {
			return err
		}
		// Validate each arithmetic stage as well as the final result. This
		// keeps overflow detection explicit even when later subtraction could
		// otherwise turn an infinity into a NaN.
		newXOffset := mark.XOffset + base.XOffset
		newYOffset := mark.YOffset + base.YOffset
		if err := validateGPOSMarkOffsets(newXOffset, newYOffset); err != nil {
			return errors.New("goheadless: GPOS MarkToBase parent-offset addition overflow")
		}
		newXOffset += baseX
		newYOffset += baseY
		if err := validateGPOSMarkOffsets(newXOffset, newYOffset); err != nil {
			return errors.New("goheadless: GPOS MarkToBase base-anchor addition overflow")
		}
		newXOffset -= markX
		newYOffset -= markY
		if err := validateGPOSMarkOffsets(newXOffset, newYOffset); err != nil {
			return errors.New("goheadless: GPOS MarkToBase mark-anchor subtraction overflow")
		}
		if flags != nil && flags.priorMarkToBaseAttachments[i] {
			// The earlier MarkToBase Lookup already incorporated this run
			// advance into the mark origin. Compensate it when adding another
			// independent anchor delta so the advance is not subtracted twice.
			newXOffset += precedingAdvance
		} else {
			newXOffset -= precedingAdvance
		}
		if err := validateGPOSMarkOffsets(newXOffset, newYOffset); err != nil {
			return errors.New("goheadless: GPOS MarkToBase advance adjustment overflow")
		}
		if flags != nil && flags.priorMarkToBaseAttachments != nil {
			flags.priorMarkToBaseAttachments[i] = true
		}
		if flags != nil && flags.matchedAttachmentGlyphs != nil {
			flags.matchedAttachmentGlyphs[i] = true
		}
		mark.XOffset, mark.YOffset = newXOffset, newYOffset
	}
	return nil
}

func parseOpenTypeMarkToLigaturePositioning(data []byte, glyphCount uint16) (*gposMarkLigatureLookup, error) {
	if len(data) < 12 || binary.BigEndian.Uint16(data[:2]) != 1 {
		return nil, errors.New("goheadless: unsupported or truncated GPOS MarkToLigature format")
	}
	markCoverageOffset := int(binary.BigEndian.Uint16(data[2:4]))
	ligatureCoverageOffset := int(binary.BigEndian.Uint16(data[4:6]))
	classCount := binary.BigEndian.Uint16(data[6:8])
	markArrayOffset := int(binary.BigEndian.Uint16(data[8:10]))
	ligatureArrayOffset := int(binary.BigEndian.Uint16(data[10:12]))
	if classCount == 0 {
		return nil, errors.New("goheadless: invalid GPOS MarkToLigature class count")
	}
	siblingOffsets := []int{markCoverageOffset, ligatureCoverageOffset, markArrayOffset, ligatureArrayOffset}
	orderedSiblings := append([]int(nil), siblingOffsets...)
	for _, offset := range orderedSiblings {
		if offset < 12 || offset > len(data)-2 {
			return nil, errors.New("goheadless: GPOS MarkToLigature sibling offset out of bounds")
		}
	}
	sort.Ints(orderedSiblings)
	for i := 1; i < len(orderedSiblings); i++ {
		if orderedSiblings[i] == orderedSiblings[i-1] {
			return nil, errors.New("goheadless: duplicate GPOS MarkToLigature sibling offset")
		}
	}
	bounded := func(offset int) []byte {
		end := contextualSiblingEnd(offset, orderedSiblings, len(data))
		return data[offset:end]
	}
	markCoverage, err := parseOpenTypeCoverage(bounded(markCoverageOffset), glyphCount)
	if err != nil {
		return nil, err
	}
	ligatureCoverage, err := parseOpenTypeCoverage(bounded(ligatureCoverageOffset), glyphCount)
	if err != nil {
		return nil, err
	}
	markArray, ligatureArray := bounded(markArrayOffset), bounded(ligatureArrayOffset)
	if len(markArray) < 2 || len(ligatureArray) < 2 {
		return nil, errors.New("goheadless: truncated GPOS MarkToLigature arrays")
	}
	markCount := int(binary.BigEndian.Uint16(markArray[:2]))
	ligatureCount := int(binary.BigEndian.Uint16(ligatureArray[:2]))
	if markCount != len(markCoverage) || ligatureCount != len(ligatureCoverage) ||
		markCount > (len(markArray)-2)/4 || ligatureCount > (len(ligatureArray)-2)/2 {
		return nil, errors.New("goheadless: GPOS Mark/Ligature array count does not match Coverage")
	}
	markRecordEnd := 2 + markCount*4
	markAnchorOffsets := make([]int, 0, markCount)
	for i := 0; i < markCount; i++ {
		offset := int(binary.BigEndian.Uint16(markArray[2+i*4+2:]))
		if offset < markRecordEnd || offset > len(markArray)-6 {
			return nil, errors.New("goheadless: invalid GPOS MarkRecord anchor offset")
		}
		markAnchorOffsets = append(markAnchorOffsets, offset)
	}
	sort.Ints(markAnchorOffsets)
	orderedMarkAnchors := markAnchorOffsets
	for i := 1; i < len(orderedMarkAnchors); i++ {
		if orderedMarkAnchors[i] == orderedMarkAnchors[i-1] {
			return nil, errors.New("goheadless: duplicate GPOS MarkArray anchor offset")
		}
	}
	markAnchorData := func(offset int) []byte {
		end := contextualSiblingEnd(offset, orderedMarkAnchors, len(markArray))
		return markArray[offset:end]
	}
	result := &gposMarkLigatureLookup{
		marks:      make(map[uint16]gposMarkBaseRecord, markCount),
		ligatures:  make(map[uint16]gposMarkLigatureAttach, ligatureCount),
		classCount: classCount,
	}
	for i, glyph := range markCoverage {
		record := markArray[2+i*4 : 2+(i+1)*4]
		class := binary.BigEndian.Uint16(record[:2])
		offset := int(binary.BigEndian.Uint16(record[2:]))
		if class >= classCount {
			return nil, errors.New("goheadless: invalid GPOS MarkRecord class")
		}
		anchor, anchorErr := parseOpenTypeAnchorData(markAnchorData(offset))
		if anchorErr != nil {
			return nil, anchorErr
		}
		result.marks[glyph] = gposMarkBaseRecord{Class: class, Anchor: *anchor}
	}
	attachOffsets := make([]int, 0, ligatureCount)
	attachRecordEnd := 2 + ligatureCount*2
	for i := 0; i < ligatureCount; i++ {
		offset := int(binary.BigEndian.Uint16(ligatureArray[2+i*2:]))
		if offset < attachRecordEnd || offset > len(ligatureArray)-2 {
			return nil, errors.New("goheadless: GPOS LigatureAttach offset out of bounds")
		}
		attachOffsets = append(attachOffsets, offset)
	}
	orderedAttaches := append([]int(nil), attachOffsets...)
	sort.Ints(orderedAttaches)
	for i := 1; i < len(orderedAttaches); i++ {
		if orderedAttaches[i] == orderedAttaches[i-1] {
			return nil, errors.New("goheadless: duplicate GPOS LigatureAttach offset")
		}
	}
	for i, glyph := range ligatureCoverage {
		attachOffset := attachOffsets[i]
		attachEnd := contextualSiblingEnd(attachOffset, orderedAttaches, len(ligatureArray))
		attach := ligatureArray[attachOffset:attachEnd]
		componentCount := int(binary.BigEndian.Uint16(attach[:2]))
		recordSize := 2 * int(classCount)
		if componentCount == 0 || componentCount > (len(attach)-2)/recordSize {
			return nil, errors.New("goheadless: invalid or truncated GPOS LigatureAttach components")
		}
		componentRecordsEnd := 2 + componentCount*recordSize
		anchorOffsets := make([]int, 0, componentCount*int(classCount))
		for component := 0; component < componentCount; component++ {
			record := attach[2+component*recordSize : 2+(component+1)*recordSize]
			for class := 0; class < int(classCount); class++ {
				offset := int(binary.BigEndian.Uint16(record[class*2:]))
				if offset == 0 {
					continue
				}
				if offset < componentRecordsEnd || offset > len(attach)-6 {
					return nil, errors.New("goheadless: GPOS LigatureAttach anchor offset out of bounds")
				}
				anchorOffsets = append(anchorOffsets, offset)
			}
		}
		sort.Ints(anchorOffsets)
		orderedAnchors := anchorOffsets
		for j := 1; j < len(orderedAnchors); j++ {
			if orderedAnchors[j] == orderedAnchors[j-1] {
				return nil, errors.New("goheadless: duplicate GPOS LigatureAttach anchor offset")
			}
		}
		components := make([][]*gposMarkBaseAnchor, componentCount)
		for component := 0; component < componentCount; component++ {
			record := attach[2+component*recordSize : 2+(component+1)*recordSize]
			anchors := make([]*gposMarkBaseAnchor, int(classCount))
			for class := 0; class < int(classCount); class++ {
				offset := int(binary.BigEndian.Uint16(record[class*2:]))
				if offset == 0 {
					continue
				}
				end := contextualSiblingEnd(offset, orderedAnchors, len(attach))
				anchor, anchorErr := parseOpenTypeAnchorData(attach[offset:end])
				if anchorErr != nil {
					return nil, anchorErr
				}
				anchors[class] = anchor
			}
			components[component] = anchors
		}
		result.ligatures[glyph] = gposMarkLigatureAttach{Components: components}
	}
	return result, nil
}

// parseOpenTypeMarkToMarkPositioning parses MarkToMarkPos Format 1.
// Mark1 records identify the attaching mark and its anchor; Mark2Array
// supplies the matching class anchor on the preceding mark glyph.
func parseOpenTypeMarkToMarkPositioning(data []byte, glyphCount uint16) (*gposMarkMarkLookup, error) {
	if len(data) < 12 || binary.BigEndian.Uint16(data[:2]) != 1 {
		return nil, errors.New("goheadless: unsupported or truncated GPOS MarkToMark format")
	}
	mark1CoverageOffset := int(binary.BigEndian.Uint16(data[2:4]))
	mark2CoverageOffset := int(binary.BigEndian.Uint16(data[4:6]))
	classCount := binary.BigEndian.Uint16(data[6:8])
	mark1ArrayOffset := int(binary.BigEndian.Uint16(data[8:10]))
	mark2ArrayOffset := int(binary.BigEndian.Uint16(data[10:12]))
	if classCount == 0 {
		return nil, errors.New("goheadless: invalid GPOS MarkToMark class count")
	}
	orderedSiblings := []int{mark1CoverageOffset, mark2CoverageOffset, mark1ArrayOffset, mark2ArrayOffset}
	for _, offset := range orderedSiblings {
		if offset < 12 || offset > len(data)-2 {
			return nil, errors.New("goheadless: GPOS MarkToMark sibling offset out of bounds")
		}
	}
	sort.Ints(orderedSiblings)
	for i := 1; i < len(orderedSiblings); i++ {
		if orderedSiblings[i] == orderedSiblings[i-1] {
			return nil, errors.New("goheadless: duplicate GPOS MarkToMark sibling offset")
		}
	}
	bounded := func(offset int) []byte {
		end := contextualSiblingEnd(offset, orderedSiblings, len(data))
		return data[offset:end]
	}
	mark1Coverage, err := parseOpenTypeCoverage(bounded(mark1CoverageOffset), glyphCount)
	if err != nil {
		return nil, err
	}
	mark2Coverage, err := parseOpenTypeCoverage(bounded(mark2CoverageOffset), glyphCount)
	if err != nil {
		return nil, err
	}
	mark1Array, mark2Array := bounded(mark1ArrayOffset), bounded(mark2ArrayOffset)
	if len(mark1Array) < 2 || len(mark2Array) < 2 {
		return nil, errors.New("goheadless: truncated GPOS Mark1/Mark2 arrays")
	}
	mark1Count := int(binary.BigEndian.Uint16(mark1Array[:2]))
	mark2Count := int(binary.BigEndian.Uint16(mark2Array[:2]))
	recordSize := 2 * int(classCount)
	if mark1Count != len(mark1Coverage) || mark2Count != len(mark2Coverage) ||
		mark1Count > (len(mark1Array)-2)/4 || mark2Count > (len(mark2Array)-2)/recordSize {
		return nil, errors.New("goheadless: GPOS Mark1/Mark2 array count does not match Coverage")
	}
	mark1RecordEnd := 2 + mark1Count*4
	mark1Offsets := make([]int, 0, mark1Count)
	for i := 0; i < mark1Count; i++ {
		record := mark1Array[2+i*4 : 2+(i+1)*4]
		class := binary.BigEndian.Uint16(record[:2])
		offset := int(binary.BigEndian.Uint16(record[2:]))
		if class >= classCount || offset < mark1RecordEnd || offset > len(mark1Array)-6 {
			return nil, errors.New("goheadless: invalid GPOS Mark1Record class or anchor offset")
		}
		mark1Offsets = append(mark1Offsets, offset)
	}
	sort.Ints(mark1Offsets)
	orderedMark1 := mark1Offsets
	for i := 1; i < len(orderedMark1); i++ {
		if orderedMark1[i] == orderedMark1[i-1] {
			return nil, errors.New("goheadless: duplicate GPOS Mark1Array anchor offset")
		}
	}
	mark1Anchor := func(offset int) []byte {
		end := contextualSiblingEnd(offset, orderedMark1, len(mark1Array))
		return mark1Array[offset:end]
	}
	result := &gposMarkMarkLookup{
		marks:      make(map[uint16]gposMarkBaseRecord, mark1Count),
		mark2:      make(map[uint16][]*gposMarkBaseAnchor, mark2Count),
		classCount: classCount,
	}
	for i, glyph := range mark1Coverage {
		record := mark1Array[2+i*4 : 2+(i+1)*4]
		class := binary.BigEndian.Uint16(record[:2])
		offset := int(binary.BigEndian.Uint16(record[2:]))
		anchor, anchorErr := parseOpenTypeAnchorData(mark1Anchor(offset))
		if anchorErr != nil {
			return nil, anchorErr
		}
		result.marks[glyph] = gposMarkBaseRecord{Class: class, Anchor: *anchor}
	}
	mark2RecordEnd := 2 + mark2Count*recordSize
	mark2Offsets := make([]int, 0, mark2Count*int(classCount))
	for i := 0; i < mark2Count; i++ {
		record := mark2Array[2+i*recordSize : 2+(i+1)*recordSize]
		for class := 0; class < int(classCount); class++ {
			offset := int(binary.BigEndian.Uint16(record[class*2:]))
			if offset == 0 {
				continue
			}
			if offset < mark2RecordEnd || offset > len(mark2Array)-6 {
				return nil, errors.New("goheadless: GPOS Mark2Anchor offset out of bounds")
			}
			mark2Offsets = append(mark2Offsets, offset)
		}
	}
	sort.Ints(mark2Offsets)
	orderedMark2 := mark2Offsets
	for i := 1; i < len(orderedMark2); i++ {
		if orderedMark2[i] == orderedMark2[i-1] {
			return nil, errors.New("goheadless: duplicate GPOS Mark2Array anchor offset")
		}
	}
	for i, glyph := range mark2Coverage {
		record := mark2Array[2+i*recordSize : 2+(i+1)*recordSize]
		anchors := make([]*gposMarkBaseAnchor, int(classCount))
		for class := 0; class < int(classCount); class++ {
			offset := int(binary.BigEndian.Uint16(record[class*2:]))
			if offset == 0 {
				continue
			}
			end := contextualSiblingEnd(offset, orderedMark2, len(mark2Array))
			anchor, anchorErr := parseOpenTypeAnchorData(mark2Array[offset:end])
			if anchorErr != nil {
				return nil, anchorErr
			}
			anchors[class] = anchor
		}
		result.mark2[glyph] = anchors
	}
	return result, nil
}

// applyOpenTypeMarkToMark positions a Mark1 glyph against the immediately
// preceding covered Mark2 glyph. Existing placement on the parent mark is
// inherited, allowing a chain of stacked marks to retain the anchor origin.
func applyOpenTypeMarkToMark(shaped *ShapedText, lookup *gposMarkMarkLookup, scale float64) error {
	return applyOpenTypeMarkToMarkWithLookup(shaped, lookup, nil, scale)
}

// applySelectedGPOSMarkToMarkSubtableInPlace executes one selected MarkToMark
// subtable against the selected phase's already isolated Lookup context.
// The outer MarkToMark phase owns the staged cluster transaction.
func applySelectedGPOSMarkToMarkSubtableInPlace(shaped *ShapedText, lookup *gposMarkMarkLookup, flags *gposPairLookup, scale float64, deviceContext *gposDeviceContext) error {
	return applyOpenTypeMarkToMarkWithLookupInPlace(shaped, lookup, flags, scale, deviceContext)
}

func applyOpenTypeMarkToMarkWithLookup(shaped *ShapedText, lookup *gposMarkMarkLookup, flags *gposPairLookup, scale float64, deviceContexts ...*gposDeviceContext) error {
	if shaped == nil || lookup == nil {
		return nil
	}
	staged := &ShapedText{Clusters: append([]ShapedCluster(nil), shaped.Clusters...)}
	stagedFlags := cloneGPOSAttachmentLookupFlags(flags)
	deviceContext := firstGPOSDeviceContext(deviceContexts)
	operationContext, cache, publishCache := gposAttachmentOperationDeviceContext(deviceContext)
	var cacheSnapshot gposVariationDeviceCache
	if cache != nil {
		cacheSnapshot = *cache
	}
	if err := applyOpenTypeMarkToMarkWithLookupInPlace(staged, lookup, stagedFlags, scale, operationContext); err != nil {
		if cache != nil {
			*cache = cacheSnapshot
		}
		return err
	}
	if publishCache {
		deviceContext.variationCache = cache
	}
	copy(shaped.Clusters, staged.Clusters)
	commitGPOSAttachmentLookupFlags(flags, stagedFlags)
	return nil
}

func applyOpenTypeMarkToMarkWithLookupInPlace(shaped *ShapedText, lookup *gposMarkMarkLookup, flags *gposPairLookup, scale float64, deviceContexts ...*gposDeviceContext) error {
	if shaped == nil || lookup == nil {
		return nil
	}
	var deviceContext *gposDeviceContext
	if len(deviceContexts) > 0 {
		deviceContext = deviceContexts[0]
	}
	for i := 0; i < len(shaped.Clusters); i++ {
		mark1 := &shaped.Clusters[i]
		if flags != nil && flags.matchedAttachmentGlyphs != nil && flags.matchedAttachmentGlyphs[i] {
			continue
		}
		if !mark1.HasGlyph || (flags != nil && gposLookupIgnoresGlyph(*flags, mark1.GlyphID)) {
			continue
		}
		markRecord, ok := lookup.marks[mark1.GlyphID]
		if !ok {
			continue
		}
		parentIndex := i - 1
		for parentIndex >= 0 {
			candidate := &shaped.Clusters[parentIndex]
			if candidate.HasGlyph && (flags == nil || !gposLookupIgnoresGlyph(*flags, candidate.GlyphID)) {
				break
			}
			parentIndex--
		}
		if parentIndex < 0 {
			continue
		}
		parent := &shaped.Clusters[parentIndex]
		anchors, ok := lookup.mark2[parent.GlyphID]
		if !ok || int(markRecord.Class) >= len(anchors) || anchors[markRecord.Class] == nil {
			continue
		}
		// LookupFlag may skip glyphs between the parent mark and this mark.
		// Those glyphs still occupy advance in the run, so account for every
		// intervening cluster when converting the parent-relative anchor into
		// the current mark's origin-relative offset.
		precedingAdvance := 0.0
		for j := parentIndex; j < i; j++ {
			precedingAdvance += shaped.Clusters[j].Advance
			if err := validateGPOSMarkOffsets(precedingAdvance, 0); err != nil {
				return errors.New("goheadless: GPOS MarkToMark advance accumulation overflow")
			}
		}
		anchor := anchors[markRecord.Class]
		parentX, parentY, err := effectiveGPOSAnchorPositionForGlyph(anchor, deviceContext, scale, parent.GlyphID)
		if err != nil {
			return err
		}
		markX, markY, err := effectiveGPOSAnchorPositionForGlyph(&markRecord.Anchor, deviceContext, scale, mark1.GlyphID)
		if err != nil {
			return err
		}
		// MarkToMark establishes the child's position from the parent's
		// resolved origin and the two attachment anchors. The child's previous
		// placement is replaced; carrying it forward would double-apply an
		// earlier MarkToBase/MarkToMark adjustment.
		newXOffset := parent.XOffset
		newYOffset := parent.YOffset
		if err := validateGPOSMarkOffsets(newXOffset, newYOffset); err != nil {
			return errors.New("goheadless: GPOS MarkToMark parent offset is non-finite")
		}
		newXOffset += parentX
		newYOffset += parentY
		if err := validateGPOSMarkOffsets(newXOffset, newYOffset); err != nil {
			return errors.New("goheadless: GPOS MarkToMark parent-anchor addition overflow")
		}
		newXOffset -= markX
		newYOffset -= markY
		if err := validateGPOSMarkOffsets(newXOffset, newYOffset); err != nil {
			return errors.New("goheadless: GPOS MarkToMark mark-anchor subtraction overflow")
		}
		newXOffset -= precedingAdvance
		if err := validateGPOSMarkOffsets(newXOffset, newYOffset); err != nil {
			return errors.New("goheadless: GPOS MarkToMark advance adjustment overflow")
		}
		mark1.XOffset, mark1.YOffset = newXOffset, newYOffset
		if flags != nil && flags.matchedAttachmentGlyphs != nil {
			flags.matchedAttachmentGlyphs[i] = true
		}
	}
	return nil
}

// parseOpenTypeClassDefinition expands a ClassDef table to one class value per
// glyph. Unlisted glyphs are class zero as required by the OpenType layout
// model. Class values are checked against the caller's class count.
func parseOpenTypeClassDefinition(data []byte, offset int, glyphCount, classCount uint16) ([]uint16, error) {
	if offset < 0 || offset > len(data)-4 {
		return nil, errors.New("goheadless: GPOS ClassDef offset out of bounds")
	}
	table := data[offset:]
	format := binary.BigEndian.Uint16(table[:2])
	classes := make([]uint16, int(glyphCount))
	switch format {
	case 1:
		if len(table) < 6 {
			return nil, errors.New("goheadless: truncated GPOS ClassDef format 1")
		}
		start := int(binary.BigEndian.Uint16(table[2:4]))
		count := int(binary.BigEndian.Uint16(table[4:6]))
		if count > (len(table)-6)/2 || start > int(glyphCount) || count > int(glyphCount)-start {
			return nil, errors.New("goheadless: GPOS ClassDef format 1 glyph range out of bounds")
		}
		for i := 0; i < count; i++ {
			class := binary.BigEndian.Uint16(table[6+i*2:])
			if class >= classCount {
				return nil, fmt.Errorf("goheadless: GPOS ClassDef class value %d out of range for class count %d", class, classCount)
			}
			classes[start+i] = class
		}
	case 2:
		if len(table) < 4 {
			return nil, errors.New("goheadless: truncated GPOS ClassDef format 2")
		}
		count := int(binary.BigEndian.Uint16(table[2:4]))
		if count > (len(table)-4)/6 {
			return nil, errors.New("goheadless: truncated GPOS ClassRangeRecords")
		}
		var previousEnd int = -1
		for i := 0; i < count; i++ {
			record := table[4+i*6:]
			start := int(binary.BigEndian.Uint16(record[0:2]))
			end := int(binary.BigEndian.Uint16(record[2:4]))
			class := binary.BigEndian.Uint16(record[4:6])
			if start > end || end >= int(glyphCount) || start <= previousEnd {
				return nil, errors.New("goheadless: invalid or overlapping GPOS ClassDef range")
			}
			if class >= classCount {
				return nil, errors.New("goheadless: GPOS ClassDef class value out of range")
			}
			for glyph := start; glyph <= end; glyph++ {
				classes[glyph] = class
			}
			previousEnd = end
		}
	default:
		return nil, errors.New("goheadless: unsupported GPOS ClassDef format")
	}
	return classes, nil
}

// parseOpenTypePairPositionFormat2 parses the class-pair matrix and keeps it
// compact; class lookups are performed only for adjacent glyphs in the shaper.
func parseOpenTypePairPositionFormat2(data []byte, glyphCount uint16) (gposPairLookup, error) {
	var result gposPairLookup
	if len(data) < 16 || binary.BigEndian.Uint16(data[:2]) != 2 {
		return gposPairLookup{}, errors.New("goheadless: unsupported or truncated GPOS PairPos format 2")
	}
	coverageOffset := int(binary.BigEndian.Uint16(data[2:4]))
	valueFormat1 := binary.BigEndian.Uint16(data[4:6])
	valueFormat2 := binary.BigEndian.Uint16(data[6:8])
	classDef1Offset := int(binary.BigEndian.Uint16(data[8:10]))
	classDef2Offset := int(binary.BigEndian.Uint16(data[10:12]))
	class1Count := binary.BigEndian.Uint16(data[12:14])
	class2Count := binary.BigEndian.Uint16(data[14:16])
	if valueFormat1&^uint16(0x00ff) != 0 || valueFormat2&^uint16(0x00ff) != 0 {
		return gposPairLookup{}, errors.New("goheadless: GPOS ValueRecord has reserved format bits")
	}
	if class1Count == 0 || class2Count == 0 || int(class1Count) > int(^uint(0)>>1)/int(class2Count) {
		return gposPairLookup{}, errors.New("goheadless: invalid GPOS class matrix dimensions")
	}
	matrixCount := int(class1Count) * int(class2Count)
	size1 := bits.OnesCount16(valueFormat1) * 2
	size2 := bits.OnesCount16(valueFormat2) * 2
	recordSize := size1 + size2
	if recordSize != 0 && matrixCount > (len(data)-16)/recordSize {
		return gposPairLookup{}, errors.New("goheadless: truncated GPOS class-pair matrix")
	}
	matrixEnd := 16 + matrixCount*recordSize

	type pairTable struct {
		name   string
		offset int
	}
	tables := []pairTable{
		{name: "Coverage", offset: coverageOffset},
		{name: "ClassDef1", offset: classDef1Offset},
		{name: "ClassDef2", offset: classDef2Offset},
	}
	structuralOffsets := make([]int, len(tables))
	for i, table := range tables {
		if table.offset < matrixEnd || table.offset > len(data)-4 {
			return gposPairLookup{}, fmt.Errorf("goheadless: GPOS PairPos %s offset overlaps class matrix or is out of bounds", table.name)
		}
		structuralOffsets[i] = table.offset
	}
	sort.Ints(structuralOffsets)
	for i := 1; i < len(structuralOffsets); i++ {
		if structuralOffsets[i] == structuralOffsets[i-1] {
			return gposPairLookup{}, errors.New("goheadless: duplicate GPOS PairPos Coverage or ClassDef offset")
		}
	}

	// Parse the inline matrix first. Device offsets are relative to PairPos,
	// so their sibling boundaries must include all three side tables as well
	// as every other Device target in the matrix.
	if recordSize != 0 {
		result.classMatrix = make([]gposPairAdjustment, matrixCount)
	}
	deviceOffsets := make([]int, 0)
	position := 16
	for i := 0; recordSize != 0 && i < matrixCount; i++ {
		first, parseErr := parseOpenTypeValueRecord(data[position:position+size1], valueFormat1)
		if parseErr != nil {
			return gposPairLookup{}, parseErr
		}
		second, parseErr := parseOpenTypeValueRecord(data[position+size1:position+recordSize], valueFormat2)
		if parseErr != nil {
			return gposPairLookup{}, parseErr
		}
		for _, value := range []*gposPairAdjustment{&first, &second} {
			for _, rawOffset := range value.DeviceOffsets {
				if rawOffset != 0 {
					deviceOffsets = append(deviceOffsets, int(rawOffset))
				}
			}
		}
		first.SecondValueRecordPresent = valueFormat2 != 0
		copy(first.Devices[4:], second.Devices[:4])
		copy(first.DeviceOffsets[4:], second.DeviceOffsets[:4])
		first.SecondXPlacement = second.XPlacement
		first.SecondYPlacement = second.YPlacement
		first.SecondXAdvance = second.XAdvance
		first.SecondYAdvance = second.YAdvance
		result.classMatrix[i] = first
		position += recordSize
	}

	sort.Ints(deviceOffsets)
	uniqueDeviceOffsets := deviceOffsets[:0]
	for _, offset := range deviceOffsets {
		if offset < matrixEnd || offset > len(data)-6 {
			return gposPairLookup{}, errors.New("goheadless: GPOS PairPos Device offset overlaps class matrix or is out of bounds")
		}
		if len(uniqueDeviceOffsets) == 0 || uniqueDeviceOffsets[len(uniqueDeviceOffsets)-1] != offset {
			uniqueDeviceOffsets = append(uniqueDeviceOffsets, offset)
		}
	}
	deviceOffsets = uniqueDeviceOffsets
	allOffsets, hasOverlappingOffset := mergeSortedOpenTypeOffsets(structuralOffsets, deviceOffsets)
	if hasOverlappingOffset {
		return gposPairLookup{}, errors.New("goheadless: GPOS PairPos Device offset overlaps Coverage or ClassDef")
	}
	for i := 1; i < len(allOffsets); i++ {
		if allOffsets[i] == allOffsets[i-1] {
			return gposPairLookup{}, errors.New("goheadless: GPOS PairPos Device offset overlaps Coverage or ClassDef")
		}
	}
	// allOffsets is sorted once, including the structural and Device tables.
	tableData := func(offset int) []byte {
		return data[offset:contextualSiblingEnd(offset, allOffsets, len(data))]
	}

	coverage, err := parseOpenTypeCoverageAt(tableData(coverageOffset), 0, glyphCount)
	if err != nil {
		return gposPairLookup{}, err
	}
	result.coverage = make([]bool, int(glyphCount))
	for _, glyph := range coverage {
		result.coverage[glyph] = true
	}
	result.class1, err = parseOpenTypeClassDefinition(tableData(classDef1Offset), 0, glyphCount, class1Count)
	if err != nil {
		return gposPairLookup{}, err
	}
	result.class2, err = parseOpenTypeClassDefinition(tableData(classDef2Offset), 0, glyphCount, class2Count)
	if err != nil {
		return gposPairLookup{}, err
	}
	result.class1Count, result.class2Count = class1Count, class2Count

	// Device tables are immutable after parsing. Decode each distinct offset
	// once, even when many class-matrix cells or both ValueRecords share it.
	devices := make(map[uint16]*gposDeviceTable, len(deviceOffsets))
	for _, offset := range deviceOffsets {
		end := contextualSiblingEnd(offset, allOffsets, len(data))
		deviceSize, sizeErr := openTypeDeviceTableSize(data[offset:end])
		if sizeErr != nil {
			return gposPairLookup{}, sizeErr
		}
		if deviceSize > end-offset {
			return gposPairLookup{}, errors.New("goheadless: GPOS PairPos Device table crosses its next sibling")
		}
		device, parseErr := parseOpenTypeDeviceTable(data[offset : offset+deviceSize])
		if parseErr != nil {
			return gposPairLookup{}, parseErr
		}
		devices[uint16(offset)] = &device
	}
	for i := range result.classMatrix {
		value := &result.classMatrix[i]
		for field, rawOffset := range value.DeviceOffsets {
			if rawOffset != 0 {
				value.Devices[field] = devices[rawOffset]
			}
		}
	}
	return result, nil
}

// parseOpenTypeExtensionPositioningSubtable resolves a GPOS ExtensionPos
// wrapper for any non-extension lookup type (1 through 8).
func parseOpenTypeExtensionPositioningSubtable(extension []byte) ([]byte, error) {
	if len(extension) < 8 {
		return nil, errors.New("goheadless: GPOS ExtensionPos header out of bounds")
	}
	if binary.BigEndian.Uint16(extension[:2]) != 1 {
		return nil, errors.New("goheadless: unsupported GPOS ExtensionPos format")
	}
	extensionType := binary.BigEndian.Uint16(extension[2:4])
	if extensionType < 1 || extensionType > 8 {
		return nil, errors.New("goheadless: unsupported GPOS extension lookup type")
	}
	targetOffset := uint64(binary.BigEndian.Uint32(extension[4:8]))
	if targetOffset < 8 || targetOffset > uint64(len(extension))-2 {
		return nil, errors.New("goheadless: GPOS ExtensionPos target offset out of bounds")
	}
	return extension[int(targetOffset):], nil
}

// gposLookupRecord identifies a positioning lookup to execute at one input
// sequence position. Contextual lookup execution is intentionally separate
// from binary parsing so records can be validated before being dispatched.
type gposLookupRecord struct {
	SequenceIndex   uint16
	LookupListIndex uint16
}

type gposContextRule struct {
	Backtrack [][]uint16
	Input     [][]uint16
	Lookahead [][]uint16
	Records   []gposLookupRecord
	// sortedGlyphSets is set only by parsers that build candidate lists from
	// OpenType Coverage or ascending ClassDef expansion.
	sortedGlyphSets bool
}

// parseOpenTypeContextPositionFormat3 parses the coverage-based ContextPos
// format. Coverage offsets and PosLookupRecords are bounded independently;
// referenced lookup execution is performed by the shaping stage.
func parseOpenTypeContextPositionFormat3(data []byte, glyphCount, lookupCount uint16) ([]gposContextRule, error) {
	if len(data) < 6 || binary.BigEndian.Uint16(data[:2]) != 3 {
		return nil, errors.New("goheadless: unsupported or truncated GPOS ContextPos format 3")
	}
	inputCount := int(binary.BigEndian.Uint16(data[2:4]))
	recordCount := int(binary.BigEndian.Uint16(data[4:6]))
	if inputCount == 0 {
		return nil, errors.New("goheadless: GPOS ContextPos input glyph count is zero")
	}
	headerEnd := 6 + inputCount*2
	if headerEnd > len(data) || recordCount > (len(data)-headerEnd)/4 {
		return nil, errors.New("goheadless: truncated GPOS ContextPos coverage offsets or PosLookupRecords")
	}
	recordsEnd := headerEnd + recordCount*4
	offsets := make([]int, inputCount)
	for i := range offsets {
		offsets[i] = int(binary.BigEndian.Uint16(data[6+i*2:]))
		if offsets[i] < recordsEnd || offsets[i] > len(data)-4 {
			return nil, errors.New("goheadless: GPOS ContextPos Coverage offset out of bounds")
		}
	}
	coverages, err := parseOpenTypeContextCoverageSiblings(data, offsets, glyphCount)
	if err != nil {
		return nil, err
	}
	records, err := parseOpenTypePositionLookupRecords(data[headerEnd:headerEnd+recordCount*4], recordCount, inputCount, lookupCount)
	if err != nil {
		return nil, err
	}
	return []gposContextRule{{Input: coverages, Records: records, sortedGlyphSets: true}}, nil
}

// parseOpenTypeChainContextPositionFormat3 parses the coverage-based chained
// ContextPos format, preserving the specification's nearest-first backtrack
// sequence and the input/lookahead coverage order.
func parseOpenTypeChainContextPositionFormat3(data []byte, glyphCount, lookupCount uint16) ([]gposContextRule, error) {
	if len(data) < 8 || binary.BigEndian.Uint16(data[:2]) != 3 {
		return nil, errors.New("goheadless: unsupported or truncated GPOS ChainContextPos format 3")
	}

	// First validate the variable-length header and remember each offset
	// region. A second pass can then fill one exact-sized owned slice instead
	// of allocating three section slices and copying them into a fourth.
	position := 2
	backCount := int(binary.BigEndian.Uint16(data[position:]))
	position += 2
	backStart := position
	if backCount > (len(data)-position)/2 {
		return nil, errors.New("goheadless: truncated GPOS ChainContextPos backtrack coverage offsets")
	}
	position += backCount * 2
	if position > len(data)-2 {
		return nil, errors.New("goheadless: truncated GPOS ChainContextPos input count")
	}
	inputCount := int(binary.BigEndian.Uint16(data[position:]))
	position += 2
	if inputCount == 0 {
		return nil, errors.New("goheadless: GPOS ChainContextPos input glyph count is zero")
	}
	inputStart := position
	if inputCount > (len(data)-position)/2 {
		return nil, errors.New("goheadless: truncated GPOS ChainContextPos input coverage offsets")
	}
	position += inputCount * 2
	if position > len(data)-2 {
		return nil, errors.New("goheadless: truncated GPOS ChainContextPos lookahead count")
	}
	lookaheadCount := int(binary.BigEndian.Uint16(data[position:]))
	position += 2
	lookaheadStart := position
	if lookaheadCount > (len(data)-position)/2 {
		return nil, errors.New("goheadless: truncated GPOS ChainContextPos lookahead coverage offsets")
	}
	position += lookaheadCount * 2
	if position > len(data)-2 {
		return nil, errors.New("goheadless: truncated GPOS ChainContextPos PosLookupRecord count")
	}
	recordCount := int(binary.BigEndian.Uint16(data[position:]))
	position += 2
	if recordCount > (len(data)-position)/4 {
		return nil, errors.New("goheadless: truncated GPOS ChainContextPos PosLookupRecords")
	}

	allOffsets := make([]int, backCount+inputCount+lookaheadCount)
	readOffsets := func(dst []int, start int) {
		for i := range dst {
			dst[i] = int(binary.BigEndian.Uint16(data[start+i*2:]))
		}
	}
	readOffsets(allOffsets[:backCount], backStart)
	readOffsets(allOffsets[backCount:backCount+inputCount], inputStart)
	readOffsets(allOffsets[backCount+inputCount:], lookaheadStart)

	recordsEnd := position + recordCount*4
	for _, offset := range allOffsets {
		if offset < recordsEnd || offset > len(data)-4 {
			return nil, errors.New("goheadless: GPOS ChainContextPos Coverage offset out of bounds")
		}
	}
	coverages, err := parseOpenTypeContextCoverageSiblings(data, allOffsets, glyphCount)
	if err != nil {
		return nil, err
	}
	back := coverages[:backCount]
	input := coverages[backCount : backCount+inputCount]
	lookahead := coverages[backCount+inputCount:]
	records, err := parseOpenTypePositionLookupRecords(data[position:recordsEnd], recordCount, inputCount, lookupCount)
	if err != nil {
		return nil, err
	}
	return []gposContextRule{{Backtrack: back, Input: input, Lookahead: lookahead, Records: records, sortedGlyphSets: true}}, nil
}

func parseOpenTypeContextCoverageSiblings(data []byte, offsets []int, glyphCount uint16) ([][]uint16, error) {
	result := make([][]uint16, len(offsets))
	if len(offsets) == 0 {
		return result, nil
	}

	// Parser-produced offsets are commonly already monotonic. In that case
	// the input order is also the result order, so group directly from offsets
	// and avoid both the sorting index and its heap allocation for wide rules.
	monotonic := true
	for i := 1; i < len(offsets); i++ {
		if offsets[i-1] > offsets[i] {
			monotonic = false
			break
		}
	}
	if monotonic {
		for start := 0; start < len(offsets); {
			endIndex := start + 1
			offset := offsets[start]
			for endIndex < len(offsets) && offsets[endIndex] == offset {
				endIndex++
			}
			end := len(data)
			if endIndex < len(offsets) {
				end = offsets[endIndex]
			}
			if offset < 0 || offset > end-4 {
				return nil, errors.New("goheadless: GPOS contextual Coverage sibling bounds are invalid")
			}
			coverage, err := parseOpenTypeCoverage(data[offset:end], glyphCount)
			if err != nil {
				return nil, err
			}
			if len(coverage) == 0 {
				return nil, errors.New("goheadless: GPOS contextual Coverage is empty")
			}
			for index := start; index < endIndex; index++ {
				result[index] = coverage
			}
			start = endIndex
		}
		return result, nil
	}

	type indexedOffset struct {
		offset int
		index  int
	}
	// Arbitrary caller-provided order needs a sortable index so decoded
	// Coverage tables can still be bounded by the next physical sibling.
	var small [32]indexedOffset
	var ordered []indexedOffset
	if len(offsets) <= len(small) {
		ordered = small[:len(offsets)]
	} else {
		ordered = make([]indexedOffset, len(offsets))
	}
	for index, offset := range offsets {
		ordered[index] = indexedOffset{offset: offset, index: index}
	}
	slices.SortFunc(ordered, func(a, b indexedOffset) int {
		switch {
		case a.offset < b.offset:
			return -1
		case a.offset > b.offset:
			return 1
		default:
			return 0
		}
	})

	// Multiple contextual positions may legally reference the same Coverage
	// table. Decode each distinct offset once, then scatter its result directly
	// to the original positions without a distinct-offset slice or lookup map.
	for start := 0; start < len(ordered); {
		endIndex := start + 1
		offset := ordered[start].offset
		for endIndex < len(ordered) && ordered[endIndex].offset == offset {
			endIndex++
		}
		end := len(data)
		if endIndex < len(ordered) {
			end = ordered[endIndex].offset
		}
		if offset < 0 || offset > end-4 {
			return nil, errors.New("goheadless: GPOS contextual Coverage sibling bounds are invalid")
		}
		coverage, err := parseOpenTypeCoverage(data[offset:end], glyphCount)
		if err != nil {
			return nil, err
		}
		if len(coverage) == 0 {
			return nil, errors.New("goheadless: GPOS contextual Coverage is empty")
		}
		for index := start; index < endIndex; index++ {
			result[ordered[index].index] = coverage
		}
		start = endIndex
	}
	return result, nil
}

func parseOpenTypePositionLookupRecords(data []byte, count, inputCount int, lookupCount uint16) ([]gposLookupRecord, error) {
	if inputCount < 0 {
		return nil, errors.New("goheadless: invalid GPOS PosLookupRecord input count")
	}
	if count < 0 || count > int(^uint16(0)) || count > len(data)/4 || count*4 != len(data) {
		return nil, errors.New("goheadless: invalid GPOS PosLookupRecord array length")
	}
	result := make([]gposLookupRecord, count)
	for i := range result {
		sequence := binary.BigEndian.Uint16(data[i*4:])
		lookup := binary.BigEndian.Uint16(data[i*4+2:])
		if int(sequence) >= inputCount || lookup >= lookupCount {
			return nil, errors.New("goheadless: GPOS PosLookupRecord sequence or lookup index out of range")
		}
		result[i] = gposLookupRecord{SequenceIndex: sequence, LookupListIndex: lookup}
	}
	return result, nil
}

// parseOpenTypeContextPositionFormat1 parses glyph-based ContextPos rules.
// RuleSet and PosRule offsets are resolved against their bounded sibling
// regions; each rule's first glyph is supplied by the parent Coverage index.
func parseOpenTypeContextPositionFormat1(data []byte, glyphCount, lookupCount uint16) ([]gposContextRule, error) {
	if len(data) < 6 || binary.BigEndian.Uint16(data[:2]) != 1 {
		return nil, errors.New("goheadless: unsupported or truncated GPOS ContextPos format 1")
	}
	coverageOffset := int(binary.BigEndian.Uint16(data[2:4]))
	ruleSetCount := int(binary.BigEndian.Uint16(data[4:6]))
	headerEnd := 6 + ruleSetCount*2
	if headerEnd > len(data) || coverageOffset < headerEnd || coverageOffset > len(data)-4 {
		return nil, errors.New("goheadless: invalid GPOS ContextPos format 1 header or Coverage offset")
	}
	// Collect RuleSet and Coverage boundaries in one owned slice. The shared
	// sorter also rejects duplicate offsets, replacing the separate seen map.
	siblings := make([]int, 0, ruleSetCount+1)
	for i := 0; i < ruleSetCount; i++ {
		offset := int(binary.BigEndian.Uint16(data[6+i*2:]))
		if offset == 0 {
			continue
		}
		if offset < headerEnd || offset > len(data)-2 {
			return nil, errors.New("goheadless: GPOS ContextPos RuleSet offset out of bounds")
		}
		siblings = append(siblings, offset)
	}
	// Duplicate offsets among RuleSet siblings have a parser-specific
	// rejection contract. Check them before adding Coverage to the shared
	// boundary set so this error is not obscured by the generic sorter.
	sort.Ints(siblings)
	for i := 1; i < len(siblings); i++ {
		if siblings[i] == siblings[i-1] {
			return nil, errors.New("goheadless: duplicate GPOS ContextPos RuleSet offset")
		}
	}
	siblings = append(siblings, coverageOffset)
	var err error
	siblings, err = sortOpenTypeContextSiblingOffsetsOwned(siblings)
	if err != nil {
		return nil, err
	}
	coverageEnd := contextualSiblingEnd(coverageOffset, siblings, len(data))
	coverage, err := parseOpenTypeCoverage(data[coverageOffset:coverageEnd], glyphCount)
	if err != nil {
		return nil, err
	}
	if len(coverage) != ruleSetCount {
		return nil, errors.New("goheadless: GPOS ContextPos Coverage count does not match RuleSet count")
	}
	var rules []gposContextRule
	setBoundaries := siblings
	for i := 0; i < ruleSetCount; i++ {
		offset := int(binary.BigEndian.Uint16(data[6+i*2:]))
		if offset == 0 {
			continue
		}
		end := contextualSiblingEnd(offset, setBoundaries, len(data))
		if offset > end-2 {
			return nil, errors.New("goheadless: truncated GPOS ContextPos RuleSet")
		}
		count := int(binary.BigEndian.Uint16(data[offset:]))
		if count > (end-offset-2)/2 {
			return nil, errors.New("goheadless: truncated GPOS ContextPos PosRule offsets")
		}
		ruleOffsets := make([]int, count)
		for j := range ruleOffsets {
			ruleOffsets[j] = offset + int(binary.BigEndian.Uint16(data[offset+2+j*2:]))
			if ruleOffsets[j] < offset+2+count*2 || ruleOffsets[j] > end-4 {
				return nil, errors.New("goheadless: GPOS ContextPos PosRule offset out of bounds")
			}
		}
		ruleBoundaries, err := sortOpenTypeContextSiblingOffsetsOwned(ruleOffsets)
		if err != nil {
			return nil, err
		}
		for _, ruleOffset := range ruleOffsets {
			ruleEnd := contextualSiblingEnd(ruleOffset, ruleBoundaries, end)
			if ruleOffset > ruleEnd-4 {
				return nil, errors.New("goheadless: truncated GPOS ContextPos PosRule")
			}
			glyphs := int(binary.BigEndian.Uint16(data[ruleOffset:]))
			recordCount := int(binary.BigEndian.Uint16(data[ruleOffset+2:]))
			if glyphs == 0 {
				return nil, errors.New("goheadless: GPOS ContextPos PosRule has zero input glyphs")
			}
			inputEnd := ruleOffset + 4 + (glyphs-1)*2
			recordsEnd := inputEnd + recordCount*4
			if inputEnd > ruleEnd || recordsEnd > ruleEnd {
				return nil, errors.New("goheadless: truncated GPOS ContextPos PosRule glyphs or records")
			}
			input := make([][]uint16, glyphs)
			input[0] = []uint16{coverage[i]}
			for k := 1; k < glyphs; k++ {
				gid := binary.BigEndian.Uint16(data[ruleOffset+4+(k-1)*2:])
				if gid >= glyphCount {
					return nil, errors.New("goheadless: GPOS ContextPos input glyph out of range")
				}
				input[k] = []uint16{gid}
			}
			records, err := parseOpenTypePositionLookupRecords(data[inputEnd:recordsEnd], recordCount, glyphs, lookupCount)
			if err != nil {
				return nil, err
			}
			rules = append(rules, gposContextRule{Input: input, Records: records, sortedGlyphSets: true})
		}
	}
	return rules, nil
}

// mergeSortedOpenTypeOffsets combines two ascending, duplicate-free offset
// lists and reports whether an offset is present in both lists.
func mergeSortedOpenTypeOffsets(first, second []int) ([]int, bool) {
	merged := make([]int, 0, len(first)+len(second))
	i, j := 0, 0
	overlap := false
	for i < len(first) && j < len(second) {
		switch {
		case first[i] < second[j]:
			merged = append(merged, first[i])
			i++
		case first[i] > second[j]:
			merged = append(merged, second[j])
			j++
		default:
			merged = append(merged, first[i])
			overlap = true
			i++
			j++
		}
	}
	merged = append(merged, first[i:]...)
	merged = append(merged, second[j:]...)
	return merged, overlap
}

func sortedOpenTypeContextSiblingOffsets(offsets []int) ([]int, error) {
	// Preserve the helper's input-immutability contract for general callers.
	ordered := append([]int(nil), offsets...)
	return sortOpenTypeContextSiblingOffsetsOwned(ordered)
}

// sortOpenTypeContextSiblingOffsetsOwned sorts and validates a temporary
// offset slice whose ownership has been transferred by the parser.
func sortOpenTypeContextSiblingOffsetsOwned(offsets []int) ([]int, error) {
	sort.Ints(offsets)
	for i := 1; i < len(offsets); i++ {
		if offsets[i] == offsets[i-1] {
			return nil, errors.New("goheadless: duplicate GPOS contextual sibling offset")
		}
	}
	return offsets, nil
}

func validateOpenTypeContextSiblingOffsets(offsets []int) error {
	_, err := sortedOpenTypeContextSiblingOffsets(offsets)
	return err
}

// contextualSiblingEnd finds the next child-table boundary in a sorted
// sibling-offset slice. Callers sort each boundary set once before parsing
// siblings so repeated lookups remain logarithmic instead of rescanning it.
func contextualSiblingEnd(offset int, siblings []int, fallback int) int {
	index := sort.Search(len(siblings), func(i int) bool { return siblings[i] > offset })
	if index < len(siblings) && siblings[index] < fallback {
		return siblings[index]
	}
	return fallback
}

// parseOpenTypeContextPositionFormat2 parses class-based ContextPos rules.
// ClassDef values select the first-glyph PosClassSet; each PosClassRule then
// constrains subsequent input glyphs to their corresponding classes.
func parseOpenTypeContextPositionFormat2(data []byte, glyphCount, lookupCount uint16) ([]gposContextRule, error) {
	if len(data) < 8 || binary.BigEndian.Uint16(data[:2]) != 2 {
		return nil, errors.New("goheadless: unsupported or truncated GPOS ContextPos format 2")
	}
	coverageOffset := int(binary.BigEndian.Uint16(data[2:4]))
	classDefOffset := int(binary.BigEndian.Uint16(data[4:6]))
	classSetCount := int(binary.BigEndian.Uint16(data[6:8]))
	headerEnd := 8 + classSetCount*2
	if headerEnd > len(data) || coverageOffset < headerEnd || coverageOffset > len(data)-4 ||
		classDefOffset < headerEnd || classDefOffset > len(data)-4 || coverageOffset == classDefOffset {
		return nil, errors.New("goheadless: invalid GPOS ContextPos format 2 header or child offset")
	}
	// Collect ClassSet and child-table boundaries directly into one slice.
	// This avoids allocating a second copy solely to append the two fixed child
	// offsets before sorting and duplicate-boundary validation.
	siblings := make([]int, 0, classSetCount+2)
	for i := 0; i < classSetCount; i++ {
		offset := int(binary.BigEndian.Uint16(data[8+i*2:]))
		if offset == 0 {
			continue
		}
		if offset < headerEnd || offset > len(data)-2 {
			return nil, errors.New("goheadless: GPOS ContextPos PosClassSet offset out of bounds")
		}
		siblings = append(siblings, offset)
	}
	siblings = append(siblings, coverageOffset, classDefOffset)
	var err error
	siblings, err = sortOpenTypeContextSiblingOffsetsOwned(siblings)
	if err != nil {
		return nil, err
	}
	coverageEnd := contextualSiblingEnd(coverageOffset, siblings, len(data))
	coverage, err := parseOpenTypeCoverage(data[coverageOffset:coverageEnd], glyphCount)
	if err != nil {
		return nil, err
	}
	if len(coverage) == 0 {
		return nil, errors.New("goheadless: GPOS ContextPos format 2 Coverage is empty")
	}
	classDefEnd := contextualSiblingEnd(classDefOffset, siblings, len(data))
	classes, err := parseOpenTypeContextClassDefinition(data[classDefOffset:classDefEnd], glyphCount, uint16(classSetCount))
	if err != nil {
		return nil, err
	}
	classGlyphs := expandOpenTypeClassGlyphs(classes)
	coverageByClass := make([][]uint16, classSetCount)
	for _, glyph := range coverage {
		classID := classes[glyph]
		if int(classID) >= classSetCount {
			return nil, errors.New("goheadless: GPOS ContextPos Coverage glyph class exceeds PosClassSet count")
		}
		coverageByClass[classID] = append(coverageByClass[classID], glyph)
	}

	var rules []gposContextRule
	for classID := 0; classID < classSetCount; classID++ {
		offset := int(binary.BigEndian.Uint16(data[8+classID*2:]))
		if offset == 0 {
			continue
		}
		end := contextualSiblingEnd(offset, siblings, len(data))
		if offset > end-2 {
			return nil, errors.New("goheadless: truncated GPOS ContextPos PosClassSet")
		}
		ruleCount := int(binary.BigEndian.Uint16(data[offset:]))
		if ruleCount > (end-offset-2)/2 {
			return nil, errors.New("goheadless: truncated GPOS ContextPos PosClassRule offsets")
		}
		ruleOffsets := make([]int, ruleCount)
		for i := range ruleOffsets {
			ruleOffsets[i] = offset + int(binary.BigEndian.Uint16(data[offset+2+i*2:]))
			if ruleOffsets[i] < offset+2+ruleCount*2 || ruleOffsets[i] > end-4 {
				return nil, errors.New("goheadless: GPOS ContextPos PosClassRule offset out of bounds")
			}
		}
		ruleBoundaries, err := sortOpenTypeContextSiblingOffsetsOwned(ruleOffsets)
		if err != nil {
			return nil, err
		}
		for _, ruleOffset := range ruleOffsets {
			ruleEnd := contextualSiblingEnd(ruleOffset, ruleBoundaries, end)
			if ruleOffset > ruleEnd-4 {
				return nil, errors.New("goheadless: truncated GPOS ContextPos PosClassRule")
			}
			glyphCountInRule := int(binary.BigEndian.Uint16(data[ruleOffset:]))
			recordCount := int(binary.BigEndian.Uint16(data[ruleOffset+2:]))
			if glyphCountInRule == 0 {
				return nil, errors.New("goheadless: GPOS ContextPos PosClassRule has zero input glyphs")
			}
			inputEnd := ruleOffset + 4 + (glyphCountInRule-1)*2
			recordsEnd := inputEnd + recordCount*4
			if inputEnd > ruleEnd || recordsEnd > ruleEnd {
				return nil, errors.New("goheadless: truncated GPOS ContextPos PosClassRule classes or records")
			}
			input := make([][]uint16, glyphCountInRule)
			input[0] = coverageByClass[classID]
			for i := 1; i < glyphCountInRule; i++ {
				inputClass := binary.BigEndian.Uint16(data[ruleOffset+4+(i-1)*2:])
				if int(inputClass) >= classSetCount {
					return nil, errors.New("goheadless: GPOS ContextPos input class out of range")
				}
				input[i] = classGlyphs[inputClass]
			}
			records, err := parseOpenTypePositionLookupRecords(data[inputEnd:recordsEnd], recordCount, glyphCountInRule, lookupCount)
			if err != nil {
				return nil, err
			}
			rules = append(rules, gposContextRule{Input: input, Records: records, sortedGlyphSets: true})
		}
	}
	return rules, nil
}

// expandOpenTypeClassGlyphs groups glyph IDs by class in ascending glyph order.
// A counting pass gives each class an exact-sized backing slice and avoids the
// repeated growth allocations caused by append-based expansion.
func expandOpenTypeClassGlyphs(classes []uint16) map[uint16][]uint16 {
	counts := make(map[uint16]int)
	for _, classID := range classes {
		counts[classID]++
	}
	result := make(map[uint16][]uint16, len(counts))
	for classID, count := range counts {
		// Reserve the exact final capacity while keeping length zero. The
		// second pass can then append in glyph order without reallocating and
		// without maintaining a separate per-class write-index map.
		result[classID] = make([]uint16, 0, count)
	}
	for glyph, classID := range classes {
		result[classID] = append(result[classID], uint16(glyph))
	}
	return result
}

// parseOpenTypeContextClassDefinition expands a bounded ClassDef table into a
// glyph-indexed class array. Unspecified glyphs belong to class zero.
func parseOpenTypeContextClassDefinition(data []byte, glyphCount, classCount uint16) ([]uint16, error) {
	if len(data) < 4 {
		return nil, errors.New("goheadless: truncated GPOS ContextPos ClassDef")
	}
	// Allocate only after validating the format-specific header and extent.
	// A malformed short table must not allocate a glyph-count-sized array.
	var classes []uint16
	switch format := binary.BigEndian.Uint16(data[:2]); format {
	case 1:
		if len(data) < 6 {
			return nil, errors.New("goheadless: truncated GPOS ContextPos ClassDef format 1")
		}
		start := int(binary.BigEndian.Uint16(data[2:4]))
		count := int(binary.BigEndian.Uint16(data[4:6]))
		if start > int(glyphCount) || count > int(glyphCount)-start || count > (len(data)-6)/2 {
			return nil, errors.New("goheadless: invalid GPOS ContextPos ClassDef format 1 range")
		}
		for i := 0; i < count; i++ {
			classID := binary.BigEndian.Uint16(data[6+i*2:])
			if classCount != 0 && int(classID) >= int(classCount) {
				return nil, errors.New("goheadless: GPOS ContextPos ClassDef class out of range")
			}
		}
		classes = make([]uint16, int(glyphCount))
		for i := 0; i < count; i++ {
			classes[start+i] = binary.BigEndian.Uint16(data[6+i*2:])
		}
	case 2:
		rangeCount := int(binary.BigEndian.Uint16(data[2:4]))
		if rangeCount > (len(data)-4)/6 {
			return nil, errors.New("goheadless: truncated GPOS ContextPos ClassDef ranges")
		}
		previousEnd := -1
		for i := 0; i < rangeCount; i++ {
			record := data[4+i*6:]
			start := int(binary.BigEndian.Uint16(record))
			end := int(binary.BigEndian.Uint16(record[2:]))
			classID := binary.BigEndian.Uint16(record[4:])
			if start > end || start <= previousEnd || end >= int(glyphCount) || classCount != 0 && int(classID) >= int(classCount) {
				return nil, errors.New("goheadless: invalid GPOS ContextPos ClassDef range or class")
			}
			previousEnd = end
		}
		// Expand only after every range and class has been validated.
		classes = make([]uint16, int(glyphCount))
		for i := 0; i < rangeCount; i++ {
			record := data[4+i*6:]
			start := int(binary.BigEndian.Uint16(record))
			end := int(binary.BigEndian.Uint16(record[2:]))
			classID := binary.BigEndian.Uint16(record[4:])
			for glyph := start; glyph <= end; glyph++ {
				classes[glyph] = classID
			}
		}
	default:
		return nil, errors.New("goheadless: unsupported GPOS ContextPos ClassDef format")
	}
	return classes, nil
}

// parseOpenTypeChainContextPositionFormat1 parses glyph-based chained
// ContextPos rules. Backtrack glyphs are stored nearest-first, followed by
// input glyphs (excluding the first glyph supplied by Coverage), lookahead
// glyphs, and ordered PosLookupRecords.
func parseOpenTypeChainContextPositionFormat1(data []byte, glyphCount, lookupCount uint16) ([]gposContextRule, error) {
	if len(data) < 6 || binary.BigEndian.Uint16(data[:2]) != 1 {
		return nil, errors.New("goheadless: unsupported or truncated GPOS ChainContextPos format 1")
	}
	coverageOffset := int(binary.BigEndian.Uint16(data[2:4]))
	ruleSetCount := int(binary.BigEndian.Uint16(data[4:6]))
	headerEnd := 6 + ruleSetCount*2
	if headerEnd > len(data) || coverageOffset < headerEnd || coverageOffset > len(data)-4 {
		return nil, errors.New("goheadless: invalid GPOS ChainContextPos format 1 header or Coverage offset")
	}
	// Collect RuleSet and Coverage boundaries in one owned slice. The shared
	// sorter also rejects duplicate offsets, replacing the separate seen map.
	siblings := make([]int, 0, ruleSetCount+1)
	for i := 0; i < ruleSetCount; i++ {
		offset := int(binary.BigEndian.Uint16(data[6+i*2:]))
		if offset == 0 {
			continue
		}
		if offset < headerEnd || offset > len(data)-2 {
			return nil, errors.New("goheadless: GPOS ChainContextPos ChainPosRuleSet offset out of bounds")
		}
		siblings = append(siblings, offset)
	}
	// Duplicate offsets among RuleSet siblings have a parser-specific
	// rejection contract. Check them before adding Coverage to the shared
	// boundary set so this error is not obscured by the generic sorter.
	sort.Ints(siblings)
	for i := 1; i < len(siblings); i++ {
		if siblings[i] == siblings[i-1] {
			return nil, errors.New("goheadless: duplicate GPOS ChainContextPos ChainPosRuleSet offset")
		}
	}
	siblings = append(siblings, coverageOffset)
	var err error
	siblings, err = sortOpenTypeContextSiblingOffsetsOwned(siblings)
	if err != nil {
		return nil, err
	}
	coverageEnd := contextualSiblingEnd(coverageOffset, siblings, len(data))
	coverage, err := parseOpenTypeCoverage(data[coverageOffset:coverageEnd], glyphCount)
	if err != nil {
		return nil, err
	}
	if len(coverage) != ruleSetCount {
		return nil, errors.New("goheadless: GPOS ChainContextPos Coverage count does not match ChainPosRuleSet count")
	}

	var rules []gposContextRule
	for setIndex := 0; setIndex < ruleSetCount; setIndex++ {
		setOffset := int(binary.BigEndian.Uint16(data[6+setIndex*2:]))
		if setOffset == 0 {
			continue
		}
		setEnd := contextualSiblingEnd(setOffset, siblings, len(data))
		if setOffset > setEnd-2 {
			return nil, errors.New("goheadless: truncated GPOS ChainContextPos ChainPosRuleSet")
		}
		ruleCount := int(binary.BigEndian.Uint16(data[setOffset:]))
		if ruleCount > (setEnd-setOffset-2)/2 {
			return nil, errors.New("goheadless: truncated GPOS ChainContextPos ChainPosRule offsets")
		}
		ruleOffsets := make([]int, ruleCount)
		for i := range ruleOffsets {
			ruleOffsets[i] = setOffset + int(binary.BigEndian.Uint16(data[setOffset+2+i*2:]))
			if ruleOffsets[i] < setOffset+2+ruleCount*2 || ruleOffsets[i] > setEnd-2 {
				return nil, errors.New("goheadless: GPOS ChainContextPos ChainPosRule offset out of bounds")
			}
		}
		ruleBoundaries, err := sortOpenTypeContextSiblingOffsetsOwned(ruleOffsets)
		if err != nil {
			return nil, err
		}
		for _, ruleOffset := range ruleOffsets {
			ruleEnd := contextualSiblingEnd(ruleOffset, ruleBoundaries, setEnd)
			position := ruleOffset
			readGlyphs := func(label string) ([]uint16, error) {
				if position > ruleEnd-2 {
					return nil, fmt.Errorf("goheadless: truncated GPOS ChainContextPos %s count", label)
				}
				count := int(binary.BigEndian.Uint16(data[position:]))
				position += 2
				if count > (ruleEnd-position)/2 {
					return nil, fmt.Errorf("goheadless: truncated GPOS ChainContextPos %s glyph array (position=%d count=%d ruleEnd=%d)", label, position, count, ruleEnd)
				}
				glyphs := make([]uint16, count)
				for i := range glyphs {
					glyphs[i] = binary.BigEndian.Uint16(data[position+i*2:])
					if glyphs[i] >= glyphCount {
						return nil, fmt.Errorf("goheadless: GPOS ChainContextPos %s glyph out of range", label)
					}
				}
				position += count * 2
				return glyphs, nil
			}
			backtrack, err := readGlyphs("backtrack")
			if err != nil {
				return nil, err
			}
			inputTail, err := readGlyphs("input")
			if err != nil {
				return nil, err
			}
			lookahead, err := readGlyphs("lookahead")
			if err != nil {
				return nil, err
			}
			if position > ruleEnd-2 {
				return nil, errors.New("goheadless: truncated GPOS ChainContextPos PosCount")
			}
			recordCount := int(binary.BigEndian.Uint16(data[position:]))
			position += 2
			if recordCount > (ruleEnd-position)/4 || position+recordCount*4 != ruleEnd {
				return nil, fmt.Errorf("goheadless: invalid GPOS ChainContextPos PosLookupRecords bounds (position=%d count=%d ruleEnd=%d)", position, recordCount, ruleEnd)
			}
			input := make([][]uint16, 1, len(inputTail)+1)
			input[0] = []uint16{coverage[setIndex]}
			for _, glyph := range inputTail {
				input = append(input, []uint16{glyph})
			}
			back := make([][]uint16, len(backtrack))
			for i, glyph := range backtrack {
				back[i] = []uint16{glyph}
			}
			look := make([][]uint16, len(lookahead))
			for i, glyph := range lookahead {
				look[i] = []uint16{glyph}
			}
			records, err := parseOpenTypePositionLookupRecords(data[position:position+recordCount*4], recordCount, len(input), lookupCount)
			if err != nil {
				return nil, err
			}
			rules = append(rules, gposContextRule{Backtrack: back, Input: input, Lookahead: look, Records: records, sortedGlyphSets: true})
		}
	}
	return rules, nil
}

// parseOpenTypeChainContextPositionFormat2 parses class-based chained
// ContextPos rules and expands ClassDef membership into the shared rule form.
func parseOpenTypeChainContextPositionFormat2(data []byte, glyphCount, lookupCount uint16) ([]gposContextRule, error) {
	if len(data) < 12 || binary.BigEndian.Uint16(data[:2]) != 2 {
		return nil, errors.New("goheadless: unsupported or truncated GPOS ChainContextPos format 2")
	}
	coverageOffset := int(binary.BigEndian.Uint16(data[2:4]))
	backClassOffset := int(binary.BigEndian.Uint16(data[4:6]))
	inputClassOffset := int(binary.BigEndian.Uint16(data[6:8]))
	lookClassOffset := int(binary.BigEndian.Uint16(data[8:10]))
	classSetCount := int(binary.BigEndian.Uint16(data[10:12]))
	headerEnd := 12 + classSetCount*2
	childOffsets := [4]int{coverageOffset, backClassOffset, inputClassOffset, lookClassOffset}
	if headerEnd > len(data) {
		return nil, errors.New("goheadless: truncated GPOS ChainContextPos format 2 class-set offsets")
	}
	for _, offset := range childOffsets {
		if offset < headerEnd || offset > len(data)-4 {
			return nil, errors.New("goheadless: GPOS ChainContextPos format 2 child offset out of bounds")
		}
	}
	// Build the complete sibling boundary list in one backing allocation;
	// the previous setOffsets-plus-copy sequence allocated the same list twice.
	siblings := make([]int, 0, classSetCount+len(childOffsets))
	for i := 0; i < classSetCount; i++ {
		offset := int(binary.BigEndian.Uint16(data[12+i*2:]))
		if offset == 0 {
			continue
		}
		if offset < headerEnd || offset > len(data)-2 {
			return nil, errors.New("goheadless: GPOS ChainContextPos ChainPosClassSet offset out of bounds")
		}
		siblings = append(siblings, offset)
	}
	siblings = append(siblings, childOffsets[:]...)
	var err error
	siblings, err = sortOpenTypeContextSiblingOffsetsOwned(siblings)
	if err != nil {
		return nil, err
	}
	readClassDef := func(offset int) ([]uint16, error) {
		end := contextualSiblingEnd(offset, siblings, len(data))
		return parseOpenTypeContextClassDefinition(data[offset:end], glyphCount, 0xffff)
	}
	coverageEnd := contextualSiblingEnd(coverageOffset, siblings, len(data))
	coverage, err := parseOpenTypeCoverage(data[coverageOffset:coverageEnd], glyphCount)
	if err != nil {
		return nil, err
	}
	if len(coverage) == 0 {
		return nil, errors.New("goheadless: GPOS ChainContextPos format 2 Coverage is empty")
	}
	backClasses, err := readClassDef(backClassOffset)
	if err != nil {
		return nil, err
	}
	inputClasses, err := readClassDef(inputClassOffset)
	if err != nil {
		return nil, err
	}
	lookClasses, err := readClassDef(lookClassOffset)
	if err != nil {
		return nil, err
	}
	backGlyphs, inputGlyphs, lookGlyphs := expandOpenTypeClassGlyphs(backClasses), expandOpenTypeClassGlyphs(inputClasses), expandOpenTypeClassGlyphs(lookClasses)
	coverageByClass := make(map[uint16][]uint16)
	for _, glyph := range coverage {
		classID := inputClasses[glyph]
		if int(classID) >= classSetCount {
			return nil, errors.New("goheadless: GPOS ChainContextPos Coverage input class exceeds ChainPosClassSet count")
		}
		coverageByClass[classID] = append(coverageByClass[classID], glyph)
	}
	var rules []gposContextRule
	for classID := 0; classID < classSetCount; classID++ {
		setOffset := int(binary.BigEndian.Uint16(data[12+classID*2:]))
		if setOffset == 0 {
			continue
		}
		setEnd := contextualSiblingEnd(setOffset, siblings, len(data))
		if setOffset > setEnd-2 {
			return nil, errors.New("goheadless: truncated GPOS ChainContextPos ChainPosClassSet")
		}
		ruleCount := int(binary.BigEndian.Uint16(data[setOffset:]))
		if ruleCount > (setEnd-setOffset-2)/2 {
			return nil, errors.New("goheadless: truncated GPOS ChainContextPos ChainPosClassRule offsets")
		}
		ruleOffsets := make([]int, ruleCount)
		for i := range ruleOffsets {
			ruleOffsets[i] = setOffset + int(binary.BigEndian.Uint16(data[setOffset+2+i*2:]))
			if ruleOffsets[i] < setOffset+2+ruleCount*2 || ruleOffsets[i] > setEnd-2 {
				return nil, errors.New("goheadless: GPOS ChainContextPos ChainPosClassRule offset out of bounds")
			}
		}
		ruleBoundaries, err := sortOpenTypeContextSiblingOffsetsOwned(ruleOffsets)
		if err != nil {
			return nil, err
		}
		for _, ruleOffset := range ruleOffsets {
			ruleEnd := contextualSiblingEnd(ruleOffset, ruleBoundaries, setEnd)
			position := ruleOffset
			readClasses := func(label string) ([]uint16, error) {
				if position > ruleEnd-2 {
					return nil, fmt.Errorf("goheadless: truncated GPOS ChainContextPos %s class count", label)
				}
				count := int(binary.BigEndian.Uint16(data[position:]))
				position += 2
				if count > (ruleEnd-position)/2 {
					return nil, fmt.Errorf("goheadless: truncated GPOS ChainContextPos %s classes", label)
				}
				values := make([]uint16, count)
				for i := range values {
					values[i] = binary.BigEndian.Uint16(data[position+i*2:])
				}
				position += count * 2
				return values, nil
			}
			back, err := readClasses("backtrack")
			if err != nil {
				return nil, err
			}
			inputTail, err := readClasses("input")
			if err != nil {
				return nil, err
			}
			look, err := readClasses("lookahead")
			if err != nil {
				return nil, err
			}
			if position > ruleEnd-2 {
				return nil, errors.New("goheadless: truncated GPOS ChainContextPos PosCount")
			}
			recordCount := int(binary.BigEndian.Uint16(data[position:]))
			position += 2
			if recordCount > (ruleEnd-position)/4 || position+recordCount*4 != ruleEnd {
				return nil, errors.New("goheadless: invalid GPOS ChainContextPos PosLookupRecords bounds")
			}
			input := [][]uint16{coverageByClass[uint16(classID)]}
			for _, c := range inputTail {
				input = append(input, inputGlyphs[c])
			}
			backtrack := make([][]uint16, len(back))
			for i, c := range back {
				backtrack[i] = backGlyphs[c]
			}
			lookahead := make([][]uint16, len(look))
			for i, c := range look {
				lookahead[i] = lookGlyphs[c]
			}
			records, err := parseOpenTypePositionLookupRecords(data[position:position+recordCount*4], recordCount, len(input), lookupCount)
			if err != nil {
				return nil, err
			}
			rules = append(rules, gposContextRule{Backtrack: backtrack, Input: input, Lookahead: lookahead, Records: records, sortedGlyphSets: true})
		}
	}
	return rules, nil
}

// matchOpenTypeContextRule checks one contextual rule against glyph-bearing
// shaped clusters. Backtrack entries are matched nearest-first; non-glyph
// clusters are skipped without changing the glyph sequence.
func matchOpenTypeContextRule(clusters []ShapedCluster, position int, rule gposContextRule) ([]int, bool) {
	return matchOpenTypeContextRuleWithLookup(clusters, position, rule, nil)
}

// matchOpenTypeContextRuleWithLookup matches the input, backtrack, and
// lookahead sequences in the glyph stream visible to this lookup. Glyphs
// excluded by LookupFlag are skipped, while returned indices continue to
// reference the original cluster slice for PosLookupRecord execution.
func nextVisibleOpenTypeContextGlyph(clusters []ShapedCluster, from, step int, lookup *gposPairLookup) (int, bool) {
	for index := from; index >= 0 && index < len(clusters); index += step {
		cluster := clusters[index]
		if !cluster.HasGlyph {
			continue
		}
		if lookup != nil && gposLookupIgnoresGlyph(*lookup, cluster.GlyphID) {
			continue
		}
		return index, true
	}
	return 0, false
}

func matchOpenTypeContextRuleWithLookup(clusters []ShapedCluster, position int, rule gposContextRule, lookup *gposPairLookup) ([]int, bool) {
	indices, _, matched := matchOpenTypeContextRuleWithLookupMode(clusters, position, rule, lookup, true)
	return indices, matched
}

// matchOpenTypeContextRuleWithLookupMode validates a complete contextual
// candidate and optionally materializes Input indices for PosLookupRecords.
// Callers that only need the consumed endpoint can avoid that allocation.
func openTypeContextGlyphSetContains(allowed []uint16, glyph uint16, sorted bool) bool {
	// Keep tiny Coverage sets on a linear scan and use binary search for larger sorted sets.
	if sorted && len(allowed) > 4 {
		low, high := 0, len(allowed)
		for low < high {
			mid := low + (high-low)/2
			if allowed[mid] < glyph {
				low = mid + 1
			} else {
				high = mid
			}
		}
		return low < len(allowed) && allowed[low] == glyph
	}
	for _, candidate := range allowed {
		if candidate == glyph {
			return true
		}
	}
	return false
}

func matchOpenTypeContextRuleWithLookupMode(clusters []ShapedCluster, position int, rule gposContextRule, lookup *gposPairLookup, collectInputIndices bool) ([]int, int, bool) {
	if position < 0 || position >= len(clusters) || !clusters[position].HasGlyph || len(rule.Input) == 0 {
		return nil, position, false
	}
	// Validate the complete context before allocating the Input index slice.
	if !openTypeContextGlyphSetContains(rule.Input[0], clusters[position].GlyphID, rule.sortedGlyphSets) {
		return nil, position, false
	}

	inputCursor := position
	for i := 1; i < len(rule.Input); i++ {
		clusterIndex, ok := nextVisibleOpenTypeContextGlyph(clusters, inputCursor+1, 1, lookup)
		if !ok || !openTypeContextGlyphSetContains(rule.Input[i], clusters[clusterIndex].GlyphID, rule.sortedGlyphSets) {
			return nil, position, false
		}
		inputCursor = clusterIndex
	}

	backtrackCursor := position
	for _, allowed := range rule.Backtrack {
		clusterIndex, ok := nextVisibleOpenTypeContextGlyph(clusters, backtrackCursor-1, -1, lookup)
		if !ok || !openTypeContextGlyphSetContains(allowed, clusters[clusterIndex].GlyphID, rule.sortedGlyphSets) {
			return nil, position, false
		}
		backtrackCursor = clusterIndex
	}

	lookaheadCursor := inputCursor
	for _, allowed := range rule.Lookahead {
		clusterIndex, ok := nextVisibleOpenTypeContextGlyph(clusters, lookaheadCursor+1, 1, lookup)
		if !ok || !openTypeContextGlyphSetContains(allowed, clusters[clusterIndex].GlyphID, rule.sortedGlyphSets) {
			return nil, position, false
		}
		lookaheadCursor = clusterIndex
	}

	if !collectInputIndices {
		return nil, inputCursor, true
	}

	// Only successful callers that execute PosLookupRecords need this slice.
	inputIndices := make([]int, len(rule.Input))
	inputIndices[0] = position
	inputCursor = position
	for i := 1; i < len(rule.Input); i++ {
		clusterIndex, ok := nextVisibleOpenTypeContextGlyph(clusters, inputCursor+1, 1, lookup)
		if !ok {
			return nil, position, false
		}
		inputIndices[i] = clusterIndex
		inputCursor = clusterIndex
	}
	return inputIndices, inputCursor, true
}

type gposDeviceAdjustment struct {
	Delta     float64
	Variation bool
}

type gposDeviceContext struct {
	Font        *FontContainer
	PPEM        uint16
	Store       *itemVariationStore
	Coordinates []float64
	// VariationCoordinates are user-space fvar coordinates used to resolve
	// Anchor format 2 points against the varied glyph outline.
	VariationCoordinates map[string]float64
	variationCache       *gposVariationDeviceCache
	// cursiveMatchState tracks pairs already consumed by contextual
	// PosLookupRecords that share this child Lookup execution context.
	cursiveMatchState map[uint64]bool
}

// gposGlyphOutlinePoint resolves a point from either the static or varied
// glyph outline. Anchor format 2 point indices address the current instance's
// outline, so gvar deltas must be applied before the point is selected.
func gposGlyphOutlinePoint(font *FontContainer, glyph, pointIndex uint16, coordinates map[string]float64) (GlyphPoint, error) {
	if font == nil {
		return GlyphPoint{}, errors.New("goheadless: GPOS Anchor format 2 requires a font outline context")
	}
	// A variable font may have gvar deltas active at its default instance,
	// even when the caller supplied no explicit axis overrides.
	if _, variable := font.Table("fvar"); !variable {
		return font.GlyphOutlinePoint(glyph, pointIndex)
	}
	outline, err := font.GlyphOutlineAtVariation(glyph, coordinates)
	if err != nil {
		return GlyphPoint{}, err
	}
	index := int(pointIndex)
	for _, contour := range outline.Contours {
		if index < len(contour) {
			return contour[index], nil
		}
		index -= len(contour)
	}
	return GlyphPoint{}, fmt.Errorf("goheadless: glyph %d outline point index %d out of range", glyph, pointIndex)
}

// effectiveGPOSAnchorPosition applies Anchor format 3 Device and VariationIndex
// deltas after scaling the base design-unit coordinates.
func effectiveGPOSAnchorPosition(anchor *gposMarkBaseAnchor, context *gposDeviceContext, scale float64) (float64, float64, error) {
	if anchor == nil {
		return 0, 0, nil
	}
	if anchor.AnchorFormat == 2 {
		return 0, 0, errors.New("goheadless: GPOS Anchor format 2 requires glyph outline point resolution")
	}
	return effectiveGPOSAnchorCoordinates(anchor, float64(anchor.X), float64(anchor.Y), context, scale)
}

// effectiveGPOSAnchorPositionForGlyph resolves an Anchor format 2 point against
// the expanded outline of the glyph that owns this anchor.
func effectiveGPOSAnchorPositionForGlyph(anchor *gposMarkBaseAnchor, context *gposDeviceContext, scale float64, glyph uint16) (float64, float64, error) {
	if anchor == nil {
		return 0, 0, nil
	}
	if anchor.AnchorFormat != 2 {
		return effectiveGPOSAnchorPosition(anchor, context, scale)
	}
	if context == nil || context.Font == nil {
		return 0, 0, errors.New("goheadless: GPOS Anchor format 2 requires a font outline context")
	}
	point, err := gposGlyphOutlinePoint(context.Font, glyph, anchor.PointIndex, context.VariationCoordinates)
	if err != nil {
		return 0, 0, err
	}
	return effectiveGPOSAnchorCoordinates(anchor, float64(point.X), float64(point.Y), context, scale)
}

// gposLookupDeviceContext gives one attachment/cursive Lookup a private
// VariationIndex cache while preserving all immutable font/device inputs.
func gposLookupDeviceContext(context *gposDeviceContext) *gposDeviceContext {
	if context == nil {
		return nil
	}
	lookupContext := *context
	// A Lookup's normalized coordinates are part of its execution identity.
	// Copy the slice as well as the context struct so later caller mutations
	// cannot silently change an in-flight Lookup's VariationIndex results.
	lookupContext.Coordinates = append([]float64(nil), context.Coordinates...)
	lookupContext.VariationCoordinates = make(map[string]float64, len(context.VariationCoordinates))
	for tag, value := range context.VariationCoordinates {
		lookupContext.VariationCoordinates[tag] = value
	}
	// Allocate a private, initially unbound cache for this Lookup. The
	// cache binds to the copied coordinates only after a VariationIndex
	// evaluation succeeds, so failed positioning transactions leave it empty.
	lookupContext.variationCache = &gposVariationDeviceCache{}
	// Match state is Lookup-scoped just like the VariationIndex cache, but
	// must not inherit a parent's or a previous execution's consumed pairs.
	lookupContext.cursiveMatchState = nil
	return &lookupContext
}

// effectiveGPOSAnchorAxis resolves only the requested anchor coordinate.
// CursivePos uses separate RTL cross-stream and horizontal passes, so resolving
// the unused axis in either pass can introduce an irrelevant overflow or
// VariationIndex failure before the coordinate is actually consumed.
func effectiveGPOSAnchorAxis(designValue float64, device *gposDeviceTable, context *gposDeviceContext, scale float64) (float64, error) {
	if math.IsNaN(scale) || math.IsInf(scale, 0) {
		return 0, errors.New("goheadless: GPOS Anchor scale must be finite")
	}
	if designValue != 0 && math.Abs(scale) > math.MaxFloat64/math.Abs(designValue) {
		return 0, errors.New("goheadless: GPOS Anchor scaling overflow")
	}
	value := designValue * scale
	if context == nil {
		if device != nil {
			return 0, errors.New("goheadless: GPOS Anchor Device requires a positioning device context")
		}
		if math.IsNaN(value) || math.IsInf(value, 0) {
			return 0, errors.New("goheadless: GPOS Anchor produced a non-finite position")
		}
		return value, nil
	}
	var localCache gposVariationDeviceCache
	cache := context.variationCache
	if cache == nil {
		cache = &localCache
	}
	cacheSnapshot := *cache
	adjustment, err := cache.evaluate(device, context)
	if err != nil {
		*cache = cacheSnapshot
		return 0, err
	}
	if adjustment.Variation {
		value += adjustment.Delta * scale
	} else {
		value += adjustment.Delta
	}
	if math.IsNaN(value) || math.IsInf(value, 0) {
		*cache = cacheSnapshot
		return 0, errors.New("goheadless: GPOS Anchor produced a non-finite position")
	}
	return value, nil
}

func effectiveGPOSAnchorXPositionForGlyph(anchor *gposMarkBaseAnchor, context *gposDeviceContext, scale float64, glyph uint16) (float64, error) {
	if anchor == nil {
		return 0, nil
	}
	designX := float64(anchor.X)
	if anchor.AnchorFormat == 2 {
		if context == nil || context.Font == nil {
			return 0, errors.New("goheadless: GPOS Anchor format 2 requires a font outline context")
		}
		point, err := gposGlyphOutlinePoint(context.Font, glyph, anchor.PointIndex, context.VariationCoordinates)
		if err != nil {
			return 0, err
		}
		designX = float64(point.X)
	}
	return effectiveGPOSAnchorAxis(designX, anchor.XDevice, context, scale)
}

func effectiveGPOSAnchorYPositionForGlyph(anchor *gposMarkBaseAnchor, context *gposDeviceContext, scale float64, glyph uint16) (float64, error) {
	if anchor == nil {
		return 0, nil
	}
	designY := float64(anchor.Y)
	if anchor.AnchorFormat == 2 {
		if context == nil || context.Font == nil {
			return 0, errors.New("goheadless: GPOS Anchor format 2 requires a font outline context")
		}
		point, err := gposGlyphOutlinePoint(context.Font, glyph, anchor.PointIndex, context.VariationCoordinates)
		if err != nil {
			return 0, err
		}
		designY = float64(point.Y)
	}
	return effectiveGPOSAnchorAxis(designY, anchor.YDevice, context, scale)
}

func effectiveGPOSAnchorCoordinates(anchor *gposMarkBaseAnchor, designX, designY float64, context *gposDeviceContext, scale float64) (float64, float64, error) {
	if math.IsNaN(scale) || math.IsInf(scale, 0) {
		return 0, 0, errors.New("goheadless: GPOS Anchor scale must be finite")
	}
	if (designX != 0 && math.Abs(scale) > math.MaxFloat64/math.Abs(designX)) ||
		(designY != 0 && math.Abs(scale) > math.MaxFloat64/math.Abs(designY)) {
		return 0, 0, errors.New("goheadless: GPOS Anchor scaling overflow")
	}
	x, y := designX*scale, designY*scale
	if context == nil {
		if anchor.XDevice != nil || anchor.YDevice != nil {
			return 0, 0, errors.New("goheadless: GPOS Anchor Device requires a positioning device context")
		}
		if math.IsNaN(x) || math.IsInf(x, 0) || math.IsNaN(y) || math.IsInf(y, 0) {
			return 0, 0, errors.New("goheadless: GPOS Anchor produced a non-finite position")
		}
		return x, y, nil
	}
	var localCache gposVariationDeviceCache
	cache := context.variationCache
	if cache == nil {
		cache = &localCache
	}
	// The X/Y Device adjustments form one Anchor format 3 operation. Do not
	// retain an X VariationIndex memoization write if the Y adjustment fails.
	cacheSnapshot := *cache
	for _, adjustment := range []struct {
		device *gposDeviceTable
		target *float64
	}{{anchor.XDevice, &x}, {anchor.YDevice, &y}} {
		value, err := cache.evaluate(adjustment.device, context)
		if err != nil {
			*cache = cacheSnapshot
			return 0, 0, err
		}
		if value.Variation {
			*adjustment.target += value.Delta * scale
		} else {
			*adjustment.target += value.Delta
		}
	}
	if math.IsNaN(x) || math.IsInf(x, 0) || math.IsNaN(y) || math.IsInf(y, 0) {
		*cache = cacheSnapshot
		return 0, 0, errors.New("goheadless: GPOS Anchor produced a non-finite position")
	}
	return x, y, nil
}

// evaluateOpenTypeDeviceAdjustment resolves one parsed Device or VariationIndex
// reference. Device deltas are pixel adjustments selected by ppem; VariationIndex
// deltas are design-unit adjustments selected by normalized axis coordinates.
func evaluateOpenTypeDeviceAdjustment(device *gposDeviceTable, ppem uint16, store *itemVariationStore, coordinates []float64) (gposDeviceAdjustment, error) {
	if device == nil {
		return gposDeviceAdjustment{}, nil
	}
	if device.VariationIndex {
		if store == nil {
			return gposDeviceAdjustment{}, errors.New("goheadless: VariationIndex requires a GDEF ItemVariationStore")
		}
		delta, err := store.evaluateDelta(device.OuterIndex, device.InnerIndex, coordinates)
		if err != nil {
			return gposDeviceAdjustment{}, err
		}
		return gposDeviceAdjustment{Delta: delta, Variation: true}, nil
	}
	if device.DeltaFormat < 1 || device.DeltaFormat > 3 || device.StartSize > device.EndSize {
		return gposDeviceAdjustment{}, errors.New("goheadless: invalid parsed GPOS Device table")
	}
	if ppem < device.StartSize || ppem > device.EndSize {
		return gposDeviceAdjustment{}, nil
	}
	index := int(ppem - device.StartSize)
	if index >= len(device.Deltas) {
		return gposDeviceAdjustment{}, errors.New("goheadless: GPOS Device delta index out of range")
	}
	return gposDeviceAdjustment{Delta: float64(device.Deltas[index])}, nil
}

func validateOpenTypeGDEFOpaqueOffsetDirectoryLength(data []byte, childName string) (int, error) {
	if len(data) < 4 {
		return 0, fmt.Errorf("goheadless: truncated GDEF %s header", childName)
	}
	count := int(binary.BigEndian.Uint16(data[2:4]))
	directoryEnd := 4 + count*2
	if directoryEnd > len(data) {
		return 0, fmt.Errorf("goheadless: truncated GDEF %s offset array", childName)
	}
	return directoryEnd, nil
}

func validateOpenTypeGDEFOpaqueOffsetDirectory(data []byte, childName string) error {
	directoryEnd, err := validateOpenTypeGDEFOpaqueOffsetDirectoryLength(data, childName)
	if err != nil {
		return err
	}
	count := int(binary.BigEndian.Uint16(data[2:4]))
	coverageOffset := int(binary.BigEndian.Uint16(data[0:2]))
	if coverageOffset < directoryEnd || coverageOffset > len(data)-4 {
		return fmt.Errorf("goheadless: invalid GDEF %s Coverage offset", childName)
	}
	for i := 0; i < count; i++ {
		offset := int(binary.BigEndian.Uint16(data[4+i*2:]))
		if offset < directoryEnd || offset > len(data)-2 {
			subtableName := "AttachPoint"
			if childName == "LigCaretList" {
				subtableName = "LigGlyph"
			}
			return fmt.Errorf("goheadless: invalid GDEF %s %s offset", childName, subtableName)
		}
	}
	return nil
}
