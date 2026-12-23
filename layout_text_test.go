package goheadless

import (
	"strings"
	"testing"
)

func TestLayoutWithTextShaperAttachesMeasuredLinesToTextOnlyBlocks(t *testing.T) {
	doc, err := parseDocument(strings.NewReader("<!doctype html><html><head><style>html, body, p { margin: 0; } p { width: 30px; font-size: 10px; line-height: 12px; } em { font-weight: bold; }</style></head><body><p>ab<em>cd</em><br>ef</p></body></html>"))
	if err != nil {
		t.Fatal(err)
	}
	shaper := fixtureTextShaper{results: map[string]ShapedText{
		"ab": {Clusters: []ShapedCluster{{Text: "ab", Advance: 10}}, Ascent: 8, Descent: 2},
		"cd": {Clusters: []ShapedCluster{{Text: "cd", Advance: 10}}, Ascent: 8, Descent: 2},
		"ef": {Clusters: []ShapedCluster{{Text: "ef", Advance: 10}}, Ascent: 8, Descent: 2},
		"":   {Ascent: 8, Descent: 2},
	}}
	boxes, err := doc.LayoutWithTextShaper(100, 100, shaper)
	if err != nil {
		t.Fatal(err)
	}
	p := boxes[0].Children[0].Children[0]
	if p.TagName != "p" || len(p.TextLines) != 2 {
		t.Fatalf("paragraph text lines = %#v", p.TextLines)
	}
	if p.TextLines[0].Width != 20 || len(p.TextLines[0].Fragments) != 2 {
		t.Fatalf("first line geometry = %#v", p.TextLines[0])
	}
	if p.TextLines[1].Y != 12 || p.TextLines[1].Fragments[0].Text != "ef" {
		t.Fatalf("second line geometry = %#v", p.TextLines[1])
	}
	if p.TextLines[0].Fragments[0].Style.FontWeight == p.TextLines[0].Fragments[1].Style.FontWeight {
		t.Fatalf("nested inline style boundary was lost: %#v", p.TextLines[0].Fragments)
	}
}

func TestLayoutWithTextShaperDoesNotFlattenMixedBlockContent(t *testing.T) {
	doc, err := parseDocument(strings.NewReader("<html><body><div>before<section>inside</section>after</div></body></html>"))
	if err != nil {
		t.Fatal(err)
	}
	shaper := fixtureTextShaper{results: map[string]ShapedText{
		"inside": {Clusters: []ShapedCluster{{Text: "inside", Advance: 20}}, Ascent: 8, Descent: 2},
	}}
	boxes, err := doc.LayoutWithTextShaper(100, 100, shaper)
	if err != nil {
		t.Fatal(err)
	}
	div := boxes[0].Children[0].Children[0]
	section := div.Children[0]
	if len(div.TextLines) != 0 {
		t.Fatalf("mixed block parent must not flatten text around its block child: %#v", div.TextLines)
	}
	if len(section.TextLines) != 1 || section.TextLines[0].Fragments[0].Text != "inside" {
		t.Fatalf("child block text lines = %#v", section.TextLines)
	}
}

func TestLayoutWithTextShaperRejectsNilShaper(t *testing.T) {
	doc, err := parseDocument(strings.NewReader("<html><body></body></html>"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := doc.LayoutWithTextShaper(100, 100, nil); err == nil {
		t.Fatal("nil shaper should fail")
	}
}
