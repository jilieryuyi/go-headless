package goheadless

import (
 "errors"
 "math"
 "strings"
 "unicode/utf8"
)

// SFNTShaper maps Unicode scalars through a single font's cmap and horizontal
// metrics. It supports selected DFLT/latn rlig/liga type-4 substitutions,
// coordinate-driven GSUB FeatureVariations, legacy kerning plus GPOS SinglePos, PairPos, MarkToBase, MarkToLigature, and MarkToMark positioning. Bidi,
// full grapheme shaping, and font fallback are not yet implemented.
type SFNTShaper struct {
	Font *FontContainer
	// DevicePPEM selects classic GPOS Device-table pixel adjustments; zero disables them.
	DevicePPEM uint16
	// VariationCoordinates supplies design-space fvar axis values for shaping.
	// Missing axes use their fvar defaults; unknown axes are rejected.
	VariationCoordinates map[string]float64
}

func (s SFNTShaper) ShapeText(text string, style TextStyle) (ShapedText,error) {
 var out ShapedText
 if s.Font==nil || !utf8.ValidString(text) { return out,errors.New("goheadless: invalid font or UTF-8 text") }
 size,ok:=layoutLengthValue(style.FontSize)
 if !ok || size<=0 || math.IsNaN(size) || math.IsInf(size,0) { return out,errors.New("goheadless: invalid font size") }
 m,err:=s.Font.Metrics(); if err!=nil{return out,err}
 scale:=size/float64(m.UnitsPerEm)
 out.Ascent=math.Max(0,float64(m.Ascent)*scale)
 out.Descent=math.Max(0,-float64(m.Descent)*scale)
 out.LineGap=math.Max(0,float64(m.LineGap)*scale)
 runes:=[]rune(text)
 var prev uint16
 prevCluster:=-1
 for i:=0;i<len(runes);i++ {
  r:=runes[i]
  // A selector without a preceding base scalar is default-ignorable. Keep a
  // zero-advance source cluster, but do not let it affect glyph kerning.
  if isUnicodeVariationSelector(r) {
   out.Clusters=append(out.Clusters,ShapedCluster{Text:string(r)})
   continue
  }
  glyph,err:=s.Font.GlyphIndex(r); if err!=nil{return ShapedText{},err}
  clusterText:=string(r)
  // A variation selector belongs to the preceding scalar. Resolve the
  // sequence as one glyph cluster so the selector never becomes a separate
  // visible glyph or consumes its own advance.
  if i+1<len(runes) && isUnicodeVariationSelector(runes[i+1]) {
   variationGlyph,variationErr:=s.Font.GlyphIndexForVariation(r,runes[i+1])
   if variationErr!=nil{return ShapedText{},variationErr}
   if variationGlyph!=0 { glyph=variationGlyph }
   clusterText+=string(runes[i+1])
   i++
  }
  advance,_,err:=s.Font.GlyphHorizontalMetrics(glyph); if err!=nil{return ShapedText{},err}
  if prevCluster>=0 {
   kern,err:=s.Font.Kerning(prev,glyph); if err!=nil{return ShapedText{},err}
   previous:=&out.Clusters[prevCluster]
   previous.Advance+=float64(kern)*scale
   if previous.Advance<0{return ShapedText{},errors.New("goheadless: negative kerned advance")}
  }
  out.Clusters=append(out.Clusters,ShapedCluster{Text:clusterText,Advance:float64(advance)*scale,BreakAfter:r==' ',GlyphID:glyph,HasGlyph:true})
  prev=glyph
  prevCluster=len(out.Clusters)-1
 }
 // Apply supported standard ligature substitutions using this shaper's
 // variation coordinates. The merged cluster retains its source text.
 if err := s.applyGSUBLigatures(&out, scale); err != nil {
  return ShapedText{}, err
 }
 // Apply supported GSUB contextual substitutions after ligatures and before positioning.
 if err := s.applyGSUBContextSubstitutions(&out, scale); err != nil {
  return ShapedText{}, err
 }

 // Apply positioning after substitutions so GPOS sees final glyph IDs.
 if err := s.applyGPOSPairAdjustments(&out, scale); err != nil {
  return ShapedText{}, err
 }
 if err:=ValidateShapedText(text,out);err!=nil{return ShapedText{},err}
 return out,nil
}


// applyOpenTypeContextSubstitutionRule matches one consecutive glyph sequence
// and applies its nested SingleSubst lookup records in their encoded order.
func applyOpenTypeContextSubstitutionRule(clusters *[]ShapedCluster, start int, rule *openTypeContextSubstitutionRule, substitutions map[uint16]openTypeSingleSubstitutionLookup, ligatures map[uint16]map[uint16][]openTypeLigatureRule) bool {
	if clusters == nil || rule == nil || len(rule.Input) == 0 { return false }
	if start < 0 || start+len(rule.Input) > len(*clusters) { return false }
	for sequenceIndex, coverage := range rule.Input {
		cluster := (*clusters)[start+sequenceIndex]
		if !cluster.HasGlyph { return false }
		found := false
		for _, glyph := range coverage { if glyph == cluster.GlyphID { found = true; break } }
		if !found { return false }
	}
	sequencePositions := make([]int, len(rule.Input))
	for i := range sequencePositions { sequencePositions[i] = start+i }
	for _, record := range rule.Records {
		if int(record.SequenceIndex) >= len(sequencePositions) { return false }
		target := sequencePositions[record.SequenceIndex]
		if target < 0 || target >= len(*clusters) { return false }
		if rules, ok := ligatures[record.LookupListIndex]; ok {
			updated, consumed, matched := applyOpenTypeNestedLigature(*clusters, target, rules)
			if matched {
				*clusters = updated
				for i, position := range sequencePositions {
					if position > target+consumed { sequencePositions[i] = position-consumed
					} else if position > target { sequencePositions[i] = target }
				}
			}
		}
		for _, subtable := range substitutions[record.LookupListIndex] {
			if output, ok := subtable[(*clusters)[target].GlyphID]; ok {
				(*clusters)[target].GlyphID = output
				break
			}
		}
	}
	return true
}

// applyOpenTypeNestedLigature returns a new cluster slice when a nested type-4
// rule matches. Returning the slice explicitly prevents a slice-header update
// from being lost across helper boundaries.
func applyOpenTypeNestedLigature(clusters []ShapedCluster, start int, rules map[uint16][]openTypeLigatureRule) ([]ShapedCluster, int, bool) {
	if start < 0 || start >= len(clusters) { return clusters, 0, false }
	current := clusters[start]
	if !current.HasGlyph { return clusters, 0, false }
	for _, rule := range rules[current.GlyphID] {
		componentCount := len(rule.Components)
		if componentCount == 0 || start+componentCount >= len(clusters) { continue }
		valid := true
		for i, glyph := range rule.Components {
			next := clusters[start+1+i]
			if !next.HasGlyph || next.GlyphID != glyph { valid = false; break }
		}
		if !valid { continue }
		merged := current
		merged.GlyphID = rule.OutputGlyph
		merged.LigatureComponents = append([]string(nil), current.LigatureComponents...)
		if len(merged.LigatureComponents) == 0 { merged.LigatureComponents = []string{current.Text} }
		var source strings.Builder
		source.WriteString(current.Text)
		for i := 0; i < componentCount; i++ {
			next := clusters[start+1+i]
			if len(next.LigatureComponents) > 0 { merged.LigatureComponents = append(merged.LigatureComponents, next.LigatureComponents...)
			} else { merged.LigatureComponents = append(merged.LigatureComponents, next.Text) }
			source.WriteString(next.Text)
		}
		merged.HasGlyph = true
		merged.Advance = 0
		merged.BreakAfter = clusters[start+componentCount].BreakAfter
		merged.Text = source.String()
		end := start+componentCount+1
		updated := make([]ShapedCluster, 0, len(clusters)-componentCount)
		updated = append(updated, clusters[:start]...)
		updated = append(updated, merged)
		updated = append(updated, clusters[end:]...)
		return updated, componentCount, true
	}
	return clusters, 0, false
}

// applyGSUBContextSubstitutions applies selected ContextSubst format-3 rules.
// Nested type-1 lookups are applied in record order. Matching currently uses
// adjacent glyph clusters; lookup filtering flags and other nested lookup
// families are rejected by the parser rather than approximated.
func (s SFNTShaper) applyGSUBContextSubstitutions(shaped *ShapedText, scale float64) error {
	if shaped == nil || len(shaped.Clusters) == 0 { return nil }
	lookups, err := s.Font.parseSelectedGSUBContextSubstitutionLookupsWithCoordinates(s.VariationCoordinates)
	if err != nil { return err }
	for _, lookup := range lookups {
		for start := 0; start < len(shaped.Clusters); start++ {
			for _, rule := range lookup.Rules {
				if applyOpenTypeContextSubstitutionRule(&shaped.Clusters, start, rule, lookup.Substitutions, lookup.Ligatures) {
					break
				}
			}
		}
	}
	var previous uint16
	previousCluster := -1
	for i := range shaped.Clusters {
		cluster := &shaped.Clusters[i]
		if !cluster.HasGlyph { cluster.Advance = 0; continue }
		advance, _, metricErr := s.Font.GlyphHorizontalMetrics(cluster.GlyphID)
		if metricErr != nil { return metricErr }
		cluster.Advance = float64(advance)*scale
		if previousCluster >= 0 {
			kern, kernErr := s.Font.Kerning(previous, cluster.GlyphID)
			if kernErr != nil { return kernErr }
			shaped.Clusters[previousCluster].Advance += float64(kern)*scale
			if shaped.Clusters[previousCluster].Advance < 0 { return errors.New("goheadless: negative kerned advance after contextual GSUB") }
		}
		previous, previousCluster = cluster.GlyphID, i
	}
	return nil
}


// SelectSFNTFont selects the first font that can shape the complete text run.
// Variation selectors are evaluated with their preceding scalar through cmap
// format 14; they are not required to have standalone cmap glyphs. Unsupported
// variation sequences fall back to the base scalar, matching SFNTShaper.
// A zero glyph index is treated as missing. This is whole-run selection,
// not per-character fallback; malformed fonts return an error.
func SelectSFNTFont(text string, fonts []*FontContainer) (*FontContainer,error) {
 if !utf8.ValidString(text){return nil,errors.New("goheadless: invalid UTF-8 text")}
 runes:=[]rune(text)
 for _,font:=range fonts {
  if font==nil{return nil,errors.New("goheadless: nil font candidate")}
  if _,err:=font.Metrics();err!=nil{return nil,err}
  covered:=true
  for i:=0;i<len(runes);i++ {
   r:=runes[i]
   // Standalone variation selectors are default-ignorable and do not require
   // a cmap glyph. A selector following a base is consumed with that base.
   if isUnicodeVariationSelector(r) { continue }
   glyph,err:=font.GlyphIndex(r);if err!=nil{return nil,err}
   if i+1<len(runes) && isUnicodeVariationSelector(runes[i+1]) {
    variationGlyph,variationErr:=font.GlyphIndexForVariation(r,runes[i+1])
    if variationErr!=nil{return nil,variationErr}
    if variationGlyph!=0 { glyph=variationGlyph }
    i++
   }
   if glyph==0{covered=false;break}
  }
  if covered{return font,nil}
 }
 return nil,errors.New("goheadless: no font covers text")
}


// isUnicodeVariationSelector reports the two Unicode variation-selector ranges.
func isUnicodeVariationSelector(r rune) bool {
 return r >= 0xfe00 && r <= 0xfe0f || r >= 0xe0100 && r <= 0xe01ef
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
    if len(merged.LigatureComponents) == 0 { merged.LigatureComponents = []string{current.Text} }
    for j := 0; j < componentCount; j++ {
     next := shaped.Clusters[i+1+j]
     if len(next.LigatureComponents) > 0 { merged.LigatureComponents = append(merged.LigatureComponents, next.LigatureComponents...) } else { merged.LigatureComponents = append(merged.LigatureComponents, next.Text) }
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
  advance, _, metricErr := s.Font.GlyphHorizontalMetrics(cluster.GlyphID)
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
