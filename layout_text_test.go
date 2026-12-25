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
		"before": {Clusters: []ShapedCluster{{Text: "before", Advance: 24}}, Ascent: 8, Descent: 2},
		"inside": {Clusters: []ShapedCluster{{Text: "inside", Advance: 20}}, Ascent: 8, Descent: 2},
		"after":  {Clusters: []ShapedCluster{{Text: "after", Advance: 20}}, Ascent: 8, Descent: 2},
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

func TestLayoutWithTextShaperInterleavesInlineGroupsAndBlockChildren(t *testing.T) {
	doc, err := parseDocument(strings.NewReader("<html><head><style>html,body,div,p{margin:0} p{height:10px}</style></head><body><div>before<p></p>after</div></body></html>"))
	if err != nil { t.Fatal(err) }
	shaper := fixtureTextShaper{results: map[string]ShapedText{
		"before": {Clusters: []ShapedCluster{{Text:"before", Advance:24}}, Ascent:8, Descent:2},
		"after": {Clusters: []ShapedCluster{{Text:"after", Advance:20}}, Ascent:8, Descent:2},
	}}
	boxes, err := doc.LayoutWithTextShaper(100,100,shaper)
	if err != nil { t.Fatal(err) }
	div := boxes[0].Children[0].Children[0]
	if len(div.InlineGroups)!=2 { t.Fatalf("inline groups = %#v", div.InlineGroups) }
	if len(div.Children)!=1 { t.Fatalf("block children = %#v", div.Children) }
	p := div.Children[0]
	if p.Content.Y < div.InlineGroups[0].Y+div.InlineGroups[0].Height {
		t.Fatalf("block child overlaps preceding inline group: p=%+v group=%+v",p,div.InlineGroups[0])
	}
	if div.Content.Height < div.InlineGroups[0].Height+div.InlineGroups[1].Height+p.Content.Height {
		t.Fatalf("parent height does not include inline groups: div=%+v groups=%+v",div,div.InlineGroups)
	}
	if div.InlineGroups[1].Y < p.Content.Y+p.Content.Height {
		t.Fatalf("following inline group overlaps block child: group=%+v p=%+v",div.InlineGroups[1],p)
	}
}

func TestLayoutWithTextShaperPropagatesHeightToLaterBlockSiblings(t *testing.T) {
	doc, err := parseDocument(strings.NewReader("<html><head><style>html,body,div,p{margin:0} p{height:10px}</style></head><body><div>before</div><p>later</p></body></html>"))
	if err != nil { t.Fatal(err) }
	shaper := fixtureTextShaper{results: map[string]ShapedText{
		"before": {Clusters: []ShapedCluster{{Text:"before", Advance:24}}, Ascent:8, Descent:2},
		"later": {Clusters: []ShapedCluster{{Text:"later", Advance:20}}, Ascent:8, Descent:2},
	}}
	boxes, err := doc.LayoutWithTextShaper(100,100,shaper)
	if err != nil { t.Fatal(err) }
	body := boxes[0].Children[0]
	div, p := body.Children[0], body.Children[1]
	if p.Content.Y < div.Content.Y+div.Content.Height {
		t.Fatalf("later sibling overlaps text-expanded block: div=%+v p=%+v", div, p)
	}
	if len(p.InlineGroups)!=1 || p.InlineGroups[0].Y != p.Content.Y {
		t.Fatalf("later sibling text geometry did not move with its box: p=%+v",p)
	}
	if body.Content.Height < div.Content.Height+p.Content.Height {
		t.Fatalf("body height did not absorb descendant flow growth: body=%+v div=%+v p=%+v",body,div,p)
	}
}

func TestLayoutWithTextShaperIgnoresWhitespaceOnlyFlowGroups(t *testing.T) {
	doc, err := parseDocument(strings.NewReader("<html><head><style>html,body,div,p{margin:0}</style></head><body><div> \n <p></p> \t </div></body></html>"))
	if err != nil { t.Fatal(err) }
	boxes, err := doc.LayoutWithTextShaper(100,100,fixtureTextShaper{results: map[string]ShapedText{}})
	if err != nil { t.Fatal(err) }
	div := boxes[0].Children[0].Children[0]
	if len(div.InlineGroups) != 0 {
		t.Fatalf("whitespace around block children must not create line boxes: %#v", div.InlineGroups)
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
