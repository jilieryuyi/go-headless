package goheadless

import (
	"errors"
	"fmt"
	"math"
	"strings"
	"unicode"

	"golang.org/x/text/unicode/bidi"
)

// TextFragment is a measured, positioned run fragment within a line.
type TextFragment struct {
	Text    string
	Style   TextStyle
	X       float64
	Width   float64
	Ascent  float64
	Descent float64
	// SourceSpans maps each shaped cluster back to its UTF-8 byte range in
	// the originating InlineTextItem. X is relative to the containing line.
	SourceSpans []TextSourceSpan
}

// TextSourceSpan maps one indivisible shaped cluster to its normalized inline
// source item and byte range. X is the line-relative pen origin and Width is
// the cluster's horizontal advance. Glyph offsets are separate from the pen
// origin so hit testing can use advance geometry without confusing ink bounds.
type TextSourceSpan struct {
	// Text is the original shaped cluster text; it stays attached to source
	// provenance when the line is reordered for visual bidi layout.
	Text string
	// Direction is the resolved bidi run direction for this visual cluster.
	// It may differ from the paragraph's CSS direction (for example, digits in RTL text).
	Direction                string
	InlineItemIndex          int
	StartByte                int
	EndByte                  int
	X                        float64
	Width                    float64
	GlyphXOffset             float64
	GlyphYOffset             float64
	VerticalAdvance          float64
	BreakAfter               bool
	GlyphID                  uint16
	HasGlyph                 bool
	Font                     *FontContainer
	VariationCoordinates     map[string]float64
	LigatureComponents       []string
	LigatureSpanContinuation bool
	// SourceRanges resolve this normalized cluster range to original DOM
	// text-node byte ranges. Collapsed whitespace may have multiple origins.
	SourceRanges []InlineTextSourceRange
}

// TextHit identifies the logical source boundary nearest a visual x-coordinate.
// SourceRanges retains every DOM text-node contribution to a normalized cluster.
type TextHit struct {
	InlineItemIndex  int
	ByteOffset       int
	SourceNodeID     int
	SourceByteOffset int
	Trailing         bool
	SourceRanges     []InlineTextSourceRange
}

// HitTest maps a line-relative x-coordinate to the nearest shaped-cluster edge.
// It operates on visual cluster geometry but returns logical UTF-8 byte offsets.
// Positions outside the line clamp to the nearest cluster edge; clusters remain
// indivisible, so ligature-internal caret stops are intentionally not synthesized.
func (line TextLine) HitTest(x float64) (TextHit, bool) {
	var selected *TextSourceSpan
	var selectedStyle TextStyle
	bestDistance := math.Inf(1)
	for fragmentIndex := range line.Fragments {
		fragment := &line.Fragments[fragmentIndex]
		for spanIndex := range fragment.SourceSpans {
			span := &fragment.SourceSpans[spanIndex]
			left := span.X
			right := span.X + span.Width
			if right < left {
				left, right = right, left
			}
			distance := 0.0
			if x < left {
				distance = left - x
			} else if x > right {
				distance = x - right
			}
			if selected == nil || distance < bestDistance {
				selected = span
				selectedStyle = fragment.Style
				bestDistance = distance
			}
		}
	}
	if selected == nil {
		return TextHit{}, false
	}
	span := selected
	midpoint := span.X + span.Width/2
	rtl := strings.EqualFold(strings.TrimSpace(span.Direction), "rtl")
	if span.Direction == "" {
		rtl = cssFirstStrongInText(span.Text) == "rtl"
		if cssFirstStrongInText(span.Text) == "" {
			rtl = strings.EqualFold(strings.TrimSpace(selectedStyle.Direction), "rtl")
		}
	}
	trailing := x >= midpoint
	if rtl {
		trailing = !trailing
	}
	offset := span.StartByte
	if trailing {
		offset = span.EndByte
	}
	hit := TextHit{
		InlineItemIndex: span.InlineItemIndex,
		ByteOffset:      offset,
		Trailing:        trailing,
		SourceRanges:    append([]InlineTextSourceRange(nil), span.SourceRanges...),
	}
	if len(hit.SourceRanges) > 0 {
		source := hit.SourceRanges[0]
		if trailing {
			source = hit.SourceRanges[len(hit.SourceRanges)-1]
		}
		hit.SourceNodeID = source.SourceNodeID
		hit.SourceByteOffset = source.SourceStartByte
		if trailing {
			hit.SourceByteOffset = source.SourceEndByte
		}
		if source.SourceEndByte-source.SourceStartByte == source.TextEndByte-source.TextStartByte {
			hit.SourceByteOffset = source.SourceStartByte + offset - source.TextStartByte
		}
	}
	return hit, true
}

// CaretX maps an exact logical cluster boundary to its visual line-relative x-coordinate.
// trailing selects the logical trailing edge of a cluster; false selects its
// logical leading edge. This affinity is required at bidi boundaries where one
// logical offset can have two distinct visual caret positions. Offsets inside a
// shaped cluster are rejected; UTF-8 bytes are not independent caret positions.
func (line TextLine) CaretX(inlineItemIndex, byteOffset int, trailing bool) (float64, bool) {
	for fragmentIndex := range line.Fragments {
		fragment := &line.Fragments[fragmentIndex]
		for spanIndex := range fragment.SourceSpans {
			span := &fragment.SourceSpans[spanIndex]
			if span.InlineItemIndex != inlineItemIndex {
				continue
			}
			if trailing && byteOffset != span.EndByte {
				continue
			}
			if !trailing && byteOffset != span.StartByte {
				continue
			}
			rtl := strings.EqualFold(strings.TrimSpace(span.Direction), "rtl")
			if span.Direction == "" {
				rtl = cssFirstStrongInText(span.Text) == "rtl"
				if cssFirstStrongInText(span.Text) == "" {
					rtl = strings.EqualFold(strings.TrimSpace(fragment.Style.Direction), "rtl")
				}
			}
			atStart := !trailing
			if atStart != rtl {
				return span.X, true
			}
			return span.X + span.Width, true
		}
	}
	return 0, false
}

// TextLine is one completed inline line. Baseline is measured from the line's
// top edge. Width is the sum of fragment advances; Height includes resolved
// line-height leading and never falls below the maximum font ascent+descent.
type TextLine struct {
	Y float64
	// OffsetX positions the content advance interval within the available line box.
	// Width remains the intrinsic sum of cluster advances.
	OffsetX   float64
	Width     float64
	Height    float64
	Baseline  float64
	Ascent    float64
	Descent   float64
	Fragments []TextFragment
}

type measuredTextCluster struct {
	cluster         ShapedCluster
	style           TextStyle
	ascent          float64
	descent         float64
	lineHeight      float64
	letterSpacing   float64
	wordSpacing     float64
	inlineItemIndex int
	inlineItem      InlineTextItem
	sourceStartByte int
	sourceEndByte   int
}

func sourceRangesForTextSpan(item InlineTextItem, startByte, endByte int) []InlineTextSourceRange {
	var result []InlineTextSourceRange
	for _, source := range item.SourceRanges {
		start := startByte
		if source.TextStartByte > start {
			start = source.TextStartByte
		}
		end := endByte
		if source.TextEndByte < end {
			end = source.TextEndByte
		}
		if start >= end {
			continue
		}
		mapped := source
		if source.TextEndByte-source.TextStartByte == source.SourceEndByte-source.SourceStartByte {
			mapped.SourceStartByte += start - source.TextStartByte
			mapped.SourceEndByte = source.SourceStartByte + end - source.TextStartByte
		}
		mapped.TextStartByte = start
		mapped.TextEndByte = end
		result = append(result, mapped)
	}
	return result
}

func textLineAlignmentOffset(style TextStyle, contentWidth, availableWidth float64) float64 {
	align := strings.ToLower(strings.TrimSpace(style.TextAlign))
	direction := strings.ToLower(strings.TrimSpace(style.Direction))
	rtl := direction == "rtl"
	switch align {
	case "center":
		return (availableWidth - contentWidth) / 2
	case "right":
		return availableWidth - contentWidth
	case "left":
		return 0
	case "end":
		if rtl {
			return 0
		}
		return availableWidth - contentWidth
	case "start", "", "justify":
		if rtl {
			return availableWidth - contentWidth
		}
		return 0
	default:
		if rtl {
			return availableWidth - contentWidth
		}
		return 0
	}
}

type textLineBuilder struct {
	lines              []TextLine
	current            []measuredTextCluster
	width              float64
	maxWidth           float64
	paragraphIndent    float64
	paragraphLineIndex int
	y                  float64
	endedWithHardBreak bool
	emptyMetrics       *measuredTextCluster
}

func (b *textLineBuilder) append(cluster measuredTextCluster) {
	b.current = append(b.current, cluster)
	b.width += cluster.cluster.Advance
}

func (b *textLineBuilder) currentLineIndent() float64 {
	if b.paragraphLineIndex == 0 {
		return b.paragraphIndent
	}
	return 0
}

func (b *textLineBuilder) currentLineAvailableWidth() float64 {
	width := b.maxWidth - b.currentLineIndent()
	if width < 0 {
		return 0
	}
	return width
}

func parseTextIndent(value string, referenceWidth float64, style TextStyle) (float64, bool) {
	value = strings.ToLower(strings.TrimSpace(value))
	if value == "" || value == "0" {
		return 0, true
	}
	if strings.HasSuffix(value, "%") {
		percent, ok := parseLayoutCSSNumber(strings.TrimSuffix(value, "%"))
		if !ok {
			return 0, false
		}
		return referenceWidth * percent / 100, true
	}
	if strings.HasSuffix(value, "em") {
		multiplier, ok := parseLayoutCSSNumber(strings.TrimSuffix(value, "em"))
		if !ok {
			return 0, false
		}
		fontSize, ok := layoutLengthValue(style.FontSize)
		if !ok || fontSize <= 0 {
			return 0, false
		}
		indent := multiplier * fontSize
		if math.IsNaN(indent) || math.IsInf(indent, 0) {
			return 0, false
		}
		return indent, true
	}
	return layoutSignedLengthValue(value)
}

// parseTextSpacing resolves a computed spacing length. CSS font-relative em
// values are resolved against the originating text style's computed font size;
// the shared line builder stores all advances in CSS pixels.
func parseTextSpacing(value string, style TextStyle) (float64, bool) {
	value = strings.ToLower(trimCSSWhitespace(value))
	if value == "" || value == "normal" {
		return 0, true
	}
	if spacing, ok := layoutSignedLengthValue(value); ok {
		return spacing, true
	}
	if strings.HasSuffix(value, "em") {
		multiplier, ok := parseLayoutCSSNumber(strings.TrimSuffix(value, "em"))
		if !ok {
			return 0, false
		}
		fontSize, ok := layoutLengthValue(style.FontSize)
		if !ok || fontSize <= 0 {
			return 0, false
		}
		spacing := multiplier * fontSize
		if math.IsNaN(spacing) || math.IsInf(spacing, 0) {
			return 0, false
		}
		return spacing, true
	}
	return 0, false
}

func (b *textLineBuilder) lastBreak() int {
	for i := len(b.current) - 1; i >= 0; i-- {
		if b.current[i].cluster.BreakAfter {
			return i + 1
		}
	}
	return 0
}

type visualTextCluster struct {
	text      string
	style     TextStyle
	span      TextSourceSpan
	ascent    float64
	descent   float64
	direction string
}

// bidiVisualRunOrder applies the run-level part of UAX #9 L2. x/text's
// Ordering exposes runs in logical source order (with resolved direction), so
// the caller must still reorder those runs for visual presentation.
func bidiNextEmbeddingLevel(current int, rtl bool) int {
	next := current + 1
	if (next%2 == 1) != rtl {
		next++
	}
	return next
}

// bidiIsolateDirection resolves FSI from the first strong character before its
// matching PDI. Nested isolate contents are skipped.
func bidiIsolateDirection(clusters []visualTextCluster, start int) bool {
	depth := 0
	for i := start + 1; i < len(clusters); i++ {
		for _, r := range clusters[i].text {
			switch r {
			case '\u2066', '\u2067', '\u2068':
				depth++
				continue
			case '\u2069':
				if depth == 0 {
					return false
				}
				depth--
				continue
			}
			if depth != 0 {
				continue
			}
			if cssFirstStrongInText(string(r)) == "rtl" {
				return true
			}
			if cssFirstStrongInText(string(r)) == "ltr" {
				return false
			}
		}
	}
	return false
}

// bidiVisualClusterOrder applies UAX #9 L2 to shaped clusters. x/text exposes
// resolved run direction but not the full embedding level, so isolate nesting
// supplies the embedding floor while the resolved run supplies level parity.
func bidiClusterIsNumeric(text string) bool {
	if text == "" {
		return false
	}
	for _, r := range text {
		properties, _ := bidi.LookupRune(r)
		if properties.Class() != bidi.EN && properties.Class() != bidi.AN {
			return false
		}
	}
	return true
}

// bidiClusterNumericSeparatorContext reports whether a single ES/CS/ET
// cluster participates in a numeric run under the local W4/W5 context.
// ES and CS are accepted only between matching numeric classes; ET is
// accepted only adjacent to European numbers. Unresolved separators remain
// neutral and must not be allowed to bridge strong-direction boundaries.
func bidiClusterNumericSeparatorContext(clusters []visualTextCluster, index int) bool {
	if index < 0 || index >= len(clusters) {
		return false
	}
	classOf := func(text string) bidi.Class {
		if text == "" {
			return bidi.BN
		}
		class := bidi.BN
		for _, r := range text {
			properties, _ := bidi.LookupRune(r)
			current := properties.Class()
			if class == bidi.BN {
				class = current
			} else if class != current {
				return bidi.BN
			}
		}
		return class
	}
	current := classOf(clusters[index].text)
	if current != bidi.ES && current != bidi.CS && current != bidi.ET {
		return false
	}
	previous, next := bidi.BN, bidi.BN
	if index > 0 {
		previous = classOf(clusters[index-1].text)
	}
	if index+1 < len(clusters) {
		next = classOf(clusters[index+1].text)
	}
	if current == bidi.ET {
		return previous == bidi.EN || next == bidi.EN
	}
	return (previous == bidi.EN && next == bidi.EN) ||
		(previous == bidi.AN && next == bidi.AN)
}

func bidiClusterIsNumericContext(clusters []visualTextCluster, index int) bool {
	if index < 0 || index >= len(clusters) {
		return false
	}
	return bidiClusterIsNumeric(clusters[index].text) ||
		bidiClusterNumericSeparatorContext(clusters, index)
}

func bidiClusterStrongDirection(text, fallback string) string {
	for _, r := range text {
		class, _ := bidi.LookupRune(r)
		switch class.Class() {
		case bidi.L, bidi.EN, bidi.AN:
			return "ltr"
		case bidi.R, bidi.AL:
			return "rtl"
		}
	}
	return fallback
}

func bidiClusterHasRTLNeighbors(clusters []visualTextCluster, index int) bool {
	previousRTL, nextRTL := false, false
	for i := index - 1; i >= 0; i-- {
		if clusters[i].direction == "rtl" {
			previousRTL = true
			break
		}
		if clusters[i].direction == "ltr" && !bidiClusterIsNumericContext(clusters, i) {
			break
		}
	}
	for i := index + 1; i < len(clusters); i++ {
		if clusters[i].direction == "rtl" {
			nextRTL = true
			break
		}
		if clusters[i].direction == "ltr" && !bidiClusterIsNumericContext(clusters, i) {
			break
		}
	}
	return previousRTL && nextRTL
}

func bidiVisualClusterOrder(clusters []visualTextCluster, baseRTL bool, resolvedLevels []int) []int {
	type embedding struct {
		level    int
		isolate  bool
		override string
	}
	baseLevel := 0
	if baseRTL {
		baseLevel = 1
	}
	stack := []embedding{{level: baseLevel}}
	order := make([]int, len(clusters))
	levels := make([]int, len(clusters))
	for i, cluster := range clusters {
		// PDI first discards any embeddings opened inside the matching isolate,
		// then restores the level that was active before its initiator.
		for _, r := range cluster.text {
			if r == '\u2069' {
				for len(stack) > 1 {
					wasIsolate := stack[len(stack)-1].isolate
					stack = stack[:len(stack)-1]
					if wasIsolate {
						break
					}
				}
			}
		}
		active := stack[len(stack)-1]
		level := active.level
		// Directional overrides (LRO/RLO) replace the Unicode character
		// direction for every character in their scope. Do this after
		// cluster-class resolution, otherwise a strong L or R class would
		// incorrectly defeat the explicit override.
		if active.override != "" {
			cluster.direction = active.override
			cluster.span.Direction = active.override
			// The caller consumes the reordered clusters from this slice after
			// this function returns. Persist the override on the source cluster;
			// otherwise only the local copy used for L2 gets the corrected
			// direction and SourceSpan metadata remains stale.
			clusters[i] = cluster
		}
		// The bidi package exposes run direction but not the resolved
		// embedding level. resolvedLevels carries bounded cluster-context
		// inferences for cases where direction parity is insufficient.
		// Explicit embeddings and directional overrides own their embedding level.
		// The paragraph-level run inference is only a fallback for levels that
		// x/text does not expose; applying it inside RLO/LRO can move the run
		// out of the explicit scope and suppress the required L2 reversal.
		if active.override == "" && i < len(resolvedLevels) && resolvedLevels[i] > level {
			level = resolvedLevels[i]
		}
		// Numeric clusters inherit an even embedding level when enclosed
		// by RTL strong text. Resolve this at cluster granularity rather
		// than relying on x/text run boundaries, which expose parity only.
		if cluster.direction == "ltr" &&
			bidiClusterIsNumericContext(clusters, i) &&
			bidiClusterHasRTLNeighbors(clusters, i) && level < 2 {
			level = 2
		}
		rtl := cluster.direction == "rtl"
		if (level%2 == 1) != rtl {
			level++
		}
		levels[i] = level
		order[i] = i
		for _, r := range cluster.text {
			current := stack[len(stack)-1].level
			switch r {
			case '\u202a': // LRE
				stack = append(stack, embedding{level: bidiNextEmbeddingLevel(current, false), override: stack[len(stack)-1].override})
			case '\u202b': // RLE
				stack = append(stack, embedding{level: bidiNextEmbeddingLevel(current, true), override: stack[len(stack)-1].override})
			case '\u202e': // RLO
				stack = append(stack, embedding{level: bidiNextEmbeddingLevel(current, true), override: "rtl"})
			case '\u202d': // LRO
				stack = append(stack, embedding{level: bidiNextEmbeddingLevel(current, false), override: "ltr"})
			case '\u202c': // PDF
				if len(stack) > 1 && !stack[len(stack)-1].isolate {
					stack = stack[:len(stack)-1]
				}
			case '\u2066': // LRI
				stack = append(stack, embedding{level: bidiNextEmbeddingLevel(current, false), isolate: true})
			case '\u2067': // RLI
				stack = append(stack, embedding{level: bidiNextEmbeddingLevel(current, true), isolate: true})
			case '\u2068': // FSI
				stack = append(stack, embedding{level: bidiNextEmbeddingLevel(current, bidiIsolateDirection(clusters, i)), isolate: true})
			}
		}
	}
	maxLevel := 0
	minOdd := -1
	for _, level := range levels {
		if level > maxLevel {
			maxLevel = level
		}
		if level%2 == 1 && (minOdd < 0 || level < minOdd) {
			minOdd = level
		}
	}
	for level := maxLevel; level >= minOdd && minOdd >= 0; level-- {
		for start := 0; start < len(order); {
			if levels[order[start]] < level {
				start++
				continue
			}
			end := start + 1
			for end < len(order) && levels[order[end]] >= level {
				end++
			}
			for left, right := start, end-1; left < right; left, right = left+1, right-1 {
				order[left], order[right] = order[right], order[left]
			}
			start = end
		}
	}
	return order
}

// bidiExplicitOverrideDirections resolves only the directional override
// controls (LRO/RLO/PDF) in logical cluster order. It is kept as a separate
// pass so fragment reconstruction does not depend on mutations made while
// calculating visual embedding levels.
func bidiExplicitOverrideDirections(clusters []visualTextCluster) map[int]string {
	type overrideState struct {
		override string
		isolate  bool
	}
	stack := []overrideState{{}}
	directions := make(map[int]string, len(clusters))
	for i, cluster := range clusters {
		for _, r := range cluster.text {
			if r == '\u2069' {
				for len(stack) > 1 {
					wasIsolate := stack[len(stack)-1].isolate
					stack = stack[:len(stack)-1]
					if wasIsolate {
						break
					}
				}
			}
		}
		active := stack[len(stack)-1]
		if active.override != "" {
			directions[i] = active.override
		}
		for _, r := range cluster.text {
			switch r {
			case '\u202a', '\u202b':
				stack = append(stack, overrideState{override: stack[len(stack)-1].override})
			case '\u202d':
				stack = append(stack, overrideState{override: "ltr"})
			case '\u202e':
				stack = append(stack, overrideState{override: "rtl"})
			case '\u202c':
				if len(stack) > 1 && !stack[len(stack)-1].isolate {
					stack = stack[:len(stack)-1]
				}
			case '\u2066', '\u2067', '\u2068':
				stack = append(stack, overrideState{override: "", isolate: true})
			}
		}
	}
	return directions
}

func reorderTextFragmentsForBidi(fragments []TextFragment) []TextFragment {
	var clusters []visualTextCluster
	var logicalText strings.Builder
	baseDirection := ""
	for _, fragment := range fragments {
		if baseDirection == "" {
			baseDirection = fragment.Style.Direction
		}
		for _, span := range fragment.SourceSpans {
			text := span.Text
			if text == "" {
				continue
			}
			clusters = append(clusters, visualTextCluster{
				text: text, style: fragment.Style, span: span,
				ascent: fragment.Ascent, descent: fragment.Descent,
			})
			logicalText.WriteString(text)
		}
	}
	if len(clusters) == 0 {
		return fragments
	}
	text := logicalText.String()
	baseRTL := strings.EqualFold(strings.TrimSpace(baseDirection), "rtl")
	if strings.TrimSpace(baseDirection) == "" {
		baseRTL = cssFirstStrongInText(text) == "rtl"
	}
	paragraph := bidi.Paragraph{}
	options := []bidi.Option{}
	if baseRTL {
		options = append(options, bidi.DefaultDirection(bidi.RightToLeft))
	} else {
		options = append(options, bidi.DefaultDirection(bidi.LeftToRight))
	}
	if _, err := paragraph.SetString(text, options...); err != nil {
		return fragments
	}
	ordering, err := paragraph.Order()
	if err != nil || ordering.NumRuns() == 0 {
		return fragments
	}
	runs := make([]bidi.Run, ordering.NumRuns())
	for i := range runs {
		runs[i] = ordering.Run(i)
	}
	runeRun := make([]int, len([]rune(text)))
	for runIndex := range runs {
		start, end := runs[runIndex].Pos()
		for runeIndex := start; runeIndex <= end && runeIndex < len(runeRun); runeIndex++ {
			if runeIndex >= 0 {
				runeRun[runeIndex] = runIndex
			}
		}
	}
	clustersByRun := make([][]visualTextCluster, len(runs))
	clusterRunIndices := make([]int, len(clusters))
	runeOffset := 0
	for clusterIndex := range clusters {
		runeCount := len([]rune(clusters[clusterIndex].text))
		if runeCount == 0 {
			continue
		}
		runIndex := runeRun[runeOffset]
		if runIndex < 0 || runIndex >= len(runs) {
			return fragments
		}
		direction := "ltr"
		if runs[runIndex].Direction() == bidi.RightToLeft {
			direction = "rtl"
		}
		// Run direction is only a parity summary and can include weak
		// numeric characters. Prefer the cluster's own Unicode bidi class
		// for strong letters and numbers; retain the run as neutral fallback.
		direction = bidiClusterStrongDirection(clusters[clusterIndex].text, direction)
		clusters[clusterIndex].direction = direction
		clusters[clusterIndex].span.Direction = direction
		clusterRunIndices[clusterIndex] = runIndex
		clustersByRun[runIndex] = append(clustersByRun[runIndex], clusters[clusterIndex])
		runeOffset += runeCount
	}
	// Recover the common even embedding level for LTR runs enclosed by
	// RTL runs. This is essential for numeric runs between RTL words: their
	// direction is LTR, but their resolved level is 2 rather than paragraph
	// level 0. Keep the inferred level per cluster so style boundaries do not
	// split the paragraph's directional context.
	resolvedLevels := make([]int, len(clusters))
	for i, runIndex := range clusterRunIndices {
		if runs[runIndex].Direction() == bidi.RightToLeft {
			resolvedLevels[i] = 1
			continue
		}
		if baseRTL {
			resolvedLevels[i] = 2
			continue
		}
		if runIndex > 0 && runIndex+1 < len(runs) &&
			runs[runIndex-1].Direction() == bidi.RightToLeft &&
			runs[runIndex+1].Direction() == bidi.RightToLeft {
			resolvedLevels[i] = 2
		}
	}
	explicitDirections := bidiExplicitOverrideDirections(clusters)
	var visual []visualTextCluster
	for _, clusterIndex := range bidiVisualClusterOrder(clusters, baseRTL, resolvedLevels) {
		cluster := clusters[clusterIndex]
		// Apply the logical-scope override result after visual ordering too:
		// this is the metadata consumed by final TextFragment reconstruction.
		if direction, ok := explicitDirections[clusterIndex]; ok {
			cluster.direction = direction
			cluster.span.Direction = direction
		}
		visual = append(visual, cluster)
	}
	if len(visual) != len(clusters) {
		return fragments
	}
	var result []TextFragment
	for _, cluster := range visual {
		n := len(result)
		if n > 0 && result[n-1].Style == cluster.style {
			fragment := &result[n-1]
			span := cluster.span
			span.X = fragment.Width
			fragment.Text += cluster.text
			fragment.Width += span.Width
			fragment.SourceSpans = append(fragment.SourceSpans, span)
			if cluster.ascent > fragment.Ascent {
				fragment.Ascent = cluster.ascent
			}
			if cluster.descent > fragment.Descent {
				fragment.Descent = cluster.descent
			}
		} else {
			span := cluster.span
			span.X = 0
			result = append(result, TextFragment{
				Text: cluster.text, Style: cluster.style, Width: span.Width,
				Ascent: cluster.ascent, Descent: cluster.descent,
				SourceSpans: []TextSourceSpan{span},
			})
		}
	}
	return result
}

func (b *textLineBuilder) emit(count int, paragraphFinal bool) {
	if count < 0 || count > len(b.current) {
		count = len(b.current)
	}
	availableWidth := b.currentLineAvailableWidth()
	indent := b.currentLineIndent()
	if paragraphFinal && count > 0 &&
		strings.EqualFold(strings.TrimSpace(b.current[0].style.TextAlignLast), "justify") {
		justifyTextLine(b.current[:count], availableWidth)
	}
	line := TextLine{Y: b.y}
	for i := 0; i < count; i++ {
		item := b.current[i]
		line.Width += item.cluster.Advance
		if item.ascent > line.Ascent {
			line.Ascent = item.ascent
		}
		if item.descent > line.Descent {
			line.Descent = item.descent
		}
		if item.lineHeight > line.Height {
			line.Height = item.lineHeight
		}
		n := len(line.Fragments)
		if n > 0 && line.Fragments[n-1].Style == item.style {
			fragment := &line.Fragments[n-1]
			fragment.Text += item.cluster.Text
			fragment.SourceSpans = append(fragment.SourceSpans, TextSourceSpan{
				Text:            item.cluster.Text,
				InlineItemIndex: item.inlineItemIndex,
				StartByte:       item.sourceStartByte, EndByte: item.sourceEndByte,
				X: fragment.Width, Width: item.cluster.Advance,
				GlyphXOffset: item.cluster.XOffset, GlyphYOffset: item.cluster.YOffset,
				VerticalAdvance: item.cluster.YAdvance,
				BreakAfter:      item.cluster.BreakAfter, GlyphID: item.cluster.GlyphID, HasGlyph: item.cluster.HasGlyph, Font: item.cluster.Font, VariationCoordinates: cloneSFNTVariationCoordinates(item.cluster.VariationCoordinates),
				LigatureComponents:       append([]string(nil), item.cluster.LigatureComponents...),
				LigatureSpanContinuation: item.cluster.LigatureSpanContinuation,
				SourceRanges:             sourceRangesForTextSpan(item.inlineItem, item.sourceStartByte, item.sourceEndByte),
			})
			fragment.Width += item.cluster.Advance
			if item.ascent > fragment.Ascent {
				fragment.Ascent = item.ascent
			}
			if item.descent > fragment.Descent {
				fragment.Descent = item.descent
			}
		} else {
			line.Fragments = append(line.Fragments, TextFragment{
				Text: item.cluster.Text, Style: item.style, Width: item.cluster.Advance,
				Ascent: item.ascent, Descent: item.descent,
				SourceSpans: []TextSourceSpan{{
					Text:            item.cluster.Text,
					InlineItemIndex: item.inlineItemIndex,
					StartByte:       item.sourceStartByte, EndByte: item.sourceEndByte,
					Width:        item.cluster.Advance,
					GlyphXOffset: item.cluster.XOffset, GlyphYOffset: item.cluster.YOffset,
					VerticalAdvance: item.cluster.YAdvance,
					BreakAfter:      item.cluster.BreakAfter, GlyphID: item.cluster.GlyphID, HasGlyph: item.cluster.HasGlyph, Font: item.cluster.Font, VariationCoordinates: cloneSFNTVariationCoordinates(item.cluster.VariationCoordinates),
					LigatureComponents:       append([]string(nil), item.cluster.LigatureComponents...),
					LigatureSpanContinuation: item.cluster.LigatureSpanContinuation,
					SourceRanges:             sourceRangesForTextSpan(item.inlineItem, item.sourceStartByte, item.sourceEndByte),
				}},
			})
		}
	}
	if count == 0 && b.emptyMetrics != nil {
		line.Ascent = b.emptyMetrics.ascent
		line.Descent = b.emptyMetrics.descent
		line.Height = b.emptyMetrics.lineHeight
	}
	if metricsHeight := line.Ascent + line.Descent; metricsHeight > line.Height {
		line.Height = metricsHeight
	}
	b.emptyMetrics = nil
	line.Baseline = (line.Height-line.Ascent-line.Descent)/2 + line.Ascent
	line.Fragments = reorderTextFragmentsForBidi(line.Fragments)
	if count > 0 {
		style := b.current[0].style
		if paragraphFinal {
			alignLast := strings.ToLower(strings.TrimSpace(style.TextAlignLast))
			if alignLast == "justify" {
				style.TextAlign = "start"
			} else if alignLast != "" && alignLast != "auto" {
				style.TextAlign = alignLast
			}
		}
		line.OffsetX = indent + textLineAlignmentOffset(style, line.Width, availableWidth)
	}
	x := line.OffsetX
	for i := range line.Fragments {
		fragment := &line.Fragments[i]
		fragment.X = x
		for spanIndex := range fragment.SourceSpans {
			fragment.SourceSpans[spanIndex].X += x
		}
		x += fragment.Width
	}
	b.lines = append(b.lines, line)
	b.y += line.Height
	b.endedWithHardBreak = false
	b.paragraphLineIndex++
}

func (b *textLineBuilder) flushHardBreak(metrics measuredTextCluster) {
	if len(b.current) == 0 {
		b.emptyMetrics = &metrics
	}
	b.emit(len(b.current), true)
	b.current = nil
	b.width = 0
	b.emptyMetrics = &metrics
	b.endedWithHardBreak = true
	b.paragraphLineIndex = 0
	b.paragraphIndent = 0
}

// justifyTextLine distributes remaining inline space across interior
// whitespace or CJK inter-character opportunities. Trailing whitespace is
// excluded; callers choose whether the current line should be justified.
func justifyTextLine(clusters []measuredTextCluster, availableWidth float64) {
	width := 0.0
	lastContent := -1
	for i := range clusters {
		width += clusters[i].cluster.Advance
		if !isWordSpacingCluster(clusters[i].cluster.Text) &&
			!isLetterSpacingIgnorableCluster(clusters[i].cluster.Text) {
			lastContent = i
		}
	}
	if lastContent < 0 || width >= availableWidth {
		return
	}
	opportunities := make([]int, 0)
	for i := 0; i < lastContent; i++ {
		if isWordSpacingCluster(clusters[i].cluster.Text) {
			opportunities = append(opportunities, i)
			continue
		}
		if i+1 <= lastContent &&
			isCJKJustificationCluster(clusters[i].cluster.Text) &&
			isCJKJustificationCluster(clusters[i+1].cluster.Text) {
			// Expand the preceding cluster without splitting its source span.
			opportunities = append(opportunities, i)
		}
	}
	if len(opportunities) == 0 {
		return
	}
	extra := (availableWidth - width) / float64(len(opportunities))
	for _, index := range opportunities {
		clusters[index].cluster.Advance += extra
	}
}

// isCJKJustificationCluster accepts ideographic, kana, and hangul clusters.
// Combining marks may accompany a base character; punctuation and mixed
// Latin clusters are not inter-character expansion opportunities.
func isCJKJustificationCluster(text string) bool {
	hasBase := false
	for _, r := range text {
		if unicode.Is(unicode.Han, r) || unicode.Is(unicode.Hiragana, r) ||
			unicode.Is(unicode.Katakana, r) || unicode.Is(unicode.Hangul, r) {
			hasBase = true
			continue
		}
		if unicode.Is(unicode.Mn, r) || unicode.Is(unicode.Mc, r) {
			continue
		}
		return false
	}
	return hasBase
}

func (b *textLineBuilder) add(cluster measuredTextCluster) {
	b.append(cluster)
	if b.width <= b.currentLineAvailableWidth() {
		return
	}
	for b.width > b.currentLineAvailableWidth() {
		breakAt := b.lastBreak()
		if breakAt == 0 {
			return
		}
		prefix := append([]measuredTextCluster(nil), b.current[:breakAt]...)
		tail := append([]measuredTextCluster(nil), b.current[breakAt:]...)
		oldWidth := b.width
		b.current = prefix
		b.width = 0
		for _, item := range prefix {
			b.width += item.cluster.Advance
		}
		originalPrefixWidth := b.width
		if len(prefix) > 0 && strings.EqualFold(strings.TrimSpace(prefix[0].style.TextAlign), "justify") {
			justifyTextLine(b.current, b.currentLineAvailableWidth())
			b.width = 0
			for _, item := range b.current {
				b.width += item.cluster.Advance
			}
		}
		b.emit(len(b.current), false)
		b.current = tail
		b.width = oldWidth - originalPrefixWidth
	}
}

// isLetterSpacingIgnorableCluster excludes formatting controls that do not
// represent typographic character units and therefore do not create spacing
// opportunities of their own.
// isWordSpacingCluster reports clusters consisting only of Unicode whitespace.
func isWordSpacingCluster(text string) bool {
	return text != "" && strings.TrimSpace(text) == ""
}

func isLetterSpacingIgnorableCluster(text string) bool {
	if text == "" {
		return true
	}
	for _, r := range text {
		if !isSFNTDefaultIgnorableControl(r) && !isUnicodeVariationSelector(r) {
			return false
		}
	}
	return true
}

// applyTextParagraphSpacing applies spacing across adjacent inline items while
// keeping hard breaks as paragraph boundaries. The spacing value belongs to
// the preceding cluster, matching the computed style of the character that
// creates the spacing opportunity.
func applyTextParagraphSpacing(builder *textLineBuilder, clusters []measuredTextCluster) {
	for i := range clusters {
		cluster := &clusters[i]
		if !isLetterSpacingIgnorableCluster(cluster.cluster.Text) {
			for next := i + 1; next < len(clusters); next++ {
				if !isLetterSpacingIgnorableCluster(clusters[next].cluster.Text) {
					cluster.cluster.Advance += cluster.letterSpacing
					break
				}
			}
		}
		if cluster.wordSpacing != 0 && isWordSpacingCluster(cluster.cluster.Text) {
			for next := i + 1; next < len(clusters); next++ {
				nextText := clusters[next].cluster.Text
				if !isWordSpacingCluster(nextText) && !isLetterSpacingIgnorableCluster(nextText) {
					cluster.cluster.Advance += cluster.wordSpacing
					break
				}
			}
		}
		builder.add(*cluster)
	}
}

// BuildTextLines shapes normalized inline items and greedily constructs lines
// within maxWidth CSS pixels. Only provider-declared BreakAfter opportunities
// are used; hard breaks always end a line, and items with AllowSoftWrap=false
// cannot create soft breaks. A single unbreakable segment may overflow.
func BuildTextLines(items []InlineTextItem, maxWidth float64, shaper TextShaper) ([]TextLine, error) {
	if math.IsNaN(maxWidth) || math.IsInf(maxWidth, 0) || maxWidth <= 0 {
		return nil, errors.New("goheadless: text line width must be finite and positive")
	}
	if shaper == nil {
		return nil, errors.New("goheadless: text line builder requires a text shaper")
	}
	builder := textLineBuilder{maxWidth: maxWidth}
	var paragraphClusters []measuredTextCluster
	flushParagraph := func() error {
		if len(paragraphClusters) > 0 {
			indent, ok := parseTextIndent(paragraphClusters[0].style.TextIndent, maxWidth, paragraphClusters[0].style)
			if !ok || math.IsNaN(indent) || math.IsInf(indent, 0) {
				return fmt.Errorf("goheadless: invalid text-indent %q", paragraphClusters[0].style.TextIndent)
			}
			builder.paragraphIndent = indent
			builder.paragraphLineIndex = 0
		}
		applyTextParagraphSpacing(&builder, paragraphClusters)
		paragraphClusters = nil
		return nil
	}
	for itemIndex, item := range items {
		switch item.Kind {
		case InlineTextHardBreak:
			if err := flushParagraph(); err != nil {
				return nil, err
			}
			shaped, err := shaper.ShapeText("", item.Style)
			if err != nil {
				return nil, fmt.Errorf("goheadless: shape hard-break metrics at inline item %d: %w", itemIndex, err)
			}
			if err := ValidateShapedText("", shaped); err != nil {
				return nil, fmt.Errorf("goheadless: invalid hard-break metrics at inline item %d: %w", itemIndex, err)
			}
			lineHeight, err := ResolveTextLineHeight(item.Style, shaped)
			if err != nil {
				return nil, fmt.Errorf("goheadless: resolve hard-break line-height at inline item %d: %w", itemIndex, err)
			}
			builder.flushHardBreak(measuredTextCluster{
				style: item.Style, ascent: shaped.Ascent, descent: shaped.Descent, lineHeight: lineHeight,
			})
		case InlineTextContent:
			if item.Text == "" {
				continue
			}
			shaped, err := shaper.ShapeText(item.Text, item.Style)
			if err != nil {
				return nil, fmt.Errorf("goheadless: shape inline item %d: %w", itemIndex, err)
			}
			if err := ValidateShapedText(item.Text, shaped); err != nil {
				return nil, fmt.Errorf("goheadless: invalid shaping result for inline item %d: %w", itemIndex, err)
			}
			lineHeight, err := ResolveTextLineHeight(item.Style, shaped)
			if err != nil {
				return nil, fmt.Errorf("goheadless: resolve line-height for inline item %d: %w", itemIndex, err)
			}
			letterSpacing, valid := parseTextSpacing(item.Style.LetterSpacing, item.Style)
			if !valid {
				return nil, fmt.Errorf("goheadless: invalid letter-spacing %q at inline item %d", item.Style.LetterSpacing, itemIndex)
			}
			wordSpacing, valid := parseTextSpacing(item.Style.WordSpacing, item.Style)
			if !valid {
				return nil, fmt.Errorf("goheadless: invalid word-spacing %q at inline item %d", item.Style.WordSpacing, itemIndex)
			}
			sourceOffset := 0
			for _, cluster := range shaped.Clusters {
				if !item.AllowSoftWrap {
					cluster.BreakAfter = false
				}
				sourceStart := sourceOffset
				sourceOffset += len(cluster.Text)
				paragraphClusters = append(paragraphClusters, measuredTextCluster{
					cluster: cluster, style: item.Style, ascent: shaped.Ascent,
					descent: shaped.Descent, lineHeight: lineHeight,
					letterSpacing: letterSpacing, wordSpacing: wordSpacing,
					inlineItemIndex: itemIndex, inlineItem: item, sourceStartByte: sourceStart, sourceEndByte: sourceOffset,
				})
			}
		default:
			return nil, fmt.Errorf("goheadless: unsupported inline text item kind %d at index %d", item.Kind, itemIndex)
		}
	}
	if err := flushParagraph(); err != nil {
		return nil, err
	}
	if len(builder.current) > 0 {
		builder.emit(len(builder.current), true)
	} else if builder.endedWithHardBreak {
		// A terminal hard break starts a final, empty line.
		builder.emit(0, true)
	}
	return builder.lines, nil
}
