package goheadless

import (
	"reflect"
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
		{Kind: InlineTextContent, Text: "alpha", Style: textStyle("normal", "red"), AllowSoftWrap: true},
		{Kind: InlineTextContent, Text: " ", Style: textStyle("normal", "red"), AllowSoftWrap: true},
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
		{Kind: InlineTextContent, Text: "a", Style: textStyle("pre-line", "black"), AllowSoftWrap: true},
		{Kind: InlineTextContent, Text: " ", Style: textStyle("pre-line", "black"), AllowSoftWrap: true},
		{Kind: InlineTextContent, Text: "b", Style: textStyle("pre-line", "black"), AllowSoftWrap: true},
		{Kind: InlineTextHardBreak, Style: textStyle("pre-line", "black"), AllowSoftWrap: true},
		{Kind: InlineTextContent, Text: " ", Style: textStyle("pre-line", "black"), AllowSoftWrap: true},
		{Kind: InlineTextContent, Text: "c", Style: textStyle("pre-line", "black"), AllowSoftWrap: true},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("FormatTextRuns() = %#v, want %#v", got, want)
	}
}

func TestFormatTextRunsNoWrapDisablesSoftWrap(t *testing.T) {
	got := FormatTextRuns([]TextRun{{Text: "one two", Style: textStyle("nowrap", "black")}})
	if len(got) != 3 {
		t.Fatalf("items = %#v, want three content chunks", got)
	}
	for _, item := range got {
		if !item.AllowSoftWrap {
			continue
		}
		t.Fatalf("nowrap item allows soft wrapping: %#v", item)
	}
}

func TestFormatTextRunsDoesNotCollapseNonBreakingSpace(t *testing.T) {
	got := FormatTextRuns([]TextRun{{Text: "a\u00a0b", Style: textStyle("normal", "black")}})
	if len(got) != 1 || got[0].Text != "a\u00a0b" {
		t.Fatalf("NBSP was treated as collapsible whitespace: %#v", got)
	}
}

func TestFormatTextRunsEmptyInput(t *testing.T) {
	if got := FormatTextRuns(nil); got != nil {
		t.Fatalf("empty input = %#v, want nil", got)
	}
}
