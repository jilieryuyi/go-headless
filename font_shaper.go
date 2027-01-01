package goheadless

import (
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"strings"
	"unicode/utf8"
)

// SFNTShaper maps Unicode scalars through a single font's cmap and horizontal
// metrics. It selects default GSUB ccmp/locl/rlig/liga features plus explicitly
// requested aalt/salt/ssXX/cvXX alternates, supports coordinate-driven GSUB
// FeatureVariations, and applies legacy kerning plus supported GPOS positioning.
// ScriptTag and LanguageTag can select an explicit OpenType Script/LangSys;
// an absent requested language falls back to the script's default LangSys.
// Bidi, full grapheme shaping, and font fallback are not yet implemented.
type SFNTShaper struct {
	Font *FontContainer
	// DevicePPEM selects classic GPOS Device-table pixel adjustments; zero disables them.
	DevicePPEM uint16
	// VariationCoordinates supplies design-space fvar axis values for shaping.
	// Missing axes use their fvar defaults; unknown axes are rejected.
	VariationCoordinates map[string]float64
	// ScriptTag selects an explicit OpenType ScriptRecord (for example, "latn").
	// Empty preserves the default DFLT-then-latn selection.
	ScriptTag string
	// LanguageTag selects a LangSys within the selected script (for example, "ENG ").
	// Empty selects the default LangSys; an unavailable language falls back to default.
	LanguageTag string
	// AlternateFeatureTags requests OpenType alternate features such as aalt, salt, ss01, or cv01.
	// Alternates are not enabled implicitly; the first encoded alternate is selected for rendering.
	AlternateFeatureTags []string
	// DisableKerning disables legacy kern-table adjustments and the GPOS kern feature.
	DisableKerning bool
}

func (s SFNTShaper) ShapeText(text string, style TextStyle) (ShapedText, error) {
	var out ShapedText
	if s.Font == nil || !utf8.ValidString(text) {
		return out, errors.New("goheadless: invalid font or UTF-8 text")
	}
	if err := validateOpenTypeScriptLanguageTags(s.ScriptTag, s.LanguageTag); err != nil {
		return out, err
	}
	if strings.EqualFold(strings.TrimSpace(style.FontKerning), "none") {
		s.DisableKerning = true
	}
	size, ok := layoutLengthValue(style.FontSize)
	if !ok || size <= 0 || math.IsNaN(size) || math.IsInf(size, 0) {
		return out, errors.New("goheadless: invalid font size")
	}
	// CSS font-optical-sizing:auto maps the opsz axis to the computed font
	// size unless an explicit variation coordinate already controls that axis.
	// Work on a copy so one ShapeText call cannot mutate a reusable shaper.
	variationCoordinates, err := sfntVariationCoordinatesForStyle(s.Font, style, s.VariationCoordinates)
	if err != nil {
		return ShapedText{}, err
	}
	s.VariationCoordinates = variationCoordinates
	m, err := s.Font.Metrics()
	if err != nil {
		return out, err
	}
	ascent, descent, lineGap := float64(m.Ascent), float64(m.Descent), float64(m.LineGap)
	// OS/2 v4 introduced USE_TYPO_METRICS. When set, line layout must use
	// the typographic metrics rather than hhea; FontMetricsWithVariations
	// applies MVAR hasc/hdsc/hlgp deltas in the same user-space instance.
	if os2, ok := s.Font.Table("OS/2"); ok && len(os2) >= 2 && binary.BigEndian.Uint16(os2[:2]) >= 4 {
		if len(os2) < 96 {
			return ShapedText{}, errors.New("goheadless: truncated OS/2 version 4 metrics")
		}
		if binary.BigEndian.Uint16(os2[62:64])&0x0080 != 0 {
			variableMetrics, metricErr := s.Font.FontMetricsWithVariations(s.VariationCoordinates)
			if metricErr != nil {
				return ShapedText{}, metricErr
			}
			if !variableMetrics.HasOS2Metrics {
				return ShapedText{}, errors.New("goheadless: OS/2 typographic metrics unavailable")
			}
			ascent, descent, lineGap = variableMetrics.TypoAscent, variableMetrics.TypoDescent, variableMetrics.TypoLineGap
		}
	}
	scale := size / float64(m.UnitsPerEm)
	out.Ascent = math.Max(0, ascent*scale)
	out.Descent = math.Max(0, -descent*scale)
	out.LineGap = math.Max(0, lineGap*scale)
	runes := []rune(text)
	var prev uint16
	prevCluster := -1
	for i := 0; i < len(runes); i++ {
		r := runes[i]
		// Default-ignorable controls remain in the source cluster stream but
		// do not require cmap coverage, contribute advance, or bridge kerning.
		if isUnicodeVariationSelector(r) || isSFNTDefaultIgnorableControl(r) {
			out.Clusters = append(out.Clusters, ShapedCluster{Text: string(r)})
			prev = 0
			prevCluster = -1
			continue
		}
		glyph, err := s.Font.GlyphIndex(r)
		if err != nil {
			return ShapedText{}, err
		}
		clusterText := string(r)
		// A variation selector belongs to the preceding scalar. Resolve the
		// sequence as one glyph cluster so the selector never becomes a separate
		// visible glyph or consumes its own advance.
		if i+1 < len(runes) && isUnicodeVariationSelector(runes[i+1]) {
			// A valid Unicode variation sequence uses the first selector to
			// choose the glyph. Keep any immediately following selectors in
			// the same source cluster as Extend characters, but do not treat
			// them as additional cmap variation sequences.
			variationGlyph, variationErr := s.Font.GlyphIndexForVariation(r, runes[i+1])
			if variationErr != nil {
				return ShapedText{}, variationErr
			}
			if variationGlyph != 0 {
				glyph = variationGlyph
			}
			for i+1 < len(runes) && isUnicodeVariationSelector(runes[i+1]) {
				clusterText += string(runes[i+1])
				i++
			}
		}
		advance, _, err := s.Font.GlyphHorizontalMetricsWithVariations(glyph, s.VariationCoordinates)
		if err != nil {
			return ShapedText{}, err
		}
		if prevCluster >= 0 && !s.DisableKerning {
			kern, err := s.Font.Kerning(prev, glyph)
			if err != nil {
				return ShapedText{}, err
			}
			previous := &out.Clusters[prevCluster]
			previous.Advance += float64(kern) * scale
			if previous.Advance < 0 {
				return ShapedText{}, errors.New("goheadless: negative kerned advance")
			}
		}
		out.Clusters = append(out.Clusters, ShapedCluster{
			Text: clusterText, Advance: float64(advance) * scale, BreakAfter: r == ' ',
			GlyphID: glyph, HasGlyph: true, Font: s.Font,
			VariationCoordinates: cloneSFNTVariationCoordinates(s.VariationCoordinates),
		})
		prev = glyph
		prevCluster = len(out.Clusters) - 1
	}
	// Execute selected GSUB lookup types in their shared LookupList order.
	if err := s.applyGSUBSubstitutions(&out, scale); err != nil {
		return ShapedText{}, err
	}

	// Apply positioning after substitutions so GPOS sees final glyph IDs.
	if err := s.applyGPOSPairAdjustments(&out, scale); err != nil {
		return ShapedText{}, err
	}
	if err := ValidateShapedText(text, out); err != nil {
		return ShapedText{}, err
	}
	return out, nil
}

// automaticOpticalSizingCoordinates applies CSS automatic optical sizing to
// variable fonts that expose the OpenType opsz axis. Explicit caller coordinates
// take precedence, and the input map is never mutated.
func automaticOpticalSizingCoordinates(font *FontContainer, coordinates map[string]float64, fontSize float64, setting string) (map[string]float64, error) {
	// Always return an independent map, including the early-return cases for
	// font-optical-sizing:none and an explicitly supplied opsz coordinate.
	result := make(map[string]float64, len(coordinates)+1)
	for tag, value := range coordinates {
		result[tag] = value
	}
	if strings.EqualFold(strings.TrimSpace(setting), "none") {
		return result, nil
	}
	if _, explicitlySet := coordinates["opsz"]; explicitlySet {
		return result, nil
	}
	axes, err := font.VariationAxes()
	if err != nil {
		return nil, err
	}
	hasOpticalSize := false
	for _, axis := range axes {
		if axis.Tag == "opsz" {
			hasOpticalSize = true
			break
		}
	}
	if !hasOpticalSize {
		return result, nil
	}
	result["opsz"] = fontSize
	return result, nil
}

// applyOpenTypeContextSubstitutionRule matches the visible glyph sequence and
// applies nested SingleSubst, LigatureSubst, and ContextSubst records in encoded order.
func applyOpenTypeContextSubstitutionRule(clusters *[]ShapedCluster, start int, rule *openTypeContextSubstitutionRule, substitutions map[uint16]openTypeSingleSubstitutionLookup, ligatures map[uint16]map[uint16][]openTypeLigatureRule) bool {
	return applyOpenTypeContextSubstitutionRuleWithFlags(clusters, start, rule, substitutions, ligatures, 0, 0, nil, nil, nil)
}

func applyOpenTypeContextSubstitutionRuleWithFlags(clusters *[]ShapedCluster, start int, rule *openTypeContextSubstitutionRule, substitutions map[uint16]openTypeSingleSubstitutionLookup, ligatures map[uint16]map[uint16][]openTypeLigatureRule, lookupFlag, markFilteringSet uint16, gdef *gposGlyphDefinition, nestedFlags, nestedMarkSets map[uint16]uint16) bool {
	matched, _, _ := applyOpenTypeContextSubstitutionRuleGraph(clusters, start, rule, substitutions, nil, ligatures, nil, nil, nil, lookupFlag, markFilteringSet, gdef, nestedFlags, nestedMarkSets, nil, 0)
	return matched
}

// applyOpenTypeContextSubstitutionRuleGraph executes contextual actions in
// encoded order, including recursively referenced ContextSubst lookups.
// removedPositions are expressed in the cluster-index space at function entry.
func applyOpenTypeContextSubstitutionRuleGraph(clusters *[]ShapedCluster, start int, rule *openTypeContextSubstitutionRule, substitutions map[uint16]openTypeSingleSubstitutionLookup, multiples map[uint16]openTypeMultipleSubstitutionLookup, ligatures map[uint16]map[uint16][]openTypeLigatureRule, nestedContexts map[uint16][]*openTypeContextSubstitutionRule, nestedReverseChains map[uint16][]*openTypeReverseChainSingleSubstitutionRule, nestedChainContexts map[uint16][]*openTypeChainContextSubstitutionRule, lookupFlag, markFilteringSet uint16, gdef *gposGlyphDefinition, nestedFlags, nestedMarkSets map[uint16]uint16, path *openTypeGSUBNestedLookupPath, depth int) (bool, []int, error) {
	return applyOpenTypeContextSubstitutionRuleGraphWithMapping(clusters, start, rule, substitutions, multiples, ligatures, nestedContexts, nestedReverseChains, nestedChainContexts, lookupFlag, markFilteringSet, gdef, nestedFlags, nestedMarkSets, path, depth, nil)
}

// cloneOpenTypeShapedClusters snapshots cluster values without sharing the
// mutable ligature-component slices. Contextual GSUB rollback must restore
// source-component metadata even when a nested ligature grows or rewrites it.
func cloneOpenTypeShapedClusters(clusters []ShapedCluster) []ShapedCluster {
	if clusters == nil {
		return nil
	}
	cloned := make([]ShapedCluster, len(clusters))
	copy(cloned, clusters)
	for i := range cloned {
		if clusters[i].LigatureComponents != nil {
			cloned[i].LigatureComponents = make([]string, len(clusters[i].LigatureComponents))
			copy(cloned[i].LigatureComponents, clusters[i].LigatureComponents)
		}
	}
	return cloned
}

func applyOpenTypeContextSubstitutionRuleGraphWithMapping(clusters *[]ShapedCluster, start int, rule *openTypeContextSubstitutionRule, substitutions map[uint16]openTypeSingleSubstitutionLookup, multiples map[uint16]openTypeMultipleSubstitutionLookup, ligatures map[uint16]map[uint16][]openTypeLigatureRule, nestedContexts map[uint16][]*openTypeContextSubstitutionRule, nestedReverseChains map[uint16][]*openTypeReverseChainSingleSubstitutionRule, nestedChainContexts map[uint16][]*openTypeChainContextSubstitutionRule, lookupFlag, markFilteringSet uint16, gdef *gposGlyphDefinition, nestedFlags, nestedMarkSets map[uint16]uint16, path *openTypeGSUBNestedLookupPath, depth int, positionMap *[]int) (matchedResult bool, removedResult []int, resultErr error) {
	defer func() {
		if resultErr != nil {
			matchedResult = false
			removedResult = nil
		}
	}()
	if clusters == nil || rule == nil || len(rule.Input) == 0 || start < 0 || start >= len(*clusters) {
		return false, nil, nil
	}
	if err := validateOpenTypeGSUBLookupFlagReservedBits(lookupFlag); err != nil {
		return false, nil, err
	}
	// A contextual lookup is one ordered operation: if a nested action fails,
	// restore every substitution/removal made by this rule before returning.
	originalClusters := cloneOpenTypeShapedClusters(*clusters)
	originalPositionMap := []int(nil)
	if positionMap != nil {
		originalPositionMap = append([]int(nil), (*positionMap)...)
	}
	defer func() {
		if resultErr != nil {
			*clusters = originalClusters
			if positionMap != nil {
				*positionMap = originalPositionMap
			}
			return
		}
		if !matchedResult && positionMap != nil {
			*positionMap = originalPositionMap
		}
	}()
	contextFilter := gsubLookupFilter{lookupFlag: lookupFlag, markFilteringSet: markFilteringSet, glyphDefinition: gdef}
	// ContextSubst is invoked at its first input glyph. LookupFlags may skip
	// ignored glyphs between subsequent input positions, but must not advance
	// the starting position to a later glyph; doing so lets an ignored mark
	// trigger a contextual substitution intended for the following base.
	if !(*clusters)[start].HasGlyph || gsubLookupIgnoresGlyph(contextFilter, (*clusters)[start].GlyphID) {
		return false, nil, nil
	}
	if positionMap != nil {
		*positionMap = make([]int, len(*clusters))
		for i := range *positionMap {
			(*positionMap)[i] = i
		}
	}
	sequencePositions := make([]int, len(rule.Input))
	originPositions := make([]int, len(*clusters))
	for i := range originPositions {
		originPositions[i] = i
	}
	position := start
	for sequenceIndex, coverage := range rule.Input {
		if sequenceIndex > 0 {
			for position < len(*clusters) && (!(*clusters)[position].HasGlyph || gsubLookupIgnoresGlyph(contextFilter, (*clusters)[position].GlyphID)) {
				position++
			}
		}
		if position >= len(*clusters) {
			return false, nil, nil
		}
		cluster := (*clusters)[position]
		found := false
		for _, glyph := range coverage {
			if glyph == cluster.GlyphID {
				found = true
				break
			}
		}
		if !found {
			return false, nil, nil
		}
		sequencePositions[sequenceIndex] = position
		position++
	}
	removedOrigins := make([]int, 0)
	removedOriginSet := make(map[int]struct{})
	remapAfterRemoval := func(removed []int, target int) {
		if len(removed) == 0 {
			return
		}
		removedSet := make(map[int]struct{}, len(removed))
		for _, p := range removed {
			removedSet[p] = struct{}{}
		}
		for i, oldPosition := range sequencePositions {
			if oldPosition <= target {
				continue
			}
			wasRemoved := false
			shift := 0
			for _, removedPosition := range removed {
				if removedPosition == oldPosition {
					wasRemoved = true
				}
				if removedPosition < oldPosition {
					shift++
				}
			}
			if wasRemoved {
				sequencePositions[i] = target
			} else {
				sequencePositions[i] = oldPosition - shift
			}
		}
		nextOrigins := make([]int, 0, len(originPositions)-len(removedSet))
		for i, origin := range originPositions {
			if _, remove := removedSet[i]; remove {
				continue
			}
			nextOrigins = append(nextOrigins, origin)
		}
		remainingOrigins := make(map[int]struct{}, len(nextOrigins))
		for _, origin := range nextOrigins {
			remainingOrigins[origin] = struct{}{}
		}
		// Preserve the order reported by the nested ligature operation. Iterating
		// a map here made removal coordinates nondeterministic across executions.
		removedCandidates := make([]int, 0, len(removed))
		seenCandidates := make(map[int]struct{}, len(removed))
		for _, position := range removed {
			if position < 0 || position >= len(originPositions) {
				continue
			}
			origin := originPositions[position]
			if _, seen := seenCandidates[origin]; seen {
				continue
			}
			seenCandidates[origin] = struct{}{}
			removedCandidates = append(removedCandidates, origin)
		}
		for _, origin := range removedCandidates {
			if _, remains := remainingOrigins[origin]; remains {
				continue
			}
			if _, reported := removedOriginSet[origin]; !reported {
				removedOrigins = append(removedOrigins, origin)
				removedOriginSet[origin] = struct{}{}
			}
		}
		if positionMap != nil {
			for i, oldPosition := range *positionMap {
				if _, consumed := removedSet[oldPosition]; consumed {
					(*positionMap)[i] = target
					continue
				}
				shift := 0
				for _, removedPosition := range removed {
					if removedPosition < oldPosition {
						shift++
					}
				}
				(*positionMap)[i] = oldPosition - shift
			}
		}
		originPositions = nextOrigins
	}
	for _, record := range rule.Records {
		if int(record.SequenceIndex) >= len(sequencePositions) {
			return false, nil, fmt.Errorf("goheadless: GSUB contextual sequence index %d out of range", record.SequenceIndex)
		}
		target := sequencePositions[record.SequenceIndex]
		if target < 0 {
			// A preceding action deleted this source glyph, so later records
			// for the same SequenceIndex have no target and must be skipped.
			continue
		}
		if target >= len(*clusters) {
			return false, nil, errors.New("goheadless: GSUB contextual target position out of range")
		}
		nestedFlag := nestedFlags[record.LookupListIndex]
		if err := validateOpenTypeGSUBLookupFlagReservedBits(nestedFlag); err != nil {
			return false, nil, fmt.Errorf("goheadless: invalid nested GSUB lookup %d: %w", record.LookupListIndex, err)
		}
		nestedFilter := gsubLookupFilter{lookupFlag: nestedFlag, markFilteringSet: nestedMarkSets[record.LookupListIndex], glyphDefinition: gdef}
		if !(*clusters)[target].HasGlyph || gsubLookupIgnoresGlyph(nestedFilter, (*clusters)[target].GlyphID) {
			continue
		}
		if rules, ok := ligatures[record.LookupListIndex]; ok {
			updated, consumedPositions, matched := applyOpenTypeNestedLigatureFiltered(*clusters, target, rules, nestedFilter)
			if matched {
				*clusters = updated
				remapAfterRemoval(consumedPositions, target)
			}
		}
		for _, subtable := range substitutions[record.LookupListIndex] {
			if output, ok := subtable[(*clusters)[target].GlyphID]; ok {
				(*clusters)[target].GlyphID = output
				break
			}
		}
		if subtables, ok := multiples[record.LookupListIndex]; ok {
			for _, subtable := range subtables {
				outputs, matched := subtable[(*clusters)[target].GlyphID]
				if !matched {
					continue
				}
				original := (*clusters)[target]
				replacements := make([]ShapedCluster, len(outputs))
				for i, glyph := range outputs {
					replacement := original
					replacement.GlyphID = glyph
					replacement.HasGlyph = true
					replacement.LigatureComponents = nil
					if i > 0 {
						replacement.Text = ""
						replacement.Advance = 0
					}
					replacement.BreakAfter = original.BreakAfter && i == len(outputs)-1
					replacements[i] = replacement
				}
				updated := make([]ShapedCluster, 0, len(*clusters)+len(outputs)-1)
				updated = append(updated, (*clusters)[:target]...)
				updated = append(updated, replacements...)
				updated = append(updated, (*clusters)[target+1:]...)
				*clusters = updated
				delta := len(outputs) - 1
				if delta > 0 {
					for i, oldPosition := range sequencePositions {
						if oldPosition > target {
							sequencePositions[i] = oldPosition + delta
						}
					}
					if positionMap != nil {
						for i, oldPosition := range *positionMap {
							if oldPosition > target {
								(*positionMap)[i] = oldPosition + delta
							}
						}
					}
					origin := originPositions[target]
					origins := make([]int, 0, len(originPositions)+delta)
					origins = append(origins, originPositions[:target+1]...)
					for i := 0; i < delta; i++ {
						origins = append(origins, origin)
					}
					origins = append(origins, originPositions[target+1:]...)
					originPositions = origins
				} else if delta < 0 {
					// An empty MultipleSubst sequence deletes its input glyph.
					origin := originPositions[target]
					if _, reported := removedOriginSet[origin]; !reported {
						removedOrigins = append(removedOrigins, origin)
						removedOriginSet[origin] = struct{}{}
					}
					for i, oldPosition := range sequencePositions {
						switch {
						case oldPosition == target:
							sequencePositions[i] = -1
						case oldPosition > target:
							sequencePositions[i] = oldPosition + delta
						}
					}
					if positionMap != nil {
						for i, oldPosition := range *positionMap {
							switch {
							case oldPosition == target:
								(*positionMap)[i] = -1
							case oldPosition > target:
								(*positionMap)[i] = oldPosition + delta
							}
						}
					}
					origins := make([]int, 0, len(originPositions)-1)
					origins = append(origins, originPositions[:target]...)
					origins = append(origins, originPositions[target+1:]...)
					originPositions = origins
				}
				break // OpenType applies the first matching subtable in a Lookup.
			}
		}
		if rules, ok := nestedReverseChains[record.LookupListIndex]; ok {
			if applyOpenTypeReverseChainSingleSubstitutionAt(*clusters, target, rules, nestedFilter) {
				// Reverse-chain substitution changes only the target glyph and
				// does not alter sequence positions or source-cluster mapping.
			}
		}
		if rules, ok := nestedContexts[record.LookupListIndex]; ok {
			leave := func() {}
			if path != nil {
				var enterErr error
				leave, enterErr = path.enter(record.LookupListIndex, depth+1)
				if enterErr != nil {
					return false, nil, enterErr
				}
			}
			// Keep the activation scoped to this nested lookup record. Deferring
			// release inside the closure guarantees cleanup on errors and panics
			// without retaining the activation for later sibling records.
			nestedErr := func() error {
				defer leave()
				for _, nestedRule := range rules {
					parentSequencePositions := append([]int(nil), sequencePositions...)
					parentPositionMap := []int(nil)
					if positionMap != nil {
						parentPositionMap = append([]int(nil), (*positionMap)...)
					}
					childPositionMap := []int(nil)
					matched, nestedRemoved, applyErr := applyOpenTypeContextSubstitutionRuleGraphWithMapping(clusters, target, nestedRule, substitutions, multiples, ligatures, nestedContexts, nestedReverseChains, nestedChainContexts, nestedFlags[record.LookupListIndex], nestedMarkSets[record.LookupListIndex], gdef, nestedFlags, nestedMarkSets, path, depth+1, &childPositionMap)
					if applyErr != nil {
						return applyErr
					}
					if matched {
						remapAfterRemoval(nestedRemoved, target)
						for i, currentPosition := range parentSequencePositions {
							if currentPosition >= 0 && currentPosition < len(childPositionMap) {
								sequencePositions[i] = childPositionMap[currentPosition]
							}
						}
						if positionMap != nil {
							for i, currentPosition := range parentPositionMap {
								if currentPosition >= 0 && currentPosition < len(childPositionMap) {
									(*positionMap)[i] = childPositionMap[currentPosition]
								}
							}
						}
						break
					}
				}
				return nil
			}()
			if nestedErr != nil {
				return false, nil, nestedErr
			}
		}
		if chainRules, ok := nestedChainContexts[record.LookupListIndex]; ok {
			nestedLookup := openTypeContextSubstitutionLookup{
				LookupIndex: int(record.LookupListIndex), ChainRules: chainRules,
				Substitutions: substitutions, Multiples: multiples, Ligatures: ligatures,
				NestedContexts: nestedContexts, NestedReverseChains: nestedReverseChains, NestedChainContexts: nestedChainContexts,
				LookupFlag: nestedFlags[record.LookupListIndex], MarkFilteringSet: nestedMarkSets[record.LookupListIndex],
				GlyphDefinition: gdef, NestedLookupFlags: nestedFlags, NestedMarkFilteringSets: nestedMarkSets,
			}
			for _, nestedRule := range chainRules {
				parentSequencePositions := append([]int(nil), sequencePositions...)
				parentPositionMap := []int(nil)
				if positionMap != nil {
					parentPositionMap = append([]int(nil), (*positionMap)...)
				}
				childPositionMap := []int(nil)
				matched, nestedRemoved, nestedErr := applyOpenTypeChainContextSubstitutionRuleGraphWithMapping(clusters, target, nestedRule, nestedLookup, path, depth+1, &childPositionMap)
				if nestedErr != nil {
					return false, nil, nestedErr
				}
				if matched {
					remapAfterRemoval(nestedRemoved, target)
					for i, currentPosition := range parentSequencePositions {
						if currentPosition >= 0 && currentPosition < len(childPositionMap) {
							sequencePositions[i] = childPositionMap[currentPosition]
						}
					}
					if positionMap != nil {
						for i, currentPosition := range parentPositionMap {
							if currentPosition >= 0 && currentPosition < len(childPositionMap) {
								(*positionMap)[i] = childPositionMap[currentPosition]
							}
						}
					}
					break
				}
			}
		}
	}
	return true, removedOrigins, nil
}

// applyOpenTypeChainContextSubstitutionRuleGraph matches backtrack, input,
// and lookahead sequences using the outer lookup's filtering flags, then applies
// its encoded nested actions through the shared contextual execution graph.
func applyOpenTypeChainContextSubstitutionRuleGraph(clusters *[]ShapedCluster, start int, rule *openTypeChainContextSubstitutionRule, lookup openTypeContextSubstitutionLookup, path *openTypeGSUBNestedLookupPath, depth int) (bool, error) {
	matched, _, err := applyOpenTypeChainContextSubstitutionRuleGraphWithRemovals(clusters, start, rule, lookup, path, depth)
	if err != nil {
		return false, err
	}
	return matched, nil
}

// applyOpenTypeChainContextSubstitutionRuleGraphWithRemovals also returns
// cluster positions removed by nested actions, expressed in the input slice's
// coordinate space at function entry. Parent contextual rules use these
// positions to keep later SequenceIndex actions aligned after ligatures.
func applyOpenTypeChainContextSubstitutionRuleGraphWithRemovals(clusters *[]ShapedCluster, start int, rule *openTypeChainContextSubstitutionRule, lookup openTypeContextSubstitutionLookup, path *openTypeGSUBNestedLookupPath, depth int) (bool, []int, error) {
	return applyOpenTypeChainContextSubstitutionRuleGraphWithMapping(clusters, start, rule, lookup, path, depth, nil)
}

func applyOpenTypeChainContextSubstitutionRuleGraphWithMapping(clusters *[]ShapedCluster, start int, rule *openTypeChainContextSubstitutionRule, lookup openTypeContextSubstitutionLookup, path *openTypeGSUBNestedLookupPath, depth int, positionMap *[]int) (matchedResult bool, removedResult []int, resultErr error) {
	if clusters == nil || rule == nil || start < 0 || start >= len(*clusters) || len(rule.Input) == 0 {
		return false, nil, nil
	}
	if err := validateOpenTypeGSUBLookupFlagReservedBits(lookup.LookupFlag); err != nil {
		return false, nil, err
	}
	// ChainContextSubst is transactional just like ContextSubst: a nested
	// lookup error must not expose earlier substitutions or position-map edits.
	originalClusters := cloneOpenTypeShapedClusters(*clusters)
	originalPositionMap := []int(nil)
	if positionMap != nil {
		originalPositionMap = append([]int(nil), (*positionMap)...)
	}
	defer func() {
		if resultErr != nil {
			*clusters = originalClusters
			if positionMap != nil {
				*positionMap = originalPositionMap
			}
			matchedResult = false
			removedResult = nil
		}
	}()
	filter := gsubLookupFilter{lookupFlag: lookup.LookupFlag, markFilteringSet: lookup.MarkFilteringSet, glyphDefinition: lookup.GlyphDefinition}
	ignored := func(cluster ShapedCluster) bool {
		return !cluster.HasGlyph || gsubLookupIgnoresGlyph(filter, cluster.GlyphID)
	}
	matches := func(position int, coverage []uint16) bool {
		return position >= 0 && position < len(*clusters) && !ignored((*clusters)[position]) && coverageContainsGlyph(coverage, (*clusters)[position].GlyphID)
	}
	if ignored((*clusters)[start]) || !coverageContainsGlyph(rule.Input[0], (*clusters)[start].GlyphID) {
		return false, nil, nil
	}
	cursor := start - 1
	for _, coverage := range rule.Backtrack {
		for cursor >= 0 && ignored((*clusters)[cursor]) {
			cursor--
		}
		if cursor < 0 || !matches(cursor, coverage) {
			return false, nil, nil
		}
		cursor--
	}
	sequencePositions := make([]int, len(rule.Input))
	sequencePositions[0] = start
	cursor = start + 1
	for i := 1; i < len(rule.Input); i++ {
		for cursor < len(*clusters) && ignored((*clusters)[cursor]) {
			cursor++
		}
		if cursor >= len(*clusters) || !matches(cursor, rule.Input[i]) {
			return false, nil, nil
		}
		sequencePositions[i] = cursor
		cursor++
	}
	for _, coverage := range rule.Lookahead {
		for cursor < len(*clusters) && ignored((*clusters)[cursor]) {
			cursor++
		}
		if cursor >= len(*clusters) || !matches(cursor, coverage) {
			return false, nil, nil
		}
		cursor++
	}
	// The shared graph executor uses the ContextSubst rule representation for
	// ordered SequenceIndex actions. The already matched chain context is not
	// re-evaluated, and all target positions are the same visible input stream.
	contextRule := &openTypeContextSubstitutionRule{Input: make([][]uint16, len(sequencePositions)), Records: rule.Records}
	for i, position := range sequencePositions {
		contextRule.Input[i] = []uint16{(*clusters)[position].GlyphID}
	}
	if path == nil {
		path = &openTypeGSUBNestedLookupPath{}
	}
	leave, err := path.enter(uint16(lookup.LookupIndex), depth)
	if err != nil {
		return false, nil, err
	}
	defer leave()
	matched, removed, err := applyOpenTypeContextSubstitutionRuleGraphWithMapping(clusters, start, contextRule, lookup.Substitutions, lookup.Multiples, lookup.Ligatures, lookup.NestedContexts, lookup.NestedReverseChains, lookup.NestedChainContexts, lookup.LookupFlag, lookup.MarkFilteringSet, lookup.GlyphDefinition, lookup.NestedLookupFlags, lookup.NestedMarkFilteringSets, path, depth, positionMap)
	if err != nil {
		return false, nil, err
	}
	return matched, removed, nil
}

// maxOpenTypeGSUBNestedLookupDepth bounds recursive contextual lookup actions.
const maxOpenTypeGSUBNestedLookupDepth = 16

// openTypeGSUBNestedLookupPath tracks the active LookupList indices on the
// current nested-call path. A lookup may be reused by separate sibling records,
// but re-entering it before the current call returns is a cycle.
type openTypeGSUBNestedLookupPath struct {
	active map[uint16]*uint64
}

// enter validates and records one nested lookup. The returned leave function
// releases only the activation created by this call. Keeping an activation
// token prevents a stale or repeated leave callback from clearing a later
// sibling activation of the same LookupList index.
func (path *openTypeGSUBNestedLookupPath) enter(lookupIndex uint16, depth int) (func(), error) {
	if depth >= maxOpenTypeGSUBNestedLookupDepth {
		return nil, fmt.Errorf("goheadless: GSUB nested lookup depth exceeds limit %d", maxOpenTypeGSUBNestedLookupDepth)
	}
	if path.active == nil {
		path.active = make(map[uint16]*uint64)
	}
	if _, exists := path.active[lookupIndex]; exists {
		return nil, fmt.Errorf("goheadless: cyclic GSUB nested lookup reference at index %d", lookupIndex)
	}
	activation := new(uint64)
	path.active[lookupIndex] = activation
	return func() {
		if path.active[lookupIndex] == activation {
			delete(path.active, lookupIndex)
		}
	}, nil
}

func validateOpenTypeGSUBLookupFlagReservedBits(flag uint16) error {
	if flag&0x00e0 != 0 {
		return fmt.Errorf("goheadless: GSUB LookupFlag has reserved bits set: 0x%04x", flag)
	}
	return nil
}

type gsubLookupFilter struct {
	lookupFlag       uint16
	markFilteringSet uint16
	glyphDefinition  *gposGlyphDefinition
}

func gsubLookupIgnoresGlyph(filter gsubLookupFilter, glyph uint16) bool {
	gdef := filter.glyphDefinition
	if gdef == nil || int(glyph) >= len(gdef.glyphClasses) {
		return false
	}
	switch gdef.glyphClasses[glyph] {
	case 1:
		return filter.lookupFlag&0x0002 != 0
	case 2:
		return filter.lookupFlag&0x0004 != 0
	case 3:
		if filter.lookupFlag&0x0008 != 0 {
			return true
		}
		if filter.lookupFlag&0x0010 != 0 {
			return !gdefMarkGlyphSetContains(gdef, int(filter.markFilteringSet), glyph)
		}
		attachmentType := filter.lookupFlag >> 8
		return attachmentType != 0 && (int(glyph) >= len(gdef.markAttachClasses) || gdef.markAttachClasses[glyph] != attachmentType)
	}
	return false
}

func applyOpenTypeNestedLigatureFiltered(clusters []ShapedCluster, start int, rules map[uint16][]openTypeLigatureRule, filter gsubLookupFilter) ([]ShapedCluster, []int, bool) {
	if start < 0 || start >= len(clusters) || !clusters[start].HasGlyph || gsubLookupIgnoresGlyph(filter, clusters[start].GlyphID) {
		return clusters, nil, false
	}
	current := clusters[start]
	for _, rule := range rules[current.GlyphID] {
		matchedPositions := []int{start}
		cursor := start + 1
		valid := true
		for _, component := range rule.Components {
			for cursor < len(clusters) && (!clusters[cursor].HasGlyph || gsubLookupIgnoresGlyph(filter, clusters[cursor].GlyphID)) {
				cursor++
			}
			if cursor >= len(clusters) || clusters[cursor].GlyphID != component {
				valid = false
				break
			}
			matchedPositions = append(matchedPositions, cursor)
			cursor++
		}
		if !valid || len(rule.Components) == 0 {
			continue
		}

		merged := current
		merged.GlyphID = rule.OutputGlyph
		merged.HasGlyph = true
		merged.Advance = 0
		merged.LigatureComponents = append([]string(nil), current.LigatureComponents...)
		if len(merged.LigatureComponents) == 0 {
			merged.LigatureComponents = []string{current.Text}
		}
		for _, componentPosition := range matchedPositions[1:] {
			next := clusters[componentPosition]
			if len(next.LigatureComponents) > 0 {
				merged.LigatureComponents = append(merged.LigatureComponents, next.LigatureComponents...)
			} else {
				merged.LigatureComponents = append(merged.LigatureComponents, next.Text)
			}
		}

		lastPosition := matchedPositions[len(matchedPositions)-1]
		contiguous := lastPosition-start+1 == len(matchedPositions)
		updated := append([]ShapedCluster(nil), clusters...)
		if contiguous {
			// A contiguous ligature can keep the compact historical shape:
			// concatenating its component text does not reorder source text.
			var source strings.Builder
			source.WriteString(current.Text)
			for _, position := range matchedPositions[1:] {
				source.WriteString(clusters[position].Text)
			}
			merged.Text = source.String()
			merged.BreakAfter = clusters[lastPosition].BreakAfter
			updated[start] = merged
			remove := make(map[int]bool, len(matchedPositions)-1)
			for _, position := range matchedPositions[1:] {
				remove[position] = true
			}
			compacted := make([]ShapedCluster, 0, len(clusters)-len(remove))
			for i, cluster := range updated {
				if i == start {
					compacted = append(compacted, cluster)
					continue
				}
				if !remove[i] {
					compacted = append(compacted, cluster)
				}
			}
			return compacted, matchedPositions[1:], true
		}

		// For a non-contiguous ligature, keep every source cluster in place.
		// Only the first component carries the resulting glyph; later consumed
		// glyphs become source-only continuation clusters. Interstitial clusters
		// remain in order and are tagged as belonging to this ligature span.
		// A line break is legal only after the complete ligature source span.
		finalBreakAfter := clusters[lastPosition].BreakAfter
		merged.BreakAfter = false
		updated[start] = merged
		for i := start + 1; i <= lastPosition; i++ {
			updated[i].LigatureSpanContinuation = true
			updated[i].BreakAfter = false
		}
		updated[lastPosition].BreakAfter = finalBreakAfter
		for _, position := range matchedPositions[1:] {
			continuation := updated[position]
			continuation.GlyphID = 0
			continuation.HasGlyph = false
			continuation.Advance = 0
			continuation.XOffset = 0
			continuation.YOffset = 0
			continuation.YAdvance = 0
			// Retain the consumed source cluster's flattened component mapping.
			// A nested ligature can represent multiple outer components even
			// though it occupies only one source cluster.
			if len(continuation.LigatureComponents) == 0 && continuation.Text != "" {
				continuation.LigatureComponents = []string{continuation.Text}
			} else {
				continuation.LigatureComponents = append([]string(nil), continuation.LigatureComponents...)
			}
			continuation.LigatureSpanContinuation = true
			updated[position] = continuation
		}
		// No source clusters are removed, so contextual SequenceIndex values
		// remain stable for non-contiguous ligatures.
		return updated, nil, true
	}
	return clusters, nil, false
}

// expandLigatureVariationSelectorClusters restores source-only selector and
// component clusters after the complete GSUB LookupList has executed. Deferring
// this expansion keeps contextual SequenceIndex coordinates stable while nested
// lookups are still being applied.
func expandLigatureVariationSelectorClusters(clusters []ShapedCluster) []ShapedCluster {
	var expanded []ShapedCluster
	for _, cluster := range clusters {
		components := cluster.LigatureComponents
		if len(components) < 2 || strings.Join(components, "") != cluster.Text {
			expanded = append(expanded, cluster)
			continue
		}
		hasSelectors := false
		for _, component := range components {
			_, selectors := splitTrailingVariationSelectors(component)
			if len(selectors) != 0 {
				hasSelectors = true
				break
			}
		}
		if !hasSelectors {
			expanded = append(expanded, cluster)
			continue
		}
		finalBreakAfter := cluster.BreakAfter
		for i, component := range components {
			baseText, selectors := splitTrailingVariationSelectors(component)
			continuation := ShapedCluster{Text: baseText, LigatureSpanContinuation: i > 0}
			if i == 0 {
				continuation = cluster
				continuation.Text = baseText
				continuation.BreakAfter = false
			}
			expanded = append(expanded, continuation)
			for _, selector := range selectors {
				expanded = append(expanded, ShapedCluster{Text: selector, LigatureSpanContinuation: true})
			}
		}
		if len(expanded) != 0 {
			expanded[len(expanded)-1].BreakAfter = finalBreakAfter
		}
	}
	return expanded
}

// splitTrailingVariationSelectors separates a cluster's trailing Unicode
// variation selectors from its base text. Selectors are source characters but
// do not own glyphs or advance in the SFNT shaping model.
func isOnlyUnicodeVariationSelectors(text string) bool {
	if text == "" {
		return false
	}
	for _, r := range text {
		if !isUnicodeVariationSelector(r) {
			return false
		}
	}
	return true
}

func splitTrailingVariationSelectors(text string) (string, []string) {
	runes := []rune(text)
	firstSelector := len(runes)
	for firstSelector > 0 && isUnicodeVariationSelector(runes[firstSelector-1]) {
		firstSelector--
	}
	if firstSelector == 0 || firstSelector == len(runes) {
		return text, nil
	}
	selectors := make([]string, 0, len(runes)-firstSelector)
	for _, selector := range runes[firstSelector:] {
		selectors = append(selectors, string(selector))
	}
	return string(runes[:firstSelector]), selectors
}

// applyOpenTypeNestedLigature returns a new cluster slice when a nested type-4
// rule matches. Returning the slice explicitly prevents a slice-header update
// from being lost across helper boundaries.
func applyOpenTypeNestedLigature(clusters []ShapedCluster, start int, rules map[uint16][]openTypeLigatureRule) ([]ShapedCluster, int, bool) {
	if start < 0 || start >= len(clusters) {
		return clusters, 0, false
	}
	current := clusters[start]
	if !current.HasGlyph {
		return clusters, 0, false
	}
	for _, rule := range rules[current.GlyphID] {
		componentCount := len(rule.Components)
		if componentCount == 0 || start+componentCount >= len(clusters) {
			continue
		}
		valid := true
		for i, glyph := range rule.Components {
			next := clusters[start+1+i]
			if !next.HasGlyph || next.GlyphID != glyph {
				valid = false
				break
			}
		}
		if !valid {
			continue
		}
		merged := current
		merged.GlyphID = rule.OutputGlyph
		merged.LigatureComponents = append([]string(nil), current.LigatureComponents...)
		if len(merged.LigatureComponents) == 0 {
			merged.LigatureComponents = []string{current.Text}
		}
		var source strings.Builder
		source.WriteString(current.Text)
		for i := 0; i < componentCount; i++ {
			next := clusters[start+1+i]
			if len(next.LigatureComponents) > 0 {
				merged.LigatureComponents = append(merged.LigatureComponents, next.LigatureComponents...)
			} else {
				merged.LigatureComponents = append(merged.LigatureComponents, next.Text)
			}
			source.WriteString(next.Text)
		}
		merged.HasGlyph = true
		merged.Advance = 0
		merged.BreakAfter = clusters[start+componentCount].BreakAfter
		merged.Text = source.String()
		end := start + componentCount + 1
		updated := make([]ShapedCluster, 0, len(clusters)-componentCount)
		updated = append(updated, clusters[:start]...)
		updated = append(updated, merged)
		updated = append(updated, clusters[end:]...)
		return updated, componentCount, true
	}
	return clusters, 0, false
}

// applyGSUBSubstitutions executes selected GSUB lookups in
// LookupList order, then recomputes metrics and legacy kerning once.
func (s SFNTShaper) applyGSUBSubstitutions(shaped *ShapedText, scale float64) error {
	if shaped == nil {
		return nil
	}
	contexts, err := s.Font.parseSelectedGSUBContextSubstitutionLookupsForScriptLanguage(s.VariationCoordinates, s.ScriptTag, s.LanguageTag, s.AlternateFeatureTags...)
	if err != nil {
		return err
	}
	ligatures, err := s.Font.parseSelectedGSUBLigatureLookupEntriesForScriptLanguage(s.VariationCoordinates, s.ScriptTag, s.LanguageTag, s.AlternateFeatureTags...)
	if err != nil {
		return err
	}
	plan := buildOpenTypeGSUBExecutionPlan(contexts, ligatures)
	// Empty runs do not execute substitutions, but selected GSUB LookupFlags
	// must still be parsed and validated rather than being hidden by an early
	// return before the selected lookup graph is built.
	if len(shaped.Clusters) == 0 {
		return nil
	}
	for _, operation := range plan {
		switch operation.LookupType {
		case 1:
			filter := gsubLookupFilter{lookupFlag: operation.LookupFlag, markFilteringSet: operation.MarkFilteringSet, glyphDefinition: operation.GlyphDefinition}
			for i := range shaped.Clusters {
				cluster := &shaped.Clusters[i]
				if !cluster.HasGlyph || gsubLookupIgnoresGlyph(filter, cluster.GlyphID) {
					continue
				}
				for _, subtable := range operation.SingleSubtables {
					if replacement, ok := subtable[cluster.GlyphID]; ok {
						cluster.GlyphID = replacement
						break
					}
				}
			}
		case 2:
			filter := gsubLookupFilter{lookupFlag: operation.LookupFlag, markFilteringSet: operation.MarkFilteringSet, glyphDefinition: operation.GlyphDefinition}
			for position := 0; position < len(shaped.Clusters); position++ {
				cluster := shaped.Clusters[position]
				if !cluster.HasGlyph || gsubLookupIgnoresGlyph(filter, cluster.GlyphID) {
					continue
				}
				for _, subtable := range operation.MultipleSubtables {
					outputs, matched := subtable[cluster.GlyphID]
					if !matched {
						continue
					}
					replacements := make([]ShapedCluster, len(outputs))
					for i, glyph := range outputs {
						replacement := cluster
						replacement.GlyphID = glyph
						replacement.HasGlyph = true
						replacement.Advance = 0
						replacement.LigatureComponents = nil
						if i > 0 {
							replacement.Text = ""
						}
						replacement.BreakAfter = cluster.BreakAfter && i == len(outputs)-1
						replacements[i] = replacement
					}
					updated := make([]ShapedCluster, 0, len(shaped.Clusters)+len(outputs)-1)
					updated = append(updated, shaped.Clusters[:position]...)
					updated = append(updated, replacements...)
					updated = append(updated, shaped.Clusters[position+1:]...)
					shaped.Clusters = updated
					position += len(outputs) - 1
					break
				}
			}
		case 3:
			// Choose the first encoded alternate deterministically, and honor
			// Lookup subtable precedence by stopping at the first Coverage hit.
			filter := gsubLookupFilter{lookupFlag: operation.LookupFlag, markFilteringSet: operation.MarkFilteringSet, glyphDefinition: operation.GlyphDefinition}
			for i := range shaped.Clusters {
				cluster := &shaped.Clusters[i]
				if !cluster.HasGlyph || gsubLookupIgnoresGlyph(filter, cluster.GlyphID) {
					continue
				}
				for _, subtable := range operation.AlternateSubtables {
					if alternates, ok := subtable[cluster.GlyphID]; ok && len(alternates) > 0 {
						cluster.GlyphID = alternates[0]
						break
					}
				}
			}
		case 4:
			filter := gsubLookupFilter{lookupFlag: operation.LookupFlag, markFilteringSet: operation.MarkFilteringSet, glyphDefinition: operation.GlyphDefinition}
			for start := 0; start < len(shaped.Clusters); {
				updated, _, matched := applyOpenTypeNestedLigatureFiltered(shaped.Clusters, start, operation.Ligatures, filter)
				if matched {
					shaped.Clusters = updated
				}
				start++
			}
		case 8:
			filter := gsubLookupFilter{lookupFlag: operation.LookupFlag, markFilteringSet: operation.MarkFilteringSet, glyphDefinition: operation.GlyphDefinition}
			applyOpenTypeReverseChainSingleSubstitution(shaped.Clusters, operation.ReverseChainRules, filter)
		case 5:
			lookup := operation.Context
			if lookup == nil {
				continue
			}
			for start := 0; start < len(shaped.Clusters); start++ {
				for _, rule := range lookup.Rules {
					var path openTypeGSUBNestedLookupPath
					leave, pathErr := path.enter(uint16(lookup.LookupIndex), 0)
					if pathErr != nil {
						return pathErr
					}
					before := append([]ShapedCluster(nil), shaped.Clusters...)
					matched, _, applyErr := applyOpenTypeContextSubstitutionRuleGraph(&shaped.Clusters, start, rule, lookup.Substitutions, lookup.Multiples, lookup.Ligatures, lookup.NestedContexts, lookup.NestedReverseChains, lookup.NestedChainContexts, lookup.LookupFlag, lookup.MarkFilteringSet, lookup.GlyphDefinition, lookup.NestedLookupFlags, lookup.NestedMarkFilteringSets, &path, 0)
					leave()
					if applyErr != nil {
						shaped.Clusters = before
						return applyErr
					}
					if matched {
						break
					}
				}
			}
		case 6:
			lookup := operation.Context
			if lookup == nil {
				continue
			}
			for start := 0; start < len(shaped.Clusters); start++ {
				for _, rule := range lookup.ChainRules {
					before := append([]ShapedCluster(nil), shaped.Clusters...)
					matched, applyErr := applyOpenTypeChainContextSubstitutionRuleGraph(&shaped.Clusters, start, rule, *lookup, nil, 0)
					if applyErr != nil {
						shaped.Clusters = before
						return applyErr
					}
					if matched {
						break
					}
				}
			}
		}
	}
	shaped.Clusters = expandLigatureVariationSelectorClusters(shaped.Clusters)
	var previous uint16
	previousCluster := -1
	for i := range shaped.Clusters {
		cluster := &shaped.Clusters[i]
		if !cluster.HasGlyph {
			cluster.Advance = 0
			continue
		}
		advance, _, metricErr := s.Font.GlyphHorizontalMetricsWithVariations(cluster.GlyphID, s.VariationCoordinates)
		if metricErr != nil {
			return metricErr
		}
		cluster.Advance = float64(advance) * scale
		if previousCluster >= 0 && !s.DisableKerning {
			kern, kernErr := s.Font.Kerning(previous, cluster.GlyphID)
			if kernErr != nil {
				return kernErr
			}
			shaped.Clusters[previousCluster].Advance += float64(kern) * scale
			if shaped.Clusters[previousCluster].Advance < 0 {
				return errors.New("goheadless: negative kerned advance after GSUB")
			}
		}
		previous, previousCluster = cluster.GlyphID, i
	}
	return nil
}

// coverageContainsGlyph reports whether a glyph occurs in a parsed, sorted Coverage.
func coverageContainsGlyph(coverage []uint16, glyph uint16) bool {
	for _, candidate := range coverage {
		if candidate == glyph {
			return true
		}
		if candidate > glyph {
			return false
		}
	}
	return false
}

// applyOpenTypeReverseChainSingleSubstitutionAt applies a Type-8 rule at
// one contextual SequenceIndex. Context matching observes the current glyph
// stream and the nested Lookup's own GDEF filtering flags.
func applyOpenTypeReverseChainSingleSubstitutionAt(clusters []ShapedCluster, position int, rules []*openTypeReverseChainSingleSubstitutionRule, filter gsubLookupFilter) bool {
	if position < 0 || position >= len(clusters) || !clusters[position].HasGlyph || gsubLookupIgnoresGlyph(filter, clusters[position].GlyphID) {
		return false
	}
	ignored := func(cluster ShapedCluster) bool {
		return !cluster.HasGlyph || gsubLookupIgnoresGlyph(filter, cluster.GlyphID)
	}
	for _, rule := range rules {
		if rule == nil {
			continue
		}
		output, covered := rule.Input[clusters[position].GlyphID]
		if !covered {
			continue
		}
		cursor := position - 1
		matched := true
		for _, coverage := range rule.Backtrack {
			for cursor >= 0 && ignored(clusters[cursor]) {
				cursor--
			}
			if cursor < 0 || !coverageContainsGlyph(coverage, clusters[cursor].GlyphID) {
				matched = false
				break
			}
			cursor--
		}
		if !matched {
			continue
		}
		cursor = position + 1
		for _, coverage := range rule.Lookahead {
			for cursor < len(clusters) && ignored(clusters[cursor]) {
				cursor++
			}
			if cursor >= len(clusters) || !coverageContainsGlyph(coverage, clusters[cursor].GlyphID) {
				matched = false
				break
			}
			cursor++
		}
		if matched {
			clusters[position].GlyphID = output
			return true
		}
	}
	return false
}

// applyOpenTypeReverseChainSingleSubstitution executes GSUB Lookup Type 8.
// Glyphs are visited right-to-left; backtrack coverages are nearest-first,
// while lookahead coverages are checked from the next visible glyph forward.
// LookupFlag-ignored glyphs do not participate in either context sequence.
func applyOpenTypeReverseChainSingleSubstitution(clusters []ShapedCluster, rules []*openTypeReverseChainSingleSubstitutionRule, filter gsubLookupFilter) {
	if len(clusters) == 0 || len(rules) == 0 {
		return
	}
	ignored := func(cluster ShapedCluster) bool {
		return !cluster.HasGlyph || gsubLookupIgnoresGlyph(filter, cluster.GlyphID)
	}
	for position := len(clusters) - 1; position >= 0; position-- {
		if ignored(clusters[position]) {
			continue
		}
		for _, rule := range rules {
			if rule == nil {
				continue
			}
			output, covered := rule.Input[clusters[position].GlyphID]
			if !covered {
				continue
			}
			cursor := position - 1
			matched := true
			for _, coverage := range rule.Backtrack {
				for cursor >= 0 && ignored(clusters[cursor]) {
					cursor--
				}
				if cursor < 0 || !coverageContainsGlyph(coverage, clusters[cursor].GlyphID) {
					matched = false
					break
				}
				cursor--
			}
			if !matched {
				continue
			}
			cursor = position + 1
			for _, coverage := range rule.Lookahead {
				for cursor < len(clusters) && ignored(clusters[cursor]) {
					cursor++
				}
				if cursor >= len(clusters) || !coverageContainsGlyph(coverage, clusters[cursor].GlyphID) {
					matched = false
					break
				}
				cursor++
			}
			if matched {
				clusters[position].GlyphID = output
				break
			}
		}
	}
}

// applyGSUBContextSubstitutions applies selected ContextSubst format-3 rules.
// Nested SingleSubst and LigatureSubst lookups are applied in record order.
// GDEF LookupFlags filter the visible glyph stream while preserving ignored
// clusters; unsupported contextual formats and nested lookup families fail explicitly.
func (s SFNTShaper) applyGSUBContextSubstitutions(shaped *ShapedText, scale float64) error {
	if shaped == nil || len(shaped.Clusters) == 0 {
		return nil
	}
	lookups, err := s.Font.parseSelectedGSUBContextSubstitutionLookupsWithCoordinates(s.VariationCoordinates)
	if err != nil {
		return err
	}
	for _, lookup := range lookups {
		for start := 0; start < len(shaped.Clusters); start++ {
			for _, rule := range lookup.Rules {
				var path openTypeGSUBNestedLookupPath
				leave, pathErr := path.enter(uint16(lookup.LookupIndex), 0)
				if pathErr != nil {
					return pathErr
				}
				before := append([]ShapedCluster(nil), shaped.Clusters...)
				matched, _, applyErr := applyOpenTypeContextSubstitutionRuleGraph(&shaped.Clusters, start, rule, lookup.Substitutions, lookup.Multiples, lookup.Ligatures, lookup.NestedContexts, lookup.NestedReverseChains, nil, lookup.LookupFlag, lookup.MarkFilteringSet, lookup.GlyphDefinition, lookup.NestedLookupFlags, lookup.NestedMarkFilteringSets, &path, 0)
				leave()
				if applyErr != nil {
					shaped.Clusters = before
					return applyErr
				}
				if matched {
					break
				}
			}
		}
	}
	var previous uint16
	previousCluster := -1
	for i := range shaped.Clusters {
		cluster := &shaped.Clusters[i]
		if !cluster.HasGlyph {
			cluster.Advance = 0
			continue
		}
		advance, _, metricErr := s.Font.GlyphHorizontalMetricsWithVariations(cluster.GlyphID, s.VariationCoordinates)
		if metricErr != nil {
			return metricErr
		}
		cluster.Advance = float64(advance) * scale
		if previousCluster >= 0 {
			kern, kernErr := s.Font.Kerning(previous, cluster.GlyphID)
			if kernErr != nil {
				return kernErr
			}
			shaped.Clusters[previousCluster].Advance += float64(kern) * scale
			if shaped.Clusters[previousCluster].Advance < 0 {
				return errors.New("goheadless: negative kerned advance after contextual GSUB")
			}
		}
		previous, previousCluster = cluster.GlyphID, i
	}
	return nil
}

// errNoSFNTFontCoversText distinguishes a normal coverage miss from malformed
// font data. Font-set shaping can use the final eligible face's .notdef glyph
// for the former, while preserving hard errors for invalid font resources.
var errNoSFNTFontCoversText = errors.New("goheadless: no font covers text")

// SelectSFNTFont selects the first font that can shape the complete text run.
// Variation selectors are evaluated with their preceding scalar through cmap
// format 14; they are not required to have standalone cmap glyphs. Unsupported
// variation sequences fall back to the base scalar, matching SFNTShaper.
// A zero glyph index is treated as missing. This is whole-run selection,
// not per-character fallback; malformed fonts return an error.
func SelectSFNTFont(text string, fonts []*FontContainer) (*FontContainer, error) {
	if !utf8.ValidString(text) {
		return nil, errors.New("goheadless: invalid UTF-8 text")
	}
	runes := []rune(text)
	var baseFallback *FontContainer
	for _, font := range fonts {
		if font == nil {
			return nil, errors.New("goheadless: nil font candidate")
		}
		if _, err := font.Metrics(); err != nil {
			return nil, err
		}
		covered := true
		usedBaseFallback := false
		for i := 0; i < len(runes); i++ {
			r := runes[i]
			// Join controls and standalone variation selectors do not require
			// independent cmap glyphs. A selector after a base is consumed below.
			if isSFNTDefaultIgnorableControl(r) || isUnicodeVariationSelector(r) {
				continue
			}
			glyph, err := font.GlyphIndex(r)
			if err != nil {
				return nil, err
			}
			if i+1 < len(runes) && isUnicodeVariationSelector(runes[i+1]) {
				variationGlyph, variationErr := font.GlyphIndexForVariation(r, runes[i+1])
				if variationErr != nil {
					return nil, variationErr
				}
				if variationGlyph != 0 {
					glyph = variationGlyph
				} else if glyph != 0 {
					selector := runes[i+1]
					if isMongolianFreeVariationSelector(selector) {
						// Mongolian free variation selectors are not represented
						// by cmap format 14 and retain the base glyph directly.
					} else if font.allowsBaseGlyphFallbackForVariation(selector) {
						// A format-14-capable face may use its base glyph when
						// this particular standard UVS is unsupported. Defer
						// that fallback in case a later face maps it explicitly.
						usedBaseFallback = true
					} else {
						// A face with only an ordinary cmap has not declared
						// variation-sequence coverage; do not let its base glyph
						// mask a genuinely unsupported UVS.
						glyph = 0
					}
				}
				i++
			}
			if glyph == 0 {
				covered = false
				break
			}
		}
		if !covered {
			continue
		}
		if !usedBaseFallback {
			return font, nil
		}
		if baseFallback == nil {
			baseFallback = font
		}
	}
	if baseFallback != nil {
		return baseFallback, nil
	}
	return nil, errNoSFNTFontCoversText
}

// isSFNTDefaultIgnorableControl reports default-ignorable format controls
// and fillers that must not independently select a fallback face or require a
// cmap glyph. Soft hyphen is deliberately excluded because it can become
// visible at a line break; standard and supplementary variation selectors are
// handled separately by the shaping path.
func isSFNTDefaultIgnorableControl(r rune) bool {
	if isUnicodeVariationSelector(r) {
		return false
	}
	return r == '\u034f' || r == '\u061c' || r == '\u200b' ||
		r >= '\u200c' && r <= '\u200f' ||
		r >= '\u115f' && r <= '\u1160' ||
		r >= '\u17b4' && r <= '\u17b5' ||
		r == '\u180e' ||
		r >= '\u202a' && r <= '\u202e' ||
		r >= '\u2060' && r <= '\u206f' ||
		r == '\u3164' || r == '\ufeff' || r == '\uffa0' ||
		r >= '\ufff0' && r <= '\ufff8' ||
		r >= '\U0001bca0' && r <= '\U0001bca3' ||
		r >= '\U0001d173' && r <= '\U0001d17a' ||
		r >= '\U000e0000' && r <= '\U000e0fff'
}

// isMongolianFreeVariationSelector reports selectors whose shaping semantics
// are independent of cmap format 14.
func isMongolianFreeVariationSelector(r rune) bool {
	return r >= 0x180b && r <= 0x180d || r == 0x180f
}

// allowsBaseGlyphFallbackForVariation reports the legacy fallback case
// represented by a selector record that has non-default mappings but no
// default UVS ranges. Once a selector declares default ranges, an unlisted
// scalar is explicitly outside that selector's supported default coverage.
func (f *FontContainer) allowsBaseGlyphFallbackForVariation(selector rune) bool {
	cmap, ok := f.Table("cmap")
	if !ok || len(cmap) < 4 || binary.BigEndian.Uint16(cmap[:2]) != 0 {
		return false
	}
	count := int(binary.BigEndian.Uint16(cmap[2:4]))
	if count > (len(cmap)-4)/8 {
		return false
	}
	for i := 0; i < count; i++ {
		record := cmap[4+i*8 : 4+(i+1)*8]
		if binary.BigEndian.Uint16(record[:2]) != 0 || binary.BigEndian.Uint16(record[2:4]) != 5 {
			continue
		}
		offset := uint64(binary.BigEndian.Uint32(record[4:8]))
		if offset+10 > uint64(len(cmap)) || binary.BigEndian.Uint16(cmap[int(offset):]) != 14 {
			continue
		}
		sub := cmap[int(offset):]
		length := uint64(binary.BigEndian.Uint32(sub[2:6]))
		records := uint64(binary.BigEndian.Uint32(sub[6:10]))
		if length < 10 || length > uint64(len(sub)) || records > (length-10)/11 {
			return false
		}
		for j := uint64(0); j < records; j++ {
			uvs := sub[10+j*11 : 10+(j+1)*11]
			if uint32(uvs[0])<<16|uint32(uvs[1])<<8|uint32(uvs[2]) != uint32(selector) {
				continue
			}
			defaultOffset := binary.BigEndian.Uint32(uvs[3:7])
			nonDefaultOffset := binary.BigEndian.Uint32(uvs[7:11])
			return defaultOffset == 0 && nonDefaultOffset != 0
		}
	}
	return false
}

// isUnicodeVariationSelector reports Mongolian free variation selectors and
// the standard BMP and supplementary variation-selector ranges.
func isUnicodeVariationSelector(r rune) bool {
	return r >= 0x180b && r <= 0x180d || r == 0x180f ||
		r >= 0xfe00 && r <= 0xfe0f || r >= 0xe0100 && r <= 0xe01ef
}

// applyGSUBLigatures applies selected rlig/liga type-4 substitutions to the
// current glyph run, then recomputes advances and legacy kerning for the
// resulting glyph sequence. Unsupported GSUB lookup types remain unapplied.
func (s SFNTShaper) applyGSUBLigatures(shaped *ShapedText, scale float64) error {
	if shaped == nil || len(shaped.Clusters) < 2 {
		return nil
	}
	lookups, err := s.Font.parseSelectedGSUBLigatureLookupsWithCoordinates(s.VariationCoordinates)
	if err != nil {
		return err
	}
	for _, subtable := range lookups {
		if len(subtable) == 0 {
			continue
		}
		for i := 0; i < len(shaped.Clusters); {
			current := shaped.Clusters[i]
			if !current.HasGlyph {
				i++
				continue
			}
			rules := subtable[current.GlyphID]
			matched := false
			for _, rule := range rules {
				componentCount := len(rule.Components)
				if componentCount == 0 || i+componentCount >= len(shaped.Clusters) {
					continue
				}
				valid := true
				for j, glyph := range rule.Components {
					next := shaped.Clusters[i+1+j]
					if !next.HasGlyph || next.GlyphID != glyph {
						valid = false
						break
					}
				}
				if !valid {
					continue
				}
				merged := current
				merged.GlyphID = rule.OutputGlyph
				merged.LigatureComponents = append([]string(nil), current.LigatureComponents...)
				if len(merged.LigatureComponents) == 0 {
					merged.LigatureComponents = []string{current.Text}
				}
				for j := 0; j < componentCount; j++ {
					next := shaped.Clusters[i+1+j]
					if len(next.LigatureComponents) > 0 {
						merged.LigatureComponents = append(merged.LigatureComponents, next.LigatureComponents...)
					} else {
						merged.LigatureComponents = append(merged.LigatureComponents, next.Text)
					}
				}
				merged.HasGlyph = true
				merged.Advance = 0
				merged.BreakAfter = shaped.Clusters[i+componentCount].BreakAfter
				var source strings.Builder
				source.WriteString(current.Text)
				for j := 0; j < componentCount; j++ {
					source.WriteString(shaped.Clusters[i+1+j].Text)
				}
				merged.Text = source.String()
				end := i + componentCount + 1
				nextClusters := make([]ShapedCluster, 0, len(shaped.Clusters)-componentCount)
				nextClusters = append(nextClusters, shaped.Clusters[:i]...)
				nextClusters = append(nextClusters, merged)
				nextClusters = append(nextClusters, shaped.Clusters[end:]...)
				shaped.Clusters = nextClusters
				matched = true
				i++ // a GSUB lookup must not recursively reapply at the same position
				break
			}
			if !matched {
				i++
			}
		}
	}
	var previous uint16
	previousCluster := -1
	for i := range shaped.Clusters {
		cluster := &shaped.Clusters[i]
		if !cluster.HasGlyph {
			cluster.Advance = 0
			continue
		}
		advance, _, metricErr := s.Font.GlyphHorizontalMetricsWithVariations(cluster.GlyphID, s.VariationCoordinates)
		if metricErr != nil {
			return metricErr
		}
		cluster.Advance = float64(advance) * scale
		if previousCluster >= 0 {
			kern, kernErr := s.Font.Kerning(previous, cluster.GlyphID)
			if kernErr != nil {
				return kernErr
			}
			shaped.Clusters[previousCluster].Advance += float64(kern) * scale
			if shaped.Clusters[previousCluster].Advance < 0 {
				return errors.New("goheadless: negative kerned advance after GSUB")
			}
		}
		previous = cluster.GlyphID
		previousCluster = i
	}
	return nil
}
