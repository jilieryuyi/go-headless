package goheadless

import (
	"math"
	"testing"
)

func TestValidateShapedTextAcceptsExactClustersAndMetrics(t *testing.T) {
	shaped := ShapedText{
		Clusters: []ShapedCluster{
			{Text: "fi", Advance: 7.25, BreakAfter: false},
			{Text: " ", Advance: 3, BreakAfter: true},
			{Text: "猫", Advance: 12, BreakAfter: true},
		},
		Ascent: 10, Descent: 3, LineGap: 2,
	}
	if err := ValidateShapedText("fi 猫", shaped); err != nil {
		t.Fatalf("ValidateShapedText() error = %v", err)
	}
}

func TestValidateShapedTextRejectsInvalidClustersAndMetrics(t *testing.T) {
	tests := []struct {
		name   string
		input  string
		shaped ShapedText
	}{
		{name: "text mismatch", input: "abc", shaped: ShapedText{Clusters: []ShapedCluster{{Text: "ab", Advance: 1}}}},
		{name: "empty cluster", input: "a", shaped: ShapedText{Clusters: []ShapedCluster{{Text: "", Advance: 1}}}},
		{name: "negative advance", input: "a", shaped: ShapedText{Clusters: []ShapedCluster{{Text: "a", Advance: -1}}}},
		{name: "nan advance", input: "a", shaped: ShapedText{Clusters: []ShapedCluster{{Text: "a", Advance: math.NaN()}}}},
		{name: "infinite ascent", input: "a", shaped: ShapedText{Clusters: []ShapedCluster{{Text: "a", Advance: 1}}, Ascent: math.Inf(1)}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := ValidateShapedText(tt.input, tt.shaped); err == nil {
				t.Fatal("ValidateShapedText() error = nil, want validation error")
			}
		})
	}
}

func TestResolveTextLineHeightNormalUsesFontMetrics(t *testing.T) {
	got, err := ResolveTextLineHeight(
		TextStyle{LineHeight: "normal"},
		ShapedText{
			Clusters: []ShapedCluster{{Text: "sample", Advance: 31}},
			Ascent: 9, Descent: 3, LineGap: 2,
		},
	)
	if err != nil {
		t.Fatal(err)
	}
	if got != 14 {
		t.Fatalf("line height = %v, want 14", got)
	}
}

func TestResolveTextLineHeightUnitlessMultipliesFontSize(t *testing.T) {
	got, err := ResolveTextLineHeight(
		TextStyle{FontSize: "16px", LineHeight: "1.5"},
		ShapedText{Ascent: 9, Descent: 3},
	)
	if err != nil {
		t.Fatal(err)
	}
	if got != 24 {
		t.Fatalf("line height = %v, want 24", got)
	}
}

func TestResolveTextLineHeightPXLength(t *testing.T) {
	got, err := ResolveTextLineHeight(TextStyle{LineHeight: "22px"}, ShapedText{})
	if err != nil {
		t.Fatal(err)
	}
	if got != 22 {
		t.Fatalf("line height = %v, want 22", got)
	}
}

func TestResolveTextLineHeightRejectsUnsupportedOrInvalidValues(t *testing.T) {
	tests := []TextStyle{
		{FontSize: "16px", LineHeight: "120%"},
		{FontSize: "1em", LineHeight: "1.5"},
		{FontSize: "16px", LineHeight: "-1"},
		{FontSize: "16px", LineHeight: "1e999"},
	}
	for _, style := range tests {
		if _, err := ResolveTextLineHeight(style, ShapedText{}); err == nil {
			t.Errorf("ResolveTextLineHeight(%#v) error = nil, want error", style)
		}
	}
}
