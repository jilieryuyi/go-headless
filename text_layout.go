package goheadless

import (
	"errors"
	"fmt"
	"math"
	"strings"
)

// TextFragment is a measured, positioned run fragment within a line.
type TextFragment struct {
	Text   string
	Style  TextStyle
	X      float64
	Width  float64
	Ascent float64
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
	InlineItemIndex int
	StartByte       int
	EndByte         int
	X               float64
	Width           float64
	GlyphXOffset    float64
	GlyphYOffset    float64
	VerticalAdvance float64
	// SourceRanges resolve this normalized cluster range to original DOM
	// text-node byte ranges. Collapsed whitespace may have multiple origins.
	SourceRanges []InlineTextSourceRange
}

// TextLine is one completed inline line. Baseline is measured from the line's
// top edge. Width is the sum of fragment advances; Height includes resolved
// line-height leading and never falls below the maximum font ascent+descent.
type TextLine struct {
	Y        float64
	// OffsetX positions the content advance interval within the available line box.
	// Width remains the intrinsic sum of cluster advances.
	OffsetX  float64
	Width    float64
	Height   float64
	Baseline float64
	Ascent   float64
	Descent  float64
	Fragments []TextFragment
}

type measuredTextCluster struct {
	cluster ShapedCluster
	style TextStyle
	ascent float64
	descent float64
	lineHeight float64
	inlineItemIndex int
	inlineItem InlineTextItem
	sourceStartByte int
	sourceEndByte int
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
		if rtl { return 0 }
		return availableWidth - contentWidth
	case "start", "":
		if rtl { return availableWidth - contentWidth }
		return 0
	default:
		// Unsupported alignment modes (including distributed justification)
		// retain the deterministic logical-start fallback.
		if rtl { return availableWidth - contentWidth }
		return 0
	}
}

type textLineBuilder struct {
	lines []TextLine
	current []measuredTextCluster
	width float64
	maxWidth float64
	y float64
	endedWithHardBreak bool
	emptyMetrics *measuredTextCluster
}

func (b *textLineBuilder) append(cluster measuredTextCluster) {
	b.current = append(b.current, cluster)
	b.width += cluster.cluster.Advance
}

func (b *textLineBuilder) lastBreak() int {
	for i := len(b.current)-1; i >= 0; i-- {
		if b.current[i].cluster.BreakAfter {
			return i+1
		}
	}
	return 0
}

func (b *textLineBuilder) emit(count int) {
	if count < 0 || count > len(b.current) {
		count = len(b.current)
	}
	line := TextLine{Y: b.y}
	for i := 0; i < count; i++ {
		item := b.current[i]
		line.Width += item.cluster.Advance
		if item.ascent > line.Ascent { line.Ascent = item.ascent }
		if item.descent > line.Descent { line.Descent = item.descent }
		if item.lineHeight > line.Height { line.Height = item.lineHeight }
		n := len(line.Fragments)
		if n > 0 && line.Fragments[n-1].Style == item.style {
			fragment := &line.Fragments[n-1]
			fragment.Text += item.cluster.Text
			fragment.SourceSpans = append(fragment.SourceSpans, TextSourceSpan{
				InlineItemIndex: item.inlineItemIndex,
				StartByte: item.sourceStartByte, EndByte: item.sourceEndByte,
				X: fragment.Width, Width: item.cluster.Advance,
				GlyphXOffset: item.cluster.XOffset, GlyphYOffset: item.cluster.YOffset,
				VerticalAdvance: item.cluster.YAdvance,
				SourceRanges: sourceRangesForTextSpan(item.inlineItem, item.sourceStartByte, item.sourceEndByte),
			})
			fragment.Width += item.cluster.Advance
			if item.ascent > fragment.Ascent { fragment.Ascent = item.ascent }
			if item.descent > fragment.Descent { fragment.Descent = item.descent }
		} else {
			line.Fragments = append(line.Fragments, TextFragment{
				Text: item.cluster.Text, Style: item.style, Width: item.cluster.Advance,
				Ascent: item.ascent, Descent: item.descent,
				SourceSpans: []TextSourceSpan{{
					InlineItemIndex: item.inlineItemIndex,
					StartByte: item.sourceStartByte, EndByte: item.sourceEndByte,
					Width: item.cluster.Advance,
					GlyphXOffset: item.cluster.XOffset, GlyphYOffset: item.cluster.YOffset,
					VerticalAdvance: item.cluster.YAdvance,
					SourceRanges: sourceRangesForTextSpan(item.inlineItem, item.sourceStartByte, item.sourceEndByte),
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
	if count > 0 {
		line.OffsetX = textLineAlignmentOffset(b.current[0].style, line.Width, b.maxWidth)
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
}

func (b *textLineBuilder) flushHardBreak(metrics measuredTextCluster) {
	if len(b.current) == 0 {
		b.emptyMetrics = &metrics
	}
	b.emit(len(b.current))
	b.current = nil
	b.width = 0
	b.emptyMetrics = &metrics
	b.endedWithHardBreak = true
}

func (b *textLineBuilder) add(cluster measuredTextCluster) {
	b.append(cluster)
	if b.width <= b.maxWidth {
		return
	}
	for b.width > b.maxWidth {
		breakAt := b.lastBreak()
		if breakAt == 0 {
			return
		}
		prefix := append([]measuredTextCluster(nil), b.current[:breakAt]...)
		tail := append([]measuredTextCluster(nil), b.current[breakAt:]...)
		oldWidth := b.width
		b.current = prefix
		b.width = 0
		for _, item := range prefix { b.width += item.cluster.Advance }
		b.emit(len(b.current))
		b.current = tail
		b.width = oldWidth-b.width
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
	for itemIndex, item := range items {
		switch item.Kind {
		case InlineTextHardBreak:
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
			if item.Text == "" { continue }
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
			sourceOffset := 0
			for _, cluster := range shaped.Clusters {
				if !item.AllowSoftWrap {
					cluster.BreakAfter = false
				}
				sourceStart := sourceOffset
				sourceOffset += len(cluster.Text)
				builder.add(measuredTextCluster{
					cluster: cluster, style: item.Style, ascent: shaped.Ascent,
					descent: shaped.Descent, lineHeight: lineHeight,
					inlineItemIndex: itemIndex, inlineItem: item, sourceStartByte: sourceStart, sourceEndByte: sourceOffset,
				})
			}
		default:
			return nil, fmt.Errorf("goheadless: unsupported inline text item kind %d at index %d", item.Kind, itemIndex)
		}
	}
	if len(builder.current) > 0 {
		builder.emit(len(builder.current))
	} else if builder.endedWithHardBreak {
		// A terminal hard break starts a final, empty line.
		builder.emit(0)
	}
	return builder.lines, nil
}
