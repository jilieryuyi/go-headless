package goheadless

import (
	"errors"
	"fmt"
	"math"
	"reflect"
	"strings"
	"testing"
)

type fixtureTextShaper struct {
	results map[string]ShapedText
	err     error
	calls   *[]string
}

func (s fixtureTextShaper) ShapeText(text string, style TextStyle) (ShapedText, error) {
	if s.calls != nil {
		*s.calls = append(*s.calls, text)
	}
	if s.err != nil {
		return ShapedText{}, s.err
	}
	result, ok := s.results[text]
	if !ok {
		return ShapedText{}, fmt.Errorf("missing shaping fixture for text %q (white-space=%q, font-size=%q, line-height=%q)", text, style.WhiteSpace, style.FontSize, style.LineHeight)
	}
	return result, nil
}

func TestBuildTextLinesAppliesLetterSpacingBetweenShapedClusters(t *testing.T) {
	style := TextStyle{FontSize: "10px", LineHeight: "12px", LetterSpacing: "2px"}
	shaper := fixtureTextShaper{results: map[string]ShapedText{
		"abc": {Clusters: []ShapedCluster{
			{Text: "a", Advance: 4},
			{Text: "b", Advance: 5},
			{Text: "c", Advance: 6},
		}, Ascent: 8, Descent: 2},
	}}
	lines, err := BuildTextLines([]InlineTextItem{{
		Kind: InlineTextContent, Text: "abc", Style: style, AllowSoftWrap: true,
	}}, 100, shaper)
	if err != nil {
		t.Fatal(err)
	}
	if len(lines) != 1 || lines[0].Width != 19 {
		t.Fatalf("letter-spaced line width = %#v, want 19", lines)
	}
	spans := lines[0].Fragments[0].SourceSpans
	if len(spans) != 3 || spans[0].Width != 6 || spans[1].X != 6 || spans[1].Width != 7 || spans[2].X != 13 || spans[2].Width != 6 {
		t.Fatalf("letter-spaced source spans = %#v, want advances 6, 7, 6", spans)
	}
}

func TestBuildTextLinesSupportsNegativeAndNormalLetterSpacing(t *testing.T) {
	shaper := fixtureTextShaper{results: map[string]ShapedText{
		"ab": {Clusters: []ShapedCluster{{Text: "a", Advance: 5}, {Text: "b", Advance: 5}}, Ascent: 8, Descent: 2},
	}}
	for _, tc := range []struct {
		name  string
		value string
		want  float64
	}{
		{name: "negative", value: "-1px", want: 9},
		{name: "normal", value: "normal", want: 10},
		{name: "initial", value: "", want: 10},
	} {
		t.Run(tc.name, func(t *testing.T) {
			lines, err := BuildTextLines([]InlineTextItem{{
				Kind: InlineTextContent, Text: "ab",
				Style:         TextStyle{FontSize: "10px", LetterSpacing: tc.value},
				AllowSoftWrap: true,
			}}, 100, shaper)
			if err != nil {
				t.Fatal(err)
			}
			if len(lines) != 1 || lines[0].Width != tc.want {
				t.Fatalf("line width = %#v, want %v", lines, tc.want)
			}
		})
	}
}

func TestBuildTextLinesRejectsInvalidLetterSpacing(t *testing.T) {
	shaper := fixtureTextShaper{results: map[string]ShapedText{
		"ab": {Clusters: []ShapedCluster{{Text: "a", Advance: 5}, {Text: "b", Advance: 5}}, Ascent: 8, Descent: 2},
	}}
	_, err := BuildTextLines([]InlineTextItem{{
		Kind: InlineTextContent, Text: "ab",
		Style:         TextStyle{FontSize: "10px", LetterSpacing: "1rem"},
		AllowSoftWrap: true,
	}}, 100, shaper)
	if err == nil {
		t.Fatal("unsupported rem letter-spacing unit unexpectedly succeeded")
	}
}

func TestBuildTextLinesAppliesWordSpacingBetweenWords(t *testing.T) {
	shaper := fixtureTextShaper{results: map[string]ShapedText{
		"a b": {Clusters: []ShapedCluster{
			{Text: "a", Advance: 4},
			{Text: " ", Advance: 2},
			{Text: "b", Advance: 5},
		}, Ascent: 8, Descent: 2},
	}}
	lines, err := BuildTextLines([]InlineTextItem{{
		Kind: InlineTextContent, Text: "a b",
		Style:         TextStyle{FontSize: "10px", WordSpacing: "3px"},
		AllowSoftWrap: true,
	}}, 100, shaper)
	if err != nil {
		t.Fatal(err)
	}
	if len(lines) != 1 || lines[0].Width != 14 {
		t.Fatalf("word-spaced line width = %#v, want 14", lines)
	}
	spans := lines[0].Fragments[0].SourceSpans
	if len(spans) != 3 || spans[1].Width != 5 || spans[2].X != 9 {
		t.Fatalf("word-spaced source spans = %#v, want whitespace width 5 and next x=9", spans)
	}
}

func TestBuildTextLinesSupportsNegativeAndNormalWordSpacing(t *testing.T) {
	shaper := fixtureTextShaper{results: map[string]ShapedText{
		"a b": {Clusters: []ShapedCluster{{Text: "a", Advance: 4}, {Text: " ", Advance: 2}, {Text: "b", Advance: 4}}, Ascent: 8, Descent: 2},
	}}
	for _, tc := range []struct {
		name  string
		value string
		want  float64
	}{
		{name: "negative", value: "-1px", want: 9},
		{name: "normal", value: "normal", want: 10},
		{name: "initial", value: "", want: 10},
	} {
		t.Run(tc.name, func(t *testing.T) {
			lines, err := BuildTextLines([]InlineTextItem{{
				Kind: InlineTextContent, Text: "a b",
				Style:         TextStyle{FontSize: "10px", WordSpacing: tc.value},
				AllowSoftWrap: true,
			}}, 100, shaper)
			if err != nil {
				t.Fatal(err)
			}
			if len(lines) != 1 || lines[0].Width != tc.want {
				t.Fatalf("line width = %#v, want %v", lines, tc.want)
			}
		})
	}
}

func TestBuildTextLinesRejectsInvalidWordSpacing(t *testing.T) {
	shaper := fixtureTextShaper{results: map[string]ShapedText{
		"a b": {Clusters: []ShapedCluster{{Text: "a", Advance: 4}, {Text: " ", Advance: 2}, {Text: "b", Advance: 4}}, Ascent: 8, Descent: 2},
	}}
	_, err := BuildTextLines([]InlineTextItem{{
		Kind: InlineTextContent, Text: "a b",
		Style:         TextStyle{FontSize: "10px", WordSpacing: "1rem"},
		AllowSoftWrap: true,
	}}, 100, shaper)
	if err == nil {
		t.Fatal("unsupported rem word-spacing unit unexpectedly succeeded")
	}
}

func TestBuildTextLinesAppliesSpacingAcrossInlineItemBoundaries(t *testing.T) {
	t.Run("letter-spacing uses preceding inline style", func(t *testing.T) {
		shaper := fixtureTextShaper{results: map[string]ShapedText{
			"a": {Clusters: []ShapedCluster{{Text: "a", Advance: 4}}, Ascent: 8, Descent: 2},
			"b": {Clusters: []ShapedCluster{{Text: "b", Advance: 5}}, Ascent: 8, Descent: 2},
		}}
		items := []InlineTextItem{
			{Kind: InlineTextContent, Text: "a", Style: TextStyle{FontSize: "10px", LetterSpacing: "2px"}, AllowSoftWrap: true},
			{Kind: InlineTextContent, Text: "b", Style: TextStyle{FontSize: "10px"}, AllowSoftWrap: true},
		}
		lines, err := BuildTextLines(items, 100, shaper)
		if err != nil {
			t.Fatal(err)
		}
		if len(lines) != 1 || lines[0].Width != 11 {
			t.Fatalf("cross-item letter spacing width = %#v, want 11", lines)
		}
	})

	t.Run("word-spacing uses whitespace inline style", func(t *testing.T) {
		shaper := fixtureTextShaper{results: map[string]ShapedText{
			"a ": {Clusters: []ShapedCluster{{Text: "a", Advance: 4}, {Text: " ", Advance: 2}}, Ascent: 8, Descent: 2},
			"b":  {Clusters: []ShapedCluster{{Text: "b", Advance: 5}}, Ascent: 8, Descent: 2},
		}}
		items := []InlineTextItem{
			{Kind: InlineTextContent, Text: "a ", Style: TextStyle{FontSize: "10px", WordSpacing: "3px"}, AllowSoftWrap: true},
			{Kind: InlineTextContent, Text: "b", Style: TextStyle{FontSize: "10px"}, AllowSoftWrap: true},
		}
		lines, err := BuildTextLines(items, 100, shaper)
		if err != nil {
			t.Fatal(err)
		}
		if len(lines) != 1 || lines[0].Width != 14 {
			t.Fatalf("cross-item word spacing width = %#v, want 14", lines)
		}
	})

	t.Run("hard break ends spacing opportunities", func(t *testing.T) {
		firstStyle := TextStyle{FontSize: "10px", LetterSpacing: "2px"}
		secondStyle := TextStyle{FontSize: "10px"}
		shaper := fixtureTextShaper{results: map[string]ShapedText{
			"a": {Clusters: []ShapedCluster{{Text: "a", Advance: 4}}, Ascent: 8, Descent: 2},
			"":  {Ascent: 8, Descent: 2},
			"b": {Clusters: []ShapedCluster{{Text: "b", Advance: 5}}, Ascent: 8, Descent: 2},
		}}
		items := []InlineTextItem{
			{Kind: InlineTextContent, Text: "a", Style: firstStyle, AllowSoftWrap: true},
			{Kind: InlineTextHardBreak, Style: firstStyle},
			{Kind: InlineTextContent, Text: "b", Style: secondStyle, AllowSoftWrap: true},
		}
		lines, err := BuildTextLines(items, 100, shaper)
		if err != nil {
			t.Fatal(err)
		}
		if len(lines) != 2 || lines[0].Width != 4 || lines[1].Width != 5 {
			t.Fatalf("hard-break spacing widths = %#v, want 4 and 5", lines)
		}
	})
}

func TestBuildTextLinesAppliesTextAlignLastToParagraphFinalLine(t *testing.T) {
	shaper := fixtureTextShaper{results: map[string]ShapedText{
		"last": {Clusters: []ShapedCluster{{Text: "last", Advance: 4}}, Ascent: 8, Descent: 2},
	}}
	tests := []struct {
		name       string
		alignLast  string
		wantOffset float64
	}{
		{name: "left", alignLast: "left", wantOffset: 0},
		{name: "right", alignLast: "right", wantOffset: 6},
		{name: "center", alignLast: "center", wantOffset: 3},
		{name: "start", alignLast: "start", wantOffset: 0},
		{name: "end", alignLast: "end", wantOffset: 6},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			style := TextStyle{FontSize: "10px", TextAlign: "right", TextAlignLast: tt.alignLast}
			lines, err := BuildTextLines([]InlineTextItem{{Kind: InlineTextContent, Text: "last", Style: style, AllowSoftWrap: true}}, 10, shaper)
			if err != nil {
				t.Fatal(err)
			}
			if len(lines) != 1 || lines[0].OffsetX != tt.wantOffset {
				t.Fatalf("final line = %#v, want offset %v", lines, tt.wantOffset)
			}
		})
	}
}

func TestBuildTextLinesJustifiesParagraphFinalLineWhenRequested(t *testing.T) {
	style := TextStyle{FontSize: "10px", TextAlign: "left", TextAlignLast: "justify"}
	shaper := fixtureTextShaper{results: map[string]ShapedText{
		"a b": {Clusters: []ShapedCluster{{Text: "a", Advance: 3}, {Text: " ", Advance: 1}, {Text: "b", Advance: 3}}, Ascent: 8, Descent: 2},
	}}
	lines, err := BuildTextLines([]InlineTextItem{{Kind: InlineTextContent, Text: "a b", Style: style, AllowSoftWrap: true}}, 10, shaper)
	if err != nil {
		t.Fatal(err)
	}
	if len(lines) != 1 || lines[0].Width != 10 || lines[0].OffsetX != 0 {
		t.Fatalf("text-align-last: justify line = %#v, want width 10 at start", lines)
	}
	if len(lines[0].Fragments) != 1 || len(lines[0].Fragments[0].SourceSpans) != 3 || lines[0].Fragments[0].SourceSpans[1].Width != 4 {
		t.Fatalf("justified final line spans = %#v, want expanded whitespace", lines[0].Fragments)
	}
}
func TestBuildTextLinesAppliesTextIndentToFirstLineOnly(t *testing.T) {
	style := TextStyle{FontSize: "10px", TextIndent: "2px"}
	shaper := fixtureTextShaper{results: map[string]ShapedText{
		"a b": {Clusters: []ShapedCluster{
			{Text: "a", Advance: 4}, {Text: " ", Advance: 2, BreakAfter: true}, {Text: "b", Advance: 4},
		}, Ascent: 8, Descent: 2},
	}}
	lines, err := BuildTextLines([]InlineTextItem{{Kind: InlineTextContent, Text: "a b", Style: style, AllowSoftWrap: true}}, 10, shaper)
	if err != nil {
		t.Fatal(err)
	}
	if len(lines) != 2 || lines[0].Width != 6 || lines[0].OffsetX != 2 || lines[1].Width != 4 || lines[1].OffsetX != 0 {
		t.Fatalf("text-indent lines = %#v, want first-line indent 2px only", lines)
	}
	if lines[0].Fragments[0].SourceSpans[0].X != 2 || lines[1].Fragments[0].SourceSpans[0].X != 0 {
		t.Fatalf("text-indent source geometry = %#v", lines)
	}
}

func TestBuildTextLinesSupportsNegativeAndPercentageTextIndent(t *testing.T) {
	shaper := fixtureTextShaper{results: map[string]ShapedText{
		"ab": {Clusters: []ShapedCluster{{Text: "a", Advance: 5}, {Text: "b", Advance: 5}}, Ascent: 8, Descent: 2},
	}}
	for _, tc := range []struct {
		name, indent string
		wantX        float64
	}{
		{name: "negative length", indent: "-2px", wantX: -2},
		{name: "percentage", indent: "10%", wantX: 2},
		{name: "em length", indent: "2em", wantX: 20},
		{name: "negative em length", indent: "-0.5em", wantX: -5},
	} {
		t.Run(tc.name, func(t *testing.T) {
			lines, err := BuildTextLines([]InlineTextItem{{Kind: InlineTextContent, Text: "ab", Style: TextStyle{FontSize: "10px", TextIndent: tc.indent}, AllowSoftWrap: true}}, 20, shaper)
			if err != nil {
				t.Fatal(err)
			}
			if len(lines) != 1 || lines[0].Width != 10 || lines[0].OffsetX != tc.wantX {
				t.Fatalf("text-indent %q lines = %#v, want offset %v", tc.indent, lines, tc.wantX)
			}
		})
	}
}

func TestBuildTextLinesRestartsTextIndentAfterHardBreak(t *testing.T) {
	style := TextStyle{FontSize: "10px", TextIndent: "2px"}
	shaper := fixtureTextShaper{results: map[string]ShapedText{
		"a": {Clusters: []ShapedCluster{{Text: "a", Advance: 4}}, Ascent: 8, Descent: 2},
		"":  {Ascent: 8, Descent: 2},
	}}
	lines, err := BuildTextLines([]InlineTextItem{
		{Kind: InlineTextContent, Text: "a", Style: style, AllowSoftWrap: true},
		{Kind: InlineTextHardBreak, Style: style},
		{Kind: InlineTextContent, Text: "a", Style: style, AllowSoftWrap: true},
	}, 10, shaper)
	if err != nil {
		t.Fatal(err)
	}
	if len(lines) != 2 || lines[0].OffsetX != 2 || lines[1].OffsetX != 2 {
		t.Fatalf("hard-break paragraph indentation = %#v, want both paragraph first lines indented", lines)
	}
}

func TestBuildTextLinesRejectsUnsupportedTextIndent(t *testing.T) {
	for _, tc := range []struct {
		name     string
		fontSize string
		indent   string
	}{
		{name: "rem remains unsupported", fontSize: "10px", indent: "1rem"},
		{name: "em requires resolved pixel font size", fontSize: "1rem", indent: "1.5em"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := BuildTextLines([]InlineTextItem{{
				Kind: InlineTextContent, Text: "a",
				Style:         TextStyle{FontSize: tc.fontSize, TextIndent: tc.indent},
				AllowSoftWrap: true,
			}}, 10, fixtureTextShaper{results: map[string]ShapedText{
				"a": {Clusters: []ShapedCluster{{Text: "a", Advance: 4}}, Ascent: 8, Descent: 2},
			}})
			if err == nil {
				t.Fatalf("unsupported text-indent %q with font-size %q unexpectedly succeeded", tc.indent, tc.fontSize)
			}
		})
	}
}

func TestTextStyleFromComputedIncludesTextIndent(t *testing.T) {
	style := textStyleFromComputed(map[string]string{"text-indent": "1.5em"})
	if style.TextIndent != "1.5em" {
		t.Fatalf("computed text-indent = %q, want preserved CSS token", style.TextIndent)
	}
}

func TestTextStyleFromComputedIncludesTextAlignLast(t *testing.T) {
	style := textStyleFromComputed(map[string]string{"text-align": "justify", "text-align-last": "center"})
	if style.TextAlign != "justify" || style.TextAlignLast != "center" {
		t.Fatalf("computed text alignment = %#v, want justify/center", style)
	}
}
func TestBuildTextLinesJustifiesSoftWrappedLines(t *testing.T) {
	style := TextStyle{FontSize: "10px", TextAlign: "justify"}
	shaper := fixtureTextShaper{results: map[string]ShapedText{
		"a b c": {Clusters: []ShapedCluster{
			{Text: "a", Advance: 3},
			{Text: " ", Advance: 1, BreakAfter: true},
			{Text: "b", Advance: 3},
			{Text: " ", Advance: 1, BreakAfter: true},
			{Text: "c", Advance: 3},
		}, Ascent: 8, Descent: 2},
	}}
	lines, err := BuildTextLines([]InlineTextItem{{
		Kind: InlineTextContent, Text: "a b c", Style: style, AllowSoftWrap: true,
	}}, 10, shaper)
	if err != nil {
		t.Fatal(err)
	}
	if len(lines) != 2 {
		t.Fatalf("justified lines = %#v, want 2", lines)
	}
	if lines[0].Width != 10 {
		t.Fatalf("first justified line width = %v, want 10", lines[0].Width)
	}
	spans := lines[0].Fragments[0].SourceSpans
	if len(spans) != 4 || spans[1].Width != 3 || spans[2].X != 6 {
		t.Fatalf("justified spans = %#v, want expanded interior space and adjusted following x", spans)
	}
	if lines[1].Width != 3 || lines[1].Fragments[0].Text != "c" {
		t.Fatalf("last paragraph line = %#v, want unexpanded final line", lines[1])
	}
}

func TestBuildTextLinesJustifiesCJKWithoutWhitespace(t *testing.T) {
	style := TextStyle{FontSize: "10px", TextAlign: "justify"}
	text := "甲乙丙丁戊己"
	shaper := fixtureTextShaper{results: map[string]ShapedText{
		text: {Clusters: []ShapedCluster{
			{Text: "甲", Advance: 2},
			{Text: "乙", Advance: 2},
			{Text: "丙", Advance: 2},
			{Text: "丁", Advance: 2, BreakAfter: true},
			{Text: "戊", Advance: 2},
			{Text: "己", Advance: 2},
		}, Ascent: 8, Descent: 2},
	}}
	lines, err := BuildTextLines([]InlineTextItem{{
		Kind: InlineTextContent, Text: text, Style: style, AllowSoftWrap: true,
	}}, 10, shaper)
	if err != nil {
		t.Fatal(err)
	}
	if len(lines) != 2 {
		t.Fatalf("CJK justified lines = %#v, want 2", lines)
	}
	if math.Abs(lines[0].Width-10) > 1e-9 {
		t.Fatalf("first CJK justified line width = %v, want 10", lines[0].Width)
	}
	spans := lines[0].Fragments[0].SourceSpans
	if len(spans) != 4 || math.Abs(spans[0].Width-8.0/3.0) > 1e-9 ||
		math.Abs(spans[1].Width-8.0/3.0) > 1e-9 ||
		math.Abs(spans[2].Width-8.0/3.0) > 1e-9 ||
		math.Abs(spans[3].X-8) > 1e-9 {
		t.Fatalf("CJK justification spans = %#v, want evenly expanded inter-character advances", spans)
	}
	if lines[1].Width != 4 || lines[1].Fragments[0].Text != "戊己" {
		t.Fatalf("final CJK line = %#v, want unexpanded final line", lines[1])
	}
}
func TestBuildTextLinesWrapsAtProviderBreakOpportunity(t *testing.T) {
	style := TextStyle{FontSize: "10px", LineHeight: "12px"}
	shaper := fixtureTextShaper{results: map[string]ShapedText{
		"one two": {
			Clusters: []ShapedCluster{
				{Text: "one", Advance: 18, BreakAfter: false},
				{Text: " ", Advance: 4, BreakAfter: true},
				{Text: "two", Advance: 18, BreakAfter: false},
			},
			Ascent: 8, Descent: 2,
		},
	}}
	lines, err := BuildTextLines([]InlineTextItem{{
		Kind: InlineTextContent, Text: "one two", Style: style, AllowSoftWrap: true,
	}}, 22, shaper)
	if err != nil {
		t.Fatal(err)
	}
	if len(lines) != 2 {
		t.Fatalf("got %d lines, want 2: %#v", len(lines), lines)
	}
	if lines[0].Width != 22 || lines[0].Height != 12 || lines[0].Fragments[0].Text != "one " {
		t.Fatalf("first line = %#v", lines[0])
	}
	if lines[1].Y != 12 || lines[1].Fragments[0].Text != "two" {
		t.Fatalf("second line = %#v", lines[1])
	}
}

func TestBuildTextLinesNoWrapAllowsOverflow(t *testing.T) {
	style := TextStyle{FontSize: "10px", LineHeight: "12px"}
	shaper := fixtureTextShaper{results: map[string]ShapedText{
		"a b": {Clusters: []ShapedCluster{
			{Text: "a", Advance: 8, BreakAfter: false},
			{Text: " ", Advance: 4, BreakAfter: true},
			{Text: "b", Advance: 8},
		}, Ascent: 8, Descent: 2},
	}}
	lines, err := BuildTextLines([]InlineTextItem{{
		Kind: InlineTextContent, Text: "a b", Style: style, AllowSoftWrap: false,
	}}, 10, shaper)
	if err != nil {
		t.Fatal(err)
	}
	if len(lines) != 1 || lines[0].Width != 20 {
		t.Fatalf("nowrap lines = %#v, want one 20px line", lines)
	}
}

func TestBuildTextLinesHardBreakProducesEmptyAndTrailingLines(t *testing.T) {
	style := TextStyle{FontSize: "10px", LineHeight: "12px"}
	items := []InlineTextItem{
		{Kind: InlineTextHardBreak, Style: style},
		{Kind: InlineTextContent, Text: "x", Style: style, AllowSoftWrap: true},
		{Kind: InlineTextHardBreak, Style: style},
		{Kind: InlineTextHardBreak, Style: style},
	}
	shaper := fixtureTextShaper{results: map[string]ShapedText{
		"":  {Ascent: 8, Descent: 2},
		"x": {Clusters: []ShapedCluster{{Text: "x", Advance: 5}}, Ascent: 8, Descent: 2},
	}}
	lines, err := BuildTextLines(items, 100, shaper)
	if err != nil {
		t.Fatal(err)
	}
	if len(lines) != 4 || len(lines[0].Fragments) != 0 || lines[1].Fragments[0].Text != "x" ||
		len(lines[2].Fragments) != 0 || len(lines[3].Fragments) != 0 {

		t.Fatalf("hard-break lines = %#v", lines)
	}
	for i, line := range lines {
		if line.Height != 12 {
			t.Errorf("line %d height = %v, want 12", i, line.Height)
		}
	}
}

func TestBuildTextLinesWrapsBeforeNoWrapSegmentAtPreviousOpportunity(t *testing.T) {
	style := TextStyle{FontSize: "10px", LineHeight: "12px"}
	shaper := fixtureTextShaper{results: map[string]ShapedText{
		"a ": {Clusters: []ShapedCluster{
			{Text: "a", Advance: 4},
			{Text: " ", Advance: 2, BreakAfter: true},
		}, Ascent: 8, Descent: 2},
		"bb": {Clusters: []ShapedCluster{{Text: "bb", Advance: 8, BreakAfter: true}}, Ascent: 8, Descent: 2},
	}}
	items := []InlineTextItem{
		{Kind: InlineTextContent, Text: "a ", Style: style, AllowSoftWrap: true},
		{Kind: InlineTextContent, Text: "bb", Style: style, AllowSoftWrap: false},
	}
	lines, err := BuildTextLines(items, 10, shaper)
	if err != nil {
		t.Fatal(err)
	}
	if len(lines) != 2 || lines[0].Fragments[0].Text != "a " || lines[1].Fragments[0].Text != "bb" {
		t.Fatalf("lines = %#v, want break before nowrap segment", lines)
	}
}

func TestBuildTextLinesMergesAdjacentSameStyleFragments(t *testing.T) {
	style := TextStyle{FontSize: "10px", LineHeight: "12px"}
	shaper := fixtureTextShaper{results: map[string]ShapedText{
		"a": {Clusters: []ShapedCluster{{Text: "a", Advance: 3}}, Ascent: 8, Descent: 2},
		"b": {Clusters: []ShapedCluster{{Text: "b", Advance: 4}}, Ascent: 8, Descent: 2},
	}}
	items := []InlineTextItem{
		{Kind: InlineTextContent, Text: "a", Style: style, AllowSoftWrap: true},
		{Kind: InlineTextContent, Text: "b", Style: style, AllowSoftWrap: true},
	}
	lines, err := BuildTextLines(items, 100, shaper)
	if err != nil {
		t.Fatal(err)
	}
	if len(lines) != 1 {
		t.Fatalf("line count = %d, want 1: %#v", len(lines), lines)
	}
	if len(lines[0].Fragments) != 1 {
		t.Fatalf("fragment count = %d, want merged fragment: %#v", len(lines[0].Fragments), lines[0].Fragments)
	}
	fragment := lines[0].Fragments[0]
	if fragment.Text != "ab" || fragment.Style != style || fragment.X != 0 || fragment.Width != 7 ||
		fragment.Ascent != 8 || fragment.Descent != 2 {
		t.Fatalf("merged fragment geometry/content = %#v", fragment)
	}
	if len(fragment.SourceSpans) != 2 {
		t.Fatalf("merged source spans = %#v, want two source spans", fragment.SourceSpans)
	}
	want := []TextSourceSpan{
		{Text: "a", InlineItemIndex: 0, StartByte: 0, EndByte: 1, X: 0, Width: 3},
		{Text: "b", InlineItemIndex: 1, StartByte: 0, EndByte: 1, X: 3, Width: 4},
	}
	for i := range want {
		got := fragment.SourceSpans[i]
		if got.Text != want[i].Text || got.InlineItemIndex != want[i].InlineItemIndex ||
			got.StartByte != want[i].StartByte || got.EndByte != want[i].EndByte ||
			got.X != want[i].X || got.Width != want[i].Width {
			t.Errorf("source span %d = %#v, want %#v", i, got, want[i])
		}
	}
}

func TestBuildTextLinesRejectsBadWidthAndShaper(t *testing.T) {
	if _, err := BuildTextLines(nil, 0, fixtureTextShaper{}); err == nil {
		t.Fatal("zero width should fail")
	}
	if _, err := BuildTextLines(nil, 10, nil); err == nil {
		t.Fatal("nil shaper should fail")
	}
}

func TestBuildTextLinesPropagatesShaperErrors(t *testing.T) {
	wantErr := errors.New("font unavailable")
	_, err := BuildTextLines([]InlineTextItem{{
		Kind: InlineTextContent, Text: "x", AllowSoftWrap: true,
	}}, 10, fixtureTextShaper{err: wantErr})
	if !errors.Is(err, wantErr) {
		t.Fatalf("error = %v, want wrapped %v", err, wantErr)
	}
}

func TestBuildTextLinesShapesAdjacentInlineItemsAsIndependentRuns(t *testing.T) {
	style := TextStyle{FontSize: "10px", LineHeight: "12px"}
	var calls []string
	shaper := fixtureTextShaper{
		calls: &calls,
		results: map[string]ShapedText{
			"A": {Clusters: []ShapedCluster{{Text: "A", Advance: 6}}, Ascent: 8, Descent: 2},
			"V": {Clusters: []ShapedCluster{{Text: "V", Advance: 7}}, Ascent: 8, Descent: 2},
		},
	}
	items := []InlineTextItem{
		{Kind: InlineTextContent, Text: "A", Style: style, AllowSoftWrap: true},
		{Kind: InlineTextContent, Text: "V", Style: style, AllowSoftWrap: true},
	}
	lines, err := BuildTextLines(items, 100, shaper)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(calls, []string{"A", "V"}) {
		t.Fatalf("ShapeText calls = %#v, want independent runs [A V]", calls)
	}
	if len(lines) != 1 || len(lines[0].Fragments) != 1 || lines[0].Fragments[0].Text != "AV" {
		t.Fatalf("adjacent shaped runs should still merge into one visual fragment: %#v", lines)
	}
	if lines[0].Fragments[0].Width != 13 {
		t.Fatalf("merged fragment width = %v, want 13", lines[0].Fragments[0].Width)
	}
}

func TestBuildTextLinesKeepsNonContiguousLigatureSourceSpanTogether(t *testing.T) {
	style := TextStyle{FontSize: "10px", LineHeight: "12px"}
	shaper := fixtureTextShaper{results: map[string]ShapedText{
		"A\uFE0FB C": {
			Clusters: []ShapedCluster{
				{Text: "A", Advance: 10, HasGlyph: true, BreakAfter: false},
				{Text: "\uFE0F", HasGlyph: false, LigatureSpanContinuation: true, BreakAfter: false},
				{Text: "B", HasGlyph: false, LigatureSpanContinuation: true, BreakAfter: true},
				{Text: " C", Advance: 10, HasGlyph: true, BreakAfter: false},
			},
			Ascent: 8, Descent: 2,
		},
	}}
	for _, maxWidth := range []float64{10, 5} {
		lines, err := BuildTextLines([]InlineTextItem{{
			Kind: InlineTextContent, Text: "A\uFE0FB C", Style: style, AllowSoftWrap: true,
		}}, maxWidth, shaper)
		if err != nil {
			t.Fatalf("BuildTextLines(maxWidth=%v): %v", maxWidth, err)
		}
		if len(lines) != 2 {
			t.Fatalf("maxWidth=%v produced %d lines, want 2: %#v", maxWidth, len(lines), lines)
		}
		if len(lines[0].Fragments) != 1 || lines[0].Fragments[0].Text != "A\uFE0FB" || lines[0].Width != 10 {
			t.Fatalf("maxWidth=%v split or changed the non-contiguous ligature source span: first line %#v", maxWidth, lines[0])
		}
		if len(lines[1].Fragments) != 1 || lines[1].Fragments[0].Text != " C" || lines[1].Width != 10 {
			t.Fatalf("maxWidth=%v trailing line = %#v, want the following source text", maxWidth, lines[1])
		}
	}
}

func TestBuildTextLinesMapsSourceByteSpansAcrossLigatureAndMergedItems(t *testing.T) {
	style := TextStyle{FontSize: "10px", LineHeight: "12px"}
	items := []InlineTextItem{
		{Kind: InlineTextContent, Text: "A\uFE0FB", Style: style, AllowSoftWrap: true},
		{Kind: InlineTextContent, Text: "C", Style: style, AllowSoftWrap: true},
	}
	shaper := fixtureTextShaper{results: map[string]ShapedText{
		"A\uFE0FB": {
			Clusters: []ShapedCluster{
				{Text: "A", Advance: 10, HasGlyph: true},
				{Text: "\uFE0F", HasGlyph: false, LigatureSpanContinuation: true},
				{Text: "B", HasGlyph: false, LigatureSpanContinuation: true},
			},
			Ascent: 8, Descent: 2,
		},
		"C": {Clusters: []ShapedCluster{{Text: "C", Advance: 5, HasGlyph: true}}, Ascent: 8, Descent: 2},
	}}
	lines, err := BuildTextLines(items, 100, shaper)
	if err != nil {
		t.Fatal(err)
	}
	if len(lines) != 1 || len(lines[0].Fragments) != 1 {
		t.Fatalf("lines = %#v, want one merged fragment", lines)
	}
	fragment := lines[0].Fragments[0]
	if fragment.Text != "A\uFE0FBC" || fragment.Width != 15 {
		t.Fatalf("fragment = %#v, want source text and 15px advance", fragment)
	}
	want := []TextSourceSpan{
		{Text: "A", Direction: "ltr", InlineItemIndex: 0, StartByte: 0, EndByte: 1, X: 0, Width: 10, HasGlyph: true},
		{Text: "\uFE0F", Direction: "ltr", InlineItemIndex: 0, StartByte: 1, EndByte: 4, X: 10, Width: 0, LigatureSpanContinuation: true},
		{Text: "B", Direction: "ltr", InlineItemIndex: 0, StartByte: 4, EndByte: 5, X: 10, Width: 0, LigatureSpanContinuation: true},
		{Text: "C", Direction: "ltr", InlineItemIndex: 1, StartByte: 0, EndByte: 1, X: 10, Width: 5, HasGlyph: true},
	}
	if !reflect.DeepEqual(fragment.SourceSpans, want) {
		t.Fatalf("source spans = %#v, want %#v", fragment.SourceSpans, want)
	}
}

func TestBuildTextLinesMapsCollapsedWhitespaceBackToDOMSourceNodes(t *testing.T) {
	style := textStyle("normal", "black")
	items := FormatTextRuns([]TextRun{
		{Text: "A \t", Style: style, SourceNodeID: 11},
		{Text: "\nB", Style: style, SourceNodeID: 22},
	})
	shaper := fixtureTextShaper{results: map[string]ShapedText{
		"A B": {
			Clusters: []ShapedCluster{
				{Text: "A", Advance: 5},
				{Text: " ", Advance: 2},
				{Text: "B", Advance: 5},
			},
			Ascent: 8, Descent: 2,
		},
	}}
	lines, err := BuildTextLines(items, 100, shaper)
	if err != nil {
		t.Fatal(err)
	}
	if len(lines) != 1 || len(lines[0].Fragments) != 1 {
		t.Fatalf("lines = %#v, want one line and fragment", lines)
	}
	spans := lines[0].Fragments[0].SourceSpans
	if len(spans) != 3 {
		t.Fatalf("source spans = %#v, want three shaped clusters", spans)
	}
	if spans[0].SourceRanges[0].SourceNodeID != 11 ||
		spans[0].SourceRanges[0].SourceStartByte != 0 ||
		spans[0].SourceRanges[0].SourceEndByte != 1 {
		t.Fatalf("A source mapping = %#v", spans[0].SourceRanges)
	}
	wantSpaceSources := []InlineTextSourceRange{
		{SourceNodeID: 11, SourceStartByte: 1, SourceEndByte: 2, TextStartByte: 1, TextEndByte: 2},
		{SourceNodeID: 11, SourceStartByte: 2, SourceEndByte: 3, TextStartByte: 1, TextEndByte: 2},
		{SourceNodeID: 22, SourceStartByte: 0, SourceEndByte: 1, TextStartByte: 1, TextEndByte: 2},
	}
	if !reflect.DeepEqual(spans[1].SourceRanges, wantSpaceSources) {
		t.Fatalf("collapsed space sources = %#v, want %#v", spans[1].SourceRanges, wantSpaceSources)
	}
	if spans[2].SourceRanges[0].SourceNodeID != 22 ||
		spans[2].SourceRanges[0].SourceStartByte != 1 ||
		spans[2].SourceRanges[0].SourceEndByte != 2 {
		t.Fatalf("B source mapping = %#v", spans[2].SourceRanges)
	}
}

func TestBuildTextLinesKeepsGlyphOffsetsSeparateFromPenGeometry(t *testing.T) {
	style := TextStyle{FontSize: "10px", LineHeight: "12px"}
	shaper := fixtureTextShaper{results: map[string]ShapedText{
		"ab": {
			Clusters: []ShapedCluster{
				{Text: "a", Advance: 6, XOffset: -1.25, YOffset: 2.5, YAdvance: 0.5},
				{Text: "b", Advance: 4, XOffset: 0.75, YOffset: -1.5, YAdvance: -0.25},
			},
			Ascent: 8, Descent: 2,
		},
	}}
	lines, err := BuildTextLines([]InlineTextItem{{
		Kind: InlineTextContent, Text: "ab", Style: style, AllowSoftWrap: true,
	}}, 100, shaper)
	if err != nil {
		t.Fatal(err)
	}
	if len(lines) != 1 || len(lines[0].Fragments) != 1 {
		t.Fatalf("lines = %#v, want one line and fragment", lines)
	}
	spans := lines[0].Fragments[0].SourceSpans
	if len(spans) != 2 {
		t.Fatalf("source spans = %#v, want two clusters", spans)
	}
	if spans[0].X != 0 || spans[0].Width != 6 ||
		spans[0].GlyphXOffset != -1.25 || spans[0].GlyphYOffset != 2.5 ||
		spans[0].VerticalAdvance != 0.5 {
		t.Fatalf("first source geometry = %#v", spans[0])
	}
	if spans[1].X != 6 || spans[1].Width != 4 ||
		spans[1].GlyphXOffset != 0.75 || spans[1].GlyphYOffset != -1.5 ||
		spans[1].VerticalAdvance != -0.25 {
		t.Fatalf("second source geometry = %#v", spans[1])
	}
	if lines[0].Width != 10 {
		t.Fatalf("line width = %v, want 10px pen advance independent of glyph offsets", lines[0].Width)
	}
}

func TestBuildTextLinesAppliesPhysicalAndLogicalTextAlignment(t *testing.T) {
	shaped := ShapedText{
		Clusters: []ShapedCluster{
			{Text: "a", Advance: 5},
			{Text: "b", Advance: 5},
		},
		Ascent: 8, Descent: 2,
	}
	for _, tc := range []struct {
		name      string
		align     string
		direction string
		want      float64
	}{
		{name: "default start", want: 0},
		{name: "left", align: "left", want: 0},
		{name: "center", align: "center", want: 5},
		{name: "right", align: "right", want: 10},
		{name: "end ltr", align: "end", want: 10},
		{name: "start rtl", align: "start", direction: "rtl", want: 10},
		{name: "end rtl", align: "end", direction: "rtl", want: 0},
		{name: "physical right rtl", align: "right", direction: "rtl", want: 10},
	} {
		t.Run(tc.name, func(t *testing.T) {
			style := TextStyle{FontSize: "10px", LineHeight: "12px", TextAlign: tc.align, Direction: tc.direction}
			lines, err := BuildTextLines([]InlineTextItem{{
				Kind: InlineTextContent, Text: "ab", Style: style, AllowSoftWrap: true,
			}}, 20, fixtureTextShaper{results: map[string]ShapedText{"ab": shaped}})
			if err != nil {
				t.Fatal(err)
			}
			if len(lines) != 1 || lines[0].Width != 10 || lines[0].OffsetX != tc.want {
				t.Fatalf("line = %#v, want content width 10 and offset %v", lines, tc.want)
			}
			fragment := lines[0].Fragments[0]
			if fragment.X != tc.want || fragment.SourceSpans[0].X != tc.want || fragment.SourceSpans[1].X != tc.want+5 {
				t.Fatalf("aligned fragment/source spans = %#v, want x positions %v and %v", fragment, tc.want, tc.want+5)
			}
		})
	}
}

func TestBuildTextLinesAlignmentAppliesToWrappedFinalLine(t *testing.T) {
	style := TextStyle{FontSize: "10px", LineHeight: "12px", TextAlign: "center"}
	shaper := fixtureTextShaper{results: map[string]ShapedText{
		"a b": {
			Clusters: []ShapedCluster{
				{Text: "a", Advance: 4},
				{Text: " ", Advance: 2, BreakAfter: true},
				{Text: "b", Advance: 4},
			},
			Ascent: 8, Descent: 2,
		},
	}}
	lines, err := BuildTextLines([]InlineTextItem{{
		Kind: InlineTextContent, Text: "a b", Style: style, AllowSoftWrap: true,
	}}, 8, shaper)
	if err != nil {
		t.Fatal(err)
	}
	if len(lines) != 2 {
		t.Fatalf("lines = %#v, want wrapped pair", lines)
	}
	if lines[0].Width != 6 || lines[0].OffsetX != 1 || lines[0].Fragments[0].X != 1 ||
		lines[1].Width != 4 || lines[1].OffsetX != 2 || lines[1].Fragments[0].X != 2 ||
		lines[1].Fragments[0].SourceSpans[0].X != 2 {
		t.Fatalf("wrapped aligned lines = %#v, want offsets 1 and 2 without changing intrinsic widths", lines)
	}
}

func TestBuildTextLinesEmptyHardBreakUsesZeroAlignmentOffset(t *testing.T) {
	style := TextStyle{FontSize: "10px", LineHeight: "12px", TextAlign: "right", Direction: "rtl"}
	lines, err := BuildTextLines([]InlineTextItem{{
		Kind: InlineTextHardBreak, Style: style,
	}}, 20, fixtureTextShaper{results: map[string]ShapedText{"": {Ascent: 8, Descent: 2}}})
	if err != nil {
		t.Fatal(err)
	}
	if len(lines) != 2 || lines[0].OffsetX != 0 || lines[1].OffsetX != 0 {
		t.Fatalf("empty hard-break lines = %#v, want deterministic zero offsets", lines)
	}
}

func TestTextStyleFromComputedPreservesDirection(t *testing.T) {
	style := textStyleFromComputed(map[string]string{
		"text-align": "start",
		"direction":  "rtl",
	})
	if style.TextAlign != "start" || style.Direction != "rtl" {
		t.Fatalf("computed text style = %#v, want text-align:start and direction:rtl", style)
	}
}

func TestBuildTextLinesReordersMixedBidiClustersAndKeepsSourceOffsets(t *testing.T) {
	style := TextStyle{FontSize: "10px", LineHeight: "12px", Direction: "ltr", TextAlign: "left"}
	text := "Aب12שC"
	clusters := []ShapedCluster{
		{Text: "A", Advance: 4},
		{Text: "ب", Advance: 4},
		{Text: "1", Advance: 4},
		{Text: "2", Advance: 4},
		{Text: "ש", Advance: 4},
		{Text: "C", Advance: 4},
	}
	lines, err := BuildTextLines([]InlineTextItem{{
		Kind: InlineTextContent, Text: text, Style: style, AllowSoftWrap: true,
		SourceRanges: []InlineTextSourceRange{{
			SourceNodeID: 42, SourceStartByte: 100, SourceEndByte: 100 + len(text),
			TextStartByte: 0, TextEndByte: len(text),
		}},
	}}, 100, fixtureTextShaper{results: map[string]ShapedText{text: {Clusters: clusters, Ascent: 8, Descent: 2}}})
	if err != nil {
		t.Fatal(err)
	}
	if len(lines) != 1 {
		t.Fatalf("lines = %#v, want one line", lines)
	}
	var gotText string
	var gotStarts []int
	var gotDirections []string
	for _, fragment := range lines[0].Fragments {
		gotText += fragment.Text
		for _, span := range fragment.SourceSpans {
			gotStarts = append(gotStarts, span.StartByte)
			gotDirections = append(gotDirections, span.Direction)
		}
	}
	wantStarts := []int{0, 5, 3, 4, 1, 7}
	if !reflect.DeepEqual(gotStarts, wantStarts) {
		t.Fatalf("visual source order = %v, want %v (visual text %q)", gotStarts, wantStarts, gotText)
	}
	wantDirections := []string{"ltr", "rtl", "ltr", "ltr", "rtl", "ltr"}
	if !reflect.DeepEqual(gotDirections, wantDirections) {
		t.Fatalf("visual cluster directions = %v, want %v", gotDirections, wantDirections)
	}
	if gotText != "Aש12بC" || lines[0].Width != 24 {
		t.Fatalf("visual line = %q width %v, want Aש12بC and width 24", gotText, lines[0].Width)
	}
	var gotSourceStarts []int
	for _, fragment := range lines[0].Fragments {
		for _, span := range fragment.SourceSpans {
			if len(span.SourceRanges) != 1 {
				t.Fatalf("cluster %q has source ranges %#v, want exactly one", span.Text, span.SourceRanges)
			}
			gotSourceStarts = append(gotSourceStarts, span.SourceRanges[0].SourceStartByte)
		}
	}
	wantSourceStarts := []int{100, 105, 103, 104, 101, 107}
	if !reflect.DeepEqual(gotSourceStarts, wantSourceStarts) {
		t.Fatalf("visual DOM source order = %v, want %v", gotSourceStarts, wantSourceStarts)
	}
}

func TestBuildTextLinesReordersRTLParagraphWithoutReversingClusterText(t *testing.T) {
	style := TextStyle{FontSize: "10px", LineHeight: "12px", Direction: "rtl", TextAlign: "left"}
	text := "بAت"
	clusters := []ShapedCluster{
		{Text: "ب", Advance: 4},
		{Text: "A", Advance: 4},
		{Text: "ت", Advance: 4},
	}
	lines, err := BuildTextLines([]InlineTextItem{{
		Kind: InlineTextContent, Text: text, Style: style, AllowSoftWrap: true,
	}}, 100, fixtureTextShaper{results: map[string]ShapedText{text: {Clusters: clusters, Ascent: 8, Descent: 2}}})
	if err != nil {
		t.Fatal(err)
	}
	if len(lines) != 1 {
		t.Fatalf("lines = %#v, want one line", lines)
	}
	var gotText string
	var gotStarts []int
	for _, fragment := range lines[0].Fragments {
		gotText += fragment.Text
		for _, span := range fragment.SourceSpans {
			gotStarts = append(gotStarts, span.StartByte)
		}
	}
	if gotText != "تAب" || !reflect.DeepEqual(gotStarts, []int{3, 2, 0}) {
		t.Fatalf("RTL visual order = %q, source starts %v; want تAب and [3 2 0]", gotText, gotStarts)
	}
	if lines[0].Width != 12 || lines[0].OffsetX != 0 {
		t.Fatalf("RTL line geometry = %#v, want width 12 and physical-left offset 0", lines[0])
	}
}

func TestBuildTextLinesResolvesDigitRunDirectionInsideRTLParagraph(t *testing.T) {
	style := TextStyle{FontSize: "10px", LineHeight: "12px", Direction: "rtl", TextAlign: "left"}
	text := "12"
	clusters := []ShapedCluster{{Text: "1", Advance: 4}, {Text: "2", Advance: 4}}
	lines, err := BuildTextLines([]InlineTextItem{{
		Kind: InlineTextContent, Text: text, Style: style, AllowSoftWrap: true,
	}}, 100, fixtureTextShaper{results: map[string]ShapedText{text: {Clusters: clusters, Ascent: 8, Descent: 2}}})
	if err != nil {
		t.Fatal(err)
	}
	if len(lines) != 1 {
		t.Fatalf("lines = %#v, want one line", lines)
	}
	var spans []TextSourceSpan
	for _, fragment := range lines[0].Fragments {
		spans = append(spans, fragment.SourceSpans...)
	}
	if len(spans) != 2 {
		t.Fatalf("digit source spans = %#v, want two", spans)
	}
	for _, span := range spans {
		if span.Direction != "ltr" {
			t.Errorf("digit cluster %q direction = %q, want resolved LTR run direction", span.Text, span.Direction)
		}
	}
	hit, ok := lines[0].HitTest(spans[0].X + spans[0].Width*0.75)
	if !ok || hit.ByteOffset != spans[0].EndByte {
		t.Fatalf("hit within resolved LTR digit run = %#v, %v; want trailing byte %d", hit, ok, spans[0].EndByte)
	}
}

func TestBuildTextLinesKeepsCombiningClusterAtomicDuringBidiReordering(t *testing.T) {
	style := TextStyle{FontSize: "10px", LineHeight: "12px", Direction: "ltr", TextAlign: "left"}
	text := "Aب\u0651C"
	clusters := []ShapedCluster{
		{Text: "A", Advance: 4},
		{Text: "ب\u0651", Advance: 4},
		{Text: "C", Advance: 4},
	}
	lines, err := BuildTextLines([]InlineTextItem{{
		Kind: InlineTextContent, Text: text, Style: style, AllowSoftWrap: true,
	}}, 100, fixtureTextShaper{results: map[string]ShapedText{text: {Clusters: clusters, Ascent: 8, Descent: 2}}})
	if err != nil {
		t.Fatal(err)
	}
	if len(lines) != 1 || len(lines[0].Fragments) != 1 || lines[0].Fragments[0].Text != text {
		t.Fatalf("bidi combining line = %#v, want one fragment retaining logical display text", lines)
	}
	if len(lines[0].Fragments[0].SourceSpans) != 3 {
		t.Fatalf("combining source spans = %#v, want three atomic clusters", lines[0].Fragments[0].SourceSpans)
	}
	span := lines[0].Fragments[0].SourceSpans[1]
	if span.StartByte != 1 || span.EndByte != 5 || span.Text != "ب\u0651" {
		t.Fatalf("combining cluster source span = %#v, want original byte range [1,5)", span)
	}
}

func TestTextLineHitTestMapsVisualLTRAndRTLClusterEdgesToLogicalOffsets(t *testing.T) {
	line := TextLine{Fragments: []TextFragment{
		{Style: TextStyle{Direction: "ltr"}, SourceSpans: []TextSourceSpan{
			{Text: "A", InlineItemIndex: 2, StartByte: 4, EndByte: 5, X: 0, Width: 10,
				SourceRanges: []InlineTextSourceRange{{SourceNodeID: 11, SourceStartByte: 20, SourceEndByte: 21, TextStartByte: 4, TextEndByte: 5}}},
		}},
		{Style: TextStyle{Direction: "rtl"}, SourceSpans: []TextSourceSpan{
			{Text: "ب", InlineItemIndex: 3, StartByte: 0, EndByte: 2, X: 10, Width: 10,
				SourceRanges: []InlineTextSourceRange{{SourceNodeID: 12, SourceStartByte: 30, SourceEndByte: 32, TextStartByte: 0, TextEndByte: 2}}},
		}},
	}}
	cases := []struct {
		name       string
		x          float64
		item       int
		byteOffset int
		sourceNode int
		sourceByte int
		trailing   bool
	}{
		{name: "ltr leading", x: 2, item: 2, byteOffset: 4, sourceNode: 11, sourceByte: 20},
		{name: "ltr trailing", x: 8, item: 2, byteOffset: 5, sourceNode: 11, sourceByte: 21, trailing: true},
		{name: "rtl visual left is logical trailing", x: 11, item: 3, byteOffset: 2, sourceNode: 12, sourceByte: 32, trailing: true},
		{name: "rtl visual right is logical leading", x: 18, item: 3, byteOffset: 0, sourceNode: 12, sourceByte: 30},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			hit, ok := line.HitTest(tc.x)
			if !ok {
				t.Fatal("HitTest returned no hit")
			}
			if hit.InlineItemIndex != tc.item || hit.ByteOffset != tc.byteOffset ||
				hit.SourceNodeID != tc.sourceNode || hit.SourceByteOffset != tc.sourceByte ||
				hit.Trailing != tc.trailing {
				t.Fatalf("HitTest(%v) = %#v, want item=%d byte=%d source=%d:%d trailing=%v",
					tc.x, hit, tc.item, tc.byteOffset, tc.sourceNode, tc.sourceByte, tc.trailing)
			}
		})
	}
}

func TestTextLineHitTestUsesVisualOrderAndClampsOutsideLine(t *testing.T) {
	line := TextLine{Fragments: []TextFragment{
		{Style: TextStyle{Direction: "ltr"}, SourceSpans: []TextSourceSpan{
			{Text: "A", InlineItemIndex: 0, StartByte: 0, EndByte: 1, X: 0, Width: 5},
			{Text: "ب", InlineItemIndex: 0, StartByte: 1, EndByte: 3, X: 5, Width: 5},
			{Text: "B", InlineItemIndex: 0, StartByte: 3, EndByte: 4, X: 10, Width: 5},
		}},
	}}
	for _, tc := range []struct {
		name string
		x    float64
		want int
	}{
		{name: "before first", x: -100, want: 0},
		{name: "inside visual RTL", x: 6, want: 3},
		{name: "after last", x: 100, want: 4},
	} {
		t.Run(tc.name, func(t *testing.T) {
			hit, ok := line.HitTest(tc.x)
			if !ok || hit.ByteOffset != tc.want {
				t.Fatalf("HitTest(%v) = %#v, %v; want byte %d", tc.x, hit, ok, tc.want)
			}
		})
	}
}

func TestTextLineHitTestHandlesZeroAdvanceAndCollapsedSourceRanges(t *testing.T) {
	line := TextLine{Fragments: []TextFragment{{
		Style: TextStyle{Direction: "ltr"},
		SourceSpans: []TextSourceSpan{
			{Text: " ", InlineItemIndex: 1, StartByte: 0, EndByte: 1, X: 0, Width: 0,
				SourceRanges: []InlineTextSourceRange{
					{SourceNodeID: 21, SourceStartByte: 4, SourceEndByte: 5, TextStartByte: 0, TextEndByte: 1},
					{SourceNodeID: 22, SourceStartByte: 9, SourceEndByte: 10, TextStartByte: 0, TextEndByte: 1},
				}},
		},
	}}}
	leading, ok := line.HitTest(-1)
	if !ok || leading.ByteOffset != 0 || leading.SourceNodeID != 21 || leading.SourceByteOffset != 4 || len(leading.SourceRanges) != 2 {
		t.Fatalf("zero-advance leading hit = %#v, %v", leading, ok)
	}
	trailing, ok := line.HitTest(1)
	if !ok || trailing.ByteOffset != 1 || trailing.SourceNodeID != 22 || trailing.SourceByteOffset != 10 {
		t.Fatalf("zero-advance trailing hit = %#v, %v", trailing, ok)
	}
}

func TestTextLineHitTestReturnsFalseForEmptyLine(t *testing.T) {
	if hit, ok := (TextLine{}).HitTest(10); ok {
		t.Fatalf("empty line hit = %#v, want no hit", hit)
	}
}

func TestTextLineCaretXMapsLogicalBoundariesToVisualCoordinates(t *testing.T) {
	line := TextLine{Fragments: []TextFragment{
		{Style: TextStyle{Direction: "ltr"}, SourceSpans: []TextSourceSpan{
			{Text: "A", Direction: "ltr", InlineItemIndex: 1, StartByte: 0, EndByte: 1, X: 12, Width: 5},
		}},
		{Style: TextStyle{Direction: "rtl"}, SourceSpans: []TextSourceSpan{
			{Text: "ب", Direction: "rtl", InlineItemIndex: 2, StartByte: 0, EndByte: 2, X: 17, Width: 7},
		}},
	}}
	cases := []struct {
		name         string
		item, offset int
		trailing     bool
		want         float64
	}{
		{name: "ltr logical start", item: 1, offset: 0, want: 12},
		{name: "ltr logical end", item: 1, offset: 1, trailing: true, want: 17},
		{name: "rtl logical start is visual right", item: 2, offset: 0, want: 24},
		{name: "rtl logical end is visual left", item: 2, offset: 2, trailing: true, want: 17},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := line.CaretX(tc.item, tc.offset, tc.trailing)
			if !ok || got != tc.want {
				t.Fatalf("CaretX(%d, %d, %v) = %v, %v; want %v, true", tc.item, tc.offset, tc.trailing, got, ok, tc.want)
			}
		})
	}
}

func TestTextLineCaretXUsesVisualBidiPositionsAndAffinityAtBoundaries(t *testing.T) {
	line := TextLine{Fragments: []TextFragment{
		{SourceSpans: []TextSourceSpan{
			{Text: "A", Direction: "ltr", InlineItemIndex: 0, StartByte: 0, EndByte: 1, X: 0, Width: 4},
			{Text: "ب", Direction: "rtl", InlineItemIndex: 0, StartByte: 1, EndByte: 3, X: 4, Width: 6},
			{Text: "B", Direction: "ltr", InlineItemIndex: 0, StartByte: 3, EndByte: 4, X: 10, Width: 5},
		}},
	}}
	cases := []struct {
		offset   int
		trailing bool
		want     float64
	}{
		{offset: 0, want: 0},
		{offset: 1, trailing: true, want: 4},
		{offset: 1, want: 10},
		{offset: 3, trailing: true, want: 4},
		{offset: 3, want: 10},
		{offset: 4, trailing: true, want: 15},
	}
	for _, tc := range cases {
		got, ok := line.CaretX(0, tc.offset, tc.trailing)
		if !ok || got != tc.want {
			t.Errorf("CaretX(0, %d, %v) = %v, %v; want %v, true", tc.offset, tc.trailing, got, ok, tc.want)
		}
	}
	if got, ok := line.CaretX(0, 2, false); ok {
		t.Fatalf("interior cluster offset mapped to x=%v; want no fabricated caret stop", got)
	}
	if got, ok := line.CaretX(9, 0, false); ok {
		t.Fatalf("unknown inline item mapped to x=%v; want no caret", got)
	}
}

func TestBuildTextLinesCaretXIncludesCenteredMixedBidiVisualOffset(t *testing.T) {
	style := TextStyle{FontSize: "10px", LineHeight: "12px", Direction: "ltr", TextAlign: "center"}
	text := "AבB"
	clusters := []ShapedCluster{
		{Text: "A", Advance: 4},
		{Text: "ב", Advance: 6},
		{Text: "B", Advance: 5},
	}
	lines, err := BuildTextLines([]InlineTextItem{{
		Kind: InlineTextContent, Text: text, Style: style, AllowSoftWrap: true,
	}}, 40, fixtureTextShaper{results: map[string]ShapedText{
		text: {Clusters: clusters, Ascent: 8, Descent: 2},
	}})
	if err != nil {
		t.Fatal(err)
	}
	if len(lines) != 1 {
		t.Fatalf("lines = %#v, want one line", lines)
	}
	line := lines[0]
	if line.OffsetX != 12.5 {
		t.Fatalf("centered line offset = %v, want 12.5", line.OffsetX)
	}
	cases := []struct {
		name     string
		offset   int
		trailing bool
		want     float64
	}{
		{name: "LTR start", offset: 0, want: 12.5},
		{name: "LTR end", offset: 1, trailing: true, want: 16.5},
		{name: "RTL start at visual right", offset: 1, want: 22.5},
		{name: "RTL end at visual left", offset: 3, trailing: true, want: 16.5},
		{name: "trailing LTR start", offset: 3, want: 22.5},
		{name: "trailing LTR end", offset: 4, trailing: true, want: 27.5},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := line.CaretX(0, tc.offset, tc.trailing)
			if !ok || got != tc.want {
				t.Fatalf("CaretX(0, %d, %v) = %v, %v; want %v, true", tc.offset, tc.trailing, got, ok, tc.want)
			}
		})
	}
	if got, ok := line.CaretX(0, 2, false); ok {
		t.Fatalf("interior UTF-8 byte offset mapped to x=%v; want no caret", got)
	}
}

func TestBuildTextLinesCaretXPreservesClusterBoundaryAcrossWrappedLines(t *testing.T) {
	style := TextStyle{FontSize: "10px", LineHeight: "12px", Direction: "ltr", TextAlign: "center"}
	text := "AB"
	lines, err := BuildTextLines([]InlineTextItem{{
		Kind: InlineTextContent, Text: text, Style: style, AllowSoftWrap: true,
	}}, 10, fixtureTextShaper{results: map[string]ShapedText{
		text: {Clusters: []ShapedCluster{
			{Text: "A", Advance: 4, BreakAfter: true},
			{Text: "B", Advance: 8},
		}, Ascent: 8, Descent: 2},
	}})
	if err != nil {
		t.Fatal(err)
	}
	if len(lines) != 2 {
		t.Fatalf("got %d lines, want 2: %#v", len(lines), lines)
	}
	if lines[0].Y == lines[1].Y {
		t.Fatalf("wrapped lines share y coordinate %v", lines[0].Y)
	}
	lineEnd, ok := lines[0].CaretX(0, 1, true)
	if !ok || lineEnd != 7 {
		t.Fatalf("first-line trailing caret = %v, %v; want 7, true", lineEnd, ok)
	}
	lineStart, ok := lines[1].CaretX(0, 1, false)
	if !ok || lineStart != 1 {
		t.Fatalf("second-line leading caret = %v, %v; want 1, true", lineStart, ok)
	}
	if lineEnd == lineStart {
		t.Fatalf("wrapped boundary unexpectedly shares x coordinate %v across separate lines", lineEnd)
	}
}

func TestBuildTextLinesReordersBidiAcrossStyledInlineItemsAndPreservesSources(t *testing.T) {
	firstStyle := TextStyle{FontSize: "10px", LineHeight: "12px", Direction: "ltr", Color: "#111111"}
	secondStyle := TextStyle{FontSize: "10px", LineHeight: "12px", Direction: "ltr", Color: "#222222"}
	firstText, secondText := "Aب", "12שC"
	shaper := fixtureTextShaper{results: map[string]ShapedText{
		firstText: {Clusters: []ShapedCluster{
			{Text: "A", Advance: 4},
			{Text: "ب", Advance: 4},
		}, Ascent: 8, Descent: 2},
		secondText: {Clusters: []ShapedCluster{
			{Text: "1", Advance: 4},
			{Text: "2", Advance: 4},
			{Text: "ש", Advance: 4},
			{Text: "C", Advance: 4},
		}, Ascent: 8, Descent: 2},
	}}
	lines, err := BuildTextLines([]InlineTextItem{
		{
			Kind: InlineTextContent, Text: firstText, Style: firstStyle, AllowSoftWrap: true,
			SourceRanges: []InlineTextSourceRange{{
				SourceNodeID: 11, SourceStartByte: 100, SourceEndByte: 100 + len(firstText),
				TextStartByte: 0, TextEndByte: len(firstText),
			}},
		},
		{
			Kind: InlineTextContent, Text: secondText, Style: secondStyle, AllowSoftWrap: true,
			SourceRanges: []InlineTextSourceRange{{
				SourceNodeID: 22, SourceStartByte: 200, SourceEndByte: 200 + len(secondText),
				TextStartByte: 0, TextEndByte: len(secondText),
			}},
		},
	}, 100, shaper)
	if err != nil {
		t.Fatal(err)
	}
	if len(lines) != 1 {
		t.Fatalf("lines = %#v, want one line", lines)
	}
	var visualText string
	var itemIndices, sourceNodeIDs, sourceStarts []int
	for _, fragment := range lines[0].Fragments {
		visualText += fragment.Text
		for _, span := range fragment.SourceSpans {
			itemIndices = append(itemIndices, span.InlineItemIndex)
			if len(span.SourceRanges) != 1 {
				t.Fatalf("span %q source ranges = %#v, want one source range", span.Text, span.SourceRanges)
			}
			sourceNodeIDs = append(sourceNodeIDs, span.SourceRanges[0].SourceNodeID)
			sourceStarts = append(sourceStarts, span.SourceRanges[0].SourceStartByte)
		}
	}
	if visualText != "Aש12بC" {
		t.Fatalf("visual text = %q, want Aש12بC", visualText)
	}
	wantItems := []int{0, 1, 1, 1, 0, 1}
	wantNodes := []int{11, 22, 22, 22, 11, 22}
	wantStarts := []int{100, 202, 200, 201, 101, 204}
	if !reflect.DeepEqual(itemIndices, wantItems) {
		t.Fatalf("visual inline-item order = %v, want %v", itemIndices, wantItems)
	}
	if !reflect.DeepEqual(sourceNodeIDs, wantNodes) {
		t.Fatalf("visual source-node order = %v, want %v", sourceNodeIDs, wantNodes)
	}
	if !reflect.DeepEqual(sourceStarts, wantStarts) {
		t.Fatalf("visual source-byte order = %v, want %v", sourceStarts, wantStarts)
	}
	if len(lines[0].Fragments) != 4 ||
		lines[0].Fragments[0].Style.Color != firstStyle.Color ||
		lines[0].Fragments[1].Style.Color != secondStyle.Color ||
		lines[0].Fragments[2].Style.Color != firstStyle.Color ||
		lines[0].Fragments[3].Style.Color != secondStyle.Color {
		t.Fatalf("visual fragments = %#v, want four visual fragments retaining alternating inline styles", lines[0].Fragments)
	}
}

func TestBuildTextLinesKeepsRLIIsolateContentInVisualOrder(t *testing.T) {
	style := TextStyle{FontSize: "10px", LineHeight: "12px", Direction: "ltr", TextAlign: "left"}
	text := "A\u2067אב\u2069B"
	clusters := []ShapedCluster{
		{Text: "A", Advance: 4},
		{Text: "\u2067", Advance: 0},
		{Text: "א", Advance: 4},
		{Text: "ב", Advance: 4},
		{Text: "\u2069", Advance: 0},
		{Text: "B", Advance: 4},
	}
	lines, err := BuildTextLines([]InlineTextItem{{
		Kind: InlineTextContent, Text: text, Style: style, AllowSoftWrap: true,
	}}, 100, fixtureTextShaper{results: map[string]ShapedText{
		text: {Clusters: clusters, Ascent: 8, Descent: 2},
	}})
	if err != nil {
		t.Fatal(err)
	}
	if len(lines) != 1 {
		t.Fatalf("lines = %#v, want one line", lines)
	}
	var visualText string
	var visualSpans []TextSourceSpan
	for _, fragment := range lines[0].Fragments {
		visualText += fragment.Text
		visualSpans = append(visualSpans, fragment.SourceSpans...)
	}
	wantVisualText := "A\u2067בא\u2069B"
	if visualText != wantVisualText {
		t.Fatalf("RLI visual text = %q, want %q", visualText, wantVisualText)
	}
	wantSourceStarts := []int{0, 1, 6, 4, 8, 11}
	if len(visualSpans) != len(wantSourceStarts) {
		t.Fatalf("RLI visual spans = %#v, want %d clusters", visualSpans, len(wantSourceStarts))
	}
	for i, span := range visualSpans {
		if span.StartByte != wantSourceStarts[i] {
			t.Errorf("visual span %d (%q) starts at byte %d, want original source byte %d", i, span.Text, span.StartByte, wantSourceStarts[i])
		}
		if span.Text == "א" || span.Text == "ב" {
			if span.Direction != "rtl" {
				t.Errorf("isolated Hebrew cluster %q direction = %q, want rtl", span.Text, span.Direction)
			}
		}
	}
}

func TestBuildTextLinesKeepsNumericSeparatorRunLTRInsideRTLParagraph(t *testing.T) {
	style := TextStyle{FontSize: "10px", LineHeight: "12px", Direction: "rtl", TextAlign: "left"}
	text := "א1,2ב"
	clusters := []ShapedCluster{
		{Text: "א", Advance: 4},
		{Text: "1", Advance: 4},
		{Text: ",", Advance: 3},
		{Text: "2", Advance: 4},
		{Text: "ב", Advance: 4},
	}
	lines, err := BuildTextLines([]InlineTextItem{{
		Kind: InlineTextContent, Text: text, Style: style, AllowSoftWrap: true,
	}}, 100, fixtureTextShaper{results: map[string]ShapedText{
		text: {Clusters: clusters, Ascent: 8, Descent: 2},
	}})
	if err != nil {
		t.Fatal(err)
	}
	if len(lines) != 1 {
		t.Fatalf("lines = %#v, want one line", lines)
	}
	var visual strings.Builder
	var spans []TextSourceSpan
	for _, fragment := range lines[0].Fragments {
		visual.WriteString(fragment.Text)
		spans = append(spans, fragment.SourceSpans...)
	}
	if got, want := visual.String(), "ב1,2א"; got != want {
		t.Fatalf("RTL numeric-separator visual order = %q, want %q", got, want)
	}
	wantStarts := []int{5, 2, 3, 4, 0}
	if len(spans) != len(wantStarts) {
		t.Fatalf("RTL numeric-separator spans = %#v, want %d clusters", spans, len(wantStarts))
	}
	for i, span := range spans {
		if span.StartByte != wantStarts[i] {
			t.Errorf("visual span %d (%q) starts at byte %d, want %d", i, span.Text, span.StartByte, wantStarts[i])
		}
		if span.Text == "1" || span.Text == "," || span.Text == "2" {
			if span.Direction != "ltr" {
				t.Errorf("numeric-run cluster %q direction = %q, want ltr", span.Text, span.Direction)
			}
		}
	}
}

func TestBuildTextLinesKeepsNumericSeparatorRunLTRInsideLTRParagraph(t *testing.T) {
	style := TextStyle{FontSize: "10px", LineHeight: "12px", Direction: "ltr", TextAlign: "left"}
	text := "Aא1,2בC"
	clusters := []ShapedCluster{
		{Text: "A", Advance: 4},
		{Text: "א", Advance: 4},
		{Text: "1", Advance: 4},
		{Text: ",", Advance: 3},
		{Text: "2", Advance: 4},
		{Text: "ב", Advance: 4},
		{Text: "C", Advance: 4},
	}
	lines, err := BuildTextLines([]InlineTextItem{{
		Kind: InlineTextContent, Text: text, Style: style, AllowSoftWrap: true,
	}}, 100, fixtureTextShaper{results: map[string]ShapedText{
		text: {Clusters: clusters, Ascent: 8, Descent: 2},
	}})
	if err != nil {
		t.Fatal(err)
	}
	if len(lines) != 1 {
		t.Fatalf("lines = %#v, want one line", lines)
	}
	var visual strings.Builder
	var spans []TextSourceSpan
	for _, fragment := range lines[0].Fragments {
		visual.WriteString(fragment.Text)
		spans = append(spans, fragment.SourceSpans...)
	}
	if got, want := visual.String(), "Aב1,2אC"; got != want {
		t.Fatalf("LTR numeric-separator visual order = %q, want %q", got, want)
	}
	wantStarts := []int{0, 6, 3, 4, 5, 1, 8}
	if len(spans) != len(wantStarts) {
		t.Fatalf("LTR numeric-separator spans = %#v, want %d clusters", spans, len(wantStarts))
	}
	for i, span := range spans {
		if span.StartByte != wantStarts[i] {
			t.Errorf("visual span %d (%q) starts at byte %d, want %d", i, span.Text, span.StartByte, wantStarts[i])
		}
		if span.Text == "1" || span.Text == "," || span.Text == "2" {
			if span.Direction != "ltr" {
				t.Errorf("numeric-run cluster %q direction = %q, want ltr", span.Text, span.Direction)
			}
		}
	}
}

func TestBuildTextLinesResolvesNeutralSequenceBetweenRTLStrongCharacters(t *testing.T) {
	style := TextStyle{FontSize: "10px", LineHeight: "12px", Direction: "ltr", TextAlign: "left"}
	text := "A\u05d0\u2014\u05d1C"
	clusters := []ShapedCluster{
		{Text: "A", Advance: 4},
		{Text: "\u05d0", Advance: 4},
		{Text: "\u2014", Advance: 4},
		{Text: "\u05d1", Advance: 4},
		{Text: "C", Advance: 4},
	}
	lines, err := BuildTextLines([]InlineTextItem{{
		Kind: InlineTextContent, Text: text, Style: style, AllowSoftWrap: true,
	}}, 100, fixtureTextShaper{results: map[string]ShapedText{
		text: {Clusters: clusters, Ascent: 8, Descent: 2},
	}})
	if err != nil {
		t.Fatal(err)
	}
	if len(lines) != 1 {
		t.Fatalf("lines = %#v, want one line", lines)
	}
	var visible strings.Builder
	var spans []TextSourceSpan
	for _, fragment := range lines[0].Fragments {
		visible.WriteString(fragment.Text)
		spans = append(spans, fragment.SourceSpans...)
	}
	if got, want := visible.String(), "A\u05d1\u2014\u05d0C"; got != want {
		t.Fatalf("neutral-sequence visual order = %q, want %q", got, want)
	}
	wantStarts := []int{0, 6, 3, 1, 8}
	wantDirections := []string{"ltr", "rtl", "rtl", "rtl", "ltr"}
	if len(spans) != len(wantStarts) {
		t.Fatalf("neutral-sequence spans = %#v, want %d clusters", spans, len(wantStarts))
	}
	for i, span := range spans {
		if span.StartByte != wantStarts[i] {
			t.Errorf("visual span %d (%q) starts at byte %d, want %d", i, span.Text, span.StartByte, wantStarts[i])
		}
		if span.Direction != wantDirections[i] {
			t.Errorf("visual span %d (%q) direction = %q, want %q", i, span.Text, span.Direction, wantDirections[i])
		}
	}
}

func TestBuildTextLinesResolvesPairedBracketsAroundRTLRun(t *testing.T) {
	style := TextStyle{FontSize: "10px", LineHeight: "12px", Direction: "ltr", TextAlign: "left"}
	text := "A(אב)B"
	clusters := []ShapedCluster{
		{Text: "A", Advance: 4},
		{Text: "(", Advance: 3},
		{Text: "א", Advance: 4},
		{Text: "ב", Advance: 4},
		{Text: ")", Advance: 3},
		{Text: "B", Advance: 4},
	}
	lines, err := BuildTextLines([]InlineTextItem{{
		Kind: InlineTextContent, Text: text, Style: style, AllowSoftWrap: true,
	}}, 100, fixtureTextShaper{results: map[string]ShapedText{
		text: {Clusters: clusters, Ascent: 8, Descent: 2},
	}})
	if err != nil {
		t.Fatal(err)
	}
	if len(lines) != 1 {
		t.Fatalf("lines = %#v, want one line", lines)
	}
	var visualText string
	var spans []TextSourceSpan
	for _, fragment := range lines[0].Fragments {
		visualText += fragment.Text
		spans = append(spans, fragment.SourceSpans...)
	}
	if visualText != "A(בא)B" {
		t.Fatalf("paired-bracket visual text = %q, want %q", visualText, "A(בא)B")
	}
	wantStarts := []int{0, 1, 4, 2, 6, 7}
	wantDirections := []string{"ltr", "ltr", "rtl", "rtl", "ltr", "ltr"}
	if len(spans) != len(wantStarts) {
		t.Fatalf("paired-bracket spans = %#v, want %d clusters", spans, len(wantStarts))
	}
	for i, span := range spans {
		if span.StartByte != wantStarts[i] {
			t.Errorf("visual span %d (%q) starts at byte %d, want %d", i, span.Text, span.StartByte, wantStarts[i])
		}
		if span.Direction != wantDirections[i] {
			t.Errorf("visual span %d (%q) direction = %q, want %q", i, span.Text, span.Direction, wantDirections[i])
		}
	}
}

func TestBuildTextLinesResolvesNestedPairedBracketsAroundRTLRun(t *testing.T) {
	style := TextStyle{FontSize: "10px", LineHeight: "12px", Direction: "ltr", TextAlign: "left"}
	text := "A([אב])B"
	clusters := []ShapedCluster{
		{Text: "A", Advance: 4},
		{Text: "(", Advance: 3},
		{Text: "[", Advance: 3},
		{Text: "א", Advance: 4},
		{Text: "ב", Advance: 4},
		{Text: "]", Advance: 3},
		{Text: ")", Advance: 3},
		{Text: "B", Advance: 4},
	}
	lines, err := BuildTextLines([]InlineTextItem{{
		Kind: InlineTextContent, Text: text, Style: style, AllowSoftWrap: true,
	}}, 100, fixtureTextShaper{results: map[string]ShapedText{
		text: {Clusters: clusters, Ascent: 8, Descent: 2},
	}})
	if err != nil {
		t.Fatal(err)
	}
	if len(lines) != 1 {
		t.Fatalf("lines = %#v, want one line", lines)
	}
	var visualText string
	var spans []TextSourceSpan
	for _, fragment := range lines[0].Fragments {
		visualText += fragment.Text
		spans = append(spans, fragment.SourceSpans...)
	}
	if visualText != "A([בא])B" {
		t.Fatalf("nested paired-bracket visual text = %q, want %q", visualText, "A([בא])B")
	}
	wantStarts := []int{0, 1, 2, 5, 3, 7, 8, 9}
	wantDirections := []string{"ltr", "ltr", "ltr", "rtl", "rtl", "ltr", "ltr", "ltr"}
	if len(spans) != len(wantStarts) {
		t.Fatalf("nested paired-bracket spans = %#v, want %d clusters", spans, len(wantStarts))
	}
	for i, span := range spans {
		if span.StartByte != wantStarts[i] {
			t.Errorf("visual span %d (%q) starts at byte %d, want %d", i, span.Text, span.StartByte, wantStarts[i])
		}
		if span.Direction != wantDirections[i] {
			t.Errorf("visual span %d (%q) direction = %q, want %q", i, span.Text, span.Direction, wantDirections[i])
		}
	}
}

func TestBuildTextLinesResolvesPairedBracketsInRTLParagraph(t *testing.T) {
	style := TextStyle{FontSize: "10px", LineHeight: "12px", Direction: "rtl", TextAlign: "left"}
	text := "א(AB)ב"
	clusters := []ShapedCluster{
		{Text: "א", Advance: 4},
		{Text: "(", Advance: 3},
		{Text: "A", Advance: 4},
		{Text: "B", Advance: 4},
		{Text: ")", Advance: 3},
		{Text: "ב", Advance: 4},
	}
	lines, err := BuildTextLines([]InlineTextItem{{
		Kind: InlineTextContent, Text: text, Style: style, AllowSoftWrap: true,
	}}, 100, fixtureTextShaper{results: map[string]ShapedText{
		text: {Clusters: clusters, Ascent: 8, Descent: 2},
	}})
	if err != nil {
		t.Fatal(err)
	}
	if len(lines) != 1 {
		t.Fatalf("lines = %#v, want one line", lines)
	}

	var visualText string
	var spans []TextSourceSpan
	for _, fragment := range lines[0].Fragments {
		visualText += fragment.Text
		spans = append(spans, fragment.SourceSpans...)
	}
	if visualText != "ב)AB(א" {
		t.Fatalf("RTL paired-bracket visual text = %q, want %q", visualText, "ב)AB(א")
	}

	wantStarts := []int{6, 5, 3, 4, 2, 0}
	wantDirections := []string{"rtl", "rtl", "ltr", "ltr", "rtl", "rtl"}
	if len(spans) != len(wantStarts) {
		t.Fatalf("RTL paired-bracket spans = %#v, want %d clusters", spans, len(wantStarts))
	}
	for i, span := range spans {
		if span.StartByte != wantStarts[i] {
			t.Errorf("visual span %d (%q) starts at byte %d, want %d", i, span.Text, span.StartByte, wantStarts[i])
		}
		if span.Direction != wantDirections[i] {
			t.Errorf("visual span %d (%q) direction = %q, want %q", i, span.Text, span.Direction, wantDirections[i])
		}
	}
}

func TestBuildTextLinesResolvesFSIIsolateDirection(t *testing.T) {
	style := TextStyle{FontSize: "10px", LineHeight: "12px", Direction: "ltr", TextAlign: "left"}
	text := "A\u2068אב\u2069B"
	clusters := []ShapedCluster{
		{Text: "A", Advance: 4},
		{Text: "\u2068", Advance: 0},
		{Text: "א", Advance: 4},
		{Text: "ב", Advance: 4},
		{Text: "\u2069", Advance: 0},
		{Text: "B", Advance: 4},
	}
	lines, err := BuildTextLines([]InlineTextItem{{
		Kind: InlineTextContent, Text: text, Style: style, AllowSoftWrap: true,
	}}, 100, fixtureTextShaper{results: map[string]ShapedText{
		text: {Clusters: clusters, Ascent: 8, Descent: 2},
	}})
	if err != nil {
		t.Fatal(err)
	}
	if len(lines) != 1 {
		t.Fatalf("lines = %#v, want one line", lines)
	}

	var visualText string
	var spans []TextSourceSpan
	for _, fragment := range lines[0].Fragments {
		visualText += fragment.Text
		spans = append(spans, fragment.SourceSpans...)
	}
	wantText := "A\u2068בא\u2069B"
	if visualText != wantText {
		t.Fatalf("FSI visual text = %q, want %q", visualText, wantText)
	}
	wantStarts := []int{0, 1, 6, 4, 8, 11}
	if len(spans) != len(wantStarts) {
		t.Fatalf("FSI visual spans = %#v, want %d clusters", spans, len(wantStarts))
	}
	for i, span := range spans {
		if span.StartByte != wantStarts[i] {
			t.Errorf("FSI visual span %d (%q) starts at byte %d, want %d", i, span.Text, span.StartByte, wantStarts[i])
		}
		if (span.Text == "א" || span.Text == "ב") && span.Direction != "rtl" {
			t.Errorf("FSI Hebrew cluster %q direction = %q, want rtl", span.Text, span.Direction)
		}
	}
}

func TestBuildTextLinesKeepsLRIContentLTRInsideRTLParagraph(t *testing.T) {
	style := TextStyle{FontSize: "10px", LineHeight: "12px", Direction: "rtl", TextAlign: "left"}
	text := "א\u2066AB\u2069ב"
	clusters := []ShapedCluster{
		{Text: "א", Advance: 4},
		{Text: "\u2066", Advance: 0},
		{Text: "A", Advance: 4},
		{Text: "B", Advance: 4},
		{Text: "\u2069", Advance: 0},
		{Text: "ב", Advance: 4},
	}
	lines, err := BuildTextLines([]InlineTextItem{{
		Kind: InlineTextContent, Text: text, Style: style, AllowSoftWrap: true,
	}}, 100, fixtureTextShaper{results: map[string]ShapedText{
		text: {Clusters: clusters, Ascent: 8, Descent: 2},
	}})
	if err != nil {
		t.Fatal(err)
	}
	if len(lines) != 1 {
		t.Fatalf("lines = %#v, want one line", lines)
	}

	var visualText string
	var spans []TextSourceSpan
	for _, fragment := range lines[0].Fragments {
		visualText += fragment.Text
		spans = append(spans, fragment.SourceSpans...)
	}
	wantText := "ב\u2069AB\u2066א"
	if visualText != wantText {
		t.Fatalf("LRI visual text = %q, want %q", visualText, wantText)
	}
	wantStarts := []int{10, 7, 5, 6, 2, 0}
	if len(spans) != len(wantStarts) {
		t.Fatalf("LRI visual spans = %#v, want %d clusters", spans, len(wantStarts))
	}
	for i, span := range spans {
		if span.StartByte != wantStarts[i] {
			t.Errorf("LRI visual span %d (%q) starts at byte %d, want %d", i, span.Text, span.StartByte, wantStarts[i])
		}
		if (span.Text == "A" || span.Text == "B") && span.Direction != "ltr" {
			t.Errorf("LRI content cluster %q direction = %q, want ltr", span.Text, span.Direction)
		}
	}
}

func TestBuildTextLinesReordersNestedBidiIsolatesAndPreservesSources(t *testing.T) {
	style := TextStyle{FontSize: "10px", LineHeight: "12px", Direction: "ltr", TextAlign: "left"}
	text := "A\u2067א\u2066BC\u2069ב\u2069D"
	clusters := []ShapedCluster{
		{Text: "A", Advance: 4},
		{Text: "\u2067", Advance: 0},
		{Text: "א", Advance: 4},
		{Text: "\u2066", Advance: 0},
		{Text: "B", Advance: 4},
		{Text: "C", Advance: 4},
		{Text: "\u2069", Advance: 0},
		{Text: "ב", Advance: 4},
		{Text: "\u2069", Advance: 0},
		{Text: "D", Advance: 4},
	}
	lines, err := BuildTextLines([]InlineTextItem{{
		Kind: InlineTextContent, Text: text, Style: style, AllowSoftWrap: true,
	}}, 100, fixtureTextShaper{results: map[string]ShapedText{
		text: {Clusters: clusters, Ascent: 8, Descent: 2},
	}})
	if err != nil {
		t.Fatal(err)
	}
	if len(lines) != 1 {
		t.Fatalf("lines = %#v, want one line", lines)
	}

	var visualText string
	var spans []TextSourceSpan
	for _, fragment := range lines[0].Fragments {
		visualText += fragment.Text
		spans = append(spans, fragment.SourceSpans...)
	}
	var visible strings.Builder
	for _, r := range visualText {
		if r != 0x2066 && r != 0x2067 && r != 0x2069 {
			visible.WriteRune(r)
		}
	}
	if got, want := visible.String(), "AבBCאD"; got != want {
		t.Fatalf("nested-isolate visible order = %q, want %q (full visual text %q)", got, want, visualText)
	}
	if len(spans) != len(clusters) {
		t.Fatalf("nested-isolate spans = %#v, want %d source clusters", spans, len(clusters))
	}
	seen := make(map[int]bool, len(spans))
	for _, span := range spans {
		if seen[span.StartByte] {
			t.Errorf("source byte %d appears more than once in visual spans", span.StartByte)
		}
		seen[span.StartByte] = true
	}
	for _, offset := range []int{0, 1, 4, 6, 9, 10, 11, 14, 16, 19} {
		if !seen[offset] {
			t.Errorf("original source byte %d missing from visual spans", offset)
		}
	}
	for _, span := range spans {
		if (span.Text == "א" || span.Text == "ב") && span.Direction != "rtl" {
			t.Errorf("nested RTL isolate cluster %q direction = %q, want rtl", span.Text, span.Direction)
		}
		if (span.Text == "B" || span.Text == "C") && span.Direction != "ltr" {
			t.Errorf("nested LTR isolate cluster %q direction = %q, want ltr", span.Text, span.Direction)
		}
	}
}

func TestBuildTextLinesLeavesUnmatchedPDIAsNeutralControl(t *testing.T) {
	style := TextStyle{FontSize: "10px", LineHeight: "12px", Direction: "ltr", TextAlign: "left"}
	text := "A\u2069B"
	clusters := []ShapedCluster{
		{Text: "A", Advance: 4},
		{Text: "\u2069", Advance: 0},
		{Text: "B", Advance: 4},
	}
	lines, err := BuildTextLines([]InlineTextItem{{
		Kind: InlineTextContent, Text: text, Style: style, AllowSoftWrap: true,
	}}, 100, fixtureTextShaper{results: map[string]ShapedText{
		text: {Clusters: clusters, Ascent: 8, Descent: 2},
	}})
	if err != nil {
		t.Fatal(err)
	}
	if len(lines) != 1 {
		t.Fatalf("lines = %#v, want one line", lines)
	}
	var visualText string
	var spans []TextSourceSpan
	for _, fragment := range lines[0].Fragments {
		visualText += fragment.Text
		spans = append(spans, fragment.SourceSpans...)
	}
	if visualText != text {
		t.Fatalf("unmatched PDI visual text = %q, want unchanged %q", visualText, text)
	}
	wantStarts := []int{0, 1, 4}
	if len(spans) != len(wantStarts) {
		t.Fatalf("unmatched PDI spans = %#v, want %d clusters", spans, len(wantStarts))
	}
	for i, span := range spans {
		if span.StartByte != wantStarts[i] {
			t.Errorf("unmatched PDI span %d (%q) starts at byte %d, want %d", i, span.Text, span.StartByte, wantStarts[i])
		}
	}
}

func TestBuildTextLinesResetsBidiIsolatesAtParagraphBreak(t *testing.T) {
	style := TextStyle{FontSize: "10px", LineHeight: "12px", Direction: "ltr", TextAlign: "left"}
	first := "A\u2067אב"
	second := "BC"
	items := []InlineTextItem{
		{Kind: InlineTextContent, Text: first, Style: style, AllowSoftWrap: true},
		{Kind: InlineTextHardBreak, Style: style},
		{Kind: InlineTextContent, Text: second, Style: style, AllowSoftWrap: true},
	}
	shaper := fixtureTextShaper{results: map[string]ShapedText{
		"": {Ascent: 8, Descent: 2},
		first: {Clusters: []ShapedCluster{
			{Text: "A", Advance: 4},
			{Text: "\u2067", Advance: 0},
			{Text: "א", Advance: 4},
			{Text: "ב", Advance: 4},
		}, Ascent: 8, Descent: 2},
		second: {Clusters: []ShapedCluster{
			{Text: "B", Advance: 4},
			{Text: "C", Advance: 4},
		}, Ascent: 8, Descent: 2},
	}}
	lines, err := BuildTextLines(items, 100, shaper)
	if err != nil {
		t.Fatal(err)
	}
	if len(lines) != 2 {
		t.Fatalf("paragraph lines = %#v, want two lines", lines)
	}

	var firstVisual strings.Builder
	for _, fragment := range lines[0].Fragments {
		firstVisual.WriteString(fragment.Text)
	}
	var firstVisible strings.Builder
	for _, r := range firstVisual.String() {
		if r != 0x2067 {
			firstVisible.WriteRune(r)
		}
	}
	if got, want := firstVisible.String(), "Aבא"; got != want {
		t.Errorf("first paragraph visible order = %q, want %q", got, want)
	}

	var secondVisual strings.Builder
	var secondSpans []TextSourceSpan
	for _, fragment := range lines[1].Fragments {
		secondVisual.WriteString(fragment.Text)
		secondSpans = append(secondSpans, fragment.SourceSpans...)
	}
	if got, want := secondVisual.String(), second; got != want {
		t.Errorf("second paragraph visual text = %q, want %q; isolate state leaked across paragraph boundary", got, want)
	}
	if len(secondSpans) != 2 || secondSpans[0].StartByte != 0 || secondSpans[1].StartByte != 1 {
		t.Errorf("second paragraph source spans = %#v, want byte offsets [0 1]", secondSpans)
	}
	for _, span := range secondSpans {
		if span.Direction != "ltr" {
			t.Errorf("second paragraph cluster %q direction = %q, want ltr", span.Text, span.Direction)
		}
	}
}

func TestBuildTextLinesHonorsRightToLeftOverrideAndPDF(t *testing.T) {
	style := TextStyle{FontSize: "10px", LineHeight: "12px", Direction: "ltr", TextAlign: "left"}
	text := "A\u202eBC\u202cD"
	clusters := []ShapedCluster{
		{Text: "A", Advance: 4},
		{Text: "\u202e", Advance: 0},
		{Text: "B", Advance: 4},
		{Text: "C", Advance: 4},
		{Text: "\u202c", Advance: 0},
		{Text: "D", Advance: 4},
	}
	lines, err := BuildTextLines([]InlineTextItem{{
		Kind: InlineTextContent, Text: text, Style: style, AllowSoftWrap: true,
	}}, 100, fixtureTextShaper{results: map[string]ShapedText{
		text: {Clusters: clusters, Ascent: 8, Descent: 2},
	}})
	if err != nil {
		t.Fatal(err)
	}
	if len(lines) != 1 {
		t.Fatalf("lines = %#v, want one line", lines)
	}
	var visible strings.Builder
	var visibleStarts []int
	var directions = make(map[string]string)
	for _, fragment := range lines[0].Fragments {
		for _, span := range fragment.SourceSpans {
			if span.Text == "A" || span.Text == "B" || span.Text == "C" || span.Text == "D" {
				visible.WriteString(span.Text)
				visibleStarts = append(visibleStarts, span.StartByte)
				directions[span.Text] = span.Direction
			}
		}
	}
	if got, want := visible.String(), "ACBD"; got != want {
		t.Fatalf("visible override order = %q, want %q", got, want)
	}
	if !reflect.DeepEqual(visibleStarts, []int{0, 5, 4, 9}) {
		t.Fatalf("visible source-byte order = %v, want [0 5 4 9]", visibleStarts)
	}
	if directions["B"] != "rtl" || directions["C"] != "rtl" {
		t.Fatalf("RLO directions = %#v, want B and C rtl", directions)
	}
}

func TestBuildTextLinesHonorsLeftToRightOverrideAndPDF(t *testing.T) {
	style := TextStyle{FontSize: "10px", LineHeight: "12px", Direction: "ltr", TextAlign: "left"}
	text := "A\u202dאב\u202cגD"
	clusters := []ShapedCluster{
		{Text: "A", Advance: 4},
		{Text: "\u202d", Advance: 0},
		{Text: "א", Advance: 4},
		{Text: "ב", Advance: 4},
		{Text: "\u202c", Advance: 0},
		{Text: "ג", Advance: 4},
		{Text: "D", Advance: 4},
	}
	lines, err := BuildTextLines([]InlineTextItem{{
		Kind: InlineTextContent, Text: text, Style: style, AllowSoftWrap: true,
	}}, 100, fixtureTextShaper{results: map[string]ShapedText{
		text: {Clusters: clusters, Ascent: 8, Descent: 2},
	}})
	if err != nil {
		t.Fatal(err)
	}
	if len(lines) != 1 {
		t.Fatalf("lines = %#v, want one line", lines)
	}
	var visible strings.Builder
	var visibleStarts []int
	directions := make(map[string]string)
	for _, fragment := range lines[0].Fragments {
		for _, span := range fragment.SourceSpans {
			switch span.Text {
			case "A", "א", "ב", "ג", "D":
				visible.WriteString(span.Text)
				visibleStarts = append(visibleStarts, span.StartByte)
				directions[span.Text] = span.Direction
			}
		}
	}
	if got, want := visible.String(), "AגאבD"; got != want {
		t.Fatalf("visible LRO order = %q, want %q", got, want)
	}
	if !reflect.DeepEqual(visibleStarts, []int{0, 11, 4, 6, 13}) {
		t.Fatalf("visible source-byte order = %v, want [0 11 4 6 13]", visibleStarts)
	}
	if directions["א"] != "ltr" || directions["ב"] != "ltr" {
		t.Fatalf("LRO directions = %#v, want א and ב ltr", directions)
	}
	if directions["ג"] != "rtl" {
		t.Fatalf("post-PDF direction = %#v, want ג rtl", directions)
	}
}

func TestBidiVisualClusterOrderPersistsNestedOverrideDirections(t *testing.T) {
	texts := []string{"A", "\u202e", "B", "\u202d", "C", "\u202c", "D", "\u202c", "E"}
	clusters := make([]visualTextCluster, len(texts))
	for i, text := range texts {
		direction := "ltr"
		if text == "C" {
			direction = "rtl" // LRO must replace the original Unicode direction.
		}
		clusters[i] = visualTextCluster{
			text: text, direction: direction,
			span: TextSourceSpan{Text: text, Direction: direction},
		}
	}

	overrideDirections := bidiExplicitOverrideDirections(clusters)
	for index, direction := range overrideDirections {
		clusters[index].direction = direction
		clusters[index].span.Direction = direction
	}
	bidiVisualClusterOrder(clusters, false, make([]int, len(clusters)))

	want := map[string]string{
		"B": "rtl", // RLO
		"C": "ltr", // nested LRO
		"D": "rtl", // PDF restores the enclosing RLO
		"E": "ltr", // the second PDF restores paragraph direction
	}
	for _, cluster := range clusters {
		if direction, ok := want[cluster.text]; ok {
			if cluster.direction != direction {
				t.Errorf("cluster %q direction = %q, want %q", cluster.text, cluster.direction, direction)
			}
			if cluster.span.Direction != direction {
				t.Errorf("cluster %q source-span direction = %q, want %q", cluster.text, cluster.span.Direction, direction)
			}
		}
	}
}

func TestBuildTextLinesHandlesUnmatchedIsolateInitiators(t *testing.T) {
	cases := []struct {
		name        string
		direction   string
		text        string
		clusters    []ShapedCluster
		wantVisible string
		wantStarts  []int
	}{
		{
			name:      "unmatched RLI consumes remainder as RTL isolate",
			direction: "ltr",
			text:      "A\u2067אב",
			clusters: []ShapedCluster{
				{Text: "A", Advance: 4},
				{Text: "\u2067", Advance: 0},
				{Text: "א", Advance: 4},
				{Text: "ב", Advance: 4},
			},
			wantVisible: "Aבא",
			wantStarts:  []int{0, 1, 6, 4},
		},
		{
			name:      "unmatched LRI consumes remainder as LTR isolate",
			direction: "rtl",
			text:      "א\u2066AB",
			clusters: []ShapedCluster{
				{Text: "א", Advance: 4},
				{Text: "\u2066", Advance: 0},
				{Text: "A", Advance: 4},
				{Text: "B", Advance: 4},
			},
			wantVisible: "ABא",
			wantStarts:  []int{5, 6, 2, 0},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			style := TextStyle{FontSize: "10px", LineHeight: "12px", Direction: tc.direction, TextAlign: "left"}
			lines, err := BuildTextLines([]InlineTextItem{{
				Kind: InlineTextContent, Text: tc.text, Style: style, AllowSoftWrap: true,
			}}, 100, fixtureTextShaper{results: map[string]ShapedText{
				tc.text: {Clusters: tc.clusters, Ascent: 8, Descent: 2},
			}})
			if err != nil {
				t.Fatal(err)
			}
			if len(lines) != 1 {
				t.Fatalf("lines = %#v, want one line", lines)
			}
			var visualText string
			var spans []TextSourceSpan
			for _, fragment := range lines[0].Fragments {
				visualText += fragment.Text
				spans = append(spans, fragment.SourceSpans...)
			}
			var visible strings.Builder
			for _, r := range visualText {
				if r != 0x2066 && r != 0x2067 && r != 0x2069 {
					visible.WriteRune(r)
				}
			}
			if got := visible.String(); got != tc.wantVisible {
				t.Errorf("unmatched-isolate visible order = %q, want %q (full %q)", got, tc.wantVisible, visualText)
			}
			if len(spans) != len(tc.wantStarts) {
				t.Fatalf("unmatched-isolate spans = %#v, want %d clusters", spans, len(tc.wantStarts))
			}
			seen := make(map[int]bool, len(spans))
			for _, span := range spans {
				if seen[span.StartByte] {
					t.Errorf("source byte %d appears more than once", span.StartByte)
				}
				seen[span.StartByte] = true
			}
			for i, offset := range tc.wantStarts {
				if !seen[offset] {
					t.Errorf("original source byte %d missing from visual spans", offset)
				}
				if spans[i].StartByte != offset {
					t.Errorf("visual span %d starts at byte %d, want %d", i, spans[i].StartByte, offset)
				}
			}
			if tc.name == "unmatched LRI consumes remainder as LTR isolate" {
				for _, span := range spans {
					if (span.Text == "A" || span.Text == "B") && span.Direction != "ltr" {
						t.Errorf("LRI content cluster %q direction = %q, want ltr", span.Text, span.Direction)
					}
				}
			}
		})
	}
}

func TestBidiNumericSeparatorContextUsesWeakTypeRules(t *testing.T) {
	tests := []struct {
		name     string
		clusters []visualTextCluster
		index    int
		want     bool
	}{
		{"ES between European digits", []visualTextCluster{{text: "1"}, {text: "-"}, {text: "2"}}, 1, true},
		{"CS between European digits", []visualTextCluster{{text: "1"}, {text: ","}, {text: "2"}}, 1, true},
		{"CS between Arabic-Indic digits", []visualTextCluster{{text: "١"}, {text: ","}, {text: "٢"}}, 1, true},
		{"ET after European digits", []visualTextCluster{{text: "1"}, {text: "%"}}, 1, true},
		{"ET before European digits", []visualTextCluster{{text: "$"}, {text: "1"}}, 0, true},
		{"ES without numeric neighbors", []visualTextCluster{{text: "ب", direction: "rtl"}, {text: "-"}, {text: "ש", direction: "rtl"}}, 1, false},
		{"CS with mismatched numeric classes", []visualTextCluster{{text: "1"}, {text: ","}, {text: "٢"}}, 1, false},
		{"ET without European number", []visualTextCluster{{text: "١"}, {text: "%"}}, 1, false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := bidiClusterNumericSeparatorContext(tc.clusters, tc.index); got != tc.want {
				t.Fatalf("numeric separator context = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestBidiNumericClusterLevelUsesNearestStrongRTLNeighbors(t *testing.T) {
	clusters := []visualTextCluster{
		{text: "A", direction: "ltr"},
		{text: "ب", direction: "rtl"},
		{text: "1", direction: "ltr"},
		{text: "٢", direction: "ltr"},
		{text: "ש", direction: "rtl"},
		{text: "C", direction: "ltr"},
	}
	if got := bidiClusterStrongDirection("ب", "ltr"); got != "rtl" {
		t.Fatalf("Arabic strong direction = %q, want rtl", got)
	}
	if got := bidiClusterStrongDirection("ש", "ltr"); got != "rtl" {
		t.Fatalf("Hebrew strong direction = %q, want rtl", got)
	}
	if got := bidiClusterStrongDirection("12", "rtl"); got != "ltr" {
		t.Fatalf("numeric strong direction = %q, want ltr", got)
	}
	for _, fallback := range []string{"ltr", "rtl"} {
		for _, neutral := range []string{" ", ",", "(", ")", "\u2066", "\u2069"} {
			if got := bidiClusterStrongDirection(neutral, fallback); got != fallback {
				t.Errorf("neutral/control %q with fallback %q = %q", neutral, fallback, got)
			}
		}
	}
	for _, index := range []int{2, 3} {
		if !bidiClusterIsNumeric(clusters[index].text) {
			t.Errorf("cluster %q was not recognized as numeric", clusters[index].text)
		}
		if !bidiClusterHasRTLNeighbors(clusters, index) {
			t.Errorf("numeric cluster %q did not inherit its surrounding RTL context", clusters[index].text)
		}
	}
	if bidiClusterIsNumeric("1a") || bidiClusterIsNumeric("١.") {
		t.Fatal("mixed or punctuation-containing cluster was incorrectly classified as numeric")
	}
	blocked := []visualTextCluster{
		{text: "ب", direction: "rtl"},
		{text: "A", direction: "ltr"},
		{text: "1", direction: "ltr"},
		{text: "ש", direction: "rtl"},
	}
	if bidiClusterHasRTLNeighbors(blocked, 2) {
		t.Fatal("numeric cluster crossed an intervening LTR strong cluster")
	}
}

func TestBidiNumericRunFindsRTLNeighborsAcrossNumericSeparatorsInBothParagraphDirections(t *testing.T) {
	for _, baseRTL := range []bool{false, true} {
		clusters := []visualTextCluster{
			{text: "א", direction: "rtl"},
			{text: "1", direction: "ltr"},
			{text: ",", direction: "ltr"},
			{text: "2", direction: "ltr"},
			{text: "ב", direction: "rtl"},
		}
		for _, index := range []int{1, 2, 3} {
			if !bidiClusterHasRTLNeighbors(clusters, index) {
				t.Errorf("baseRTL=%v cluster %q did not see RTL neighbors across numeric run", baseRTL, clusters[index].text)
			}
		}
		order := bidiVisualClusterOrder(clusters, baseRTL, make([]int, len(clusters)))
		var got strings.Builder
		for _, index := range order {
			got.WriteString(clusters[index].text)
		}
		if want := "ב1,2א"; got.String() != want {
			t.Errorf("baseRTL=%v visual numeric run = %q, want %q", baseRTL, got.String(), want)
		}
	}
}

func TestBuildTextLinesPreservesFontVariationMetadata(t *testing.T) {
	font := &FontContainer{}
	coordinates := map[string]float64{"wght": 650, "opsz": 14}
	style := TextStyle{FontSize: "14px", LineHeight: "16px"}
	shaper := fixtureTextShaper{results: map[string]ShapedText{
		"A": {
			Clusters: []ShapedCluster{{
				Text: "A", Advance: 8, Font: font,
				VariationCoordinates: coordinates,
			}},
			Ascent: 11, Descent: 3,
		},
	}}
	lines, err := BuildTextLines([]InlineTextItem{{
		Kind: InlineTextContent, Text: "A", Style: style, AllowSoftWrap: true,
	}}, 100, shaper)
	if err != nil {
		t.Fatal(err)
	}
	if len(lines) != 1 || len(lines[0].Fragments) != 1 || len(lines[0].Fragments[0].SourceSpans) != 1 {
		t.Fatalf("unexpected text layout: %#v", lines)
	}
	span := lines[0].Fragments[0].SourceSpans[0]
	if span.Font != font || span.VariationCoordinates["wght"] != 650 || span.VariationCoordinates["opsz"] != 14 {
		t.Fatalf("layout span lost font instance metadata: %+v", span)
	}
	coordinates["wght"] = 400
	if span.VariationCoordinates["wght"] != 650 {
		t.Fatalf("layout span aliases mutable shaper coordinates: %#v", span.VariationCoordinates)
	}
	span.VariationCoordinates["opsz"] = 10
	if coordinates["opsz"] != 14 {
		t.Fatalf("layout span mutation escaped into shaper coordinates: %#v", coordinates)
	}
}

func TestBuildTextLinesResolvesEmLetterSpacingAgainstComputedFontSize(t *testing.T) {
	shaper := fixtureTextShaper{results: map[string]ShapedText{
		"abc": {Clusters: []ShapedCluster{
			{Text: "a", Advance: 4},
			{Text: "b", Advance: 5},
			{Text: "c", Advance: 6},
		}, Ascent: 8, Descent: 2},
	}}
	lines, err := BuildTextLines([]InlineTextItem{{
		Kind: InlineTextContent, Text: "abc",
		Style:         TextStyle{FontSize: "10px", LetterSpacing: "0.2em"},
		AllowSoftWrap: true,
	}}, 100, shaper)
	if err != nil {
		t.Fatal(err)
	}
	if len(lines) != 1 || lines[0].Width != 19 {
		t.Fatalf("em letter-spaced line width = %#v, want 19", lines)
	}
	spans := lines[0].Fragments[0].SourceSpans
	if len(spans) != 3 || spans[0].Width != 6 || spans[1].X != 6 || spans[1].Width != 7 || spans[2].X != 13 {
		t.Fatalf("em letter-spaced source spans = %#v, want resolved 2px spacing between clusters", spans)
	}
}

func TestBuildTextLinesResolvesEmWordSpacingAgainstComputedFontSize(t *testing.T) {
	shaper := fixtureTextShaper{results: map[string]ShapedText{
		"a b": {Clusters: []ShapedCluster{
			{Text: "a", Advance: 4},
			{Text: " ", Advance: 2},
			{Text: "b", Advance: 5},
		}, Ascent: 8, Descent: 2},
	}}
	lines, err := BuildTextLines([]InlineTextItem{{
		Kind: InlineTextContent, Text: "a b",
		Style:         TextStyle{FontSize: "10px", WordSpacing: "0.3em"},
		AllowSoftWrap: true,
	}}, 100, shaper)
	if err != nil {
		t.Fatal(err)
	}
	if len(lines) != 1 || lines[0].Width != 14 {
		t.Fatalf("em word-spaced line width = %#v, want 14", lines)
	}
}

func TestBuildTextLinesResolvesEmSpacingForZeroAndNegativeValues(t *testing.T) {
	t.Run("negative letter spacing", func(t *testing.T) {
		shaper := fixtureTextShaper{results: map[string]ShapedText{
			"ab": {Clusters: []ShapedCluster{{Text: "a", Advance: 5}, {Text: "b", Advance: 5}}, Ascent: 8, Descent: 2},
		}}
		lines, err := BuildTextLines([]InlineTextItem{{
			Kind: InlineTextContent, Text: "ab",
			Style:         TextStyle{FontSize: "10px", LetterSpacing: "-0.1em"},
			AllowSoftWrap: true,
		}}, 100, shaper)
		if err != nil {
			t.Fatal(err)
		}
		if len(lines) != 1 || lines[0].Width != 9 {
			t.Fatalf("negative em letter-spaced lines = %#v, want width 9", lines)
		}
	})

	t.Run("zero font size resolves em spacing to zero", func(t *testing.T) {
		shaper := fixtureTextShaper{results: map[string]ShapedText{
			"ab": {Clusters: []ShapedCluster{{Text: "a", Advance: 5}, {Text: "b", Advance: 5}}, Ascent: 8, Descent: 2},
		}}
		lines, err := BuildTextLines([]InlineTextItem{{
			Kind: InlineTextContent, Text: "ab",
			Style:         TextStyle{FontSize: "0px", LetterSpacing: "1em"},
			AllowSoftWrap: true,
		}}, 100, shaper)
		if err != nil {
			t.Fatal(err)
		}
		if len(lines) != 1 || lines[0].Width != 10 {
			t.Fatalf("zero-font-size em letter-spaced lines = %#v, want width 10", lines)
		}
	})
}
