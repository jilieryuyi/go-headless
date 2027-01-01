package goheadless

import (
	"reflect"
	"strings"
	"testing"
)

func textStyle(whiteSpace, color string) TextStyle {
	return TextStyle{WhiteSpace: whiteSpace, Color: color}
}

func TestFormatTextRunsCollapsesWhitespaceAcrossDOMBoundaries(t *testing.T) {
	runs := []TextRun{
		{Text: "alpha \t", Style: textStyle("normal", "red")},
		{Text: "\n beta", Style: textStyle("normal", "blue")},
	}
	got := FormatTextRuns(runs)
	want := []InlineTextItem{
		{Kind: InlineTextContent, Text: "alpha ", Style: textStyle("normal", "red"), AllowSoftWrap: true},
		{Kind: InlineTextContent, Text: "beta", Style: textStyle("normal", "blue"), AllowSoftWrap: true},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("FormatTextRuns() = %#v, want %#v", got, want)
	}
}

func TestFormatTextRunsPreservesPreWhitespaceAndBreaks(t *testing.T) {
	got := FormatTextRuns([]TextRun{{Text: "a  b\r\nc\fd", Style: textStyle("pre-wrap", "black")}})
	want := []InlineTextItem{
		{Kind: InlineTextContent, Text: "a  b", Style: textStyle("pre-wrap", "black"), AllowSoftWrap: true},
		{Kind: InlineTextHardBreak, Style: textStyle("pre-wrap", "black"), AllowSoftWrap: true},
		{Kind: InlineTextContent, Text: "c", Style: textStyle("pre-wrap", "black"), AllowSoftWrap: true},
		{Kind: InlineTextHardBreak, Style: textStyle("pre-wrap", "black"), AllowSoftWrap: true},
		{Kind: InlineTextContent, Text: "d", Style: textStyle("pre-wrap", "black"), AllowSoftWrap: true},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("FormatTextRuns() = %#v, want %#v", got, want)
	}
}

func TestFormatTextRunsPreLineKeepsBreaksButCollapsesSpaces(t *testing.T) {
	got := FormatTextRuns([]TextRun{{Text: "a \t b  \n c", Style: textStyle("pre-line", "black")}})
	want := []InlineTextItem{
		{Kind: InlineTextContent, Text: "a b", Style: textStyle("pre-line", "black"), AllowSoftWrap: true},
		{Kind: InlineTextHardBreak, Style: textStyle("pre-line", "black"), AllowSoftWrap: true},
		{Kind: InlineTextContent, Text: "c", Style: textStyle("pre-line", "black"), AllowSoftWrap: true},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("FormatTextRuns() = %#v, want %#v", got, want)
	}
}

func TestFormatTextRunsNoWrapDisablesSoftWrap(t *testing.T) {
	got := FormatTextRuns([]TextRun{{Text: "one two", Style: textStyle("nowrap", "black")}})
	if len(got) != 1 || got[0].Text != "one two" || got[0].AllowSoftWrap {
		t.Fatalf("nowrap items = %#v, want one unwrappable content item", got)
	}
}

func TestFormatTextRunsDoesNotCollapseNonBreakingSpace(t *testing.T) {
	got := FormatTextRuns([]TextRun{{Text: "a\u00a0b", Style: textStyle("normal", "black")}})
	if len(got) != 1 || got[0].Text != "a\u00a0b" {
		t.Fatalf("NBSP was treated as collapsible whitespace: %#v", got)
	}
}

func TestFormatTextRunsPreDisablesSoftWrap(t *testing.T) {
	got := FormatTextRuns([]TextRun{{Text: "a  b", Style: textStyle("pre", "black")}})
	if len(got) != 1 || got[0].Text != "a  b" || got[0].AllowSoftWrap {
		t.Fatalf("pre items = %#v, want preserved unwrappable content", got)
	}
}

func TestFormatTextRunsUnknownWhiteSpaceFallsBackToNormal(t *testing.T) {
	got := FormatTextRuns([]TextRun{{Text: "a  b", Style: textStyle("future-mode", "black")}})
	if len(got) != 1 || got[0].Text != "a b" || !got[0].AllowSoftWrap {
		t.Fatalf("unknown white-space items = %#v, want normal-mode fallback", got)
	}
}

func TestFormatTextRunsKeepsExplicitBRHardBreak(t *testing.T) {
	style := textStyle("normal", "black")
	got := FormatTextRuns([]TextRun{
		{Text: "first ", Style: style},
		{Style: style, HardBreak: true},
		{Text: "second", Style: style},
	})
	want := []InlineTextItem{
		{Kind: InlineTextContent, Text: "first", Style: style, AllowSoftWrap: true},
		{Kind: InlineTextHardBreak, Style: style, AllowSoftWrap: true},
		{Kind: InlineTextContent, Text: "second", Style: style, AllowSoftWrap: true},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("FormatTextRuns() = %#v, want %#v", got, want)
	}
}

func TestFormatTextRunsEmptyInput(t *testing.T) {
	if got := FormatTextRuns(nil); got != nil {
		t.Fatalf("empty input = %#v, want nil", got)
	}
}

func TestFormatTextRunsPreLineTrimsWhitespaceAtLineEdgesAcrossDOMBoundaries(t *testing.T) {
	style := textStyle("pre-line", "black")
	got := FormatTextRuns([]TextRun{
		{Text: "  alpha  ", Style: style},
		{Text: " \tbeta  \n  ", Style: style},
		{Text: " \tgamma  ", Style: style},
	})
	want := []InlineTextItem{
		{Kind: InlineTextContent, Text: "alpha beta", Style: style, AllowSoftWrap: true},
		{Kind: InlineTextHardBreak, Style: style, AllowSoftWrap: true},
		{Kind: InlineTextContent, Text: "gamma", Style: style, AllowSoftWrap: true},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("pre-line edge whitespace across DOM boundaries = %#v, want %#v", got, want)
	}
}

func TestFormatTextRunsPreLinePreservesConsecutiveSegmentBreaks(t *testing.T) {
	style := textStyle("pre-line", "black")
	got := FormatTextRuns([]TextRun{{
		Text:  "  alpha \t\r\n \t \n \f omega  ",
		Style: style,
	}})
	want := []InlineTextItem{
		{Kind: InlineTextContent, Text: "alpha", Style: style, AllowSoftWrap: true},
		{Kind: InlineTextHardBreak, Style: style, AllowSoftWrap: true},
		{Kind: InlineTextHardBreak, Style: style, AllowSoftWrap: true},
		{Kind: InlineTextHardBreak, Style: style, AllowSoftWrap: true},
		{Kind: InlineTextContent, Text: "omega", Style: style, AllowSoftWrap: true},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("pre-line consecutive segment breaks = %#v, want %#v", got, want)
	}
}

func TestFormatTextRunsBreakSpacesPreservesWhitespaceAndSegmentBreaks(t *testing.T) {
	style := textStyle("break-spaces", "black")
	got := FormatTextRuns([]TextRun{{
		Text:  "a  	b\n c",
		Style: style,
	}})
	want := []InlineTextItem{
		{Kind: InlineTextContent, Text: "a  	b", Style: style, AllowSoftWrap: true},
		{Kind: InlineTextHardBreak, Style: style, AllowSoftWrap: true},
		{Kind: InlineTextContent, Text: " c", Style: style, AllowSoftWrap: true},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("break-spaces should preserve spaces, tabs, and line-edge whitespace: got %#v, want %#v", got, want)
	}
}

func TestFormatTextRunsCoalescesAdjacentCompatibleDOMRuns(t *testing.T) {
	style := textStyle("normal", "black")
	got := FormatTextRuns([]TextRun{
		{Text: "A", Style: style},
		{Text: "V", Style: style},
	})
	want := []InlineTextItem{{
		Kind: InlineTextContent, Text: "AV", Style: style, AllowSoftWrap: true,
	}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("compatible adjacent DOM runs = %#v, want one shaping item %#v", got, want)
	}
}

func TestFormatTextRunsKeepsDifferentStylesAsSeparateItems(t *testing.T) {
	got := FormatTextRuns([]TextRun{
		{Text: "A", Style: textStyle("normal", "black")},
		{Text: "V", Style: textStyle("normal", "red")},
	})
	if len(got) != 2 || got[0].Text != "A" || got[1].Text != "V" {
		t.Fatalf("style-separated DOM runs = %#v, want two independent shaping items", got)
	}
}

func TestFormatTextRunsPreservesSourceRangesAcrossCollapsedDOMWhitespace(t *testing.T) {
	style := textStyle("normal", "black")
	got := FormatTextRuns([]TextRun{
		{Text: "A \t", Style: style, SourceNodeID: 11},
		{Text: "\nB", Style: style, SourceNodeID: 22},
	})
	if len(got) != 1 || got[0].Text != "A B" {
		t.Fatalf("normalized items = %#v, want one item containing A B", got)
	}
	want := []InlineTextSourceRange{
		{SourceNodeID: 11, SourceStartByte: 0, SourceEndByte: 1, TextStartByte: 0, TextEndByte: 1},
		{SourceNodeID: 11, SourceStartByte: 1, SourceEndByte: 2, TextStartByte: 1, TextEndByte: 2},
		{SourceNodeID: 11, SourceStartByte: 2, SourceEndByte: 3, TextStartByte: 1, TextEndByte: 2},
		{SourceNodeID: 22, SourceStartByte: 0, SourceEndByte: 1, TextStartByte: 1, TextEndByte: 2},
		{SourceNodeID: 22, SourceStartByte: 1, SourceEndByte: 2, TextStartByte: 2, TextEndByte: 3},
	}
	if !reflect.DeepEqual(got[0].SourceRanges, want) {
		t.Fatalf("source ranges = %#v, want %#v", got[0].SourceRanges, want)
	}
}

func TestFormatTextRunsMapsPreservedCRLFToOneHardBreak(t *testing.T) {
	style := textStyle("pre-wrap", "black")
	got := FormatTextRuns([]TextRun{{
		Text: "a\r\nb", Style: style, SourceNodeID: 7,
	}})
	if len(got) != 3 || got[0].Text != "a" || got[1].Kind != InlineTextHardBreak || got[2].Text != "b" {
		t.Fatalf("CRLF items = %#v, want content, one hard break, content", got)
	}
	want := []InlineTextSourceRange{{
		SourceNodeID: 7, SourceStartByte: 1, SourceEndByte: 3,
	}}
	if !reflect.DeepEqual(got[1].SourceRanges, want) {
		t.Fatalf("CRLF source range = %#v, want %#v", got[1].SourceRanges, want)
	}
}

func TestFormatTextRunsAppliesUnicodeTextTransform(t *testing.T) {
	tests := []struct {
		name, transform, input, want string
	}{
		{name: "uppercase expands sharp s", transform: "uppercase", input: "straße", want: "STRASSE"},
		{name: "lowercase", transform: "lowercase", input: "GO HEADLESS", want: "go headless"},
		{name: "capitalize words", transform: "capitalize", input: "hello-world 42go", want: "Hello-World 42go"},
		{name: "none preserves source", transform: "none", input: "MiXeD", want: "MiXeD"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			style := TextStyle{WhiteSpace: "normal", TextTransform: tt.transform}
			got := FormatTextRuns([]TextRun{{Text: tt.input, Style: style}})
			if len(got) != 1 || got[0].Text != tt.want {
				t.Fatalf("transformed text = %#v, want %q", got, tt.want)
			}
		})
	}
}

func TestFormatTextRunsTextTransformPreservesExpandedSourceMapping(t *testing.T) {
	style := TextStyle{WhiteSpace: "normal", TextTransform: "uppercase"}
	got := FormatTextRuns([]TextRun{{Text: "ß", Style: style, SourceNodeID: 9}})
	if len(got) != 1 || got[0].Text != "SS" {
		t.Fatalf("uppercase expansion = %#v, want one SS item", got)
	}
	want := []InlineTextSourceRange{{
		SourceNodeID: 9, SourceStartByte: 0, SourceEndByte: 2,
		TextStartByte: 0, TextEndByte: 2,
	}}
	if !reflect.DeepEqual(got[0].SourceRanges, want) {
		t.Fatalf("expanded source mapping = %#v, want %#v", got[0].SourceRanges, want)
	}
}

func TestFormatTextRunsTextTransformContinuesAcrossAdjacentDOMRuns(t *testing.T) {
	style := TextStyle{WhiteSpace: "normal", TextTransform: "capitalize"}
	got := FormatTextRuns([]TextRun{
		{Text: "hello-", Style: style},
		{Text: "world", Style: style},
	})
	if len(got) != 1 || got[0].Text != "Hello-World" {
		t.Fatalf("capitalized adjacent runs = %#v, want Hello-World", got)
	}
}

func TestFormatTextRunsTextTransformCapitalizesAfterWhitespace(t *testing.T) {
	style := TextStyle{WhiteSpace: "normal", TextTransform: "capitalize"}
	got := FormatTextRuns([]TextRun{{Text: "hello world\tfrom go", Style: style}})
	if len(got) != 1 || got[0].Text != "Hello World From Go" {
		t.Fatalf("capitalized whitespace-separated words = %#v, want Hello World From Go", got)
	}
}

func TestFormatTextRunsTextTransformCapitalizesAfterPreservedBreak(t *testing.T) {
	style := TextStyle{WhiteSpace: "pre-wrap", TextTransform: "capitalize"}
	got := FormatTextRuns([]TextRun{{Text: "first\nsecond", Style: style}})
	if len(got) != 3 || got[0].Text != "First" || got[1].Kind != InlineTextHardBreak || got[2].Text != "Second" {
		t.Fatalf("capitalized preserved lines = %#v, want First, hard break, Second", got)
	}
}

func TestTextStyleFromComputedIncludesTextTransform(t *testing.T) {
	style := textStyleFromComputed(map[string]string{
		"text-transform": "uppercase",
	})
	if style.TextTransform != "uppercase" {
		t.Fatalf("computed text-transform = %q, want uppercase", style.TextTransform)
	}
}

func TestFormatTextRunsLowercaseUsesContextSensitiveFinalSigma(t *testing.T) {
	style := TextStyle{WhiteSpace: "normal", TextTransform: "lowercase"}
	for _, tt := range []struct {
		input string
		want  string
	}{
		{input: "ΟΣ", want: "ος"},
		{input: "ΟΣΑ", want: "οσα"},
		{input: "AΣ'", want: "aς'"},
		{input: "AΣ.B", want: "aσ.b"},
		{input: "AΣ:B", want: "aσ:b"},
		{input: "AΣ·B", want: "aσ·b"},
		{input: "AΣʰB", want: "aσʰb"},
		{input: "AΣ˒B", want: "aσ˒b"},
		{input: "Σ", want: "σ"},
	} {
		got := FormatTextRuns([]TextRun{{Text: tt.input, Style: style}})
		if len(got) != 1 || got[0].Text != tt.want {
			t.Errorf("lowercase %q = %#v, want %q", tt.input, got, tt.want)
		}
	}
}

func TestFormatTextRunsLowercaseFinalSigmaAcrossCaseIgnorableDOMRuns(t *testing.T) {
	style := TextStyle{WhiteSpace: "normal", TextTransform: "lowercase"}
	for _, tt := range []struct {
		name string
		runs []TextRun
		want string
	}{
		{
			name: "combining mark between sigma and following letter",
			runs: []TextRun{{Text: "Ο", Style: style}, {Text: "Σ", Style: style}, {Text: "\u0301", Style: style}, {Text: "Α", Style: style}},
			want: "οσ\u0301α",
		},
		{
			name: "modifier letter between sigma and following letter",
			runs: []TextRun{{Text: "Ο", Style: style}, {Text: "Σ", Style: style}, {Text: "ʰ", Style: style}, {Text: "Α", Style: style}},
			want: "οσʰα",
		},
		{
			name: "modifier symbol between sigma and following letter",
			runs: []TextRun{{Text: "Ο", Style: style}, {Text: "Σ", Style: style}, {Text: "˒", Style: style}, {Text: "Α", Style: style}},
			want: "οσ˒α",
		},
		{
			name: "mark and format control before sigma",
			runs: []TextRun{{Text: "Ο", Style: style}, {Text: "\u0301\u200d", Style: style}, {Text: "Σ", Style: style}},
			want: "ο\u0301\u200dς",
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var got strings.Builder
			for _, item := range FormatTextRuns(tt.runs) {
				got.WriteString(item.Text)
			}
			if got.String() != tt.want {
				t.Fatalf("formatted text = %q, want %q", got.String(), tt.want)
			}
		})
	}
}

func TestFormatTextRunsLowercaseFinalSigmaUsesSourceAcrossTransformStyles(t *testing.T) {
	lower := TextStyle{WhiteSpace: "normal", TextTransform: "lowercase"}
	upper := TextStyle{WhiteSpace: "normal", TextTransform: "uppercase"}
	none := TextStyle{WhiteSpace: "normal", TextTransform: "none"}
	for _, tt := range []struct {
		name string
		runs []TextRun
		want string
	}{
		{
			name: "following uppercase run prevents final sigma",
			runs: []TextRun{{Text: "Ο", Style: lower}, {Text: "Σ", Style: lower}, {Text: "Α", Style: upper}},
			want: "οσΑ",
		},
		{
			name: "following untransformed run prevents final sigma",
			runs: []TextRun{{Text: "Ο", Style: lower}, {Text: "Σ", Style: lower}, {Text: "A", Style: none}},
			want: "οσA",
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var got strings.Builder
			for _, item := range FormatTextRuns(tt.runs) {
				got.WriteString(item.Text)
			}
			if got.String() != tt.want {
				t.Fatalf("formatted text = %q, want %q", got.String(), tt.want)
			}
		})
	}
}

func TestFormatTextRunsLowercaseFinalSigmaAcrossAdjacentDOMRuns(t *testing.T) {
	style := TextStyle{WhiteSpace: "normal", TextTransform: "lowercase"}
	for _, tt := range []struct {
		name string
		runs []TextRun
		want string
	}{
		{
			name: "sigma split from preceding cased character",
			runs: []TextRun{{Text: "Ο", Style: style}, {Text: "Σ", Style: style}},
			want: "ος",
		},
		{
			name: "sigma split from following cased character",
			runs: []TextRun{{Text: "Ο", Style: style}, {Text: "Σ", Style: style}, {Text: "Α", Style: style}},
			want: "οσα",
		},
		{
			name: "hard break resets casing context",
			runs: []TextRun{{Text: "Ο", Style: style}, {Style: style, HardBreak: true}, {Text: "Σ", Style: style}},
			want: "οσ",
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var got strings.Builder
			for _, item := range FormatTextRuns(tt.runs) {
				got.WriteString(item.Text)
			}
			if got.String() != tt.want {
				t.Fatalf("formatted text = %q, want %q", got.String(), tt.want)
			}
		})
	}
}

func TestFormatTextRunsTextTransformKeepsApostrophesInsideWords(t *testing.T) {
	style := TextStyle{WhiteSpace: "normal", TextTransform: "capitalize"}
	for _, tt := range []struct {
		input string
		want  string
	}{
		{input: "don't stop", want: "Don't Stop"},
		{input: "l'esprit d'accord", want: "L'esprit D'accord"},
		{input: "rock’n’roll", want: "Rock’n’roll"},
		{input: "hello-world", want: "Hello-World"},
	} {
		got := FormatTextRuns([]TextRun{{Text: tt.input, Style: style}})
		if len(got) != 1 || got[0].Text != tt.want {
			t.Errorf("capitalize %q = %#v, want %q", tt.input, got, tt.want)
		}
	}
}

func TestFormatTextRunsAppliesFullWidthTextTransform(t *testing.T) {
	style := TextStyle{WhiteSpace: "normal", TextTransform: "full-width"}
	for _, tt := range []struct {
		input string
		want  string
	}{
		{input: "Go 123!", want: "Ｇｏ　１２３！"},
		{input: "ｶﾀｶﾅ", want: "カタカナ"},
		{input: "漢字", want: "漢字"},
	} {
		got := FormatTextRuns([]TextRun{{Text: tt.input, Style: style}})
		if len(got) != 1 || got[0].Text != tt.want {
			t.Errorf("full-width %q = %#v, want %q", tt.input, got, tt.want)
		}
	}
}

func TestFormatTextRunsFullWidthTextTransformWidensCollapsedWhitespaceAcrossDOMRuns(t *testing.T) {
	style := TextStyle{WhiteSpace: "normal", TextTransform: "full-width"}
	got := FormatTextRuns([]TextRun{
		{Text: "Go ", Style: style, SourceNodeID: 1, SourceStartByte: 0},
		{Text: " ", Style: style, SourceNodeID: 2, SourceStartByte: 0},
		{Text: "123!", Style: style, SourceNodeID: 3, SourceStartByte: 0},
	})
	if len(got) != 1 || got[0].Text != "Ｇｏ　１２３！" {
		t.Fatalf("full-width collapsed whitespace = %#v, want one item with full-width space", got)
	}
	seenSources := make(map[int]bool)
	collapsedWhitespaceSources := 0
	for _, source := range got[0].SourceRanges {
		seenSources[source.SourceNodeID] = true
		isCollapsedWhitespace := (source.SourceNodeID == 1 && source.SourceStartByte == 2 && source.SourceEndByte == 3) ||
			(source.SourceNodeID == 2 && source.SourceStartByte == 0 && source.SourceEndByte == 1)
		if !isCollapsedWhitespace {
			continue
		}
		collapsedWhitespaceSources++
		if source.TextStartByte != 6 || source.TextEndByte != 9 {
			t.Errorf("collapsed whitespace source range = %#v, want [6,9)", source)
		}
	}
	if len(seenSources) != 3 {
		t.Errorf("source node IDs = %#v, want all three DOM sources", seenSources)
	}
	if collapsedWhitespaceSources != 2 {
		t.Errorf("collapsed whitespace source count = %d, want 2; ranges = %#v", collapsedWhitespaceSources, got[0].SourceRanges)
	}
}

func TestFormatTextRunsAppliesFullSizeKanaTextTransform(t *testing.T) {
	style := TextStyle{WhiteSpace: "normal", TextTransform: "full-size-kana"}
	for _, tc := range []struct {
		name, input, want string
	}{
		{"small hiragana", "ぁぃぅぇぉっゃゅょゎゕゖ", "あいうえおつやゆよわかけ"},
		{"small katakana", "ァィゥェォッャュョヮヵヶ", "アイウエオツヤユヨワカケ"},
		{"small katakana phonetic extensions", "ㇰㇱㇲㇳㇴㇵㇶㇷㇸㇹㇺㇻㇼㇽㇾㇿ", "クシストヌハヒフヘホムラリルレロ"},
		{"half-width small katakana", "ｧｨｩｪｫｯｬｭｮ", "アイウエオツヤユヨ"},
		{"preserves ordinary half-width katakana", "ｶﾀｶﾅｰ", "ｶﾀｶﾅｰ"},
		{"preserves half-width voiced kana sequence", "ｶﾞﾊﾟ", "ｶﾞﾊﾟ"},
		{"preserves full-size kana and unrelated text", "かなカナABC123", "かなカナABC123"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := FormatTextRuns([]TextRun{{Text: tc.input, Style: style}})
			if len(got) != 1 || got[0].Text != tc.want {
				t.Fatalf("full-size-kana(%q) = %#v, want %q", tc.input, got, tc.want)
			}
		})
	}
}

func TestFormatTextRunsFullSizeKanaPreservesAdjacentDOMSourceMapping(t *testing.T) {
	style := TextStyle{WhiteSpace: "normal", TextTransform: "full-size-kana"}
	got := FormatTextRuns([]TextRun{
		{Text: "ｧ", Style: style, SourceNodeID: 31, SourceStartByte: 4},
		{Text: "ゃ", Style: style, SourceNodeID: 32, SourceStartByte: 7},
		{Text: "ヵ", Style: style, SourceNodeID: 33, SourceStartByte: 9},
	})
	if len(got) != 1 || got[0].Text != "アやカ" {
		t.Fatalf("full-size-kana adjacent runs = %#v, want one item with アやカ", got)
	}
	want := []InlineTextSourceRange{
		{SourceNodeID: 31, SourceStartByte: 4, SourceEndByte: 7, TextStartByte: 0, TextEndByte: 3},
		{SourceNodeID: 32, SourceStartByte: 7, SourceEndByte: 10, TextStartByte: 3, TextEndByte: 6},
		{SourceNodeID: 33, SourceStartByte: 9, SourceEndByte: 12, TextStartByte: 6, TextEndByte: 9},
	}
	if !reflect.DeepEqual(got[0].SourceRanges, want) {
		t.Fatalf("full-size-kana source mapping = %#v, want %#v", got[0].SourceRanges, want)
	}
}

func TestFormatTextRunsMathAutoTransformsSingleCharacterTextNodes(t *testing.T) {
	style := TextStyle{WhiteSpace: "normal", TextTransform: "math-auto"}
	for _, tc := range []struct {
		name, input, want string
	}{
		{"latin lowercase", "x", "𝑥"},
		{"latin uppercase", "A", "𝐴"},
		{"special italic h", "h", "ℎ"},
		{"dotless i", "ı", "𝚤"},
		{"greek lowercase", "α", "𝛼"},
		{"greek final sigma", "ς", "𝜍"},
		{"greek variant theta", "ϑ", "𝜗"},
		{"nabla", "∇", "𝛻"},
		{"unmapped symbol", "∞", "∞"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := FormatTextRuns([]TextRun{{Text: tc.input, Style: style}})
			if len(got) != 1 || got[0].Text != tc.want {
				t.Fatalf("math-auto(%q) = %#v, want %q", tc.input, got, tc.want)
			}
		})
	}
}

func TestFormatTextRunsMathAutoDoesNotTransformMultiCharacterTextNodes(t *testing.T) {
	style := TextStyle{WhiteSpace: "normal", TextTransform: "math-auto"}
	for _, input := range []string{"x", "xy", "cos", "α"} {
		if input == "x" || input == "α" {
			continue
		}
		got := FormatTextRuns([]TextRun{{Text: input, Style: style}})
		if len(got) != 1 || got[0].Text != input {
			t.Errorf("math-auto multi-character node %q = %#v, want unchanged text", input, got)
		}
	}
}

func TestFormatTextRunsMathAutoAppliesPerAdjacentDOMTextNode(t *testing.T) {
	style := TextStyle{WhiteSpace: "normal", TextTransform: "math-auto"}
	got := FormatTextRuns([]TextRun{
		{Text: "x", Style: style, SourceNodeID: 1},
		{Text: "y", Style: style, SourceNodeID: 2},
	})
	if len(got) != 1 || got[0].Text != "𝑥𝑦" {
		t.Fatalf("math-auto adjacent single-character nodes = %#v, want one coalesced item 𝑥𝑦", got)
	}
	if len(got[0].SourceRanges) != 2 ||
		got[0].SourceRanges[0].TextStartByte != 0 || got[0].SourceRanges[0].TextEndByte != len("𝑥") ||
		got[0].SourceRanges[1].TextStartByte != len("𝑥") || got[0].SourceRanges[1].TextEndByte != len("𝑥𝑦") {
		t.Fatalf("math-auto source mapping = %#v, want separate expanded ranges", got[0].SourceRanges)
	}
}

func TestFormatTextRunsFullWidthTextTransformPreservesSourceMapping(t *testing.T) {
	style := TextStyle{WhiteSpace: "normal", TextTransform: "full-width"}
	got := FormatTextRuns([]TextRun{{Text: "A", Style: style, SourceNodeID: 17}})
	if len(got) != 1 || got[0].Text != "Ａ" {
		t.Fatalf("full-width text = %#v, want Ａ", got)
	}
	want := []InlineTextSourceRange{{
		SourceNodeID: 17, SourceStartByte: 0, SourceEndByte: 1,
		TextStartByte: 0, TextEndByte: len("Ａ"),
	}}
	if !reflect.DeepEqual(got[0].SourceRanges, want) {
		t.Fatalf("full-width source mapping = %#v, want %#v", got[0].SourceRanges, want)
	}
}
