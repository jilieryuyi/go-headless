package goheadless

import (
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"sort"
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
	LookupListEnd int
	LookupOffsets []uint16
	FeatureVariationsOffset uint32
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
		if variations != 0 {
			if uint64(variations) < uint64(headerLength) || uint64(variations) > uint64(len(data)-8) {
				return nil, fmt.Errorf("goheadless: invalid %s table: FeatureVariations offset out of bounds", tag)
			}
		}
	}
	listStarts := []int{int(scriptOffset), int(featureOffset), int(lookupOffset)}
	// FeatureVariations is a peer top-level structure. Include it as a boundary
	// so the final Script/Feature/Lookup list cannot consume its bytes.
	if minor == 1 {
		if variations := binary.BigEndian.Uint32(data[10:14]); variations != 0 {
			listStarts = append(listStarts, int(variations))
		}
	}
	orderedListStarts := append([]int(nil), listStarts...)
	sort.Ints(orderedListStarts)
	for i := 1; i < len(orderedListStarts); i++ {
		if orderedListStarts[i] == orderedListStarts[i-1] {
			return nil, fmt.Errorf("goheadless: invalid %s table: duplicate top-level list offsets", tag)
		}
	}
	listEnds := make(map[int]int, len(listStarts))
	for i, start := range orderedListStarts {
		end := len(data)
		if i+1 < len(orderedListStarts) {
			end = orderedListStarts[i+1]
		}
		listEnds[start] = end
	}
	scriptData := data[:listEnds[int(scriptOffset)]]
	featureData := data[:listEnds[int(featureOffset)]]
	lookupData := data[:listEnds[int(lookupOffset)]]
	lookupCount := int(binary.BigEndian.Uint16(lookupData[int(lookupOffset):]))
	featureCount, err := validateOpenTypeFeatureList(featureData, int(featureOffset), lookupCount, tag)
	if err != nil {
		return nil, err
	}
	if minor == 1 {
		variations := binary.BigEndian.Uint32(data[10:14])
		if variations != 0 {
			// FeatureVariations is bounded by the next top-level layout
			// structure just like ScriptList, FeatureList, and LookupList.
			// Keep absolute offsets valid while preventing nested records
			// from consuming bytes belonging to a following sibling.
			featureVariationsData := data[:listEnds[int(variations)]]
			if err := validateOpenTypeFeatureVariations(featureVariationsData, int(variations), featureCount, lookupCount, tag); err != nil {
				return nil, err
			}
		}
	}
	if err := validateOpenTypeScriptList(scriptData, int(scriptOffset), featureCount, tag); err != nil {
		return nil, err
	}
	if lookupCount > (len(lookupData)-int(lookupOffset)-2)/2 {
		return nil, fmt.Errorf("goheadless: invalid %s table: truncated LookupList offsets", tag)
	}
	offsets := make([]uint16, lookupCount)
	lookupStarts := make([]int, lookupCount)
	for i := 0; i < lookupCount; i++ {
		offset := binary.BigEndian.Uint16(lookupData[int(lookupOffset)+2+i*2:])
		absolute := int(lookupOffset) + int(offset)
		minimumLookupOffset := 2 + 2*lookupCount
		if int(offset) < minimumLookupOffset || absolute < int(lookupOffset) || absolute > len(lookupData)-6 {
			return nil, fmt.Errorf("goheadless: invalid %s table: lookup %d offset out of bounds (offset %d resolves to %d; minimum offset %d, table length %d)", tag, i, offset, absolute, minimumLookupOffset, len(lookupData))
		}
		offsets[i] = offset
		lookupStarts[i] = absolute
	}
	orderedLookupStarts := append([]int(nil), lookupStarts...)
	sort.Ints(orderedLookupStarts)
	for i := 1; i < len(orderedLookupStarts); i++ {
		if orderedLookupStarts[i] == orderedLookupStarts[i-1] {
			return nil, fmt.Errorf("goheadless: invalid %s table: duplicate LookupList offset", tag)
		}
	}
	// Resolve each Lookup's sibling boundary once. The subtable validation
	// below compares targets against every sibling record, so recomputing a
	// sibling's end by scanning the sorted starts inside that loop would add
	// another factor of LookupCount to hostile large LookupLists.
	lookupEnds := make([]int, len(lookupStarts))
	for i, absolute := range lookupStarts {
		nextIndex := sort.Search(len(orderedLookupStarts), func(j int) bool {
			return orderedLookupStarts[j] > absolute
		})
		lookupEnd := len(lookupData)
		if nextIndex < len(orderedLookupStarts) {
			lookupEnd = orderedLookupStarts[nextIndex]
		}
		lookupEnds[i] = lookupEnd
	}
	// Cache each Lookup's record-header end independently from its full
	// sibling range. Payloads may be interleaved with other Lookup records,
	// so only the header interval participates in target-overlap checks.
	lookupHeaderEnds := make([]int, len(lookupStarts))
	lookupHeaderErrors := make([]uint8, len(lookupStarts))
	firstInvalidSibling, secondInvalidSibling := -1, -1
	for i, absolute := range lookupStarts {
		lookupEnd := lookupEnds[i]
		if absolute > lookupEnd-6 {
			lookupHeaderErrors[i] = 1
		} else {
			lookupRecord := lookupData[absolute:lookupEnd]
			count := int(binary.BigEndian.Uint16(lookupRecord[4:6]))
			extra := 0
			if binary.BigEndian.Uint16(lookupRecord[2:4])&0x0010 != 0 {
				extra = 2
			}
			if count > (len(lookupRecord)-6-extra)/2 {
				lookupHeaderErrors[i] = 2
			} else {
				lookupHeaderEnds[i] = absolute + 6 + count*2 + extra
			}
		}
		if lookupHeaderErrors[i] != 0 {
			if firstInvalidSibling < 0 {
				firstInvalidSibling = i
			} else if secondInvalidSibling < 0 {
				secondInvalidSibling = i
			}
		}
	}
	lookupIndexByStart := make(map[int]int, len(lookupStarts))
	for i, absolute := range lookupStarts {
		lookupIndexByStart[absolute] = i
	}
	for i, absolute := range lookupStarts {
		lookupEnd := lookupEnds[i]
		lookup := lookupData[absolute:lookupEnd]
		if len(lookup) < 6 {
			return nil, fmt.Errorf("goheadless: invalid %s table: lookup %d header out of bounds", tag, i)
		}
		lookupType := binary.BigEndian.Uint16(lookup[0:2])
		lookupFlag := binary.BigEndian.Uint16(lookup[2:4])
		if lookupFlag &^ uint16(0xff1f) != 0 {
			return nil, fmt.Errorf("goheadless: invalid %s table: lookup %d has reserved flag bits set", tag, i)
		}
		subtableCount := int(binary.BigEndian.Uint16(lookup[4:6]))
		maxLookupType := uint16(8)
		if tag == "GPOS" {
			maxLookupType = 9
		}
		if lookupType == 0 || lookupType > maxLookupType {
			if tag == "GSUB" && lookupType > maxLookupType {
				return nil, fmt.Errorf("goheadless: unsupported GSUB lookup type %d", lookupType)
			}
			return nil, fmt.Errorf("goheadless: invalid %s table: lookup %d has reserved type %d", tag, i, lookupType)
		}
		extra := 0
		if lookupFlag&0x0010 != 0 {
			extra = 2
		}
		if subtableCount > (len(lookup)-6-extra)/2 {
			return nil, fmt.Errorf("goheadless: invalid %s table: lookup %d has truncated subtable offsets", tag, i)
		}
		// GSUB ExtensionSubst requires all subtables in one Lookup to wrap
		// the same lookup type. Preflight readable wrapper headers before
		// enforcing each subtable's local boundary so a later malformed offset
		// cannot hide a mixed wrapped-type violation. This is diagnostic
		// precedence only: the strict local offset check below remains intact.
		if tag == "GSUB" && lookupType == 7 {
			var wrappedType uint16
			haveWrappedType := false
			for j := 0; j < subtableCount; j++ {
				subOffset := int(binary.BigEndian.Uint16(lookup[6+j*2:]))
				target := absolute + subOffset
				if subOffset < 6+2*subtableCount+extra || target < absolute || target > len(data) {
					continue
				}
				// Prefer the current Lookup's exact byte range. A truncated
				// wrapper must not borrow the first bytes of the next Lookup.
				// Retain the table-scoped fallback for legacy nested fixtures
				// whose extension records are deliberately stored past lookupEnd.
				candidateEnd := lookupEnd
				if target >= lookupEnd {
					candidateEnd = len(data)
					next := sort.Search(len(orderedLookupStarts), func(k int) bool {
						return orderedLookupStarts[k] > target
					})
					if next < len(orderedLookupStarts) {
						candidateEnd = orderedLookupStarts[next]
					}
				}
				if target > candidateEnd { continue }
				candidateData := data[target:candidateEnd]
				candidate, typeErr := parseOpenTypeGSUBExtensionSubtableType(candidateData)
				if typeErr != nil {
					if target < lookupEnd {
						return nil, typeErr
					}
					continue
				}
				if !haveWrappedType {
					wrappedType = candidate
					haveWrappedType = true
				} else if candidate != wrappedType {
					return nil, fmt.Errorf("goheadless: inconsistent GSUB ExtensionSubst lookup types %d and %d", wrappedType, candidate)
				}
			}
			// Validate each readable wrapper's payload offset against the
			// same bounded extension-subtable slice used for its header.
			for j := 0; j < subtableCount; j++ {
				subOffset := int(binary.BigEndian.Uint16(lookup[6+j*2:]))
				target := absolute + subOffset
				if subOffset < 6+2*subtableCount+extra || target < absolute || target > len(data) {
					continue
				}
				candidateEnd := lookupEnd
				if target >= lookupEnd {
					candidateEnd = len(data)
					next := sort.Search(len(orderedLookupStarts), func(k int) bool {
						return orderedLookupStarts[k] > target
					})
					if next < len(orderedLookupStarts) {
						candidateEnd = orderedLookupStarts[next]
					}
				}
				if target > candidateEnd { continue }
				candidateData := data[target:candidateEnd]
				if _, typeErr := parseOpenTypeGSUBExtensionSubtableType(candidateData); typeErr != nil {
					if target < lookupEnd { return nil, typeErr }
					continue
				}
				extensionOffset := uint64(binary.BigEndian.Uint32(candidateData[4:8]))
				if extensionOffset < 8 || extensionOffset > uint64(len(candidateData)-2) {
					return nil, errors.New("goheadless: GSUB ExtensionSubst extension offset out of bounds")
				}
			}
		}
		subtableStarts := make([]int, subtableCount)
		for j := 0; j < subtableCount; j++ {
			subOffset := int(binary.BigEndian.Uint16(lookup[6+j*2:]))
			if subOffset < 6+2*subtableCount+extra {
				return nil, fmt.Errorf("goheadless: invalid %s table: lookup %d subtable %d offset precedes its header end", tag, i, j)
			}
			// Lookup subtable offsets are relative to the Lookup record, but
			// payload bytes may be placed after a later sibling Lookup record.
			// Validate the absolute target against the complete LookupList
			// region below, rather than the local header slice.
			target := absolute + subOffset
			// Preserve the old validation precedence without walking every
			// sibling for every subtable: at most the first two malformed
			// siblings are needed because the current Lookup is excluded.
			invalidSibling := firstInvalidSibling
			if invalidSibling == i {
				invalidSibling = secondInvalidSibling
			}
			if invalidSibling >= 0 {
				if lookupHeaderErrors[invalidSibling] == 1 {
					return nil, fmt.Errorf("goheadless: invalid %s table: lookup %d sibling Lookup %d header out of bounds", tag, i, invalidSibling)
				}
				return nil, fmt.Errorf("goheadless: invalid %s table: sibling Lookup %d offset array out of bounds", tag, invalidSibling)
			}
			// Lookup starts are sorted separately from LookupList order.
			// Binary-search the only record that can contain this target,
			// then compare against its cached header end.
			candidate := sort.Search(len(orderedLookupStarts), func(k int) bool {
				return orderedLookupStarts[k] > target
			}) - 1
			if candidate >= 0 {
				otherStart := orderedLookupStarts[candidate]
				otherIndex := lookupIndexByStart[otherStart]
				if otherIndex != i && target < lookupHeaderEnds[otherIndex] {
					return nil, fmt.Errorf("goheadless: invalid %s table: lookup %d subtable %d target overlaps Lookup %d record", tag, i, j, otherIndex)
				}
			}
			minimumBytes := 2
			if tag == "GSUB" && lookupType == 7 {
				minimumBytes = 8
			}
			if target < absolute || target > len(lookupData)-minimumBytes {
				return nil, fmt.Errorf(
					"goheadless: invalid %s table: lookup %d subtable %d offset out of bounds (lookup start %d, relative offset %d, target %d, LookupList bound %d, minimum bytes %d)",
					tag, i, j, absolute, subOffset, target, len(lookupData), minimumBytes,
				)
			}
			// Subtable payloads are addressed relative to their owning Lookup,
			// but OpenType permits payload storage to overlap the byte interval
			// occupied by another Lookup's record. The LookupList bounds above
			// and the subtable parser provide the relevant safety checks.

			subtableStarts[j] = subOffset
		}
		orderedSubtableStarts := append([]int(nil), subtableStarts...)
		sort.Ints(orderedSubtableStarts)
		for j := 1; j < len(orderedSubtableStarts); j++ {
			if orderedSubtableStarts[j] == orderedSubtableStarts[j-1] {
				return nil, fmt.Errorf("goheadless: invalid %s table: lookup %d has duplicate subtable offsets", tag, i)
			}
		}
	}
	featureVariationsOffset := uint32(0)
	if minor == 1 {
		featureVariationsOffset = binary.BigEndian.Uint32(data[10:14])
	}
	return &openTypeLayoutTable{
		Tag: tag, Major: major, Minor: minor,
		ScriptListOffset: scriptOffset, FeatureListOffset: featureOffset,
		LookupListOffset: lookupOffset, LookupListEnd: listEnds[int(lookupOffset)], LookupOffsets: offsets,
		FeatureVariationsOffset: featureVariationsOffset,
	}, nil
}

// validateOpenTypeFeatureList validates FeatureRecords, Feature tables, and
// every lookup index referenced by a feature. FeatureParams remains opaque.
func validateOpenTypeFeatureVariations(data []byte, offset, featureCount, lookupCount int, tag string) error {
	if offset < 0 || offset > len(data)-8 {
		return fmt.Errorf("goheadless: invalid %s table: FeatureVariations header out of bounds", tag)
	}
	if binary.BigEndian.Uint16(data[offset:]) != 1 || binary.BigEndian.Uint16(data[offset+2:]) != 0 {
		return fmt.Errorf("goheadless: invalid %s table: unsupported FeatureVariations version", tag)
	}
	count := uint64(binary.BigEndian.Uint32(data[offset+4:]))
	remaining := uint64(len(data)-offset-8)
	if count > remaining/8 {
		return fmt.Errorf("goheadless: invalid %s table: truncated FeatureVariationRecords", tag)
	}
	recordsEnd := uint64(offset) + 8 + count*8
	conditionStarts := make([]int, int(count))
	substitutionStarts := make([]int, int(count))
	allStarts := make([]int, 0, int(count)*2)
	for i := uint64(0); i < count; i++ {
		record := offset + 8 + int(i*8)
		for j, raw := range []uint32{binary.BigEndian.Uint32(data[record:]), binary.BigEndian.Uint32(data[record+4:])} {
			if raw == 0 {
				continue
			}
			relative := uint64(raw)
			if relative < recordsEnd-uint64(offset) || relative > uint64(len(data)-offset-2) {
				return fmt.Errorf("goheadless: invalid %s table: FeatureVariationRecord %d nested table offset out of bounds", tag, i)
			}
			absolute := offset + int(relative)
			if j == 0 {
				conditionStarts[int(i)] = absolute
			} else {
				substitutionStarts[int(i)] = absolute
			}
			allStarts = append(allStarts, absolute)
		}
	}
	orderedStarts := append([]int(nil), allStarts...)
	sort.Ints(orderedStarts)
	for i := 1; i < len(orderedStarts); i++ {
		if orderedStarts[i] == orderedStarts[i-1] {
			return fmt.Errorf("goheadless: invalid %s table: duplicate FeatureVariations nested table offset", tag)
		}
	}
	siblingEnd := func(start int) int {
		next := sort.Search(len(orderedStarts), func(i int) bool {
			return orderedStarts[i] > start
		})
		if next < len(orderedStarts) {
			return orderedStarts[next]
		}
		return len(data)
	}
	// Nested offsets are sorted once per owning table. Resolve the next
	// sibling boundary in logarithmic time rather than rescanning all
	// nested offsets for every ConditionTable or alternate Feature table.
	nextBoundary := func(sorted []int, start, fallback int) int {
		next := sort.Search(len(sorted), func(i int) bool {
			return sorted[i] > start
		})
		if next < len(sorted) {
			return sorted[next]
		}
		return fallback
	}
	for i := uint64(0); i < count; i++ {
		condition := conditionStarts[int(i)]
		if condition != 0 {
			conditionEnd := siblingEnd(condition)
			if conditionEnd-condition < 2 {
				return fmt.Errorf("goheadless: invalid %s table: FeatureVariationRecord %d ConditionSet header out of bounds", tag, i)
			}
			conditionCount := int(binary.BigEndian.Uint16(data[condition:]))
			conditionHeaderEnd := 2 + conditionCount*4
			if conditionHeaderEnd > conditionEnd-condition || (conditionCount > 0 && conditionEnd-condition < 8) {
				return fmt.Errorf("goheadless: invalid %s table: FeatureVariationRecord %d ConditionSet offsets are truncated", tag, i)
			}
			conditionTableStarts := make([]int, conditionCount)
			for j := 0; j < conditionCount; j++ {
				relative := uint64(binary.BigEndian.Uint32(data[condition+2+j*4:]))
				if relative < uint64(conditionHeaderEnd) || relative > uint64(conditionEnd-condition-8) {
					return fmt.Errorf("goheadless: invalid %s table: FeatureVariationRecord %d condition %d offset out of bounds", tag, i, j)
				}
				conditionTableStarts[j] = condition + int(relative)
			}
			orderedConditions := append([]int(nil), conditionTableStarts...)
			sort.Ints(orderedConditions)
			for j := 1; j < len(orderedConditions); j++ {
				if orderedConditions[j] == orderedConditions[j-1] {
					return fmt.Errorf("goheadless: invalid %s table: FeatureVariationRecord %d has duplicate condition offsets", tag, i)
				}
			}
			for j, conditionTable := range conditionTableStarts {
				conditionTableEnd := nextBoundary(orderedConditions, conditionTable, conditionEnd)
				if conditionTableEnd-conditionTable < 8 {
					return fmt.Errorf("goheadless: invalid %s table: FeatureVariationRecord %d condition %d is truncated", tag, i, j)
				}
				if binary.BigEndian.Uint16(data[conditionTable:]) != 1 {
					return fmt.Errorf("goheadless: invalid %s table: FeatureVariationRecord %d condition %d has unsupported format", tag, i, j)
				}
				minimum := int16(binary.BigEndian.Uint16(data[conditionTable+4:]))
				maximum := int16(binary.BigEndian.Uint16(data[conditionTable+6:]))
				if minimum > maximum {
					return fmt.Errorf("goheadless: invalid %s table: FeatureVariationRecord %d condition %d has reversed range", tag, i, j)
				}
				// ConditionTable Format 1 stores normalized axis coordinates.
				// The representable F2DOT14 range is wider than the valid
				// normalized interval, which is strictly [-1.0, +1.0].
				if minimum < -16384 || maximum > 16384 {
					return fmt.Errorf("goheadless: invalid %s table: FeatureVariationRecord %d condition %d range exceeds normalized coordinates", tag, i, j)
				}
			}
		}
		substitution := substitutionStarts[int(i)]
		if substitution == 0 {
			continue
		}
		substitutionEnd := siblingEnd(substitution)
		if substitutionEnd-substitution < 6 {
			return fmt.Errorf("goheadless: invalid %s table: FeatureVariationRecord %d FeatureTableSubstitution header out of bounds", tag, i)
		}
		substitutionMajor := binary.BigEndian.Uint16(data[substitution:])
		substitutionMinor := binary.BigEndian.Uint16(data[substitution+2:])
		if substitutionMajor != 1 || substitutionMinor != 0 {
			return fmt.Errorf("goheadless: invalid %s table: FeatureVariationRecord %d unsupported FeatureTableSubstitution version %d.%d at offset %d", tag, i, substitutionMajor, substitutionMinor, substitution)
		}
		subCount := int(binary.BigEndian.Uint16(data[substitution+4:]))
		if subCount > (substitutionEnd-substitution-6)/6 {
			return fmt.Errorf("goheadless: invalid %s table: FeatureVariationRecord %d substitution records are truncated", tag, i)
		}
		tableStarts := make([]int, subCount)
		lastFeatureIndex := -1
		for j := 0; j < subCount; j++ {
			record := substitution + 6 + j*6
			featureIndex := int(binary.BigEndian.Uint16(data[record:]))
			if featureIndex <= lastFeatureIndex || featureIndex >= featureCount {
				return fmt.Errorf("goheadless: invalid %s table: FeatureVariationRecord %d has invalid or unordered feature index %d", tag, i, featureIndex)
			}
			lastFeatureIndex = featureIndex
			relative := uint64(binary.BigEndian.Uint32(data[record+2:]))
			if relative < uint64(6+subCount*6) || relative > uint64(substitutionEnd-substitution-4) {
				return fmt.Errorf("goheadless: invalid %s table: FeatureVariationRecord %d alternate feature %d offset out of bounds", tag, i, j)
			}
			tableStarts[j] = substitution + int(relative)
		}
		orderedTables := append([]int(nil), tableStarts...)
		sort.Ints(orderedTables)
		for j := 1; j < len(orderedTables); j++ {
			if orderedTables[j] == orderedTables[j-1] {
				return fmt.Errorf("goheadless: invalid %s table: FeatureVariationRecord %d has duplicate alternate Feature offsets", tag, i)
			}
		}
		for j, tableStart := range tableStarts {
			tableEnd := nextBoundary(orderedTables, tableStart, substitutionEnd)
			feature := data[tableStart:tableEnd]
			if len(feature) < 4 {
				return fmt.Errorf("goheadless: invalid %s table: FeatureVariationRecord %d alternate feature %d header out of bounds", tag, i, j)
			}
			paramsOffset := int(binary.BigEndian.Uint16(feature[0:2]))
			lookupEntries := int(binary.BigEndian.Uint16(feature[2:4]))
			if lookupEntries > (len(feature)-4)/2 {
				return fmt.Errorf("goheadless: invalid %s table: FeatureVariationRecord %d alternate feature %d lookup indices are truncated", tag, i, j)
			}
			if paramsOffset != 0 && (paramsOffset < 4+2*lookupEntries || paramsOffset > len(feature)-2) {
				return fmt.Errorf("goheadless: invalid %s table: FeatureVariationRecord %d alternate feature %d parameters offset out of bounds", tag, i, j)
			}
			for k := 0; k < lookupEntries; k++ {
				index := int(binary.BigEndian.Uint16(feature[4+k*2:]))
				if index >= lookupCount {
					return fmt.Errorf("goheadless: invalid %s table: FeatureVariationRecord %d alternate feature %d lookup index out of range", tag, i, index)
				}
			}
		}
	}
	return nil
}

func validateOpenTypeFeatureList(data []byte, offset, lookupCount int, tag string) (int, error) {
	if offset < 0 || offset > len(data)-2 {
		return 0, fmt.Errorf("goheadless: invalid %s table: FeatureList offset out of bounds", tag)
	}
	count := int(binary.BigEndian.Uint16(data[offset:]))
	if count > (len(data)-offset-2)/6 {
		return 0, fmt.Errorf("goheadless: invalid %s table: truncated FeatureList records", tag)
	}
	headerEnd := offset + 2 + 6*count
	starts := make([]int, count)
	previousFeatureTag := ""
	for i := 0; i < count; i++ {
		record := data[offset+2+i*6 : offset+8+i*6]
		featureTag := string(record[:4])
		if i > 0 && featureTag < previousFeatureTag {
			return 0, fmt.Errorf("goheadless: invalid %s table: FeatureRecords are not sorted by tag", tag)
		}
		previousFeatureTag = featureTag
		relative := int(binary.BigEndian.Uint16(record[4:6]))
		absolute := offset + relative
		if relative < 2+6*count || absolute < headerEnd || absolute > len(data)-4 {
			return 0, fmt.Errorf("goheadless: invalid %s table: FeatureRecord %d offset out of bounds", tag, i)
		}
		starts[i] = absolute
	}
	orderedStarts := append([]int(nil), starts...)
	sort.Ints(orderedStarts)
	for i := 1; i < len(orderedStarts); i++ {
		if orderedStarts[i] == orderedStarts[i-1] {
			return 0, fmt.Errorf("goheadless: invalid %s table: duplicate FeatureList offset", tag)
		}
	}
	for i, absolute := range starts {
		featureEnd := len(data)
		if next := sort.Search(len(orderedStarts), func(j int) bool { return orderedStarts[j] > absolute }); next < len(orderedStarts) {
			featureEnd = orderedStarts[next]
		}
		feature := data[absolute:featureEnd]
		if len(feature) < 4 {
			return 0, fmt.Errorf("goheadless: invalid %s table: Feature %d header out of bounds", tag, i)
		}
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
	starts := make([]int, count)
	previousScriptTag := ""
	for i := 0; i < count; i++ {
		record := data[offset+2+i*6 : offset+8+i*6]
		scriptTag := string(record[:4])
		if i > 0 && scriptTag <= previousScriptTag {
			return fmt.Errorf("goheadless: invalid %s table: ScriptRecords are not strictly ordered by tag", tag)
		}
		previousScriptTag = scriptTag
		relative := int(binary.BigEndian.Uint16(record[4:6]))
		absolute := offset + relative
		if relative < 2+6*count || absolute < headerEnd || absolute > len(data)-4 {
			return fmt.Errorf("goheadless: invalid %s table: ScriptRecord %d offset out of bounds", tag, i)
		}
		starts[i] = absolute
	}
	orderedStarts := append([]int(nil), starts...)
	sort.Ints(orderedStarts)
	for i := 1; i < len(orderedStarts); i++ {
		if orderedStarts[i] == orderedStarts[i-1] {
			return fmt.Errorf("goheadless: invalid %s table: duplicate ScriptList offset", tag)
		}
	}
	for i, absolute := range starts {
		scriptEnd := len(data)
		if next := sort.Search(len(orderedStarts), func(j int) bool { return orderedStarts[j] > absolute }); next < len(orderedStarts) {
			scriptEnd = orderedStarts[next]
		}
		script := data[absolute:scriptEnd]
		if len(script) < 4 {
			return fmt.Errorf("goheadless: invalid %s table: Script %d header out of bounds", tag, i)
		}
		defaultOffset := int(binary.BigEndian.Uint16(script[0:2]))
		languageCount := int(binary.BigEndian.Uint16(script[2:4]))
		if languageCount > (len(script)-4)/6 {
			return fmt.Errorf("goheadless: invalid %s table: Script %d language records are truncated", tag, i)
		}
		scriptHeaderEnd := 4 + 6*languageCount
		langStarts := make([]int, 0, languageCount+1)
		if defaultOffset != 0 {
			if defaultOffset < scriptHeaderEnd || defaultOffset > len(script)-6 {
				return fmt.Errorf("goheadless: invalid %s table: Script %d default LangSys offset out of bounds", tag, i)
			}
			langStarts = append(langStarts, defaultOffset)
		}
		previousLanguageTag := ""
		for j := 0; j < languageCount; j++ {
			languageRecord := script[4+j*6 : 10+j*6]
			languageTag := string(languageRecord[:4])
			if j > 0 && languageTag <= previousLanguageTag {
				return fmt.Errorf("goheadless: invalid %s table: Script %d LangSysRecords are not strictly ordered by tag", tag, i)
			}
			previousLanguageTag = languageTag
			languageOffset := int(binary.BigEndian.Uint16(languageRecord[4:6]))
			if languageOffset < scriptHeaderEnd || languageOffset > len(script)-6 {
				return fmt.Errorf("goheadless: invalid %s table: Script %d LangSys %d offset out of bounds", tag, i, j)
			}
			langStarts = append(langStarts, languageOffset)
		}
		orderedLangStarts := append([]int(nil), langStarts...)
		sort.Ints(orderedLangStarts)
		// Multiple LangSys records may legally reference the same immutable
		// LangSys table. Keep one boundary per distinct offset while validating
		// every record/reference below.
		uniqueLangStarts := orderedLangStarts[:0]
		for _, start := range orderedLangStarts {
			if len(uniqueLangStarts) == 0 || uniqueLangStarts[len(uniqueLangStarts)-1] != start {
				uniqueLangStarts = append(uniqueLangStarts, start)
			}
		}
		orderedLangStarts = uniqueLangStarts
		for j, langStart := range langStarts {
			langEnd := len(script)
			if next := sort.Search(len(orderedLangStarts), func(k int) bool { return orderedLangStarts[k] > langStart }); next < len(orderedLangStarts) {
				langEnd = orderedLangStarts[next]
			}
			if err := validateOpenTypeLangSys(script[langStart:langEnd], featureCount); err != nil {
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


// openTypeLigatureRule is one GSUB type-4 ligature substitution. Components
// contains the glyph IDs after the first input glyph; the output glyph is
// substituted for the complete sequence.
type openTypeLigatureRule struct {
	OutputGlyph uint16
	Components  []uint16
}

// parseOpenTypeLigatureSubtable parses GSUB LigatureSubst Format 1. It does
// not apply rules or select script/language/features; those are shaping-stage
// responsibilities. glyphCount bounds every referenced glyph ID.
func parseOpenTypeLigatureSubtable(data []byte, glyphCount uint16) (map[uint16][]openTypeLigatureRule, error) {
	if glyphCount == 0 || len(data) < 6 {
		return nil, errors.New("goheadless: invalid GSUB ligature subtable")
	}
	if binary.BigEndian.Uint16(data[0:2]) != 1 {
		return nil, errors.New("goheadless: unsupported GSUB ligature substitution format")
	}
	coverageOffset := int(binary.BigEndian.Uint16(data[2:4]))
	setCount := int(binary.BigEndian.Uint16(data[4:6]))
	if setCount > (len(data)-6)/2 {
		return nil, errors.New("goheadless: truncated GSUB ligature set offsets")
	}
	headerEnd := 6 + 2*setCount
	if coverageOffset < headerEnd || coverageOffset > len(data)-4 {
		return nil, errors.New("goheadless: GSUB ligature coverage offset out of bounds")
	}
	setOffsets := make([]int, setCount)
	for i := range setOffsets {
		setOffsets[i] = int(binary.BigEndian.Uint16(data[6+i*2:]))
		if setOffsets[i] < headerEnd || setOffsets[i] > len(data)-2 {
			return nil, fmt.Errorf("goheadless: GSUB ligature set %d offset out of bounds", i)
		}
	}
	// Coverage and LigatureSet tables are siblings. Their relative offsets
	// are independently based at the LigatureSubst subtable, so valid fonts
	// may place Coverage before or after the LigatureSet payloads.
	siblingOffsets := append(append([]int(nil), setOffsets...), coverageOffset)
	orderedSiblingOffsets := append([]int(nil), siblingOffsets...)
	sort.Ints(orderedSiblingOffsets)
	for i := 1; i < len(orderedSiblingOffsets); i++ {
		if orderedSiblingOffsets[i] == orderedSiblingOffsets[i-1] {
			return nil, errors.New("goheadless: duplicate GSUB ligature sibling offset")
		}
	}
	coverageEnd := len(data)
	if next := sort.Search(len(orderedSiblingOffsets), func(i int) bool { return orderedSiblingOffsets[i] > coverageOffset }); next < len(orderedSiblingOffsets) {
		coverageEnd = orderedSiblingOffsets[next]
	}
	coverage, err := parseOpenTypeCoverage(data[coverageOffset:coverageEnd], glyphCount)
	if err != nil {
		return nil, err
	}
	if len(coverage) != setCount {
		return nil, errors.New("goheadless: GSUB ligature set count does not match coverage")
	}
	result := make(map[uint16][]openTypeLigatureRule, setCount)
	for i, firstGlyph := range coverage {
		setAbsolute := setOffsets[i]
		setEnd := len(data)
		if next := sort.Search(len(orderedSiblingOffsets), func(j int) bool { return orderedSiblingOffsets[j] > setAbsolute }); next < len(orderedSiblingOffsets) {
			setEnd = orderedSiblingOffsets[next]
		}
		set := data[setAbsolute:setEnd]
		if len(set) < 2 {
			return nil, fmt.Errorf("goheadless: truncated GSUB ligature set %d", i)
		}
		ligatureCount := int(binary.BigEndian.Uint16(set))
		if ligatureCount > (len(set)-2)/2 {
			return nil, fmt.Errorf("goheadless: GSUB ligature set %d offsets are truncated", i)
		}
		setHeaderEnd := 2 + 2*ligatureCount
		ligatureOffsets := make([]int, ligatureCount)
		for j := range ligatureOffsets {
			ligatureOffsets[j] = int(binary.BigEndian.Uint16(set[2+j*2:]))
			if ligatureOffsets[j] < setHeaderEnd || ligatureOffsets[j] > len(set)-4 {
				return nil, fmt.Errorf("goheadless: GSUB ligature set %d rule %d offset out of bounds", i, j)
			}
		}
		orderedLigatureOffsets := append([]int(nil), ligatureOffsets...)
		sort.Ints(orderedLigatureOffsets)
		for j := 1; j < len(orderedLigatureOffsets); j++ {
			if orderedLigatureOffsets[j] == orderedLigatureOffsets[j-1] {
				return nil, fmt.Errorf("goheadless: duplicate GSUB ligature record offset in set %d", i)
			}
		}
		rules := make([]openTypeLigatureRule, 0, ligatureCount)
		for j := 0; j < ligatureCount; j++ {
			relative := ligatureOffsets[j]
			ruleEnd := len(set)
			if next := sort.Search(len(orderedLigatureOffsets), func(k int) bool { return orderedLigatureOffsets[k] > relative }); next < len(orderedLigatureOffsets) {
				ruleEnd = orderedLigatureOffsets[next]
			}
			ligature := set[relative:ruleEnd]
			output := binary.BigEndian.Uint16(ligature[0:2])
			componentCount := int(binary.BigEndian.Uint16(ligature[2:4]))
			if output >= glyphCount || componentCount < 2 || componentCount > (len(ligature)-4)/2+1 {
				return nil, fmt.Errorf("goheadless: invalid GSUB ligature set %d rule %d", i, j)
			}
			components := make([]uint16, componentCount-1)
			for k := 0; k < componentCount-1; k++ {
				glyph := binary.BigEndian.Uint16(ligature[4+k*2:])
				if glyph >= glyphCount {
					return nil, fmt.Errorf("goheadless: GSUB ligature component glyph %d out of range", glyph)
				}
				components[k] = glyph
			}
			rules = append(rules, openTypeLigatureRule{OutputGlyph: output, Components: components})
		}
		result[firstGlyph] = rules
	}
	return result, nil
}

// openTypeSubstitutionLookupRecord is a GSUB contextual substitution action.
type openTypeSubstitutionLookupRecord struct {
	SequenceIndex   uint16
	LookupListIndex uint16
}

// openTypeContextSubstitutionRule stores the Coverage glyph sets for each
// input position and the ordered lookup actions to apply after a match.
type openTypeContextSubstitutionRule struct {
	Input   [][]uint16
	Records []openTypeSubstitutionLookupRecord
}

// openTypeChainContextSubstitutionRule stores the ordered context coverages
// and substitution actions of a GSUB ChainContextSubst Format 3 subtable.
type openTypeChainContextSubstitutionRule struct {
	Backtrack [][]uint16
	Input     [][]uint16
	Lookahead [][]uint16
	Records   []openTypeSubstitutionLookupRecord
}

// parseOpenTypeChainContextSubstitutionFormat3 parses GSUB Lookup Type 6,
// ChainContextSubst Format 3. Coverage offsets are relative to the subtable;
// repeated offsets are legal aliases, while each distinct payload is bounded
// by the next sibling offset.
func parseOpenTypeChainContextSubstitutionFormat3(data []byte, glyphCount, lookupCount uint16) (*openTypeChainContextSubstitutionRule, error) {
	if glyphCount == 0 || len(data) < 8 || binary.BigEndian.Uint16(data[:2]) != 3 {
		return nil, errors.New("goheadless: invalid GSUB ChainContextSubst format 3 subtable")
	}
	pos := 2
	readCount := func(label string, minimum int) (int, error) {
		if pos > len(data)-2 {
			return 0, fmt.Errorf("goheadless: truncated GSUB ChainContextSubst %s count", label)
		}
		count := int(binary.BigEndian.Uint16(data[pos:]))
		pos += 2
		if count < minimum || count > (len(data)-pos)/2 {
			return 0, fmt.Errorf("goheadless: invalid GSUB ChainContextSubst %s count", label)
		}
		return count, nil
	}
	backtrackCount, err := readCount("backtrack", 0)
	if err != nil { return nil, err }
	backtrackOffsets := make([]int, backtrackCount)
	for i := range backtrackOffsets {
		backtrackOffsets[i] = int(binary.BigEndian.Uint16(data[pos:]))
		pos += 2
	}
	inputCount, err := readCount("input", 1)
	if err != nil { return nil, err }
	inputOffsets := make([]int, inputCount)
	for i := range inputOffsets {
		inputOffsets[i] = int(binary.BigEndian.Uint16(data[pos:]))
		pos += 2
	}
	lookaheadCount, err := readCount("lookahead", 0)
	if err != nil { return nil, err }
	lookaheadOffsets := make([]int, lookaheadCount)
	for i := range lookaheadOffsets {
		lookaheadOffsets[i] = int(binary.BigEndian.Uint16(data[pos:]))
		pos += 2
	}
	if pos > len(data)-2 {
		return nil, errors.New("goheadless: truncated GSUB ChainContextSubst SubstLookupRecord count")
	}
	recordCount := int(binary.BigEndian.Uint16(data[pos:]))
	pos += 2
	if recordCount > (len(data)-pos)/4 {
		return nil, errors.New("goheadless: truncated GSUB ChainContextSubst SubstLookupRecord array")
	}
	coverageDataStart := pos + recordCount*4
	rule := &openTypeChainContextSubstitutionRule{
		Backtrack: make([][]uint16, backtrackCount),
		Input: make([][]uint16, inputCount),
		Lookahead: make([][]uint16, lookaheadCount),
		Records: make([]openTypeSubstitutionLookupRecord, recordCount),
	}
	allOffsets := make([]int, 0, len(backtrackOffsets)+len(inputOffsets)+len(lookaheadOffsets))
	allOffsets = append(allOffsets, backtrackOffsets...)
	allOffsets = append(allOffsets, inputOffsets...)
	allOffsets = append(allOffsets, lookaheadOffsets...)
	for i, offset := range allOffsets {
		if offset < coverageDataStart || offset > len(data)-4 {
			return nil, fmt.Errorf("goheadless: GSUB ChainContextSubst Coverage %d offset out of bounds", i)
		}
	}
	ordered := append([]int(nil), allOffsets...)
	sort.Ints(ordered)
	parseCoverages := func(offsets []int, destination [][]uint16, label string) error {
		for i, offset := range offsets {
			end := len(data)
			if next := sort.Search(len(ordered), func(j int) bool { return ordered[j] > offset }); next < len(ordered) {
				end = ordered[next]
			}
			coverage, parseErr := parseOpenTypeCoverage(data[offset:end], glyphCount)
			if parseErr != nil {
				return fmt.Errorf("goheadless: invalid GSUB ChainContextSubst %s Coverage %d: %w", label, i, parseErr)
			}
			if len(coverage) == 0 {
				return fmt.Errorf("goheadless: GSUB ChainContextSubst %s Coverage %d is empty", label, i)
			}
			destination[i] = coverage
		}
		return nil
	}
	if err := parseCoverages(backtrackOffsets, rule.Backtrack, "backtrack"); err != nil { return nil, err }
	if err := parseCoverages(inputOffsets, rule.Input, "input"); err != nil { return nil, err }
	if err := parseCoverages(lookaheadOffsets, rule.Lookahead, "lookahead"); err != nil { return nil, err }
	for i := range rule.Records {
		at := pos + i*4
		sequenceIndex := binary.BigEndian.Uint16(data[at:])
		lookupIndex := binary.BigEndian.Uint16(data[at+2:])
		if int(sequenceIndex) >= inputCount {
			return nil, fmt.Errorf("goheadless: GSUB ChainContextSubst SubstLookupRecord %d sequence index out of range", i)
		}
		if lookupIndex >= lookupCount {
			return nil, fmt.Errorf("goheadless: GSUB ChainContextSubst SubstLookupRecord %d lookup index out of range", i)
		}
		rule.Records[i] = openTypeSubstitutionLookupRecord{SequenceIndex: sequenceIndex, LookupListIndex: lookupIndex}
	}
	return rule, nil
}

// parseOpenTypeChainContextSubstitutionFormat2 parses GSUB ChainContextSubst Format 2.
// Class-based rules are expanded into glyph sets for the shared chain matcher.
func parseOpenTypeChainContextSubstitutionFormat2(data []byte, glyphCount, lookupCount uint16) ([]*openTypeChainContextSubstitutionRule, error) {
	if glyphCount == 0 || len(data) < 12 || binary.BigEndian.Uint16(data[:2]) != 2 {
		return nil, errors.New("goheadless: invalid GSUB ChainContextSubst format 2 subtable")
	}
	coverageOffset := int(binary.BigEndian.Uint16(data[2:4]))
	backtrackOffset := int(binary.BigEndian.Uint16(data[4:6]))
	inputOffset := int(binary.BigEndian.Uint16(data[6:8]))
	lookaheadOffset := int(binary.BigEndian.Uint16(data[8:10]))
	classSetCount := int(binary.BigEndian.Uint16(data[10:12]))
	headerEnd := 12 + classSetCount*2
	if headerEnd > len(data) {
		return nil, errors.New("goheadless: GSUB ChainContextSubst format 2 header out of bounds")
	}
	for _, table := range []struct {
		name   string
		offset int
	}{
		{name: "Coverage", offset: coverageOffset},
		{name: "backtrack ClassDef", offset: backtrackOffset},
		{name: "input ClassDef", offset: inputOffset},
		{name: "lookahead ClassDef", offset: lookaheadOffset},
	} {
		if table.offset < headerEnd || table.offset > len(data)-4 {
			return nil, fmt.Errorf("goheadless: GSUB ChainContextSubst format 2 %s offset out of bounds", table.name)
		}
	}
	coverage, err := parseOpenTypeCoverage(data[coverageOffset:], glyphCount)
	if err != nil {
		return nil, fmt.Errorf("goheadless: invalid GSUB ChainContextSubst format 2 Coverage: %w", err)
	}
	coverageLength := 4 + len(coverage)*2
	switch binary.BigEndian.Uint16(data[coverageOffset:]) {
	case 1:
	case 2:
		coverageLength = 4 + int(binary.BigEndian.Uint16(data[coverageOffset+2:]))*6
	default:
		return nil, errors.New("goheadless: unsupported GSUB ChainContextSubst format 2 Coverage format")
	}
	if coverageLength > len(data)-coverageOffset {
		return nil, errors.New("goheadless: truncated GSUB ChainContextSubst format 2 Coverage")
	}
	classDefLength := func(offset int) (int, error) {
		if offset < 0 || offset > len(data)-4 {
			return 0, errors.New("ClassDef offset out of bounds")
		}
		table := data[offset:]
		switch binary.BigEndian.Uint16(table[:2]) {
		case 1:
			if len(table) < 6 { return 0, errors.New("truncated ClassDef format 1") }
			count := int(binary.BigEndian.Uint16(table[4:6]))
			if count > (len(table)-6)/2 { return 0, errors.New("truncated ClassDef format 1 values") }
			return 6 + count*2, nil
		case 2:
			count := int(binary.BigEndian.Uint16(table[2:4]))
			if count > (len(table)-4)/6 { return 0, errors.New("truncated ClassDef format 2 ranges") }
			return 4 + count*6, nil
		default:
			return 0, errors.New("unsupported ClassDef format")
		}
	}
	backtrackLength, err := classDefLength(backtrackOffset)
	if err != nil { return nil, fmt.Errorf("goheadless: invalid GSUB ChainContextSubst backtrack ClassDef: %w", err) }
	inputLength, err := classDefLength(inputOffset)
	if err != nil { return nil, fmt.Errorf("goheadless: invalid GSUB ChainContextSubst input ClassDef: %w", err) }
	lookaheadLength, err := classDefLength(lookaheadOffset)
	if err != nil { return nil, fmt.Errorf("goheadless: invalid GSUB ChainContextSubst lookahead ClassDef: %w", err) }
	type tableRange struct { start, end int; name string }
	ranges := []tableRange{
		{coverageOffset, coverageOffset+coverageLength, "Coverage"},
		{backtrackOffset, backtrackOffset+backtrackLength, "backtrack ClassDef"},
		{inputOffset, inputOffset+inputLength, "input ClassDef"},
		{lookaheadOffset, lookaheadOffset+lookaheadLength, "lookahead ClassDef"},
	}
	sort.Slice(ranges, func(i,j int) bool { return ranges[i].start < ranges[j].start })
	for i := 1; i < len(ranges); i++ {
		// OpenType offsets may alias one immutable Coverage/ClassDef table.
		// Exact range aliases are safe; partial overlaps remain malformed.
		if ranges[i].start < ranges[i-1].end &&
			(ranges[i].start != ranges[i-1].start || ranges[i].end != ranges[i-1].end) {
			return nil, fmt.Errorf(
				"goheadless: overlapping GSUB ChainContextSubst format 2 %s [%d,%d) and %s [%d,%d)",
				ranges[i-1].name, ranges[i-1].start, ranges[i-1].end,
				ranges[i].name, ranges[i].start, ranges[i].end,
			)
		}
	}
	parseChainClassDef := func(offset int) ([]uint16, error) {
		table := data[offset:]
		classes := make([]uint16, int(glyphCount))
		switch binary.BigEndian.Uint16(table[:2]) {
		case 1:
			if len(table) < 6 { return nil, errors.New("truncated ClassDef format 1") }
			start := int(binary.BigEndian.Uint16(table[2:4]))
			count := int(binary.BigEndian.Uint16(table[4:6]))
			if start > int(glyphCount) || count > int(glyphCount)-start || count > (len(table)-6)/2 {
				return nil, errors.New("ClassDef format 1 glyph range out of bounds")
			}
			for i := 0; i < count; i++ { classes[start+i] = binary.BigEndian.Uint16(table[6+i*2:]) }
		case 2:
			if len(table) < 4 { return nil, errors.New("truncated ClassDef format 2") }
			count := int(binary.BigEndian.Uint16(table[2:4]))
			if count > (len(table)-4)/6 { return nil, errors.New("truncated ClassDef range records") }
			previousEnd := -1
			for i := 0; i < count; i++ {
				record := table[4+i*6:]
				start := int(binary.BigEndian.Uint16(record[0:2]))
				end := int(binary.BigEndian.Uint16(record[2:4]))
				classID := binary.BigEndian.Uint16(record[4:6])
				if start > end || end >= int(glyphCount) || start <= previousEnd {
					return nil, errors.New("invalid or overlapping ClassDef range")
				}
				for glyph := start; glyph <= end; glyph++ { classes[glyph] = classID }
				previousEnd = end
			}
		default:
			return nil, errors.New("unsupported ClassDef format")
		}
		return classes, nil
	}
	backtrackClasses, err := parseChainClassDef(backtrackOffset)
	if err != nil { return nil, fmt.Errorf("goheadless: invalid GSUB ChainContextSubst backtrack ClassDef: %w", err) }
	inputClasses, err := parseChainClassDef(inputOffset)
	if err != nil { return nil, fmt.Errorf("goheadless: invalid GSUB ChainContextSubst input ClassDef: %w", err) }
	// The ClassSet array is indexed by the input class of the first glyph,
	// which is selected by Coverage. ClassDef may assign larger class IDs to
	// other glyphs; those sparse, non-covered classes do not require a slot.
	for _, glyph := range coverage {
		classID := inputClasses[glyph]
		if int(classID) >= classSetCount {
			return nil, fmt.Errorf("goheadless: GSUB ChainContextSubst Coverage glyph %d input class %d exceeds ClassSetCount %d", glyph, classID, classSetCount)
		}
	}
	lookaheadClasses, err := parseChainClassDef(lookaheadOffset)
	if err != nil { return nil, fmt.Errorf("goheadless: invalid GSUB ChainContextSubst lookahead ClassDef: %w", err) }
	classSetOffsets := make([]int, classSetCount)
	orderedSets := make([]int, 0, classSetCount)
	for i := range classSetOffsets {
		offset := int(binary.BigEndian.Uint16(data[12+i*2:]))
		if offset == 0 { continue }
		if offset < headerEnd || offset > len(data)-2 {
			return nil, fmt.Errorf("goheadless: GSUB ChainContextSubst ClassSet %d offset out of bounds", i)
		}
		for _, table := range ranges {
			if offset >= table.start && offset < table.end {
				return nil, fmt.Errorf("goheadless: GSUB ChainContextSubst ClassSet %d overlaps %s", i, table.name)
			}
		}
		classSetOffsets[i] = offset
		orderedSets = append(orderedSets, offset)
	}
	sort.Ints(orderedSets)
	for i := 1; i < len(orderedSets); i++ {
		if orderedSets[i] == orderedSets[i-1] { return nil, errors.New("goheadless: duplicate GSUB ChainContextSubst ClassSet offset") }
	}
	expandClass := func(classes []uint16, classID uint16) []uint16 {
		glyphs := make([]uint16, 0)
		for glyph, class := range classes { if class == classID { glyphs = append(glyphs, uint16(glyph)) } }
		return glyphs
	}
	rules := make([]*openTypeChainContextSubstitutionRule, 0)
	for setIndex, setOffset := range classSetOffsets {
		if setOffset == 0 { continue }
		setEnd := len(data)
		if next := sort.Search(len(orderedSets), func(j int) bool { return orderedSets[j] > setOffset }); next < len(orderedSets) {
			setEnd = orderedSets[next]
		}
		for _, table := range ranges { if table.start > setOffset && table.start < setEnd { setEnd = table.start } }
		setData := data[setOffset:setEnd]
		if len(setData) < 2 { return nil, fmt.Errorf("goheadless: truncated GSUB ChainContextSubst ClassSet %d", setIndex) }
		ruleCount := int(binary.BigEndian.Uint16(setData[:2]))
		if ruleCount > (len(setData)-2)/2 { return nil, fmt.Errorf("goheadless: invalid GSUB ChainContextSubst ClassSet %d rule count", setIndex) }
		header := 2 + ruleCount*2
		offsets := make([]int, ruleCount)
		ordered := make([]int, 0, ruleCount)
		for i := range offsets {
			offset := int(binary.BigEndian.Uint16(setData[2+i*2:]))
			if offset < header || offset > len(setData)-2 { return nil, fmt.Errorf("goheadless: GSUB ChainContextSubst ClassSet %d ClassRule %d offset out of bounds", setIndex, i) }
			offsets[i] = offset
			ordered = append(ordered, offset)
		}
		sort.Ints(ordered)
		for i := 1; i < len(ordered); i++ {
			if ordered[i] == ordered[i-1] { return nil, fmt.Errorf("goheadless: duplicate GSUB ChainContextSubst ClassRule offset") }
		}
		firstGlyphs := make([]uint16, 0)
		for _, glyph := range coverage { if inputClasses[glyph] == uint16(setIndex) { firstGlyphs = append(firstGlyphs, glyph) } }
		for ruleIndex, offset := range offsets {
			end := len(setData)
			if next := sort.Search(len(ordered), func(j int) bool { return ordered[j] > offset }); next < len(ordered) {
				end = ordered[next]
			}
			ruleData := setData[offset:end]
			pos := 0
			readClasses := func(label string, minimum int, classes []uint16) ([][]uint16, error) {
				if pos > len(ruleData)-2 { return nil, fmt.Errorf("goheadless: truncated GSUB ChainContextSubst ClassSet %d ClassRule %d %s count", setIndex, ruleIndex, label) }
				count := int(binary.BigEndian.Uint16(ruleData[pos:]))
				pos += 2
				if count < minimum || count > (len(ruleData)-pos)/2 { return nil, fmt.Errorf("goheadless: invalid GSUB ChainContextSubst ClassSet %d ClassRule %d %s count", setIndex, ruleIndex, label) }
				sets := make([][]uint16, count)
				for i := range sets {
					classID := binary.BigEndian.Uint16(ruleData[pos+i*2:])
					sets[i] = expandClass(classes, classID)
				}
				pos += count*2
				return sets, nil
			}
			backtrack, parseErr := readClasses("backtrack", 0, backtrackClasses)
			if parseErr != nil { return nil, parseErr }
			if pos > len(ruleData)-2 { return nil, fmt.Errorf("goheadless: truncated GSUB ChainContextSubst ClassSet %d ClassRule %d input count", setIndex, ruleIndex) }
			inputGlyphCount := int(binary.BigEndian.Uint16(ruleData[pos:]))
			pos += 2
			if inputGlyphCount < 1 || inputGlyphCount-1 > (len(ruleData)-pos)/2 { return nil, fmt.Errorf("goheadless: invalid GSUB ChainContextSubst ClassSet %d ClassRule %d input count", setIndex, ruleIndex) }
			inputTail := make([][]uint16, inputGlyphCount-1)
			for i := range inputTail {
				classID := binary.BigEndian.Uint16(ruleData[pos+i*2:])
				inputTail[i] = expandClass(inputClasses, classID)
			}
			pos += len(inputTail)*2
			lookahead, parseErr := readClasses("lookahead", 0, lookaheadClasses)
			if parseErr != nil { return nil, parseErr }
			if pos > len(ruleData)-2 { return nil, fmt.Errorf("goheadless: truncated GSUB ChainContextSubst ClassSet %d ClassRule %d SubstLookupRecord count", setIndex, ruleIndex) }
			recordCount := int(binary.BigEndian.Uint16(ruleData[pos:]))
			pos += 2
			if recordCount > (len(ruleData)-pos)/4 { return nil, fmt.Errorf("goheadless: truncated GSUB ChainContextSubst ClassSet %d ClassRule %d SubstLookupRecord array", setIndex, ruleIndex) }
			rule := &openTypeChainContextSubstitutionRule{
				Backtrack: backtrack, Input: make([][]uint16, 1+len(inputTail)),
				Lookahead: lookahead, Records: make([]openTypeSubstitutionLookupRecord, recordCount),
			}
			rule.Input[0] = firstGlyphs
			copy(rule.Input[1:], inputTail)
			for i := range rule.Records {
				at := pos+i*4
				sequenceIndex := binary.BigEndian.Uint16(ruleData[at:])
				lookupIndex := binary.BigEndian.Uint16(ruleData[at+2:])
				if int(sequenceIndex) >= len(rule.Input) { return nil, fmt.Errorf("goheadless: GSUB ChainContextSubst SubstLookupRecord %d sequence index out of range", i) }
				if lookupIndex >= lookupCount { return nil, fmt.Errorf("goheadless: GSUB ChainContextSubst SubstLookupRecord %d lookup index out of range", i) }
				rule.Records[i] = openTypeSubstitutionLookupRecord{SequenceIndex: sequenceIndex, LookupListIndex: lookupIndex}
			}
			if len(firstGlyphs) != 0 {
				rules = append(rules, rule)
			}
		}
	}
	return rules, nil
}

// parseOpenTypeChainContextSubstitutionFormat1 parses GSUB ChainContextSubst Format 1.
func parseOpenTypeChainContextSubstitutionFormat1(data []byte, glyphCount, lookupCount uint16) ([]*openTypeChainContextSubstitutionRule, error) {
	if glyphCount == 0 || len(data) < 6 || binary.BigEndian.Uint16(data[:2]) != 1 {
		return nil, errors.New("goheadless: invalid GSUB ChainContextSubst format 1 subtable")
	}
	coverageOffset := int(binary.BigEndian.Uint16(data[2:4]))
	setCount := int(binary.BigEndian.Uint16(data[4:6]))
	headerEnd := 6 + setCount*2
	if headerEnd > len(data) {
		return nil, errors.New("goheadless: GSUB ChainContextSubst format 1 header out of bounds")
	}
	if coverageOffset < headerEnd || coverageOffset > len(data)-4 {
		return nil, errors.New("goheadless: GSUB ChainContextSubst format 1 Coverage offset out of bounds")
	}
	coverage, err := parseOpenTypeCoverage(data[coverageOffset:], glyphCount)
	if err != nil { return nil, fmt.Errorf("goheadless: invalid GSUB ChainContextSubst format 1 Coverage: %w", err) }
	coverageLength := 4 + len(coverage)*2
	switch binary.BigEndian.Uint16(data[coverageOffset:]) {
	case 1:
	case 2:
		if coverageOffset > len(data)-4 { return nil, errors.New("goheadless: truncated GSUB ChainContextSubst format 1 Coverage header") }
		coverageLength = 4 + int(binary.BigEndian.Uint16(data[coverageOffset+2:]))*6
	default: return nil, errors.New("goheadless: unsupported GSUB ChainContextSubst format 1 Coverage format")
	}
	if coverageLength > len(data)-coverageOffset || len(coverage) != setCount {
		return nil, errors.New("goheadless: GSUB ChainContextSubst format 1 Coverage and RuleSet counts differ or Coverage is truncated")
	}
	setOffsets := make([]int, setCount)
	orderedSets := make([]int, 0, setCount)
	for i := range setOffsets {
		offset := int(binary.BigEndian.Uint16(data[6+i*2:]))
		if offset == 0 { continue }
		if offset < headerEnd || offset > len(data)-2 || (offset >= coverageOffset && offset < coverageOffset+coverageLength) {
			return nil, fmt.Errorf("goheadless: GSUB ChainContextSubst RuleSet %d offset out of bounds", i)
		}
		setOffsets[i] = offset
		orderedSets = append(orderedSets, offset)
	}
	sort.Ints(orderedSets)
	for i := 1; i < len(orderedSets); i++ {
		if orderedSets[i] == orderedSets[i-1] { return nil, errors.New("goheadless: duplicate GSUB ChainContextSubst RuleSet offset") }
	}
	rules := make([]*openTypeChainContextSubstitutionRule, 0)
	for setIndex, setOffset := range setOffsets {
		if setOffset == 0 { continue }
		setEnd := len(data)
		if coverageOffset > setOffset && coverageOffset < setEnd { setEnd = coverageOffset }
		if next := sort.Search(len(orderedSets), func(j int) bool { return orderedSets[j] > setOffset }); next < len(orderedSets) && orderedSets[next] < setEnd {
			setEnd = orderedSets[next]
		}
		setData := data[setOffset:setEnd]
		if len(setData) < 2 { return nil, fmt.Errorf("goheadless: truncated GSUB ChainContextSubst RuleSet %d", setIndex) }
		ruleCount := int(binary.BigEndian.Uint16(setData[:2]))
		if ruleCount > (len(setData)-2)/2 { return nil, fmt.Errorf("goheadless: invalid GSUB ChainContextSubst RuleSet %d rule count", setIndex) }
		header := 2 + ruleCount*2
		offsets := make([]int, ruleCount)
		ordered := make([]int, 0, ruleCount)
		for i := range offsets {
			offset := int(binary.BigEndian.Uint16(setData[2+i*2:]))
			if offset < header || offset > len(setData)-2 { return nil, fmt.Errorf("goheadless: GSUB ChainContextSubst RuleSet %d Rule %d offset out of bounds", setIndex, i) }
			offsets[i] = offset
			ordered = append(ordered, offset)
		}
		sort.Ints(ordered)
		for i := 1; i < len(ordered); i++ {
			if ordered[i] == ordered[i-1] { return nil, fmt.Errorf("goheadless: duplicate GSUB ChainContextSubst RuleSet %d Rule offset", setIndex) }
		}
		for ruleIndex, offset := range offsets {
			end := len(setData)
			if next := sort.Search(len(ordered), func(j int) bool { return ordered[j] > offset }); next < len(ordered) {
				end = ordered[next]
			}
			ruleData := setData[offset:end]
			pos := 0
			readGlyphs := func(label string, minimum int) ([]uint16, error) {
				if pos > len(ruleData)-2 { return nil, fmt.Errorf("goheadless: truncated GSUB ChainContextSubst RuleSet %d Rule %d %s count", setIndex, ruleIndex, label) }
				count := int(binary.BigEndian.Uint16(ruleData[pos:]))
				pos += 2
				if count < minimum || count > (len(ruleData)-pos)/2 { return nil, fmt.Errorf("goheadless: invalid GSUB ChainContextSubst RuleSet %d Rule %d %s count", setIndex, ruleIndex, label) }
				glyphs := make([]uint16, count)
				for i := range glyphs {
					glyphs[i] = binary.BigEndian.Uint16(ruleData[pos+i*2:])
					if glyphs[i] >= glyphCount { return nil, fmt.Errorf("goheadless: GSUB ChainContextSubst RuleSet %d Rule %d %s glyph out of range", setIndex, ruleIndex, label) }
				}
				pos += count*2
				return glyphs, nil
			}
			backtrack, parseErr := readGlyphs("backtrack", 0)
			if parseErr != nil { return nil, parseErr }
			if pos > len(ruleData)-2 { return nil, fmt.Errorf("goheadless: truncated GSUB ChainContextSubst RuleSet %d Rule %d input count", setIndex, ruleIndex) }
			inputGlyphCount := int(binary.BigEndian.Uint16(ruleData[pos:]))
			pos += 2
			if inputGlyphCount < 1 || inputGlyphCount-1 > (len(ruleData)-pos)/2 { return nil, fmt.Errorf("goheadless: invalid GSUB ChainContextSubst RuleSet %d Rule %d input count", setIndex, ruleIndex) }
			inputTail := make([]uint16, inputGlyphCount-1)
			for i := range inputTail {
				inputTail[i] = binary.BigEndian.Uint16(ruleData[pos+i*2:])
				if inputTail[i] >= glyphCount { return nil, fmt.Errorf("goheadless: GSUB ChainContextSubst RuleSet %d Rule %d input glyph out of range", setIndex, ruleIndex) }
			}
			pos += len(inputTail)*2
			lookahead, parseErr := readGlyphs("lookahead", 0)
			if parseErr != nil { return nil, parseErr }
			if pos > len(ruleData)-2 { return nil, fmt.Errorf("goheadless: truncated GSUB ChainContextSubst RuleSet %d Rule %d SubstLookupRecord count", setIndex, ruleIndex) }
			recordCount := int(binary.BigEndian.Uint16(ruleData[pos:]))
			pos += 2
			if recordCount > (len(ruleData)-pos)/4 { return nil, fmt.Errorf("goheadless: truncated GSUB ChainContextSubst RuleSet %d Rule %d SubstLookupRecord array", setIndex, ruleIndex) }
			rule := &openTypeChainContextSubstitutionRule{
				Backtrack: make([][]uint16, len(backtrack)), Input: make([][]uint16, 1+len(inputTail)),
				Lookahead: make([][]uint16, len(lookahead)), Records: make([]openTypeSubstitutionLookupRecord, recordCount),
			}
			for i, glyph := range backtrack { rule.Backtrack[i] = []uint16{glyph} }
			rule.Input[0] = []uint16{coverage[setIndex]}
			for i, glyph := range inputTail { rule.Input[i+1] = []uint16{glyph} }
			for i, glyph := range lookahead { rule.Lookahead[i] = []uint16{glyph} }
			for i := range rule.Records {
				at := pos+i*4
				sequenceIndex := binary.BigEndian.Uint16(ruleData[at:])
				lookupIndex := binary.BigEndian.Uint16(ruleData[at+2:])
				if int(sequenceIndex) >= len(rule.Input) { return nil, fmt.Errorf("goheadless: GSUB ChainContextSubst SubstLookupRecord %d sequence index out of range", i) }
				if lookupIndex >= lookupCount { return nil, fmt.Errorf("goheadless: GSUB ChainContextSubst SubstLookupRecord %d lookup index out of range", i) }
				rule.Records[i] = openTypeSubstitutionLookupRecord{SequenceIndex: sequenceIndex, LookupListIndex: lookupIndex}
			}
			rules = append(rules, rule)
		}
	}
	return rules, nil
}

// parseOpenTypeContextSubstitutionFormat3 parses GSUB ContextSubst Format 3.
// Coverage offsets are relative to the subtable and may alias one another.
// Lookup execution and glyph traversal are intentionally handled separately.
func parseOpenTypeContextSubstitutionFormat3(data []byte, glyphCount, lookupCount uint16) (*openTypeContextSubstitutionRule, error) {
	if glyphCount == 0 || len(data) < 6 {
		return nil, errors.New("goheadless: invalid GSUB ContextSubst format 3 subtable")
	}
	if binary.BigEndian.Uint16(data[0:2]) != 3 {
		return nil, errors.New("goheadless: unsupported GSUB ContextSubst format")
	}
	inputCount := int(binary.BigEndian.Uint16(data[2:4]))
	recordCount := int(binary.BigEndian.Uint16(data[4:6]))
	if inputCount == 0 || inputCount > (len(data)-6)/2 {
		return nil, errors.New("goheadless: invalid GSUB ContextSubst input count")
	}
	headerEnd := 6 + inputCount*2
	if recordCount > (len(data)-headerEnd)/4 {
		return nil, errors.New("goheadless: truncated GSUB SubstLookupRecord array")
	}
	recordEnd := headerEnd + recordCount*4
	offsets := make([]int, inputCount)
	for i := range offsets {
		offsets[i] = int(binary.BigEndian.Uint16(data[6+i*2:]))
		if offsets[i] < recordEnd || offsets[i] > len(data)-4 {
			return nil, fmt.Errorf("goheadless: GSUB ContextSubst Coverage %d offset out of bounds", i)
		}
	}
	ordered := append([]int(nil), offsets...)
	sort.Ints(ordered)
	rule := &openTypeContextSubstitutionRule{
		Input: make([][]uint16, inputCount),
		Records: make([]openTypeSubstitutionLookupRecord, recordCount),
	}
	for i, offset := range offsets {
		end := len(data)
		if next := sort.Search(len(ordered), func(j int) bool { return ordered[j] > offset }); next < len(ordered) {
			end = ordered[next]
		}
		coverage, err := parseOpenTypeCoverage(data[offset:end], glyphCount)
		if err != nil {
			return nil, fmt.Errorf("goheadless: invalid GSUB ContextSubst Coverage %d: %w", i, err)
		}
		if len(coverage) == 0 {
			return nil, fmt.Errorf("goheadless: GSUB ContextSubst Coverage %d is empty", i)
		}
		rule.Input[i] = coverage
	}
	for i := 0; i < recordCount; i++ {
		at := headerEnd + i*4
		sequenceIndex := binary.BigEndian.Uint16(data[at:])
		lookupIndex := binary.BigEndian.Uint16(data[at+2:])
		if int(sequenceIndex) >= inputCount {
			return nil, fmt.Errorf("goheadless: GSUB SubstLookupRecord %d sequence index out of range", i)
		}
		if lookupIndex >= lookupCount {
			return nil, fmt.Errorf("goheadless: GSUB SubstLookupRecord %d lookup index out of range", i)
		}
		rule.Records[i] = openTypeSubstitutionLookupRecord{SequenceIndex: sequenceIndex, LookupListIndex: lookupIndex}
	}
	return rule, nil
}


// parseOpenTypeContextSubstitutionFormat1 parses GSUB ContextSubst Format 1.
// RuleSet offsets are relative to the subtable; SubRule offsets are relative
// to their containing RuleSet. The result is normalized to the same ordered
// coverage-based rule representation used by ContextSubst Format 3.
func parseOpenTypeContextSubstitutionFormat1(data []byte, glyphCount, lookupCount uint16) ([]*openTypeContextSubstitutionRule, error) {
	if glyphCount == 0 || len(data) < 8 || binary.BigEndian.Uint16(data[0:2]) != 1 {
		return nil, errors.New("goheadless: invalid GSUB ContextSubst format 1 subtable")
	}
	coverageOffset := int(binary.BigEndian.Uint16(data[2:4]))
	ruleSetCount := int(binary.BigEndian.Uint16(data[4:6]))
	headerEnd := 6 + ruleSetCount*2
	if headerEnd > len(data) || coverageOffset < headerEnd || coverageOffset > len(data)-4 {
		return nil, errors.New("goheadless: GSUB ContextSubst format 1 offsets or RuleSet count out of bounds")
	}
	coverage, err := parseOpenTypeCoverage(data[coverageOffset:], glyphCount)
	if err != nil {
		return nil, fmt.Errorf("goheadless: invalid GSUB ContextSubst format 1 Coverage: %w", err)
	}
	if len(coverage) != ruleSetCount {
		return nil, errors.New("goheadless: GSUB ContextSubst format 1 RuleSet count does not match Coverage")
	}
	coverageLength := 4 + len(coverage)*2
	switch binary.BigEndian.Uint16(data[coverageOffset:]) {
	case 1:
		// Coverage Format 1 stores one uint16 glyph ID per entry.
	case 2:
		coverageLength = 4 + len(coverage)*6
	default:
		return nil, errors.New("goheadless: unsupported GSUB ContextSubst format 1 Coverage format")
	}
	if coverageLength > len(data)-coverageOffset {
		return nil, errors.New("goheadless: truncated GSUB ContextSubst format 1 Coverage")
	}
	coverageEnd := coverageOffset + coverageLength
	ruleSetOffsets := make([]int, ruleSetCount)
	orderedRuleSets := make([]int, 0, ruleSetCount)
	for i := range ruleSetOffsets {
		offset := int(binary.BigEndian.Uint16(data[6+i*2:]))
		if offset == 0 {
			continue
		}
		if offset < headerEnd || offset > len(data)-2 || (offset >= coverageOffset && offset < coverageEnd) {
			return nil, fmt.Errorf("goheadless: GSUB ContextSubst RuleSet %d offset out of bounds", i)
		}
		ruleSetOffsets[i] = offset
		orderedRuleSets = append(orderedRuleSets, offset)
	}
	sort.Ints(orderedRuleSets)
	for i := 1; i < len(orderedRuleSets); i++ {
		if orderedRuleSets[i] == orderedRuleSets[i-1] {
			return nil, errors.New("goheadless: duplicate GSUB ContextSubst RuleSet offset")
		}
	}
	rules := make([]*openTypeContextSubstitutionRule, 0)
	for setIndex, setOffset := range ruleSetOffsets {
		if setOffset == 0 {
			continue
		}
		setEnd := len(data)
		if coverageOffset > setOffset { setEnd = coverageOffset }
		if next := sort.Search(len(orderedRuleSets), func(j int) bool { return orderedRuleSets[j] > setOffset }); next < len(orderedRuleSets) && orderedRuleSets[next] < setEnd {
			setEnd = orderedRuleSets[next]
		}
		if setEnd-setOffset < 2 {
			return nil, fmt.Errorf("goheadless: truncated GSUB ContextSubst RuleSet %d", setIndex)
		}
		setData := data[setOffset:setEnd]
		ruleCount := int(binary.BigEndian.Uint16(setData[0:2]))
		if ruleCount > (len(setData)-2)/2 {
			return nil, fmt.Errorf("goheadless: invalid GSUB ContextSubst RuleSet %d rule count", setIndex)
		}
		ruleHeaderEnd := 2 + ruleCount*2
		offsets := make([]int, ruleCount)
		ordered := make([]int, ruleCount)
		for i := range offsets {
			offsets[i] = int(binary.BigEndian.Uint16(setData[2+i*2:]))
			if offsets[i] < ruleHeaderEnd || offsets[i] > len(setData)-4 {
				return nil, fmt.Errorf("goheadless: GSUB ContextSubst RuleSet %d Rule %d offset out of bounds", setIndex, i)
			}
			ordered[i] = offsets[i]
		}
		sort.Ints(ordered)
		for i := 1; i < len(ordered); i++ {
			if ordered[i] == ordered[i-1] {
				return nil, fmt.Errorf("goheadless: duplicate GSUB ContextSubst RuleSet %d Rule offset", setIndex)
			}
		}
		for ruleIndex, offset := range offsets {
			ruleEnd := len(setData)
			if next := sort.Search(len(ordered), func(j int) bool { return ordered[j] > offset }); next < len(ordered) && ordered[next] < ruleEnd {
				ruleEnd = ordered[next]
			}
			ruleData := setData[offset:ruleEnd]
			if len(ruleData) < 4 {
				return nil, fmt.Errorf("goheadless: truncated GSUB ContextSubst RuleSet %d Rule %d", setIndex, ruleIndex)
			}
			inputCount := int(binary.BigEndian.Uint16(ruleData[0:2]))
			recordCount := int(binary.BigEndian.Uint16(ruleData[2:4]))
			if inputCount < 1 || inputCount > 1+(len(ruleData)-4)/2 {
				return nil, fmt.Errorf("goheadless: invalid GSUB ContextSubst RuleSet %d Rule %d input count", setIndex, ruleIndex)
			}
			inputEnd := 4 + (inputCount-1)*2
			if recordCount > (len(ruleData)-inputEnd)/4 {
				return nil, fmt.Errorf("goheadless: truncated GSUB ContextSubst SubstLookupRecord array")
			}
			rule := &openTypeContextSubstitutionRule{
				Input: make([][]uint16, inputCount),
				Records: make([]openTypeSubstitutionLookupRecord, recordCount),
			}
			rule.Input[0] = []uint16{coverage[setIndex]}
			for i := 1; i < inputCount; i++ {
				glyph := binary.BigEndian.Uint16(ruleData[4+(i-1)*2:])
				if glyph >= glyphCount {
					return nil, fmt.Errorf("goheadless: GSUB ContextSubst RuleSet %d Rule %d input glyph out of range", setIndex, ruleIndex)
				}
				rule.Input[i] = []uint16{glyph}
			}
			for i := 0; i < recordCount; i++ {
				at := inputEnd + i*4
				sequenceIndex := binary.BigEndian.Uint16(ruleData[at:])
				lookupIndex := binary.BigEndian.Uint16(ruleData[at+2:])
				if int(sequenceIndex) >= inputCount {
					return nil, fmt.Errorf("goheadless: GSUB SubstLookupRecord %d sequence index out of range", i)
				}
				if lookupIndex >= lookupCount {
					return nil, fmt.Errorf("goheadless: GSUB SubstLookupRecord %d lookup index out of range", i)
				}
				rule.Records[i] = openTypeSubstitutionLookupRecord{SequenceIndex: sequenceIndex, LookupListIndex: lookupIndex}
			}
			rules = append(rules, rule)
		}
	}
	return rules, nil
}


// parseOpenTypeClassDefinition expands an OpenType ClassDef table into a
// glyph-indexed class array. Glyphs not explicitly assigned belong to class 0.
// parseOpenTypeContextSubstitutionFormat2 parses GSUB ContextSubst Format 2.
// Class-based input sets are expanded into glyph sets for the shared executor.
func parseOpenTypeContextSubstitutionFormat2(data []byte, glyphCount, lookupCount uint16) ([]*openTypeContextSubstitutionRule, error) {
	if glyphCount == 0 || len(data) < 8 || binary.BigEndian.Uint16(data[:2]) != 2 {
		return nil, errors.New("goheadless: invalid GSUB ContextSubst format 2 subtable")
	}
	coverageOffset := int(binary.BigEndian.Uint16(data[2:4]))
	classDefOffset := int(binary.BigEndian.Uint16(data[4:6]))
	classSetCount := int(binary.BigEndian.Uint16(data[6:8]))
	headerEnd := 8 + classSetCount*2
	if headerEnd > len(data) || coverageOffset < headerEnd || coverageOffset > len(data)-4 || classDefOffset < headerEnd || classDefOffset > len(data)-4 {
		return nil, errors.New("goheadless: GSUB ContextSubst format 2 offsets or ClassSet count out of bounds")
	}
	coverage, err := parseOpenTypeCoverage(data[coverageOffset:], glyphCount)
	if err != nil { return nil, fmt.Errorf("goheadless: invalid GSUB ContextSubst format 2 Coverage: %w", err) }
	coverageLength := 4 + len(coverage)*2
	switch binary.BigEndian.Uint16(data[coverageOffset:]) {
	case 1:
	case 2: coverageLength = 4 + len(coverage)*6
	default: return nil, errors.New("goheadless: unsupported GSUB ContextSubst format 2 Coverage format")
	}
	if coverageLength > len(data)-coverageOffset { return nil, errors.New("goheadless: truncated GSUB ContextSubst format 2 Coverage") }
	classDef, err := parseOpenTypeClassDefinition(data, classDefOffset, glyphCount, uint16(classSetCount))
	if err != nil { return nil, fmt.Errorf("goheadless: invalid GSUB ContextSubst ClassDef: %w", err) }
	classSetOffsets := make([]int, classSetCount)
	orderedSets := make([]int, 0, classSetCount)
	for i := range classSetOffsets {
		offset := int(binary.BigEndian.Uint16(data[8+i*2:]))
		if offset == 0 { continue }
		if offset < headerEnd || offset > len(data)-2 || (offset >= coverageOffset && offset < coverageOffset+coverageLength) || offset == classDefOffset {
			return nil, fmt.Errorf("goheadless: GSUB ContextSubst ClassSet %d offset out of bounds", i)
		}
		classSetOffsets[i] = offset
		orderedSets = append(orderedSets, offset)
	}
	sort.Ints(orderedSets)
	for i := 1; i < len(orderedSets); i++ {
		if orderedSets[i] == orderedSets[i-1] { return nil, errors.New("goheadless: duplicate GSUB ContextSubst ClassSet offset") }
	}
	rules := make([]*openTypeContextSubstitutionRule, 0)
	for setIndex, setOffset := range classSetOffsets {
		if setOffset == 0 { continue }
		setEnd := len(data)
		if next := sort.Search(len(orderedSets), func(j int) bool { return orderedSets[j] > setOffset }); next < len(orderedSets) {
			setEnd = orderedSets[next]
		}
		for _, boundary := range []int{coverageOffset, classDefOffset} { if boundary > setOffset && boundary < setEnd { setEnd = boundary } }
		if setEnd-setOffset < 2 { return nil, fmt.Errorf("goheadless: truncated GSUB ContextSubst ClassSet %d", setIndex) }
		setData := data[setOffset:setEnd]
		ruleCount := int(binary.BigEndian.Uint16(setData[:2]))
		if ruleCount > (len(setData)-2)/2 { return nil, fmt.Errorf("goheadless: invalid GSUB ContextSubst ClassSet %d rule count", setIndex) }
		header := 2+ruleCount*2
		offsets := make([]int, ruleCount)
		ordered := make([]int, ruleCount)
		for i := range offsets {
			offsets[i] = int(binary.BigEndian.Uint16(setData[2+i*2:]))
			if offsets[i] < header || offsets[i] > len(setData)-4 { return nil, fmt.Errorf("goheadless: GSUB ContextSubst ClassSet %d ClassRule %d offset out of bounds", setIndex, i) }
			ordered[i] = offsets[i]
		}
		sort.Ints(ordered)
		for i := 1; i < len(ordered); i++ { if ordered[i] == ordered[i-1] { return nil, errors.New("goheadless: duplicate GSUB ContextSubst ClassRule offset") } }
		firstGlyphs := make([]uint16, 0)
		for _, glyph := range coverage { if classDef[glyph] == uint16(setIndex) { firstGlyphs = append(firstGlyphs, glyph) } }
		if len(firstGlyphs) == 0 { continue }
		for ruleIndex, offset := range offsets {
			end := len(setData)
			if next := sort.Search(len(ordered), func(j int) bool { return ordered[j] > offset }); next < len(ordered) {
				end = ordered[next]
			}
			ruleData := setData[offset:end]
			if len(ruleData) < 4 { return nil, fmt.Errorf("goheadless: truncated GSUB ContextSubst ClassSet %d ClassRule %d", setIndex, ruleIndex) }
			inputCount := int(binary.BigEndian.Uint16(ruleData[:2]))
			recordCount := int(binary.BigEndian.Uint16(ruleData[2:4]))
			if inputCount < 1 || inputCount > 1+(len(ruleData)-4)/2 { return nil, fmt.Errorf("goheadless: invalid GSUB ContextSubst ClassRule input count") }
			inputEnd := 4+(inputCount-1)*2
			if recordCount > (len(ruleData)-inputEnd)/4 { return nil, errors.New("goheadless: truncated GSUB SubstLookupRecord array") }
			rule := &openTypeContextSubstitutionRule{Input: make([][]uint16,inputCount), Records: make([]openTypeSubstitutionLookupRecord,recordCount)}
			rule.Input[0] = firstGlyphs
			for i := 1; i < inputCount; i++ {
				classID := binary.BigEndian.Uint16(ruleData[4+(i-1)*2:])
				glyphs := make([]uint16,0)
				for glyph, class := range classDef { if class == classID { glyphs = append(glyphs,uint16(glyph)) } }
				if len(glyphs)==0 { return nil, fmt.Errorf("goheadless: GSUB ContextSubst ClassRule references empty class %d",classID) }
				rule.Input[i]=glyphs
			}
			for i:=0;i<recordCount;i++ {
				at:=inputEnd+i*4
				sequenceIndex:=binary.BigEndian.Uint16(ruleData[at:])
				lookupIndex:=binary.BigEndian.Uint16(ruleData[at+2:])
				if int(sequenceIndex)>=inputCount { return nil, errors.New("goheadless: GSUB SubstLookupRecord sequence index out of range") }
				if lookupIndex>=lookupCount { return nil, errors.New("goheadless: GSUB SubstLookupRecord lookup index out of range") }
				rule.Records[i]=openTypeSubstitutionLookupRecord{SequenceIndex:sequenceIndex,LookupListIndex:lookupIndex}
			}
			rules=append(rules,rule)
		}
	}
	return rules,nil
}


// openTypeSingleSubstitutionLookup stores ordered GSUB type-1 subtables.
// A lookup applies the first subtable whose Coverage contains the glyph.
type openTypeSingleSubstitutionLookup []map[uint16]uint16

// parseOpenTypeSingleSubstitutionSubtable parses GSUB SingleSubst formats 1
// and 2. All output glyph IDs are checked against the font's maxp glyph count.
func parseOpenTypeSingleSubstitutionSubtable(data []byte, glyphCount uint16) (map[uint16]uint16, error) {
	if glyphCount == 0 || len(data) < 6 {
		return nil, errors.New("goheadless: invalid GSUB single substitution subtable")
	}
	format := binary.BigEndian.Uint16(data[0:2])
	coverageOffset := int(binary.BigEndian.Uint16(data[2:4]))
	minimumCoverageOffset := 6
	if format == 2 { minimumCoverageOffset = 6 + int(binary.BigEndian.Uint16(data[4:6]))*2 }
	if coverageOffset < minimumCoverageOffset || coverageOffset > len(data)-4 {
		return nil, errors.New("goheadless: GSUB single substitution Coverage offset out of bounds")
	}
	coverage, err := parseOpenTypeCoverage(data[coverageOffset:], glyphCount)
	if err != nil {
		return nil, fmt.Errorf("goheadless: invalid GSUB single substitution Coverage: %w", err)
	}
	result := make(map[uint16]uint16, len(coverage))
	switch format {
	case 1:
		delta := int16(binary.BigEndian.Uint16(data[4:6]))
		for _, glyph := range coverage {
			output := uint16(int32(glyph) + int32(delta))
			if output >= glyphCount {
				return nil, errors.New("goheadless: GSUB single substitution output glyph out of range")
			}
			result[glyph] = output
		}
	case 2:
		if len(data) < 6 {
			return nil, errors.New("goheadless: truncated GSUB single substitution format 2")
		}
		count := int(binary.BigEndian.Uint16(data[4:6]))
		if count != len(coverage) || count > (coverageOffset-6)/2 {
			return nil, errors.New("goheadless: invalid GSUB single substitution substitute count")
		}
		for i, input := range coverage {
			output := binary.BigEndian.Uint16(data[6+i*2:])
			if output >= glyphCount {
				return nil, errors.New("goheadless: GSUB single substitution output glyph out of range")
			}
			result[input] = output
		}
	default:
		return nil, errors.New("goheadless: unsupported GSUB single substitution format")
	}
	return result, nil
}


// parseOpenTypeAlternateSubstitutionSubtable parses GSUB AlternateSubst Format 1.
// Coverage and AlternateSet offsets are relative to the subtable start; every
// payload is bounded by the next sibling structure.
func parseOpenTypeAlternateSubstitutionSubtable(data []byte, glyphCount uint16) (map[uint16][]uint16, error) {
	if glyphCount == 0 || len(data) < 6 || binary.BigEndian.Uint16(data[:2]) != 1 {
		return nil, errors.New("goheadless: invalid GSUB alternate substitution format 1 subtable")
	}
	coverageOffset := int(binary.BigEndian.Uint16(data[2:4]))
	setCount := int(binary.BigEndian.Uint16(data[4:6]))
	headerEnd := 6 + setCount*2
	if headerEnd > len(data) || coverageOffset < headerEnd || coverageOffset > len(data)-4 {
		return nil, errors.New("goheadless: GSUB alternate substitution header or Coverage offset out of bounds")
	}
	offsets := make([]int, setCount)
	for i := range offsets {
		offsets[i] = int(binary.BigEndian.Uint16(data[6+i*2:]))
		if offsets[i] < headerEnd || offsets[i] > len(data)-2 {
			return nil, fmt.Errorf("goheadless: GSUB AlternateSet %d offset out of bounds", i)
		}
	}
	boundaries := append([]int{coverageOffset}, offsets...)
	sort.Ints(boundaries)
	for i := 1; i < len(boundaries); i++ {
		if boundaries[i] == boundaries[i-1] {
			return nil, errors.New("goheadless: duplicate GSUB alternate substitution structure offset")
		}
	}
	bounded := func(start int) []byte {
		end := len(data)
		if next := sort.Search(len(boundaries), func(i int) bool { return boundaries[i] > start }); next < len(boundaries) {
			end = boundaries[next]
		}
		return data[start:end]
	}
	coverage, err := parseOpenTypeCoverage(bounded(coverageOffset), glyphCount)
	if err != nil {
		return nil, fmt.Errorf("goheadless: invalid GSUB alternate substitution Coverage: %w", err)
	}
	if len(coverage) != setCount {
		return nil, errors.New("goheadless: GSUB alternate substitution Coverage and AlternateSet counts differ")
	}
	result := make(map[uint16][]uint16, setCount)
	for i, offset := range offsets {
		set := bounded(offset)
		if len(set) < 2 {
			return nil, fmt.Errorf("goheadless: truncated GSUB AlternateSet %d", i)
		}
		count := int(binary.BigEndian.Uint16(set[:2]))
		if count == 0 || count > (len(set)-2)/2 {
			return nil, fmt.Errorf("goheadless: invalid or truncated GSUB AlternateSet %d", i)
		}
		alternates := make([]uint16, count)
		for j := range alternates {
			glyph := binary.BigEndian.Uint16(set[2+j*2:])
			if glyph >= glyphCount {
				return nil, fmt.Errorf("goheadless: GSUB AlternateSet %d glyph %d out of range", i, glyph)
			}
			alternates[j] = glyph
		}
		result[coverage[i]] = alternates
	}
	return result, nil
}

// openTypeReverseChainSingleSubstitutionRule is one GSUB Lookup Type 8
// rule. Backtrack coverages are stored nearest-first as required by OpenType.

type openTypeReverseChainSingleSubstitutionRule struct {
	Backtrack  [][]uint16
	Input      map[uint16]uint16
	Lookahead  [][]uint16
}

// parseOpenTypeReverseChainSingleSubstitutionSubtable parses GSUB
// ReverseChainSingleSubst Format 1. Every Coverage offset is relative to the
// subtable start and each nested Coverage is bounded by its next sibling.
func parseOpenTypeReverseChainSingleSubstitutionSubtable(data []byte, glyphCount uint16) (*openTypeReverseChainSingleSubstitutionRule, error) {
	if glyphCount == 0 || len(data) < 14 || binary.BigEndian.Uint16(data[:2]) != 1 {
		return nil, errors.New("goheadless: invalid GSUB reverse-chain single substitution format 1 subtable")
	}
	coverageOffset := int(binary.BigEndian.Uint16(data[2:4]))
	backtrackCount := int(binary.BigEndian.Uint16(data[4:6]))
	backtrackHeaderEnd := 6 + backtrackCount*2
	if backtrackHeaderEnd > len(data)-2 {
		return nil, errors.New("goheadless: truncated GSUB reverse-chain backtrack Coverage offsets")
	}
	lookaheadCountAt := backtrackHeaderEnd
	lookaheadCount := int(binary.BigEndian.Uint16(data[lookaheadCountAt:]))
	lookaheadHeaderEnd := lookaheadCountAt + 2 + lookaheadCount*2
	if lookaheadHeaderEnd > len(data)-2 {
		return nil, errors.New("goheadless: truncated GSUB reverse-chain lookahead Coverage offsets")
	}
	glyphCountAt := lookaheadHeaderEnd
	substituteCount := int(binary.BigEndian.Uint16(data[glyphCountAt:]))
	headerEnd := glyphCountAt + 2 + substituteCount*2
	if substituteCount == 0 || substituteCount > (len(data)-glyphCountAt-2)/2 || headerEnd > len(data) {
		return nil, errors.New("goheadless: invalid or truncated GSUB reverse-chain substitute array")
	}
	if coverageOffset < headerEnd || coverageOffset > len(data)-4 {
		return nil, errors.New("goheadless: GSUB reverse-chain input Coverage offset out of bounds")
	}
	backtrackOffsets := make([]int, backtrackCount)
	for i := range backtrackOffsets {
		backtrackOffsets[i] = int(binary.BigEndian.Uint16(data[6+i*2:]))
	}
	lookaheadOffsets := make([]int, lookaheadCount)
	for i := range lookaheadOffsets {
		lookaheadOffsets[i] = int(binary.BigEndian.Uint16(data[lookaheadCountAt+2+i*2:]))
	}
	allOffsets := make([]int, 0, 1+backtrackCount+lookaheadCount)
	allOffsets = append(allOffsets, coverageOffset)
	allOffsets = append(allOffsets, backtrackOffsets...)
	allOffsets = append(allOffsets, lookaheadOffsets...)
	for _, offset := range allOffsets {
		if offset < headerEnd || offset > len(data)-4 {
			return nil, errors.New("goheadless: GSUB reverse-chain Coverage offset out of bounds")
		}
	}
	orderedOffsets := append([]int(nil), allOffsets...)
	sort.Ints(orderedOffsets)
	for i := 1; i < len(orderedOffsets); i++ {
		if orderedOffsets[i] == orderedOffsets[i-1] {
			return nil, errors.New("goheadless: duplicate GSUB reverse-chain Coverage offset")
		}
	}
	coverageEnd := func(offset int) (int, error) {
		end := len(data)
		if next := sort.Search(len(orderedOffsets), func(j int) bool { return orderedOffsets[j] > offset }); next < len(orderedOffsets) {
			end = orderedOffsets[next]
		}
		if end-offset < 4 { return 0, errors.New("goheadless: truncated GSUB reverse-chain Coverage header") }
		count := int(binary.BigEndian.Uint16(data[offset+2:]))
		switch binary.BigEndian.Uint16(data[offset:]) {
		case 1:
			if count > (end-offset-4)/2 { return 0, errors.New("goheadless: truncated GSUB reverse-chain Coverage glyph array") }
			return 4+count*2, nil
		case 2:
			if count > (end-offset-4)/6 { return 0, errors.New("goheadless: truncated GSUB reverse-chain Coverage range array") }
			return 4+count*6, nil
		default:
			return 0, errors.New("goheadless: unsupported GSUB reverse-chain Coverage format")
		}
	}
	parseCoverage := func(offset int) ([]uint16, error) {
		length, err := coverageEnd(offset)
		if err != nil { return nil, err }
		coverage, err := parseOpenTypeCoverage(data[offset:offset+length], glyphCount)
		if err != nil { return nil, err }
		return coverage, nil
	}
	inputCoverage, err := parseCoverage(coverageOffset)
	if err != nil { return nil, fmt.Errorf("goheadless: invalid GSUB reverse-chain input Coverage: %w", err) }
	if len(inputCoverage) != substituteCount {
		return nil, errors.New("goheadless: GSUB reverse-chain substitute count does not match input Coverage")
	}
	rule := &openTypeReverseChainSingleSubstitutionRule{
		Backtrack: make([][]uint16, backtrackCount),
		Input: make(map[uint16]uint16, substituteCount),
		Lookahead: make([][]uint16, lookaheadCount),
	}
	for i, input := range inputCoverage {
		output := binary.BigEndian.Uint16(data[glyphCountAt+2+i*2:])
		if output >= glyphCount {
			return nil, fmt.Errorf("goheadless: GSUB reverse-chain output glyph %d out of range", output)
		}
		rule.Input[input] = output
	}
	for i, offset := range backtrackOffsets {
		coverage, parseErr := parseCoverage(offset)
		if parseErr != nil { return nil, fmt.Errorf("goheadless: invalid GSUB reverse-chain backtrack Coverage %d: %w", i, parseErr) }
		rule.Backtrack[i] = coverage
	}
	for i, offset := range lookaheadOffsets {
		coverage, parseErr := parseCoverage(offset)
		if parseErr != nil { return nil, fmt.Errorf("goheadless: invalid GSUB reverse-chain lookahead Coverage %d: %w", i, parseErr) }
		rule.Lookahead[i] = coverage
	}
	return rule, nil
}

// parseOpenTypeMultipleSubstitutionSubtable parses GSUB MultipleSubst Format 1 with Coverage Format 1 or 2.
// Sequence offsets and Coverage offsets are relative to the subtable start.
func parseOpenTypeMultipleSubstitutionSubtable(data []byte, glyphCount uint16) (map[uint16][]uint16, error) {
	if glyphCount == 0 || len(data) < 6 || binary.BigEndian.Uint16(data[0:2]) != 1 {
		return nil, errors.New("goheadless: invalid GSUB multiple substitution format 1 subtable")
	}
	coverageOffset := int(binary.BigEndian.Uint16(data[2:4]))
	sequenceCount := int(binary.BigEndian.Uint16(data[4:6]))
	headerEnd := 6 + sequenceCount*2
	if sequenceCount == 0 || headerEnd > len(data) || coverageOffset < headerEnd || coverageOffset > len(data)-4 {
		return nil, errors.New("goheadless: GSUB multiple substitution offsets or sequence count out of bounds")
	}
	coverage, err := parseOpenTypeCoverage(data[coverageOffset:], glyphCount)
	if err != nil {
		return nil, fmt.Errorf("goheadless: invalid GSUB multiple substitution Coverage: %w", err)
	}
	if len(coverage) != sequenceCount {
		return nil, errors.New("goheadless: GSUB multiple substitution sequence count does not match Coverage")
	}
	// Sequence records and Coverage are independent offset-based records.
	// Bound each Sequence by the next record start and reject aliases or
	// overlaps, rather than allowing a malformed count to consume Coverage
	// bytes or another Sequence table.
	sequenceOffsets := make([]int, sequenceCount)
	for i := range sequenceOffsets {
		offset := int(binary.BigEndian.Uint16(data[6+i*2:]))
		if offset < headerEnd || offset > len(data)-2 {
			return nil, fmt.Errorf("goheadless: GSUB multiple substitution Sequence %d offset out of bounds", i)
		}
		sequenceOffsets[i] = offset
	}
	sortedSequenceOffsets := append([]int(nil), sequenceOffsets...)
	sort.Ints(sortedSequenceOffsets)
	for i := 1; i < len(sortedSequenceOffsets); i++ {
		if sortedSequenceOffsets[i] == sortedSequenceOffsets[i-1] {
			return nil, errors.New("goheadless: duplicate GSUB multiple substitution Sequence offset")
		}
	}

	coverageFormat := binary.BigEndian.Uint16(data[coverageOffset:])
	coverageCount := int(binary.BigEndian.Uint16(data[coverageOffset+2:]))
	coverageLength := 0
	switch coverageFormat {
	case 1:
		coverageLength = 4 + coverageCount*2
	case 2:
		coverageLength = 4 + coverageCount*6
	default:
		return nil, errors.New("goheadless: unsupported GSUB multiple substitution Coverage format")
	}
	coverageEnd := coverageOffset + coverageLength
	if coverageEnd > len(data) {
		return nil, errors.New("goheadless: truncated GSUB multiple substitution Coverage")
	}

	result := make(map[uint16][]uint16, sequenceCount)
	for i, input := range coverage {
		offset := sequenceOffsets[i]
		sequenceEnd := len(data)
		if next := sort.Search(len(sortedSequenceOffsets), func(j int) bool { return sortedSequenceOffsets[j] > offset }); next < len(sortedSequenceOffsets) {
			sequenceEnd = sortedSequenceOffsets[next]
		}
		// A Sequence may legally precede Coverage. In that layout the
		// Coverage start is the Sequence's upper boundary; a Sequence that
		// starts inside the Coverage record is an actual record overlap.
		if offset >= coverageOffset && offset < coverageEnd {
			return nil, fmt.Errorf("goheadless: GSUB multiple substitution Sequence %d overlaps Coverage", i)
		}
		if coverageOffset > offset && coverageOffset < sequenceEnd {
			sequenceEnd = coverageOffset
		}
		if sequenceEnd-offset < 2 {
			return nil, fmt.Errorf("goheadless: truncated GSUB multiple substitution Sequence %d", i)
		}
		count := int(binary.BigEndian.Uint16(data[offset:]))
		if count == 0 || count > (sequenceEnd-offset-2)/2 {
			return nil, fmt.Errorf("goheadless: invalid or truncated GSUB multiple substitution Sequence %d", i)
		}
		outputs := make([]uint16, count)
		for j := range outputs {
			glyph := binary.BigEndian.Uint16(data[offset+2+j*2:])
			if glyph >= glyphCount {
				return nil, fmt.Errorf("goheadless: GSUB multiple substitution output glyph %d out of range", glyph)
			}
			outputs[j] = glyph
		}
		result[input] = outputs
	}
	return result, nil
}

// orderedOpenTypeLookupIndices returns each selected LookupList index once,
// in LookupList order. Feature records may refer to lookups in a different
// order, but GSUB execution follows the lookup sequence rather than feature
// discovery order.
func orderedOpenTypeLookupIndices(indices []int) []int {
	ordered := make([]int, 0, len(indices))
	seen := make(map[int]struct{}, len(indices))
	for _, index := range indices {
		if _, exists := seen[index]; exists {
			continue
		}
		seen[index] = struct{}{}
		ordered = append(ordered, index)
	}
	sort.Ints(ordered)
	return ordered
}

// openTypeMultipleSubstitutionLookup stores MultipleSubst subtables in encoded order.
type openTypeMultipleSubstitutionLookup []map[uint16][]uint16

// openTypeContextSubstitutionLookup contains normalized ContextSubst format-1,
// format-2, and format-3 rules plus the nested lookup actions they reference.
type openTypeContextSubstitutionLookup struct {
	LookupIndex int
	Rules         []*openTypeContextSubstitutionRule
	ChainRules    []*openTypeChainContextSubstitutionRule
	Substitutions map[uint16]openTypeSingleSubstitutionLookup
	Multiples map[uint16]openTypeMultipleSubstitutionLookup
	Ligatures     map[uint16]map[uint16][]openTypeLigatureRule
	LookupFlag uint16
	MarkFilteringSet uint16
	GlyphDefinition *gposGlyphDefinition
	NestedLookupFlags map[uint16]uint16
	NestedMarkFilteringSets map[uint16]uint16
	// NestedContexts stores parsed type-5 rules by referenced LookupList index.
	// The graph is keyed rather than recursively expanded to keep parsing bounded.
	NestedContexts map[uint16][]*openTypeContextSubstitutionRule
	NestedReverseChains map[uint16][]*openTypeReverseChainSingleSubstitutionRule
	// NestedChainContexts stores parsed type-6 rules by referenced LookupList index.
	NestedChainContexts map[uint16][]*openTypeChainContextSubstitutionRule
}

// parseOpenTypeGSUBExtensionSubtableType validates the ExtensionSubst header
// without following its extension offset. Lookup-wide wrapped-type consistency
// must be checked before any individual payload offset is dereferenced.
func parseOpenTypeGSUBExtensionSubtableType(data []byte) (uint16, error) {
	if len(data) < 8 {
		return 0, errors.New("goheadless: truncated GSUB ExtensionSubst header")
	}
	if format := binary.BigEndian.Uint16(data[0:2]); format != 1 {
		return 0, fmt.Errorf("goheadless: unsupported GSUB ExtensionSubst format %d", format)
	}
	wrappedType := binary.BigEndian.Uint16(data[2:4])
	if wrappedType < 1 || wrappedType > 8 {
		return 0, fmt.Errorf("goheadless: invalid GSUB ExtensionSubst lookup type %d", wrappedType)
	}
	if wrappedType == 7 {
		return 0, errors.New("goheadless: recursive GSUB ExtensionSubst wrapping is not supported")
	}
	if wrappedType != 1 && wrappedType != 2 && wrappedType != 3 && wrappedType != 4 && wrappedType != 5 && wrappedType != 6 && wrappedType != 8 {
		return 0, fmt.Errorf("goheadless: GSUB ExtensionSubst wraps unsupported lookup type %d", wrappedType)
	}
	return wrappedType, nil
}

// parseOpenTypeGSUBExtensionSubtable unwraps one GSUB ExtensionSubst Format 1
// subtable. The returned target remains bounded by the supplied extension
// subtable slice, which is itself bounded by the parent Lookup's subtable list.
func parseOpenTypeGSUBExtensionSubtable(data []byte) (uint16, []byte, error) {
	wrappedType, err := parseOpenTypeGSUBExtensionSubtableType(data)
	if err != nil {
		return 0, nil, err
	}
	relative := uint64(binary.BigEndian.Uint32(data[4:8]))
	if relative < 8 || relative > uint64(len(data)-2) {
		return 0, nil, errors.New("goheadless: GSUB ExtensionSubst extension offset out of bounds")
	}
	return wrappedType, data[int(relative):], nil
}

// parseSelectedGSUBContextSubstitutionLookupsWithCoordinates selects GSUB
// type-5 lookups from the active default features. It supports ContextSubst
// formats 1, 2, and 3 and iteratively parses reachable nested type-1 SingleSubst,
// type-2 MultipleSubst, type-3 AlternateSubst, type-4 LigatureSubst, type-5
// ContextSubst, and type-8 ReverseChainSingleSubst lookups. Runtime execution
// traverses nested type-5 edges with cycle and depth guards.
func (f *FontContainer) parseSelectedGSUBContextSubstitutionLookupsWithCoordinates(overrides map[string]float64, alternateFeatureTags ...string) ([]openTypeContextSubstitutionLookup, error) {
	return f.parseSelectedGSUBContextSubstitutionLookupsForScriptLanguage(overrides, "", "", alternateFeatureTags...)
}

func (f *FontContainer) parseSelectedGSUBContextSubstitutionLookupsForScriptLanguage(overrides map[string]float64, scriptTag, languageTag string, alternateFeatureTags ...string) ([]openTypeContextSubstitutionLookup, error) {
	layout, err := f.parseOpenTypeLayoutTable("GSUB")
	if err != nil {
		if _, ok := f.Table("GSUB"); !ok { return nil, nil }
		return nil, err
	}
	data, _ := f.Table("GSUB")
	metrics, err := f.Metrics()
	if err != nil { return nil, err }
	var glyphDefinition *gposGlyphDefinition
	if gdefData, ok := f.Table("GDEF"); ok {
		glyphDefinition, err = parseOpenTypeGDEF(gdefData, metrics.GlyphCount)
		if err != nil { return nil, err }
	}
	features, err := selectOpenTypeDefaultFeaturesForScriptLanguage(data, int(layout.ScriptListOffset), int(layout.FeatureListOffset), "GSUB", scriptTag, languageTag, alternateFeatureTags...)
	if err != nil { return nil, err }
	axes, err := f.VariationAxes()
	if err != nil { return nil, err }
	coords, err := f.NormalizeVariationCoordinates(overrides)
	if err != nil { return nil, err }
	featureCount := int(binary.BigEndian.Uint16(data[int(layout.FeatureListOffset):]))
	alternates, err := selectOpenTypeFeatureVariations(data, int(layout.FeatureVariationsOffset), axes, coords, featureCount, "GSUB")
	if err != nil { return nil, err }
	selected := make([]int, 0)
	seen := make(map[int]bool)
	for _, featureIndex := range features {
		if featureIndex < 0 || featureIndex >= featureCount { return nil, errors.New("goheadless: selected GSUB feature index out of range") }
		featureOffset := int(layout.FeatureListOffset)
		record := data[featureOffset+2+featureIndex*6 : featureOffset+8+featureIndex*6]
		feature := featureOffset + int(binary.BigEndian.Uint16(record[4:6]))
		featureData := data[feature:]
		if alternate, ok := alternates[featureIndex]; ok { featureData = alternate }
		if len(featureData) < 4 { return nil, errors.New("goheadless: selected GSUB feature is truncated") }
		count := int(binary.BigEndian.Uint16(featureData[2:]))
		if count > (len(featureData)-4)/2 { return nil, errors.New("goheadless: selected GSUB feature lookup indices are truncated") }
		for i := 0; i < count; i++ {
			index := int(binary.BigEndian.Uint16(featureData[4+i*2:]))
			if !seen[index] { seen[index] = true; selected = append(selected, index) }
		}
	}
	selected = orderedOpenTypeLookupIndices(selected)
	lookupCount := len(layout.LookupOffsets)
	lookupBase := int(layout.LookupListOffset)
	starts := make([]int, lookupCount)
	orderedStarts := make([]int, lookupCount)
	for i, offset := range layout.LookupOffsets { starts[i] = lookupBase + int(offset); orderedStarts[i] = starts[i] }
	sort.Ints(orderedStarts)
	lookupData := func(index int) ([]byte, uint16, uint16, error) {
		if index < 0 || index >= lookupCount { return nil, 0, 0, errors.New("goheadless: GSUB lookup index out of range") }
		start := starts[index]
		end := len(data)
		if next := sort.Search(len(orderedStarts), func(j int) bool { return orderedStarts[j] > start }); next < len(orderedStarts) {
			end = orderedStarts[next]
		}
		if start < 0 || start > end-6 { return nil, 0, 0, errors.New("goheadless: invalid GSUB lookup bounds") }
		lookup := data[start:end]
		kind, flag := binary.BigEndian.Uint16(lookup), binary.BigEndian.Uint16(lookup[2:])
		count := int(binary.BigEndian.Uint16(lookup[4:]))
		extra := 0
		if flag&0x0010 != 0 { extra = 2 }
		headerEnd := 6 + count*2 + extra
		if count == 0 || headerEnd > len(lookup) { return nil, 0, 0, errors.New("goheadless: invalid GSUB lookup subtable array") }
		return lookup, kind, flag, nil
	}
	parseSubtables := func(lookup []byte, kind uint16, lookupStart int) ([][]byte, error) {
		count := int(binary.BigEndian.Uint16(lookup[4:]))
		headerEnd := 6 + count*2
		if binary.BigEndian.Uint16(lookup[2:])&0x0010 != 0 { headerEnd += 2 }
		offsets := make([]int, count)
		for i := range offsets {
			offsets[i] = int(binary.BigEndian.Uint16(lookup[6+i*2:]))
		}
		// Nested ExtensionSubst lookups are validated here rather than by
		// parseOpenTypeLayoutTable's top-level LookupList walk. Inspect any
		// readable wrapper headers using the parent table's absolute bounds
		// before rejecting an offset that crosses this Lookup's slice.
		if kind == 7 {
			var wrappedType uint16
			haveWrappedType := false
			for _, offset := range offsets {
				target := lookupStart + offset
				if offset < headerEnd || target < lookupStart || target > len(data) {
					continue
				}
				headerEndOffset := len(data)
				// Nested ExtensionSubst targets may live beyond the bounded
				// Lookup slice. They must still stop at the next LookupList
				// record, rather than borrowing bytes from that following Lookup.
				if next := sort.Search(len(orderedStarts), func(j int) bool { return orderedStarts[j] > target }); next < len(orderedStarts) && orderedStarts[next] < headerEndOffset {
					headerEndOffset = orderedStarts[next]
				}
				headerData := data[target:headerEndOffset]
				candidate, typeErr := parseOpenTypeGSUBExtensionSubtableType(headerData)
				if typeErr != nil {
					continue
				}
				if !haveWrappedType {
					wrappedType = candidate
					haveWrappedType = true
				} else if candidate != wrappedType {
					return nil, fmt.Errorf("goheadless: inconsistent GSUB ExtensionSubst lookup types %d and %d", wrappedType, candidate)
				}
			}
		}
		ordered := append([]int(nil), offsets...)
		sort.Ints(ordered)
		for i := 1; i < len(ordered); i++ { if ordered[i] == ordered[i-1] { return nil, errors.New("goheadless: duplicate GSUB lookup subtable offset") } }
		result := make([][]byte, 0, count)
		if kind == 7 {
			// ExtensionSubst offsets are relative to the Lookup start. Some
			// nested contextual fixtures place their extension records beyond
			// the bounded Lookup slice; retain table-level bounds while
			// resolving those absolute targets, as the top-level parser does.
			for _, offset := range offsets {
				target := lookupStart + offset
				if offset < headerEnd || target < lookupStart || target > len(data) {
					return nil, fmt.Errorf("goheadless: GSUB lookup subtable offset out of bounds (lookup start %d, offset %d, header end %d, target %d, table length %d, lookup type %d)", lookupStart, offset, headerEnd, target, len(data), kind)
				}
				end := len(data)
				// Bound the target by the next LookupList entry even when the
				// ExtensionSubst offset points beyond this Lookup's own slice.
				if next := sort.Search(len(orderedStarts), func(j int) bool { return orderedStarts[j] > target }); next < len(orderedStarts) && orderedStarts[next] < end {
					end = orderedStarts[next]
				}
				if next := sort.Search(len(ordered), func(j int) bool { return ordered[j] > offset }); next < len(ordered) {
					nextTarget := lookupStart + ordered[next]
					if nextTarget > target && nextTarget < end { end = nextTarget }
				}
				// Validate against the exact subtable slice. Checking against
				// the remaining GSUB table bytes would let a truncated wrapper
				// borrow bytes from the following Lookup and misread them as
				// part of its eight-byte ExtensionSubst header.
				if _, _, extErr := parseOpenTypeGSUBExtensionSubtable(data[target:end]); extErr != nil {
					return nil, extErr
				}
				result = append(result, data[target:end])
			}
			return result, nil
		}
		for _, offset := range offsets {
			target := lookupStart + offset
			if offset < headerEnd || target < lookupStart || target > len(data)-2 {
				return nil, fmt.Errorf("goheadless: GSUB lookup subtable offset out of bounds (lookup start %d, offset %d, header end %d, target %d, table length %d, lookup type %d)", lookupStart, offset, headerEnd, target, len(data), kind)
			}
			end := len(data)
			if next := sort.Search(len(ordered), func(j int) bool { return ordered[j] > offset }); next < len(ordered) {
				nextTarget := lookupStart + ordered[next]
				if nextTarget > target && nextTarget < end { end = nextTarget }
			}
			result = append(result, data[target:end])
		}
		return result, nil
	}
	result := make([]openTypeContextSubstitutionLookup, 0)
	for _, selectedIndex := range selected {
		lookup, kind, lookupFlag, lookupErr := lookupData(selectedIndex)
		if lookupErr != nil { return nil, lookupErr }
		if kind != 5 && kind != 6 && kind != 7 { continue }
		lookupCountForHeader := int(binary.BigEndian.Uint16(lookup[4:]))
		markFilteringSet, markSetErr := parseGPOSMarkFilteringSet(lookup, lookupFlag, lookupCountForHeader)
		if markSetErr != nil { return nil, fmt.Errorf("goheadless: invalid GSUB contextual lookup: %w", markSetErr) }
		if flagErr := validateOpenTypeLookupFlag("GSUB", lookupFlag, markFilteringSet, glyphDefinition); flagErr != nil { return nil, flagErr }
		subtables, subErr := parseSubtables(lookup, kind, starts[selectedIndex])
		if subErr != nil { return nil, subErr }
		effectiveKind := kind
		if kind == 7 {
			var wrapped uint16
			for i, wrapper := range subtables {
				candidate, _, extensionErr := parseOpenTypeGSUBExtensionSubtable(wrapper)
				if extensionErr != nil { return nil, fmt.Errorf("goheadless: invalid GSUB contextual ExtensionSubst lookup %d subtable %d: %w", selectedIndex, i, extensionErr) }
				if i == 0 { wrapped = candidate } else if candidate != wrapped { return nil, errors.New("goheadless: inconsistent GSUB ExtensionSubst lookup types") }
				subtables[i] = wrapper[int(binary.BigEndian.Uint32(wrapper[4:8])):]
			}
			effectiveKind = wrapped
		}
		if effectiveKind != 5 && effectiveKind != 6 { continue }
		contextLookup := openTypeContextSubstitutionLookup{
			LookupIndex: selectedIndex,
			Substitutions: make(map[uint16]openTypeSingleSubstitutionLookup),
			Multiples: make(map[uint16]openTypeMultipleSubstitutionLookup),
			LookupFlag: lookupFlag, MarkFilteringSet: markFilteringSet, GlyphDefinition: glyphDefinition,
			NestedLookupFlags: make(map[uint16]uint16), NestedMarkFilteringSets: make(map[uint16]uint16),
		}
		// Expand the reachable nested-lookup graph iteratively. A lookup can be
		// referenced by several contextual rules or participate in a cycle, so
		// parse each LookupList index once and never recurse through font data.
		pending := make([]uint16, 0)
		for _, subtable := range subtables {
			if len(subtable) < 2 {
				return nil, errors.New("goheadless: truncated GSUB contextual substitution subtable")
			}
			if effectiveKind == 6 {
				var chainRules []*openTypeChainContextSubstitutionRule
				var parseErr error
				switch binary.BigEndian.Uint16(subtable) {
				case 1:
					chainRules, parseErr = parseOpenTypeChainContextSubstitutionFormat1(subtable, metrics.GlyphCount, uint16(lookupCount))
				case 2:
					chainRules, parseErr = parseOpenTypeChainContextSubstitutionFormat2(subtable, metrics.GlyphCount, uint16(lookupCount))
				case 3:
					var rule *openTypeChainContextSubstitutionRule
					rule, parseErr = parseOpenTypeChainContextSubstitutionFormat3(subtable, metrics.GlyphCount, uint16(lookupCount))
					if parseErr == nil { chainRules = []*openTypeChainContextSubstitutionRule{rule} }
				default:
					parseErr = fmt.Errorf("goheadless: unsupported GSUB ChainContextSubst format %d", binary.BigEndian.Uint16(subtable))
				}
				if parseErr != nil { return nil, parseErr }
				contextLookup.ChainRules = append(contextLookup.ChainRules, chainRules...)
				for _, rule := range chainRules { for _, record := range rule.Records { pending = append(pending, record.LookupListIndex) } }
				continue
			}
			var rules []*openTypeContextSubstitutionRule
			var parseErr error
			switch binary.BigEndian.Uint16(subtable) {
			case 1:
				rules, parseErr = parseOpenTypeContextSubstitutionFormat1(subtable, metrics.GlyphCount, uint16(lookupCount))
			case 2:
				rules, parseErr = parseOpenTypeContextSubstitutionFormat2(subtable, metrics.GlyphCount, uint16(lookupCount))
			case 3:
				var rule *openTypeContextSubstitutionRule
				rule, parseErr = parseOpenTypeContextSubstitutionFormat3(subtable, metrics.GlyphCount, uint16(lookupCount))
				if parseErr == nil { rules = []*openTypeContextSubstitutionRule{rule} }
			default:
				parseErr = errors.New("goheadless: unsupported GSUB ContextSubst format")
			}
			if parseErr != nil { return nil, parseErr }
			for _, rule := range rules {
				contextLookup.Rules = append(contextLookup.Rules, rule)
				for _, record := range rule.Records { pending = append(pending, record.LookupListIndex) }
			}
		}
		parsedLookups := make(map[uint16]struct{})
		for len(pending) > 0 {
			lookupIndex := pending[0]
			pending = pending[1:]
			if _, exists := parsedLookups[lookupIndex]; exists {
				continue
			}
			parsedLookups[lookupIndex] = struct{}{}
			index := int(lookupIndex)
			nested, nestedKind, nestedFlag, nestedErr := lookupData(index)
			if nestedErr != nil {
				return nil, nestedErr
			}
			// GSUB defines lookup types 1 through 8. Zero and values above
			// eight are malformed table data, distinct from valid lookup types
			// that this contextual executor does not yet implement.
			if nestedKind < 1 || nestedKind > 8 {
				return nil, fmt.Errorf("goheadless: invalid GSUB nested lookup %d type %d", index, nestedKind)
			}
			nestedCount := int(binary.BigEndian.Uint16(nested[4:]))
			nestedMarkFilteringSet, markSetErr := parseGPOSMarkFilteringSet(nested, nestedFlag, nestedCount)
			if markSetErr != nil {
				return nil, fmt.Errorf("goheadless: invalid GSUB nested lookup %d: %w", index, markSetErr)
			}
			if flagErr := validateOpenTypeLookupFlag("GSUB", nestedFlag, nestedMarkFilteringSet, glyphDefinition); flagErr != nil {
				return nil, fmt.Errorf("goheadless: invalid GSUB nested lookup %d: %w", index, flagErr)
			}
			contextLookup.NestedLookupFlags[lookupIndex] = nestedFlag
			contextLookup.NestedMarkFilteringSets[lookupIndex] = nestedMarkFilteringSet
			nestedSubtables, nestedErr := parseSubtables(nested, nestedKind, starts[index])
			if nestedErr != nil {
				return nil, nestedErr
			}
			if nestedKind == 7 {
				// Validate all wrapper headers and enforce the Lookup-wide
				// wrapped-type invariant before following any extension offset.
				// This makes malformed payload offsets unable to mask a more
				// fundamental mixed-lookup-type violation.
				var wrappedType uint16
				for subtableIndex, extensionSubtable := range nestedSubtables {
					targetType, typeErr := parseOpenTypeGSUBExtensionSubtableType(extensionSubtable)
					if typeErr != nil {
						return nil, fmt.Errorf("goheadless: invalid GSUB ExtensionSubst lookup %d subtable %d: %w", index, subtableIndex, typeErr)
					}
					if subtableIndex == 0 {
						wrappedType = targetType
					} else if targetType != wrappedType {
						return nil, fmt.Errorf("goheadless: inconsistent GSUB ExtensionSubst lookup types %d and %d", wrappedType, targetType)
					}
				}
				// The contextual executor has a deliberately narrower nested
				// lookup graph than the top-level shaper. Reject valid GSUB
				// lookup types that are not implemented here at the wrapper
				// boundary, preserving the diagnostic that identifies the
				// unsupported ExtensionSubst payload rather than reporting a
				// generic unsupported nested lookup later.
				if wrappedType != 1 && wrappedType != 2 && wrappedType != 3 && wrappedType != 4 && wrappedType != 5 && wrappedType != 6 && wrappedType != 8 {
					return nil, fmt.Errorf("goheadless: GSUB ExtensionSubst wraps unsupported lookup type %d in contextual nested lookup %d", wrappedType, index)
				}
				wrappedSubtables := make([][]byte, 0, len(nestedSubtables))
				for subtableIndex, extensionSubtable := range nestedSubtables {
					_, target, extensionErr := parseOpenTypeGSUBExtensionSubtable(extensionSubtable)
					if extensionErr != nil {
						return nil, fmt.Errorf("goheadless: invalid GSUB ExtensionSubst lookup %d subtable %d: %w", index, subtableIndex, extensionErr)
					}
					wrappedSubtables = append(wrappedSubtables, target)
				}
				nestedKind = wrappedType
				nestedSubtables = wrappedSubtables
			}
			switch nestedKind {
			case 8:
				if contextLookup.NestedReverseChains == nil {
					contextLookup.NestedReverseChains = make(map[uint16][]*openTypeReverseChainSingleSubstitutionRule)
				}
				parsed := make([]*openTypeReverseChainSingleSubstitutionRule, 0, len(nestedSubtables))
				for subtableIndex, nestedSubtable := range nestedSubtables {
					rule, parseErr := parseOpenTypeReverseChainSingleSubstitutionSubtable(nestedSubtable, metrics.GlyphCount)
					if parseErr != nil {
						return nil, fmt.Errorf("goheadless: invalid nested GSUB ReverseChainSingleSubst lookup %d subtable %d: %w", index, subtableIndex, parseErr)
					}
					parsed = append(parsed, rule)
				}
				contextLookup.NestedReverseChains[lookupIndex] = parsed
			case 3:
				// Contextual nested AlternateSubst follows the same deterministic
				// policy as a selected top-level alternate lookup: use the first
				// encoded glyph from the matching AlternateSet.
				parsed := make(openTypeSingleSubstitutionLookup, 0, len(nestedSubtables))
				for subtableIndex, nestedSubtable := range nestedSubtables {
					alternates, parseErr := parseOpenTypeAlternateSubstitutionSubtable(nestedSubtable, metrics.GlyphCount)
					if parseErr != nil {
						return nil, fmt.Errorf("goheadless: invalid GSUB nested lookup %d AlternateSubst subtable %d: %w", index, subtableIndex, parseErr)
					}
					single := make(map[uint16]uint16, len(alternates))
					for input, choices := range alternates {
						if len(choices) > 0 { single[input] = choices[0] }
					}
					parsed = append(parsed, single)
				}
				contextLookup.Substitutions[lookupIndex] = parsed
			case 2:
				parsed := make(openTypeMultipleSubstitutionLookup, 0, len(nestedSubtables))
				for _, nestedSubtable := range nestedSubtables {
					sequences, parseErr := parseOpenTypeMultipleSubstitutionSubtable(nestedSubtable, metrics.GlyphCount)
					if parseErr != nil {
						return nil, parseErr
					}
					parsed = append(parsed, sequences)
				}
				contextLookup.Multiples[lookupIndex] = parsed
			case 1:
				parsed := make(openTypeSingleSubstitutionLookup, 0, len(nestedSubtables))
				for subtableIndex, nestedSubtable := range nestedSubtables {
					substitutions, parseErr := parseOpenTypeSingleSubstitutionSubtable(nestedSubtable, metrics.GlyphCount)
					if parseErr != nil {
						return nil, fmt.Errorf("goheadless: invalid GSUB nested lookup %d SingleSubst subtable %d (length %d): %w", index, subtableIndex, len(nestedSubtable), parseErr)
					}
					parsed = append(parsed, substitutions)
				}
				contextLookup.Substitutions[lookupIndex] = parsed
			case 4:
				if contextLookup.Ligatures == nil {
					contextLookup.Ligatures = make(map[uint16]map[uint16][]openTypeLigatureRule)
				}
				parsed := make(map[uint16][]openTypeLigatureRule)
				for _, nestedSubtable := range nestedSubtables {
					rules, parseErr := parseOpenTypeLigatureSubtable(nestedSubtable, metrics.GlyphCount)
					if parseErr != nil {
						return nil, parseErr
					}
					for first, entries := range rules {
						parsed[first] = append(parsed[first], entries...)
					}
				}
				contextLookup.Ligatures[lookupIndex] = parsed
			case 6:
				if contextLookup.NestedChainContexts == nil { contextLookup.NestedChainContexts = make(map[uint16][]*openTypeChainContextSubstitutionRule) }
				parsed := make([]*openTypeChainContextSubstitutionRule, 0, len(nestedSubtables))
				for subtableIndex, nestedSubtable := range nestedSubtables {
					var nestedRules []*openTypeChainContextSubstitutionRule
					var parseErr error
					switch binary.BigEndian.Uint16(nestedSubtable) {
					case 1:
						nestedRules, parseErr = parseOpenTypeChainContextSubstitutionFormat1(nestedSubtable, metrics.GlyphCount, uint16(lookupCount))
					case 2:
						nestedRules, parseErr = parseOpenTypeChainContextSubstitutionFormat2(nestedSubtable, metrics.GlyphCount, uint16(lookupCount))
					case 3:
						var rule *openTypeChainContextSubstitutionRule
						rule, parseErr = parseOpenTypeChainContextSubstitutionFormat3(nestedSubtable, metrics.GlyphCount, uint16(lookupCount))
						if parseErr == nil { nestedRules = []*openTypeChainContextSubstitutionRule{rule} }
					default:
						parseErr = fmt.Errorf("goheadless: unsupported GSUB ChainContextSubst format %d", binary.BigEndian.Uint16(nestedSubtable))
					}
					if parseErr != nil { return nil, fmt.Errorf("goheadless: invalid nested GSUB ChainContextSubst lookup %d subtable %d: %w", index, subtableIndex, parseErr) }
					parsed = append(parsed, nestedRules...)
					for _, rule := range nestedRules { for _, record := range rule.Records { pending = append(pending, record.LookupListIndex) } }
				}
				contextLookup.NestedChainContexts[lookupIndex] = parsed
			case 5:
				if contextLookup.NestedContexts == nil {
					contextLookup.NestedContexts = make(map[uint16][]*openTypeContextSubstitutionRule)
				}
				parsed := make([]*openTypeContextSubstitutionRule, 0, len(nestedSubtables))
				for _, nestedSubtable := range nestedSubtables {
					if len(nestedSubtable) < 2 {
						return nil, fmt.Errorf("goheadless: truncated nested GSUB ContextSubst lookup %d", index)
					}
					var nestedRules []*openTypeContextSubstitutionRule
					var parseErr error
					switch binary.BigEndian.Uint16(nestedSubtable) {
					case 1:
						nestedRules, parseErr = parseOpenTypeContextSubstitutionFormat1(nestedSubtable, metrics.GlyphCount, uint16(lookupCount))
					case 2:
						nestedRules, parseErr = parseOpenTypeContextSubstitutionFormat2(nestedSubtable, metrics.GlyphCount, uint16(lookupCount))
					case 3:
						var rule *openTypeContextSubstitutionRule
						rule, parseErr = parseOpenTypeContextSubstitutionFormat3(nestedSubtable, metrics.GlyphCount, uint16(lookupCount))
						if parseErr == nil { nestedRules = []*openTypeContextSubstitutionRule{rule} }
					default:
						parseErr = errors.New("unsupported ContextSubst format")
					}
					if parseErr != nil {
						return nil, fmt.Errorf("goheadless: invalid nested GSUB ContextSubst lookup %d: %w", index, parseErr)
					}
					for _, rule := range nestedRules {
						parsed = append(parsed, rule)
						for _, record := range rule.Records { pending = append(pending, record.LookupListIndex) }
					}
				}
				contextLookup.NestedContexts[lookupIndex] = parsed
			default:
				return nil, fmt.Errorf("goheadless: GSUB contextual nested lookup %d has unsupported type %d (supported: SingleSubst 1, MultipleSubst 2, AlternateSubst 3, LigatureSubst 4, ContextSubst 5, ReverseChainSingleSubst 8)", index, nestedKind)
			}
		}
		if len(contextLookup.Rules) > 0 || len(contextLookup.ChainRules) > 0 { result = append(result, contextLookup) }
	}
	return result, nil
}

// parseOpenTypeCoverage returns glyph IDs in coverage-index order and checks
// that the coverage data is sorted, non-overlapping, and within the font.
func parseOpenTypeCoverage(data []byte, glyphCount uint16) ([]uint16, error) {
	if len(data) < 4 {
		return nil, errors.New("goheadless: truncated OpenType Coverage table")
	}
	format := binary.BigEndian.Uint16(data[0:2])
	count := int(binary.BigEndian.Uint16(data[2:4]))
	switch format {
	case 1:
		if count > (len(data)-4)/2 {
			return nil, errors.New("goheadless: truncated OpenType Coverage glyph array")
		}
		glyphs := make([]uint16, count)
		for i := range glyphs {
			glyph := binary.BigEndian.Uint16(data[4+i*2:])
			if glyph >= glyphCount || (i > 0 && glyph <= glyphs[i-1]) {
				return nil, errors.New("goheadless: invalid OpenType Coverage glyph order or range")
			}
			glyphs[i] = glyph
		}
		return glyphs, nil
	case 2:
		if count > (len(data)-4)/6 {
			return nil, errors.New("goheadless: truncated OpenType Coverage range records")
		}
		glyphs := make([]uint16, 0)
		var previousEnd uint16
		for i := 0; i < count; i++ {
			record := data[4+i*6:]
			start := binary.BigEndian.Uint16(record[0:2])
			end := binary.BigEndian.Uint16(record[2:4])
			startIndex := int(binary.BigEndian.Uint16(record[4:6]))
			if start > end || end >= glyphCount || (i > 0 && start <= previousEnd) || startIndex != len(glyphs) {
				return nil, errors.New("goheadless: invalid OpenType Coverage range record")
			}
			if len(glyphs)+int(end-start)+1 > int(glyphCount) {
				return nil, errors.New("goheadless: OpenType Coverage expansion exceeds glyph count")
			}
			for glyph := uint32(start); glyph <= uint32(end); glyph++ {
				glyphs = append(glyphs, uint16(glyph))
			}
			previousEnd = end
		}
		return glyphs, nil
	default:
		return nil, errors.New("goheadless: unsupported OpenType Coverage format")
	}
}


// openTypeGSUBLigatureLookup retains the original LookupList index and
// filtering metadata alongside parsed LigatureSubst rules.
type openTypeGSUBLigatureLookup struct {
	LookupIndex int
	LookupType uint16
	Rules map[uint16][]openTypeLigatureRule
	ReverseChainRules []*openTypeReverseChainSingleSubstitutionRule
	AlternateSubtables []map[uint16][]uint16
	MultipleSubtables openTypeMultipleSubstitutionLookup
	SingleSubtables openTypeSingleSubstitutionLookup
	LookupFlag uint16
	MarkFilteringSet uint16
	GlyphDefinition *gposGlyphDefinition
}

// openTypeGSUBExecutionLookup is one supported operation in LookupList order.
type openTypeGSUBExecutionLookup struct {
	LookupIndex int
	LookupType uint16
	Context *openTypeContextSubstitutionLookup
	Ligatures map[uint16][]openTypeLigatureRule
	ReverseChainRules []*openTypeReverseChainSingleSubstitutionRule
	AlternateSubtables []map[uint16][]uint16
	MultipleSubtables openTypeMultipleSubstitutionLookup
	SingleSubtables openTypeSingleSubstitutionLookup
	LookupFlag uint16
	MarkFilteringSet uint16
	GlyphDefinition *gposGlyphDefinition
}

// buildOpenTypeGSUBExecutionPlan merges supported GSUB lookups without
// losing their relative LookupList order.
func buildOpenTypeGSUBExecutionPlan(contexts []openTypeContextSubstitutionLookup, ligatures []openTypeGSUBLigatureLookup) []openTypeGSUBExecutionLookup {
	plan := make([]openTypeGSUBExecutionLookup, 0, len(contexts)+len(ligatures))
	for i := range contexts {
		lookup := &contexts[i]
		plan = append(plan, openTypeGSUBExecutionLookup{LookupIndex: lookup.LookupIndex, LookupType: func() uint16 { if len(lookup.ChainRules) > 0 { return 6 }; return 5 }(), Context: lookup, LookupFlag: lookup.LookupFlag, MarkFilteringSet: lookup.MarkFilteringSet, GlyphDefinition: lookup.GlyphDefinition})
	}
	for _, lookup := range ligatures {
		lookupType := lookup.LookupType
		if lookupType == 0 { lookupType = 4 }
		plan = append(plan, openTypeGSUBExecutionLookup{LookupIndex: lookup.LookupIndex, LookupType: lookupType, Ligatures: lookup.Rules, ReverseChainRules: lookup.ReverseChainRules, AlternateSubtables: lookup.AlternateSubtables, MultipleSubtables: lookup.MultipleSubtables, SingleSubtables: lookup.SingleSubtables, LookupFlag: lookup.LookupFlag, MarkFilteringSet: lookup.MarkFilteringSet, GlyphDefinition: lookup.GlyphDefinition})
	}
	sort.SliceStable(plan, func(i, j int) bool { return plan[i].LookupIndex < plan[j].LookupIndex })
	return plan
}

// parseSelectedGSUBLigatureLookups resolves selected GSUB features and
// returns supported substitution lookups in LookupList order. The historical
// function name is retained for compatibility with the shaping pipeline.
// Unsupported lookup types are deliberately skipped rather than misapplied.
func (f *FontContainer) parseSelectedGSUBLigatureLookups() ([]map[uint16][]openTypeLigatureRule, error) {
	return f.parseSelectedGSUBLigatureLookupsWithCoordinates(nil)
}

// parseSelectedGSUBLigatureLookupsWithCoordinates applies fvar coordinates
// when selecting GSUB FeatureVariations. The base FontContainer remains immutable.
func (f *FontContainer) parseSelectedGSUBLigatureLookupsWithCoordinates(overrides map[string]float64) ([]map[uint16][]openTypeLigatureRule, error) {
	entries, err := f.parseSelectedGSUBLigatureLookupEntriesWithCoordinates(overrides)
	if err != nil { return nil, err }
	result := make([]map[uint16][]openTypeLigatureRule, 0, len(entries))
	for _, entry := range entries { result = append(result, entry.Rules) }
	return result, nil
}

func (f *FontContainer) parseSelectedGSUBLigatureLookupEntriesWithCoordinates(overrides map[string]float64, alternateFeatureTags ...string) ([]openTypeGSUBLigatureLookup, error) {
	return f.parseSelectedGSUBLigatureLookupEntriesForScriptLanguage(overrides, "", "", alternateFeatureTags...)
}

func (f *FontContainer) parseSelectedGSUBLigatureLookupEntriesForScriptLanguage(overrides map[string]float64, scriptTag, languageTag string, alternateFeatureTags ...string) ([]openTypeGSUBLigatureLookup, error) {
	layout, err := f.parseOpenTypeLayoutTable("GSUB")
	if err != nil {
		if _, ok := f.Table("GSUB"); !ok {
			return nil, nil
		}
		return nil, err
	}
	data, _ := f.Table("GSUB")
	metrics, err := f.Metrics()
	if err != nil {
		return nil, err
	}
	featureIndices, err := selectOpenTypeDefaultFeaturesForScriptLanguage(data, int(layout.ScriptListOffset), int(layout.FeatureListOffset), "GSUB", scriptTag, languageTag, alternateFeatureTags...)
	if err != nil {
		return nil, err
	}
	axes, err := f.VariationAxes()
	if err != nil {
		return nil, err
	}
	normalizedCoordinates, err := f.NormalizeVariationCoordinates(overrides)
	if err != nil {
		return nil, err
	}
	alternateFeatures, err := selectOpenTypeFeatureVariations(data, int(layout.FeatureVariationsOffset), axes, normalizedCoordinates, int(binary.BigEndian.Uint16(data[int(layout.FeatureListOffset):])), "GSUB")
	if err != nil {
		return nil, err
	}
	lookupIndices := make([]int, 0)
	seenLookups := make(map[int]bool)
	for _, featureIndex := range featureIndices {
		featureOffset := int(layout.FeatureListOffset)
		featureCount := int(binary.BigEndian.Uint16(data[featureOffset:]))
		if featureIndex < 0 || featureIndex >= featureCount {
			return nil, errors.New("goheadless: selected GSUB feature index out of range")
		}
		record := data[featureOffset+2+featureIndex*6 : featureOffset+8+featureIndex*6]
		feature := featureOffset + int(binary.BigEndian.Uint16(record[4:6]))
		featureData := data[feature:]
		if alternate, ok := alternateFeatures[featureIndex]; ok {
			featureData = alternate
		}
		if len(featureData) < 4 {
			return nil, errors.New("goheadless: selected GSUB feature is truncated")
		}
		count := int(binary.BigEndian.Uint16(featureData[2:]))
		if count > (len(featureData)-4)/2 {
			return nil, errors.New("goheadless: selected GSUB feature lookup indices are truncated")
		}
		for i := 0; i < count; i++ {
			index := int(binary.BigEndian.Uint16(featureData[4+i*2:]))
			if !seenLookups[index] {
				seenLookups[index] = true
				lookupIndices = append(lookupIndices, index)
			}
		}
	}
	lookupIndices = orderedOpenTypeLookupIndices(lookupIndices)
	if len(lookupIndices) == 0 {
		return nil, nil
	}

	// Bound each Lookup table by its next sibling so a malformed subtable
	// cannot consume bytes belonging to another lookup.
	lookupBase := int(layout.LookupListOffset)
	lookupCount := len(layout.LookupOffsets)
	lookupStarts := make([]int, lookupCount)
	for i, off := range layout.LookupOffsets {
		lookupStarts[i] = lookupBase + int(off)
	}
	sortedStarts := append([]int(nil), lookupStarts...)
	sort.Ints(sortedStarts)
	result := make([]openTypeGSUBLigatureLookup, 0)
	var glyphDefinition *gposGlyphDefinition
	if gdefData, ok := f.Table("GDEF"); ok {
		glyphDefinition, err = parseOpenTypeGDEF(gdefData, metrics.GlyphCount)
		if err != nil { return nil, err }
	}
	nextBoundary := func(sorted []int, target, fallback int) int {
		next := sort.Search(len(sorted), func(i int) bool { return sorted[i] > target })
		if next < len(sorted) { return sorted[next] }
		return fallback
	}
	for _, lookupIndex := range lookupIndices {
		if lookupIndex < 0 || lookupIndex >= lookupCount {
			return nil, errors.New("goheadless: selected GSUB lookup index out of range")
		}
		start := lookupStarts[lookupIndex]
		end := nextBoundary(sortedStarts, start, len(data))
		if start < 0 || start > end-6 {
			return nil, errors.New("goheadless: invalid selected GSUB lookup bounds")
		}
		lookup := data[start:end]
		lookupType := binary.BigEndian.Uint16(lookup[0:2])
		lookupFlag := binary.BigEndian.Uint16(lookup[2:4])
		subtableCount := int(binary.BigEndian.Uint16(lookup[4:6]))
		extra := 0
		if lookupFlag&0x0010 != 0 {
			extra = 2
		}
		headerEnd := 6 + 2*subtableCount + extra
		if headerEnd > len(lookup) {
			return nil, errors.New("goheadless: truncated selected GSUB lookup header")
		}
		// Context and ChainContext lookups are parsed by the companion
		// contextual-lookup reader. Every other selected LookupType must be a
		// defined GSUB type; silently skipping an unknown type would let
		// malformed selected metadata pass, especially for empty glyph runs.
		if lookupType == 5 || lookupType == 6 {
			continue
		}
		if lookupType < 1 || lookupType > 8 {
			return nil, fmt.Errorf("goheadless: unsupported GSUB lookup type %d", lookupType)
		}
		markFilteringSet, markSetErr := parseGPOSMarkFilteringSet(lookup, lookupFlag, subtableCount)
		if markSetErr != nil { return nil, fmt.Errorf("goheadless: invalid GSUB substitution lookup: %w", markSetErr) }
		if flagErr := validateOpenTypeLookupFlag("GSUB", lookupFlag, markFilteringSet, glyphDefinition); flagErr != nil { return nil, flagErr }
		subOffsets := make([]int, subtableCount)
		for i := range subOffsets {
			subOffsets[i] = int(binary.BigEndian.Uint16(lookup[6+i*2:]))
			if subOffsets[i] < headerEnd {
				return nil, errors.New("goheadless: selected GSUB subtable offset precedes lookup header")
			}
			target := start + subOffsets[i]
			minimumBytes := 2
			if lookupType == 7 {
				minimumBytes = 8
			}
			if target < start || target > len(data)-minimumBytes {
				return nil, errors.New("goheadless: selected GSUB subtable target out of bounds")
			}
			// Do not reject targets merely because their bytes fall within
			// another Lookup's physical interval: subtable payloads may be
			// shared or interleaved. Their own format parsers validate content.
		}
		ordered := append([]int(nil), subOffsets...)
		sort.Ints(ordered)
		for i := 1; i < len(ordered); i++ {
			if ordered[i] == ordered[i-1] {
				return nil, errors.New("goheadless: duplicate selected GSUB subtable offset")
			}
		}
		combinedRules := make(map[uint16][]openTypeLigatureRule)
		var alternateSubtables []map[uint16][]uint16
		var multipleSubtables openTypeMultipleSubstitutionLookup
		var singleSubtables openTypeSingleSubstitutionLookup
		var extensionWrappedType uint16
		var haveExtensionWrappedType bool
		var reverseChainRules []*openTypeReverseChainSingleSubstitutionRule
		for _, subOffset := range subOffsets {
			effectiveType := lookupType
			var subtable []byte
			if lookupType == 7 {
				// ExtensionSubst offsets are relative to the Lookup start, but
				// their target payload need not be physically adjacent to that
				// Lookup record. Bound each wrapper by the next extension target
				// and by the next LookupList record after the target.
				target := start + subOffset
				if target < start || target > len(data)-8 {
					return nil, errors.New("goheadless: selected GSUB extension target out of bounds")
				}
				subEnd := nextBoundary(sortedStarts, target, len(data))
				nextSubtable := nextBoundary(ordered, subOffset, int(^uint(0)>>1))
				if nextSubtable != int(^uint(0)>>1) {
					nextTarget := start + nextSubtable
					if nextTarget > target && nextTarget < subEnd { subEnd = nextTarget }
				}
				var extensionErr error
				effectiveType, subtable, extensionErr = parseOpenTypeGSUBExtensionSubtable(data[target:subEnd])
				if extensionErr != nil {
					return nil, fmt.Errorf("goheadless: invalid GSUB extension lookup %d: %w", lookupIndex, extensionErr)
				}
				// The ExtensionSubst lookup-type invariant applies to every
				// wrapper, including valid GSUB types that this executor skips.
				// Check consistency before the supported-type filter so an
				// unsupported wrapper cannot hide a mixed-type Lookup.
				if haveExtensionWrappedType && effectiveType != extensionWrappedType {
					return nil, fmt.Errorf("goheadless: inconsistent GSUB ExtensionSubst lookup types %d and %d", extensionWrappedType, effectiveType)
				}
				extensionWrappedType = effectiveType
				haveExtensionWrappedType = true
				if effectiveType != 1 && effectiveType != 2 && effectiveType != 3 && effectiveType != 4 && effectiveType != 8 {
					continue
				}
			} else {
				target := start + subOffset
				subEnd := nextBoundary(sortedStarts, target, len(data))
				nextSubtable := nextBoundary(ordered, subOffset, int(^uint(0)>>1))
				if nextSubtable != int(^uint(0)>>1) {
					nextTarget := start + nextSubtable
					if nextTarget > target && nextTarget < subEnd { subEnd = nextTarget }
				}
				subtable = data[target:subEnd]
			}
			if effectiveType == 1 {
				substitutions, parseErr := parseOpenTypeSingleSubstitutionSubtable(subtable, metrics.GlyphCount)
				if parseErr != nil { return nil, fmt.Errorf("goheadless: invalid GSUB single lookup %d: %w", lookupIndex, parseErr) }
				singleSubtables = append(singleSubtables, substitutions)
				continue
			}
			if effectiveType == 2 {
				sequences, parseErr := parseOpenTypeMultipleSubstitutionSubtable(subtable, metrics.GlyphCount)
				if parseErr != nil { return nil, fmt.Errorf("goheadless: invalid GSUB multiple lookup %d: %w", lookupIndex, parseErr) }
				multipleSubtables = append(multipleSubtables, sequences)
				continue
			}
			if effectiveType == 3 {
				alternates, parseErr := parseOpenTypeAlternateSubstitutionSubtable(subtable, metrics.GlyphCount)
				if parseErr != nil { return nil, fmt.Errorf("goheadless: invalid GSUB alternate lookup %d: %w", lookupIndex, parseErr) }
				alternateSubtables = append(alternateSubtables, alternates)
				continue
			}
			if effectiveType == 8 {
				rule, parseErr := parseOpenTypeReverseChainSingleSubstitutionSubtable(subtable, metrics.GlyphCount)
				if parseErr != nil { return nil, fmt.Errorf("goheadless: invalid GSUB reverse-chain lookup %d: %w", lookupIndex, parseErr) }
				reverseChainRules = append(reverseChainRules, rule)
				continue
			}
			rules, parseErr := parseOpenTypeLigatureSubtable(subtable, metrics.GlyphCount)
			if parseErr != nil { return nil, parseErr }
			for first, entries := range rules { combinedRules[first] = append(combinedRules[first], entries...) }
		}
		effectiveLookupType := lookupType
		if lookupType == 7 {
			switch {
			case len(singleSubtables) > 0: effectiveLookupType = 1
			case len(multipleSubtables) > 0: effectiveLookupType = 2
			case len(alternateSubtables) > 0: effectiveLookupType = 3
			case len(reverseChainRules) > 0: effectiveLookupType = 8
			case len(combinedRules) > 0: effectiveLookupType = 4
			}
		}
		result = append(result, openTypeGSUBLigatureLookup{LookupIndex: lookupIndex, LookupType: effectiveLookupType, Rules: combinedRules, ReverseChainRules: reverseChainRules, AlternateSubtables: alternateSubtables, MultipleSubtables: multipleSubtables, SingleSubtables: singleSubtables, LookupFlag: lookupFlag, MarkFilteringSet: markFilteringSet, GlyphDefinition: glyphDefinition})
	}
	return result, nil
}



// selectOpenTypeFeatureVariations returns alternate Feature tables for the
// first FeatureVariationRecord whose complete ConditionSet matches coords.
// Condition bounds are inclusive F2DOT14 values. A zero ConditionSet offset
// represents an unconditional record; a zero substitution offset has no
// replacements. Returned feature slices are independent copies.
func selectOpenTypeFeatureVariations(data []byte, offset int, axes []FontVariationAxis, coords map[string]float64, featureCount int, tag string) (map[int][]byte, error) {
	alternates := make(map[int][]byte)
	if offset == 0 {
		return alternates, nil
	}
	// Keep the selection path safe when called independently of the layout
	// parser. The lookup-count ceiling accepts every uint16 lookup index here;
	// the enclosing layout validator checks the actual LookupList count.
	if err := validateOpenTypeFeatureVariations(data, offset, featureCount, 1<<16, tag); err != nil {
		return nil, err
	}
	// Validate the complete normalized-coordinate input, not only axes that
	// happen to be referenced by a ConditionTable in the selected record.
	axisTags := make(map[string]struct{}, len(axes))
	for _, axis := range axes {
		if len(axis.Tag) != 4 {
			return nil, fmt.Errorf("goheadless: %s variation axis has invalid tag %q", tag, axis.Tag)
		}
		for _, character := range []byte(axis.Tag) {
			if character < 0x20 || character > 0x7e {
				return nil, fmt.Errorf("goheadless: %s variation axis has invalid tag %q", tag, axis.Tag)
			}
		}
		if _, exists := axisTags[axis.Tag]; exists {
			return nil, fmt.Errorf("goheadless: %s variation axes contain duplicate tag %q", tag, axis.Tag)
		}
		axisTags[axis.Tag] = struct{}{}
	}
	for axisTag, coordinate := range coords {
		if _, ok := axisTags[axisTag]; !ok {
			return nil, fmt.Errorf("goheadless: %s has normalized coordinate for unknown axis %q", tag, axisTag)
		}
		if math.IsNaN(coordinate) || math.IsInf(coordinate, 0) || coordinate < -1 || coordinate > 1 {
			return nil, fmt.Errorf("goheadless: %s axis %q has invalid normalized coordinate %v", tag, axisTag, coordinate)
		}
	}
	if offset < 0 || offset > len(data)-8 {
		return nil, fmt.Errorf("goheadless: invalid %s FeatureVariations offset", tag)
	}
	if binary.BigEndian.Uint16(data[offset:]) != 1 || binary.BigEndian.Uint16(data[offset+2:]) != 0 {
		return nil, fmt.Errorf("goheadless: unsupported %s FeatureVariations version", tag)
	}
	recordCount := uint64(binary.BigEndian.Uint32(data[offset+4:]))
	if recordCount > uint64((len(data)-offset-8)/8) {
		return nil, fmt.Errorf("goheadless: truncated %s FeatureVariationRecords", tag)
	}
	// Do an explicit selector-side preflight of every record's two nested
	// offsets before evaluating any condition. Besides the full structural
	// validator above, this keeps first-match selection from ever observing
	// a table whose later record aliases the header or record array.
	minimumNestedOffset := uint64(8) + recordCount*8
	for recordIndex := uint64(0); recordIndex < recordCount; recordIndex++ {
		record := offset + 8 + int(recordIndex*8)
		for _, raw := range []uint32{
			binary.BigEndian.Uint32(data[record:]),
			binary.BigEndian.Uint32(data[record+4:]),
		} {
			if raw != 0 && uint64(raw) < minimumNestedOffset {
				return nil, fmt.Errorf("goheadless: invalid %s FeatureVariationRecord %d nested table offset %d overlaps header or records", tag, recordIndex, raw)
			}
		}
	}
	for recordIndex := uint64(0); recordIndex < recordCount; recordIndex++ {
		record := offset + 8 + int(recordIndex*8)
		conditionOffset := uint64(binary.BigEndian.Uint32(data[record:]))
		substitutionOffset := uint64(binary.BigEndian.Uint32(data[record+4:]))
		matches := true
		if conditionOffset != 0 {
			if conditionOffset > uint64(len(data)-offset-2) {
				return nil, fmt.Errorf("goheadless: %s FeatureVariationRecord %d ConditionSet out of bounds", tag, recordIndex)
			}
			condition := offset + int(conditionOffset)
			conditionCount := int(binary.BigEndian.Uint16(data[condition:]))
			if conditionCount > (len(data)-condition-2)/4 {
				return nil, fmt.Errorf("goheadless: truncated %s ConditionSet", tag)
			}
			for conditionIndex := 0; conditionIndex < conditionCount; conditionIndex++ {
				relative := uint64(binary.BigEndian.Uint32(data[condition+2+conditionIndex*4:]))
				if relative > uint64(len(data)-condition-2) {
					return nil, fmt.Errorf("goheadless: %s condition offset out of bounds", tag)
				}
				conditionTable := condition + int(relative)
				if conditionTable > len(data)-8 || binary.BigEndian.Uint16(data[conditionTable:]) != 1 {
					return nil, fmt.Errorf("goheadless: unsupported or truncated %s condition format", tag)
				}
				axisIndex := int(binary.BigEndian.Uint16(data[conditionTable+2:]))
				if axisIndex >= len(axes) {
					return nil, fmt.Errorf("goheadless: %s condition axis index %d out of range", tag, axisIndex)
				}
				axis := axes[axisIndex]
				coordinate, ok := coords[axis.Tag]
				if !ok {
					coordinate = 0
				}
				if math.IsNaN(coordinate) || math.IsInf(coordinate, 0) {
					return nil, fmt.Errorf("goheadless: %s axis %q has a non-finite normalized coordinate", tag, axis.Tag)
				}
				if coordinate < -1 || coordinate > 1 {
					return nil, fmt.Errorf("goheadless: %s axis %q normalized coordinate %v is outside [-1, +1]", tag, axis.Tag, coordinate)
				}
				minimum := float64(int16(binary.BigEndian.Uint16(data[conditionTable+4:]))) / 16384
				maximum := float64(int16(binary.BigEndian.Uint16(data[conditionTable+6:]))) / 16384
				// Validate and evaluate every condition in the set. A prior
				// non-match must not hide a malformed later condition.
				if coordinate < minimum || coordinate > maximum {
					matches = false
				}
			}
		}
		if !matches {
			continue
		}
		if substitutionOffset == 0 {
			return alternates, nil
		}
		if substitutionOffset > uint64(len(data)-offset-6) {
			return nil, fmt.Errorf("goheadless: %s FeatureTableSubstitution out of bounds", tag)
		}
		substitution := offset + int(substitutionOffset)

		// Bound FeatureTableSubstitution by the next sibling nested table,
		// including ConditionSets from later records.
		substitutionEnd := len(data)
		for i := uint64(0); i < recordCount; i++ {
			recordStart := offset + 8 + int(i*8)
			for _, raw := range []uint32{binary.BigEndian.Uint32(data[recordStart:]), binary.BigEndian.Uint32(data[recordStart+4:])} {
				if raw == 0 {
					continue
				}
				sibling := offset + int(raw)
				if sibling > substitution && sibling < substitutionEnd {
					substitutionEnd = sibling
				}
			}
		}
		if substitutionEnd-substitution < 6 {
			return nil, fmt.Errorf("goheadless: truncated %s FeatureTableSubstitution header", tag)
		}
		if binary.BigEndian.Uint16(data[substitution:]) != 1 || binary.BigEndian.Uint16(data[substitution+2:]) != 0 {
			return nil, fmt.Errorf("goheadless: unsupported %s FeatureTableSubstitution version", tag)
		}
		count := int(binary.BigEndian.Uint16(data[substitution+4:]))
		if count > (substitutionEnd-substitution-6)/6 {
			return nil, fmt.Errorf("goheadless: truncated %s FeatureTableSubstitution records", tag)
		}
		featureStarts := make([]int, count)
		featureIndices := make([]int, count)
		for i := 0; i < count; i++ {
			entry := substitution + 6 + i*6
			featureIndices[i] = int(binary.BigEndian.Uint16(data[entry:]))
			relative := uint64(binary.BigEndian.Uint32(data[entry+2:]))
			if featureIndices[i] >= featureCount || relative > uint64(substitutionEnd-substitution-4) {
				return nil, fmt.Errorf("goheadless: %s alternate feature record out of bounds", tag)
			}
			featureStarts[i] = substitution + int(relative)
		}
		orderedFeatureStarts := append([]int(nil), featureStarts...)
		sort.Ints(orderedFeatureStarts)
		for i, feature := range featureStarts {
			featureEnd := substitutionEnd
			if next := sort.Search(len(orderedFeatureStarts), func(j int) bool { return orderedFeatureStarts[j] > feature }); next < len(orderedFeatureStarts) {
				featureEnd = orderedFeatureStarts[next]
			}
			if feature > featureEnd-4 {
				return nil, fmt.Errorf("goheadless: %s alternate feature table truncated", tag)
			}
			alternates[featureIndices[i]] = append([]byte(nil), data[feature:featureEnd]...)
		}
		return alternates, nil
	}
	return alternates, nil
}

// selectOpenTypeDefaultFeatures selects required and optional feature indices
// from DFLT, falling back to latn. It preserves LangSys feature order and only
// returns records tagged rlig or liga.
// validateOpenTypeScriptLanguageTags validates optional four-byte OpenType tags.
func validateOpenTypeScriptLanguageTags(scriptTag, languageTag string) error {
	for _, item := range []struct{name, tag string}{{"script", scriptTag}, {"language", languageTag}} {
		if item.tag == "" { continue }
		if len(item.tag) != 4 {
			return fmt.Errorf("goheadless: OpenType %s tag must contain exactly four ASCII bytes", item.name)
		}
		for i := 0; i < len(item.tag); i++ {
			if item.tag[i] < 0x20 || item.tag[i] > 0x7e {
				return fmt.Errorf("goheadless: OpenType %s tag contains a non-printable byte", item.name)
			}
		}
	}
	return nil
}

func selectOpenTypeDefaultFeatures(data []byte, scriptOffset, featureOffset int, tableTag string, alternateFeatureTags ...string) ([]int, error) {
	return selectOpenTypeDefaultFeaturesForScriptLanguage(data, scriptOffset, featureOffset, tableTag, "", "", alternateFeatureTags...)
}

func selectOpenTypeDefaultFeaturesForScriptLanguage(data []byte, scriptOffset, featureOffset int, tableTag, requestedScriptTag, requestedLanguageTag string, alternateFeatureTags ...string) ([]int, error) {
	if err := validateOpenTypeScriptLanguageTags(requestedScriptTag, requestedLanguageTag); err != nil { return nil, err }
	alternateTags := make(map[string]bool, len(alternateFeatureTags))
	for _, tag := range alternateFeatureTags {
		valid := tag == "aalt" || tag == "salt"
		if len(tag) == 4 && tag[:2] == "ss" {
			valid = tag[2] >= '0' && tag[2] <= '2' && tag[3] >= '0' && tag[3] <= '9' && tag != "ss00" && tag <= "ss20"
		}
		if len(tag) == 4 && tag[:2] == "cv" {
			valid = tag[2] >= '0' && tag[2] <= '9' && tag[3] >= '0' && tag[3] <= '9' && tag != "cv00"
		}
		if !valid {
			return nil, fmt.Errorf("goheadless: unsupported %s alternate feature tag %q", tableTag, tag)
		}
		alternateTags[tag] = true
	}
	if scriptOffset < 0 || scriptOffset > len(data)-2 || featureOffset < 0 || featureOffset > len(data)-2 {
		return nil, fmt.Errorf("goheadless: invalid %s ScriptList or FeatureList offset", tableTag)
	}
	scriptCount := int(binary.BigEndian.Uint16(data[scriptOffset:]))
	if scriptCount > (len(data)-scriptOffset-2)/6 {
		return nil, fmt.Errorf("goheadless: truncated %s ScriptList records", tableTag)
	}
	scriptRecordsEnd := 2 + scriptCount*6
	type scriptEntry struct { tag string; offset int }
	scripts := make([]scriptEntry, 0, scriptCount)
	seenScriptOffsets := make(map[int]bool, scriptCount)
	previousScriptTag := ""
	for i := 0; i < scriptCount; i++ {
		record := data[scriptOffset+2+i*6 : scriptOffset+8+i*6]
		tag := string(record[:4])
		if i > 0 && tag <= previousScriptTag { return nil, fmt.Errorf("goheadless: %s ScriptRecords are not sorted by unique ScriptTag", tableTag) }
		previousScriptTag = tag
		offset := int(binary.BigEndian.Uint16(record[4:6]))
		if offset < scriptRecordsEnd || offset > len(data)-scriptOffset-4 { return nil, fmt.Errorf("goheadless: %s ScriptRecord %q offset out of bounds", tableTag, tag) }
		if seenScriptOffsets[offset] { return nil, fmt.Errorf("goheadless: %s ScriptRecords share a Script table offset", tableTag) }
		seenScriptOffsets[offset] = true
		scripts = append(scripts, scriptEntry{tag: tag, offset: offset})
	}
	selectedRelative := -1
	wantedScripts := []string{requestedScriptTag}
	if requestedScriptTag == "" { wantedScripts = []string{"DFLT", "latn"} }
	for _, wanted := range wantedScripts {
		if wanted == "" { continue }
		for _, entry := range scripts { if entry.tag == wanted { selectedRelative = entry.offset; break } }
		if selectedRelative >= 0 { break }
	}
	if requestedScriptTag != "" && selectedRelative < 0 {
		return nil, fmt.Errorf("goheadless: %s requested ScriptTag %q is not present", tableTag, requestedScriptTag)
	}
	if selectedRelative < 0 { return nil, nil }
	scriptEnd := len(data)-scriptOffset
	for _, entry := range scripts { if entry.offset > selectedRelative && entry.offset < scriptEnd { scriptEnd = entry.offset } }
	script := data[scriptOffset+selectedRelative : scriptOffset+scriptEnd]
	if len(script) < 4 { return nil, fmt.Errorf("goheadless: truncated selected %s Script", tableTag) }
	defaultOffset := int(binary.BigEndian.Uint16(script[0:2]))
	langSysCount := int(binary.BigEndian.Uint16(script[2:4]))
	scriptHeaderEnd := 4 + langSysCount*6
	if scriptHeaderEnd > len(script) { return nil, fmt.Errorf("goheadless: truncated selected %s Script LangSys records", tableTag) }
	type langEntry struct { tag string; offset int; end int }
	langEntries := make([]langEntry, 0, langSysCount+1)
	validateLangSys := func(tag string, offset int) error {
		if offset < scriptHeaderEnd || offset > len(script)-6 { return fmt.Errorf("goheadless: %s LangSysRecord %q offset out of bounds", tableTag, tag) }
		// Shared LangSys offsets are valid aliases. Preserve each record's
		// tag while reading the same immutable table bytes.
		lang := script[offset:]
		if binary.BigEndian.Uint16(lang[:2]) != 0 { return fmt.Errorf("goheadless: %s LangSysRecord %q lookupOrder is nonzero", tableTag, tag) }
		count := int(binary.BigEndian.Uint16(lang[4:6]))
		size := 6 + count*2
		if size > len(lang) { return fmt.Errorf("goheadless: %s LangSysRecord %q has truncated feature indices", tableTag, tag) }
		langEntries = append(langEntries, langEntry{tag: tag, offset: offset, end: offset+size})
		return nil
	}
	if defaultOffset != 0 {
		if err := validateLangSys("<default>", defaultOffset); err != nil { return nil, err }
	}
	previousLangTag := ""
	for i := 0; i < langSysCount; i++ {
		record := script[4+i*6 : 10+i*6]
		tag := string(record[:4])
		if i > 0 && tag <= previousLangTag { return nil, fmt.Errorf("goheadless: %s LangSysRecords are not sorted by unique LangSysTag", tableTag) }
		previousLangTag = tag
		if err := validateLangSys(tag, int(binary.BigEndian.Uint16(record[4:6]))); err != nil { return nil, err }
	}
	for i := range langEntries {
		for j := i+1; j < len(langEntries); j++ {
			if langEntries[i].offset != langEntries[j].offset &&
				langEntries[i].offset < langEntries[j].end && langEntries[j].offset < langEntries[i].end {
				return nil, fmt.Errorf("goheadless: %s LangSys tables %q and %q overlap", tableTag, langEntries[i].tag, langEntries[j].tag)
			}
		}
	}
	// If the requested language is absent, fall back to the Script's default LangSys.
	selectedLangOffset := defaultOffset
	if requestedLanguageTag != "" {
		for _, entry := range langEntries {
			if entry.tag == requestedLanguageTag { selectedLangOffset = entry.offset; break }
		}
	}
	if selectedLangOffset == 0 { return nil, nil }
	langSys := script[selectedLangOffset:]
	if lookupOrder := binary.BigEndian.Uint16(langSys[:2]); lookupOrder != 0 { return nil, fmt.Errorf("goheadless: selected %s default LangSys lookupOrder is nonzero", tableTag) }
	required := int(binary.BigEndian.Uint16(langSys[2:4]))
	count := int(binary.BigEndian.Uint16(langSys[4:6]))
	if count > (len(langSys)-6)/2 { return nil, fmt.Errorf("goheadless: truncated selected %s feature indices", tableTag) }
	featureCount := int(binary.BigEndian.Uint16(data[featureOffset:]))
	if featureCount > (len(data)-featureOffset-2)/6 { return nil, fmt.Errorf("goheadless: truncated %s FeatureList records", tableTag) }
	indices := make([]int, 0, count+1)
	if required != 0xffff {
		indices = append(indices, required)
	}
	for i := 0; i < count; i++ {
		indices = append(indices, int(binary.BigEndian.Uint16(langSys[6+i*2:])))
	}
	// Validate the entire FeatureList directory before consuming selected
	// records. Feature tables must be disjoint and their lookup arrays bounded.
	featureRecordsEnd := 2 + featureCount*6
	type featureEntry struct { tag string; start int; end int }
	featureEntries := make([]featureEntry, 0, featureCount)
	featureOffsets := make([]int, featureCount)
	seenFeatureOffsets := make(map[int]bool, featureCount)
	previousFeatureTag := ""
	for i := 0; i < featureCount; i++ {
		record := data[featureOffset+2+i*6 : featureOffset+8+i*6]
		tag := string(record[:4])
		if i > 0 && tag < previousFeatureTag { return nil, fmt.Errorf("goheadless: %s FeatureRecords are not sorted by FeatureTag", tableTag) }
		previousFeatureTag = tag
		offset := int(binary.BigEndian.Uint16(record[4:6]))
		if offset < featureRecordsEnd || offset > len(data)-featureOffset-4 { return nil, fmt.Errorf("goheadless: %s FeatureRecord %q offset out of bounds", tableTag, tag) }
		if seenFeatureOffsets[offset] { return nil, fmt.Errorf("goheadless: %s FeatureRecords share a Feature table offset", tableTag) }
		seenFeatureOffsets[offset] = true
		featureOffsets[i] = offset
	}
	orderedFeatureOffsets := append([]int(nil), featureOffsets...)
	sort.Ints(orderedFeatureOffsets)
	for i := 0; i < featureCount; i++ {
		record := data[featureOffset+2+i*6 : featureOffset+8+i*6]
		tag := string(record[:4])
		offset := featureOffsets[i]
		featureEnd := len(data)-featureOffset
		if next := sort.Search(len(orderedFeatureOffsets), func(j int) bool { return orderedFeatureOffsets[j] > offset }); next < len(orderedFeatureOffsets) && orderedFeatureOffsets[next] < featureEnd {
			featureEnd = orderedFeatureOffsets[next]
		}
		feature := data[featureOffset+offset : featureOffset+featureEnd]
		if len(feature) < 4 { return nil, fmt.Errorf("goheadless: %s FeatureRecord %q has a truncated Feature header", tableTag, tag) }
		lookupCount := int(binary.BigEndian.Uint16(feature[2:4]))
		size := 4 + lookupCount*2
		if size > len(feature) { return nil, fmt.Errorf("goheadless: %s FeatureRecord %q has truncated lookup indices", tableTag, tag) }
		paramsOffset := int(binary.BigEndian.Uint16(feature[:2]))
		if paramsOffset != 0 && (paramsOffset < size || paramsOffset >= len(feature)) { return nil, fmt.Errorf("goheadless: %s FeatureRecord %q has invalid FeatureParams offset", tableTag, tag) }
		featureEntries = append(featureEntries, featureEntry{tag: tag, start: offset, end: offset+size})
	}
	sort.Slice(featureEntries, func(i, j int) bool {
		if featureEntries[i].start != featureEntries[j].start { return featureEntries[i].start < featureEntries[j].start }
		return featureEntries[i].end < featureEntries[j].end
	})
	if len(featureEntries) > 1 {
		maxEnd := featureEntries[0].end
		maxEntry := featureEntries[0]
		for _, entry := range featureEntries[1:] {
			if entry.start < maxEnd {
				return nil, fmt.Errorf("goheadless: %s Feature tables %q and %q overlap", tableTag, maxEntry.tag, entry.tag)
			}
			if entry.end > maxEnd {
				maxEnd = entry.end
				maxEntry = entry
			}
		}
	}

	// Validate every LangSys reference before filtering unsupported feature tags.
	for _, index := range indices {
		if index < 0 || index >= featureCount { return nil, fmt.Errorf("goheadless: selected %s feature index out of range", tableTag) }
	}
	result := make([]int, 0, len(indices))
	seen := make(map[int]bool)
	for _, index := range indices {
		if seen[index] {
			continue
		}
		seen[index] = true
		record := data[featureOffset+2+index*6 : featureOffset+8+index*6]
		tag := string(record[:4])
		// LangSys RequiredFeatureIndex is mandatory regardless of its
		// FeatureTag; the allow-list applies only to optional features.
		if index == required || tag == "ccmp" || tag == "locl" || tag == "rlig" || tag == "liga" || alternateTags[tag] {
			result = append(result, index)
		}
	}
	return result, nil
}
