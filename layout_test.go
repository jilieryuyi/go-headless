package goheadless

import (
	"fmt"
	"image"
	"math"
	"strings"
	"testing"
)

func TestDocumentBlockLayout(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<!doctype html><html><head><style>
		body { margin: 0; } .panel { width: 200px; padding-left: 10px; padding-right: 10px; margin-bottom: 5px; }
		.child { height: 30px; margin-top: 4px; }
	</style></head><body><div class="panel"><section class="child"></section></div><p style="height: 12px"></p></body></html>`))
	if err != nil { t.Fatal(err) }
	boxes, err := doc.Layout(800, 600)
	if err != nil { t.Fatal(err) }
	if len(boxes) != 1 || boxes[0].TagName != "html" { t.Fatalf("unexpected root layout: %#v", boxes) }
	body := boxes[0].Children[0]
	if body.TagName != "body" { t.Fatalf("body box = %q", body.TagName) }
	panel := body.Children[0]
	if panel.Content.Width != 200 || panel.PaddingLeft != 10 || panel.PaddingRight != 10 {
		t.Fatalf("panel geometry = %+v", panel)
	}
	if len(panel.Children) != 1 || panel.Children[0].Content.Height != 30 {
		t.Fatalf("child layout = %+v", panel.Children)
	}
	if got := body.Children[1].Content.Height; got != 12 { t.Fatalf("paragraph height = %v, want 12", got) }
}

func TestDisplayContentsFlattensNestedLayoutBoxes(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<!doctype html><html><head><style>
		html, body { margin: 0; }
		.contents { display: contents; direction: rtl; margin-top: 100px; padding: 20px; }
		.child { width: 700px; height: 10px; margin-left: auto; margin-right: auto; margin-bottom: 3px; }
		.last { height: 20px; margin-top: 5px; }
		.hidden { display: none; height: 999px; }
	</style></head><body>
		<div class="contents">
			<div class="child"></div>
			<section class="contents">
				<p class="last"></p>
				<div class="hidden"><div style="height: 500px"></div></div>
			</section>
		</div>
	</body></html>`))
	if err != nil {
		t.Fatal(err)
	}
	boxes, err := doc.Layout(640, 480)
	if err != nil {
		t.Fatal(err)
	}
	if len(boxes) != 1 || len(boxes[0].Children) != 1 {
		t.Fatalf("unexpected document/body boxes: %#v", boxes)
	}
	body := boxes[0].Children[0]
	if len(body.Children) != 2 {
		t.Fatalf("body should contain the two promoted block boxes, got %#v", body.Children)
	}
	if got := body.Children[0].TagName; got != "div" {
		t.Fatalf("first promoted box tag = %q, want div", got)
	}
	if got := body.Children[1].TagName; got != "p" {
		t.Fatalf("second promoted box tag = %q, want p", got)
	}
	if body.Children[0].Content.Height != 10 || body.Children[1].Content.Height != 20 {
		t.Fatalf("promoted child geometry = %#v", body.Children)
	}
	if body.Children[0].PaddingTop != 0 || body.Children[0].MarginTop != 0 {
		t.Fatalf("display: contents wrapper styles leaked onto child: %+v", body.Children[0])
	}
	// Inherited direction still follows the DOM parent even though the
	// generated layout box is promoted into the formatting parent's children.
	if body.Children[0].MarginLeft != -60 || body.Children[0].MarginRight != 0 {
		t.Fatalf("promoted child did not inherit RTL direction: margins left=%v right=%v", body.Children[0].MarginLeft, body.Children[0].MarginRight)
	}
	// The two promoted boxes are adjacent in the parent formatting context;
	// their vertical margins collapse as siblings despite the omitted wrappers.
	gotGap := body.Children[1].Content.Y - (body.Children[0].Content.Y + body.Children[0].Content.Height)
	if gotGap != 5 {
		t.Fatalf("promoted sibling margin gap = %v, want 5", gotGap)
	}
}

func TestDocumentLayoutSkipsAllInlineOuterDisplayRoots(t *testing.T) {
	displays := []string{
		"inline", "inline-block", "inline-table", "inline-flex", "inline-grid",
		"inline flow", "inline flow-root", "flow-root inline", "inline table", "inline flex", "inline grid", "inline ruby", "ruby inline", "inline list-item", "list-item inline",
	}
	for _, display := range displays {
		t.Run(display, func(t *testing.T) {
			source := fmt.Sprintf("<html style='display: %s'><body><div style='height: 20px'></div></body></html>", display)
			doc, err := parseDocument(strings.NewReader(source))
			if err != nil { t.Fatal(err) }
			boxes, err := doc.Layout(640, 480)
			if err != nil { t.Fatal(err) }
			if len(boxes) != 0 {
				t.Fatalf("Document.Layout returned %d root boxes for inline outer display %q; want none in block-only layout", len(boxes), display)
			}
		})
	}
}

func TestLayoutRejectsInvalidViewport(t *testing.T) {
	doc, err := parseDocument(strings.NewReader("<html><body></body></html>"))
	if err != nil { t.Fatal(err) }
	for _, dimensions := range [][2]int{{0, 1}, {1, 0}, {100000, 100000}} {
		if _, err := doc.Layout(dimensions[0], dimensions[1]); err == nil {
			t.Errorf("Layout(%d, %d) expected an error", dimensions[0], dimensions[1])
		}
	}
}

func TestPageLayoutUsesConfiguredViewport(t *testing.T) {
	browser, err := New(WithViewport(640, 480))
	if err != nil { t.Fatal(err) }
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil { t.Fatal(err) }
	page.document, err = parseDocument(strings.NewReader("<html><body><div style='height: 20px'></div></body></html>"))
	if err != nil { t.Fatal(err) }
	boxes, err := page.Layout()
	if err != nil { t.Fatal(err) }
	if len(boxes) != 1 || boxes[0].Content.Width != 640 {
		t.Fatalf("page layout did not use configured viewport: %#v", boxes)
	}
}

func TestBoxModelShorthandsAndSizing(t *testing.T) {
	source := "<html><head><style>.box { width: 200px; padding: 10px 20px; margin: 1px 2px 3px 4px; border: 2px solid black; box-sizing: border-box; }</style></head><body><div class='box'></div><div style='width: 50%; padding: 0'></div></body></html>"
	doc, err := parseDocument(strings.NewReader(source))
	if err != nil { t.Fatal(err) }
	boxes, err := doc.Layout(800, 600)
	if err != nil { t.Fatal(err) }
	body := boxes[0].Children[0]
	box := body.Children[0]
	if box.Content.Width != 156 { t.Fatalf("border-box content width = %v, want 156", box.Content.Width) }
	if box.PaddingTop != 10 || box.PaddingRight != 20 || box.PaddingBottom != 10 || box.PaddingLeft != 20 {
		t.Fatalf("padding shorthand expansion = %+v", box)
	}
	// The fixed border-box width over-constrains the LTR row. Per CSS 2.1,
	// the used right margin absorbs the remaining inline space.
	if box.MarginTop != 1 || box.MarginRight != 596 || box.MarginBottom != 3 || box.MarginLeft != 4 {
		t.Fatalf("used margins = %+v; want top=1 right=596 bottom=3 left=4", box)
	}
	if box.BorderTop != 2 || box.BorderRight != 2 || box.BorderBottom != 2 || box.BorderLeft != 2 {
		t.Fatalf("border shorthand expansion = %+v", box)
	}
	if got := body.Children[1].Content.Width; got != 400 { t.Fatalf("percentage width = %v, want 400", got) }
}

func TestCSSShorthandCascadeOrder(t *testing.T) {
	got := ParseInlineStyle("padding-left: 3px; padding: 8px; padding-left: 2px")
	if got["padding-left"] != "2px" || got["padding-top"] != "8px" {
		t.Fatalf("unexpected shorthand cascade: %#v", got)
	}
}

func TestLayoutNegativeMarginsAndWidthConstraints(t *testing.T) {
	source := `<html><head><style>
		.wrap { width: 400px; }
		.negative { width: 200px; margin-left: -12px; margin-top: -5px; margin-bottom: -7px; }
		.limited { width: 100%; min-width: 180px; max-width: 240px; }
		.percent-min { width: 100px; min-width: 60%; }
		.percent-max { width: 100%; max-width: 50%; }
		.border-box { box-sizing: border-box; width: 300px; min-width: 220px; max-width: 260px; padding: 10px; border: 2px solid; }
	</style></head><body><div class="wrap">
		<div class="negative"></div><div class="limited"></div><div class="percent-min"></div>
		<div class="percent-max"></div><div class="border-box"></div>
	</div></body></html>`
	doc, err := parseDocument(strings.NewReader(source))
	if err != nil { t.Fatal(err) }
	boxes, err := doc.Layout(800, 600)
	if err != nil { t.Fatal(err) }
	wrap := boxes[0].Children[0].Children[0]
	negative, limited := wrap.Children[0], wrap.Children[1]
	percentMin, percentMax, borderBox := wrap.Children[2], wrap.Children[3], wrap.Children[4]

	if negative.MarginLeft != -12 || negative.MarginTop != -5 || negative.MarginBottom != -7 {
		t.Fatalf("negative margins were not retained: %+v", negative)
	}
	if negative.Content.X != wrap.Content.X-12 || negative.Content.Y != wrap.Content.Y {
		t.Fatalf("negative margin positioning = %+v, wrap=%+v", negative, wrap)
	}
	if limited.Content.Width != 240 { t.Fatalf("max-width clamp = %v, want 240", limited.Content.Width) }
	if percentMin.Content.Width != 240 { t.Fatalf("percentage min-width = %v, want 240", percentMin.Content.Width) }
	if percentMax.Content.Width != 200 { t.Fatalf("percentage max-width = %v, want 200", percentMax.Content.Width) }
	if borderBox.Content.Width != 236 { t.Fatalf("border-box min/max content width = %v, want 236", borderBox.Content.Width) }
}


func TestLayoutPercentageHeightsRequireDefiniteContainingBlock(t *testing.T) {
	source := `<html><head><style>
		.fixed-parent { height: 400px; padding: 10px 0; }
		.percent-child { height: 50%; }
		.auto-parent .percent-child { height: 50%; }
	</style></head><body>
		<div class="fixed-parent"><div class="percent-child"></div></div>
		<div class="auto-parent"><div class="percent-child"></div></div>
	</body></html>`
	doc, err := parseDocument(strings.NewReader(source))
	if err != nil { t.Fatal(err) }
	boxes, err := doc.Layout(800, 600)
	if err != nil { t.Fatal(err) }
	body := boxes[0].Children[0]
	fixedParent, autoParent := body.Children[0], body.Children[1]
	if got := fixedParent.Children[0].Content.Height; got != 200 {
		t.Fatalf("percentage child height = %v, want 200", got)
	}
	if got := autoParent.Children[0].Content.Height; got != 0 {
		t.Fatalf("percentage height in auto-height parent = %v, want auto/content height 0", got)
	}
}

// Percentage min/max heights are ignored when the containing block height is indefinite.
func TestLayoutPercentageMinMaxHeightRequireDefiniteContainingBlock(t *testing.T) {
	tests := []struct {
		name  string
		style string
	}{
		{name: "percentage min-height", style: "min-height: 50%;"},
		{name: "percentage max-height", style: "max-height: 5%;"},
		{name: "min-height and max-height", style: "min-height: 50%; max-height: 5%;"},
		{name: "negative percentage min-height is invalid", style: "min-height: -50%;"},
		{name: "negative percentage max-height is invalid", style: "max-height: -5%;"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			source := `<html><head><style>
				html, body { margin: 0; }
				.box { ` + tc.style + ` }
				.child { height: 20px; }
			</style></head><body><div class="box"><div class="child"></div></div></body></html>`
			doc, err := parseDocument(strings.NewReader(source))
			if err != nil {
				t.Fatal(err)
			}
			boxes, err := doc.Layout(800, 600)
			if err != nil {
				t.Fatal(err)
			}
			if len(boxes) != 1 || len(boxes[0].Children) != 1 ||
				len(boxes[0].Children[0].Children) != 1 ||
				len(boxes[0].Children[0].Children[0].Children) != 1 {
				t.Fatalf("unexpected layout structure: %+v", boxes)
			}
			box := boxes[0].Children[0].Children[0]
			if got := box.Content.Height; got != 20 {
				t.Errorf("auto-height box content = %v, want 20; percentage constraints on an indefinite containing block must be ignored", got)
			}
			if got := box.Children[0].Content.Height; got != 20 {
				t.Errorf("child content height = %v, want 20", got)
			}
		})
	}
}

func TestLayoutMinMaxHeightAndBorderBox(t *testing.T) {
	source := `<html><head><style>
		.parent { height: 400px; }
		.percent-min { min-height: 60%; }
		.percent-max { height: 300px; max-height: 50%; }
		.border-box { box-sizing: border-box; height: 200px; min-height: 220px; padding: 10px 0; border: 2px solid; }
		.clamped { height: 300px; max-height: 180px; }
	</style></head><body><div class="parent">
		<div class="percent-min"></div><div class="percent-max"></div>
		<div class="border-box"></div><div class="clamped"></div>
	</div></body></html>`
	doc, err := parseDocument(strings.NewReader(source))
	if err != nil { t.Fatal(err) }
	boxes, err := doc.Layout(800, 600)
	if err != nil { t.Fatal(err) }
	parent := boxes[0].Children[0].Children[0]
	if got := parent.Children[0].Content.Height; got != 240 {
		t.Fatalf("percentage min-height = %v, want 240", got)
	}
	if got := parent.Children[1].Content.Height; got != 200 {
		t.Fatalf("percentage max-height = %v, want 200", got)
	}
	// 220px border-box minus 20px padding and 4px borders.
	if got := parent.Children[2].Content.Height; got != 196 {
		t.Fatalf("border-box min-height content size = %v, want 196", got)
	}
	if got := parent.Children[3].Content.Height; got != 180 {
		t.Fatalf("max-height clamp = %v, want 180", got)
	}
}


func TestLayoutAdjacentSiblingMarginCollapsing(t *testing.T) {
	source := `<html><head><style>
		.pair { height: 0; }
		.positive-a { height: 10px; margin-bottom: 20px; }
		.positive-b { height: 10px; margin-top: 30px; }
		.negative-a { height: 10px; margin-bottom: -10px; }
		.negative-b { height: 10px; margin-top: -20px; }
		.mixed-a { height: 10px; margin-bottom: 20px; }
		.mixed-b { height: 10px; margin-top: -8px; }
	</style></head><body><div class="pair">
		<div class="positive-a"></div><div class="positive-b"></div>
		<div class="negative-a"></div><div class="negative-b"></div>
		<div class="mixed-a"></div><div class="mixed-b"></div>
	</div></body></html>`
	doc, err := parseDocument(strings.NewReader(source))
	if err != nil { t.Fatal(err) }
	boxes, err := doc.Layout(800, 600)
	if err != nil { t.Fatal(err) }
	children := boxes[0].Children[0].Children[0].Children
	if got := children[1].Content.Y - (children[0].Content.Y + children[0].Content.Height); got != 30 {
		t.Fatalf("positive adjoining margins collapsed to %v, want 30", got)
	}
	if got := children[3].Content.Y - (children[2].Content.Y + children[2].Content.Height); got != -20 {
		t.Fatalf("negative adjoining margins collapsed to %v, want -20", got)
	}
	if got := children[5].Content.Y - (children[4].Content.Y + children[4].Content.Height); got != 12 {
		t.Fatalf("mixed adjoining margins collapsed to %v, want 12", got)
	}
}


func TestLayoutEmptyBlockMarginCollapsingBetweenSiblings(t *testing.T) {
	tests := []struct {
		name string
		before, emptyTop, emptyBottom, after string
		parentStyle string
		emptyStyle string
		want float64
		wantEmptyContentHeight float64
	}{
		{name: "positive", before: "10px", emptyTop: "20px", emptyBottom: "30px", after: "40px", want: 40},
		{name: "negative", before: "-10px", emptyTop: "-20px", emptyBottom: "-30px", after: "-40px", want: -40},
		{name: "mixed", before: "20px", emptyTop: "-10px", emptyBottom: "-5px", after: "5px", want: 10},
		{name: "zero percent min-height", before: "10px", emptyTop: "20px", emptyBottom: "30px", after: "40px", emptyStyle: "min-height: 0%;", want: 40},
		{name: "indefinite nonzero percent min-height", before: "10px", emptyTop: "20px", emptyBottom: "30px", after: "40px", parentStyle: "height: auto;", emptyStyle: "min-height: 50%;", want: 40},
		{name: "definite nonzero percent min-height prevents empty-through collapse", before: "10px", emptyTop: "20px", emptyBottom: "30px", after: "40px", parentStyle: "height: 200px;", emptyStyle: "min-height: 50%;", want: 160, wantEmptyContentHeight: 100},
		{name: "definite percentage min-height border-box subtracts vertical edges", before: "10px", emptyTop: "20px", emptyBottom: "30px", after: "40px", parentStyle: "height: 200px;", emptyStyle: "box-sizing: border-box; min-height: 50%; padding-top: 5px; padding-bottom: 5px; border-top-width: 2px; border-bottom-width: 2px;", want: 160, wantEmptyContentHeight: 86},
		{name: "definite percentage max-height border-box retains edges and blocks empty-through collapse", before: "10px", emptyTop: "20px", emptyBottom: "30px", after: "40px", parentStyle: "height: 200px;", emptyStyle: "box-sizing: border-box; max-height: 50%; padding-top: 5px; padding-bottom: 5px; border-top-width: 2px; border-bottom-width: 2px;", want: 74},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			source := `<html><head><style>
				.parent { ` + func() string { if tc.parentStyle != "" { return tc.parentStyle }; return "height: 0;" }() + ` }
				.before { height: 10px; margin-bottom: ` + tc.before + `; }
				.empty { ` + tc.emptyStyle + ` margin-top: ` + tc.emptyTop + `; margin-bottom: ` + tc.emptyBottom + `; }
				.after { height: 10px; margin-top: ` + tc.after + `; }
			</style></head><body><div class="parent"><div class="before"></div><div class="empty"></div><div class="after"></div></div></body></html>`
			doc, err := parseDocument(strings.NewReader(source))
			if err != nil { t.Fatal(err) }
			boxes, err := doc.Layout(800, 600)
			if err != nil { t.Fatal(err) }
			children := boxes[0].Children[0].Children[0].Children
			if len(children) != 3 { t.Fatalf("got %d child boxes, want 3", len(children)) }
			got := children[2].Content.Y - (children[0].Content.Y + children[0].Content.Height)
			if got != tc.want { t.Fatalf("collapsed gap = %v, want %v; empty box=%+v", got, tc.want, children[1]) }
			if got := children[1].Content.Height; got != tc.wantEmptyContentHeight {
				t.Errorf("empty block content height = %v, want %v", got, tc.wantEmptyContentHeight)
			}
		})
	}
}

func TestLayoutDisplayContentsPreservesEmptySiblingMarginCollapse(t *testing.T) {
	tests := []struct {
		name string
		contents string
		beforeMargin string
		emptyTop string
		emptyBottom string
		afterMargin string
		emptyStyle string
		want float64
		wantBoxes int
	}{
		{
			name: "empty contents wrapper contributes no margins",
			contents: `<div class="contents"></div>`,
			beforeMargin: "20px", afterMargin: "30px",
			want: 30,
			wantBoxes: 2,
		},
		{
			name: "promoted empty child contributes its margins",
			contents: `<div class="contents"><div class="empty"></div></div>`,
			beforeMargin: "20px", emptyTop: "40px", emptyBottom: "50px", afterMargin: "30px",
			want: 50,
			wantBoxes: 3,
		},
		{
			name: "nested contents carries positive empty-block margin strut",
			contents: `<div class="contents"><section class="contents"><article class="contents"><div class="empty"></div></article></section></div>`,
			beforeMargin: "20px", emptyTop: "40px", emptyBottom: "50px", afterMargin: "30px",
			want: 50,
			wantBoxes: 3,
		},
		{
			name: "nested contents carries negative empty-block margin strut",
			contents: `<div class="contents"><section class="contents"><article class="contents"><div class="empty"></div></article></section></div>`,
			beforeMargin: "-20px", emptyTop: "-40px", emptyBottom: "-50px", afterMargin: "-30px",
			want: -50,
			wantBoxes: 3,
		},
		{
			name: "nested contents carries mixed-sign empty-block margin strut",
			contents: `<div class="contents"><section class="contents"><article class="contents"><div class="empty"></div></article></section></div>`,
			beforeMargin: "20px", emptyTop: "-40px", emptyBottom: "50px", afterMargin: "-30px",
			want: 10,
			wantBoxes: 3,
		},
		{
			name: "nested contents keeps positive flow-root margins separate",
			contents: `<div class="contents"><section class="contents"><article class="contents"><div class="empty"></div></article></section></div>`,
			beforeMargin: "20px", emptyTop: "40px", emptyBottom: "50px", afterMargin: "30px",
			emptyStyle: "display: flow-root;",
			want: 90,
			wantBoxes: 3,
		},
		{
			name: "nested contents keeps negative flow-root margins separate",
			contents: `<div class="contents"><section class="contents"><article class="contents"><div class="empty"></div></article></section></div>`,
			beforeMargin: "-20px", emptyTop: "-40px", emptyBottom: "-50px", afterMargin: "-30px",
			emptyStyle: "display: flow-root;",
			want: -90,
			wantBoxes: 3,
		},
		{
			name: "nested contents keeps mixed-sign flow-root margins separate",
			contents: `<div class="contents"><section class="contents"><article class="contents"><div class="empty"></div></article></section></div>`,
			beforeMargin: "20px", emptyTop: "-40px", emptyBottom: "50px", afterMargin: "-30px",
			emptyStyle: "display: flow-root;",
			want: 0,
			wantBoxes: 3,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			source := `<html><head><style>
				html, body { margin: 0; }
				.parent { height: 0; }
				.before { height: 10px; margin-bottom: ` + tc.beforeMargin + `; }
				.contents { display: contents; margin-top: 900px; margin-bottom: 900px; padding: 40px; }
				.empty { ` + tc.emptyStyle + ` margin-top: ` + tc.emptyTop + `; margin-bottom: ` + tc.emptyBottom + `; }
				.after { height: 10px; margin-top: ` + tc.afterMargin + `; }
			</style></head><body><div class="parent">
				<div class="before"></div>` + tc.contents + `<div class="after"></div>
			</div></body></html>`
			doc, err := parseDocument(strings.NewReader(source))
			if err != nil { t.Fatal(err) }
			boxes, err := doc.Layout(800, 600)
			if err != nil { t.Fatal(err) }
			children := boxes[0].Children[0].Children[0].Children
			if len(children) != tc.wantBoxes {
				t.Fatalf("got %d child boxes, want %d: %#v", len(children), tc.wantBoxes, children)
			}
			last := children[len(children)-1]
			got := last.Content.Y - (children[0].Content.Y + children[0].Content.Height)
			if got != tc.want {
				t.Fatalf("collapsed gap = %v, want %v; children=%#v", got, tc.want, children)
			}
		})
	}
}

func TestLayoutListItemFlowPreservesEmptySiblingMarginStrut(t *testing.T) {
	displays := []string{
		"block flow list-item",
		"block list-item flow",
		"flow block list-item",
		"flow list-item block",
		"list-item block flow",
		"list-item flow block",
	}
	tests := []struct {
		name string
		before, top, bottom, after string
		want float64
	}{
		{name: "positive margins", before: "10px", top: "20px", bottom: "30px", after: "40px", want: 40},
		{name: "negative margins", before: "-10px", top: "-20px", bottom: "-30px", after: "-40px", want: -40},
		{name: "mixed signed margins", before: "20px", top: "-10px", bottom: "-5px", after: "5px", want: 10},
	}
	for _, display := range displays {
		for _, tc := range tests {
			t.Run(display+"/"+tc.name, func(t *testing.T) {
				source := `<html><head><style>
					body { margin: 0; }
					.parent { height: 0; }
					.before { height: 10px; margin-bottom: BEFORE; }
					.empty { display: DISPLAY; margin-top: TOP; margin-bottom: BOTTOM; }
					.after { height: 10px; margin-top: AFTER; }
				</style></head><body><div class="parent">
					<div class="before"></div><div class="empty"></div><div class="after"></div>
				</div></body></html>`
				for old, value := range map[string]string{
					"DISPLAY": display, "BEFORE": tc.before, "TOP": tc.top,
					"BOTTOM": tc.bottom, "AFTER": tc.after,
				} {
					source = strings.ReplaceAll(source, old, value)
				}
				doc, err := parseDocument(strings.NewReader(source))
				if err != nil { t.Fatal(err) }
				boxes, err := doc.Layout(800, 600)
				if err != nil { t.Fatal(err) }
				children := boxes[0].Children[0].Children[0].Children
				if len(children) != 3 {
					t.Fatalf("got %d child boxes, want 3", len(children))
				}
				got := children[2].Content.Y - (children[0].Content.Y + children[0].Content.Height)
				if got != tc.want {
					t.Fatalf("collapsed gap = %v, want %v; empty list-item=%+v", got, tc.want, children[1])
				}
			})
		}
	}
}

func TestLayoutNestedEmptyListItemFlowJoinsAncestorMarginStrut(t *testing.T) {
	displays := []string{
		"block flow list-item",
		"block list-item flow",
		"flow block list-item",
		"flow list-item block",
		"list-item block flow",
		"list-item flow block",
	}
	tests := []struct {
		name string
		before, outerTop, itemTop, itemBottom, outerBottom, after string
		want float64
	}{
		{name: "positive ancestor chain", before: "10px", outerTop: "20px", itemTop: "30px", itemBottom: "40px", outerBottom: "50px", after: "15px", want: 50},
		{name: "negative ancestor chain", before: "-10px", outerTop: "-20px", itemTop: "-30px", itemBottom: "-40px", outerBottom: "-50px", after: "-15px", want: -50},
		{name: "mixed signed ancestor chain", before: "20px", outerTop: "-10px", itemTop: "35px", itemBottom: "-25px", outerBottom: "8px", after: "-5px", want: 10},
	}
	for _, display := range displays {
		for _, tc := range tests {
			t.Run(display+"/"+tc.name, func(t *testing.T) {
				source := `<html><head><style>
					body { margin: 0; }
					.parent { height: 0; }
					.before { height: 10px; margin-bottom: BEFORE; }
					.outer { margin-top: OUTER_TOP; margin-bottom: OUTER_BOTTOM; }
					.item { display: DISPLAY; margin-top: ITEM_TOP; margin-bottom: ITEM_BOTTOM; }
					.after { height: 10px; margin-top: AFTER; }
				</style></head><body><div class="parent">
					<div class="before"></div><div class="outer"><div class="item"></div></div><div class="after"></div>
				</div></body></html>`
				for old, value := range map[string]string{
					"DISPLAY": display, "BEFORE": tc.before, "OUTER_TOP": tc.outerTop,
					"ITEM_TOP": tc.itemTop, "ITEM_BOTTOM": tc.itemBottom,
					"OUTER_BOTTOM": tc.outerBottom, "AFTER": tc.after,
				} {
					source = strings.ReplaceAll(source, old, value)
				}
				doc, err := parseDocument(strings.NewReader(source))
				if err != nil { t.Fatal(err) }
				boxes, err := doc.Layout(800, 600)
				if err != nil { t.Fatal(err) }
				children := boxes[0].Children[0].Children[0].Children
				if len(children) != 3 || len(children[1].Children) != 1 {
					t.Fatalf("unexpected nested empty list-item structure: %+v", children)
				}
				before, outer, after := children[0], children[1], children[2]
				if outer.Content.Height != 0 || outer.Children[0].Content.Height != 0 {
					t.Fatalf("expected empty ancestor/list-item boxes, outer=%+v item=%+v", outer, outer.Children[0])
				}
				got := after.Content.Y - (before.Content.Y + before.Content.Height)
				if got != tc.want {
					t.Fatalf("nested empty list-item margin strut gap = %v, want %v; before=%+v outer=%+v item=%+v after=%+v",
						got, tc.want, before, outer, outer.Children[0], after)
				}
			})
		}
	}
}

func TestLayoutEmptyBlockMarginDoesNotCollapseThroughPaddingOrContent(t *testing.T) {
	source := `<html><head><style>
		.parent { height: 0; }
		.before { height: 10px; margin-bottom: 10px; }
		.padded { padding-top: 1px; margin-top: 20px; margin-bottom: 30px; }
		.content { margin-top: 20px; margin-bottom: 30px; }
		.after { height: 10px; margin-top: 40px; }
	</style></head><body><div class="parent">
		<div class="before"></div><div class="padded"></div><div class="content">x</div><div class="after"></div>
	</div></body></html>`
	doc, err := parseDocument(strings.NewReader(source))
	if err != nil { t.Fatal(err) }
	boxes, err := doc.Layout(800, 600)
	if err != nil { t.Fatal(err) }
	children := boxes[0].Children[0].Children[0].Children
	if got := children[1].Content.Y - (children[0].Content.Y + children[0].Content.Height); got != 21 {
		t.Fatalf("padding boundary gap = %v, want 21", got)
	}
	if got := children[2].Content.Y - (children[1].Content.Y + children[1].Content.Height + children[1].PaddingBottom + children[1].BorderBottom); got != 30 {
		t.Fatalf("non-empty content top margin gap = %v, want 30", got)
	}
}


func TestLayoutConsecutiveEmptyBlocksPreserveMarginStrut(t *testing.T) {
	tests := []struct {
		name string
		margins [5]string
		want float64
	}{
		{name: "positive chain", margins: [5]string{"10px", "20px", "30px", "40px", "50px"}, want: 50},
		{name: "negative chain", margins: [5]string{"-10px", "-20px", "-30px", "-40px", "-50px"}, want: -50},
		{name: "mixed chain", margins: [5]string{"20px", "-10px", "35px", "-5px", "8px"}, want: 25},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			source := `<html><head><style>
				.parent { height: 0; }
				.before { height: 10px; margin-bottom: ` + tc.margins[0] + `; }
				.empty-a { margin-top: ` + tc.margins[1] + `; margin-bottom: ` + tc.margins[2] + `; }
				.empty-b { margin-top: ` + tc.margins[3] + `; margin-bottom: ` + tc.margins[4] + `; }
				.after { height: 10px; }
			</style></head><body><div class="parent">
				<div class="before"></div><div class="empty-a"></div><div class="empty-b"></div><div class="after"></div>
			</div></body></html>`
			doc, err := parseDocument(strings.NewReader(source))
			if err != nil { t.Fatal(err) }
			boxes, err := doc.Layout(800, 600)
			if err != nil { t.Fatal(err) }
			children := boxes[0].Children[0].Children[0].Children
			if len(children) != 4 { t.Fatalf("got %d child boxes, want 4", len(children)) }
			got := children[3].Content.Y - (children[0].Content.Y + children[0].Content.Height)
			if got != tc.want {
				t.Fatalf("consecutive empty-block margin chain = %v, want %v; empty boxes=%+v", got, tc.want, children[1:3])
			}
		})
	}
}


func TestLayoutParentFirstChildTopMarginCollapsing(t *testing.T) {
	tests := []struct {
		name string
		parentMargin string
		childMargin string
		want float64
	}{
		{name: "positive", parentMargin: "20px", childMargin: "30px", want: 30},
		{name: "negative", parentMargin: "-10px", childMargin: "-20px", want: -20},
		{name: "mixed", parentMargin: "20px", childMargin: "-8px", want: 12},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			source := `<html><head><style>
				body { margin: 0; }
				.parent { margin-top: ` + tc.parentMargin + `; }
				.child { height: 10px; margin-top: ` + tc.childMargin + `; }
			</style></head><body><div class="parent"><div class="child"></div></div></body></html>`
			doc, err := parseDocument(strings.NewReader(source))
			if err != nil { t.Fatal(err) }
			boxes, err := doc.Layout(800, 600)
			if err != nil { t.Fatal(err) }
			parent := boxes[0].Children[0].Children[0]
			if len(parent.Children) != 1 { t.Fatalf("parent children = %d, want 1", len(parent.Children)) }
			child := parent.Children[0]
			if got := parent.Content.Y; got != tc.want {
				t.Fatalf("collapsed parent content Y = %v, want %v", got, tc.want)
			}
			if got := child.Content.Y; got != parent.Content.Y {
				t.Fatalf("first child content Y = %v, parent content Y = %v; margins should collapse", got, parent.Content.Y)
			}
		})
	}
}

func TestLayoutParentFirstChildTopMarginCollapseBlockedByPaddingOrBorder(t *testing.T) {
	tests := []struct {
		name string
		edge string
		wantOffset float64
	}{
		{name: "padding", edge: "padding-top: 1px;", wantOffset: 30},
		{name: "border", edge: "border-top-width: 1px;", wantOffset: 30},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			source := `<html><head><style>
				body { margin: 0; }
				.parent { margin-top: 20px; ` + tc.edge + ` }
				.child { height: 10px; margin-top: 30px; }
			</style></head><body><div class="parent"><div class="child"></div></div></body></html>`
			doc, err := parseDocument(strings.NewReader(source))
			if err != nil { t.Fatal(err) }
			boxes, err := doc.Layout(800, 600)
			if err != nil { t.Fatal(err) }
			parent := boxes[0].Children[0].Children[0]
			child := parent.Children[0]
			got := child.Content.Y - parent.Content.Y
			if got != tc.wantOffset {
				t.Fatalf("child-to-parent content offset = %v, want %v; parent=%+v child=%+v", got, tc.wantOffset, parent, child)
			}
		})
	}
}


func TestLayoutParentFirstChildTopMarginCollapseBlockedByInlineContent(t *testing.T) {
	source := `<html><head><style>
		body { margin: 0; }
		.parent { margin-top: 20px; }
		.child { height: 10px; margin-top: 30px; }
	</style></head><body><div class="parent">preceding text<div class="child"></div></div></body></html>`
	doc, err := parseDocument(strings.NewReader(source))
	if err != nil { t.Fatal(err) }
	boxes, err := doc.Layout(800, 600)
	if err != nil { t.Fatal(err) }
	parent := boxes[0].Children[0].Children[0]
	child := parent.Children[0]
	if parent.Content.Y != 20 {
		t.Fatalf("parent content Y with preceding inline text = %v, want 20", parent.Content.Y)
	}
	if got := child.Content.Y - parent.Content.Y; got != 30 {
		t.Fatalf("child top margin was not retained across inline-content barrier: %v, want 30", got)
	}
}


func TestLayoutParentFirstChildTopCollapseKeepsFollowingSiblingPosition(t *testing.T) {
	source := `<html><head><style>
		body { margin: 0; }
		.parent { margin-top: 20px; margin-bottom: 0; }
		.child { height: 10px; margin-top: 30px; }
		.next { height: 5px; margin-top: 5px; }
	</style></head><body><div class="parent"><div class="child"></div></div><div class="next"></div></body></html>`
	doc, err := parseDocument(strings.NewReader(source))
	if err != nil { t.Fatal(err) }
	boxes, err := doc.Layout(800, 600)
	if err != nil { t.Fatal(err) }
	body := boxes[0].Children[0]
	if len(body.Children) != 2 { t.Fatalf("body children = %d, want 2", len(body.Children)) }
	parent, next := body.Children[0], body.Children[1]
	if got := parent.Content.Y; got != 30 {
		t.Fatalf("parent top after collapse = %v, want 30", got)
	}
	if got := next.Content.Y; got != 45 {
		t.Fatalf("following sibling Y = %v, want 45", got)
	}
}


func TestLayoutParentLastChildBottomMarginCollapsing(t *testing.T) {
	tests := []struct {
		name string
		parentMargin string
		childMargin string
		wantHeight float64
		wantMargin float64
		wantNextY float64
	}{
		{name: "positive", parentMargin: "20px", childMargin: "30px", wantHeight: 10, wantMargin: 30, wantNextY: 40},
		{name: "negative", parentMargin: "-10px", childMargin: "-20px", wantHeight: 10, wantMargin: -20, wantNextY: -5},
		{name: "mixed", parentMargin: "20px", childMargin: "-8px", wantHeight: 10, wantMargin: 12, wantNextY: 22},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			source := `<html><head><style>
				body { margin: 0; }
				.parent { margin-bottom: ` + tc.parentMargin + `; }
				.child { height: 10px; margin-bottom: ` + tc.childMargin + `; }
				.next { height: 5px; margin-top: 5px; }
			</style></head><body><div class="parent"><div class="child"></div></div><div class="next"></div></body></html>`
			doc, err := parseDocument(strings.NewReader(source))
			if err != nil { t.Fatal(err) }
			boxes, err := doc.Layout(800, 600)
			if err != nil { t.Fatal(err) }
			body := boxes[0].Children[0]
			parent, next := body.Children[0], body.Children[1]
			if got := parent.Content.Height; got != tc.wantHeight {
				t.Fatalf("parent content height = %v, want %v", got, tc.wantHeight)
			}
			if got := parent.MarginBottom; got != tc.wantMargin {
				t.Fatalf("collapsed parent bottom margin = %v, want %v", got, tc.wantMargin)
			}
			if got := next.Content.Y; got != tc.wantNextY {
				t.Fatalf("following sibling Y = %v, want %v", got, tc.wantNextY)
			}
		})
	}
}

func TestLayoutParentLastChildBottomMarginCollapseBarriers(t *testing.T) {
	tests := []struct {
		name string
		rootStyle string
		parentStyle string
		wantHeight float64
		wantMargin float64
		wantNextY float64
	}{
		{name: "bottom padding", parentStyle: "padding-bottom: 1px;", wantHeight: 40, wantMargin: 20, wantNextY: 61},
		{name: "bottom border", parentStyle: "border-bottom-width: 1px;", wantHeight: 40, wantMargin: 20, wantNextY: 61},
		{name: "fixed height", parentStyle: "height: 50px;", wantHeight: 50, wantMargin: 20, wantNextY: 70},
		{name: "nonzero min height", parentStyle: "min-height: 50px;", wantHeight: 50, wantMargin: 20, wantNextY: 70},
		{name: "max height does not block bottom margin collapse", parentStyle: "max-height: 50px;", wantHeight: 10, wantMargin: 30, wantNextY: 40},
		{name: "auto min height with non-clamping max height allows bottom margin collapse", parentStyle: "min-height: auto; max-height: 50px;", wantHeight: 10, wantMargin: 30, wantNextY: 40},
		{name: "indefinite percentage max height behaves as none", parentStyle: "max-height: 50%;", wantHeight: 10, wantMargin: 30, wantNextY: 40},
		{name: "definite percentage max height does not block bottom margin collapse", rootStyle: "html, body { height: 200px; margin: 0; }", parentStyle: "max-height: 50%;", wantHeight: 10, wantMargin: 30, wantNextY: 40},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			source := `<html><head><style>
				` + tc.rootStyle + `
				body { margin: 0; }
				.parent { margin-bottom: 20px; ` + tc.parentStyle + ` }
				.child { height: 10px; margin-bottom: 30px; }
				.next { height: 5px; margin-top: 5px; }
			</style></head><body><div class="parent"><div class="child"></div></div><div class="next"></div></body></html>`
			doc, err := parseDocument(strings.NewReader(source))
			if err != nil { t.Fatal(err) }
			boxes, err := doc.Layout(800, 600)
			if err != nil { t.Fatal(err) }
			body := boxes[0].Children[0]
			parent, next := body.Children[0], body.Children[1]
			if got := parent.Content.Height; got != tc.wantHeight {
				t.Fatalf("parent content height = %v, want %v", got, tc.wantHeight)
			}
			if got := parent.MarginBottom; got != tc.wantMargin {
				t.Fatalf("parent bottom margin = %v, want %v", got, tc.wantMargin)
			}
			if got := next.Content.Y; got != tc.wantNextY {
				t.Fatalf("following sibling Y = %v, want %v", got, tc.wantNextY)
			}
		})
	}
}

func TestLayoutParentLastChildBottomMarginCollapseBlockedByInlineContent(t *testing.T) {
	source := `<html><head><style>
		body { margin: 0; }
		.parent { margin-bottom: 20px; }
		.child { height: 10px; margin-bottom: 30px; }
		.next { height: 5px; margin-top: 5px; }
	</style></head><body><div class="parent"><div class="child"></div>trailing text</div><div class="next"></div></body></html>`
	doc, err := parseDocument(strings.NewReader(source))
	if err != nil { t.Fatal(err) }
	boxes, err := doc.Layout(800, 600)
	if err != nil { t.Fatal(err) }
	body := boxes[0].Children[0]
	parent, next := body.Children[0], body.Children[1]
	if parent.MarginBottom != 20 {
		t.Fatalf("parent bottom margin with trailing inline content = %v, want 20", parent.MarginBottom)
	}
	if next.Content.Y != 60 {
		t.Fatalf("following sibling Y with trailing inline content = %v, want 60", next.Content.Y)
	}
}


func TestLayoutParentLastChildBottomMarginCollapseAllowsZeroMinHeight(t *testing.T) {
	source := `<html><head><style>
		body { margin: 0; }
		.parent { min-height: 0px; margin-bottom: 20px; }
		.child { height: 10px; margin-bottom: 30px; }
		.next { height: 5px; margin-top: 5px; }
	</style></head><body><div class="parent"><div class="child"></div></div><div class="next"></div></body></html>`
	doc, err := parseDocument(strings.NewReader(source))
	if err != nil { t.Fatal(err) }
	boxes, err := doc.Layout(800, 600)
	if err != nil { t.Fatal(err) }
	body := boxes[0].Children[0]
	parent, next := body.Children[0], body.Children[1]
	if parent.Content.Height != 10 || parent.MarginBottom != 30 || next.Content.Y != 40 {
		t.Fatalf("zero min-height should allow collapse: parent=%+v next=%+v", parent, next)
	}
}


func TestLayoutNestedEmptyBlocksPreserveMarginStrut(t *testing.T) {
	tests := []struct {
		name string
		beforeMargin string
		innerMargin string
		afterMargin string
		wantGap float64
	}{
		{name: "positive chain", beforeMargin: "10px", innerMargin: "30px", afterMargin: "40px", wantGap: 40},
		{name: "negative chain", beforeMargin: "-10px", innerMargin: "-20px", afterMargin: "-40px", wantGap: -40},
		{name: "mixed chain", beforeMargin: "20px", innerMargin: "-10px", afterMargin: "5px", wantGap: 10},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			source := `<html><head><style>
				body { margin: 0; }
				.flow { height: 0; }
				.before { height: 10px; margin-bottom: ` + tc.beforeMargin + `; }
				.outer { margin: 0; }
				.inner { margin: 0 0 ` + tc.innerMargin + `; }
				.after { height: 10px; margin-top: ` + tc.afterMargin + `; }
			</style></head><body><div class="flow">
				<div class="before"></div><div class="outer"><div class="inner"></div></div><div class="after"></div>
			</div></body></html>`
			doc, err := parseDocument(strings.NewReader(source))
			if err != nil { t.Fatal(err) }
			boxes, err := doc.Layout(800, 600)
			if err != nil { t.Fatal(err) }
			children := boxes[0].Children[0].Children[0].Children
			if len(children) != 3 { t.Fatalf("got %d flow children, want 3", len(children)) }
			if children[1].Content.Height != 0 {
				t.Fatalf("nested empty block content height = %v, want 0", children[1].Content.Height)
			}
			got := children[2].Content.Y - (children[0].Content.Y + children[0].Content.Height)
			if got != tc.wantGap {
				t.Fatalf("nested empty-block margin gap = %v, want %v; boxes=%+v", got, tc.wantGap, children)
			}
		})
	}
}


func TestLayoutNestedEmptyBlockParentEdgeMarginsJoinSiblingStrut(t *testing.T) {
	tests := []struct {
		name string
		beforeMargin string
		parentTop string
		parentBottom string
		childBottom string
		afterMargin string
		wantGap float64
	}{
		{name: "positive parent and child edges", beforeMargin: "15px", parentTop: "20px", parentBottom: "10px", childBottom: "30px", afterMargin: "5px", wantGap: 30},
		{name: "negative parent and child edges", beforeMargin: "-5px", parentTop: "-10px", parentBottom: "-20px", childBottom: "-30px", afterMargin: "-15px", wantGap: -30},
		{name: "mixed parent and child edges", beforeMargin: "8px", parentTop: "20px", parentBottom: "-6px", childBottom: "-12px", afterMargin: "4px", wantGap: 8},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			source := `<html><head><style>
				body { margin: 0; }
				.flow { height: 0; }
				.before { height: 10px; margin-bottom: ` + tc.beforeMargin + `; }
				.outer { margin-top: ` + tc.parentTop + `; margin-bottom: ` + tc.parentBottom + `; }
				.inner { margin-top: 0; margin-bottom: ` + tc.childBottom + `; }
				.after { height: 10px; margin-top: ` + tc.afterMargin + `; }
			</style></head><body><div class="flow">
				<div class="before"></div><div class="outer"><div class="inner"></div></div><div class="after"></div>
			</div></body></html>`
			doc, err := parseDocument(strings.NewReader(source))
			if err != nil { t.Fatal(err) }
			boxes, err := doc.Layout(800, 600)
			if err != nil { t.Fatal(err) }
			children := boxes[0].Children[0].Children[0].Children
			if len(children) != 3 { t.Fatalf("got %d flow children, want 3", len(children)) }
			before, outer, after := children[0], children[1], children[2]
			if outer.Content.Height != 0 || len(outer.Children) != 1 || outer.Children[0].Content.Height != 0 {
				t.Fatalf("expected nested empty boxes, outer=%+v", outer)
			}
			got := after.Content.Y - (before.Content.Y + before.Content.Height)
			if got != tc.wantGap {
				t.Fatalf("nested parent-edge margin gap = %v, want %v; before=%+v outer=%+v after=%+v", got, tc.wantGap, before, outer, after)
			}
		})
	}
}


func TestLayoutNestedEmptyBlocksCollapseFirstChildTopMargins(t *testing.T) {
	tests := []struct {
		name string
		beforeMargin string
		outerTop string
		innerTop string
		afterMargin string
		wantGap float64
	}{
		{name: "positive top-margin chain", beforeMargin: "10px", outerTop: "20px", innerTop: "30px", afterMargin: "5px", wantGap: 30},
		{name: "negative top-margin chain", beforeMargin: "-10px", outerTop: "-20px", innerTop: "-30px", afterMargin: "-5px", wantGap: -30},
		{name: "mixed top-margin chain", beforeMargin: "8px", outerTop: "20px", innerTop: "-10px", afterMargin: "4px", wantGap: 10},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			source := `<html><head><style>
				body { margin: 0; }
				.flow { height: 0; }
				.before { height: 10px; margin-bottom: ` + tc.beforeMargin + `; }
				.outer { margin-top: ` + tc.outerTop + `; }
				.inner { margin-top: ` + tc.innerTop + `; }
				.after { height: 10px; margin-top: ` + tc.afterMargin + `; }
			</style></head><body><div class="flow">
				<div class="before"></div><div class="outer"><div class="inner"></div></div><div class="after"></div>
			</div></body></html>`
			doc, err := parseDocument(strings.NewReader(source))
			if err != nil { t.Fatal(err) }
			boxes, err := doc.Layout(800, 600)
			if err != nil { t.Fatal(err) }
			children := boxes[0].Children[0].Children[0].Children
			if len(children) != 3 { t.Fatalf("got %d flow children, want 3", len(children)) }
			before, outer, after := children[0], children[1], children[2]
			if outer.Content.Height != 0 || len(outer.Children) != 1 || outer.Children[0].Content.Height != 0 {
				t.Fatalf("expected nested empty boxes, outer=%+v", outer)
			}
			got := after.Content.Y - (before.Content.Y + before.Content.Height)
			if got != tc.wantGap {
				t.Fatalf("nested first-child top-margin gap = %v, want %v; before=%+v outer=%+v after=%+v", got, tc.wantGap, before, outer, after)
			}
		})
	}
}


func TestLayoutNestedEmptyBlocksCollapseCombinedTopAndBottomMargins(t *testing.T) {
	tests := []struct {
		name string
		beforeBottom string
		outerTop string
		middleTop string
		innerTop string
		innerBottom string
		middleBottom string
		outerBottom string
		afterTop string
		wantGap float64
	}{
		{name: "positive chain", beforeBottom: "5px", outerTop: "10px", middleTop: "20px", innerTop: "30px", innerBottom: "35px", middleBottom: "15px", outerBottom: "25px", afterTop: "8px", wantGap: 35},
		{name: "negative chain", beforeBottom: "-5px", outerTop: "-10px", middleTop: "-20px", innerTop: "-30px", innerBottom: "-35px", middleBottom: "-15px", outerBottom: "-25px", afterTop: "-8px", wantGap: -35},
		{name: "mixed chain", beforeBottom: "8px", outerTop: "20px", middleTop: "-10px", innerTop: "15px", innerBottom: "-12px", middleBottom: "5px", outerBottom: "-6px", afterTop: "4px", wantGap: 8},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			source := `<html><head><style>
				body { margin: 0; }
				.flow { height: 0; }
				.before { height: 10px; margin-bottom: ` + tc.beforeBottom + `; }
				.outer { margin-top: ` + tc.outerTop + `; margin-bottom: ` + tc.outerBottom + `; }
				.middle { margin-top: ` + tc.middleTop + `; margin-bottom: ` + tc.middleBottom + `; }
				.inner { margin-top: ` + tc.innerTop + `; margin-bottom: ` + tc.innerBottom + `; }
				.ignored { display: none; margin-top: 500px; margin-bottom: -700px; }
				.after { height: 10px; margin-top: ` + tc.afterTop + `; }
			</style></head><body><div class="flow">
				<div class="before"></div><div class="outer"><div class="middle"><div class="inner"></div><div class="ignored"></div></div></div><div class="after"></div>
			</div></body></html>`
			doc, err := parseDocument(strings.NewReader(source))
			if err != nil { t.Fatal(err) }
			boxes, err := doc.Layout(800, 600)
			if err != nil { t.Fatal(err) }
			children := boxes[0].Children[0].Children[0].Children
			if len(children) != 3 { t.Fatalf("got %d flow children, want 3", len(children)) }
			before, outer, after := children[0], children[1], children[2]
			if outer.Content.Height != 0 || len(outer.Children) != 1 ||
				outer.Children[0].Content.Height != 0 || len(outer.Children[0].Children) != 1 ||
				outer.Children[0].Children[0].Content.Height != 0 {
				t.Fatalf("expected three nested empty boxes, outer=%+v", outer)
			}
			got := after.Content.Y - (before.Content.Y + before.Content.Height)
			if got != tc.wantGap {
				t.Fatalf("combined nested top/bottom margin gap = %v, want %v; before=%+v outer=%+v after=%+v", got, tc.wantGap, before, outer, after)
			}
		})
	}
}



func TestDisplayListItemClassificationConsistency(t *testing.T) {
	tests := []struct {
		name string
		display string
		inline bool
		bfc bool
		atomic bool
	}{
		{name: "inline flow list-item", display: "inline flow list-item", inline: true},
		{name: "inline list-item flow", display: "inline list-item flow", inline: true},
		{name: "list-item flow inline", display: "list-item flow inline", inline: true},
		{name: "inline list-item", display: "inline list-item", inline: true},
		{name: "inline flow-root list-item", display: "inline flow-root list-item", inline: true, bfc: true, atomic: true},
		{name: "flow-root inline list-item", display: "flow-root inline list-item", inline: true, bfc: true, atomic: true},
		{name: "flow-root list-item inline", display: "flow-root list-item inline", inline: true, bfc: true, atomic: true},
		{name: "list-item inline flow-root", display: "list-item inline flow-root", inline: true, bfc: true, atomic: true},
		{name: "list-item flow-root inline", display: "list-item flow-root inline", inline: true, bfc: true, atomic: true},
		{name: "inline list-item flow-root", display: "inline list-item flow-root", inline: true, bfc: true, atomic: true},
		{name: "block list-item flow", display: "block list-item flow"},
		{name: "block flow-root list-item", display: "block flow-root list-item", bfc: true},
		{name: "flow-root block list-item", display: "flow-root block list-item", bfc: true},
		{name: "block list-item flow-root", display: "block list-item flow-root", bfc: true},
		{name: "list-item block flow-root", display: "list-item block flow-root", bfc: true},
		{name: "flow-root list-item block", display: "flow-root list-item block", bfc: true},
		{name: "list-item flow-root block", display: "list-item flow-root block", bfc: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := isInlineLevelDisplay(tc.display); got != tc.inline {
				t.Errorf("isInlineLevelDisplay(%q) = %v, want %v", tc.display, got, tc.inline)
			}
			if got := displayEstablishesBlockFormattingContext(tc.display); got != tc.bfc {
				t.Errorf("displayEstablishesBlockFormattingContext(%q) = %v, want %v", tc.display, got, tc.bfc)
			}
			if got := isAtomicInlineBlockDisplay(tc.display); got != tc.atomic {
				t.Errorf("isAtomicInlineBlockDisplay(%q) = %v, want %v", tc.display, got, tc.atomic)
			}
		})
	}
}

func TestIsAtomicInlineBlockDisplay(t *testing.T) {
	tests := []struct {
		display string
		want bool
	}{
		{display: "inline-block", want: true},
		{display: "inline flow-root", want: true},
		{display: "flow-root inline", want: true},
		{display: "inline flow-root list-item", want: true},
		{display: "flow-root inline list-item", want: true},
		{display: "flow-root list-item inline", want: true},
		{display: "list-item inline flow-root", want: true},
		{display: "list-item flow-root inline", want: true},
		{display: "inline list-item flow-root", want: true},
		{display: "inline flow", want: false},
		{display: "inline list-item", want: false},
		{display: "inline flow-root flow", want: false},
		{display: "inline flow-root list-item list-item", want: false},
		{display: "inline flex list-item", want: false},
		{display: "block flow-root list-item", want: false},
	}
	for _, tc := range tests {
		t.Run(tc.display, func(t *testing.T) {
			if got := isAtomicInlineBlockDisplay(tc.display); got != tc.want {
				t.Fatalf("isAtomicInlineBlockDisplay(%q) = %v, want %v", tc.display, got, tc.want)
			}
		})
	}
}

func TestIsInlineLevelDisplay(t *testing.T) {
	tests := []struct {
		value string
		want bool
	}{
		{value: "inline", want: true},
		{value: "inline-block", want: true},
		{value: "inline-table", want: true},
		{value: "inline-flex", want: true},
		{value: "inline-grid", want: true},
		{value: "inline flow-root", want: true},
		{value: "inline flex", want: true},
		{value: "inline grid", want: true},
		{value: "inline table", want: true},
		{value: "inline ruby", want: true},
		{value: "ruby inline", want: true},
		{value: "inline flow", want: true},
		{value: "inline flow-root list-item", want: true},
		{value: "inline list-item", want: true},
		{value: "inline list-item flow", want: true},
		{value: "inline list-item grid", want: false},
		{value: "inline list-item table", want: false},
		{value: "inline grid list-item", want: false},
		{value: "inline list-item flow-root", want: true},
		{value: "flow-root inline", want: true},
		{value: "flex inline", want: true},
		{value: "grid inline", want: true},
		{value: "table inline", want: true},
		{value: "flow-root inline list-item", want: true},
		{value: "list-item inline flow-root", want: true},
		{value: "inline flow list-item", want: true},
		{value: "flow inline list-item", want: true},
		{value: "list-item flow inline", want: true},
		{value: "flow-root list-item inline", want: true},
		{value: "list-item flow-root inline", want: true},
		{value: "INLINE FLOW-ROOT LIST-ITEM", want: true},
		{value: "inline list-item ruby", want: false},
		{value: "inline ruby list-item", want: false},
		{value: "inline banana", want: false},
		{value: "inline flex grid", want: false},
		{value: "inline flow flow-root", want: false},
		{value: "inline list-item list-item", want: false},
		{value: "inline", want: true},
		{value: "contents", want: false},
		{value: "none", want: false},
		{value: "block", want: false},
		{value: "flow-root", want: false},
		{value: "flex", want: false},
		{value: "grid", want: false},
		{value: "block flex", want: false},
		{value: "none", want: false},
	}
	for _, tc := range tests {
		t.Run(tc.value, func(t *testing.T) {
			if got := isInlineLevelDisplay(tc.value); got != tc.want {
				t.Fatalf("isInlineLevelDisplay(%q) = %v, want %v", tc.value, got, tc.want)
			}
		})
	}
}

func TestDisplayEstablishesBlockFormattingContextLegacyInlineBlock(t *testing.T) {
	// inline-block is an inline-level outer display type. The current block
	// layout tree intentionally omits inline-level boxes, so test its BFC
	// classification directly rather than indexing it as a block sibling.
	if !displayEstablishesBlockFormattingContext("inline-block") {
		t.Fatal("inline-block must establish an independent formatting context")
	}
	if !establishesBlockFormattingContext(map[string]string{"display": "inline-block"}) {
		t.Fatal("inline-block must establish a BFC for its in-flow descendants")
	}
}

func TestInlineOuterDisplayEstablishesBlockFormattingContext(t *testing.T) {
	displays := []string{
		"inline-block", "inline-table", "inline-flex", "inline-grid",
		"inline flow-root", "inline flex", "inline grid", "inline table",
		"grid inline", "table inline", "inline list-item flow-root",
		"flow-root inline list-item",
		"inline list-item flow-root", "inline flow-root list-item",
	}
	for _, display := range displays {
		t.Run(display, func(t *testing.T) {
			if !displayEstablishesBlockFormattingContext(display) {
				t.Fatalf("displayEstablishesBlockFormattingContext(%q) = false, want true", display)
			}
			if !establishesBlockFormattingContext(map[string]string{"display": display}) {
				t.Fatalf("establishesBlockFormattingContext(%q) = false, want true", display)
			}
		})
	}

	// Box-suppressing display values are neither inline-level boxes nor
	// BFC triggers. Their actual box-tree flattening/omission is handled by
	// the layout pipeline, not by this classifier.
	for _, display := range []string{"contents", "none"} {
		t.Run(display+" is not an inline BFC", func(t *testing.T) {
			if isInlineLevelDisplay(display) {
				t.Fatalf("isInlineLevelDisplay(%q) = true, want false", display)
			}
			if displayEstablishesBlockFormattingContext(display) {
				t.Fatalf("displayEstablishesBlockFormattingContext(%q) = true, want false", display)
			}
		})
	}

	// Ruby establishes its own ruby formatting context, not a block
	// formatting context. Keep the inline outer-display classification
	// separate from the BFC trigger list.
	for _, display := range []string{"inline ruby", "ruby inline"} {
		t.Run(display+" is not BFC", func(t *testing.T) {
			if !isInlineLevelDisplay(display) {
				t.Fatalf("isInlineLevelDisplay(%q) = false, want true", display)
			}
			if displayEstablishesBlockFormattingContext(display) {
				t.Fatalf("displayEstablishesBlockFormattingContext(%q) = true, want false", display)
			}
			if establishesBlockFormattingContext(map[string]string{"display": display}) {
				t.Fatalf("establishesBlockFormattingContext(%q) = true, want false", display)
			}
		})
	}
}

func testDisplayValue(declarations string) string {
	for _, declaration := range strings.Split(declarations, ";") {
		property, value, ok := strings.Cut(declaration, ":")
		if ok && strings.EqualFold(strings.TrimSpace(property), "display") {
			return strings.TrimSpace(value)
		}
	}
	return ""
}

func TestLayoutBlockFormattingContextPreventsParentChildMarginCollapse(t *testing.T) {
	tests := []struct {
		name string
		bfc string
		nonBFC bool
	}{
		{name: "overflow hidden", bfc: "overflow: hidden;"},
		{name: "overflow auto", bfc: "overflow: auto;"},
		{name: "table legacy display", bfc: "display: table;"},
		{name: "table-cell legacy display", bfc: "display: table-cell;"},
		{name: "table-caption legacy display", bfc: "display: table-caption;"},
		{name: "flex legacy display", bfc: "display: flex;"},
		{name: "grid legacy display", bfc: "display: grid;"},
		{name: "flow-root", bfc: "display: flow-root;"},
		{name: "block flow-root multi-keyword", bfc: "display: block flow-root;"},
		{name: "block flex multi-keyword", bfc: "display: block flex;"},
		{name: "block grid multi-keyword", bfc: "display: block grid;"},
		{name: "block table multi-keyword", bfc: "display: block table;"},
		{name: "flow-root block reversed multi-keyword", bfc: "display: flow-root block;"},
		{name: "flex block reversed multi-keyword", bfc: "display: flex block;"},
		{name: "list-item flow-root", bfc: "display: list-item flow-root;"},
		{name: "flow-root list-item", bfc: "display: flow-root list-item;"},
		{name: "inline list-item flow-root", bfc: "display: inline list-item flow-root;"},
		{name: "block list-item flow-root", bfc: "display: block list-item flow-root;"},
		{name: "list-item block flow-root", bfc: "display: list-item block flow-root;"},
		{name: "list-item flow-root block keyword order", bfc: "display: list-item flow-root block;"},
		{name: "flow-root list-item block keyword order", bfc: "display: flow-root list-item block;"},
		{name: "flow-root block list-item keyword order", bfc: "display: flow-root block list-item;"},
		{name: "block flow-root list-item keyword order", bfc: "display: block flow-root list-item;"},
		{name: "uppercase reversed display keywords", bfc: "display: FLEX BLOCK;"},
		{name: "duplicate outer display keyword is invalid", bfc: "display: block block flow-root;", nonBFC: true},
		{name: "duplicate list-item display keyword is invalid", bfc: "display: block flow-root list-item list-item;", nonBFC: true},
		{name: "unknown list-item display keyword is invalid", bfc: "display: block list-item contents;", nonBFC: true},
		{name: "block flow alias is not a BFC", bfc: "display: block flow;", nonBFC: true},
		{name: "list-item flow is not a BFC", bfc: "display: list-item flow;", nonBFC: true},
		{name: "inline list-item flow is not a BFC", bfc: "display: inline list-item flow;", nonBFC: true},
		{name: "block list-item flow is not a BFC", bfc: "display: block list-item flow;", nonBFC: true},
		{name: "list-item with grid inner type is invalid", bfc: "display: block grid list-item;", nonBFC: true},
		{name: "multi-keyword display with two inner types is invalid", bfc: "display: block flex table;", nonBFC: true},
		// Floats establish a BFC for their contents even though float
		// positioning itself is intentionally outside this layout stage.
		{name: "float left", bfc: "float: left;"},
		{name: "float right", bfc: "float: right;"},
		{name: "float inline-start", bfc: "float: inline-start;"},
		{name: "float inline-end", bfc: "float: inline-end;"},
		// Positioned boxes establish BFCs for their in-flow descendants.
		// Out-of-flow positioning itself is not modeled by this test.
		{name: "position absolute", bfc: "position: absolute;"},
		{name: "position fixed", bfc: "position: fixed;"},
		{name: "contain layout", bfc: "contain: layout;"},
		{name: "contain paint", bfc: "contain: paint;"},
		{name: "contain content", bfc: "contain: content;"},
		{name: "contain strict", bfc: "contain: strict;"},
		{name: "content-visibility auto", bfc: "content-visibility: auto;"},
		{name: "content-visibility hidden", bfc: "content-visibility: hidden;"},
		{name: "container-type size", bfc: "container-type: size;"},
		{name: "container-type inline-size", bfc: "container-type: inline-size;"},
		{name: "container-type normal is not BFC", bfc: "container-type: normal;", nonBFC: true},
		{name: "container-type scroll-state is not BFC", bfc: "container-type: scroll-state;", nonBFC: true},
		{name: "invalid container-type is ignored", bfc: "container-type: invalid;", nonBFC: true},
		{name: "content-visibility visible is not BFC", bfc: "content-visibility: visible;", nonBFC: true},
		{name: "contain size alone is not BFC", bfc: "contain: size;", nonBFC: true},
		{name: "contain style alone is not BFC", bfc: "contain: style;", nonBFC: true},
		{name: "contain layout with unknown token is invalid", bfc: "contain: layout nonsense;", nonBFC: true},
		{name: "contain none cannot combine with layout", bfc: "contain: none layout;", nonBFC: true},
		{name: "contain size and inline-size without layout is not BFC", bfc: "contain: size inline-size;", nonBFC: true},
		{name: "contain size inline-size with layout is invalid", bfc: "contain: size inline-size layout;", nonBFC: true},
		{name: "contain unordered layout paint is BFC", bfc: "contain: paint layout;"},
		{name: "contain layout with size is BFC", bfc: "contain: size layout;"},
		{name: "contain paint with inline-size and style is BFC", bfc: "contain: inline-size style paint;"},
		{name: "contain layout paint style size is BFC", bfc: "contain: style size paint layout;"},
		{name: "contain duplicate layout is invalid", bfc: "contain: layout layout;", nonBFC: true},
		{name: "contain duplicate paint is invalid", bfc: "contain: paint paint;", nonBFC: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// Inline outer display boxes are omitted by the current block-only
			// layout tree. Verify their expected BFC classification (including
			// negative controls) without indexing them as block-flow children.
			if display := testDisplayValue(tc.bfc); display != "" && isInlineLevelDisplay(display) {
				wantBFC := !tc.nonBFC
				if got := displayEstablishesBlockFormattingContext(display); got != wantBFC {
					t.Fatalf("display-level BFC classification for %q = %v, want %v", display, got, wantBFC)
				}
				if got := establishesBlockFormattingContext(map[string]string{"display": display}); got != wantBFC {
					t.Fatalf("style-map BFC classification for %q = %v, want %v", display, got, wantBFC)
				}
				return
			}
			source := `<html><head><style>
				body { margin: 0; }
				.parent { ` + tc.bfc + ` margin-top: 10px; margin-bottom: 15px; }
				.child { height: 10px; margin-top: 30px; margin-bottom: 40px; }
				.next { height: 10px; margin-top: 5px; }
			</style></head><body><div class="parent"><div class="child"></div></div><div class="next"></div></body></html>`
			doc, err := parseDocument(strings.NewReader(source))
			if err != nil { t.Fatal(err) }
			boxes, err := doc.Layout(800, 600)
			if err != nil { t.Fatal(err) }
			body := boxes[0].Children[0]
			parent, next := body.Children[0], body.Children[1]
			if len(parent.Children) != 1 { t.Fatalf("parent children = %d, want 1", len(parent.Children)) }
			child := parent.Children[0]
			if tc.nonBFC {
				// Size/style containment alone must not establish a BFC:
				// the first child's top margin still collapses through the
				// parent, and its bottom margin still escapes the parent.
				if parent.Content.Y != 30 || child.Content.Y != 30 || parent.Content.Height != 10 {
					t.Fatalf("non-BFC top-margin collapse = parent:%+v child:%+v, want parent/child y=30 and content height=10", parent, child)
				}
				if parent.MarginBottom != 40 || next.Content.Y != 80 {
					t.Fatalf("non-BFC bottom-margin collapse = parent:%+v next:%+v, want parent bottom margin 40 and next y=80", parent, next)
				}
				return
			}
			if child.Content.Y != 40 || child.Content.Height != 10 {
				t.Fatalf("child geometry = %+v, want y=40 height=10", child.Content)
			}
			if parent.Content.Height != 80 || parent.MarginBottom != 15 {
				t.Fatalf("BFC parent should contain child vertical margins: %+v", parent)
			}
			if next.Content.Y != 105 {
				t.Fatalf("following sibling Y = %v, want 105", next.Content.Y)
			}
		})
	}
}

func TestLayoutBlockFormattingContextDescendantMarginsDoNotEscapeEmptyAncestor(t *testing.T) {
	source := `<html><head><style>
		body { margin: 0; }
		.flow { height: 0; }
		.before { height: 10px; margin-bottom: 5px; }
		.wrapper { margin: 0; }
		.isolated { overflow: hidden; margin: 0; }
		.inner { margin-top: 30px; margin-bottom: 40px; }
		.after { height: 10px; margin-top: 8px; }
	</style></head><body><div class="flow">
		<div class="before"></div><div class="wrapper"><div style="display: contents"><section style="display: contents"><div class="isolated"><div class="inner"></div></div></section></div></div><div class="after"></div>
	</div></body></html>`
	doc, err := parseDocument(strings.NewReader(source))
	if err != nil { t.Fatal(err) }
	boxes, err := doc.Layout(800, 600)
	if err != nil { t.Fatal(err) }
	flow := boxes[0].Children[0].Children[0]
	before, wrapper, after := flow.Children[0], flow.Children[1], flow.Children[2]
	if wrapper.Content.Height != 40 || len(wrapper.Children) != 1 || wrapper.Children[0].Content.Height != 40 {
		t.Fatalf("BFC descendant top and bottom margins should both contribute to ancestor content height: wrapper=%+v", wrapper)
	}
	gap := after.Content.Y - (before.Content.Y + before.Content.Height)
	if gap != 53 {
		t.Fatalf("BFC descendant margins should stay inside ancestor content flow: gap=%v, want 53; wrapper=%+v after=%+v", gap, wrapper, after)
	}
}


func TestLayoutOverflowAxisValuesControlBFCAndMarginCollapse(t *testing.T) {
	tests := []struct {
		name string
		overflow string
		wantBFC bool
	}{
		{name: "overflow hidden", overflow: "overflow: hidden;", wantBFC: true},
		{name: "overflow auto", overflow: "overflow: auto;", wantBFC: true},
		{name: "x hidden y visible", overflow: "overflow-x: hidden; overflow-y: visible;", wantBFC: true},
		{name: "x visible y auto", overflow: "overflow-x: visible; overflow-y: auto;", wantBFC: true},
		{name: "x clip y auto", overflow: "overflow-x: clip; overflow-y: auto;", wantBFC: true},
		{name: "overflow clip", overflow: "overflow: clip;", wantBFC: false},
		{name: "x clip y visible", overflow: "overflow-x: clip; overflow-y: visible;", wantBFC: false},
		{name: "x visible y clip", overflow: "overflow-x: visible; overflow-y: clip;", wantBFC: false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			source := `<html><head><style>
				body { margin: 0; }
				.parent { ` + tc.overflow + ` margin-top: 10px; margin-bottom: 0; }
				.child { height: 10px; margin-top: 30px; margin-bottom: 0; }
			</style></head><body><div class="parent"><div class="child"></div></div></body></html>`
			doc, err := parseDocument(strings.NewReader(source))
			if err != nil { t.Fatal(err) }
			boxes, err := doc.Layout(800, 600)
			if err != nil { t.Fatal(err) }
			parent := boxes[0].Children[0].Children[0]
			if len(parent.Children) != 1 { t.Fatalf("parent children = %d, want 1", len(parent.Children)) }
			child := parent.Children[0]
			if tc.wantBFC {
				if parent.Content.Y != 10 || child.Content.Y-parent.Content.Y != 30 || parent.Content.Height != 40 {
					t.Fatalf("overflow should establish BFC and contain child margin: parent=%+v child=%+v", parent, child)
				}
			} else {
				if parent.Content.Y != 30 || child.Content.Y-parent.Content.Y != 0 || parent.Content.Height != 10 {
					t.Fatalf("clip-only overflow should not establish BFC; parent/child margins should collapse: parent=%+v child=%+v", parent, child)
				}
			}
		})
	}
}


func TestLayoutOverflowShorthandAndLonghandCascadeControlsBFC(t *testing.T) {
	tests := []struct {
		name string
		declarations string
		wantBFC bool
	}{
		{name: "shorthand overridden by both visible axes", declarations: "overflow: hidden; overflow-x: visible; overflow-y: visible;", wantBFC: false},
		{name: "one longhand override leaves other hidden", declarations: "overflow: hidden; overflow-x: visible;", wantBFC: true},
		{name: "later shorthand overrides earlier longhand", declarations: "overflow-x: hidden; overflow: visible;", wantBFC: false},
		{name: "important shorthand resists normal longhands", declarations: "overflow: hidden !important; overflow-x: visible; overflow-y: visible;", wantBFC: true},
		{name: "important longhand overrides normal shorthand", declarations: "overflow: hidden; overflow-x: visible !important; overflow-y: visible !important;", wantBFC: false},
		{name: "shorthand clip plus visible longhands", declarations: "overflow: clip; overflow-x: visible; overflow-y: clip;", wantBFC: false},
		{name: "clip axis computes hidden beside auto", declarations: "overflow-x: clip; overflow-y: auto;", wantBFC: true},
		{name: "visible axis computes auto beside scroll", declarations: "overflow-x: visible; overflow-y: scroll;", wantBFC: true},
		{name: "two-value shorthand clip auto", declarations: "overflow: clip auto;", wantBFC: true},
		{name: "two-value shorthand clip visible", declarations: "overflow: clip visible;", wantBFC: false},
		{name: "two-value shorthand hidden visible", declarations: "overflow: hidden visible;", wantBFC: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			source := `<html><head><style>
				body { margin: 0; }
				.parent { ` + tc.declarations + ` margin-top: 10px; margin-bottom: 0; }
				.child { height: 10px; margin-top: 30px; margin-bottom: 0; }
			</style></head><body><div class="parent"><div class="child"></div></div></body></html>`
			doc, err := parseDocument(strings.NewReader(source))
			if err != nil { t.Fatal(err) }
			boxes, err := doc.Layout(800, 600)
			if err != nil { t.Fatal(err) }
			parent := boxes[0].Children[0].Children[0]
			if len(parent.Children) != 1 { t.Fatalf("parent children = %d, want 1", len(parent.Children)) }
			child := parent.Children[0]
			if tc.wantBFC {
				if parent.Content.Y != 10 || child.Content.Y-parent.Content.Y != 30 || parent.Content.Height != 40 {
					t.Fatalf("computed overflow axes should establish BFC: parent=%+v child=%+v", parent, child)
				}
			} else {
				if parent.Content.Y != 30 || child.Content.Y-parent.Content.Y != 0 || parent.Content.Height != 10 {
					t.Fatalf("computed overflow axes should allow parent/child margin collapse: parent=%+v child=%+v", parent, child)
				}
			}
		})
	}
}


func TestLayoutOverflowKeywordsAndDisplayNoneBFCBoundaries(t *testing.T) {
	tests := []struct {
		name string
		parentStyle string
		hiddenChild string
		wantBFC bool
	}{
		{name: "overflow initial resets to visible", parentStyle: "overflow: initial;", wantBFC: false},
		{name: "overflow inherit uses parent axes", parentStyle: "overflow: inherit;", wantBFC: true},
		{name: "flow root remains BFC with clip overflow", parentStyle: "display: flow-root; overflow: clip;", wantBFC: true},
		{name: "display none BFC child is skipped", parentStyle: "", hiddenChild: "display: none; overflow: hidden; margin-top: 90px;", wantBFC: false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			hiddenChildStyle := tc.hiddenChild
			if hiddenChildStyle == "" {
				hiddenChildStyle = "display: none; overflow: hidden; margin-top: 90px;"
			}
			source := `<html><head><style>
				body { margin: 0; }
				.outer { overflow: hidden; margin: 0; }
				.parent { ` + tc.parentStyle + ` margin-top: 10px; margin-bottom: 0; }
				.hidden { ` + hiddenChildStyle + ` }
				.child { height: 10px; margin-top: 30px; margin-bottom: 0; }
			</style></head><body><div class="outer"><div class="parent"><div class="hidden"></div><div class="child"></div></div></div></body></html>`
			doc, err := parseDocument(strings.NewReader(source))
			if err != nil { t.Fatal(err) }
			boxes, err := doc.Layout(800, 600)
			if err != nil { t.Fatal(err) }
			outer := boxes[0].Children[0].Children[0]
			if len(outer.Children) != 1 { t.Fatalf("outer children = %d, want 1", len(outer.Children)) }
			parent := outer.Children[0]
			if len(parent.Children) != 1 { t.Fatalf("parent children = %d, want only the in-flow child (display:none must be omitted)", len(parent.Children)) }
			child := parent.Children[0]
			if tc.wantBFC {
				if parent.Content.Y != 10 || child.Content.Y-parent.Content.Y != 30 || parent.Content.Height != 40 {
					t.Fatalf("computed style should establish BFC: parent=%+v child=%+v", parent, child)
				}
			} else {
				if parent.Content.Y != 30 || child.Content.Y-parent.Content.Y != 0 || parent.Content.Height != 10 {
					t.Fatalf("computed style should allow margin collapse: parent=%+v child=%+v", parent, child)
				}
			}
		})
	}
}


func TestLayoutOverflowUnsetAndCascadeSpecificity(t *testing.T) {
	tests := []struct {
		name string
		parentStyle string
		childStyle string
		childRules string
		wantBFC bool
	}{
		{name: "unset resets non-inherited overflow", parentStyle: "overflow: hidden;", childStyle: "overflow: unset;", wantBFC: false},
		{name: "inherit copies parent overflow", parentStyle: "overflow: hidden;", childStyle: "overflow: inherit;", wantBFC: true},
		{name: "unset both axes independently", parentStyle: "overflow: hidden;", childStyle: "overflow-x: unset; overflow-y: unset;", wantBFC: false},
		{name: "one unset axis leaves hidden other axis", parentStyle: "", childStyle: "overflow: hidden; overflow-x: unset;", wantBFC: true},
		{name: "unset with clip parent remains initial", parentStyle: "overflow: clip;", childStyle: "overflow: unset;", wantBFC: false},
		{name: "more specific type class overrides later class", parentStyle: "", childRules: ".target { overflow: hidden; } div.target { overflow: clip; }", wantBFC: false},
		{name: "id specificity beats later class", parentStyle: "", childRules: "#target { overflow: hidden; } .target { overflow: clip; }", wantBFC: true},
		{name: "important declaration beats higher specificity normal", parentStyle: "", childRules: "#target { overflow: clip; } .target { overflow: hidden !important; }", wantBFC: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rules := ""
			if tc.childRules != "" { rules = tc.childRules }
			source := `<html><head><style>
				body { margin: 0; }
				.outer { overflow: hidden; margin: 0; }
				.parent { ` + tc.parentStyle + ` margin: 0; }
				.target { ` + tc.childStyle + ` margin-top: 10px; margin-bottom: 0; }
				` + rules + `
				.child { height: 10px; margin-top: 30px; margin-bottom: 0; }
			</style></head><body><div class="outer"><div class="parent"><div id="target" class="target"><div class="child"></div></div></div></div></body></html>`
			doc, err := parseDocument(strings.NewReader(source))
			if err != nil { t.Fatal(err) }
			boxes, err := doc.Layout(800, 600)
			if err != nil { t.Fatal(err) }
			outer := boxes[0].Children[0].Children[0]
			parent := outer.Children[0]
			if len(parent.Children) != 1 { t.Fatalf("parent children = %d, want 1", len(parent.Children)) }
			target := parent.Children[0]
			if len(target.Children) != 1 { t.Fatalf("target children = %d, want 1", len(target.Children)) }
			child := target.Children[0]
			if tc.wantBFC {
				if target.Content.Y != 10 || child.Content.Y-target.Content.Y != 30 || target.Content.Height != 40 {
					t.Fatalf("cascade should establish target BFC: target=%+v child=%+v", target, child)
				}
			} else {
				if target.Content.Y != 30 || child.Content.Y-target.Content.Y != 0 || target.Content.Height != 10 {
					t.Fatalf("cascade should allow target/child margin collapse: target=%+v child=%+v", target, child)
				}
			}
		})
	}
}


func TestLayoutOverflowInvalidDeclarationRecovery(t *testing.T) {
	tests := []struct {
		name string
		declarations string
		wantBFC bool
	}{
		{name: "unknown value is ignored", declarations: "overflow: bogus;", wantBFC: false},
		{name: "invalid shorthand does not replace prior valid value", declarations: "overflow: hidden; overflow: hidden bogus;", wantBFC: true},
		{name: "invalid shorthand does not erase prior valid axes", declarations: "overflow-x: hidden; overflow-y: hidden; overflow: nonsense;", wantBFC: true},
		{name: "valid declaration after invalid value is applied", declarations: "overflow: bogus; overflow: hidden;", wantBFC: true},
		{name: "uppercase overflow keyword is accepted", declarations: "overflow: HIDDEN;", wantBFC: true},
		{name: "comments and whitespace preserve declaration tokenization", declarations: "overflow /* property */ : /* value */ hidden;", wantBFC: true},
		{name: "invalid longhand with multiple values is ignored", declarations: "overflow-x: hidden visible; overflow-y: visible;", wantBFC: false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			source := `<html><head><style>
				body { margin: 0; }
				.parent { ` + tc.declarations + ` margin-top: 10px; margin-bottom: 0; }
				.child { height: 10px; margin-top: 30px; margin-bottom: 0; }
			</style></head><body><div class="parent"><div class="child"></div></div></body></html>`
			doc, err := parseDocument(strings.NewReader(source))
			if err != nil { t.Fatal(err) }
			boxes, err := doc.Layout(800, 600)
			if err != nil { t.Fatal(err) }
			parent := boxes[0].Children[0].Children[0]
			if len(parent.Children) != 1 { t.Fatalf("parent children = %d, want 1", len(parent.Children)) }
			child := parent.Children[0]
			if tc.wantBFC {
				if parent.Content.Y != 10 || child.Content.Y-parent.Content.Y != 30 || parent.Content.Height != 40 {
					t.Fatalf("valid overflow declaration should establish BFC: parent=%+v child=%+v", parent, child)
				}
			} else {
				if parent.Content.Y != 30 || child.Content.Y-parent.Content.Y != 0 || parent.Content.Height != 10 {
					t.Fatalf("invalid overflow declaration should be ignored: parent=%+v child=%+v", parent, child)
				}
			}
		})
	}
}


func TestLayoutOverflowImportantDeclarationBlockPrecedence(t *testing.T) {
	tests := []struct {
		name string
		declarations string
		wantBFC bool
	}{
		{name: "earlier important beats later normal", declarations: "overflow: hidden !important; overflow: visible;", wantBFC: true},
		{name: "earlier important visible beats later normal hidden", declarations: "overflow: visible !important; overflow: hidden;", wantBFC: false},
		{name: "whitespace after exclamation is accepted", declarations: "overflow: visible ! important; overflow: hidden;", wantBFC: false},
		{name: "comment whitespace in important suffix is accepted", declarations: "overflow: visible !/**/important; overflow: hidden;", wantBFC: false},
		{name: "later important beats earlier important", declarations: "overflow: visible !important; overflow: hidden !important;", wantBFC: true},
		{name: "important longhand survives later normal shorthand", declarations: "overflow-x: hidden !important; overflow: visible;", wantBFC: true},
		{name: "important visible longhands survive later normal shorthand", declarations: "overflow-x: visible !important; overflow-y: visible !important; overflow: hidden;", wantBFC: false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			source := `<html><head><style>
				body { margin: 0; }
				.parent { ` + tc.declarations + ` margin-top: 10px; margin-bottom: 0; }
				.child { height: 10px; margin-top: 30px; margin-bottom: 0; }
			</style></head><body><div class="parent"><div class="child"></div></div></body></html>`
			doc, err := parseDocument(strings.NewReader(source))
			if err != nil { t.Fatal(err) }
			boxes, err := doc.Layout(800, 600)
			if err != nil { t.Fatal(err) }
			parent := boxes[0].Children[0].Children[0]
			if len(parent.Children) != 1 { t.Fatalf("parent children = %d, want 1", len(parent.Children)) }
			child := parent.Children[0]
			if tc.wantBFC {
				if parent.Content.Y != 10 || child.Content.Y-parent.Content.Y != 30 || parent.Content.Height != 40 {
					t.Fatalf("important declaration should establish BFC: parent=%+v child=%+v", parent, child)
				}
			} else {
				if parent.Content.Y != 30 || child.Content.Y-parent.Content.Y != 0 || parent.Content.Height != 10 {
					t.Fatalf("important visible declaration should allow margin collapse: parent=%+v child=%+v", parent, child)
				}
			}
		})
	}
}


func TestLayoutCSSMalformedDeclarationAndRuleRecovery(t *testing.T) {
	tests := []struct {
		name string
		style string
		wantBFC bool
	}{
		{
			name: "unterminated string ends at newline and later declaration survives",
			style: ".parent { color: \"unterminated\n overflow: hidden; }",
			wantBFC: true,
		},
		{
			name: "unclosed function component recovers at declaration boundary",
			style: ".parent { color: fn(broken; overflow: hidden; }",
			wantBFC: true,
		},
		{
			name: "invalid rule selector does not hide following valid rule",
			style: "??? { overflow: visible; } .parent { overflow: hidden; }",
			wantBFC: true,
		},
		{
			name: "quoted semicolon and escaped quote do not split declaration",
			style: ".parent { content: \"one; two \\\" three\"; overflow: hidden; }",
			wantBFC: true,
		},
		{
			name: "malformed declaration without a recovery declaration stays ignored",
			style: ".parent { color: fn(broken; }",
			wantBFC: false,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			source := `<html><head><style>
				body { margin: 0; }
				` + tc.style + `
				.parent { margin-top: 10px; margin-bottom: 0; }
				.child { height: 10px; margin-top: 30px; margin-bottom: 0; }
			</style></head><body><div class="parent"><div class="child"></div></div></body></html>`
			doc, err := parseDocument(strings.NewReader(source))
			if err != nil { t.Fatal(err) }
			boxes, err := doc.Layout(800, 600)
			if err != nil { t.Fatal(err) }
			parent := boxes[0].Children[0].Children[0]
			if len(parent.Children) != 1 { t.Fatalf("parent children = %d, want 1", len(parent.Children)) }
			child := parent.Children[0]
			if tc.wantBFC {
				if parent.Content.Y != 10 || child.Content.Y-parent.Content.Y != 30 || parent.Content.Height != 40 {
					t.Fatalf("later valid CSS should survive malformed input: parent=%+v child=%+v", parent, child)
				}
			} else if parent.Content.Y != 30 || child.Content.Y-parent.Content.Y != 0 || parent.Content.Height != 10 {
				t.Fatalf("malformed declaration should not establish BFC: parent=%+v child=%+v", parent, child)
			}
		})
	}
}


func TestLayoutCSSCascadeAcrossStyleElementsAndInlineImportant(t *testing.T) {
	tests := []struct {
		name string
		styles []string
		inline string
		wantBFC bool
	}{
		{
			name: "later style element wins equal specificity",
			styles: []string{".parent { overflow: hidden; }", ".parent { overflow: visible; }"},
			wantBFC: false,
		},
		{
			name: "later style element can establish BFC",
			styles: []string{".parent { overflow: visible; }", ".parent { overflow: hidden; }"},
			wantBFC: true,
		},
		{
			name: "earlier higher specificity beats later lower specificity",
			styles: []string{"div.parent { overflow: hidden; }", ".parent { overflow: visible; }"},
			wantBFC: true,
		},
		{
			name: "stylesheet important beats inline normal",
			styles: []string{".parent { overflow: hidden !important; }"},
			inline: "overflow: visible;",
			wantBFC: true,
		},
		{
			name: "inline important beats stylesheet important",
			styles: []string{".parent { overflow: hidden !important; }"},
			inline: "overflow: visible !important;",
			wantBFC: false,
		},
		{
			name: "later style element important beats earlier important",
			styles: []string{".parent { overflow: hidden !important; }", ".parent { overflow: visible !important; }"},
			wantBFC: false,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var styleTags strings.Builder
			for _, style := range tc.styles {
				styleTags.WriteString("<style>")
				styleTags.WriteString(style)
				styleTags.WriteString("</style>")
			}
			inline := ""
			if tc.inline != "" { inline = " style=\"" + tc.inline + "\"" }
			source := `<html><head>` + styleTags.String() + `</head><body>
				<div class="parent"` + inline + `><div class="child"></div></div>
			</body></html>`
			source = strings.Replace(source, "<div class=\"parent\"", "<style>body { margin: 0; } .parent { margin-top: 10px; margin-bottom: 0; } .child { height: 10px; margin-top: 30px; margin-bottom: 0; }</style><div class=\"parent\"", 1)
			doc, err := parseDocument(strings.NewReader(source))
			if err != nil { t.Fatal(err) }
			boxes, err := doc.Layout(800, 600)
			if err != nil { t.Fatal(err) }
			parent := boxes[0].Children[0].Children[0]
			if len(parent.Children) != 1 { t.Fatalf("parent children = %d, want 1", len(parent.Children)) }
			child := parent.Children[0]
			if tc.wantBFC {
				if parent.Content.Y != 10 || child.Content.Y-parent.Content.Y != 30 || parent.Content.Height != 40 {
					t.Fatalf("cascade should establish BFC: parent=%+v child=%+v", parent, child)
				}
			} else if parent.Content.Y != 30 || child.Content.Y-parent.Content.Y != 0 || parent.Content.Height != 10 {
				t.Fatalf("cascade should allow margin collapse: parent=%+v child=%+v", parent, child)
			}
		})
	}
}


func TestLayoutCSSSelectorListValidityAndSpecificity(t *testing.T) {
	tests := []struct {
		name string
		rules string
		wantBFC bool
	}{
		{
			name: "valid selector in list applies when another selector does not match",
			rules: ".missing, .parent { overflow: hidden; }",
			wantBFC: true,
		},
		{
			name: "invalid selector list member does not discard valid member",
			rules: "???, .parent { overflow: hidden; }",
			wantBFC: true,
		},
		{
			name: "specificity comes from matching selector rather than list maximum",
			rules: "#other, .parent { overflow: hidden; } div.parent { overflow: visible; }",
			wantBFC: false,
		},
		{
			name: "most specific matching selector in one list wins",
			rules: ".parent, div.parent { overflow: hidden; } .parent { overflow: visible; }",
			wantBFC: true,
		},
		{
			name: "all invalid selector members do not affect later valid rules",
			rules: "???, # { overflow: hidden; } .parent { overflow: visible; }",
			wantBFC: false,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			source := `<html><head><style>
				body { margin: 0; }
				.parent { margin-top: 10px; margin-bottom: 0; }
				.child { height: 10px; margin-top: 30px; margin-bottom: 0; }
				` + tc.rules + `
			</style></head><body><div class="parent"><div class="child"></div></div></body></html>`
			doc, err := parseDocument(strings.NewReader(source))
			if err != nil { t.Fatal(err) }
			boxes, err := doc.Layout(800, 600)
			if err != nil { t.Fatal(err) }
			parent := boxes[0].Children[0].Children[0]
			if len(parent.Children) != 1 { t.Fatalf("parent children = %d, want 1", len(parent.Children)) }
			child := parent.Children[0]
			if tc.wantBFC {
				if parent.Content.Y != 10 || child.Content.Y-parent.Content.Y != 30 || parent.Content.Height != 40 {
					t.Fatalf("selector list should establish BFC: parent=%+v child=%+v", parent, child)
				}
			} else if parent.Content.Y != 30 || child.Content.Y-parent.Content.Y != 0 || parent.Content.Height != 10 {
				t.Fatalf("selector list should allow margin collapse: parent=%+v child=%+v", parent, child)
			}
		})
	}
}

func TestLayoutBlockFormattingContextMixedSignedParentChildMargins(t *testing.T) {
	tests := []struct {
		name string
		parentTop string
		parentBottom string
		childTop string
		childBottom string
		nextTop string
		wantParentY float64
		wantChildY float64
		wantParentHeight float64
		wantNextY float64
	}{
		{
			name: "negative parent top and child bottom with positive sibling collapse",
			parentTop: "-10px", parentBottom: "25px",
			childTop: "30px", childBottom: "-20px", nextTop: "-5px",
			wantParentY: -10, wantChildY: 20, wantParentHeight: 20, wantNextY: 30,
		},
		{
			name: "negative child top and parent bottom with negative sibling collapse",
			parentTop: "10px", parentBottom: "-15px",
			childTop: "-30px", childBottom: "40px", nextTop: "5px",
			wantParentY: 10, wantChildY: -20, wantParentHeight: 20, wantNextY: 20,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			source := `<html><head><style>
				body { margin: 0; }
				.parent { overflow: hidden; margin-top: ` + tc.parentTop + `; margin-bottom: ` + tc.parentBottom + `; }
				.child { height: 10px; margin-top: ` + tc.childTop + `; margin-bottom: ` + tc.childBottom + `; }
				.next { height: 10px; margin-top: ` + tc.nextTop + `; }
			</style></head><body><div class="parent"><div class="child"></div></div><div class="next"></div></body></html>`
			doc, err := parseDocument(strings.NewReader(source))
			if err != nil { t.Fatal(err) }
			boxes, err := doc.Layout(800, 600)
			if err != nil { t.Fatal(err) }
			body := boxes[0].Children[0]
			if len(body.Children) != 2 { t.Fatalf("body children = %d, want 2", len(body.Children)) }
			parent, next := body.Children[0], body.Children[1]
			if len(parent.Children) != 1 { t.Fatalf("parent children = %d, want 1", len(parent.Children)) }
			child := parent.Children[0]
			if parent.Content.Y != tc.wantParentY || child.Content.Y != tc.wantChildY ||
				parent.Content.Height != tc.wantParentHeight || next.Content.Y != tc.wantNextY {
				t.Fatalf("mixed signed BFC margins resolved incorrectly: parent=%+v child=%+v next=%+v; want parentY=%v childY=%v parentHeight=%v nextY=%v",
					parent, child, next, tc.wantParentY, tc.wantChildY, tc.wantParentHeight, tc.wantNextY)
			}
		})
	}
}

func TestLayoutFloatAndClearFormattingContextBoundaries(t *testing.T) {
	tests := []struct {
		name string
		style map[string]string
		wantBFC bool
	}{
		{name: "float left establishes BFC", style: map[string]string{"float": "left"}, wantBFC: true},
		{name: "float right establishes BFC", style: map[string]string{"float": "right"}, wantBFC: true},
		{name: "float inline-start establishes BFC", style: map[string]string{"float": "inline-start"}, wantBFC: true},
		{name: "float inline-end establishes BFC", style: map[string]string{"float": "inline-end"}, wantBFC: true},
		{name: "float keywords are case-insensitive", style: map[string]string{"float": " INLINE-START "}, wantBFC: true},
		{name: "flow-root establishes independent context", style: map[string]string{"display": "flow-root"}, wantBFC: true},
		{name: "inline-block establishes independent context", style: map[string]string{"display": "inline-block"}, wantBFC: true},
		{name: "table establishes independent context", style: map[string]string{"display": "table"}, wantBFC: true},
		{name: "inline-table establishes independent context", style: map[string]string{"display": "inline-table"}, wantBFC: true},
		{name: "table-cell establishes independent context", style: map[string]string{"display": "table-cell"}, wantBFC: true},
		{name: "table-caption establishes independent context", style: map[string]string{"display": "table-caption"}, wantBFC: true},
		{name: "flex establishes independent context", style: map[string]string{"display": "flex"}, wantBFC: true},
		{name: "inline-flex establishes independent context", style: map[string]string{"display": "inline-flex"}, wantBFC: true},
		{name: "grid establishes independent context", style: map[string]string{"display": "grid"}, wantBFC: true},
		{name: "inline-grid establishes independent context", style: map[string]string{"display": "inline-grid"}, wantBFC: true},
		{name: "block does not establish independent context", style: map[string]string{"display": "block"}, wantBFC: false},
		{name: "inline does not establish independent context", style: map[string]string{"display": "inline"}, wantBFC: false},
		{name: "contents does not establish independent context", style: map[string]string{"display": "contents"}, wantBFC: false},
		{name: "float none does not establish BFC", style: map[string]string{"float": "none"}, wantBFC: false},
		{name: "clear both does not establish BFC", style: map[string]string{"clear": "both"}, wantBFC: false},
		{name: "clear left does not establish BFC", style: map[string]string{"clear": "left"}, wantBFC: false},
		{name: "unknown float value does not establish BFC", style: map[string]string{"float": "middle"}, wantBFC: false},

		{name: "absolute positioning establishes BFC", style: map[string]string{"position": "absolute"}, wantBFC: true},
		{name: "fixed positioning establishes BFC", style: map[string]string{"position": "fixed"}, wantBFC: true},
		{name: "relative positioning does not establish BFC", style: map[string]string{"position": "relative"}, wantBFC: false},
		{name: "static positioning does not establish BFC", style: map[string]string{"position": "static"}, wantBFC: false},
		{name: "fixed positioning keyword is case-insensitive", style: map[string]string{"position": " FIXED "}, wantBFC: true},
		{name: "content visibility auto establishes BFC", style: map[string]string{"content-visibility": "auto"}, wantBFC: true},
		{name: "content visibility hidden establishes BFC", style: map[string]string{"content-visibility": "hidden"}, wantBFC: true},
		{name: "content visibility visible does not establish BFC", style: map[string]string{"content-visibility": "visible"}, wantBFC: false},
		{name: "size container establishes BFC", style: map[string]string{"container-type": "size"}, wantBFC: true},
		{name: "inline-size container establishes BFC", style: map[string]string{"container-type": "inline-size"}, wantBFC: true},
		{name: "normal container does not establish BFC", style: map[string]string{"container-type": "normal"}, wantBFC: false},
		{name: "layout containment establishes BFC", style: map[string]string{"contain": "layout"}, wantBFC: true},
		{name: "paint containment establishes BFC", style: map[string]string{"contain": "paint"}, wantBFC: true},
		{name: "content containment establishes BFC", style: map[string]string{"contain": "content"}, wantBFC: true},
		{name: "strict containment establishes BFC", style: map[string]string{"contain": "strict"}, wantBFC: true},
		{name: "size containment alone does not establish BFC", style: map[string]string{"contain": "size"}, wantBFC: false},
		{name: "style containment alone does not establish BFC", style: map[string]string{"contain": "style"}, wantBFC: false},
		{name: "layout and style containment establish BFC", style: map[string]string{"contain": "layout style"}, wantBFC: true},
		{name: "paint and style containment establish BFC", style: map[string]string{"contain": "paint style"}, wantBFC: true},
		{name: "size and layout containment establish BFC", style: map[string]string{"contain": "size layout"}, wantBFC: true},
		{name: "inline-size and paint containment establish BFC", style: map[string]string{"contain": "inline-size paint"}, wantBFC: true},
		{name: "size and style containment alone do not establish BFC", style: map[string]string{"contain": "size style"}, wantBFC: false},
		{name: "inline-size and style containment alone do not establish BFC", style: map[string]string{"contain": "inline-size style"}, wantBFC: false},
		{name: "duplicate layout containment is invalid", style: map[string]string{"contain": "layout layout"}, wantBFC: false},
		{name: "conflicting size containment tokens are invalid", style: map[string]string{"contain": "size inline-size layout"}, wantBFC: false},
		{name: "composite and individual containment tokens cannot combine", style: map[string]string{"contain": "content layout"}, wantBFC: false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := establishesBlockFormattingContext(tc.style); got != tc.wantBFC {
				t.Fatalf("establishesBlockFormattingContext(%v) = %v, want %v", tc.style, got, tc.wantBFC)
			}
		})
	}
}

// Stage 1680: verify representative BFC-establishing properties isolate
// descendant top/bottom margins from the parent's outer block-flow edges.
func TestLayoutIndependentFormattingContextClassification(t *testing.T) {
	tests := []struct {
		name string
		style map[string]string
		want bool
	}{
		{name: "absolute positioning", style: map[string]string{"position": "absolute"}, want: true},
		{name: "fixed positioning", style: map[string]string{"position": "fixed"}, want: true},
		{name: "left float", style: map[string]string{"float": "left"}, want: true},
		{name: "right float", style: map[string]string{"float": "right"}, want: true},
		{name: "inline start float", style: map[string]string{"float": "inline-start"}, want: true},
		{name: "inline end float", style: map[string]string{"float": "inline-end"}, want: true},
		{name: "layout containment", style: map[string]string{"contain": "layout"}, want: true},
		{name: "paint containment", style: map[string]string{"contain": "paint"}, want: true},
		{name: "content containment", style: map[string]string{"contain": "content"}, want: true},
		{name: "strict containment", style: map[string]string{"contain": "strict"}, want: true},
		{name: "size containment only", style: map[string]string{"contain": "size"}, want: false},
		{name: "inline size containment only", style: map[string]string{"contain": "inline-size"}, want: false},
		{name: "style containment only", style: map[string]string{"contain": "style"}, want: false},
		{name: "relative positioning", style: map[string]string{"position": "relative"}, want: false},
		{name: "static positioning", style: map[string]string{"position": "static"}, want: false},
		{name: "no float", style: map[string]string{"float": "none"}, want: false},
		{name: "clip overflow", style: map[string]string{"overflow": "clip"}, want: false},
		{name: "visible overflow", style: map[string]string{"overflow": "visible"}, want: false},
		{name: "hidden content visibility", style: map[string]string{"content-visibility": "hidden"}, want: true},
		{name: "auto content visibility", style: map[string]string{"content-visibility": "auto"}, want: true},
		{name: "visible content visibility", style: map[string]string{"content-visibility": "visible"}, want: false},
		{name: "size query container", style: map[string]string{"container-type": "size"}, want: true},
		{name: "inline size query container", style: map[string]string{"container-type": "inline-size"}, want: true},
		{name: "normal query container", style: map[string]string{"container-type": "normal"}, want: false},
		{name: "legacy flow-root display", style: map[string]string{"display": "flow-root"}, want: true},
		{name: "legacy inline-block display", style: map[string]string{"display": "inline-block"}, want: true},
		{name: "legacy table-cell display", style: map[string]string{"display": "table-cell"}, want: true},
		{name: "legacy inline-flex display", style: map[string]string{"display": "inline-flex"}, want: true},
		{name: "modern block flow-root display", style: map[string]string{"display": "block flow-root"}, want: true},
		{name: "modern flow-root block display", style: map[string]string{"display": "flow-root block"}, want: true},
		{name: "modern inline grid display", style: map[string]string{"display": "inline grid"}, want: true},
		{name: "modern grid inline display", style: map[string]string{"display": "grid inline"}, want: true},
		{name: "modern list-item flow-root display", style: map[string]string{"display": "list-item flow-root"}, want: true},
		{name: "modern inline list-item flow-root display", style: map[string]string{"display": "inline list-item flow-root"}, want: true},
		{name: "ordinary block display", style: map[string]string{"display": "block"}, want: false},
		{name: "ordinary inline display", style: map[string]string{"display": "inline"}, want: false},
		{name: "ordinary inline flow display", style: map[string]string{"display": "inline flow"}, want: false},
		{name: "display contents", style: map[string]string{"display": "contents"}, want: false},
		{name: "display none", style: map[string]string{"display": "none"}, want: false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := establishesBlockFormattingContext(tc.style); got != tc.want {
				t.Errorf("establishesBlockFormattingContext(%v) = %t, want %t", tc.style, got, tc.want)
			}
		})
	}
}

func TestLayoutDisplayBFCClassification(t *testing.T) {
	tests := []struct {
		display string
		want bool
	}{
		{"flow-root", true},
		{"inline-block", true},
		{"table", true},
		{"inline-table", true},
		{"table-cell", true},
		{"table-caption", true},
		{"flex", true},
		{"inline-flex", true},
		{"grid", true},
		{"inline-grid", true},
		{"block flow-root", true},
		{"flow-root block", true},
		{"inline flow-root", true},
		{"flow-root inline", true},
		{"block table", true},
		{"table block", true},
		{"inline table", true},
		{"table inline", true},
		{"block flex", true},
		{"flex block", true},
		{"inline flex", true},
		{"flex inline", true},
		{"block grid", true},
		{"grid block", true},
		{"inline grid", true},
		{"grid inline", true},
		{"list-item flow-root", true},
		{"flow-root list-item", true},
		{"block flow-root list-item", true},
		{"inline flow-root list-item", true},
		{"inline", false},
		{"block", false},
		{"flow", false},
		{"contents", false},
		{"none", false},
		{"block flow", false},
		{"inline flow", false},
		{"block ruby", false},
		{"inline grid flex", false},
		{"block block flow-root", false},
		{"inline inline flow-root", false},
		{"block flow-root grid", false},
		{"list-item block flow-root", true},
		{"unknown", false},
		{"", false},
		{"  BLOCK   FLOW-ROOT  ", true},
	}
	for _, tc := range tests {
		t.Run(tc.display, func(t *testing.T) {
			if got := displayEstablishesBlockFormattingContext(tc.display); got != tc.want {
				t.Errorf("displayEstablishesBlockFormattingContext(%q) = %t, want %t", tc.display, got, tc.want)
			}
		})
	}
}

func TestLayoutInlineDisplayClassification(t *testing.T) {
	tests := []struct {
		display string
		inline bool
		atomicBFC bool
	}{
		{"inline", true, false},
		{"inline-block", true, true},
		{"inline-table", true, false},
		{"inline-flex", true, false},
		{"inline-grid", true, false},
		{"inline flow", true, false},
		{"flow inline", true, false},
		{"inline flow-root", true, true},
		{"flow-root inline", true, true},
		{"inline table", true, false},
		{"table inline", true, false},
		{"inline flex", true, false},
		{"flex inline", true, false},
		{"inline grid", true, false},
		{"grid inline", true, false},
		{"inline ruby", true, false},
		{"ruby inline", true, false},
		{"inline list-item", true, false},
		{"list-item inline", true, false},
		{"inline flow list-item", true, false},
		{"flow inline list-item", true, false},
		{"inline flow-root list-item", true, true},
		{"flow-root inline list-item", true, true},
		{"list-item inline flow-root", true, true},
		{"block", false, false},
		{"block flow-root", false, false},
		{"flow-root block", false, false},
		{"table", false, false},
		{"flex", false, false},
		{"grid", false, false},
		{"inline table list-item", false, false},
		{"inline flex list-item", false, false},
		{"inline grid list-item", false, false},
		{"inline inline flow", false, false},
		{"inline flow grid", false, false},
		{"block inline flow", false, false},
		{"inline list-item list-item", false, false},
		{"unknown", false, false},
		{"", false, false},
		{"  INLINE   FLOW-ROOT  ", true, true},
	}
	for _, tc := range tests {
		t.Run(tc.display, func(t *testing.T) {
			if got := isInlineLevelDisplay(tc.display); got != tc.inline {
				t.Errorf("isInlineLevelDisplay(%q) = %t, want %t", tc.display, got, tc.inline)
			}
			if got := isAtomicInlineBlockDisplay(tc.display); got != tc.atomicBFC {
				t.Errorf("isAtomicInlineBlockDisplay(%q) = %t, want %t", tc.display, got, tc.atomicBFC)
			}
		})
	}
}

// TestLayoutAtomicInlineBlockContainsDescendantMarginsAndPreservesFollowingFlow
// verifies that supported atomic inline BFC forms contain their block child's
// vertical margins and remain an inline-level boundary for following blocks.
func TestLayoutAtomicInlineBlockContainsDescendantMarginsAndPreservesFollowingFlow(t *testing.T) {
	displays := []string{"inline-block", "inline flow-root", "inline flow-root list-item"}
	for _, display := range displays {
		t.Run(display, func(t *testing.T) {
			source := "<html><head><style>" +
				"html, body, .host { margin: 0; } " +
				".atomic { display: " + display + "; width: 100px; margin-top: 10px; margin-bottom: 5px; } " +
				".child { height: 10px; margin-top: 30px; margin-bottom: 40px; } " +
				".next { height: 10px; margin-top: 15px; }" +
				"</style></head><body><div class='host'>" +
				"<div class='atomic'><div class='child'></div></div>" +
				"<div class='next'></div></div></body></html>"
			doc, err := parseDocument(strings.NewReader(source))
			if err != nil {
				t.Fatal(err)
			}
			boxes, err := doc.Layout(800, 600)
			if err != nil {
				t.Fatal(err)
			}
			if len(boxes) != 1 || len(boxes[0].Children) != 1 {
				t.Fatalf("unexpected document layout: %+v", boxes)
			}
			if len(boxes[0].Children) != 1 || len(boxes[0].Children[0].Children) != 1 {
				t.Fatalf("unexpected html/body/host layout structure: %+v", boxes)
			}
			host := boxes[0].Children[0].Children[0]
			if len(host.Children) != 2 || len(host.Children[0].Children) != 1 {
				t.Fatalf("unexpected atomic inline/block sibling structure: %+v", host.Children)
			}
			atomic, next := host.Children[0], host.Children[1]
			child := atomic.Children[0]
			if atomic.TagName != "div" || atomic.Content.Y != 10 ||
				child.Content.Y != 40 || child.Content.Height != 10 ||
				atomic.Content.Height != 80 {
				t.Errorf("atomic inline BFC geometry: atomic=%+v child=%+v; want atomicY=10 height=80 and childY=40 height=10",
					atomic, child)
			}
			if next.Content.Y != 110 {
				t.Errorf("following block Y = %v, want 110 after atomic margins and its own top margin", next.Content.Y)
			}
			style := computeNodeStyle(doc.QuerySelector(".atomic").node, collectCSSRules(doc))
			if !isInlineLevelDisplay(style["display"]) ||
				!isAtomicInlineBlockDisplay(style["display"]) ||
				!establishesBlockFormattingContext(style) {
				t.Errorf("atomic display %q did not retain inline/BFC classification", style["display"])
			}
		})
	}
}

// TestLayoutAtomicInlineBFCFlattensNestedDisplayContentsDescendants verifies
// that block descendants promoted through nested display:contents wrappers
// still trigger atomic inline layout and remain inside its BFC margin boundary.
func TestLayoutAtomicInlineBFCFlattensNestedDisplayContentsDescendants(t *testing.T) {
	source := `<html><head><style>
		html, body, .host { margin: 0; }
		.host { display: flow-root; }
		.atomic { display: inline flow-root; width: 100px; margin-top: 10px; margin-bottom: 5px; }
		.contents { display: contents; }
		.child { height: 10px; margin-top: 30px; margin-bottom: 40px; }
		.next { height: 10px; margin-top: 15px; }
	</style></head><body><div class="host">
		<div class="atomic"><div class="contents"><div class="contents">
			<div class="child"></div>
		</div></div></div>
		<div class="next"></div>
	</div></body></html>`
	doc, err := parseDocument(strings.NewReader(source))
	if err != nil {
		t.Fatal(err)
	}
	boxes, err := doc.Layout(800, 600)
	if err != nil {
		t.Fatal(err)
	}
	host := boxes[0].Children[0].Children[0]
	if len(host.Children) != 2 {
		t.Fatalf("host children = %d, want atomic inline box and following block", len(host.Children))
	}
	atomic, next := host.Children[0], host.Children[1]
	if len(atomic.Children) != 1 {
		t.Fatalf("nested display:contents descendants produced %d atomic children, want one promoted block", len(atomic.Children))
	}
	child := atomic.Children[0]
	if atomic.Content.Y != 10 || child.Content.Y != 40 ||
		child.Content.Height != 10 || atomic.Content.Height != 80 {
		t.Errorf("nested contents atomic geometry: atomic=%+v child=%+v; want atomicY=10 height=80 and childY=40 height=10",
			atomic, child)
	}
	if next.Content.Y != 110 {
		t.Errorf("following block Y = %v, want 110 after atomic inline BFC", next.Content.Y)
	}
	if atomic.TagName != "div" || child.TagName != "div" {
		t.Errorf("unexpected promoted layout tags: atomic=%q child=%q", atomic.TagName, child.TagName)
	}
}

// TestLayoutAtomicInlineBFCFlattensMixedSignSiblingMarginsThroughContents verifies
// that positive and negative sibling margins collapse by preserving both extrema
// after descendants are promoted through nested display:contents wrappers.
func TestLayoutAtomicInlineBFCFlattensMixedSignSiblingMarginsThroughContents(t *testing.T) {
	source := `<html><head><style>
		html, body, .host { margin: 0; }
		.host { display: flow-root; }
		.atomic { display: inline flow-root; width: 100px; margin-top: 10px; margin-bottom: 5px; }
		.contents { display: contents; }
		.first { height: 10px; margin-top: 30px; margin-bottom: 30px; }
		.second { height: 10px; margin-top: -10px; margin-bottom: 40px; }
		.hidden { display: none; height: 500px; margin: 700px; }
		.next { height: 10px; margin-top: 15px; }
	</style></head><body><div class="host">
		<div class="atomic"><div class="contents"><div class="contents">
			<div class="first"></div><div class="hidden"></div><div class="second"></div>
		</div></div></div>
		<div class="next"></div>
	</div></body></html>`
	doc, err := parseDocument(strings.NewReader(source))
	if err != nil {
		t.Fatal(err)
	}
	boxes, err := doc.Layout(800, 600)
	if err != nil {
		t.Fatal(err)
	}
	if len(boxes) != 1 || len(boxes[0].Children) != 1 ||
		len(boxes[0].Children[0].Children) != 1 {
		t.Fatalf("unexpected html/body/host layout structure: %+v", boxes)
	}
	host := boxes[0].Children[0].Children[0]
	if len(host.Children) != 2 {
		t.Fatalf("host children = %d, want atomic inline box and following block", len(host.Children))
	}
	atomic, next := host.Children[0], host.Children[1]
	if len(atomic.Children) != 2 {
		t.Fatalf("nested contents produced %d atomic children, want two visible block siblings", len(atomic.Children))
	}
	first, second := atomic.Children[0], atomic.Children[1]
	// The adjoining margins collapse to max(30, -10) + min(30, -10) = 20px.
	if first.Content.Y != 40 || first.Content.Height != 10 ||
		second.Content.Y != 70 || second.Content.Height != 10 {
		t.Errorf("mixed-sign promoted sibling geometry: first=%+v second=%+v; want firstY=40 secondY=70 and a 20px collapsed gap",
			first, second)
	}
	if atomic.Content.Y != 10 || atomic.Content.Height != 110 {
		t.Errorf("atomic inline BFC geometry: %+v; want y=10 height=110 including first/last child margins", atomic)
	}
	// Atomic inline boxes retain an inline-level boundary: their bottom
	// margin and the following block's top margin are applied separately.
	// The 5px + 15px outer margins therefore add to the 110px atomic height.
	if next.Content.Y != 140 {
		t.Errorf("following block Y = %v, want 140 after atomic box and separate outer margins", next.Content.Y)
	}
}

// TestLayoutAtomicInlineBFCFlattensMultipleBlockSiblingsThroughContents verifies
// that multiple visible blocks promoted through nested display:contents wrappers
// retain sibling margin collapse inside an atomic inline BFC.
func TestLayoutAtomicInlineBFCFlattensMultipleBlockSiblingsThroughContents(t *testing.T) {
	source := `<html><head><style>
		html, body, .host { margin: 0; }
		.host { display: flow-root; }
		.atomic { display: inline flow-root; width: 100px; margin-top: 10px; margin-bottom: 5px; }
		.contents { display: contents; }
		.first { height: 10px; margin-top: 30px; margin-bottom: 20px; }
		.second { height: 10px; margin-top: 40px; margin-bottom: 50px; }
		.hidden { display: none; height: 500px; margin: 700px; }
		.next { height: 10px; margin-top: 15px; }
	</style></head><body><div class="host">
		<div class="atomic"><div class="contents"><div class="contents">
			<div class="first"></div><div class="hidden"></div><div class="second"></div>
		</div></div></div>
		<div class="next"></div>
	</div></body></html>`
	doc, err := parseDocument(strings.NewReader(source))
	if err != nil {
		t.Fatal(err)
	}
	boxes, err := doc.Layout(800, 600)
	if err != nil {
		t.Fatal(err)
	}
	if len(boxes) != 1 || len(boxes[0].Children) != 1 ||
		len(boxes[0].Children[0].Children) != 1 {
		t.Fatalf("unexpected html/body/host layout structure: %+v", boxes)
	}
	host := boxes[0].Children[0].Children[0]
	if len(host.Children) != 2 {
		t.Fatalf("host children = %d, want atomic inline box and following block", len(host.Children))
	}
	atomic, next := host.Children[0], host.Children[1]
	if len(atomic.Children) != 2 {
		t.Fatalf("nested contents produced %d atomic children, want two visible block siblings", len(atomic.Children))
	}
	first, second := atomic.Children[0], atomic.Children[1]
	if first.Content.Y != 40 || first.Content.Height != 10 ||
		second.Content.Y != 90 || second.Content.Height != 10 {
		t.Errorf("promoted sibling geometry: first=%+v second=%+v; want firstY=40 secondY=90 and both heights=10 (40px collapsed sibling gap)",
			first, second)
	}
	if atomic.Content.Y != 10 || atomic.Content.Height != 140 {
		t.Errorf("atomic inline BFC geometry: %+v; want y=10 height=140 including first/last child margins", atomic)
	}
	if next.Content.Y != 170 {
		t.Errorf("following block Y = %v, want 170 after atomic box and adjoining outer margins", next.Content.Y)
	}
}

// TestLayoutAtomicInlineBFCSkipsDisplayNoneDescendantsThroughContents verifies
// that hidden descendants are omitted while visible block descendants promoted
// through display:contents remain inside the atomic inline formatting context.
func TestLayoutAtomicInlineBFCSkipsDisplayNoneDescendantsThroughContents(t *testing.T) {
	source := `<html><head><style>
		html, body, .host { margin: 0; }
		.host { display: flow-root; }
		.atomic { display: inline flow-root; width: 100px; margin-top: 10px; margin-bottom: 5px; }
		.contents { display: contents; }
		.hidden { display: none; height: 90px; margin-top: 70px; margin-bottom: 80px; }
		.child { height: 10px; margin-top: 30px; margin-bottom: 40px; }
		.next { height: 10px; margin-top: 15px; }
	</style></head><body><div class="host">
		<div class="atomic"><div class="contents">
			<div class="hidden"></div>
			<div class="contents"><div class="child"></div><div class="hidden"></div></div>
		</div></div>
		<div class="next"></div>
	</div></body></html>`
	doc, err := parseDocument(strings.NewReader(source))
	if err != nil {
		t.Fatal(err)
	}
	boxes, err := doc.Layout(800, 600)
	if err != nil {
		t.Fatal(err)
	}
	if len(boxes) != 1 || len(boxes[0].Children) != 1 ||
		len(boxes[0].Children[0].Children) != 1 {
		t.Fatalf("unexpected html/body/host layout structure: %+v", boxes)
	}
	host := boxes[0].Children[0].Children[0]
	if len(host.Children) != 2 {
		t.Fatalf("host children = %d, want atomic inline box and following block", len(host.Children))
	}
	atomic, next := host.Children[0], host.Children[1]
	if len(atomic.Children) != 1 {
		t.Fatalf("display:none descendants produced %d atomic children, want only the visible promoted block", len(atomic.Children))
	}
	child := atomic.Children[0]
	if child.Content.Y != 40 || child.Content.Height != 10 ||
		atomic.Content.Y != 10 || atomic.Content.Height != 80 {
		t.Errorf("hidden descendants affected atomic geometry: atomic=%+v child=%+v; want atomicY=10 height=80 and childY=40 height=10",
			atomic, child)
	}
	if next.Content.Y != 110 {
		t.Errorf("following block Y = %v, want 110 after atomic inline BFC", next.Content.Y)
	}
	if atomic.TagName != "div" || child.TagName != "div" {
		t.Errorf("unexpected visible layout tags: atomic=%q child=%q", atomic.TagName, child.TagName)
	}
}

func TestLayoutBFCTriggersContainDescendantMarginsAndPreserveSiblingFlow(t *testing.T) {
	tests := []struct {
		name, declaration string
	}{
		{name: "flow-root display", declaration: "display: flow-root;"},
		{name: "overflow hidden", declaration: "overflow: hidden;"},
		{name: "overflow auto", declaration: "overflow: auto;"},
		{name: "overflow scroll", declaration: "overflow: scroll;"},
		{name: "overflow overlay", declaration: "overflow: overlay;"},
		{name: "overflow axis coercion", declaration: "overflow-x: visible; overflow-y: scroll;"},
		{name: "layout containment", declaration: "contain: layout;"},
		{name: "paint containment", declaration: "contain: paint;"},
		{name: "content containment", declaration: "contain: content;"},
		{name: "strict containment", declaration: "contain: strict;"},
		{name: "content visibility auto", declaration: "content-visibility: auto;"},
		{name: "content visibility hidden", declaration: "content-visibility: hidden;"},
		{name: "size query container", declaration: "container-type: size;"},
		{name: "inline-size query container", declaration: "container-type: inline-size;"},
		{name: "flex formatting context", declaration: "display: flex;"},
		{name: "grid formatting context", declaration: "display: grid;"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			source := "<html><head><style>" +
				"html, body { margin: 0; } " +
				".parent { " + tc.declaration + " margin-top: 10px; margin-bottom: 20px; } " +
				".child { height: 10px; margin-top: 30px; margin-bottom: 40px; } " +
				".next { height: 10px; margin-top: 15px; }" +
				"</style></head><body>" +
				"<div class='parent'><div class='child'></div></div>" +
				"<div class='next'></div></body></html>"
			doc, err := parseDocument(strings.NewReader(source))
			if err != nil {
				t.Fatal(err)
			}
			boxes, err := doc.Layout(800, 600)
			if err != nil {
				t.Fatal(err)
			}
			body := boxes[0].Children[0]
			if len(body.Children) != 2 || len(body.Children[0].Children) != 1 {
				t.Fatalf("unexpected BFC parent/child/sibling structure: %+v", body.Children)
			}
			parent, next := body.Children[0], body.Children[1]
			child := parent.Children[0]
			if parent.Content.Y != 10 || child.Content.Y != 40 ||
				parent.Content.Height != 80 || next.Content.Y != 110 {
				t.Errorf("BFC margin isolation mismatch: parent=%+v child=%+v next=%+v; want parentY=10 childY=40 parentHeight=80 nextY=110",
					parent, child, next)
			}
			node := doc.QuerySelector(".parent")
			if node == nil || node.node == nil {
				t.Fatal("missing parent source node")
			}
			style := computeNodeStyle(node.node, collectCSSRules(doc))
			if !establishesBlockFormattingContext(style) {
				t.Errorf("test declaration %q did not establish a BFC in computed style", tc.declaration)
			}
		})
	}
}

func TestLayoutFlowRootContainsChildMarginsAndPreservesSiblingFlow(t *testing.T) {
	source := `<html><head><style>
		body { margin: 0; }
		.parent { display: flow-root; margin-top: 10px; margin-bottom: 0; }
		.child { height: 10px; margin-top: 30px; margin-bottom: 0; }
		.next { height: 10px; margin-top: 20px; }
	</style></head><body>
		<div class="parent"><div class="child"></div></div>
		<div class="next"></div>
	</body></html>`
	doc, err := parseDocument(strings.NewReader(source))
	if err != nil {
		t.Fatal(err)
	}
	boxes, err := doc.Layout(800, 600)
	if err != nil {
		t.Fatal(err)
	}
	body := boxes[0].Children[0]
	if len(body.Children) != 2 {
		t.Fatalf("body children = %d, want 2", len(body.Children))
	}
	parent, next := body.Children[0], body.Children[1]
	if len(parent.Children) != 1 {
		t.Fatalf("flow-root children = %d, want 1", len(parent.Children))
	}
	child := parent.Children[0]
	if parent.Content.Y != 10 || child.Content.Y != 40 || parent.Content.Height != 40 || next.Content.Y != 70 {
		t.Fatalf("flow-root margin boundary mismatch: parent=%+v child=%+v next=%+v; want parentY=10 childY=40 parentHeight=40 nextY=70",
			parent, child, next)
	}
}

func TestLayoutListItemFlowRootContainsDescendantMargins(t *testing.T) {
	displays := []string{
		"block flow-root list-item",
		"block list-item flow-root",
		"flow-root block list-item",
		"flow-root list-item block",
		"list-item block flow-root",
		"list-item flow-root block",
	}
	for _, display := range displays {
		t.Run(display, func(t *testing.T) {
			source := `<html><head><style>
				body { margin: 0; }
				.parent { display: DISPLAY; margin-top: 10px; margin-bottom: 0; }
				.child { height: 10px; margin-top: 30px; margin-bottom: 0; }
				.next { height: 10px; margin-top: 20px; }
			</style></head><body>
				<div class="parent"><div class="child"></div></div>
				<div class="next"></div>
			</body></html>`
			source = strings.ReplaceAll(source, "DISPLAY", display)
			doc, err := parseDocument(strings.NewReader(source))
			if err != nil { t.Fatal(err) }
			boxes, err := doc.Layout(800, 600)
			if err != nil { t.Fatal(err) }
			body := boxes[0].Children[0]
			if len(body.Children) != 2 || len(body.Children[0].Children) != 1 {
				t.Fatalf("unexpected list-item flow-root structure: %+v", body.Children)
			}
			parent, next := body.Children[0], body.Children[1]
			child := parent.Children[0]
			if parent.Content.Y != 10 || child.Content.Y != 40 ||
				parent.Content.Height != 40 || next.Content.Y != 70 {
				t.Fatalf("%q did not contain child margin while preserving following flow: parent=%+v child=%+v next=%+v; want parentY=10 childY=40 parentHeight=40 nextY=70",
					display, parent, child, next)
			}
		})
	}
}

func TestLayoutFlowRootPreservesExternalSiblingMarginCollapse(t *testing.T) {
	source := `<html><head><style>
		body { margin: 0; }
		.previous { height: 10px; margin-top: 0; margin-bottom: 30px; }
		.parent { display: flow-root; margin-top: 20px; margin-bottom: -10px; }
		.child { height: 10px; margin-top: 30px; margin-bottom: 0; }
		.next { height: 10px; margin-top: 20px; }
	</style></head><body>
		<div class="previous"></div>
		<div class="parent"><div class="child"></div></div>
		<div class="next"></div>
	</body></html>`
	doc, err := parseDocument(strings.NewReader(source))
	if err != nil {
		t.Fatal(err)
	}
	boxes, err := doc.Layout(800, 600)
	if err != nil {
		t.Fatal(err)
	}
	body := boxes[0].Children[0]
	if len(body.Children) != 3 {
		t.Fatalf("body children = %d, want 3", len(body.Children))
	}
	previous, parent, next := body.Children[0], body.Children[1], body.Children[2]
	if len(parent.Children) != 1 {
		t.Fatalf("flow-root children = %d, want 1", len(parent.Children))
	}
	child := parent.Children[0]
	// The previous/flow-root top margins collapse to 30px. The child's
	// 30px top margin remains contained. Outside the flow-root, its -10px
	// bottom margin collapses with the next sibling's 20px top margin to 10px.
	if previous.Content.Y != 0 || parent.Content.Y != 40 || child.Content.Y != 70 ||
		parent.Content.Height != 40 || next.Content.Y != 90 {
		t.Fatalf("flow-root external margin collapse mismatch: previous=%+v parent=%+v child=%+v next=%+v; want previousY=0 parentY=40 childY=70 parentHeight=40 nextY=90",
			previous, parent, child, next)
	}
}

func TestLayoutNestedFlowRootContainsDescendantMargins(t *testing.T) {
	layoutWithChildMargin := func(margin string) (*LayoutBox, *LayoutBox, *LayoutBox) {
		t.Helper()
		source := `<html><head><style>
			body { margin: 0; }
			.previous { height: 10px; margin-bottom: 15px; }
			.outer { margin-top: 5px; margin-bottom: 0; }
			.root { display: flow-root; margin: 0; }
			.child { height: 10px; margin-top: CHILD_MARGIN; margin-bottom: 0; }
			.next { height: 10px; margin-top: 10px; }
		</style></head><body>
			<div class="previous"></div>
			<div class="outer"><div class="root"><div class="child"></div></div></div>
			<div class="next"></div>
		</body></html>`
		source = strings.ReplaceAll(source, "CHILD_MARGIN", margin)
		doc, err := parseDocument(strings.NewReader(source))
		if err != nil {
			t.Fatal(err)
		}
		boxes, err := doc.Layout(800, 600)
		if err != nil {
			t.Fatal(err)
		}
		body := boxes[0].Children[0]
		if len(body.Children) != 3 {
			t.Fatalf("body children = %d, want 3", len(body.Children))
		}
		outer, next := body.Children[1], body.Children[2]
		if len(outer.Children) != 1 || len(outer.Children[0].Children) != 1 {
			t.Fatalf("expected outer > flow-root > child, outer=%+v", outer)
		}
		return outer, outer.Children[0], next
	}

	outerSmall, rootSmall, nextSmall := layoutWithChildMargin("20px")
	outerLarge, rootLarge, nextLarge := layoutWithChildMargin("50px")
	childSmall, childLarge := rootSmall.Children[0], rootLarge.Children[0]
	if childSmall.Content.Y-rootSmall.Content.Y != 20 || childLarge.Content.Y-rootLarge.Content.Y != 50 {
		t.Fatalf("nested flow-root did not contain child margins: small root=%+v child=%+v; large root=%+v child=%+v",
			rootSmall, childSmall, rootLarge, childLarge)
	}
	if rootLarge.Content.Height-rootSmall.Content.Height != 30 ||
		outerLarge.Content.Height-outerSmall.Content.Height != 30 ||
		nextLarge.Content.Y-nextSmall.Content.Y != 30 {
		t.Fatalf("nested flow-root margin escaped or was lost: small outer=%+v root=%+v next=%+v; large outer=%+v root=%+v next=%+v",
			outerSmall, rootSmall, nextSmall, outerLarge, rootLarge, nextLarge)
	}
	if outerSmall.Content.Y != outerLarge.Content.Y {
		t.Fatalf("descendant margin changed outer container position: smallY=%v largeY=%v", outerSmall.Content.Y, outerLarge.Content.Y)
	}
}

func TestLayoutNestedEmptyBlockChainStopsAtFlowRootMarginBoundary(t *testing.T) {
	layoutWithChildMargin := func(margin string) (*LayoutBox, *LayoutBox, *LayoutBox, *LayoutBox) {
		t.Helper()
		source := `<html><head><style>
			body { margin: 0; }
			.previous { height: 10px; margin-bottom: 20px; }
			.outer { margin-top: 5px; margin-bottom: 10px; }
			.empty-a { margin-top: 15px; margin-bottom: -5px; }
			.empty-b { margin-top: -10px; margin-bottom: 8px; }
			.root { display: flow-root; margin-top: 7px; margin-bottom: -3px; }
			.child { height: 10px; margin-top: CHILD_MARGIN; margin-bottom: 0; }
			.next { height: 10px; margin-top: 12px; }
		</style></head><body>
			<div class="previous"></div>
			<div class="outer"><div class="empty-a"><div class="empty-b"><div class="root"><div class="child"></div></div></div></div></div>
			<div class="next"></div>
		</body></html>`
		source = strings.ReplaceAll(source, "CHILD_MARGIN", margin)
		doc, err := parseDocument(strings.NewReader(source))
		if err != nil {
			t.Fatal(err)
		}
		boxes, err := doc.Layout(800, 600)
		if err != nil {
			t.Fatal(err)
		}
		body := boxes[0].Children[0]
		if len(body.Children) != 3 {
			t.Fatalf("body children = %d, want 3", len(body.Children))
		}
		outer, next := body.Children[1], body.Children[2]
		if len(outer.Children) != 1 || len(outer.Children[0].Children) != 1 ||
			len(outer.Children[0].Children[0].Children) != 1 ||
			len(outer.Children[0].Children[0].Children[0].Children) != 1 {
			t.Fatalf("unexpected nested block structure: outer=%+v", outer)
		}
		emptyA := outer.Children[0]
		emptyB := emptyA.Children[0]
		root := emptyB.Children[0]
		return outer, emptyA, root, next
	}

	outerSmall, emptyASmall, rootSmall, nextSmall := layoutWithChildMargin("20px")
	outerLarge, emptyALarge, rootLarge, nextLarge := layoutWithChildMargin("50px")
	if rootSmall.Content.Height != 30 || rootLarge.Content.Height != 60 {
		t.Fatalf("flow-root should contain descendant top margin: small=%+v large=%+v", rootSmall, rootLarge)
	}
	if outerLarge.Content.Height-outerSmall.Content.Height != 30 ||
		emptyALarge.Content.Height-emptyASmall.Content.Height != 30 ||
		nextLarge.Content.Y-nextSmall.Content.Y != 30 {
		t.Fatalf("descendant margin did not propagate only through ancestor flow height: small outer=%+v empty=%+v root=%+v next=%+v; large outer=%+v empty=%+v root=%+v next=%+v",
			outerSmall, emptyASmall, rootSmall, nextSmall, outerLarge, emptyALarge, rootLarge, nextLarge)
	}
	if outerSmall.Content.Y != outerLarge.Content.Y ||
		emptyASmall.Content.Y != emptyALarge.Content.Y ||
		rootSmall.Content.Y != rootLarge.Content.Y {
		t.Fatalf("descendant margin escaped through the flow-root top boundary: small outer=%+v empty=%+v root=%+v; large outer=%+v empty=%+v root=%+v",
			outerSmall, emptyASmall, rootSmall, outerLarge, emptyALarge, rootLarge)
	}
}

func TestLayoutFlowRootSiblingMarginsStayExternalToDescendantStrut(t *testing.T) {
	layout := func(childMargin string) (*LayoutBox, *LayoutBox, *LayoutBox, *LayoutBox) {
		t.Helper()
		source := `<html><head><style>
			body { margin: 0; }
			.previous { height: 10px; margin-bottom: 30px; }
			.root { display: flow-root; margin-top: 20px; margin-bottom: -10px; }
			.child { height: 10px; margin-top: CHILD_MARGIN; margin-bottom: 0; }
			.next { height: 10px; margin-top: 15px; }
		</style></head><body>
			<div class="previous"></div><div class="root"><div class="child"></div></div><div class="next"></div>
		</body></html>`
		source = strings.ReplaceAll(source, "CHILD_MARGIN", childMargin)
		doc, err := parseDocument(strings.NewReader(source))
		if err != nil {
			t.Fatal(err)
		}
		boxes, err := doc.Layout(800, 600)
		if err != nil {
			t.Fatal(err)
		}
		body := boxes[0].Children[0]
		if len(body.Children) != 3 || len(body.Children[1].Children) != 1 {
			t.Fatalf("unexpected flow-root sibling structure: %+v", body.Children)
		}
		return body.Children[0], body.Children[1], body.Children[1].Children[0], body.Children[2]
	}

	previousSmall, rootSmall, childSmall, nextSmall := layout("20px")
	previousLarge, rootLarge, childLarge, nextLarge := layout("50px")
	if rootSmall.Content.Height != 30 || rootLarge.Content.Height != 60 {
		t.Fatalf("flow-root should contain child top margin: small=%+v large=%+v", rootSmall, rootLarge)
	}
	if rootSmall.Content.Y-(previousSmall.Content.Y+previousSmall.Content.Height) != 30 ||
		rootLarge.Content.Y-(previousLarge.Content.Y+previousLarge.Content.Height) != 30 {
		t.Fatalf("external preceding sibling margin strut changed: previous/root small=%+v/%+v large=%+v/%+v",
			previousSmall, rootSmall, previousLarge, rootLarge)
	}
	if nextSmall.Content.Y-(rootSmall.Content.Y+rootSmall.Content.Height) != 5 ||
		nextLarge.Content.Y-(rootLarge.Content.Y+rootLarge.Content.Height) != 5 {
		t.Fatalf("external following sibling margin strut changed: root/next small=%+v/%+v large=%+v/%+v",
			rootSmall, nextSmall, rootLarge, nextLarge)
	}
	if childSmall.Content.Y-rootSmall.Content.Y != 20 ||
		childLarge.Content.Y-rootLarge.Content.Y != 50 ||
		nextLarge.Content.Y-nextSmall.Content.Y != 30 {
		t.Fatalf("descendant margin containment/flow propagation mismatch: small child/root/next=%+v/%+v/%+v large=%+v/%+v/%+v",
			childSmall, rootSmall, nextSmall, childLarge, rootLarge, nextLarge)
	}
}

func TestLayoutNestedEmptyAncestorContainsMixedSignedBFCMargins(t *testing.T) {
	layout := func(childTop string) (*LayoutBox, *LayoutBox, *LayoutBox, *LayoutBox, *LayoutBox) {
		t.Helper()
		source := `<html><head><style>
			body { margin: 0; }
			.previous { height: 10px; margin-bottom: 25px; }
			.outer { margin-top: 20px; margin-bottom: -15px; }
			.empty { margin-top: -10px; margin-bottom: 12px; }
			.isolated { overflow: hidden; margin-top: 7px; margin-bottom: -11px; }
			.child { height: 10px; margin-top: CHILD_TOP; margin-bottom: -5px; }
			.next { height: 10px; margin-top: -5px; }
		</style></head><body>
			<div class="previous"></div>
			<div class="outer"><div class="empty"><div class="isolated"><div class="child"></div></div></div></div>
			<div class="next"></div>
		</body></html>`
		source = strings.ReplaceAll(source, "CHILD_TOP", childTop)
		doc, err := parseDocument(strings.NewReader(source))
		if err != nil { t.Fatal(err) }
		boxes, err := doc.Layout(800, 600)
		if err != nil { t.Fatal(err) }
		body := boxes[0].Children[0]
		if len(body.Children) != 3 { t.Fatalf("body children = %d, want 3", len(body.Children)) }
		outer, next := body.Children[1], body.Children[2]
		if len(outer.Children) != 1 || len(outer.Children[0].Children) != 1 ||
			len(outer.Children[0].Children[0].Children) != 1 {
			t.Fatalf("unexpected nested BFC structure: outer=%+v", outer)
		}
		empty := outer.Children[0]
		isolated := empty.Children[0]
		return body.Children[0], outer, empty, isolated, next
	}

	previousSmall, outerSmall, emptySmall, isolatedSmall, nextSmall := layout("10px")
	previousLarge, outerLarge, emptyLarge, isolatedLarge, nextLarge := layout("40px")
	if isolatedLarge.Content.Height-isolatedSmall.Content.Height != 30 ||
		outerLarge.Content.Height-outerSmall.Content.Height != 30 ||
		emptyLarge.Content.Height-emptySmall.Content.Height != 30 ||
		nextLarge.Content.Y-nextSmall.Content.Y != 30 {
		t.Fatalf("mixed signed descendant margin should affect only contained flow by 30px: small previous/outer/empty/BFC/next=%+v/%+v/%+v/%+v/%+v; large=%+v/%+v/%+v/%+v/%+v",
			previousSmall, outerSmall, emptySmall, isolatedSmall, nextSmall,
			previousLarge, outerLarge, emptyLarge, isolatedLarge, nextLarge)
	}
	if previousSmall.Content.Y != previousLarge.Content.Y ||
		outerSmall.Content.Y != outerLarge.Content.Y ||
		emptySmall.Content.Y != emptyLarge.Content.Y ||
		isolatedSmall.Content.Y != isolatedLarge.Content.Y {
		t.Fatalf("descendant margin escaped through an ancestor/BFC top boundary: small outer/empty/BFC=%+v/%+v/%+v; large=%+v/%+v/%+v",
			outerSmall, emptySmall, isolatedSmall, outerLarge, emptyLarge, isolatedLarge)
	}
	previousGapSmall := outerSmall.Content.Y - (previousSmall.Content.Y + previousSmall.Content.Height)
	previousGapLarge := outerLarge.Content.Y - (previousLarge.Content.Y + previousLarge.Content.Height)
	nextGapSmall := nextSmall.Content.Y - (outerSmall.Content.Y + outerSmall.Content.Height)
	nextGapLarge := nextLarge.Content.Y - (outerLarge.Content.Y + outerLarge.Content.Height)
	if previousGapSmall != previousGapLarge || nextGapSmall != nextGapLarge {
		t.Fatalf("external sibling margin gaps changed when only the contained descendant margin changed: previous gaps=%v/%v, next gaps=%v/%v",
			previousGapSmall, previousGapLarge, nextGapSmall, nextGapLarge)
	}
}

func TestLayoutNestedBFCDescendantMarginsStayWithinInnermostContext(t *testing.T) {
	layout := func(descendantTop string) (*LayoutBox, *LayoutBox, *LayoutBox, *LayoutBox, *LayoutBox, *LayoutBox) {
		t.Helper()
		source := `<html><head><style>
			body { margin: 0; }
			.outer { overflow: hidden; margin-top: 13px; margin-bottom: -7px; }
			.before { height: 10px; margin-bottom: 18px; }
			.middle { display: flow-root; margin-top: -6px; margin-bottom: 11px; }
			.inner { overflow: hidden; margin-top: 9px; margin-bottom: -4px; }
			.descendant { height: 10px; margin-top: DESCENDANT_TOP; margin-bottom: -23px; }
			.after { height: 10px; margin-top: 5px; }
			.outside { height: 10px; margin-top: 16px; }
		</style></head><body>
			<div class="outer">
				<div class="before"></div>
				<div class="middle"><div class="inner"><div class="descendant"></div></div></div>
				<div class="after"></div>
			</div>
			<div class="outside"></div>
		</body></html>`
		source = strings.ReplaceAll(source, "DESCENDANT_TOP", descendantTop)
		doc, err := parseDocument(strings.NewReader(source))
		if err != nil { t.Fatal(err) }
		boxes, err := doc.Layout(800, 600)
		if err != nil { t.Fatal(err) }
		body := boxes[0].Children[0]
		if len(body.Children) != 2 { t.Fatalf("body children = %d, want 2", len(body.Children)) }
		outer, outside := body.Children[0], body.Children[1]
		if len(outer.Children) != 3 || len(outer.Children[1].Children) != 1 ||
			len(outer.Children[1].Children[0].Children) != 1 {
			t.Fatalf("unexpected nested BFC structure: outer=%+v", outer)
		}
		middle := outer.Children[1]
		inner := middle.Children[0]
		return outer, outer.Children[0], middle, inner, outer.Children[2], outside
	}

	outerSmall, beforeSmall, middleSmall, innerSmall, afterSmall, outsideSmall := layout("15px")
	outerLarge, beforeLarge, middleLarge, innerLarge, afterLarge, outsideLarge := layout("45px")
	if innerLarge.Content.Height-innerSmall.Content.Height != 30 ||
		middleLarge.Content.Height-middleSmall.Content.Height != 30 ||
		outerLarge.Content.Height-outerSmall.Content.Height != 30 ||
		afterLarge.Content.Y-afterSmall.Content.Y != 30 ||
		outsideLarge.Content.Y-outsideSmall.Content.Y != 30 {
		t.Fatalf("innermost descendant margin should propagate through BFC heights by 30px: small outer/before/middle/inner/after/outside=%+v/%+v/%+v/%+v/%+v/%+v; large=%+v/%+v/%+v/%+v/%+v/%+v",
			outerSmall, beforeSmall, middleSmall, innerSmall, afterSmall, outsideSmall,
			outerLarge, beforeLarge, middleLarge, innerLarge, afterLarge, outsideLarge)
	}
	if outerSmall.Content.Y != outerLarge.Content.Y ||
		middleSmall.Content.Y != middleLarge.Content.Y ||
		innerSmall.Content.Y != innerLarge.Content.Y ||
		beforeSmall.Content.Y != beforeLarge.Content.Y {
		t.Fatalf("innermost descendant margin escaped across a nested BFC top boundary: small outer/middle/inner=%+v/%+v/%+v; large=%+v/%+v/%+v",
			outerSmall, middleSmall, innerSmall, outerLarge, middleLarge, innerLarge)
	}
	beforeGapSmall := middleSmall.Content.Y - (beforeSmall.Content.Y + beforeSmall.Content.Height)
	beforeGapLarge := middleLarge.Content.Y - (beforeLarge.Content.Y + beforeLarge.Content.Height)
	afterGapSmall := afterSmall.Content.Y - (middleSmall.Content.Y + middleSmall.Content.Height)
	afterGapLarge := afterLarge.Content.Y - (middleLarge.Content.Y + middleLarge.Content.Height)
	if beforeGapSmall != beforeGapLarge || afterGapSmall != afterGapLarge {
		t.Fatalf("sibling margin gaps inside outer BFC changed with innermost descendant margin: before=%v/%v after=%v/%v",
			beforeGapSmall, beforeGapLarge, afterGapSmall, afterGapLarge)
	}
}

func TestLayoutAdjacentBFCsCollapseOnlyTheirOwnSiblingMargins(t *testing.T) {
	layout := func(firstChildTop string) (*LayoutBox, *LayoutBox, *LayoutBox, *LayoutBox, *LayoutBox) {
		t.Helper()
		source := `<html><head><style>
			body { margin: 0; }
			.previous { height: 10px; margin-bottom: 24px; }
			.first { overflow: hidden; margin-top: 12px; margin-bottom: -30px; }
			.first-child { height: 10px; margin-top: FIRST_CHILD_TOP; margin-bottom: -8px; }
			.second { display: flow-root; margin-top: 18px; margin-bottom: -6px; }
			.second-child { height: 10px; margin-top: -20px; margin-bottom: 9px; }
			.next { height: 10px; margin-top: 14px; }
		</style></head><body>
			<div class="previous"></div>
			<div class="first"><div class="first-child"></div></div>
			<div class="second"><div class="second-child"></div></div>
			<div class="next"></div>
		</body></html>`
		source = strings.ReplaceAll(source, "FIRST_CHILD_TOP", firstChildTop)
		doc, err := parseDocument(strings.NewReader(source))
		if err != nil { t.Fatal(err) }
		boxes, err := doc.Layout(800, 600)
		if err != nil { t.Fatal(err) }
		body := boxes[0].Children[0]
		if len(body.Children) != 4 || len(body.Children[1].Children) != 1 ||
			len(body.Children[2].Children) != 1 {
			t.Fatalf("unexpected adjacent BFC structure: %+v", body.Children)
		}
		return body.Children[0], body.Children[1], body.Children[1].Children[0],
			body.Children[2], body.Children[3]
	}

	previousSmall, firstSmall, firstChildSmall, secondSmall, nextSmall := layout("10px")
	previousLarge, firstLarge, firstChildLarge, secondLarge, nextLarge := layout("40px")
	if firstLarge.Content.Height-firstSmall.Content.Height != 30 ||
		secondLarge.Content.Y-secondSmall.Content.Y != 30 ||
		nextLarge.Content.Y-nextSmall.Content.Y != 30 {
		t.Fatalf("first BFC descendant margin delta should propagate by 30px: small previous/first/child/second/next=%+v/%+v/%+v/%+v/%+v; large=%+v/%+v/%+v/%+v/%+v",
			previousSmall, firstSmall, firstChildSmall, secondSmall, nextSmall,
			previousLarge, firstLarge, firstChildLarge, secondLarge, nextLarge)
	}
	if previousSmall.Content.Y != previousLarge.Content.Y ||
		firstSmall.Content.Y != firstLarge.Content.Y ||
		firstChildSmall.Content.Y-firstSmall.Content.Y != 10 ||
		firstChildLarge.Content.Y-firstLarge.Content.Y != 40 {
		t.Fatalf("first BFC internal margin leaked into its top edge: small=%+v/%+v large=%+v/%+v",
			firstSmall, firstChildSmall, firstLarge, firstChildLarge)
	}
	gapSmall := secondSmall.Content.Y - (firstSmall.Content.Y + firstSmall.Content.Height)
	gapLarge := secondLarge.Content.Y - (firstLarge.Content.Y + firstLarge.Content.Height)
	if gapSmall != gapLarge {
		t.Fatalf("adjacent BFC external margins should collapse independently of internal descendant margin: gaps=%v/%v, first=%+v/%+v second=%+v/%+v",
			gapSmall, gapLarge, firstSmall, firstLarge, secondSmall, secondLarge)
	}
	if nextSmall.Content.Y-(secondSmall.Content.Y+secondSmall.Content.Height) !=
		nextLarge.Content.Y-(secondLarge.Content.Y+secondLarge.Content.Height) {
		t.Fatalf("second BFC bottom sibling gap changed: small=%+v/%+v large=%+v/%+v",
			nextSmall, secondSmall, nextLarge, secondLarge)
	}
}

func TestLayoutAdjacentBFCSignedSiblingMarginsExcludeDescendantMargins(t *testing.T) {
	tests := []struct {
		name string
		firstBottom string
		secondTop string
		wantGap float64
	}{
		{name: "negative pair", firstBottom: "-20px", secondTop: "-35px", wantGap: -35},
		{name: "positive and negative", firstBottom: "30px", secondTop: "-12px", wantGap: 18},
		{name: "negative and positive", firstBottom: "-14px", secondTop: "25px", wantGap: 11},
		{name: "positive pair", firstBottom: "22px", secondTop: "35px", wantGap: 35},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			layout := func(descendantTop string) (*LayoutBox, *LayoutBox, *LayoutBox) {
				t.Helper()
				source := `<html><head><style>
					body { margin: 0; }
					.first { overflow: hidden; margin-bottom: ` + tc.firstBottom + `; }
					.first-child { height: 10px; margin-top: ` + descendantTop + `; margin-bottom: -45px; }
					.second { display: flow-root; margin-top: ` + tc.secondTop + `; }
					.second-child { height: 10px; margin-top: -55px; margin-bottom: 65px; }
				</style></head><body>
					<div class="first"><div class="first-child"></div></div>
					<div class="second"><div class="second-child"></div></div>
				</body></html>`
				doc, err := parseDocument(strings.NewReader(source))
				if err != nil { t.Fatal(err) }
				boxes, err := doc.Layout(800, 600)
				if err != nil { t.Fatal(err) }
				body := boxes[0].Children[0]
				if len(body.Children) != 2 || len(body.Children[0].Children) != 1 ||
					len(body.Children[1].Children) != 1 {
					t.Fatalf("unexpected adjacent BFC structure: %+v", body.Children)
				}
				return body.Children[0], body.Children[0].Children[0], body.Children[1]
			}

			firstSmall, childSmall, secondSmall := layout("10px")
			firstLarge, childLarge, secondLarge := layout("40px")
			gapSmall := secondSmall.Content.Y - (firstSmall.Content.Y + firstSmall.Content.Height)
			gapLarge := secondLarge.Content.Y - (firstLarge.Content.Y + firstLarge.Content.Height)
			if gapSmall != tc.wantGap || gapLarge != tc.wantGap {
				t.Fatalf("external BFC sibling margins collapsed to %v/%v, want %v; first=%+v/%+v second=%+v/%+v",
					gapSmall, gapLarge, tc.wantGap, firstSmall, firstLarge, secondSmall, secondLarge)
			}
			if firstSmall.Content.Height != 0 || firstLarge.Content.Height != 5 ||
				secondLarge.Content.Y-secondSmall.Content.Y != 5 {
				t.Fatalf("signed descendant margins should determine first BFC height and following flow: first heights=%v/%v second Y=%v/%v child=%+v/%+v",
					firstSmall.Content.Height, firstLarge.Content.Height,
					secondSmall.Content.Y, secondLarge.Content.Y, childSmall, childLarge)
			}
			if childSmall.Content.Y-firstSmall.Content.Y != 10 ||
				childLarge.Content.Y-firstLarge.Content.Y != 40 {
				t.Fatalf("first BFC descendant margins not contained as expected: first=%+v/%+v child=%+v/%+v",
					firstSmall, firstLarge, childSmall, childLarge)
			}
		})
	}
}

func TestLayoutSignedMarginsCollapseAcrossMultipleEmptyBlocksBetweenBFCs(t *testing.T) {
	tests := []struct {
		name             string
		firstBottom      string
		firstEmptyTop    string
		firstEmptyBottom string
		secondEmptyTop   string
		secondEmptyBottom string
		secondTop        string
		wantGap          float64
	}{
		{name: "positive and negative chain", firstBottom: "30px", firstEmptyTop: "-20px", firstEmptyBottom: "15px", secondEmptyTop: "40px", secondEmptyBottom: "-5px", secondTop: "25px", wantGap: 20},
		{name: "negative chain", firstBottom: "-20px", firstEmptyTop: "25px", firstEmptyBottom: "-35px", secondEmptyTop: "10px", secondEmptyBottom: "-45px", secondTop: "-10px", wantGap: -20},
		{name: "positive chain", firstBottom: "12px", firstEmptyTop: "8px", firstEmptyBottom: "15px", secondEmptyTop: "18px", secondEmptyBottom: "6px", secondTop: "20px", wantGap: 20},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			source := `<html><head><style>
				body { margin: 0; }
				.first { overflow: hidden; margin-bottom: ` + tc.firstBottom + `; }
				.first-child, .second-child { height: 10px; }
				.second { display: flow-root; margin-top: ` + tc.secondTop + `; }
			</style></head><body>
				<div class="first"><div class="first-child"></div></div>
				<div class="empty" style="margin-top: ` + tc.firstEmptyTop + `; margin-bottom: ` + tc.firstEmptyBottom + `;"></div>
				<div class="empty" style="margin-top: ` + tc.secondEmptyTop + `; margin-bottom: ` + tc.secondEmptyBottom + `;"></div>
				<div class="second"><div class="second-child"></div></div>
			</body></html>`
			doc, err := parseDocument(strings.NewReader(source))
			if err != nil {
				t.Fatal(err)
			}
			boxes, err := doc.Layout(800, 600)
			if err != nil {
				t.Fatal(err)
			}
			body := boxes[0].Children[0]
			if len(body.Children) != 4 || len(body.Children[0].Children) != 1 ||
				len(body.Children[3].Children) != 1 {
				t.Fatalf("unexpected BFC/multiple-empty-block structure: %+v", body.Children)
			}
			first, firstEmpty, secondEmpty, second := body.Children[0], body.Children[1], body.Children[2], body.Children[3]
			if firstEmpty.Content.Height != 0 || len(firstEmpty.Children) != 0 ||
				secondEmpty.Content.Height != 0 || len(secondEmpty.Children) != 0 {
				t.Fatalf("intervening blocks should both be empty: first=%+v second=%+v", firstEmpty, secondEmpty)
			}
			gotGap := second.Content.Y - (first.Content.Y + first.Content.Height)
			if gotGap != tc.wantGap {
				t.Fatalf("collapsed multi-empty-block margin chain gap = %v, want %v; first=%+v empty=%+v/%+v second=%+v",
					gotGap, tc.wantGap, first, firstEmpty, secondEmpty, second)
			}
		})
	}
}

func TestLayoutEmptyListItemMarginStrutAcrossBFCs(t *testing.T) {
	displays := []string{
		"block flow list-item",
		"block list-item flow",
		"flow block list-item",
		"flow list-item block",
		"list-item block flow",
		"list-item flow block",
	}
	tests := []struct {
		name string
		firstBottom, firstEmptyTop, firstEmptyBottom string
		secondEmptyTop, secondEmptyBottom, secondTop string
		wantGap float64
	}{
		{name: "positive and negative chain", firstBottom: "30px", firstEmptyTop: "-20px", firstEmptyBottom: "15px", secondEmptyTop: "40px", secondEmptyBottom: "-5px", secondTop: "25px", wantGap: 20},
		{name: "negative chain", firstBottom: "-20px", firstEmptyTop: "25px", firstEmptyBottom: "-35px", secondEmptyTop: "10px", secondEmptyBottom: "-45px", secondTop: "-10px", wantGap: -20},
		{name: "positive chain", firstBottom: "12px", firstEmptyTop: "8px", firstEmptyBottom: "15px", secondEmptyTop: "18px", secondEmptyBottom: "6px", secondTop: "20px", wantGap: 20},
	}
	for _, display := range displays {
		for _, tc := range tests {
			t.Run(display+"/"+tc.name, func(t *testing.T) {
				source := `<html><head><style>
					body { margin: 0; }
					.first { overflow: hidden; margin-bottom: FIRST_BOTTOM; }
					.first-child, .second-child { height: 10px; }
					.empty { display: DISPLAY; }
					.second { display: flow-root; margin-top: SECOND_TOP; }
				</style></head><body>
					<div class="first"><div class="first-child"></div></div>
					<div class="empty" style="margin-top: FIRST_EMPTY_TOP; margin-bottom: FIRST_EMPTY_BOTTOM;"></div>
					<div class="empty" style="margin-top: SECOND_EMPTY_TOP; margin-bottom: SECOND_EMPTY_BOTTOM;"></div>
					<div class="second"><div class="second-child"></div></div>
				</body></html>`
				for old, value := range map[string]string{
					"DISPLAY": display, "FIRST_BOTTOM": tc.firstBottom,
					"FIRST_EMPTY_TOP": tc.firstEmptyTop, "FIRST_EMPTY_BOTTOM": tc.firstEmptyBottom,
					"SECOND_EMPTY_TOP": tc.secondEmptyTop, "SECOND_EMPTY_BOTTOM": tc.secondEmptyBottom,
					"SECOND_TOP": tc.secondTop,
				} {
					source = strings.ReplaceAll(source, old, value)
				}
				doc, err := parseDocument(strings.NewReader(source))
				if err != nil { t.Fatal(err) }
				boxes, err := doc.Layout(800, 600)
				if err != nil { t.Fatal(err) }
				body := boxes[0].Children[0]
				if len(body.Children) != 4 || len(body.Children[0].Children) != 1 ||
					len(body.Children[3].Children) != 1 {
					t.Fatalf("unexpected BFC/list-item structure: %+v", body.Children)
				}
				first, firstItem, secondItem, second := body.Children[0], body.Children[1], body.Children[2], body.Children[3]
				if firstItem.Content.Height != 0 || len(firstItem.Children) != 0 ||
					secondItem.Content.Height != 0 || len(secondItem.Children) != 0 {
					t.Fatalf("intervening list-items should be empty: first=%+v second=%+v", firstItem, secondItem)
				}
				got := second.Content.Y - (first.Content.Y + first.Content.Height)
				if got != tc.wantGap {
					t.Fatalf("collapsed list-item margin chain across BFCs = %v, want %v; display=%q first=%+v items=%+v/%+v second=%+v",
						got, tc.wantGap, display, first, firstItem, secondItem, second)
				}
			})
		}
	}
}

func TestLayoutNonEmptyListItemMarginsAgainstAdjacentBFCs(t *testing.T) {
	displays := []string{
		"block flow list-item",
		"block list-item flow",
		"flow block list-item",
		"flow list-item block",
		"list-item block flow",
		"list-item flow block",
	}
	tests := []struct {
		name string
		firstBottom, itemTop, itemBottom, secondTop string
		wantGap float64
	}{
		{name: "positive and negative margins", firstBottom: "30px", itemTop: "-20px", itemBottom: "15px", secondTop: "25px", wantGap: 45},
		{name: "negative margins", firstBottom: "-20px", itemTop: "25px", itemBottom: "-35px", secondTop: "-10px", wantGap: -20},
		{name: "positive margins", firstBottom: "12px", itemTop: "8px", itemBottom: "15px", secondTop: "20px", wantGap: 42},
	}
	for _, display := range displays {
		for _, tc := range tests {
			t.Run(display+"/"+tc.name, func(t *testing.T) {
				source := `<html><head><style>
					body { margin: 0; }
					.first { display: flow-root; margin-bottom: FIRST_BOTTOM; }
					.item { display: DISPLAY; height: 10px; margin-top: ITEM_TOP; margin-bottom: ITEM_BOTTOM; }
					.second { display: flow-root; margin-top: SECOND_TOP; }
					.child { height: 10px; }
				</style></head><body>
					<div class="first"><div class="child"></div></div>
					<div class="item"></div>
					<div class="second"><div class="child"></div></div>
				</body></html>`
				for old, value := range map[string]string{
					"DISPLAY": display, "FIRST_BOTTOM": tc.firstBottom,
					"ITEM_TOP": tc.itemTop, "ITEM_BOTTOM": tc.itemBottom, "SECOND_TOP": tc.secondTop,
				} {
					source = strings.ReplaceAll(source, old, value)
				}
				doc, err := parseDocument(strings.NewReader(source))
				if err != nil { t.Fatal(err) }
				boxes, err := doc.Layout(800, 600)
				if err != nil { t.Fatal(err) }
				body := boxes[0].Children[0]
				if len(body.Children) != 3 || len(body.Children[0].Children) != 1 ||
					len(body.Children[2].Children) != 1 {
					t.Fatalf("unexpected adjacent-BFC/list-item structure: %+v", body.Children)
				}
				first, item, second := body.Children[0], body.Children[1], body.Children[2]
				if item.Content.Height != 10 || len(item.Children) != 0 {
					t.Fatalf("middle list-item should be a non-empty 10px box: %+v", item)
				}
				got := second.Content.Y - (first.Content.Y + first.Content.Height)
				if got != tc.wantGap {
					t.Fatalf("non-empty list-item/BFC margin gap = %v, want %v; display=%q first=%+v item=%+v second=%+v",
						got, tc.wantGap, display, first, item, second)
				}
			})
		}
	}
}

func TestLayoutEmptyBlockPaddingStopsMarginCollapseBetweenBFCs(t *testing.T) {
	tests := []struct {
		name           string
		separatorStyle string
	}{
		{name: "top padding", separatorStyle: "padding-top: 1px;"},
		{name: "top border", separatorStyle: "border-top: 1px solid;"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			source := `<html><head><style>
				body { margin: 0; }
				.first { overflow: hidden; margin-bottom: 30px; }
				.first-child, .second-child { height: 10px; }
				.empty { margin-top: -20px; margin-bottom: 15px; ` + tc.separatorStyle + ` }
				.second { display: flow-root; margin-top: 25px; }
			</style></head><body>
				<div class="first"><div class="first-child"></div></div>
				<div class="empty"></div>
				<div class="second"><div class="second-child"></div></div>
			</body></html>`
			doc, err := parseDocument(strings.NewReader(source))
			if err != nil {
				t.Fatal(err)
			}
			boxes, err := doc.Layout(800, 600)
			if err != nil {
				t.Fatal(err)
			}
			body := boxes[0].Children[0]
			if len(body.Children) != 3 || len(body.Children[0].Children) != 1 ||
				len(body.Children[2].Children) != 1 {
				t.Fatalf("unexpected BFC/separator structure: %+v", body.Children)
			}
			first, empty, second := body.Children[0], body.Children[1], body.Children[2]
			if empty.Content.Height != 0 || len(empty.Children) != 0 {
				t.Fatalf("separator should have zero content height and no children: %+v", empty)
			}
			gotGap := second.Content.Y - (first.Content.Y + first.Content.Height)
			if gotGap != 36 {
				t.Fatalf("padding/border should stop empty-block margin collapse: gap=%v, want 36; first=%+v empty=%+v second=%+v",
					gotGap, first, empty, second)
			}
		})
	}
}

func TestLayoutInlineContentStopsEmptyBlockMarginCollapseBetweenBFCs(t *testing.T) {
	tests := []struct {
		name    string
		content string
	}{
		{name: "text content", content: "inline text"},
		{name: "inline element", content: "<span>inline text</span>"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			source := `<html><head><style>
				body { margin: 0; }
				.first { overflow: hidden; margin-bottom: 30px; }
				.first-child, .second-child { height: 10px; }
				.empty { margin-top: -20px; margin-bottom: 15px; }
				.second { display: flow-root; margin-top: 25px; }
			</style></head><body>
				<div class="first"><div class="first-child"></div></div>
				<div class="empty">` + tc.content + `</div>
				<div class="second"><div class="second-child"></div></div>
			</body></html>`
			doc, err := parseDocument(strings.NewReader(source))
			if err != nil {
				t.Fatal(err)
			}
			boxes, err := doc.Layout(800, 600)
			if err != nil {
				t.Fatal(err)
			}
			body := boxes[0].Children[0]
			if len(body.Children) != 3 || len(body.Children[0].Children) != 1 ||
				len(body.Children[2].Children) != 1 {
				t.Fatalf("unexpected BFC/inline-content structure: %+v", body.Children)
			}
			first, separator, second := body.Children[0], body.Children[1], body.Children[2]
			if separator.Content.Height != 0 {
				t.Fatalf("inline-only separator should have zero block content height in this layout subset: %+v", separator)
			}
			gotGap := second.Content.Y - (first.Content.Y + first.Content.Height)
			if gotGap != 35 {
				t.Fatalf("inline content should stop empty-block margin collapse: gap=%v, want 35; first=%+v separator=%+v second=%+v",
					gotGap, first, separator, second)
			}
		})
	}
}

func TestLayoutDisplayNoneDescendantDoesNotBlockEmptyMarginCollapseBetweenBFCs(t *testing.T) {
	source := `<html><head><style>
		body { margin: 0; }
		.first { overflow: hidden; margin-bottom: 30px; }
		.first-child, .second-child { height: 10px; }
		.empty { margin-top: -20px; margin-bottom: 15px; }
		.hidden { display: none; margin-top: 100px; margin-bottom: -200px; }
		.second { display: flow-root; margin-top: 25px; }
	</style></head><body>
		<div class="first"><div class="first-child"></div></div>
		<div class="empty"><div class="hidden"></div></div>
		<div class="second"><div class="second-child"></div></div>
	</body></html>`
	doc, err := parseDocument(strings.NewReader(source))
	if err != nil {
		t.Fatal(err)
	}
	boxes, err := doc.Layout(800, 600)
	if err != nil {
		t.Fatal(err)
	}
	body := boxes[0].Children[0]
	if len(body.Children) != 3 || len(body.Children[0].Children) != 1 ||
		len(body.Children[1].Children) != 0 || len(body.Children[2].Children) != 1 {
		t.Fatalf("display:none descendant should not produce a layout box: %+v", body.Children)
	}
	first, empty, second := body.Children[0], body.Children[1], body.Children[2]
	if empty.Content.Height != 0 {
		t.Fatalf("empty block with only a display:none descendant should remain empty: %+v", empty)
	}
	gotGap := second.Content.Y - (first.Content.Y + first.Content.Height)
	if gotGap != 10 {
		t.Fatalf("display:none descendant margins must not enter the collapsed strut: gap=%v, want 10; first=%+v empty=%+v second=%+v",
			gotGap, first, empty, second)
	}
}

func TestLayoutWhitespaceAndCommentsDoNotBlockEmptyMarginCollapseBetweenBFCs(t *testing.T) {
	tests := []struct {
		name    string
		content string
	}{
		{name: "whitespace text", content: " \n\t "},
		{name: "HTML comment", content: "<!-- ignored separator content -->"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			source := `<html><head><style>
				body { margin: 0; }
				.first { overflow: hidden; margin-bottom: 30px; }
				.first-child, .second-child { height: 10px; }
				.empty { margin-top: -20px; margin-bottom: 15px; }
				.second { display: flow-root; margin-top: 25px; }
			</style></head><body>
				<div class="first"><div class="first-child"></div></div>
				<div class="empty">` + tt.content + `</div>
				<div class="second"><div class="second-child"></div></div>
			</body></html>`
			doc, err := parseDocument(strings.NewReader(source))
			if err != nil {
				t.Fatal(err)
			}
			boxes, err := doc.Layout(800, 600)
			if err != nil {
				t.Fatal(err)
			}
			body := boxes[0].Children[0]
			if len(body.Children) != 3 {
				t.Fatalf("expected three in-flow block children, got %d", len(body.Children))
			}
			first, empty, second := body.Children[0], body.Children[1], body.Children[2]
			if empty.Content.Height != 0 || len(empty.Children) != 0 {
				t.Fatalf("whitespace/comment-only separator should remain empty: %+v", empty)
			}
			gotGap := second.Content.Y - (first.Content.Y + first.Content.Height)
			if gotGap != 10 {
				t.Fatalf("whitespace and comments should not block empty margin collapse: gap=%v, want 10; first=%+v empty=%+v second=%+v",
					gotGap, first, empty, second)
			}
		})
	}
}

func TestLayoutVisibilityHiddenInlineContentStopsEmptyBlockMarginCollapseBetweenBFCs(t *testing.T) {
	source := `<html><head><style>
		body { margin: 0; }
		.first { overflow: hidden; margin-bottom: 30px; }
		.first-child, .second-child { height: 10px; }
		.empty { margin-top: -20px; margin-bottom: 15px; }
		.hidden-inline { display: inline; visibility: hidden; }
		.second { display: flow-root; margin-top: 25px; }
	</style></head><body>
		<div class="first"><div class="first-child"></div></div>
		<div class="empty"><span class="hidden-inline">hidden inline text</span></div>
		<div class="second"><div class="second-child"></div></div>
	</body></html>`
	doc, err := parseDocument(strings.NewReader(source))
	if err != nil {
		t.Fatal(err)
	}
	boxes, err := doc.Layout(800, 600)
	if err != nil {
		t.Fatal(err)
	}
	body := boxes[0].Children[0]
	if len(body.Children) != 3 || len(body.Children[1].Children) != 0 {
		t.Fatalf("unexpected layout structure for visibility:hidden inline content: %+v", body.Children)
	}
	first, separator, second := body.Children[0], body.Children[1], body.Children[2]
	if separator.Content.Height != 0 {
		t.Fatalf("inline-only separator should retain zero block content height: %+v", separator)
	}
	gotGap := second.Content.Y - (first.Content.Y + first.Content.Height)
	if gotGap != 35 {
		t.Fatalf("visibility:hidden inline content must still stop empty-block margin collapse: gap=%v, want 35; first=%+v separator=%+v second=%+v",
			gotGap, first, separator, second)
	}
}

func TestLayoutNestedVisibilityHiddenInlineAndDisplayNoneMarginBoundaries(t *testing.T) {
	tests := []struct {
		name       string
		content    string
		wantGap    float64
	}{
		{
			name:    "nested visibility hidden inline content",
			content: `<div class="outer"><span class="hidden-inline">hidden nested text</span></div>`,
			wantGap: 35,
		},
		{
			name:    "display none ancestor suppresses hidden inline descendant",
			content: `<div class="gone"><span class="hidden-inline">not rendered</span></div>`,
			wantGap: 10,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			source := `<html><head><style>
				body { margin: 0; }
				.first { overflow: hidden; margin-bottom: 30px; }
				.first-child, .second-child { height: 10px; }
				.empty { margin-top: -20px; margin-bottom: 15px; }
				.hidden-inline { display: inline; visibility: hidden; }
				.gone { display: none; }
				.second { display: flow-root; margin-top: 25px; }
			</style></head><body>
				<div class="first"><div class="first-child"></div></div>
				<div class="empty">` + tt.content + `</div>
				<div class="second"><div class="second-child"></div></div>
			</body></html>`
			doc, err := parseDocument(strings.NewReader(source))
			if err != nil {
				t.Fatal(err)
			}
			boxes, err := doc.Layout(800, 600)
			if err != nil {
				t.Fatal(err)
			}
			body := boxes[0].Children[0]
			if len(body.Children) != 3 {
				t.Fatalf("expected three in-flow block children, got %d", len(body.Children))
			}
			first, separator, second := body.Children[0], body.Children[1], body.Children[2]
			if separator.Content.Height != 0 {
				t.Fatalf("separator should have zero block content height: %+v", separator)
			}
			if tt.wantGap == 10 && len(separator.Children) != 0 {
				t.Fatalf("display:none subtree should not produce layout boxes: %+v", separator.Children)
			}
			gotGap := second.Content.Y - (first.Content.Y + first.Content.Height)
			if gotGap != tt.wantGap {
				t.Fatalf("unexpected margin boundary result: gap=%v, want %v; first=%+v separator=%+v second=%+v",
					gotGap, tt.wantGap, first, separator, second)
			}
		})
	}
}

func TestLayoutVisibilityHiddenEmptyBlockMarginsJoinEmptyMarginStrut(t *testing.T) {
	tests := []struct {
		name    string
		hidden  string
		wantGap float64
	}{
		{
			name: "hidden empty block",
			hidden: `<div class="hidden-empty"></div>`,
			wantGap: 20,
		},
		{
			name: "nested hidden empty block",
			hidden: `<div class="hidden-parent"><div class="hidden-empty"></div></div>`,
			wantGap: 20,
		},
		{
			name: "inherited hidden empty block through nested contents wrappers",
			hidden: `<div class="hidden-contents"><div class="contents"><div class="inherited-empty"></div></div></div>`,
			wantGap: 20,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			source := `<html><head><style>
				body { margin: 0; }
				.first { overflow: hidden; margin-bottom: 30px; }
				.first-child, .second-child { height: 10px; }
				.empty { margin-top: -20px; margin-bottom: 15px; }
				.hidden-parent { visibility: hidden; margin-top: 40px; margin-bottom: -5px; }
				.hidden-empty { visibility: hidden; margin-top: 40px; margin-bottom: -5px; }
				.hidden-contents { display: contents; visibility: hidden; }
				.contents { display: contents; }
				.inherited-empty { margin-top: 40px; margin-bottom: -5px; }
				.second { display: flow-root; margin-top: 25px; }
			</style></head><body>
				<div class="first"><div class="first-child"></div></div>
				<div class="empty">` + tt.hidden + `</div>
				<div class="second"><div class="second-child"></div></div>
			</body></html>`
			doc, err := parseDocument(strings.NewReader(source))
			if err != nil {
				t.Fatal(err)
			}
			boxes, err := doc.Layout(800, 600)
			if err != nil {
				t.Fatal(err)
			}
			body := boxes[0].Children[0]
			if len(body.Children) != 3 {
				t.Fatalf("expected three in-flow block children, got %d", len(body.Children))
			}
			first, separator, second := body.Children[0], body.Children[1], body.Children[2]
			if separator.Content.Height != 0 {
				t.Fatalf("visibility:hidden empty descendants should not add content height: %+v", separator)
			}
			gotGap := second.Content.Y - (first.Content.Y + first.Content.Height)
			if gotGap != tt.wantGap {
				t.Fatalf("visibility:hidden empty-block margins should join the collapsed strut: gap=%v, want %v; first=%+v separator=%+v second=%+v",
					gotGap, tt.wantGap, first, separator, second)
			}
		})
	}
}

func TestLayoutVisibilityHiddenEmptyBFCStopsAncestorMarginCollapse(t *testing.T) {
	tests := []struct {
		name    string
		content string
	}{
		{
			name:    "hidden BFC descendant",
			content: `<div class="hidden-bfc"></div>`,
		},
		{
			name:    "nested hidden BFC descendant",
			content: `<div class="hidden-parent"><div class="hidden-bfc"></div></div>`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			source := `<html><head><style>
				body { margin: 0; }
				.first { overflow: hidden; margin-bottom: 30px; }
				.first-child, .second-child { height: 10px; }
				.empty { margin-top: -20px; margin-bottom: 15px; }
				.hidden-parent { visibility: hidden; }
				.hidden-bfc { visibility: hidden; overflow: hidden; margin-top: 40px; margin-bottom: -5px; }
				.second { display: flow-root; margin-top: 25px; }
			</style></head><body>
				<div class="first"><div class="first-child"></div></div>
				<div class="empty">` + tt.content + `</div>
				<div class="second"><div class="second-child"></div></div>
			</body></html>`
			doc, err := parseDocument(strings.NewReader(source))
			if err != nil {
				t.Fatal(err)
			}
			boxes, err := doc.Layout(800, 600)
			if err != nil {
				t.Fatal(err)
			}
			body := boxes[0].Children[0]
			if len(body.Children) != 3 {
				t.Fatalf("expected three in-flow block children, got %d", len(body.Children))
			}
			first, separator, second := body.Children[0], body.Children[1], body.Children[2]
			if len(separator.Children) != 1 || separator.Content.Height != 35 {
				t.Fatalf("hidden BFC descendant margins should contribute to its parent height: %+v", separator)
			}
			gotGap := second.Content.Y - (first.Content.Y + first.Content.Height)
			if gotGap != 70 {
				t.Fatalf("hidden BFC descendant margins must not escape into the ancestor empty-block strut: gap=%v, want 70; first=%+v separator=%+v second=%+v",
					gotGap, first, separator, second)
			}
		})
	}
}

func TestLayoutSignedMarginsCollapseAcrossEmptyBlockBetweenBFCs(t *testing.T) {
	tests := []struct {
		name        string
		firstBottom string
		emptyTop    string
		emptyBottom string
		secondTop   string
		wantGap     float64
	}{
		{name: "positive and negative chain", firstBottom: "30px", emptyTop: "-20px", emptyBottom: "15px", secondTop: "25px", wantGap: 10},
		{name: "negative chain", firstBottom: "-20px", emptyTop: "25px", emptyBottom: "-35px", secondTop: "-10px", wantGap: -10},
		{name: "positive chain", firstBottom: "12px", emptyTop: "8px", emptyBottom: "15px", secondTop: "20px", wantGap: 20},
		{name: "mixed chain", firstBottom: "5px", emptyTop: "-15px", emptyBottom: "10px", secondTop: "-2px", wantGap: -5},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			source := `<html><head><style>
				body { margin: 0; }
				.first { overflow: hidden; margin-bottom: ` + tc.firstBottom + `; }
				.first-child, .second-child { height: 10px; }
				.empty { margin-top: ` + tc.emptyTop + `; margin-bottom: ` + tc.emptyBottom + `; }
				.second { display: flow-root; margin-top: ` + tc.secondTop + `; }
			</style></head><body>
				<div class="first"><div class="first-child"></div></div>
				<div class="empty"></div>
				<div class="second"><div class="second-child"></div></div>
			</body></html>`
			doc, err := parseDocument(strings.NewReader(source))
			if err != nil {
				t.Fatal(err)
			}
			boxes, err := doc.Layout(800, 600)
			if err != nil {
				t.Fatal(err)
			}
			body := boxes[0].Children[0]
			if len(body.Children) != 3 || len(body.Children[0].Children) != 1 ||
				len(body.Children[2].Children) != 1 {
				t.Fatalf("unexpected BFC/empty-block structure: %+v", body.Children)
			}
			first, empty, second := body.Children[0], body.Children[1], body.Children[2]
			if empty.Content.Height != 0 || len(empty.Children) != 0 {
				t.Fatalf("intervening block should be empty: %+v", empty)
			}
			gotGap := second.Content.Y - (first.Content.Y + first.Content.Height)
			if gotGap != tc.wantGap {
				t.Fatalf("collapsed margin chain gap = %v, want %v; first=%+v empty=%+v second=%+v",
					gotGap, tc.wantGap, first, empty, second)
			}
		})
	}
}


// Stage 1146: a visibility-hidden BFC keeps descendant margins contained while
// its own margins continue to collapse with adjacent in-flow BFC siblings.
func TestLayoutVisibilityHiddenBFCContainsChildMarginsAndCollapsesExternalMargins(t *testing.T) {
	source := `<html><head><style>
		body { margin: 0; }
		.first { overflow: hidden; margin-bottom: 30px; }
		.first-child, .hidden-child, .last-child { height: 10px; }
		.hidden-bfc {
			visibility: hidden;
			overflow: hidden;
			margin-top: 25px;
			margin-bottom: -10px;
		}
		.hidden-child { margin-top: 40px; margin-bottom: -5px; }
		.last { display: flow-root; margin-top: 15px; }
	</style></head><body>
		<div class="first"><div class="first-child"></div></div>
		<div class="hidden-bfc"><div class="hidden-child"></div></div>
		<div class="last"><div class="last-child"></div></div>
	</body></html>`
	doc, err := parseDocument(strings.NewReader(source))
	if err != nil {
		t.Fatal(err)
	}
	boxes, err := doc.Layout(800, 600)
	if err != nil {
		t.Fatal(err)
	}
	body := boxes[0].Children[0]
	if len(body.Children) != 3 || len(body.Children[0].Children) != 1 ||
		len(body.Children[1].Children) != 1 || len(body.Children[2].Children) != 1 {
		t.Fatalf("unexpected adjacent BFC layout structure: %+v", body.Children)
	}
	first, hidden, last := body.Children[0], body.Children[1], body.Children[2]
	if got := hidden.Content.Y - (first.Content.Y + first.Content.Height); got != 30 {
		t.Errorf("hidden BFC external top margin gap = %v, want 30; first=%+v hidden=%+v", got, first, hidden)
	}
	if got := hidden.Children[0].Content.Y - hidden.Content.Y; got != 40 {
		t.Errorf("hidden BFC child top margin offset = %v, want 40; hidden=%+v child=%+v", got, hidden, hidden.Children[0])
	}
	if hidden.Content.Height != 45 {
		t.Errorf("hidden BFC content height = %v, want 45 (contained child margins)", hidden.Content.Height)
	}
	if got := last.Content.Y - (hidden.Content.Y + hidden.Content.Height); got != 5 {
		t.Errorf("hidden BFC external bottom margin gap = %v, want 5; hidden=%+v last=%+v", got, hidden, last)
	}
}


// Stage 1147: nested BFC boundaries remain independent inside a hidden BFC.
func TestLayoutVisibilityHiddenNestedBFCContainsDescendantMargins(t *testing.T) {
	tests := []struct {
		name          string
		innerTop      string
		wantInnerY    float64
		wantOuterH    float64
	}{
		{name: "small inner margin", innerTop: "10px", wantInnerY: 10, wantOuterH: 29},
		{name: "large inner margin", innerTop: "40px", wantInnerY: 40, wantOuterH: 59},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			source := `<html><head><style>
				body { margin: 0; }
				.first { overflow: hidden; margin-bottom: 30px; }
				.first-child, .inner-child, .last-child { height: 10px; }
				.hidden-outer {
					visibility: hidden;
				overflow: hidden;
					margin-top: 25px;
					margin-bottom: -10px;
				}
				.inner-bfc { overflow: hidden; margin-top: 5px; margin-bottom: -3px; }
				.inner-child { margin-top: ` + tt.innerTop + `; margin-bottom: 7px; }
				.last { display: flow-root; margin-top: 15px; }
			</style></head><body>
				<div class="first"><div class="first-child"></div></div>
				<div class="hidden-outer"><div class="inner-bfc"><div class="inner-child"></div></div></div>
				<div class="last"><div class="last-child"></div></div>
			</body></html>`
			doc, err := parseDocument(strings.NewReader(source))
			if err != nil {
				t.Fatal(err)
			}
			boxes, err := doc.Layout(800, 600)
			if err != nil {
				t.Fatal(err)
			}
			body := boxes[0].Children[0]
			if len(body.Children) != 3 || len(body.Children[1].Children) != 1 ||
				len(body.Children[1].Children[0].Children) != 1 {
				t.Fatalf("unexpected nested hidden BFC structure: %+v", body.Children)
			}
			first, outer, last := body.Children[0], body.Children[1], body.Children[2]
			inner := outer.Children[0]
			child := inner.Children[0]
			if got := outer.Content.Y - (first.Content.Y + first.Content.Height); got != 30 {
				t.Errorf("outer hidden BFC external top gap = %v, want 30", got)
			}
			if got := child.Content.Y - inner.Content.Y; got != tt.wantInnerY {
				t.Errorf("inner BFC child top offset = %v, want %v", got, tt.wantInnerY)
			}
			if outer.Content.Height != tt.wantOuterH {
				t.Errorf("outer hidden BFC content height = %v, want %v", outer.Content.Height, tt.wantOuterH)
			}
			if got := last.Content.Y - (outer.Content.Y + outer.Content.Height); got != 5 {
				t.Errorf("outer hidden BFC external bottom gap = %v, want 5", got)
			}
		})
	}
}


// Stage 1148: an empty nested BFC keeps its margins inside a hidden outer BFC.
func TestLayoutVisibilityHiddenBFCContainsEmptyNestedBFCMargins(t *testing.T) {
	source := `<html><head><style>
		body { margin: 0; }
		.outer { visibility: hidden; overflow: hidden; }
		.before, .after { overflow: hidden; }
		.before { margin-bottom: 30px; }
		.empty { overflow: hidden; margin-top: 25px; margin-bottom: -10px; }
		.after { margin-top: 15px; }
		.before-child, .after-child { height: 10px; }
	</style></head><body>
		<div class="outer">
			<div class="before"><div class="before-child"></div></div>
			<div class="empty"></div>
			<div class="after"><div class="after-child"></div></div>
		</div>
	</body></html>`
	doc, err := parseDocument(strings.NewReader(source))
	if err != nil {
		t.Fatal(err)
	}
	boxes, err := doc.Layout(800, 600)
	if err != nil {
		t.Fatal(err)
	}
	body := boxes[0].Children[0]
	if len(body.Children) != 1 || len(body.Children[0].Children) != 3 {
		t.Fatalf("unexpected outer/nested BFC structure: %+v", body.Children)
	}
	outer := body.Children[0]
	before, empty, after := outer.Children[0], outer.Children[1], outer.Children[2]
	if len(empty.Children) != 0 || empty.Content.Height != 0 {
		t.Fatalf("nested empty BFC should remain an empty zero-height box: %+v", empty)
	}
	if got := empty.Content.Y - (before.Content.Y + before.Content.Height); got != 30 {
		t.Errorf("nested empty BFC top sibling gap = %v, want 30", got)
	}
	// The empty BFC's -10px bottom margin remains its own margin, but
	// it still collapses with the following sibling's +15px top margin:
	// the adjoining sibling strut is therefore +5px.
	if got := after.Content.Y - (empty.Content.Y + empty.Content.Height); got != 5 {
		t.Errorf("nested empty BFC bottom sibling gap = %v, want 5", got)
	}
	// 10px preceding content + 30px collapsed first gap + 5px collapsed
	// second gap + 10px following content.
	if outer.Content.Height != 55 {
		t.Errorf("hidden outer BFC content height = %v, want 55", outer.Content.Height)
	}
}


// Stage 1149: mixed-sign margins on a nested BFC collapse at its sibling edges.
func TestLayoutVisibilityHiddenNestedBFCMixedSignSiblingMargins(t *testing.T) {
	tests := []struct {
		name          string
		beforeBottom  string
		innerTop      string
		innerBottom   string
		afterTop      string
		wantBeforeGap float64
		wantAfterGap  float64
	}{
		{
			name: "negative preceding with positive inner top; negative inner bottom with positive following",
			beforeBottom: "-12px", innerTop: "8px", innerBottom: "-15px", afterTop: "20px",
			wantBeforeGap: -4, wantAfterGap: 5,
		},
		{
			name: "positive preceding with negative inner top; positive inner bottom with negative following",
			beforeBottom: "12px", innerTop: "-8px", innerBottom: "15px", afterTop: "-20px",
			wantBeforeGap: 4, wantAfterGap: -5,
		},
		{
			name: "positive margins collapse to the largest adjoining margin",
			beforeBottom: "12px", innerTop: "8px", innerBottom: "15px", afterTop: "20px",
			wantBeforeGap: 12, wantAfterGap: 20,
		},
		{
			name: "negative margins collapse to the most negative adjoining margin",
			beforeBottom: "-12px", innerTop: "-8px", innerBottom: "-15px", afterTop: "-20px",
			wantBeforeGap: -12, wantAfterGap: -20,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			source := `<html><head><style>
				body { margin: 0; }
				.outer { visibility: hidden; overflow: hidden; }
				.before, .inner, .after { overflow: hidden; }
				.before { margin-bottom: ` + tt.beforeBottom + `; }
				.inner { margin-top: ` + tt.innerTop + `; margin-bottom: ` + tt.innerBottom + `; }
				.inner-child { height: 10px; margin-top: 5px; margin-bottom: -2px; }
				.after { margin-top: ` + tt.afterTop + `; }
				.before-child, .after-child { height: 10px; }
			</style></head><body>
				<div class="outer">
					<div class="before"><div class="before-child"></div></div>
					<div class="inner"><div class="inner-child"></div></div>
					<div class="after"><div class="after-child"></div></div>
				</div>
			</body></html>`
			doc, err := parseDocument(strings.NewReader(source))
			if err != nil {
				t.Fatal(err)
			}
			boxes, err := doc.Layout(800, 600)
			if err != nil {
				t.Fatal(err)
			}
			body := boxes[0].Children[0]
			if len(body.Children) != 1 || len(body.Children[0].Children) != 3 {
				t.Fatalf("unexpected nested mixed-sign BFC structure: %+v", body.Children)
			}
			outer := body.Children[0]
			before, inner, after := outer.Children[0], outer.Children[1], outer.Children[2]
			if len(inner.Children) != 1 {
				t.Fatalf("inner BFC should contain one child: %+v", inner)
			}
			if got := inner.Content.Y - (before.Content.Y + before.Content.Height); got != tt.wantBeforeGap {
				t.Errorf("preceding-to-inner BFC gap = %v, want %v", got, tt.wantBeforeGap)
			}
			if got := after.Content.Y - (inner.Content.Y + inner.Content.Height); got != tt.wantAfterGap {
				t.Errorf("inner-to-following BFC gap = %v, want %v", got, tt.wantAfterGap)
			}
			if inner.Content.Height != 13 {
				t.Errorf("inner BFC content height = %v, want 13 (contained child margins)", inner.Content.Height)
			}
		})
	}
}


// Stage 1150: padding separates sibling margins at an empty nested BFC.
func TestLayoutVisibilityHiddenPaddedEmptyNestedBFC(t *testing.T) {
 source := `<html><head><style>
 body { margin: 0; }
 .outer { visibility: hidden; overflow: hidden; }
 .before, .separator, .after { overflow: hidden; }
 .before { margin-bottom: 20px; }
 .separator { margin-top: 10px; margin-bottom: 15px; padding-top: 3px; padding-bottom: 4px; }
 .after { margin-top: 25px; }
 .child { height: 10px; }
 </style></head><body><div class="outer">
 <div class="before"><div class="child"></div></div>
 <div class="separator"></div>
 <div class="after"><div class="child"></div></div>
 </div></body></html>`
 doc, err := parseDocument(strings.NewReader(source))
 if err != nil { t.Fatal(err) }
 boxes, err := doc.Layout(800, 600)
 if err != nil { t.Fatal(err) }
 body := boxes[0].Children[0]
 if len(body.Children) != 1 || len(body.Children[0].Children) != 3 {
  t.Fatalf("unexpected padded nested BFC structure: %+v", body.Children)
 }
 outer := body.Children[0]
 before, separator, after := outer.Children[0], outer.Children[1], outer.Children[2]
 if separator.Content.Height != 0 { t.Errorf("separator content height = %v, want 0", separator.Content.Height) }
 if got := separator.Content.Y - (before.Content.Y + before.Content.Height); got != 23 {
  t.Errorf("before-to-separator content gap = %v, want 23", got)
 }
 if got := after.Content.Y - separator.Content.Y; got != 29 {
  t.Errorf("separator-to-after content gap = %v, want 29", got)
 }
 if outer.Content.Height != 72 { t.Errorf("outer content height = %v, want 72", outer.Content.Height) }
}


// Stage 1151: an ordinary empty block joins the margin strut between BFCs.
func TestLayoutHiddenBFCOrdinaryEmptyBlockBetweenBFCs(t *testing.T) {
 source := `<html><head><style>
 body { margin: 0; }
 .outer { visibility: hidden; overflow: hidden; }
 .before, .after { overflow: hidden; height: 10px; }
 .before { margin-bottom: 20px; }
 .empty { margin-top: 30px; margin-bottom: -5px; }
 .empty.second { margin-top: 35px; margin-bottom: -8px; }
 .contents { display: contents; }
 .after { margin-top: 10px; }
 </style></head><body><div class="outer">
 <div class="before"></div>
 <div class="contents"><section class="contents"><div class="empty"></div></section></div>
 <div class="contents"><section class="contents"><div class="empty second"></div></section></div>
 <div class="after"></div>
 </div></body></html>`
 doc, err := parseDocument(strings.NewReader(source))
 if err != nil { t.Fatal(err) }
 boxes, err := doc.Layout(800, 600)
 if err != nil { t.Fatal(err) }
 body := boxes[0].Children[0]
 if len(body.Children) != 1 || len(body.Children[0].Children) != 4 {
  t.Fatalf("unexpected mixed block structure: %+v", body.Children)
 }
 outer := body.Children[0]
 before, empty, second, after := outer.Children[0], outer.Children[1], outer.Children[2], outer.Children[3]
 if empty.Content.Height != 0 || second.Content.Height != 0 {
  t.Errorf("empty block heights = (%v,%v), want (0,0)", empty.Content.Height, second.Content.Height)
 }
 // Both promoted empty blocks join the same strut: max(20,30,35,10) - 8 = 27.
 if got := after.Content.Y - (before.Content.Y + before.Content.Height); got != 27 {
  t.Errorf("BFC sibling gap through nested empty blocks = %v, want 27", got)
 }
 if outer.Content.Height != 47 { t.Errorf("outer height = %v, want 47", outer.Content.Height) }
}


// Stage 1169: an empty-block strut promoted through display: contents also joins an ordinary sibling.
func TestLayoutHiddenBFCNestedEmptyBlockStrutBeforeOrdinaryBlock(t *testing.T) {
 source := `<html><head><style>
 body { margin: 0; }
 .outer { visibility: hidden; overflow: hidden; }
 .before { overflow: hidden; height: 10px; margin-bottom: 20px; }
 .empty { margin-top: 30px; margin-bottom: -5px; }
 .empty.second { margin-top: 35px; margin-bottom: -8px; }
 .contents { display: contents; }
 .after { height: 10px; margin-top: 10px; }
 </style></head><body><div class="outer">
 <div class="before"></div>
 <div class="contents"><section class="contents"><div class="empty"></div></section></div>
 <div class="contents"><section class="contents"><div class="empty second"></div></section></div>
 <div class="after"></div>
 </div></body></html>`
 doc, err := parseDocument(strings.NewReader(source))
 if err != nil { t.Fatal(err) }
 boxes, err := doc.Layout(800, 600)
 if err != nil { t.Fatal(err) }
 body := boxes[0].Children[0]
 if len(body.Children) != 1 || len(body.Children[0].Children) != 4 {
  t.Fatalf("unexpected layout structure: %+v", body.Children)
 }
 outer := body.Children[0]
 before, empty, second, after := outer.Children[0], outer.Children[1], outer.Children[2], outer.Children[3]
 if len(empty.Children) != 0 || len(second.Children) != 0 {
  t.Errorf("promoted empty block child counts = (%d,%d), want (0,0)", len(empty.Children), len(second.Children))
 }
 if got := after.Content.Y - (before.Content.Y + before.Content.Height); got != 27 {
  t.Errorf("gap before ordinary block = %v, want 27", got)
 }
 if after.Content.Height != 10 { t.Errorf("ordinary block height = %v, want 10", after.Content.Height) }
 if outer.Content.Height != 47 { t.Errorf("outer height = %v, want 47", outer.Content.Height) }
}


// Stage 1170: an ordinary block before a promoted empty-block strut collapses symmetrically.
func TestLayoutHiddenBFCOrdinaryBlockBeforeNestedEmptyBlockStrut(t *testing.T) {
 source := `<html><head><style>
 body { margin: 0; }
 .outer { visibility: hidden; overflow: hidden; }
 .before { height: 10px; margin-bottom: 20px; }
 .empty { margin-top: 30px; margin-bottom: -5px; }
 .empty.second { margin-top: 35px; margin-bottom: -8px; }
 .contents { display: contents; }
 .after { overflow: hidden; height: 10px; margin-top: 10px; }
 </style></head><body><div class="outer">
 <div class="before"></div>
 <div class="contents"><section class="contents"><div class="empty"></div></section></div>
 <div class="contents"><section class="contents"><div class="empty second"></div></section></div>
 <div class="after"></div>
 </div></body></html>`
 doc, err := parseDocument(strings.NewReader(source))
 if err != nil { t.Fatal(err) }
 boxes, err := doc.Layout(800, 600)
 if err != nil { t.Fatal(err) }
 body := boxes[0].Children[0]
 if len(body.Children) != 1 || len(body.Children[0].Children) != 4 {
  t.Fatalf("unexpected layout structure: %+v", body.Children)
 }
 outer := body.Children[0]
 before, empty, second, after := outer.Children[0], outer.Children[1], outer.Children[2], outer.Children[3]
 if empty.Content.Height != 0 || second.Content.Height != 0 {
  t.Errorf("promoted empty block heights = (%v,%v), want (0,0)", empty.Content.Height, second.Content.Height)
 }
 if got := after.Content.Y - (before.Content.Y + before.Content.Height); got != 27 {
  t.Errorf("gap after ordinary block = %v, want 27", got)
 }
 if after.Content.Height != 10 { t.Errorf("BFC height = %v, want 10", after.Content.Height) }
 if outer.Content.Height != 47 { t.Errorf("outer height = %v, want 47", outer.Content.Height) }
}


// Stage 1171: mixed-sign promoted empty margins preserve both strut extrema.
func TestLayoutHiddenBFCOrdinaryBlockBeforeNestedEmptyBlockMixedSignStrut(t *testing.T) {
 source := `<html><head><style>
 body { margin: 0; }
 .outer { visibility: hidden; overflow: hidden; }
 .before { height: 10px; margin-bottom: -12px; }
 .empty { margin-top: 25px; margin-bottom: -18px; }
 .empty.second { margin-top: 10px; margin-bottom: -30px; }
 .contents { display: contents; }
 .after { overflow: hidden; height: 10px; margin-top: -5px; }
 </style></head><body><div class="outer">
 <div class="before"></div>
 <div class="contents"><section class="contents"><div class="empty"></div></section></div>
 <div class="contents"><section class="contents"><div class="empty second"></div></section></div>
 <div class="after"></div>
 </div></body></html>`
 doc, err := parseDocument(strings.NewReader(source))
 if err != nil { t.Fatal(err) }
 boxes, err := doc.Layout(800, 600)
 if err != nil { t.Fatal(err) }
 body := boxes[0].Children[0]
 if len(body.Children) != 1 || len(body.Children[0].Children) != 4 {
  t.Fatalf("unexpected layout structure: %+v", body.Children)
 }
 outer := body.Children[0]
 before, empty, second, after := outer.Children[0], outer.Children[1], outer.Children[2], outer.Children[3]
 if empty.Content.Height != 0 || second.Content.Height != 0 {
  t.Errorf("promoted empty block heights = (%v,%v), want (0,0)", empty.Content.Height, second.Content.Height)
 }
 // The shared strut is max(0,-12,25,10,-5) + min(0,-12,-18,-30) = -5.
 if got := after.Content.Y - (before.Content.Y + before.Content.Height); got != -5 {
  t.Errorf("mixed-sign gap after ordinary block = %v, want -5", got)
 }
 if after.Content.Height != 10 { t.Errorf("following BFC height = %v, want 10", after.Content.Height) }
}


// Stage 1152: a nested BFC's child margins must not join an adjacent empty-block strut.
func TestLayoutHiddenBFCChildMarginsIsolatedFromEmptySibling(t *testing.T) {
 source := `<html><head><style>
 body { margin: 0; }
 .outer { visibility: hidden; overflow: hidden; }
 .before, .inner, .after { overflow: hidden; }
 .before, .after { height: 10px; }
 .before { margin-bottom: 20px; }
 .empty { margin-top: 30px; margin-bottom: -5px; }
 .inner { margin-top: 10px; margin-bottom: 12px; }
 .child { height: 10px; margin-top: 40px; margin-bottom: 8px; }
 .after { margin-top: 15px; }
 </style></head><body><div class="outer">
 <div class="before"></div><div class="empty"></div>
 <div class="inner"><div class="child"></div></div><div class="after"></div>
 </div></body></html>`
 doc, err := parseDocument(strings.NewReader(source))
 if err != nil { t.Fatal(err) }
 boxes, err := doc.Layout(800, 600)
 if err != nil { t.Fatal(err) }
 body := boxes[0].Children[0]
 if len(body.Children) != 1 || len(body.Children[0].Children) != 4 {
  t.Fatalf("unexpected layout structure: %+v", body.Children)
 }
 outer := body.Children[0]
 before, empty, inner, after := outer.Children[0], outer.Children[1], outer.Children[2], outer.Children[3]
 if len(inner.Children) != 1 { t.Fatalf("expected one inner child: %+v", inner) }
 if empty.Content.Height != 0 { t.Errorf("empty height = %v, want 0", empty.Content.Height) }
 if got := inner.Content.Y - (before.Content.Y + before.Content.Height); got != 25 {
  t.Errorf("gap across empty block = %v, want 25", got)
 }
 if got := inner.Children[0].Content.Y - inner.Content.Y; got != 40 {
  t.Errorf("contained child top margin = %v, want 40", got)
 }
 if inner.Content.Height != 58 { t.Errorf("inner height = %v, want 58", inner.Content.Height) }
 if got := after.Content.Y - (inner.Content.Y + inner.Content.Height); got != 15 {
  t.Errorf("inner-to-after gap = %v, want 15", got)
 }
 if outer.Content.Height != 118 { t.Errorf("outer height = %v, want 118", outer.Content.Height) }
}


// Stage 1153: a padded ordinary block separates adjacent margin struts.
func TestLayoutHiddenBFCPaddedOrdinaryBlockBetweenBFCs(t *testing.T) {
 source := `<html><head><style>
 body { margin: 0; }
 .outer { visibility: hidden; overflow: hidden; }
 .before, .after { overflow: hidden; height: 10px; }
 .before { margin-bottom: 20px; }
 .middle { margin-top: 30px; margin-bottom: -5px; padding-top: 3px; padding-bottom: 4px; }
 .after { margin-top: 10px; }
 </style></head><body><div class="outer">
 <div class="before"></div><div class="middle"></div><div class="after"></div>
 </div></body></html>`
 doc, err := parseDocument(strings.NewReader(source))
 if err != nil { t.Fatal(err) }
 boxes, err := doc.Layout(800, 600)
 if err != nil { t.Fatal(err) }
 body := boxes[0].Children[0]
 if len(body.Children) != 1 || len(body.Children[0].Children) != 3 {
  t.Fatalf("unexpected layout structure: %+v", body.Children)
 }
 outer := body.Children[0]
 before, middle, after := outer.Children[0], outer.Children[1], outer.Children[2]
 if middle.Content.Height != 0 { t.Errorf("middle content height = %v, want 0", middle.Content.Height) }
 if got := middle.Content.Y - (before.Content.Y + before.Content.Height); got != 33 {
  t.Errorf("before-to-middle content gap = %v, want 33", got)
 }
 if got := after.Content.Y - middle.Content.Y; got != 9 {
  t.Errorf("middle-to-after content gap = %v, want 9", got)
 }
 if outer.Content.Height != 62 { t.Errorf("outer height = %v, want 62", outer.Content.Height) }
}


// Stage 1154: borders separate margin struts around an ordinary empty block.
func TestLayoutHiddenBFCBorderedOrdinaryBlockBetweenBFCs(t *testing.T) {
 source := `<html><head><style>
 body { margin: 0; }
 .outer { visibility: hidden; overflow: hidden; }
 .before, .after { overflow: hidden; height: 10px; }
 .before { margin-bottom: 20px; }
 .middle { margin-top: 30px; margin-bottom: -5px; border-top-width: 3px; border-bottom-width: 4px; }
 .after { margin-top: 10px; }
 </style></head><body><div class="outer">
 <div class="before"></div><div class="middle"></div><div class="after"></div>
 </div></body></html>`
 doc, err := parseDocument(strings.NewReader(source))
 if err != nil { t.Fatal(err) }
 boxes, err := doc.Layout(800, 600)
 if err != nil { t.Fatal(err) }
 body := boxes[0].Children[0]
 if len(body.Children) != 1 || len(body.Children[0].Children) != 3 {
  t.Fatalf("unexpected layout structure: %+v", body.Children)
 }
 outer := body.Children[0]
 before, middle, after := outer.Children[0], outer.Children[1], outer.Children[2]
 if middle.Content.Height != 0 { t.Errorf("middle content height = %v, want 0", middle.Content.Height) }
 if got := middle.Content.Y - (before.Content.Y + before.Content.Height); got != 33 {
  t.Errorf("before-to-middle content gap = %v, want 33", got)
 }
 if got := after.Content.Y - middle.Content.Y; got != 9 {
  t.Errorf("middle-to-after content gap = %v, want 9", got)
 }
 if outer.Content.Height != 62 { t.Errorf("outer height = %v, want 62", outer.Content.Height) }
}


// Stage 1155: a positive minimum height separates an ordinary block's margin struts.
func TestLayoutHiddenBFCMinHeightOrdinaryBlockBetweenBFCs(t *testing.T) {
 source := `<html><head><style>
 body { margin: 0; }
 .outer { visibility: hidden; overflow: hidden; }
 .before, .after { overflow: hidden; height: 10px; }
 .before { margin-bottom: 20px; }
 .middle { margin-top: 30px; margin-bottom: -5px; min-height: 5px; }
 .after { margin-top: 10px; }
 </style></head><body><div class="outer">
 <div class="before"></div><div class="middle"></div><div class="after"></div>
 </div></body></html>`
 doc, err := parseDocument(strings.NewReader(source))
 if err != nil { t.Fatal(err) }
 boxes, err := doc.Layout(800, 600)
 if err != nil { t.Fatal(err) }
 body := boxes[0].Children[0]
 if len(body.Children) != 1 || len(body.Children[0].Children) != 3 {
  t.Fatalf("unexpected layout structure: %+v", body.Children)
 }
 outer := body.Children[0]
 before, middle, after := outer.Children[0], outer.Children[1], outer.Children[2]
 if middle.Content.Height != 5 { t.Errorf("middle content height = %v, want 5", middle.Content.Height) }
 if got := middle.Content.Y - (before.Content.Y + before.Content.Height); got != 30 {
  t.Errorf("before-to-middle gap = %v, want 30", got)
 }
 if got := after.Content.Y - (middle.Content.Y + middle.Content.Height); got != 5 {
  t.Errorf("middle-to-after gap = %v, want 5", got)
 }
 if outer.Content.Height != 60 { t.Errorf("outer height = %v, want 60", outer.Content.Height) }
}


// Stage 1156: a fixed height separates an ordinary block's margin struts.
func TestLayoutHiddenBFCFixedHeightOrdinaryBlockBetweenBFCs(t *testing.T) {
 source := `<html><head><style>
 body { margin: 0; }
 .outer { visibility: hidden; overflow: hidden; }
 .before, .after { overflow: hidden; height: 10px; }
 .before { margin-bottom: 20px; }
 .middle { margin-top: 30px; margin-bottom: -5px; height: 8px; }
 .after { margin-top: 10px; }
 </style></head><body><div class="outer">
 <div class="before"></div><div class="middle"></div><div class="after"></div>
 </div></body></html>`
 doc, err := parseDocument(strings.NewReader(source))
 if err != nil { t.Fatal(err) }
 boxes, err := doc.Layout(800, 600)
 if err != nil { t.Fatal(err) }
 body := boxes[0].Children[0]
 if len(body.Children) != 1 || len(body.Children[0].Children) != 3 {
  t.Fatalf("unexpected layout structure: %+v", body.Children)
 }
 outer := body.Children[0]
 before, middle, after := outer.Children[0], outer.Children[1], outer.Children[2]
 if middle.Content.Height != 8 { t.Errorf("middle content height = %v, want 8", middle.Content.Height) }
 if got := middle.Content.Y - (before.Content.Y + before.Content.Height); got != 30 {
  t.Errorf("before-to-middle gap = %v, want 30", got)
 }
 if got := after.Content.Y - (middle.Content.Y + middle.Content.Height); got != 5 {
  t.Errorf("middle-to-after gap = %v, want 5", got)
 }
 if outer.Content.Height != 63 { t.Errorf("outer height = %v, want 63", outer.Content.Height) }
}


// Stage 1157: a maximum height separates an ordinary block's margin struts.
func TestLayoutHiddenBFCMaxHeightOrdinaryBlockBetweenBFCs(t *testing.T) {
 source := `<html><head><style>
 body { margin: 0; }
 .outer { visibility: hidden; overflow: hidden; }
 .before, .after { overflow: hidden; height: 10px; }
 .before { margin-bottom: 20px; }
 .middle { margin-top: 30px; margin-bottom: -5px; height: 8px; max-height: 4px; }
 .after { margin-top: 10px; }
 </style></head><body><div class="outer">
 <div class="before"></div><div class="middle"></div><div class="after"></div>
 </div></body></html>`
 doc, err := parseDocument(strings.NewReader(source))
 if err != nil { t.Fatal(err) }
 boxes, err := doc.Layout(800, 600)
 if err != nil { t.Fatal(err) }
 body := boxes[0].Children[0]
 if len(body.Children) != 1 || len(body.Children[0].Children) != 3 {
  t.Fatalf("unexpected layout structure: %+v", body.Children)
 }
 outer := body.Children[0]
 before, middle, after := outer.Children[0], outer.Children[1], outer.Children[2]
 if middle.Content.Height != 4 { t.Errorf("middle content height = %v, want 4", middle.Content.Height) }
 if got := middle.Content.Y - (before.Content.Y + before.Content.Height); got != 30 {
  t.Errorf("before-to-middle gap = %v, want 30", got)
 }
 if got := after.Content.Y - (middle.Content.Y + middle.Content.Height); got != 5 {
  t.Errorf("middle-to-after gap = %v, want 5", got)
 }
 if outer.Content.Height != 59 { t.Errorf("outer height = %v, want 59", outer.Content.Height) }
}


// Stage 1158: a minimum height overriding the maximum separates an ordinary block's margin struts.
func TestLayoutHiddenBFCMinOverridesMaxOrdinaryBlockBetweenBFCs(t *testing.T) {
 source := `<html><head><style>
 body { margin: 0; }
 .outer { visibility: hidden; overflow: hidden; }
 .before, .after { overflow: hidden; height: 10px; }
 .before { margin-bottom: 20px; }
 .middle { margin-top: 30px; margin-bottom: -5px; height: 8px; max-height: 4px; min-height: 12px; }
 .after { margin-top: 10px; }
 </style></head><body><div class="outer">
 <div class="before"></div><div class="middle"></div><div class="after"></div>
 </div></body></html>`
 doc, err := parseDocument(strings.NewReader(source))
 if err != nil { t.Fatal(err) }
 boxes, err := doc.Layout(800, 600)
 if err != nil { t.Fatal(err) }
 body := boxes[0].Children[0]
 if len(body.Children) != 1 || len(body.Children[0].Children) != 3 {
  t.Fatalf("unexpected layout structure: %+v", body.Children)
 }
 outer := body.Children[0]
 before, middle, after := outer.Children[0], outer.Children[1], outer.Children[2]
 if middle.Content.Height != 12 { t.Errorf("middle content height = %v, want 12", middle.Content.Height) }
 if got := middle.Content.Y - (before.Content.Y + before.Content.Height); got != 30 {
  t.Errorf("before-to-middle gap = %v, want 30", got)
 }
 if got := after.Content.Y - (middle.Content.Y + middle.Content.Height); got != 5 {
  t.Errorf("middle-to-after gap = %v, want 5", got)
 }
 if outer.Content.Height != 67 { t.Errorf("outer height = %v, want 67", outer.Content.Height) }
}


// Stage 1159: a maximum height separates an ordinary block's margin struts.
func TestLayoutHiddenBFCTightMaxHeightOrdinaryBlockBetweenBFCs(t *testing.T) {
 source := `<html><head><style>
 body { margin: 0; }
 .outer { visibility: hidden; overflow: hidden; }
 .before, .after { overflow: hidden; height: 10px; }
 .before { margin-bottom: 20px; }
 .middle { margin-top: 30px; margin-bottom: -5px; height: 8px; max-height: 2px; }
 .after { margin-top: 10px; }
 </style></head><body><div class="outer">
 <div class="before"></div><div class="middle"></div><div class="after"></div>
 </div></body></html>`
 doc, err := parseDocument(strings.NewReader(source))
 if err != nil { t.Fatal(err) }
 boxes, err := doc.Layout(800, 600)
 if err != nil { t.Fatal(err) }
 body := boxes[0].Children[0]
 if len(body.Children) != 1 || len(body.Children[0].Children) != 3 {
  t.Fatalf("unexpected layout structure: %+v", body.Children)
 }
 outer := body.Children[0]
 before, middle, after := outer.Children[0], outer.Children[1], outer.Children[2]
 if middle.Content.Height != 2 { t.Errorf("middle content height = %v, want 2", middle.Content.Height) }
 if got := middle.Content.Y - (before.Content.Y + before.Content.Height); got != 30 {
  t.Errorf("before-to-middle gap = %v, want 30", got)
 }
 if got := after.Content.Y - (middle.Content.Y + middle.Content.Height); got != 5 {
  t.Errorf("middle-to-after gap = %v, want 5", got)
 }
 if outer.Content.Height != 57 { t.Errorf("outer height = %v, want 57", outer.Content.Height) }
}




// Stage 1160: equal minimum and maximum heights separates an ordinary block's margin struts.
func TestLayoutHiddenBFCEqualHeightBoundsOrdinaryBlockBetweenBFCs(t *testing.T) {
 source := `<html><head><style>
 body { margin: 0; }
 .outer { visibility: hidden; overflow: hidden; }
 .before, .after { overflow: hidden; height: 10px; }
 .before { margin-bottom: 20px; }
 .middle { margin-top: 30px; margin-bottom: -5px; height: 8px; max-height: 2px; min-height: 2px; }
 .after { margin-top: 10px; }
 </style></head><body><div class="outer">
 <div class="before"></div><div class="middle"></div><div class="after"></div>
 </div></body></html>`
 doc, err := parseDocument(strings.NewReader(source))
 if err != nil { t.Fatal(err) }
 boxes, err := doc.Layout(800, 600)
 if err != nil { t.Fatal(err) }
 body := boxes[0].Children[0]
 if len(body.Children) != 1 || len(body.Children[0].Children) != 3 {
  t.Fatalf("unexpected layout structure: %+v", body.Children)
 }
 outer := body.Children[0]
 before, middle, after := outer.Children[0], outer.Children[1], outer.Children[2]
 if middle.Content.Height != 2 { t.Errorf("middle content height = %v, want 2", middle.Content.Height) }
 if got := middle.Content.Y - (before.Content.Y + before.Content.Height); got != 30 {
  t.Errorf("before-to-middle gap = %v, want 30", got)
 }
 if got := after.Content.Y - (middle.Content.Y + middle.Content.Height); got != 5 {
  t.Errorf("middle-to-after gap = %v, want 5", got)
 }
 if outer.Content.Height != 57 { t.Errorf("outer height = %v, want 57", outer.Content.Height) }
}




// Stage 1161: a minimum exceeding the maximum separates an ordinary block's margin struts.
func TestLayoutHiddenBFCMinimumExceedsMaximumOrdinaryBlockBetweenBFCs(t *testing.T) {
 source := `<html><head><style>
 body { margin: 0; }
 .outer { visibility: hidden; overflow: hidden; }
 .before, .after { overflow: hidden; height: 10px; }
 .before { margin-bottom: 20px; }
 .middle { margin-top: 30px; margin-bottom: -5px; height: 8px; max-height: 2px; min-height: 12px; }
 .after { margin-top: 10px; }
 </style></head><body><div class="outer">
 <div class="before"></div><div class="middle"></div><div class="after"></div>
 </div></body></html>`
 doc, err := parseDocument(strings.NewReader(source))
 if err != nil { t.Fatal(err) }
 boxes, err := doc.Layout(800, 600)
 if err != nil { t.Fatal(err) }
 body := boxes[0].Children[0]
 if len(body.Children) != 1 || len(body.Children[0].Children) != 3 {
  t.Fatalf("unexpected layout structure: %+v", body.Children)
 }
 outer := body.Children[0]
 before, middle, after := outer.Children[0], outer.Children[1], outer.Children[2]
 if middle.Content.Height != 12 { t.Errorf("middle content height = %v, want 12", middle.Content.Height) }
 if got := middle.Content.Y - (before.Content.Y + before.Content.Height); got != 30 {
  t.Errorf("before-to-middle gap = %v, want 30", got)
 }
 if got := after.Content.Y - (middle.Content.Y + middle.Content.Height); got != 5 {
  t.Errorf("middle-to-after gap = %v, want 5", got)
 }
 if outer.Content.Height != 67 { t.Errorf("outer height = %v, want 67", outer.Content.Height) }
}




// Stage 1162: a zero-max-height padded ordinary block separates adjacent margin struts.
func TestLayoutHiddenBFCZeroMaxHeightPaddedOrdinaryBlockBetweenBFCs(t *testing.T) {
 source := `<html><head><style>
 body { margin: 0; }
 .outer { visibility: hidden; overflow: hidden; }
 .before, .after { overflow: hidden; height: 10px; }
 .before { margin-bottom: 20px; }
 .middle { margin-top: 30px; margin-bottom: -5px; height: 8px; max-height: 0px; padding-top: 3px; padding-bottom: 4px; }
 .after { margin-top: 10px; }
 </style></head><body><div class="outer">
 <div class="before"></div><div class="middle"></div><div class="after"></div>
 </div></body></html>`
 doc, err := parseDocument(strings.NewReader(source))
 if err != nil { t.Fatal(err) }
 boxes, err := doc.Layout(800, 600)
 if err != nil { t.Fatal(err) }
 body := boxes[0].Children[0]
 if len(body.Children) != 1 || len(body.Children[0].Children) != 3 {
  t.Fatalf("unexpected layout structure: %+v", body.Children)
 }
 outer := body.Children[0]
 before, middle, after := outer.Children[0], outer.Children[1], outer.Children[2]
 if middle.Content.Height != 0 { t.Errorf("middle content height = %v, want 0", middle.Content.Height) }
 if got := middle.Content.Y - (before.Content.Y + before.Content.Height); got != 33 {
  t.Errorf("before-to-middle content gap = %v, want 33", got)
 }
 if got := after.Content.Y - middle.Content.Y; got != 9 {
  t.Errorf("middle-to-after content gap = %v, want 9", got)
 }
 if outer.Content.Height != 62 { t.Errorf("outer height = %v, want 62", outer.Content.Height) }
}




// Stage 1163: a positive-max-height padded ordinary block separates adjacent margin struts.
func TestLayoutHiddenBFCPositiveMaxHeightPaddedOrdinaryBlockBetweenBFCs(t *testing.T) {
 source := `<html><head><style>
 body { margin: 0; }
 .outer { visibility: hidden; overflow: hidden; }
 .before, .after { overflow: hidden; height: 10px; }
 .before { margin-bottom: 20px; }
 .middle { margin-top: 30px; margin-bottom: -5px; height: 8px; max-height: 2px; padding-top: 3px; padding-bottom: 4px; }
 .after { margin-top: 10px; }
 </style></head><body><div class="outer">
 <div class="before"></div><div class="middle"></div><div class="after"></div>
 </div></body></html>`
 doc, err := parseDocument(strings.NewReader(source))
 if err != nil { t.Fatal(err) }
 boxes, err := doc.Layout(800, 600)
 if err != nil { t.Fatal(err) }
 body := boxes[0].Children[0]
 if len(body.Children) != 1 || len(body.Children[0].Children) != 3 {
  t.Fatalf("unexpected layout structure: %+v", body.Children)
 }
 outer := body.Children[0]
 before, middle, after := outer.Children[0], outer.Children[1], outer.Children[2]
 if middle.Content.Height != 2 { t.Errorf("middle content height = %v, want 2", middle.Content.Height) }
 if got := middle.Content.Y - (before.Content.Y + before.Content.Height); got != 33 {
  t.Errorf("before-to-middle content gap = %v, want 33", got)
 }
 if got := after.Content.Y - (middle.Content.Y + middle.Content.Height); got != 9 {
  t.Errorf("middle-to-after content gap = %v, want 9", got)
 }
 if outer.Content.Height != 64 { t.Errorf("outer height = %v, want 64", outer.Content.Height) }
}




// Stage 1164: a positive-max-height bordered ordinary block separates adjacent margin struts.
func TestLayoutHiddenBFCPositiveMaxHeightBorderedOrdinaryBlockBetweenBFCs(t *testing.T) {
 source := `<html><head><style>
 body { margin: 0; }
 .outer { visibility: hidden; overflow: hidden; }
 .before, .after { overflow: hidden; height: 10px; }
 .before { margin-bottom: 20px; }
 .middle { margin-top: 30px; margin-bottom: -5px; height: 8px; max-height: 2px; border-top-width: 3px; border-bottom-width: 4px; }
 .after { margin-top: 10px; }
 </style></head><body><div class="outer">
 <div class="before"></div><div class="middle"></div><div class="after"></div>
 </div></body></html>`
 doc, err := parseDocument(strings.NewReader(source))
 if err != nil { t.Fatal(err) }
 boxes, err := doc.Layout(800, 600)
 if err != nil { t.Fatal(err) }
 body := boxes[0].Children[0]
 if len(body.Children) != 1 || len(body.Children[0].Children) != 3 {
  t.Fatalf("unexpected layout structure: %+v", body.Children)
 }
 outer := body.Children[0]
 before, middle, after := outer.Children[0], outer.Children[1], outer.Children[2]
 if middle.Content.Height != 2 { t.Errorf("middle content height = %v, want 2", middle.Content.Height) }
 if got := middle.Content.Y - (before.Content.Y + before.Content.Height); got != 33 {
  t.Errorf("before-to-middle content gap = %v, want 33", got)
 }
 if got := after.Content.Y - (middle.Content.Y + middle.Content.Height); got != 9 {
  t.Errorf("middle-to-after content gap = %v, want 9", got)
 }
 if outer.Content.Height != 64 { t.Errorf("outer height = %v, want 64", outer.Content.Height) }
}



// Stage 1165: a zero-max-height bordered ordinary block separates adjacent margin struts.
func TestLayoutHiddenBFCZeroMaxHeightBorderedOrdinaryBlockBetweenBFCs(t *testing.T) {
 source := `<html><head><style>
 body { margin: 0; }
 .outer { visibility: hidden; overflow: hidden; }
 .before, .after { overflow: hidden; height: 10px; }
 .before { margin-bottom: 20px; }
 .middle { margin-top: 30px; margin-bottom: -5px; height: 8px; max-height: 0px; border-top-width: 3px; border-bottom-width: 4px; }
 .after { margin-top: 10px; }
 </style></head><body><div class="outer">
 <div class="before"></div><div class="middle"></div><div class="after"></div>
 </div></body></html>`
 doc, err := parseDocument(strings.NewReader(source))
 if err != nil { t.Fatal(err) }
 boxes, err := doc.Layout(800, 600)
 if err != nil { t.Fatal(err) }
 body := boxes[0].Children[0]
 if len(body.Children) != 1 || len(body.Children[0].Children) != 3 {
  t.Fatalf("unexpected layout structure: %+v", body.Children)
 }
 outer := body.Children[0]
 before, middle, after := outer.Children[0], outer.Children[1], outer.Children[2]
 if middle.Content.Height != 0 { t.Errorf("middle content height = %v, want 0", middle.Content.Height) }
 if got := middle.Content.Y - (before.Content.Y + before.Content.Height); got != 33 {
  t.Errorf("before-to-middle content gap = %v, want 33", got)
 }
 if got := after.Content.Y - (middle.Content.Y + middle.Content.Height); got != 9 {
  t.Errorf("middle-to-after content gap = %v, want 9", got)
 }
 if outer.Content.Height != 62 { t.Errorf("outer height = %v, want 62", outer.Content.Height) }
}

// Stage 1166: a zero-max-height padded and bordered ordinary block separates adjacent margin struts.
func TestLayoutHiddenBFCZeroMaxHeightPaddedBorderedOrdinaryBlockBetweenBFCs(t *testing.T) {
 source := `<html><head><style>
 body { margin: 0; }
 .outer { visibility: hidden; overflow: hidden; }
 .before, .after { overflow: hidden; height: 10px; }
 .before { margin-bottom: 20px; }
 .middle { margin-top: 30px; margin-bottom: -5px; height: 8px; max-height: 0px; border-top-width: 3px; border-bottom-width: 4px; padding-top: 2px; padding-bottom: 6px; }
 .after { margin-top: 10px; }
 </style></head><body><div class="outer">
 <div class="before"></div><div class="middle"></div><div class="after"></div>
 </div></body></html>`
 doc, err := parseDocument(strings.NewReader(source))
 if err != nil { t.Fatal(err) }
 boxes, err := doc.Layout(800, 600)
 if err != nil { t.Fatal(err) }
 body := boxes[0].Children[0]
 if len(body.Children) != 1 || len(body.Children[0].Children) != 3 {
  t.Fatalf("unexpected layout structure: %+v", body.Children)
 }
 outer := body.Children[0]
 before, middle, after := outer.Children[0], outer.Children[1], outer.Children[2]
 if middle.Content.Height != 0 { t.Errorf("middle content height = %v, want 0", middle.Content.Height) }
 if got := middle.Content.Y - (before.Content.Y + before.Content.Height); got != 35 {
  t.Errorf("before-to-middle content gap = %v, want 35", got)
 }
 if got := after.Content.Y - (middle.Content.Y + middle.Content.Height); got != 15 {
  t.Errorf("middle-to-after content gap = %v, want 15", got)
 }
 if outer.Content.Height != 70 { t.Errorf("outer height = %v, want 70", outer.Content.Height) }
}

// Stage 1167: a minimum-height override on a padded and bordered ordinary block separates adjacent margin struts.
func TestLayoutHiddenBFCMinHeightOverridesZeroMaxHeightPaddedBorderedOrdinaryBlockBetweenBFCs(t *testing.T) {
 source := `<html><head><style>
 body { margin: 0; }
 .outer { visibility: hidden; overflow: hidden; }
 .before, .after { overflow: hidden; height: 10px; }
 .before { margin-bottom: 20px; }
 .middle { margin-top: 30px; margin-bottom: -5px; height: 8px; max-height: 0px; min-height: 2px; border-top-width: 3px; border-bottom-width: 4px; padding-top: 2px; padding-bottom: 6px; }
 .after { margin-top: 10px; }
 </style></head><body><div class="outer">
 <div class="before"></div><div class="middle"></div><div class="after"></div>
 </div></body></html>`
 doc, err := parseDocument(strings.NewReader(source))
 if err != nil { t.Fatal(err) }
 boxes, err := doc.Layout(800, 600)
 if err != nil { t.Fatal(err) }
 body := boxes[0].Children[0]
 if len(body.Children) != 1 || len(body.Children[0].Children) != 3 {
  t.Fatalf("unexpected layout structure: %+v", body.Children)
 }
 outer := body.Children[0]
 before, middle, after := outer.Children[0], outer.Children[1], outer.Children[2]
 if middle.Content.Height != 2 { t.Errorf("middle content height = %v, want 2", middle.Content.Height) }
 if got := middle.Content.Y - (before.Content.Y + before.Content.Height); got != 35 {
  t.Errorf("before-to-middle content gap = %v, want 35", got)
 }
 if got := after.Content.Y - (middle.Content.Y + middle.Content.Height); got != 15 {
  t.Errorf("middle-to-after content gap = %v, want 15", got)
 }
 if outer.Content.Height != 72 { t.Errorf("outer height = %v, want 72", outer.Content.Height) }
}

// Stage 1168: a minimum-height override on a padded and bordered ordinary block separates adjacent margin struts.
func TestLayoutHiddenBFCMinHeightOverridePositiveTrailingMarginPaddedBorderedOrdinaryBlockBetweenBFCs(t *testing.T) {
 source := `<html><head><style>
 body { margin: 0; }
 .outer { visibility: hidden; overflow: hidden; }
 .before, .after { overflow: hidden; height: 10px; }
 .before { margin-bottom: 20px; }
 .middle { margin-top: 30px; margin-bottom: -5px; height: 8px; max-height: 0px; min-height: 2px; border-top-width: 3px; border-bottom-width: 4px; padding-top: 2px; padding-bottom: 6px; }
 .after { margin-top: 15px; }
 </style></head><body><div class="outer">
 <div class="before"></div><div class="middle"></div><div class="after"></div>
 </div></body></html>`
 doc, err := parseDocument(strings.NewReader(source))
 if err != nil { t.Fatal(err) }
 boxes, err := doc.Layout(800, 600)
 if err != nil { t.Fatal(err) }
 body := boxes[0].Children[0]
 if len(body.Children) != 1 || len(body.Children[0].Children) != 3 {
  t.Fatalf("unexpected layout structure: %+v", body.Children)
 }
 outer := body.Children[0]
 before, middle, after := outer.Children[0], outer.Children[1], outer.Children[2]
 if middle.Content.Height != 2 { t.Errorf("middle content height = %v, want 2", middle.Content.Height) }
 if got := middle.Content.Y - (before.Content.Y + before.Content.Height); got != 35 {
  t.Errorf("before-to-middle content gap = %v, want 35", got)
 }
 if got := after.Content.Y - (middle.Content.Y + middle.Content.Height); got != 20 {
  t.Errorf("middle-to-after content gap = %v, want 20", got)
 }
 if outer.Content.Height != 77 { t.Errorf("outer height = %v, want 77", outer.Content.Height) }
}

// Stage 1169: a minimum-height override on a padded and bordered ordinary block separates adjacent margin struts.
func TestLayoutHiddenBFCMinHeightOverrideNegativeTrailingMarginPaddedBorderedOrdinaryBlockBetweenBFCs(t *testing.T) {
 source := `<html><head><style>
 body { margin: 0; }
 .outer { visibility: hidden; overflow: hidden; }
 .before, .after { overflow: hidden; height: 10px; }
 .before { margin-bottom: 20px; }
 .middle { margin-top: 30px; margin-bottom: -5px; height: 8px; max-height: 0px; min-height: 2px; border-top-width: 3px; border-bottom-width: 4px; padding-top: 2px; padding-bottom: 6px; }
 .after { margin-top: 3px; }
 </style></head><body><div class="outer">
 <div class="before"></div><div class="middle"></div><div class="after"></div>
 </div></body></html>`
 doc, err := parseDocument(strings.NewReader(source))
 if err != nil { t.Fatal(err) }
 boxes, err := doc.Layout(800, 600)
 if err != nil { t.Fatal(err) }
 body := boxes[0].Children[0]
 if len(body.Children) != 1 || len(body.Children[0].Children) != 3 {
  t.Fatalf("unexpected layout structure: %+v", body.Children)
 }
 outer := body.Children[0]
 before, middle, after := outer.Children[0], outer.Children[1], outer.Children[2]
 if middle.Content.Height != 2 { t.Errorf("middle content height = %v, want 2", middle.Content.Height) }
 if got := middle.Content.Y - (before.Content.Y + before.Content.Height); got != 35 {
  t.Errorf("before-to-middle content gap = %v, want 35", got)
 }
 if got := after.Content.Y - (middle.Content.Y + middle.Content.Height); got != 8 {
  t.Errorf("middle-to-after content gap = %v, want 8", got)
 }
 if outer.Content.Height != 65 { t.Errorf("outer height = %v, want 65", outer.Content.Height) }
}

// Stage 1170: a minimum-height override on a padded and bordered ordinary block separates adjacent margin struts.
func TestLayoutHiddenBFCMinHeightOverrideBothNegativeMarginsPaddedBorderedOrdinaryBlockBetweenBFCs(t *testing.T) {
 source := `<html><head><style>
 body { margin: 0; }
 .outer { visibility: hidden; overflow: hidden; }
 .before, .after { overflow: hidden; height: 10px; }
 .before { margin-bottom: 20px; }
 .middle { margin-top: 30px; margin-bottom: -5px; height: 8px; max-height: 0px; min-height: 2px; border-top-width: 3px; border-bottom-width: 4px; padding-top: 2px; padding-bottom: 6px; }
 .after { margin-top: -8px; }
 </style></head><body><div class="outer">
 <div class="before"></div><div class="middle"></div><div class="after"></div>
 </div></body></html>`
 doc, err := parseDocument(strings.NewReader(source))
 if err != nil { t.Fatal(err) }
 boxes, err := doc.Layout(800, 600)
 if err != nil { t.Fatal(err) }
 body := boxes[0].Children[0]
 if len(body.Children) != 1 || len(body.Children[0].Children) != 3 {
  t.Fatalf("unexpected layout structure: %+v", body.Children)
 }
 outer := body.Children[0]
 before, middle, after := outer.Children[0], outer.Children[1], outer.Children[2]
 if middle.Content.Height != 2 { t.Errorf("middle content height = %v, want 2", middle.Content.Height) }
 if got := middle.Content.Y - (before.Content.Y + before.Content.Height); got != 35 {
  t.Errorf("before-to-middle content gap = %v, want 35", got)
 }
 if got := after.Content.Y - (middle.Content.Y + middle.Content.Height); got != 2 {
  t.Errorf("middle-to-after content gap = %v, want 2", got)
 }
 if outer.Content.Height != 59 { t.Errorf("outer height = %v, want 59", outer.Content.Height) }
}

// Stage 1171: a minimum-height override on a padded and bordered ordinary block separates adjacent margin struts.
func TestLayoutHiddenBFCMinHeightOverrideZeroTrailingMarginPaddedBorderedOrdinaryBlockBetweenBFCs(t *testing.T) {
 source := `<html><head><style>
 body { margin: 0; }
 .outer { visibility: hidden; overflow: hidden; }
 .before, .after { overflow: hidden; height: 10px; }
 .before { margin-bottom: 20px; }
 .middle { margin-top: 30px; margin-bottom: -5px; height: 8px; max-height: 0px; min-height: 2px; border-top-width: 3px; border-bottom-width: 4px; padding-top: 2px; padding-bottom: 6px; }
 .after { margin-top: 0px; }
 </style></head><body><div class="outer">
 <div class="before"></div><div class="middle"></div><div class="after"></div>
 </div></body></html>`
 doc, err := parseDocument(strings.NewReader(source))
 if err != nil { t.Fatal(err) }
 boxes, err := doc.Layout(800, 600)
 if err != nil { t.Fatal(err) }
 body := boxes[0].Children[0]
 if len(body.Children) != 1 || len(body.Children[0].Children) != 3 {
  t.Fatalf("unexpected layout structure: %+v", body.Children)
 }
 outer := body.Children[0]
 before, middle, after := outer.Children[0], outer.Children[1], outer.Children[2]
 if middle.Content.Height != 2 { t.Errorf("middle content height = %v, want 2", middle.Content.Height) }
 if got := middle.Content.Y - (before.Content.Y + before.Content.Height); got != 35 {
  t.Errorf("before-to-middle content gap = %v, want 35", got)
 }
 if got := after.Content.Y - (middle.Content.Y + middle.Content.Height); got != 5 {
  t.Errorf("middle-to-after content gap = %v, want 5", got)
 }
 if outer.Content.Height != 62 { t.Errorf("outer height = %v, want 62", outer.Content.Height) }
}

// Stage 1172: a minimum-height override on a padded and bordered ordinary block separates adjacent margin struts.
func TestLayoutHiddenBFCMinHeightOverrideZeroLeadingMarginPaddedBorderedOrdinaryBlockBetweenBFCs(t *testing.T) {
 source := `<html><head><style>
 body { margin: 0; }
 .outer { visibility: hidden; overflow: hidden; }
 .before, .after { overflow: hidden; height: 10px; }
 .before { margin-bottom: 20px; }
 .middle { margin-top: 0px; margin-bottom: -5px; height: 8px; max-height: 0px; min-height: 2px; border-top-width: 3px; border-bottom-width: 4px; padding-top: 2px; padding-bottom: 6px; }
 .after { margin-top: 0px; }
 </style></head><body><div class="outer">
 <div class="before"></div><div class="middle"></div><div class="after"></div>
 </div></body></html>`
 doc, err := parseDocument(strings.NewReader(source))
 if err != nil { t.Fatal(err) }
 boxes, err := doc.Layout(800, 600)
 if err != nil { t.Fatal(err) }
 body := boxes[0].Children[0]
 if len(body.Children) != 1 || len(body.Children[0].Children) != 3 {
  t.Fatalf("unexpected layout structure: %+v", body.Children)
 }
 outer := body.Children[0]
 before, middle, after := outer.Children[0], outer.Children[1], outer.Children[2]
 if middle.Content.Height != 2 { t.Errorf("middle content height = %v, want 2", middle.Content.Height) }
 if got := middle.Content.Y - (before.Content.Y + before.Content.Height); got != 25 {
  t.Errorf("before-to-middle content gap = %v, want 25", got)
 }
 if got := after.Content.Y - (middle.Content.Y + middle.Content.Height); got != 5 {
  t.Errorf("middle-to-after content gap = %v, want 5", got)
 }
 if outer.Content.Height != 52 { t.Errorf("outer height = %v, want 52", outer.Content.Height) }
}











// Stage 1173: leading margins collapse with the preceding BFC's trailing margin,
// even when the ordinary separator has constrained height, padding and borders.
func TestLayoutHiddenBFCMinHeightOverrideLeadingMarginStrut(t *testing.T) {
 for _, tc := range []struct {
  name string
  margin int
  gap, height float64
 }{
  {"smaller positive", 10, 25, 52},
  {"larger positive", 25, 30, 57},
  {"negative", -5, 20, 47},
  {"equal positive", 20, 25, 52},
  {"zero", 0, 25, 52},
 } {
  t.Run(tc.name, func(t *testing.T) {
   source := fmt.Sprintf(`<html><head><style>
    body { margin: 0; }
    .outer { visibility: hidden; overflow: hidden; }
    .before, .after { overflow: hidden; height: 10px; }
    .before { margin-bottom: 20px; }
    .middle { margin-top: %dpx; margin-bottom: -5px; height: 8px; max-height: 0px; min-height: 2px; border-top-width: 3px; border-bottom-width: 4px; padding-top: 2px; padding-bottom: 6px; }
    .after { margin-top: 0px; }
   </style></head><body><div class="outer">
    <div class="before"></div><div class="middle"></div><div class="after"></div>
   </div></body></html>`, tc.margin)
   doc, err := parseDocument(strings.NewReader(source))
   if err != nil { t.Fatal(err) }
   boxes, err := doc.Layout(800, 600)
   if err != nil { t.Fatal(err) }
   body := boxes[0].Children[0]
   if len(body.Children) != 1 || len(body.Children[0].Children) != 3 {
    t.Fatalf("unexpected layout structure: %+v", body.Children)
   }
   outer := body.Children[0]
   before, middle, after := outer.Children[0], outer.Children[1], outer.Children[2]
   if middle.Content.Height != 2 { t.Errorf("middle content height = %v, want 2", middle.Content.Height) }
   if got := middle.Content.Y - (before.Content.Y + before.Content.Height); got != tc.gap {
    t.Errorf("before-to-middle content gap = %v, want %v", got, tc.gap)
   }
   if got := after.Content.Y - (middle.Content.Y + middle.Content.Height); got != 5 {
    t.Errorf("middle-to-after content gap = %v, want 5", got)
   }
   if outer.Content.Height != tc.height { t.Errorf("outer height = %v, want %v", outer.Content.Height, tc.height) }
  })
 }
}


// Stage 1174: trailing margins of a constrained ordinary block collapse
// with the following BFC's leading margin outside the border box.
func TestLayoutHiddenBFCMinHeightOverrideTrailingMarginStrut(t *testing.T) {
 for _, tc := range []struct {
  name string
  margin, next int
  gap, height float64
 }{
  {"negative", -8, 0, 2, 49},
  {"zero", 0, 0, 10, 57},
  {"smaller positive", 3, 8, 18, 65},
  {"larger positive", 12, 8, 22, 69},
  {"mixed signs", -5, 8, 13, 60},
  {"positive then negative", 12, -5, 17, 64},
  {"negative then positive", -8, 12, 14, 61},
  {"both negative", -5, -8, 2, 49},
  {"equal positive", 8, 8, 18, 65},
 } {
  t.Run(tc.name, func(t *testing.T) {
   source := fmt.Sprintf(`<html><head><style>
    body { margin: 0; }
    .outer { visibility: hidden; overflow: hidden; }
    .before, .after { overflow: hidden; height: 10px; }
    .before { margin-bottom: 20px; }
    .middle { margin-top: 10px; margin-bottom: %dpx; height: 8px; max-height: 0px; min-height: 2px; border-top-width: 3px; border-bottom-width: 4px; padding-top: 2px; padding-bottom: 6px; }
    .after { margin-top: %dpx; }
   </style></head><body><div class="outer">
    <div class="before"></div><div class="middle"></div><div class="after"></div>
   </div></body></html>`, tc.margin, tc.next)
   doc, err := parseDocument(strings.NewReader(source))
   if err != nil { t.Fatal(err) }
   boxes, err := doc.Layout(800, 600)
   if err != nil { t.Fatal(err) }
   body := boxes[0].Children[0]
   if len(body.Children) != 1 || len(body.Children[0].Children) != 3 {
    t.Fatalf("unexpected layout structure: %+v", body.Children)
   }
   outer := body.Children[0]
   before, middle, after := outer.Children[0], outer.Children[1], outer.Children[2]
   if middle.Content.Height != 2 { t.Errorf("middle height = %v, want 2", middle.Content.Height) }
   if got := middle.Content.Y - (before.Content.Y + before.Content.Height); got != 25 {
    t.Errorf("leading gap = %v, want 25", got)
   }
   if got := after.Content.Y - (middle.Content.Y + middle.Content.Height); got != tc.gap {
    t.Errorf("trailing gap = %v, want %v", got, tc.gap)
   }
   if outer.Content.Height != tc.height { t.Errorf("outer height = %v, want %v", outer.Content.Height, tc.height) }
  })
 }
}

// Stage 1175: min-height expands an auto-height ordinary block between BFCs.
func TestLayoutHiddenBFCAutoHeightMinHeightTrailingMarginStrut(t *testing.T) {
 for _, tc := range []struct {
  name string
  margin, next int
  gap, height float64
 }{
  {"negative", -8, 0, 2, 49},
  {"zero", 0, 0, 10, 57},
  {"smaller positive", 3, 8, 18, 65},
  {"larger positive", 12, 8, 22, 69},
  {"mixed signs", -5, 8, 13, 60},
  {"positive then negative", 12, -5, 17, 64},
  {"negative then positive", -8, 12, 14, 61},
  {"both negative", -5, -8, 2, 49},
  {"equal positive", 8, 8, 18, 65},
 } {
  t.Run(tc.name, func(t *testing.T) {
   source := fmt.Sprintf(`<html><head><style>
    body { margin: 0; }
    .outer { visibility: hidden; overflow: hidden; }
    .before, .after { overflow: hidden; height: 10px; }
    .before { margin-bottom: 20px; }
    .middle { margin-top: 10px; margin-bottom: %dpx; height: auto; min-height: 2px; border-top-width: 3px; border-bottom-width: 4px; padding-top: 2px; padding-bottom: 6px; }
    .after { margin-top: %dpx; }
   </style></head><body><div class="outer">
    <div class="before"></div><div class="middle"></div><div class="after"></div>
   </div></body></html>`, tc.margin, tc.next)
   doc, err := parseDocument(strings.NewReader(source))
   if err != nil { t.Fatal(err) }
   boxes, err := doc.Layout(800, 600)
   if err != nil { t.Fatal(err) }
   body := boxes[0].Children[0]
   if len(body.Children) != 1 || len(body.Children[0].Children) != 3 {
    t.Fatalf("unexpected layout structure: %+v", body.Children)
   }
   outer := body.Children[0]
   before, middle, after := outer.Children[0], outer.Children[1], outer.Children[2]
   if middle.Content.Height != 2 { t.Errorf("middle height = %v, want 2", middle.Content.Height) }
   if got := middle.Content.Y - (before.Content.Y + before.Content.Height); got != 25 {
    t.Errorf("leading gap = %v, want 25", got)
   }
   if got := after.Content.Y - (middle.Content.Y + middle.Content.Height); got != tc.gap {
    t.Errorf("trailing gap = %v, want %v", got, tc.gap)
   }
   if outer.Content.Height != tc.height { t.Errorf("outer height = %v, want %v", outer.Content.Height, tc.height) }
  })
 }
}

// Stage 1176: an auto-height separator grows to contain its child above min-height.
func TestLayoutHiddenBFCAutoHeightContentTrailingMarginStrut(t *testing.T) {
 for _, tc := range []struct {
  name string
  margin, next int
  gap, height float64
 }{
  {"negative", -8, 0, 2, 51},
  {"zero", 0, 0, 10, 59},
  {"smaller positive", 3, 8, 18, 67},
  {"larger positive", 12, 8, 22, 71},
  {"mixed signs", -5, 8, 13, 62},
  {"positive then negative", 12, -5, 17, 66},
  {"negative then positive", -8, 12, 14, 63},
  {"both negative", -5, -8, 2, 51},
  {"equal positive", 8, 8, 18, 67},
 } {
  t.Run(tc.name, func(t *testing.T) {
   source := fmt.Sprintf(`<html><head><style>
    body { margin: 0; }
    .outer { visibility: hidden; overflow: hidden; }
    .before, .after { overflow: hidden; height: 10px; }
    .before { margin-bottom: 20px; }
    .middle { margin-top: 10px; margin-bottom: %dpx; height: auto; min-height: 2px; border-top-width: 3px; border-bottom-width: 4px; padding-top: 2px; padding-bottom: 6px; }
    .after { margin-top: %dpx; }
    .child { height: 4px; overflow: hidden; }
   </style></head><body><div class="outer">
    <div class="before"></div><div class="middle"><div class="child"></div></div><div class="after"></div>
   </div></body></html>`, tc.margin, tc.next)
   doc, err := parseDocument(strings.NewReader(source))
   if err != nil { t.Fatal(err) }
   boxes, err := doc.Layout(800, 600)
   if err != nil { t.Fatal(err) }
   body := boxes[0].Children[0]
   if len(body.Children) != 1 || len(body.Children[0].Children) != 3 {
    t.Fatalf("unexpected layout structure: %+v", body.Children)
   }
   outer := body.Children[0]
   before, middle, after := outer.Children[0], outer.Children[1], outer.Children[2]
   if middle.Content.Height != 4 { t.Errorf("middle height = %v, want 4", middle.Content.Height) }
   if got := middle.Content.Y - (before.Content.Y + before.Content.Height); got != 25 {
    t.Errorf("leading gap = %v, want 25", got)
   }
   if got := after.Content.Y - (middle.Content.Y + middle.Content.Height); got != tc.gap {
    t.Errorf("trailing gap = %v, want %v", got, tc.gap)
   }
   if outer.Content.Height != tc.height { t.Errorf("outer height = %v, want %v", outer.Content.Height, tc.height) }
  })
 }
}

// Stage 1177: max-height limits an auto-height separator containing a taller child.
func TestLayoutHiddenBFCAutoHeightMaxHeightTrailingMarginStrut(t *testing.T) {
 for _, tc := range []struct {
  name string
  margin, next int
  gap, height float64
 }{
  {"negative", -8, 0, 2, 49},
  {"zero", 0, 0, 10, 57},
  {"smaller positive", 3, 8, 18, 65},
  {"larger positive", 12, 8, 22, 69},
  {"mixed signs", -5, 8, 13, 60},
  {"positive then negative", 12, -5, 17, 64},
  {"negative then positive", -8, 12, 14, 61},
  {"both negative", -5, -8, 2, 49},
  {"equal positive", 8, 8, 18, 65},
 } {
  t.Run(tc.name, func(t *testing.T) {
   source := fmt.Sprintf(`<html><head><style>
    body { margin: 0; }
    .outer { visibility: hidden; overflow: hidden; }
    .before, .after { overflow: hidden; height: 10px; }
    .before { margin-bottom: 20px; }
    .middle { margin-top: 10px; margin-bottom: %dpx; height: auto; max-height: 2px; border-top-width: 3px; border-bottom-width: 4px; padding-top: 2px; padding-bottom: 6px; }
    .after { margin-top: %dpx; }
    .child { height: 4px; overflow: hidden; }
   </style></head><body><div class="outer">
    <div class="before"></div><div class="middle"><div class="child"></div></div><div class="after"></div>
   </div></body></html>`, tc.margin, tc.next)
   doc, err := parseDocument(strings.NewReader(source))
   if err != nil { t.Fatal(err) }
   boxes, err := doc.Layout(800, 600)
   if err != nil { t.Fatal(err) }
   body := boxes[0].Children[0]
   if len(body.Children) != 1 || len(body.Children[0].Children) != 3 {
    t.Fatalf("unexpected layout structure: %+v", body.Children)
   }
   outer := body.Children[0]
   before, middle, after := outer.Children[0], outer.Children[1], outer.Children[2]
   if middle.Content.Height != 2 { t.Errorf("middle height = %v, want 2", middle.Content.Height) }
   if got := middle.Content.Y - (before.Content.Y + before.Content.Height); got != 25 {
    t.Errorf("leading gap = %v, want 25", got)
   }
   if got := after.Content.Y - (middle.Content.Y + middle.Content.Height); got != tc.gap {
    t.Errorf("trailing gap = %v, want %v", got, tc.gap)
   }
   if outer.Content.Height != tc.height { t.Errorf("outer height = %v, want %v", outer.Content.Height, tc.height) }
  })
 }
}

// Stage 1178: an auto-height separator is capped above the minimum by max-height.
func TestLayoutHiddenBFCAutoHeightBoundedTrailingMarginStrut(t *testing.T) {
 for _, tc := range []struct {
  name string
  margin, next int
  gap, height float64
 }{
  {"negative", -8, 0, 2, 53},
  {"zero", 0, 0, 10, 61},
  {"smaller positive", 3, 8, 18, 69},
  {"larger positive", 12, 8, 22, 73},
  {"mixed signs", -5, 8, 13, 64},
  {"positive then negative", 12, -5, 17, 68},
  {"negative then positive", -8, 12, 14, 65},
  {"both negative", -5, -8, 2, 53},
  {"equal positive", 8, 8, 18, 69},
 } {
  t.Run(tc.name, func(t *testing.T) {
   source := fmt.Sprintf(`<html><head><style>
    body { margin: 0; }
    .outer { visibility: hidden; overflow: hidden; }
    .before, .after { overflow: hidden; height: 10px; }
    .before { margin-bottom: 20px; }
    .middle { margin-top: 10px; margin-bottom: %dpx; height: auto; min-height: 2px; max-height: 6px; border-top-width: 3px; border-bottom-width: 4px; padding-top: 2px; padding-bottom: 6px; }
    .after { margin-top: %dpx; }
    .child { height: 10px; overflow: hidden; }
   </style></head><body><div class="outer">
    <div class="before"></div><div class="middle"><div class="child"></div></div><div class="after"></div>
   </div></body></html>`, tc.margin, tc.next)
   doc, err := parseDocument(strings.NewReader(source))
   if err != nil { t.Fatal(err) }
   boxes, err := doc.Layout(800, 600)
   if err != nil { t.Fatal(err) }
   body := boxes[0].Children[0]
   if len(body.Children) != 1 || len(body.Children[0].Children) != 3 {
    t.Fatalf("unexpected layout structure: %+v", body.Children)
   }
   outer := body.Children[0]
   before, middle, after := outer.Children[0], outer.Children[1], outer.Children[2]
   if middle.Content.Height != 6 { t.Errorf("middle height = %v, want 6", middle.Content.Height) }
   if got := middle.Content.Y - (before.Content.Y + before.Content.Height); got != 25 {
    t.Errorf("leading gap = %v, want 25", got)
   }
   if got := after.Content.Y - (middle.Content.Y + middle.Content.Height); got != tc.gap {
    t.Errorf("trailing gap = %v, want %v", got, tc.gap)
   }
   if outer.Content.Height != tc.height { t.Errorf("outer height = %v, want %v", outer.Content.Height, tc.height) }
  })
 }
}

// Stage 1179: min-height wins over a smaller max-height for an auto-height separator.
func TestLayoutHiddenBFCAutoHeightConflictingBoundsTrailingMarginStrut(t *testing.T) {
 for _, tc := range []struct {
  name string
  margin, next int
  gap, height float64
 }{
  {"negative", -8, 0, 2, 55},
  {"zero", 0, 0, 10, 63},
  {"smaller positive", 3, 8, 18, 71},
  {"larger positive", 12, 8, 22, 75},
  {"mixed signs", -5, 8, 13, 66},
  {"positive then negative", 12, -5, 17, 70},
  {"negative then positive", -8, 12, 14, 67},
  {"both negative", -5, -8, 2, 55},
  {"equal positive", 8, 8, 18, 71},
 } {
  t.Run(tc.name, func(t *testing.T) {
   source := fmt.Sprintf(`<html><head><style>
    body { margin: 0; }
    .outer { visibility: hidden; overflow: hidden; }
    .before, .after { overflow: hidden; height: 10px; }
    .before { margin-bottom: 20px; }
    .middle { margin-top: 10px; margin-bottom: %dpx; height: auto; min-height: 8px; max-height: 6px; border-top-width: 3px; border-bottom-width: 4px; padding-top: 2px; padding-bottom: 6px; }
    .after { margin-top: %dpx; }
    .child { height: 10px; overflow: hidden; }
   </style></head><body><div class="outer">
    <div class="before"></div><div class="middle"><div class="child"></div></div><div class="after"></div>
   </div></body></html>`, tc.margin, tc.next)
   doc, err := parseDocument(strings.NewReader(source))
   if err != nil { t.Fatal(err) }
   boxes, err := doc.Layout(800, 600)
   if err != nil { t.Fatal(err) }
   body := boxes[0].Children[0]
   if len(body.Children) != 1 || len(body.Children[0].Children) != 3 {
    t.Fatalf("unexpected layout structure: %+v", body.Children)
   }
   outer := body.Children[0]
   before, middle, after := outer.Children[0], outer.Children[1], outer.Children[2]
   if middle.Content.Height != 8 { t.Errorf("middle height = %v, want 8", middle.Content.Height) }
   if got := middle.Content.Y - (before.Content.Y + before.Content.Height); got != 25 {
    t.Errorf("leading gap = %v, want 25", got)
   }
   if got := after.Content.Y - (middle.Content.Y + middle.Content.Height); got != tc.gap {
    t.Errorf("trailing gap = %v, want %v", got, tc.gap)
   }
   if outer.Content.Height != tc.height { t.Errorf("outer height = %v, want %v", outer.Content.Height, tc.height) }
  })
 }
}


// Stage 1180: border-box height constraints include vertical padding and borders.
func TestLayoutBorderBoxHeightIncludesVerticalEdges(t *testing.T) {
 source := `<html><head><style>
  body { margin: 0; }
  .box { box-sizing: border-box; border-style: solid; height: 20px; padding-top: 2px; padding-bottom: 6px; border-top-width: 3px; border-bottom-width: 4px; }
 </style></head><body><div class="box"></div></body></html>`
 doc, err := parseDocument(strings.NewReader(source))
 if err != nil { t.Fatal(err) }
 boxes, err := doc.Layout(800, 600)
 if err != nil { t.Fatal(err) }
 if len(boxes) != 1 || len(boxes[0].Children) != 1 || len(boxes[0].Children[0].Children) != 1 {
  t.Fatalf("unexpected layout structure: %+v", boxes)
 }
 box := boxes[0].Children[0].Children[0]
 if box.Content.Height != 5 {
  t.Errorf("border-box content height = %v, want 5 (20 - 2 - 6 - 3 - 4)", box.Content.Height)
 }
 if box.Content.Y != 5 {
  t.Errorf("content y = %v, want 5 (top border + padding)", box.Content.Y)
 }
 if box.BorderTop != 3 || box.BorderBottom != 4 || box.PaddingTop != 2 || box.PaddingBottom != 6 {
  t.Errorf("unexpected vertical edges: border=(%v,%v) padding=(%v,%v)", box.BorderTop, box.BorderBottom, box.PaddingTop, box.PaddingBottom)
 }
}


// Stage 1181: border-box min-height is converted to the content-box constraint.
func TestLayoutBorderBoxMinHeightIncludesVerticalEdges(t *testing.T) {
 source := `<html><head><style>
  body { margin: 0; }
  .box { box-sizing: border-box; border-style: solid; height: auto; min-height: 20px; padding-top: 2px; padding-bottom: 6px; border-top-width: 3px; border-bottom-width: 4px; }
  .child { height: 2px; overflow: hidden; }
 </style></head><body><div class="box"><div class="child"></div></div></body></html>`
 doc, err := parseDocument(strings.NewReader(source))
 if err != nil { t.Fatal(err) }
 boxes, err := doc.Layout(800, 600)
 if err != nil { t.Fatal(err) }
 if len(boxes) != 1 || len(boxes[0].Children) != 1 || len(boxes[0].Children[0].Children) != 1 || len(boxes[0].Children[0].Children[0].Children) != 1 {
  t.Fatalf("unexpected layout structure: %+v", boxes)
 }
 box := boxes[0].Children[0].Children[0]
 if box.Content.Height != 5 {
  t.Errorf("border-box min-height content = %v, want 5 (20 - 2 - 6 - 3 - 4)", box.Content.Height)
 }
 if box.Content.Y != 5 {
  t.Errorf("content y = %v, want 5", box.Content.Y)
 }
}


// Stage 1182: border-box max-height is converted to the content-box constraint.
func TestLayoutBorderBoxMaxHeightIncludesVerticalEdges(t *testing.T) {
 source := `<html><head><style>
  body { margin: 0; }
  .box { box-sizing: border-box; border-style: solid; height: auto; max-height: 20px; padding-top: 2px; padding-bottom: 6px; border-top-width: 3px; border-bottom-width: 4px; }
  .child { height: 10px; overflow: hidden; }
 </style></head><body><div class="box"><div class="child"></div></div></body></html>`
 doc, err := parseDocument(strings.NewReader(source))
 if err != nil { t.Fatal(err) }
 boxes, err := doc.Layout(800, 600)
 if err != nil { t.Fatal(err) }
 if len(boxes) != 1 || len(boxes[0].Children) != 1 || len(boxes[0].Children[0].Children) != 1 || len(boxes[0].Children[0].Children[0].Children) != 1 {
  t.Fatalf("unexpected layout structure: %+v", boxes)
 }
 box := boxes[0].Children[0].Children[0]
 if box.Content.Height != 5 {
  t.Errorf("border-box max-height content = %v, want 5 (20 - 2 - 6 - 3 - 4)", box.Content.Height)
 }
 if box.Content.Y != 5 {
  t.Errorf("content y = %v, want 5", box.Content.Y)
 }
}


// Stage 1183: border-box width constraints include horizontal padding and borders.
func TestLayoutBorderBoxWidthIncludesHorizontalEdges(t *testing.T) {
 source := `<html><head><style>
  body { margin: 0; }
  .box { box-sizing: border-box; border-style: solid; width: 20px; padding-left: 2px; padding-right: 6px; border-left-width: 3px; border-right-width: 4px; }
 </style></head><body><div class="box"></div></body></html>`
 doc, err := parseDocument(strings.NewReader(source))
 if err != nil { t.Fatal(err) }
 boxes, err := doc.Layout(800, 600)
 if err != nil { t.Fatal(err) }
 if len(boxes) != 1 || len(boxes[0].Children) != 1 || len(boxes[0].Children[0].Children) != 1 {
  t.Fatalf("unexpected layout structure: %+v", boxes)
 }
 box := boxes[0].Children[0].Children[0]
 if box.Content.Width != 5 {
  t.Errorf("border-box content width = %v, want 5 (20 - 2 - 6 - 3 - 4)", box.Content.Width)
 }
 if box.Content.X != 5 {
  t.Errorf("content x = %v, want 5 (left border + padding)", box.Content.X)
 }
 if box.BorderLeft != 3 || box.BorderRight != 4 || box.PaddingLeft != 2 || box.PaddingRight != 6 {
  t.Errorf("unexpected horizontal edges: border=(%v,%v) padding=(%v,%v)", box.BorderLeft, box.BorderRight, box.PaddingLeft, box.PaddingRight)
 }
}


// Stage 1184: border-box min-width is converted to the content-box constraint.
func TestLayoutBorderBoxMinWidthIncludesHorizontalEdges(t *testing.T) {
 source := `<html><head><style>
  body { margin: 0; }
  .box { box-sizing: border-box; border-style: solid; width: 10px; min-width: 20px; padding-left: 2px; padding-right: 6px; border-left-width: 3px; border-right-width: 4px; }
 </style></head><body><div class="box"></div></body></html>`
 doc, err := parseDocument(strings.NewReader(source))
 if err != nil { t.Fatal(err) }
 boxes, err := doc.Layout(800, 600)
 if err != nil { t.Fatal(err) }
 if len(boxes) != 1 || len(boxes[0].Children) != 1 || len(boxes[0].Children[0].Children) != 1 {
  t.Fatalf("unexpected layout structure: %+v", boxes)
 }
 box := boxes[0].Children[0].Children[0]
 if box.Content.Width != 5 {
  t.Errorf("border-box min-width content = %v, want 5 (20 - 2 - 6 - 3 - 4)", box.Content.Width)
 }
 if box.Content.X != 5 {
  t.Errorf("content x = %v, want 5", box.Content.X)
 }
}


// Stage 1185: border-box max-width is converted to the content-box constraint.
func TestLayoutBorderBoxMaxWidthIncludesHorizontalEdges(t *testing.T) {
 source := `<html><head><style>
  body { margin: 0; }
  .box { box-sizing: border-box; border-style: solid; width: 30px; max-width: 20px; padding-left: 2px; padding-right: 6px; border-left-width: 3px; border-right-width: 4px; }
 </style></head><body><div class="box"></div></body></html>`
 doc, err := parseDocument(strings.NewReader(source))
 if err != nil { t.Fatal(err) }
 boxes, err := doc.Layout(800, 600)
 if err != nil { t.Fatal(err) }
 if len(boxes) != 1 || len(boxes[0].Children) != 1 || len(boxes[0].Children[0].Children) != 1 {
  t.Fatalf("unexpected layout structure: %+v", boxes)
 }
 box := boxes[0].Children[0].Children[0]
 if box.Content.Width != 5 {
  t.Errorf("border-box max-width content = %v, want 5 (20 - 2 - 6 - 3 - 4)", box.Content.Width)
 }
 if box.Content.X != 5 {
  t.Errorf("content x = %v, want 5", box.Content.X)
 }
}


// Stage 1186: border-box width constraints clamp negative content width after edges.
func TestLayoutBorderBoxWidthClampsBelowHorizontalEdges(t *testing.T) {
 for _, tc := range []struct {
  name, constraints string
 }{
  {"fixed width", "width: 10px;"},
  {"max width", "width: 20px; max-width: 10px;"},
  {"min width", "width: 10px; min-width: 12px;"},
 } {
  t.Run(tc.name, func(t *testing.T) {
   source := fmt.Sprintf(`<html><head><style>
    body { margin: 0; }
    .box { box-sizing: border-box; border-style: solid;
     border-left-width: 2px; border-right-width: 3px;
     padding-left: 6px; padding-right: 6px; %s }
   </style></head><body><div class="box"></div></body></html>`, tc.constraints)
   doc, err := parseDocument(strings.NewReader(source))
   if err != nil { t.Fatal(err) }
   boxes, err := doc.Layout(800, 600)
   if err != nil { t.Fatal(err) }
   if len(boxes) != 1 || len(boxes[0].Children) != 1 || len(boxes[0].Children[0].Children) != 1 {
    t.Fatalf("unexpected layout structure: %+v", boxes)
   }
   box := boxes[0].Children[0].Children[0]
   if box.Content.Width != 0 {
    t.Errorf("border-box content width = %v, want 0 when horizontal edges exceed constraint", box.Content.Width)
   }
   if box.Content.X != 8 {
    t.Errorf("content x = %v, want 8 (left border + padding)", box.Content.X)
   }
   if box.BorderLeft != 2 || box.BorderRight != 3 || box.PaddingLeft != 6 || box.PaddingRight != 6 {
    t.Errorf("horizontal edges changed while clamping content: border=(%v,%v) padding=(%v,%v)",
     box.BorderLeft, box.BorderRight, box.PaddingLeft, box.PaddingRight)
   }
  })
 }
}


// Stage 1188: border-box height constraints clamp negative content height after vertical edges.
func TestLayoutBorderBoxHeightClampsBelowVerticalEdges(t *testing.T) {
	for _, tc := range []struct {
		name, constraints string
	}{
		{"fixed height", "height: 10px;"},
		{"max height", "height: 20px; max-height: 10px;"},
		{"min height", "height: 10px; min-height: 12px;"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			source := fmt.Sprintf(`<html><head><style>
				body { margin: 0; }
				.box { box-sizing: border-box; border-style: solid; overflow: hidden;
					border-top-width: 2px; border-bottom-width: 3px;
					padding-top: 6px; padding-bottom: 4px; %s }
			</style></head><body><div class="box"></div></body></html>`, tc.constraints)
			doc, err := parseDocument(strings.NewReader(source))
			if err != nil {
				t.Fatal(err)
			}
			boxes, err := doc.Layout(800, 600)
			if err != nil {
				t.Fatal(err)
			}
			if len(boxes) != 1 || len(boxes[0].Children) != 1 || len(boxes[0].Children[0].Children) != 1 {
				t.Fatalf("unexpected layout structure: %+v", boxes)
			}
			box := boxes[0].Children[0].Children[0]
			if box.Content.Height != 0 {
				t.Errorf("border-box content height = %v, want 0 when vertical edges exceed constraint", box.Content.Height)
			}
			if box.Content.Y != 8 {
				t.Errorf("content y = %v, want 8 (top border + padding)", box.Content.Y)
			}
			if box.BorderTop != 2 || box.BorderBottom != 3 || box.PaddingTop != 6 || box.PaddingBottom != 4 {
				t.Errorf("vertical edges changed while clamping content: border=(%v,%v) padding=(%v,%v)",
					box.BorderTop, box.BorderBottom, box.PaddingTop, box.PaddingBottom)
			}
		})
	}
}


// Stage 1189: percentage border-box width constraints include horizontal edges.
func TestLayoutBorderBoxPercentageWidthIncludesHorizontalEdges(t *testing.T) {
	for _, tc := range []struct {
		name, constraints string
		want              float64
	}{
		{"percentage width", "width: 50%;", 80},
		{"percentage min-width", "width: 10px; min-width: 60%;", 100},
		{"percentage max-width", "width: 180px; max-width: 40%;", 60},
	} {
		t.Run(tc.name, func(t *testing.T) {
			source := fmt.Sprintf(`<html><head><style>
				html, body { margin: 0; }
				.box { box-sizing: border-box; border-style: solid;
					border-left-width: 3px; border-right-width: 4px;
					padding-left: 5px; padding-right: 8px; %s }
			</style></head><body><div class="box"></div></body></html>`, tc.constraints)
			doc, err := parseDocument(strings.NewReader(source))
			if err != nil {
				t.Fatal(err)
			}
			boxes, err := doc.Layout(200, 600)
			if err != nil {
				t.Fatal(err)
			}
			if len(boxes) != 1 || len(boxes[0].Children) != 1 || len(boxes[0].Children[0].Children) != 1 {
				t.Fatalf("unexpected layout structure: %+v", boxes)
			}
			box := boxes[0].Children[0].Children[0]
			if box.Content.Width != tc.want {
				t.Errorf("border-box content width = %v, want %v after subtracting 20px horizontal edges", box.Content.Width, tc.want)
			}
			if box.Content.X != 8 {
				t.Errorf("content x = %v, want 8 (left border + padding)", box.Content.X)
			}
			if box.BorderLeft != 3 || box.BorderRight != 4 || box.PaddingLeft != 5 || box.PaddingRight != 8 {
				t.Errorf("horizontal edges changed: border=(%v,%v) padding=(%v,%v)",
					box.BorderLeft, box.BorderRight, box.PaddingLeft, box.PaddingRight)
			}
		})
	}
}


// Stage 1190: percentage border-box height constraints subtract vertical edges.
func TestLayoutPercentageBorderBoxHeightIncludesVerticalEdges(t *testing.T) {
	source := `<html><head><style>
		html, body { margin: 0; }
		.parent { height: 400px; }
		.box { box-sizing: border-box; border-style: solid;
			border-top-width: 3px; border-bottom-width: 4px;
			padding-top: 5px; padding-bottom: 8px; }
		.percent-height { height: 50%; }
		.percent-min { min-height: 60%; }
		.percent-max { height: 300px; max-height: 50%; }
	</style></head><body><div class="parent">
		<div class="box percent-height"></div>
		<div class="box percent-min"><div style="height: 1px; overflow: hidden"></div></div>
		<div class="box percent-max"><div style="height: 300px; overflow: hidden"></div></div>
	</div></body></html>`
	doc, err := parseDocument(strings.NewReader(source))
	if err != nil {
		t.Fatal(err)
	}
	boxes, err := doc.Layout(800, 600)
	if err != nil {
		t.Fatal(err)
	}
	if len(boxes) != 1 || len(boxes[0].Children) != 1 || len(boxes[0].Children[0].Children) != 1 {
		t.Fatalf("unexpected layout structure: %+v", boxes)
	}
	children := boxes[0].Children[0].Children[0].Children
	if len(children) != 3 {
		t.Fatalf("got %d constrained children, want 3", len(children))
	}
	// The vertical border and padding edges total 20px.
	parent := boxes[0].Children[0].Children[0]
	wantY := parent.Content.Y + 8
	for i, tc := range []struct {
		contentHeight, borderBoxHeight float64
	}{{180, 200}, {220, 240}, {180, 200}} {
		child := children[i]
		if got := child.Content.Height; got != tc.contentHeight {
			t.Errorf("case %d content height = %v, want %v after subtracting 20px vertical edges", i, got, tc.contentHeight)
		}
		if child.Content.Y != wantY {
			t.Errorf("case %d content y = %v, want %v after preceding border-box flow", i, child.Content.Y, wantY)
		}
		if child.BorderTop != 3 || child.BorderBottom != 4 ||
			child.PaddingTop != 5 || child.PaddingBottom != 8 {
			t.Errorf("case %d vertical edges changed: border=(%v,%v) padding=(%v,%v)",
				i, child.BorderTop, child.BorderBottom,
				child.PaddingTop, child.PaddingBottom)
		}
		wantY += tc.borderBoxHeight // Content.Y already includes each box's own top border and padding
	}
}


// Stage 1191: min-size constraints override conflicting max-size constraints.
func TestLayoutMinConstraintsOverrideMaxConstraints(t *testing.T) {
	source := `<html><head><style>
		html, body { margin: 0; }
		.parent { width: 200px; height: 400px; }
		.box { box-sizing: border-box; border-style: solid;
			border-left-width: 3px; border-right-width: 4px;
			padding-left: 5px; padding-right: 8px;
			border-top-width: 2px; border-bottom-width: 3px;
			padding-top: 6px; padding-bottom: 4px; }
		.width-conflict { width: 150px; max-width: 40%; min-width: 60%; }
		.height-conflict { height: 300px; max-height: 30%; min-height: 50%; }
	</style></head><body><div class="parent">
		<div class="box width-conflict"></div>
		<div class="box height-conflict"></div>
	</div></body></html>`
	doc, err := parseDocument(strings.NewReader(source))
	if err != nil {
		t.Fatal(err)
	}
	boxes, err := doc.Layout(800, 600)
	if err != nil {
		t.Fatal(err)
	}
	if len(boxes) != 1 || len(boxes[0].Children) != 1 || len(boxes[0].Children[0].Children) != 1 {
		t.Fatalf("unexpected layout structure: %+v", boxes)
	}
	children := boxes[0].Children[0].Children[0].Children
	if len(children) != 2 {
		t.Fatalf("got %d constrained children, want 2", len(children))
	}
	// Width: max 40% (80px) is applied first, then min 60% (120px);
	// subtracting 20px horizontal edges leaves 100px of content.
	if got := children[0].Content.Width; got != 100 {
		t.Errorf("conflicting width constraints produced content width %v, want 100", got)
	}
	// Height: max 30% (120px) is applied first, then min 50% (200px);
	// subtracting 15px vertical edges leaves 185px of content.
	if got := children[1].Content.Height; got != 185 {
		t.Errorf("conflicting height constraints produced content height %v, want 185", got)
	}
	if children[0].Content.X != 8 || children[1].Content.X != 8 {
		t.Errorf("content x positions = %v, %v; want 8px left border and padding", children[0].Content.X, children[1].Content.X)
	}
	// The second in-flow sibling starts after the first sibling's complete
	// border box, then its own top margin, border, and padding.
	first, second := children[0], children[1]
	wantSecondY := first.Content.Y + first.Content.Height +
		first.PaddingBottom + first.BorderBottom + first.MarginBottom +
		second.MarginTop + second.BorderTop + second.PaddingTop
	if second.Content.Y != wantSecondY {
		t.Errorf("height-conflict content y = %v, want %v after preceding border-box flow", second.Content.Y, wantSecondY)
	}
}

// Stage 1192: min-height overrides max-height for auto-height border/content boxes.
func TestLayoutAutoHeightMinConstraintsOverrideMaxConstraints(t *testing.T) {
	source := `<html><head><style>
		html, body { margin: 0; }
		.parent { height: 400px; }
		.box { border-style: solid;
			border-top-width: 2px; border-bottom-width: 3px;
			padding-top: 6px; padding-bottom: 4px; }
		.border-box-conflict { box-sizing: border-box; min-height: 50px; max-height: 20px; }
		.content-box-conflict { box-sizing: content-box; min-height: 50px; max-height: 20px; }
		.content { height: 80px; overflow: hidden; }
		.sibling { height: 10px; }
	</style></head><body><div class="parent">
		<div class="box border-box-conflict"><div class="content"></div></div>
		<div class="box content-box-conflict"><div class="content"></div></div>
		<div class="box sibling"></div>
	</div></body></html>`
	doc, err := parseDocument(strings.NewReader(source))
	if err != nil {
		t.Fatal(err)
	}
	boxes, err := doc.Layout(800, 600)
	if err != nil {
		t.Fatal(err)
	}
	if len(boxes) != 1 || len(boxes[0].Children) != 1 || len(boxes[0].Children[0].Children) != 1 {
		t.Fatalf("unexpected layout structure: %+v", boxes)
	}
	children := boxes[0].Children[0].Children[0].Children
	if len(children) != 3 {
		t.Fatalf("got %d constrained siblings, want 3", len(children))
	}
	// The first min-height is a 50px border-box size: subtract 15px of
	// vertical edges to get 35px content. The second is content-box sizing.
	for i, want := range []float64{35, 50} {
		if got := children[i].Content.Height; got != want {
			t.Errorf("case %d auto-height content = %v, want %v after min-height overrides max-height", i, got, want)
		}
	}
	// The border-box case must occupy exactly the 50px min-height despite
	// its 20px max-height; content-box sizing adds its 15px vertical edges.
	for i, want := range []float64{50, 65} {
		child := children[i]
		got := child.Content.Height + child.PaddingTop + child.PaddingBottom + child.BorderTop + child.BorderBottom
		if got != want {
			t.Errorf("case %d auto-height outer border-box height = %v, want %v", i, got, want)
		}
	}
	// Each following sibling starts after the previous complete border box.
	for i := 1; i < len(children); i++ {
		previous, current := children[i-1], children[i]
		wantY := previous.Content.Y + previous.Content.Height +
			previous.PaddingBottom + previous.BorderBottom + previous.MarginBottom +
			current.MarginTop + current.BorderTop + current.PaddingTop
		if current.Content.Y != wantY {
			t.Errorf("sibling %d content y = %v, want %v after preceding constrained border box", i, current.Content.Y, wantY)
		}
	}
}

// Stage 1193: percentage min/max heights override one another for auto-height children.
func TestLayoutAutoHeightPercentageMinConstraintsOverrideMaxConstraints(t *testing.T) {
	source := `<html><head><style>
		html, body { margin: 0; }
		.parent { height: 400px; }
		.box { border-style: solid;
			border-top-width: 2px; border-bottom-width: 3px;
			padding-top: 6px; padding-bottom: 4px; }
		.border-box-conflict { box-sizing: border-box; min-height: 50%; max-height: 20%; }
		.content-box-conflict { box-sizing: content-box; min-height: 50%; max-height: 20%; }
		.content { height: 300px; overflow: hidden; }
		.sibling { height: 10px; }
	</style></head><body><div class="parent">
		<div class="box border-box-conflict"><div class="content"></div></div>
		<div class="box content-box-conflict"><div class="content"></div></div>
		<div class="box sibling"></div>
	</div></body></html>`
	doc, err := parseDocument(strings.NewReader(source))
	if err != nil {
		t.Fatal(err)
	}
	boxes, err := doc.Layout(800, 600)
	if err != nil {
		t.Fatal(err)
	}
	if len(boxes) != 1 || len(boxes[0].Children) != 1 || len(boxes[0].Children[0].Children) != 1 {
		t.Fatalf("unexpected layout structure: %+v", boxes)
	}
	children := boxes[0].Children[0].Children[0].Children
	if len(children) != 3 {
		t.Fatalf("got %d percentage-constrained siblings, want 3", len(children))
	}
	// The containing block is 400px high: 50% min-height is 200px,
	// while 20% max-height is 80px. Border-box sizing subtracts 15px.
	for i, want := range []float64{185, 200} {
		if got := children[i].Content.Height; got != want {
			t.Errorf("case %d auto-height percentage content = %v, want %v after min-height overrides max-height", i, got, want)
		}
	}
	// The border-box percentage minimum resolves to 200px overall; the
	// content-box case keeps its 15px of vertical edges outside the 200px.
	for i, want := range []float64{200, 215} {
		child := children[i]
		got := child.Content.Height + child.PaddingTop + child.PaddingBottom + child.BorderTop + child.BorderBottom
		if got != want {
			t.Errorf("case %d percentage outer border-box height = %v, want %v", i, got, want)
		}
	}
	for i := 1; i < len(children); i++ {
		previous, current := children[i-1], children[i]
		wantY := previous.Content.Y + previous.Content.Height +
			previous.PaddingBottom + previous.BorderBottom + previous.MarginBottom +
			current.MarginTop + current.BorderTop + current.PaddingTop
		if current.Content.Y != wantY {
			t.Errorf("sibling %d content y = %v, want %v after preceding percentage-constrained border box", i, current.Content.Y, wantY)
		}
	}
}

// Stage 1194: percentage child height constraints use the parent's content-box height.
func TestLayoutPercentageMinMaxHeightUsesBorderBoxParentContentHeight(t *testing.T) {
	source := `<html><head><style>
		html, body { margin: 0; }
		.parent { box-sizing: border-box; height: 400px; border-style: solid;
			border-top-width: 5px; border-bottom-width: 5px;
			padding-top: 7px; padding-bottom: 3px; }
		.child { box-sizing: border-box; border-style: solid;
			border-top-width: 2px; border-bottom-width: 3px;
			padding-top: 6px; padding-bottom: 4px;
			min-height: 50%; max-height: 20%; }
		.content { height: 300px; overflow: hidden; }
	</style></head><body><div class="parent">
		<div class="child"><div class="content"></div></div>
	</div></body></html>`
	doc, err := parseDocument(strings.NewReader(source))
	if err != nil {
		t.Fatal(err)
	}
	boxes, err := doc.Layout(800, 600)
	if err != nil {
		t.Fatal(err)
	}
	if len(boxes) != 1 || len(boxes[0].Children) != 1 || len(boxes[0].Children[0].Children) != 1 {
		t.Fatalf("unexpected layout structure: %+v", boxes)
	}
	parent := boxes[0].Children[0].Children[0]
	if got := parent.Content.Height; got != 380 {
		t.Fatalf("border-box parent content height = %v, want 380 after subtracting 20px vertical edges", got)
	}
	if len(parent.Children) != 1 {
		t.Fatalf("got %d parent children, want 1", len(parent.Children))
	}
	child := parent.Children[0]
	// Resolve 50% and 20% against the parent's 380px content box:
	// min = 190px, max = 76px; then subtract 15px child edges.
	if got := child.Content.Height; got != 175 {
		t.Errorf("child content height = %v, want 175 after percentage min-height overrides max-height", got)
	}
	if child.Content.Y != parent.Content.Y+child.MarginTop+child.BorderTop+child.PaddingTop {
		t.Errorf("child content y = %v, want %v from parent content origin and child top edges",
			child.Content.Y, parent.Content.Y+child.MarginTop+child.BorderTop+child.PaddingTop)
	}
}

// Stage 1217: min-height does not prevent first-child top-margin collapse.
func TestLayoutMinHeightAllowsFirstChildTopMarginCollapse(t *testing.T) {
	tests := []struct {
		name string
		minHeight string
		childMarginTop string
		wantParentHeight float64
		wantNextY float64
	}{
		{name: "positive min-height with positive child margin", minHeight: "100px", childMarginTop: "20px", wantParentHeight: 100},
		{name: "positive min-height with negative child margin", minHeight: "100px", childMarginTop: "-20px", wantParentHeight: 100},
		{name: "zero min-height with positive child margin", minHeight: "0", childMarginTop: "20px", wantParentHeight: 10},
		{name: "zero min-height with negative child margin", minHeight: "0", childMarginTop: "-20px", wantParentHeight: 10},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			source := `<html><head><style>
				html, body { margin: 0; }
				.parent { min-height: ` + tc.minHeight + `; }
				.child { height: 10px; margin-top: ` + tc.childMarginTop + `; }
			</style></head><body><div class="parent"><div class="child"></div></div></body></html>`
			doc, err := parseDocument(strings.NewReader(source))
			if err != nil { t.Fatal(err) }
			boxes, err := doc.Layout(800, 600)
			if err != nil { t.Fatal(err) }
			if len(boxes) != 1 || len(boxes[0].Children) != 1 || len(boxes[0].Children[0].Children) != 1 {
				t.Fatalf("unexpected layout structure: %+v", boxes)
			}
			parent := boxes[0].Children[0].Children[0]
			if got := parent.Content.Height; got != tc.wantParentHeight {
				t.Errorf("parent content height = %v, want %v", got, tc.wantParentHeight)
			}
			if len(parent.Children) != 1 { t.Fatalf("got %d parent children, want 1", len(parent.Children)) }
			child := parent.Children[0]
			wantY := parent.Content.Y + child.BorderTop + child.PaddingTop
			if child.Content.Y != wantY {
				t.Errorf("child content y = %v, want %v; min-height must not prevent first-child top-margin collapse", child.Content.Y, wantY)
			}
		})
	}
}
// Stage 1212: a specified max-height does not prevent first-child
// parent/child margin collapse, whether or not it clamps content.
func TestLayoutMaxHeightAllowsFirstChildTopMarginCollapse(t *testing.T) {
	tests := []struct {
		name string
		maxHeight string
		wantOffset float64
	}{
		{name: "max-height clamps content", maxHeight: "5px", wantOffset: 0},
		{name: "max-height does not clamp content", maxHeight: "100px", wantOffset: 0},
		{name: "none permits collapse", maxHeight: "none", wantOffset: 0},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			source := `<html><head><style>
				html, body { margin: 0; }
				.parent { max-height: ` + tc.maxHeight + `; }
				.child { height: 10px; margin-top: 20px; }
			</style></head><body><div class="parent"><div class="child"></div></div></body></html>`
			doc, err := parseDocument(strings.NewReader(source))
			if err != nil { t.Fatal(err) }
			boxes, err := doc.Layout(800, 600)
			if err != nil { t.Fatal(err) }
			if len(boxes) != 1 || len(boxes[0].Children) != 1 || len(boxes[0].Children[0].Children) != 1 {
				t.Fatalf("unexpected layout structure: %+v", boxes)
			}
			parent := boxes[0].Children[0].Children[0]
			child := parent.Children[0]
			if got := child.Content.Y - parent.Content.Y; got != tc.wantOffset {
				t.Errorf("child-to-parent content offset = %v, want %v for max-height %q",
					got, tc.wantOffset, tc.maxHeight)
			}
		})
	}
}

// A specified height does not prevent the first in-flow child's top margin
// from collapsing with its parent when no border or padding separates them.
func TestLayoutSpecifiedHeightAllowsFirstChildTopMarginCollapse(t *testing.T) {
	source := `<html><head><style>
		html, body { margin: 0; }
		.parent { height: 100px; }
		.child { height: 10px; margin-top: 20px; }
	</style></head><body><div class="parent"><div class="child"></div></div></body></html>`
	doc, err := parseDocument(strings.NewReader(source))
	if err != nil { t.Fatal(err) }
	boxes, err := doc.Layout(800, 600)
	if err != nil { t.Fatal(err) }
	if len(boxes) != 1 || len(boxes[0].Children) != 1 || len(boxes[0].Children[0].Children) != 1 {
		t.Fatalf("unexpected layout structure: %+v", boxes)
	}
	parent := boxes[0].Children[0].Children[0]
	if len(parent.Children) != 1 { t.Fatalf("parent children = %d, want 1", len(parent.Children)) }
	child := parent.Children[0]
	if got := child.Content.Y - parent.Content.Y; got != 0 {
		t.Errorf("child top offset = %v, want 0; specified height does not block top-margin collapse", got)
	}
	if parent.Content.Height != 100 {
		t.Errorf("parent content height = %v, want 100", parent.Content.Height)
	}
}

// A definite percentage min-height affects bottom-edge collapse, but does not
// prevent the first in-flow child's top margin from collapsing with the parent.
func TestLayoutDefinitePercentageMinHeightAllowsTopButBlocksBottomMarginCollapse(t *testing.T) {
	tests := []struct {
		name string
		childStyle string
		wantOffset float64
		wantHeight float64
		wantParentMarginBottom float64
		wantNextY float64
	}{
		{name: "top edge collapses outward while min-height blocks bottom edge", childStyle: "height: 10px; margin-top: 20px;", wantOffset: 0, wantHeight: 100, wantParentMarginBottom: 7, wantNextY: 127},
		{name: "bottom edge", childStyle: "height: 10px; margin-bottom: 20px;", wantOffset: 0, wantHeight: 100, wantParentMarginBottom: 7, wantNextY: 107},
		{name: "bottom edge with negative margin", childStyle: "height: 10px; margin-bottom: -15px;", wantOffset: 0, wantHeight: 100, wantParentMarginBottom: 7, wantNextY: 107},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			source := `<html><head><style>
				html { height: 200px; margin: 0; }
				body { height: 200px; margin: 0; }
				.parent { min-height: 50%; margin-bottom: 7px; }
				.child { ` + tc.childStyle + ` }
				.next { height: 5px; margin-top: 5px; }
			</style></head><body><div class="parent"><div class="child"></div></div><div class="next"></div></body></html>`
			doc, err := parseDocument(strings.NewReader(source))
			if err != nil { t.Fatal(err) }
			boxes, err := doc.Layout(800, 600)
			if err != nil { t.Fatal(err) }

			var parent *LayoutBox
			var findParent func([]*LayoutBox)
			findParent = func(items []*LayoutBox) {
				for _, item := range items {
					if item.TagName == "div" && len(item.Children) == 1 &&
						item.Children[0].TagName == "div" && item.Children[0].Content.Height == 10 {
						parent = item
						return
					}
					findParent(item.Children)
					if parent != nil { return }
				}
			}
			findParent(boxes)
			if parent == nil {
				t.Fatalf("could not find percentage-min-height parent and its 10px child: %+v", boxes)
			}
			child := parent.Children[0]
			if got := child.Content.Y - parent.Content.Y; got != tc.wantOffset {
				t.Errorf("child-to-parent content offset = %v, want %v", got, tc.wantOffset)
			}
			if got := parent.Content.Height; got != tc.wantHeight {
				t.Errorf("parent content height = %v, want %v", got, tc.wantHeight)
			}
			if got := parent.MarginBottom; got != tc.wantParentMarginBottom {
				t.Errorf("parent bottom margin = %v, want %v; definite percentage min-height must keep the child's margin inside", got, tc.wantParentMarginBottom)
			}
			body := boxes[0].Children[0]
			if len(body.Children) != 2 {
				t.Fatalf("body children = %d, want parent and following sibling", len(body.Children))
			}
			if got := body.Children[1].Content.Y; got != tc.wantNextY {
				t.Errorf("following sibling Y = %v, want %v; child margin must not escape the definite-min-height parent", got, tc.wantNextY)
			}
		})
	}
}
// An unresolved percentage min-height must also permit bottom-edge collapse.
// A resolved zero-percent min-height is zero and must not create a collapse barrier.
func TestLayoutZeroMinHeightAllowsMarginCollapse(t *testing.T) {
	tests := []struct {
		name string
		minHeight string
		childStyle string
		wantOffset float64
		wantParentHeight float64
		wantParentMarginBottom float64
	}{
		{name: "unitless zero top edge", minHeight: "0", childStyle: "height: 10px; margin-top: 20px;", wantOffset: 0, wantParentHeight: 10},
		{name: "unitless zero bottom edge", minHeight: "0", childStyle: "height: 10px; margin-bottom: 20px;", wantOffset: 0, wantParentHeight: 10, wantParentMarginBottom: 20},
		{name: "zero px top edge", minHeight: "0px", childStyle: "height: 10px; margin-top: 20px;", wantOffset: 0, wantParentHeight: 10},
		{name: "zero px bottom edge", minHeight: "0px", childStyle: "height: 10px; margin-bottom: 20px;", wantOffset: 0, wantParentHeight: 10, wantParentMarginBottom: 20},
		{name: "zero percent top edge", minHeight: "0%", childStyle: "height: 10px; margin-top: 20px;", wantOffset: 0, wantParentHeight: 10},
		{name: "zero percent bottom edge", minHeight: "0%", childStyle: "height: 10px; margin-bottom: 20px;", wantOffset: 0, wantParentHeight: 10, wantParentMarginBottom: 20},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			source := `<html><head><style>
				html { height: 200px; margin: 0; }
				body { height: 200px; margin: 0; }
				.parent { min-height: ` + tc.minHeight + `; }
				.child { ` + tc.childStyle + ` }
			</style></head><body><div class="parent"><div class="child"></div></div></body></html>`
			doc, err := parseDocument(strings.NewReader(source))
			if err != nil { t.Fatal(err) }
			boxes, err := doc.Layout(800, 600)
			if err != nil { t.Fatal(err) }

			var parent *LayoutBox
			var findParent func([]*LayoutBox)
			findParent = func(items []*LayoutBox) {
				for _, item := range items {
					if item.TagName == "div" && len(item.Children) == 1 &&
						item.Children[0].TagName == "div" && item.Children[0].Content.Height == 10 {
						parent = item
						return
					}
					findParent(item.Children)
					if parent != nil { return }
				}
			}
			findParent(boxes)
			if parent == nil {
				t.Fatalf("could not find zero-percentage-min-height parent and its 10px child: %+v", boxes)
			}
			child := parent.Children[0]
			if got := child.Content.Y - parent.Content.Y; got != tc.wantOffset {
				t.Errorf("child-to-parent content offset = %v, want %v", got, tc.wantOffset)
			}
			if got := parent.Content.Height; got != tc.wantParentHeight {
				t.Errorf("parent content height = %v, want %v after zero-percent min-height margin collapse", got, tc.wantParentHeight)
			}
			if got := parent.MarginBottom; got != tc.wantParentMarginBottom {
				t.Errorf("parent bottom margin = %v, want %v", got, tc.wantParentMarginBottom)
			}
		})
	}
}

func TestLayoutIndefinitePercentageMinHeightAllowsBottomMarginCollapse(t *testing.T) {
	tests := []struct {
		name string
		childMarginBottom string
		wantParentMarginBottom float64
		wantNextY float64
	}{
		{name: "positive child margin", childMarginBottom: "20px", wantParentMarginBottom: 20, wantNextY: 30},
		{name: "negative child margin", childMarginBottom: "-15px", wantParentMarginBottom: -8, wantNextY: 7},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			source := `<html><head><style>
				html, body { margin: 0; }
				.parent { min-height: 50%; margin-bottom: 7px; }
				.child { height: 10px; margin-bottom: ` + tc.childMarginBottom + `; }
				.next { height: 5px; margin-top: 5px; }
			</style></head><body><div class="parent"><div class="child"></div></div><div class="next"></div></body></html>`
			doc, err := parseDocument(strings.NewReader(source))
			if err != nil { t.Fatal(err) }
			boxes, err := doc.Layout(800, 600)
			if err != nil { t.Fatal(err) }

			body := boxes[0].Children[0]
			if len(body.Children) != 2 {
				t.Fatalf("body children = %d, want parent and following sibling", len(body.Children))
			}
			parent, next := body.Children[0], body.Children[1]
			if got := parent.Content.Height; got != 10 {
				t.Errorf("parent content height = %v, want 10 after bottom-margin collapse", got)
			}
			if got := parent.MarginBottom; got != tc.wantParentMarginBottom {
				t.Errorf("parent bottom margin = %v, want collapsed value %v", got, tc.wantParentMarginBottom)
			}
			if got := next.Content.Y; got != tc.wantNextY {
				t.Errorf("following sibling Y = %v, want %v after collapsed margin strut", got, tc.wantNextY)
			}
		})
	}
}
func TestLayoutIndefinitePercentageMinHeightAllowsTopMarginCollapse(t *testing.T) {
	source := `<html><head><style>
		html, body { margin: 0; }
		.parent { min-height: 50%; }
		.child { height: 10px; margin-top: 20px; }
	</style></head><body><div class="parent"><div class="child"></div></div></body></html>`
	doc, err := parseDocument(strings.NewReader(source))
	if err != nil {
		t.Fatal(err)
	}
	boxes, err := doc.Layout(800, 600)
	if err != nil {
		t.Fatal(err)
	}
	var parent *LayoutBox
	var findParent func([]*LayoutBox)
	findParent = func(items []*LayoutBox) {
		for _, item := range items {
			if item.TagName == "div" && len(item.Children) == 1 &&
				item.Children[0].TagName == "div" && item.Children[0].Content.Height == 10 {
				parent = item
				return
			}
			findParent(item.Children)
			if parent != nil {
				return
			}
		}
	}
	findParent(boxes)
	if parent == nil {
		t.Fatalf("could not find percentage-min-height parent with its 10px child: %+v", boxes)
	}
	child := parent.Children[0]
	if child.Content.Y != parent.Content.Y {
		t.Errorf("child content y = %v, want %v when unresolved percentage min-height permits top-margin collapse",
			child.Content.Y, parent.Content.Y)
	}
}

// Stage 1207/1214: fixed height blocks bottom collapse; min-height only does
// so when the parent's top edge also collapses, while max-height never blocks it.
func TestLayoutConstrainedHeightBlocksLastChildMarginCollapse(t *testing.T) {
	tests := []struct {
		name string
		parentStyle string
		childStyle string
		wantParentHeight float64
		wantParentMarginBottom float64
		wantNextY float64
	}{
		{
			name: "min-height with negative child margin",
			parentStyle: "min-height: 50px;",
			childStyle: "height: 10px; margin-bottom: -15px;",
			wantParentHeight: 50,
			wantParentMarginBottom: 20,
			wantNextY: 70,
		},
		{
			name: "clamping max-height still allows positive child margin collapse",
			parentStyle: "max-height: 50px;",
			childStyle: "height: 80px; margin-bottom: 30px;",
			wantParentHeight: 50,
			wantParentMarginBottom: 30,
			wantNextY: 80,
		},
		{
			name: "clamping max-height still allows negative child margin collapse",
			parentStyle: "max-height: 50px;",
			childStyle: "height: 80px; margin-bottom: -15px;",
			wantParentHeight: 50,
			wantParentMarginBottom: 5,
			wantNextY: 55,
		},
		{
			name: "positive min-height with top border allows bottom margin collapse",
			parentStyle: "min-height: 50px; border-top-width: 1px;",
			childStyle: "height: 10px; margin-bottom: 30px;",
			wantParentHeight: 50,
			wantParentMarginBottom: 30,
			wantNextY: 81,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			source := `<html><head><style>
				body { margin: 0; }
				.parent { margin-bottom: 20px; ` + tc.parentStyle + ` }
				.child { ` + tc.childStyle + ` }
				.next { height: 5px; margin-top: 5px; }
			</style></head><body><div class="parent"><div class="child"></div></div><div class="next"></div></body></html>`
			doc, err := parseDocument(strings.NewReader(source))
			if err != nil { t.Fatal(err) }
			boxes, err := doc.Layout(800, 600)
			if err != nil { t.Fatal(err) }
			body := boxes[0].Children[0]
			parent, next := body.Children[0], body.Children[1]
			if got := parent.Content.Height; got != tc.wantParentHeight {
				t.Errorf("parent content height = %v, want %v", got, tc.wantParentHeight)
			}
			if got := parent.MarginBottom; got != tc.wantParentMarginBottom {
				t.Errorf("parent bottom margin = %v, want %v; constrained parent must retain its own margin", got, tc.wantParentMarginBottom)
			}
			if got := next.Content.Y; got != tc.wantNextY {
				t.Errorf("following sibling y = %v, want %v; last-child margin must not escape constrained parent", got, tc.wantNextY)
			}
		})
	}
}


// Stage 1208: percentage heights only block empty-through margin collapse
// when they resolve to a non-zero used height.
func TestLayoutPercentageHeightEmptyBlockMarginCollapseDefiniteness(t *testing.T) {
	tests := []struct {
		name string
		parentStyle string
		emptyHeight string
		wantEmptyHeight float64
		wantFollowingGap float64
	}{
		{
			name: "indefinite percentage height behaves as auto",
			emptyHeight: "50%",
			wantEmptyHeight: 0,
			wantFollowingGap: 40,
		},
		{
			name: "definite zero percentage height remains collapsible",
			parentStyle: "height: 200px;",
			emptyHeight: "0%",
			wantEmptyHeight: 0,
			wantFollowingGap: 40,
		},
		{
			name: "definite nonzero percentage height prevents empty-through collapse",
			parentStyle: "height: 200px;",
			emptyHeight: "10%",
			wantEmptyHeight: 20,
			wantFollowingGap: 80,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			source := `<html><head><style>
				html, body { margin: 0; }
				.parent { ` + tc.parentStyle + ` }
				.before { height: 10px; margin-bottom: 10px; }
				.empty { height: ` + tc.emptyHeight + `; margin-top: 20px; margin-bottom: 30px; }
				.after { height: 10px; margin-top: 40px; }
			</style></head><body><div class="parent">
				<div class="before"></div><div class="empty"></div><div class="after"></div>
			</div></body></html>`
			doc, err := parseDocument(strings.NewReader(source))
			if err != nil { t.Fatal(err) }
			boxes, err := doc.Layout(800, 600)
			if err != nil { t.Fatal(err) }
			// Locate the fixture parent by its three direct block children instead
			// of assuming a fixed html/body wrapper depth in the layout result.
			var children []*LayoutBox
			var findParent func([]*LayoutBox)
			findParent = func(nodes []*LayoutBox) {
				for _, candidate := range nodes {
					if len(candidate.Children) == 3 {
						children = candidate.Children
						return
					}
					findParent(candidate.Children)
					if children != nil { return }
				}
			}
			findParent(boxes)
			if len(children) != 3 {
				t.Fatalf("could not find parent with three block children in layout: %+v", boxes)
			}
			before, empty, after := children[0], children[1], children[2]
			if got := empty.Content.Height; got != tc.wantEmptyHeight {
				t.Errorf("empty candidate height = %v, want %v", got, tc.wantEmptyHeight)
			}
			gotGap := after.Content.Y - (before.Content.Y + before.Content.Height)
			if gotGap != tc.wantFollowingGap {
				t.Errorf("following-flow gap = %v, want %v; empty height declaration %q with parent %q",
					gotGap, tc.wantFollowingGap, tc.emptyHeight, tc.parentStyle)
			}
		})
	}
}

// Stage 1209: unresolved percentage max-height computes as none for
// empty-through margin collapse, while a resolved max-height remains a barrier.
func TestLayoutPercentageMaxHeightEmptyBlockMarginCollapseDefiniteness(t *testing.T) {
	tests := []struct {
		name string
		parentStyle string
		maxHeight string
		wantFollowingGap float64
	}{
		{
			name: "indefinite percentage max-height behaves as none",
			maxHeight: "50%",
			wantFollowingGap: 40,
		},
		{
			name: "definite zero percentage max-height allows empty-through collapse",
			parentStyle: "height: 200px;",
			maxHeight: "0%",
			wantFollowingGap: 40,
		},
		{
			name: "definite nonzero percentage max-height remains a barrier",
			parentStyle: "height: 200px;",
			maxHeight: "10%",
			wantFollowingGap: 60,
		},
		{
			name: "explicit none max-height allows collapse",
			maxHeight: "none",
			wantFollowingGap: 40,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			source := `<html><head><style>
				html, body { margin: 0; }
				.parent { ` + tc.parentStyle + ` }
				.before { height: 10px; margin-bottom: 10px; }
				.empty { max-height: ` + tc.maxHeight + `; margin-top: 20px; margin-bottom: 30px; }
				.after { height: 10px; margin-top: 40px; }
			</style></head><body><div class="parent">
				<div class="before"></div><div class="empty"></div><div class="after"></div>
			</div></body></html>`
			doc, err := parseDocument(strings.NewReader(source))
			if err != nil { t.Fatal(err) }
			boxes, err := doc.Layout(800, 600)
			if err != nil { t.Fatal(err) }

			var children []*LayoutBox
			var findParent func([]*LayoutBox)
			findParent = func(nodes []*LayoutBox) {
				for _, candidate := range nodes {
					if len(candidate.Children) == 3 {
						children = candidate.Children
						return
					}
					findParent(candidate.Children)
					if children != nil { return }
				}
			}
			findParent(boxes)
			if len(children) != 3 {
				t.Fatalf("could not find parent with three block children: %+v", boxes)
			}
			before, empty, after := children[0], children[1], children[2]
			if got := empty.Content.Height; got != 0 {
				t.Errorf("empty candidate height = %v, want 0", got)
			}
			gotGap := after.Content.Y - (before.Content.Y + before.Content.Height)
			if gotGap != tc.wantFollowingGap {
				t.Errorf("following-flow gap = %v, want %v for max-height %q with parent %q",
					gotGap, tc.wantFollowingGap, tc.maxHeight, tc.parentStyle)
			}
		})
	}
}

// Stage 1211: unresolved percentage heights compute as auto for parent/child
// margin adjacency, while resolved percentage heights keep the barrier.
func TestLayoutPercentageHeightParentChildMarginCollapseDefiniteness(t *testing.T) {
	tests := []struct {
		name string
		rootStyle string
		wantTopCollapse bool
		wantBottomCollapse bool
		wantParentHeight float64
		wantParentMarginBottom float64
		wantNextY float64
	}{
		{
			name: "indefinite percentage height behaves as auto",
			wantTopCollapse: true,
			wantBottomCollapse: true,
			wantParentHeight: 10,
			wantParentMarginBottom: 30,
			wantNextY: 55,
		},
		{
			name: "definite percentage height permits top collapse but blocks bottom collapse",
			rootStyle: "html, body { height: 200px; margin: 0; }",
			wantTopCollapse: true,
			wantBottomCollapse: false,
			wantParentHeight: 100,
			wantParentMarginBottom: 20,
			wantNextY: 135,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			source := `<html><head><style>
				` + tc.rootStyle + `
				body { margin: 0; }
				.parent { height: 50%; margin-bottom: 20px; }
				.child { height: 10px; margin-top: 15px; margin-bottom: 30px; }
				.next { height: 5px; margin-top: 5px; }
			</style></head><body><div class="parent"><div class="child"></div></div><div class="next"></div></body></html>`
			doc, err := parseDocument(strings.NewReader(source))
			if err != nil { t.Fatal(err) }
			boxes, err := doc.Layout(800, 600)
			if err != nil { t.Fatal(err) }
			body := boxes[0].Children[0]
			if len(body.Children) != 2 {
				t.Fatalf("body children = %d, want parent and next sibling", len(body.Children))
			}
			parent, next := body.Children[0], body.Children[1]
			if len(parent.Children) != 1 { t.Fatalf("parent children = %d, want 1", len(parent.Children)) }
			child := parent.Children[0]
			if got := child.Content.Y == parent.Content.Y; got != tc.wantTopCollapse {
				t.Errorf("top margin collapsed = %v, want %v (parentY=%v childY=%v)",
					got, tc.wantTopCollapse, parent.Content.Y, child.Content.Y)
			}
			if got := parent.Content.Height; got != tc.wantParentHeight {
				t.Errorf("parent content height = %v, want %v", got, tc.wantParentHeight)
			}
			if got := parent.MarginBottom; got != tc.wantParentMarginBottom {
				t.Errorf("parent bottom margin = %v, want %v", got, tc.wantParentMarginBottom)
			}
			if got := next.Content.Y; got != tc.wantNextY {
				t.Errorf("next sibling Y = %v, want %v", got, tc.wantNextY)
			}
			if got := parent.Content.Height == 10 && parent.MarginBottom == 30; got != tc.wantBottomCollapse {
				t.Errorf("bottom margin collapsed = %v, want %v", got, tc.wantBottomCollapse)
			}
		})
	}
}


// Stage 1220: invalid negative min/max-height declarations are ignored by
// both block sizing and the margin-collapse barrier checks.
func TestLayoutInvalidNegativeMinMaxHeightAllowsMarginCollapse(t *testing.T) {
	t.Run("first-child and last-child margins", func(t *testing.T) {
		source := `<html><head><style>
			html, body { margin: 0; height: 200px; }
			.parent { min-height: -1px; max-height: -1px; }
			.child { height: 10px; margin-top: 20px; margin-bottom: 30px; }
			.next { height: 5px; margin-top: 5px; }
		</style></head><body>
			<div class="parent"><div class="child"></div></div>
			<div class="next"></div>
		</body></html>`
		doc, err := parseDocument(strings.NewReader(source))
		if err != nil { t.Fatal(err) }
		boxes, err := doc.Layout(800, 600)
		if err != nil { t.Fatal(err) }
		body := boxes[0].Children[0]
		if len(body.Children) != 2 { t.Fatalf("body children = %d, want 2", len(body.Children)) }
		parent, next := body.Children[0], body.Children[1]
		if len(parent.Children) != 1 { t.Fatalf("parent children = %d, want 1", len(parent.Children)) }
		child := parent.Children[0]
		if got := child.Content.Y - parent.Content.Y; got != 0 {
			t.Errorf("first-child top offset = %v, want 0 after invalid min/max-height is ignored", got)
		}
		if got := parent.Content.Height; got != 10 {
			t.Errorf("parent content height = %v, want 10", got)
		}
		if got := parent.MarginBottom; got != 30 {
			t.Errorf("parent bottom margin = %v, want collapsed child margin 30", got)
		}
		if got := next.Content.Y - parent.Content.Y; got != 40 {
			t.Errorf("next sibling offset from parent content origin = %v, want 40 after bottom-margin collapse", got)
		}
	})

	t.Run("empty-through block", func(t *testing.T) {
		source := `<html><head><style>
			html, body { margin: 0; }
			.before { height: 10px; margin-bottom: 10px; }
			.empty { min-height: -1px; max-height: -1px; margin-top: 20px; margin-bottom: 30px; }
			.after { height: 10px; margin-top: 40px; }
		</style></head><body>
			<div class="parent">
				<div class="before"></div><div class="empty"></div><div class="after"></div>
			</div>
		</body></html>`
		doc, err := parseDocument(strings.NewReader(source))
		if err != nil { t.Fatal(err) }
		boxes, err := doc.Layout(800, 600)
		if err != nil { t.Fatal(err) }
		body := boxes[0].Children[0]
		if len(body.Children) != 1 || len(body.Children[0].Children) != 3 {
			t.Fatalf("unexpected parent/child structure: %+v", body.Children)
		}
		parent := body.Children[0]
		before, empty, after := parent.Children[0], parent.Children[1], parent.Children[2]
		if empty.Content.Height != 0 { t.Errorf("empty block height = %v, want 0", empty.Content.Height) }
		if got := after.Content.Y - (before.Content.Y + before.Content.Height); got != 40 {
			t.Errorf("gap across empty block = %v, want 40 after invalid min/max-height is ignored", got)
		}
		if got := parent.Content.Height; got != 60 {
			t.Errorf("parent content height = %v, want 60", got)
		}
	})
}


// Stage 1221: CSS height parsers reject non-finite numeric tokens.
func TestLayoutHeightParsersRejectNonFiniteValues(t *testing.T) {
	for _, value := range []string{"NaNpx", "+Infpx", "-Infpx", "NaN%", "+Inf%", "-Inf%"} {
		t.Run(value, func(t *testing.T) {
			if _, ok := layoutLengthValue(value); ok {
				t.Errorf("layoutLengthValue(%q) accepted a non-finite value", value)
			}
			if _, ok := layoutPercentValue(value); ok {
				t.Errorf("layoutPercentValue(%q) accepted a non-finite value", value)
			}
		})
	}
}


// Invalid height declarations are ignored consistently by block sizing,
// parent/child margin-collapse checks, and empty-through subtree detection.
func TestLayoutInvalidHeightAllowsMarginCollapse(t *testing.T) {
	t.Run("first-child top margin", func(t *testing.T) {
		source := `<html><head><style>
			html, body { margin: 0; }
			.parent { height: -1px; }
			.child { height: 10px; margin-top: 20px; }
		</style></head><body><div class="parent"><div class="child"></div></div></body></html>`
		doc, err := parseDocument(strings.NewReader(source))
		if err != nil { t.Fatal(err) }
		boxes, err := doc.Layout(800, 600)
		if err != nil { t.Fatal(err) }
		parent := boxes[0].Children[0].Children[0]
		if len(parent.Children) != 1 { t.Fatalf("parent children = %d, want 1", len(parent.Children)) }
		if got := parent.Children[0].Content.Y - parent.Content.Y; got != 0 {
			t.Errorf("first-child top offset = %v, want 0 because invalid height is ignored", got)
		}
		if got := parent.Content.Height; got != 10 {
			t.Errorf("parent content height = %v, want 10", got)
		}
	})

	t.Run("empty-through block", func(t *testing.T) {
		source := `<html><head><style>
			html, body { margin: 0; }
			.before { height: 10px; margin-bottom: 10px; }
			.empty { height: -1px; margin-top: 20px; margin-bottom: 30px; }
			.after { height: 10px; margin-top: 40px; }
		</style></head><body><div class="parent">
			<div class="before"></div><div class="empty"></div><div class="after"></div>
		</div></body></html>`
		doc, err := parseDocument(strings.NewReader(source))
		if err != nil { t.Fatal(err) }
		boxes, err := doc.Layout(800, 600)
		if err != nil { t.Fatal(err) }
		parent := boxes[0].Children[0].Children[0]
		if len(parent.Children) != 3 { t.Fatalf("parent children = %d, want 3", len(parent.Children)) }
		before, empty, after := parent.Children[0], parent.Children[1], parent.Children[2]
		if empty.Content.Height != 0 { t.Errorf("empty block height = %v, want 0", empty.Content.Height) }
		if got := after.Content.Y - (before.Content.Y + before.Content.Height); got != 40 {
			t.Errorf("gap across invalid-height empty block = %v, want 40", got)
		}
		if got := parent.Content.Height; got != 60 {
			t.Errorf("parent content height = %v, want 60", got)
		}
	})
}


// max-height only caps content; it does not give an otherwise empty block
// a non-zero used height or prevent its adjoining margins from collapsing.
// Stage 1421: a positive min-height remains a margin-collapse barrier
// even when a conflicting zero max-height is overridden by min-height.
func TestLayoutEmptyBlockConflictingMinMaxHeightBlocksMarginCollapse(t *testing.T) {
	source := `<html><head><style>
		html, body { margin: 0; }
		.before { height: 10px; margin-bottom: 10px; }
		.empty { min-height: 10px; max-height: 0; margin-top: 20px; margin-bottom: 30px; }
		.after { height: 10px; margin-top: 40px; }
	</style></head><body><div class="parent">
		<div class="before"></div><div class="empty"></div><div class="after"></div>
	</div></body></html>`
	doc, err := parseDocument(strings.NewReader(source))
	if err != nil { t.Fatal(err) }
	boxes, err := doc.Layout(800, 600)
	if err != nil { t.Fatal(err) }
	parent := boxes[0].Children[0].Children[0]
	if len(parent.Children) != 3 { t.Fatalf("parent children = %d, want 3", len(parent.Children)) }
	before, empty, after := parent.Children[0], parent.Children[1], parent.Children[2]
	if got := empty.Content.Height; got != 10 {
		t.Errorf("conflicting min/max-height content = %v, want 10 because min-height wins", got)
	}
	if got := after.Content.Y - (before.Content.Y + before.Content.Height); got != 70 {
		t.Errorf("gap across min-height-constrained block = %v, want 70 (20px collapsed top margin + 10px content + 40px collapsed bottom margin)", got)
	}
	if got := parent.Content.Height; got != 90 {
		t.Errorf("parent content height = %v, want 90", got)
	}
}

// Stage 1417: a definite percentage min-height still wins over a zero
// max-height and prevents empty-through margin collapse.
func TestLayoutEmptyBlockPercentageMinHeightOverridesZeroMaxHeightMarginCollapse(t *testing.T) {
	source := `<html><head><style>
		html, body { margin: 0; }
		.parent { height: 200px; }
		.before { height: 10px; margin-bottom: 10px; }
		.empty { min-height: 50%; max-height: 0; margin-top: 20px; margin-bottom: 30px; }
		.after { height: 10px; margin-top: 40px; }
	</style></head><body><div class="parent">
		<div class="before"></div><div class="empty"></div><div class="after"></div>
	</div></body></html>`
	doc, err := parseDocument(strings.NewReader(source))
	if err != nil { t.Fatal(err) }
	boxes, err := doc.Layout(800, 600)
	if err != nil { t.Fatal(err) }
	parent := boxes[0].Children[0].Children[0]
	if len(parent.Children) != 3 {
		t.Fatalf("parent children = %d, want 3", len(parent.Children))
	}
	before, empty, after := parent.Children[0], parent.Children[1], parent.Children[2]
	if got := empty.Content.Height; got != 100 {
		t.Errorf("empty content height = %v, want 100 from min-height:50%% overriding max-height:0", got)
	}
	if got := after.Content.Y - (before.Content.Y + before.Content.Height); got != 160 {
		t.Errorf("gap across percentage-min-height block = %v, want 160 (20px leading margin + 100px used height + 40px trailing margin)", got)
	}
	if got := parent.Content.Height; got != 200 {
		t.Errorf("parent content height = %v, want its definite 200px height", got)
	}
}

// Stage 1418: percentage min-height remains a non-empty margin-collapse
// boundary with positive, negative, and mixed-sign adjoining margins.
func TestLayoutEmptyBlockPercentageMinHeightOverridesZeroMaxHeightSignedMargins(t *testing.T) {
	tests := []struct {
		name string
		beforeMarginBottom, emptyMarginTop, emptyMarginBottom, afterMarginTop string
		wantGap float64
	}{
		{
			name: "negative leading margin",
			beforeMarginBottom: "-15px", emptyMarginTop: "20px",
			emptyMarginBottom: "30px", afterMarginTop: "40px",
			wantGap: 145,
		},
		{
			name: "negative trailing margin",
			beforeMarginBottom: "10px", emptyMarginTop: "20px",
			emptyMarginBottom: "-15px", afterMarginTop: "40px",
			wantGap: 145,
		},
		{
			name: "mixed-sign leading and trailing margins",
			beforeMarginBottom: "-15px", emptyMarginTop: "20px",
			emptyMarginBottom: "-25px", afterMarginTop: "10px",
			wantGap: 90,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			source := `<html><head><style>
				html, body { margin: 0; }
				.parent { height: 200px; }
				.before { height: 10px; margin-bottom: ` + tc.beforeMarginBottom + `; }
				.empty { min-height: 50%; max-height: 0;
					margin-top: ` + tc.emptyMarginTop + `;
					margin-bottom: ` + tc.emptyMarginBottom + `; }
				.after { height: 10px; margin-top: ` + tc.afterMarginTop + `; }
			</style></head><body><div class="parent">
				<div class="before"></div><div class="empty"></div><div class="after"></div>
			</div></body></html>`
			doc, err := parseDocument(strings.NewReader(source))
			if err != nil { t.Fatal(err) }
			boxes, err := doc.Layout(800, 600)
			if err != nil { t.Fatal(err) }
			parent := boxes[0].Children[0].Children[0]
			if len(parent.Children) != 3 {
				t.Fatalf("parent children = %d, want 3", len(parent.Children))
			}
			before, empty, after := parent.Children[0], parent.Children[1], parent.Children[2]
			if got := empty.Content.Height; got != 100 {
				t.Errorf("empty content height = %v, want 100 from min-height:50%% overriding max-height:0", got)
			}
			gotGap := after.Content.Y - (before.Content.Y + before.Content.Height)
			if gotGap != tc.wantGap {
				t.Errorf("gap across percentage-min-height block = %v, want %v", gotGap, tc.wantGap)
			}
		})
	}
}

// Stage 1453: display:contents wrappers must not hide a promoted
// percentage-min-height block from sibling margin-collapse analysis.
func TestLayoutDisplayContentsPromotedPercentageMinHeightBlocksMarginCollapse(t *testing.T) {
	source := `<html><head><style>
		html, body { margin: 0; }
		.parent { height: 200px; }
		.contents-one, .contents-two { display: contents; }
		.before { height: 10px; margin-bottom: 10px; }
		.empty { min-height: 50%; max-height: 0; margin-top: 20px; margin-bottom: 30px; }
		.after { height: 10px; margin-top: 40px; }
	</style></head><body><div class="parent">
		<div class="before"></div>
		<div class="contents-one"><div class="contents-two"><div class="empty"></div></div></div>
		<div class="after"></div>
	</div></body></html>`
	doc, err := parseDocument(strings.NewReader(source))
	if err != nil {
		t.Fatal(err)
	}
	boxes, err := doc.Layout(800, 600)
	if err != nil {
		t.Fatal(err)
	}
	parent := boxes[0].Children[0].Children[0]
	if len(parent.Children) != 3 {
		t.Fatalf("parent promoted children = %d, want 3", len(parent.Children))
	}
	before, empty, after := parent.Children[0], parent.Children[1], parent.Children[2]
	if got := empty.Content.Height; got != 100 {
		t.Errorf("promoted empty content height = %v, want 100 from min-height:50%% overriding max-height:0", got)
	}
	if got := after.Content.Y - (before.Content.Y + before.Content.Height); got != 160 {
		t.Errorf("gap across display:contents-promoted percentage-min-height block = %v, want 160", got)
	}
	if got := parent.Content.Height; got != 200 {
		t.Errorf("parent content height = %v, want 200", got)
	}
}

// Stage 1454: a promoted border-box percentage min-height resolves
// after subtracting padding and borders, while retaining its outer margin barrier.
func TestLayoutDisplayContentsPromotedBorderBoxPercentageMinHeightMarginBarrier(t *testing.T) {
	source := `<html><head><style>
		html, body { margin: 0; }
		.parent { height: 200px; }
		.contents-one, .contents-two { display: contents; }
		.before { height: 10px; margin-bottom: 10px; }
		.empty { box-sizing: border-box; min-height: 50%; max-height: 0;
			padding-top: 5px; padding-bottom: 5px;
			border-top: 2px solid; border-bottom: 2px solid;
			margin-top: 20px; margin-bottom: 30px; }
		.after { height: 10px; margin-top: 40px; }
	</style></head><body><div class="parent">
		<div class="before"></div>
		<div class="contents-one"><div class="contents-two"><div class="empty"></div></div></div>
		<div class="after"></div>
	</div></body></html>`
	doc, err := parseDocument(strings.NewReader(source))
	if err != nil {
		t.Fatal(err)
	}
	boxes, err := doc.Layout(800, 600)
	if err != nil {
		t.Fatal(err)
	}
	parent := boxes[0].Children[0].Children[0]
	if len(parent.Children) != 3 {
		t.Fatalf("parent promoted children = %d, want 3", len(parent.Children))
	}
	before, empty, after := parent.Children[0], parent.Children[1], parent.Children[2]
	if got := empty.Content.Height; got != 86 {
		t.Errorf("promoted border-box content height = %v, want 86 (100px min-height minus 14px vertical padding and borders)", got)
	}
	outerHeight := empty.Content.Height + empty.PaddingTop + empty.PaddingBottom + empty.BorderTop + empty.BorderBottom
	if outerHeight != 100 {
		t.Errorf("promoted border-box outer height = %v, want 100", outerHeight)
	}
	if got := after.Content.Y - (before.Content.Y + before.Content.Height); got != 160 {
		t.Errorf("gap across display:contents-promoted border-box percentage-min-height block = %v, want 160", got)
	}
	if got := parent.Content.Height; got != 200 {
		t.Errorf("parent content height = %v, want 200", got)
	}
}

// Stage 1455: the promoted percentage-min-height barrier must also
// remain local to a definite-height parent BFC and not disturb its outer flow.
func TestLayoutDisplayContentsPromotedPercentageMinHeightInsideParentBFC(t *testing.T) {
	source := `<html><head><style>
		html, body { margin: 0; }
		.parent { display: flow-root; height: 200px; margin-bottom: 7px; }
		.contents-one, .contents-two { display: contents; }
		.before { height: 10px; margin-bottom: 10px; }
		.empty { min-height: 50%; max-height: 0; margin-top: 20px; margin-bottom: 30px; }
		.after { height: 10px; margin-top: 40px; }
		.next { height: 10px; margin-top: 13px; }
	</style></head><body>
		<div class="parent">
			<div class="before"></div>
			<div class="contents-one"><div class="contents-two"><div class="empty"></div></div></div>
			<div class="after"></div>
		</div>
		<div class="next"></div>
	</body></html>`
	doc, err := parseDocument(strings.NewReader(source))
	if err != nil {
		t.Fatal(err)
	}
	boxes, err := doc.Layout(800, 600)
	if err != nil {
		t.Fatal(err)
	}
	body := boxes[0].Children[0]
	if len(body.Children) != 2 {
		t.Fatalf("body children = %d, want parent BFC and following sibling", len(body.Children))
	}
	parent, next := body.Children[0], body.Children[1]
	if len(parent.Children) != 3 {
		t.Fatalf("parent promoted children = %d, want 3", len(parent.Children))
	}
	before, empty, after := parent.Children[0], parent.Children[1], parent.Children[2]
	if got := empty.Content.Height; got != 100 {
		t.Errorf("promoted empty content height = %v, want 100 from definite parent BFC height", got)
	}
	if got := after.Content.Y - (before.Content.Y + before.Content.Height); got != 160 {
		t.Errorf("internal sibling gap across promoted percentage-min-height block = %v, want 160", got)
	}
	if got := parent.Content.Height; got != 200 {
		t.Errorf("parent BFC content height = %v, want fixed 200", got)
	}
	if got := next.Content.Y - (parent.Content.Y + parent.Content.Height); got != 13 {
		t.Errorf("external gap after parent BFC = %v, want collapsed max(7px, 13px) = 13", got)
	}
}

// Stage 1456: visibility:hidden does not remove a promoted
// percentage-min-height block from layout or its margin-collapse barrier.
func TestLayoutDisplayContentsPromotedHiddenPercentageMinHeightMarginBarrier(t *testing.T) {
	source := `<html><head><style>
		html, body { margin: 0; }
		.parent { height: 200px; }
		.contents-one, .contents-two { display: contents; }
		.before { height: 10px; margin-bottom: 10px; }
		.empty { visibility: hidden; min-height: 50%; max-height: 0; margin-top: 20px; margin-bottom: 30px; }
		.after { height: 10px; margin-top: 40px; }
	</style></head><body><div class="parent">
		<div class="before"></div>
		<div class="contents-one"><div class="contents-two"><div class="empty"></div></div></div>
		<div class="after"></div>
	</div></body></html>`
	doc, err := parseDocument(strings.NewReader(source))
	if err != nil {
		t.Fatal(err)
	}
	boxes, err := doc.Layout(800, 600)
	if err != nil {
		t.Fatal(err)
	}
	parent := boxes[0].Children[0].Children[0]
	if len(parent.Children) != 3 {
		t.Fatalf("parent promoted children = %d, want 3", len(parent.Children))
	}
	before, hidden, after := parent.Children[0], parent.Children[1], parent.Children[2]
	if got := hidden.Content.Height; got != 100 {
		t.Errorf("visibility:hidden promoted content height = %v, want 100; hidden boxes must retain layout geometry", got)
	}
	if got := after.Content.Y - (before.Content.Y + before.Content.Height); got != 160 {
		t.Errorf("gap across hidden promoted percentage-min-height block = %v, want 160; visibility must not restore margin collapse", got)
	}
	if got := parent.Content.Height; got != 200 {
		t.Errorf("parent content height = %v, want 200", got)
	}
}

func TestLayoutEmptyBlockMaxHeightControlsMarginCollapse(t *testing.T) {
	for _, maxHeight := range []string{"0px", "10px"} {
		t.Run(maxHeight, func(t *testing.T) {
			source := `<html><head><style>
				html, body { margin: 0; }
				.before { height: 10px; margin-bottom: 10px; }
				.empty { max-height: ` + maxHeight + `; margin-top: 20px; margin-bottom: 30px; }
				.after { height: 10px; margin-top: 40px; }
			</style></head><body><div class="parent">
				<div class="before"></div><div class="empty"></div><div class="after"></div>
			</div></body></html>`
			doc, err := parseDocument(strings.NewReader(source))
			if err != nil { t.Fatal(err) }
			boxes, err := doc.Layout(800, 600)
			if err != nil { t.Fatal(err) }
			parent := boxes[0].Children[0].Children[0]
			if len(parent.Children) != 3 { t.Fatalf("parent children = %d, want 3", len(parent.Children)) }
			before, empty, after := parent.Children[0], parent.Children[1], parent.Children[2]
			if empty.Content.Height != 0 { t.Errorf("empty content height = %v, want 0", empty.Content.Height) }
			wantGap := 40.0
			if maxHeight != "0px" { wantGap = 60 }
			if got := after.Content.Y - (before.Content.Y + before.Content.Height); got != wantGap {
				t.Errorf("gap across max-height empty block = %v, want %v", got, wantGap)
			}
			wantParentHeight := wantGap + 20 // before and after are each 10px high.
			if got := parent.Content.Height; got != wantParentHeight {
				t.Errorf("parent content height = %v, want %v", got, wantParentHeight)
			}
		})
	}
}

// Signed margin lengths accept negative finite values, but reject non-finite
// numeric tokens so invalid CSS cannot poison layout coordinates.
func TestLayoutSignedMarginParserRejectsNonFiniteValues(t *testing.T) {
	for _, value := range []string{"NaNpx", "+Infpx", "-Infpx"} {
		t.Run(value, func(t *testing.T) {
			if got, ok := layoutSignedLengthValue(value); ok {
				t.Errorf("layoutSignedLengthValue(%q) = %v, want invalid", value, got)
			}
		})
	}

	source := `<html><head><style>
		html, body { margin: 0; }
		.first { height: 10px; margin-top: NaNpx; margin-bottom: +Infpx; }
		.next { height: 5px; }
	</style></head><body><div class="first"></div><div class="next"></div></body></html>`
	doc, err := parseDocument(strings.NewReader(source))
	if err != nil { t.Fatal(err) }
	boxes, err := doc.Layout(800, 600)
	if err != nil { t.Fatal(err) }
	body := boxes[0].Children[0]
	if len(body.Children) != 2 { t.Fatalf("body children = %d, want 2", len(body.Children)) }
	first, next := body.Children[0], body.Children[1]
	if first.MarginTop != 0 || first.MarginBottom != 0 {
		t.Errorf("invalid margins = (%v, %v), want (0, 0)", first.MarginTop, first.MarginBottom)
	}
	if first.Content.Y != 0 || next.Content.Y != 10 {
		t.Errorf("layout positions = (%v, %v), want (0, 10)", first.Content.Y, next.Content.Y)
	}
}

// Overflow axis values are computed independently before deciding whether the
// element establishes a BFC. In particular, visible/clip remain non-BFC
// values, while pairing either with a scrolling axis computes it to auto or
// hidden as required by the overflow interaction rules.
func TestLayoutOverflowAxisComputedValuesEstablishBFC(t *testing.T) {
	cases := []struct {
		name string
		x, y string
		want bool
	}{
		{name: "both visible", x: "visible", y: "visible", want: false},
		{name: "clip and visible", x: "clip", y: "visible", want: false},
		{name: "visible and clip", x: "visible", y: "clip", want: false},
		{name: "both clip", x: "clip", y: "clip", want: false},
		{name: "hidden computes opposite visible to auto", x: "hidden", y: "visible", want: true},
		{name: "scroll computes opposite visible to auto", x: "visible", y: "scroll", want: true},
		{name: "clip computes to hidden beside auto", x: "clip", y: "auto", want: true},
		{name: "clip computes to hidden beside hidden", x: "hidden", y: "clip", want: true},
		{name: "overlay establishes BFC", x: "overlay", y: "visible", want: true},
		{name: "case and whitespace normalization", x: " VISIBLE ", y: " AUTO ", want: true},
		{name: "unset axes default to visible", x: "", y: "", want: false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := establishesBlockFormattingContext(map[string]string{
				"overflow-x": tc.x,
				"overflow-y": tc.y,
			})
			if got != tc.want {
				t.Errorf("establishesBlockFormattingContext(overflow-x=%q, overflow-y=%q) = %v, want %v", tc.x, tc.y, got, tc.want)
			}
		})
	}
}

// Longhand declarations override the overflow shorthand before the axes are
// evaluated together. Verify the resulting BFC decision through actual child
// margin containment, not only through the classifier helper.
func TestLayoutOverflowLonghandOverridesShorthandForBFC(t *testing.T) {
	tests := []struct {
		name string
		style string
		wantChildOffset float64
	}{
		{
			name: "clip visible override does not establish BFC",
			style: "overflow: hidden; overflow-x: clip; overflow-y: visible;",
			wantChildOffset: 0,
		},
		{
			name: "clip auto computed pair establishes BFC",
			style: "overflow: clip; overflow-y: auto;",
			wantChildOffset: 20,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			source := `<html><head><style>
				body { margin: 0; }
				.box { ` + tc.style + ` }
				.child { height: 10px; margin-top: 20px; }
			</style></head><body><div class="box"><div class="child"></div></div></body></html>`
			doc, err := parseDocument(strings.NewReader(source))
			if err != nil { t.Fatal(err) }
			boxes, err := doc.Layout(800, 600)
			if err != nil { t.Fatal(err) }
			if len(boxes) != 1 || len(boxes[0].Children) != 1 ||
				len(boxes[0].Children[0].Children) != 1 ||
				len(boxes[0].Children[0].Children[0].Children) != 1 {
				t.Fatalf("unexpected layout structure: %+v", boxes)
			}
			box := boxes[0].Children[0].Children[0]
			child := box.Children[0]
			if got := child.Content.Y - box.Content.Y; got != tc.wantChildOffset {
				t.Errorf("child top offset = %v, want %v; box=%+v child=%+v", got, tc.wantChildOffset, box, child)
			}
		})
	}
}

// The overflow shorthand resets both axis longhands at its position in the
// declaration cascade. Exercise both declaration orders through layout so a
// stale longhand cannot accidentally keep (or suppress) a BFC.
func TestLayoutOverflowShorthandResetsAxisLonghandsInCascadeOrder(t *testing.T) {
	tests := []struct {
		name string
		style string
		wantChildOffset float64
	}{
		{
			name: "later shorthand replaces earlier axis longhands",
			style: "overflow-x: clip; overflow-y: visible; overflow: hidden;",
			wantChildOffset: 20,
		},
		{
			name: "later shorthand clip replaces earlier hidden",
			style: "overflow: hidden; overflow: clip;",
			wantChildOffset: 0,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			source := `<html><head><style>
				body { margin: 0; }
				.box { ` + tc.style + ` }
				.child { height: 10px; margin-top: 20px; }
			</style></head><body><div class="box"><div class="child"></div></div></body></html>`
			doc, err := parseDocument(strings.NewReader(source))
			if err != nil { t.Fatal(err) }
			boxes, err := doc.Layout(800, 600)
			if err != nil { t.Fatal(err) }
			if len(boxes) != 1 || len(boxes[0].Children) != 1 ||
				len(boxes[0].Children[0].Children) != 1 ||
				len(boxes[0].Children[0].Children[0].Children) != 1 {
				t.Fatalf("unexpected layout structure: %+v", boxes)
			}
			box := boxes[0].Children[0].Children[0]
			child := box.Children[0]
			if got := child.Content.Y - box.Content.Y; got != tc.wantChildOffset {
				t.Errorf("child top offset = %v, want %v; box=%+v child=%+v", got, tc.wantChildOffset, box, child)
			}
		})
	}
}

// !important participates in the cascade after shorthand expansion: each
// overflow axis must retain the priority of the declaration that supplied it.
func TestLayoutOverflowShorthandImportantCascade(t *testing.T) {
	tests := []struct {
		name string
		style string
		wantChildOffset float64
	}{
		{
			name: "important shorthand beats later normal longhands",
			style: "overflow: hidden !important; overflow-x: clip; overflow-y: visible;",
			wantChildOffset: 20,
		},
		{
			name: "important longhands beat later normal shorthand",
			style: "overflow-x: clip !important; overflow-y: visible !important; overflow: hidden;",
			wantChildOffset: 0,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			source := `<html><head><style>
				body { margin: 0; }
				.box { ` + tc.style + ` }
				.child { height: 10px; margin-top: 20px; }
			</style></head><body><div class="box"><div class="child"></div></div></body></html>`
			doc, err := parseDocument(strings.NewReader(source))
			if err != nil { t.Fatal(err) }
			boxes, err := doc.Layout(800, 600)
			if err != nil { t.Fatal(err) }
			if len(boxes) != 1 || len(boxes[0].Children) != 1 ||
				len(boxes[0].Children[0].Children) != 1 ||
				len(boxes[0].Children[0].Children[0].Children) != 1 {
				t.Fatalf("unexpected layout structure: %+v", boxes)
			}
			box := boxes[0].Children[0].Children[0]
			child := box.Children[0]
			if got := child.Content.Y - box.Content.Y; got != tc.wantChildOffset {
				t.Errorf("child top offset = %v, want %v; box=%+v child=%+v", got, tc.wantChildOffset, box, child)
			}
		})
	}
}

// A BFC promoted through display: contents retains its own formatting
// boundary and margin behavior. Its external margins contribute to the
// ancestor's auto height, while descendant margins stay inside the BFC.
func TestLayoutDisplayContentsPreservesPromotedBFCBoundaries(t *testing.T) {
	tests := []struct {
		name string
		wrapperStyle string
		innerContents bool
		childStyle string
		promotedMargins string
		wantParentY float64
		wantChildY float64
		wantParentHeight float64
		wantNextY float64
	}{
		{
			name: "contents wrapper overflow does not establish a box formatting context",
			wrapperStyle: "display: contents; overflow: hidden; margin-top: 900px; padding: 40px;",
			childStyle: "display: block;",
			promotedMargins: "margin-top: 30px; margin-bottom: 40px;",
			wantParentY: 30,
			wantChildY: 30,
			wantParentHeight: 10,
		},
		{
			name: "contents wrapper layout containment does not establish a formatting boundary",
			wrapperStyle: "display: contents; contain: layout; margin-top: 900px; padding: 40px;",
			childStyle: "display: block;",
			promotedMargins: "margin-top: 30px; margin-bottom: 40px;",
			wantParentY: 30,
			wantChildY: 30,
			wantParentHeight: 10,
		},
		{
			name: "contents wrapper content visibility does not establish a formatting boundary",
			wrapperStyle: "display: contents; content-visibility: auto; margin-top: 900px; padding: 40px;",
			childStyle: "display: block;",
			promotedMargins: "margin-top: 30px; margin-bottom: 40px;",
			wantParentY: 30,
			wantChildY: 30,
			wantParentHeight: 10,
		},
		{
			name: "contents wrapper query container does not establish a formatting boundary",
			wrapperStyle: "display: contents; container-type: inline-size; margin-top: 900px; padding: 40px;",
			childStyle: "display: block;",
			promotedMargins: "margin-top: 30px; margin-bottom: 40px;",
			wantParentY: 30,
			wantChildY: 30,
			wantParentHeight: 10,
		},
		{
			name: "contents wrapper positioning does not establish a formatting boundary",
			wrapperStyle: "display: contents; position: absolute; margin-top: 900px; padding: 40px;",
			childStyle: "display: block;",
			promotedMargins: "margin-top: 30px; margin-bottom: 40px;",
			wantParentY: 30,
			wantChildY: 30,
			wantParentHeight: 10,
		},
		{
			name: "contents wrapper float does not establish a formatting boundary",
			wrapperStyle: "display: contents; float: left; margin-top: 900px; padding: 40px;",
			childStyle: "display: block;",
			promotedMargins: "margin-top: 30px; margin-bottom: 40px;",
			wantParentY: 30,
			wantChildY: 30,
			wantParentHeight: 10,
		},
		{
			name: "promoted flow-root retains its own BFC boundary",
			wrapperStyle: "display: contents;",
			childStyle: "display: flow-root;",
			promotedMargins: "margin-top: 0; margin-bottom: 0;",
			wantParentY: 10,
			wantChildY: 40,
			wantParentHeight: 80,
		},
		{
			name: "promoted flow-root retains BFC through nested contents",
			wrapperStyle: "display: contents;",
			innerContents: true,
			childStyle: "display: flow-root;",
			promotedMargins: "margin-top: 0; margin-bottom: 0;",
			wantParentY: 10,
			wantChildY: 40,
			wantParentHeight: 80,
		},
		{
			name: "promoted flow-root keeps external margins while containing descendant margins",
			wrapperStyle: "display: contents;",
			innerContents: true,
			childStyle: "display: flow-root;",
			promotedMargins: "margin-top: 20px; margin-bottom: -5px;",
			wantParentY: 10,
			wantChildY: 60,
			wantParentHeight: 95,
			wantNextY: 120,
		},
		{
			name: "promoted flow-root positive external margins remain outside descendant margins",
			wrapperStyle: "display: contents;",
			innerContents: true,
			childStyle: "display: flow-root;",
			promotedMargins: "margin-top: 20px; margin-bottom: 25px;",
			wantParentY: 10,
			wantChildY: 60,
			wantParentHeight: 125,
			wantNextY: 150,
		},
		{
			name: "hidden promoted flow-root retains BFC through nested contents",
			wrapperStyle: "display: contents;",
			innerContents: true,
			childStyle: "display: flow-root; visibility: hidden;",
			promotedMargins: "margin-top: 20px; margin-bottom: -5px;",
			wantParentY: 10,
			wantChildY: 60,
			wantParentHeight: 95,
			wantNextY: 120,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			source := `<html><head><style>
				body { margin: 0; }
				.parent { margin-top: 10px; margin-bottom: 15px; }
				.contents { ` + tc.wrapperStyle + ` }
				.promoted { ` + tc.childStyle + ` ` + tc.promotedMargins + ` }
				.grandchild { height: 10px; margin-top: 30px; margin-bottom: 40px; }
				.next { height: 10px; margin-top: 5px; }
			</style></head><body>
				<div class="parent"><div class="contents">
					` + func() string { if tc.innerContents { return `<div style="display: contents"><section style="display: contents"><div class="promoted"><div class="grandchild"></div></div></section></div>` }; return `<div class="promoted"><div class="grandchild"></div></div>` }() + `
				</div></div>
				<div class="next"></div>
			</body></html>`
			doc, err := parseDocument(strings.NewReader(source))
			if err != nil { t.Fatal(err) }
			boxes, err := doc.Layout(800, 600)
			if err != nil { t.Fatal(err) }
			body := boxes[0].Children[0]
			if len(body.Children) != 2 { t.Fatalf("body children = %d, want 2: %+v", len(body.Children), body.Children) }
			parent, next := body.Children[0], body.Children[1]
			if len(parent.Children) != 1 { t.Fatalf("promoted children = %d, want 1: %+v", len(parent.Children), parent.Children) }
			promoted := parent.Children[0]
			if len(promoted.Children) != 1 { t.Fatalf("promoted BFC child count = %d, want 1: %+v", len(promoted.Children), promoted) }
			grandchild := promoted.Children[0]
			if parent.Content.Y != tc.wantParentY || grandchild.Content.Y != tc.wantChildY ||
				parent.Content.Height != tc.wantParentHeight {
				t.Fatalf("unexpected promoted BFC geometry: parent=%+v promoted=%+v grandchild=%+v; want parent y=%v height=%v grandchild y=%v",
					parent, promoted, grandchild, tc.wantParentY, tc.wantParentHeight, tc.wantChildY)
			}
			if tc.wantNextY != 0 && next.Content.Y != tc.wantNextY {
				t.Fatalf("following sibling Y after promoted flow-root = %v, want %v", next.Content.Y, tc.wantNextY)
			}
		})
	}
}

func TestLayoutInlineContentSeparatesBlockSiblingMargins(t *testing.T) {
	tests := []struct {
		name string
		separator string
		separatorStyle string
		firstBottom string
		secondTop string
		wantGap float64
	}{
		{name: "non-whitespace text", separator: "inline text", firstBottom: "20px", secondTop: "30px", wantGap: 50},
		{name: "text promoted through display contents", separator: `<div style="display: contents">inline text</div>`, firstBottom: "20px", secondTop: "30px", wantGap: 50},
		{name: "whitespace promoted through display contents stays transparent", separator: `<div style="display: contents">   </div>`, firstBottom: "20px", secondTop: "30px", wantGap: 30},
		{name: "inline element promoted through nested contents", separator: `<div style="display: contents"><section style="display: contents"><span class="separator">x</span></section></div>`, separatorStyle: "display: inline;", firstBottom: "20px", secondTop: "30px", wantGap: 50},
		{name: "display none subtree promoted through contents stays transparent", separator: `<div style="display: contents"><span class="separator">x</span></div>`, separatorStyle: "display: none;", firstBottom: "20px", secondTop: "30px", wantGap: 30},
		{name: "inline element", separator: `<span class="separator">x</span>`, separatorStyle: "display: inline;", firstBottom: "20px", secondTop: "30px", wantGap: 50},
		{name: "inline-block element", separator: `<span class="separator">x</span>`, separatorStyle: "display: inline-block;", firstBottom: "20px", secondTop: "30px", wantGap: 50},
		{name: "inline-table element", separator: `<span class="separator">x</span>`, separatorStyle: "display: inline-table;", firstBottom: "20px", secondTop: "30px", wantGap: 50},
		{name: "inline-flex element", separator: `<span class="separator">x</span>`, separatorStyle: "display: inline-flex;", firstBottom: "20px", secondTop: "30px", wantGap: 50},
		{name: "inline-grid element", separator: `<span class="separator">x</span>`, separatorStyle: "display: inline-grid;", firstBottom: "20px", secondTop: "30px", wantGap: 50},
		{name: "modern inline flex element", separator: `<span class="separator">x</span>`, separatorStyle: "display: inline flex;", firstBottom: "20px", secondTop: "30px", wantGap: 50},
		{name: "modern inline grid element", separator: `<span class="separator">x</span>`, separatorStyle: "display: inline grid;", firstBottom: "20px", secondTop: "30px", wantGap: 50},
		{name: "modern inline table element", separator: `<span class="separator">x</span>`, separatorStyle: "display: inline table;", firstBottom: "20px", secondTop: "30px", wantGap: 50},
		{name: "modern inline flow-root element", separator: `<span class="separator">x</span>`, separatorStyle: "display: inline flow-root;", firstBottom: "20px", secondTop: "30px", wantGap: 50},
		{name: "modern reversed flow-root inline element", separator: `<span class="separator">x</span>`, separatorStyle: "display: flow-root inline;", firstBottom: "20px", secondTop: "30px", wantGap: 50},
		{name: "negative margins remain separate", separator: "inline text", firstBottom: "-20px", secondTop: "-30px", wantGap: -50},
		{name: "negative margins remain separate through nested contents", separator: `<div style="display: contents"><section style="display: contents">inline text</section></div>`, firstBottom: "-20px", secondTop: "-30px", wantGap: -50},
		{name: "mixed-sign margins remain separate", separator: "inline text", firstBottom: "20px", secondTop: "-30px", wantGap: -10},
		{name: "mixed-sign margins remain separate through nested contents", separator: `<div style="display: contents"><section style="display: contents">inline text</section></div>`, firstBottom: "20px", secondTop: "-30px", wantGap: -10},
		{name: "whitespace text preserves block adjacency", separator: "   ", firstBottom: "20px", secondTop: "30px", wantGap: 30},
		{name: "display none preserves block adjacency", separator: `<span class="separator">x</span>`, separatorStyle: "display: none;", firstBottom: "20px", secondTop: "30px", wantGap: 30},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			source := `<html><head><style>
				body { margin: 0; }
				.parent { }
				.first { height: 10px; margin-bottom: ` + tc.firstBottom + `; }
				.second { height: 10px; margin-top: ` + tc.secondTop + `; }
				.separator { ` + tc.separatorStyle + ` }
			</style></head><body><div class="parent"><div class="first"></div>` +
				tc.separator + `<div class="second"></div></div></body></html>`
			doc, err := parseDocument(strings.NewReader(source))
			if err != nil { t.Fatal(err) }
			boxes, err := doc.Layout(800, 600)
			if err != nil { t.Fatal(err) }
			children := boxes[0].Children[0].Children[0].Children
			if len(children) != 2 {
				t.Fatalf("got %d block child boxes, want 2: %+v", len(children), children)
			}
			got := children[1].Content.Y - (children[0].Content.Y + children[0].Content.Height)
			if got != tc.wantGap {
				t.Errorf("gap between block siblings = %v, want %v; children=%+v", got, tc.wantGap, children)
			}
		})
	}
}

// Inline content at a parent's block-flow edges prevents first/last-child
// margin collapse. Whitespace and display:none content remain transparent.
func TestLayoutInlineContentBlocksParentEdgeMarginCollapse(t *testing.T) {
	tests := []struct {
		name string
		before string
		after string
		wantParentY float64
		wantChildOffset float64
		wantParentHeight float64
		wantParentBottomMargin float64
	}{
		{
			name: "leading text blocks top but not bottom collapse",
			before: "inline text",
			wantParentY: 10, wantChildOffset: 20, wantParentHeight: 30, wantParentBottomMargin: 30,
		},
		{
			name: "leading inline element blocks top but not bottom collapse",
			before: `<span class="inline">inline</span>`,
			wantParentY: 10, wantChildOffset: 20, wantParentHeight: 30, wantParentBottomMargin: 30,
		},
		{
			name: "leading inline-block blocks top but not bottom collapse",
			before: `<span class="inline-block">inline-block</span>`,
			wantParentY: 10, wantChildOffset: 20, wantParentHeight: 30, wantParentBottomMargin: 30,
		},
		{
			name: "leading modern inline flow-root blocks top but not bottom collapse",
			before: `<span class="inline-flow-root">inline flow-root</span>`,
			wantParentY: 10, wantChildOffset: 20, wantParentHeight: 30, wantParentBottomMargin: 30,
		},
		{
			name: "leading modern inline flow blocks top but not bottom collapse",
			before: `<span class="inline-flow">inline flow</span>`,
			wantParentY: 10, wantChildOffset: 20, wantParentHeight: 30, wantParentBottomMargin: 30,
		},
		{
			name: "leading reversed modern inline flow blocks top but not bottom collapse",
			before: `<span class="inline-flow-reversed">inline flow</span>`,
			wantParentY: 10, wantChildOffset: 20, wantParentHeight: 30, wantParentBottomMargin: 30,
		},
		{
			name: "leading inline-flex blocks top but not bottom collapse",
			before: `<span class="inline-flex">inline-flex</span>`,
			wantParentY: 10, wantChildOffset: 20, wantParentHeight: 30, wantParentBottomMargin: 30,
		},
		{
			name: "trailing text blocks last-child collapse",
			after: "inline text",
			wantParentY: 20, wantChildOffset: 0, wantParentHeight: 40, wantParentBottomMargin: 15,
		},
		{
			name: "trailing inline element blocks last-child collapse",
			after: `<span class="inline">inline</span>`,
			wantParentY: 20, wantChildOffset: 0, wantParentHeight: 40, wantParentBottomMargin: 15,
		},
		{
			name: "trailing inline-block blocks last-child collapse",
			after: `<span class="inline-block">inline-block</span>`,
			wantParentY: 20, wantChildOffset: 0, wantParentHeight: 40, wantParentBottomMargin: 15,
		},
		{
			name: "trailing modern inline flow-root blocks last-child collapse",
			after: `<span class="inline-flow-root">inline flow-root</span>`,
			wantParentY: 20, wantChildOffset: 0, wantParentHeight: 40, wantParentBottomMargin: 15,
		},
		{
			name: "trailing modern inline flow blocks last-child collapse",
			after: `<span class="inline-flow">inline flow</span>`,
			wantParentY: 20, wantChildOffset: 0, wantParentHeight: 40, wantParentBottomMargin: 15,
		},
		{
			name: "trailing reversed modern inline flow blocks last-child collapse",
			after: `<span class="inline-flow-reversed">inline flow</span>`,
			wantParentY: 20, wantChildOffset: 0, wantParentHeight: 40, wantParentBottomMargin: 15,
		},
		{
			name: "trailing inline-grid blocks last-child collapse",
			after: `<span class="inline-grid">inline-grid</span>`,
			wantParentY: 20, wantChildOffset: 0, wantParentHeight: 40, wantParentBottomMargin: 15,
		},
		{
			name: "text on both edges blocks both collapses",
			before: "leading", after: "trailing",
			wantParentY: 10, wantChildOffset: 20, wantParentHeight: 60, wantParentBottomMargin: 15,
		},
		{
			name: "whitespace before child preserves collapse",
			before: "   ",
			wantParentY: 20, wantChildOffset: 0, wantParentHeight: 10, wantParentBottomMargin: 30,
		},
		{
			name: "display none after child preserves collapse",
			after: `<span class="hidden">ignored</span>`,
			wantParentY: 20, wantChildOffset: 0, wantParentHeight: 10, wantParentBottomMargin: 30,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			source := `<html><head><style>
				html, body { margin: 0; }
				.parent { margin-top: 10px; margin-bottom: 15px; }
				.child { height: 10px; margin-top: 20px; margin-bottom: 30px; }
				.hidden { display: none; }
				.inline { display: inline; }
		.inline-block { display: inline-block; }
		.inline-flow-root { display: inline flow-root; }
		.inline-flow { display: inline flow; }
		.inline-flow-reversed { display: flow inline; }
		.inline-flex { display: inline-flex; }
		.inline-grid { display: inline-grid; }
			</style></head><body><div class="parent">` + tc.before +
				`<div class="child"></div>` + tc.after + `</div></body></html>`
			doc, err := parseDocument(strings.NewReader(source))
			if err != nil { t.Fatal(err) }
			boxes, err := doc.Layout(800, 600)
			if err != nil { t.Fatal(err) }
			if len(boxes) != 1 || len(boxes[0].Children) != 1 || len(boxes[0].Children[0].Children) != 1 {
				t.Fatalf("unexpected layout structure: %+v", boxes)
			}
			parent := boxes[0].Children[0].Children[0]
			if len(parent.Children) != 1 { t.Fatalf("parent children = %d, want 1", len(parent.Children)) }
			child := parent.Children[0]
			if parent.Content.Y != tc.wantParentY {
				t.Errorf("parent content y = %v, want %v", parent.Content.Y, tc.wantParentY)
			}
			if got := child.Content.Y - parent.Content.Y; got != tc.wantChildOffset {
				t.Errorf("child top offset = %v, want %v", got, tc.wantChildOffset)
			}
			if parent.Content.Height != tc.wantParentHeight {
				t.Errorf("parent content height = %v, want %v", parent.Content.Height, tc.wantParentHeight)
			}
			if parent.MarginBottom != tc.wantParentBottomMargin {
				t.Errorf("parent bottom margin = %v, want %v", parent.MarginBottom, tc.wantParentBottomMargin)
			}
		})
	}
}


// Horizontal auto margins follow the CSS 2.1 LTR block-width equations.
func TestLayoutHorizontalAutoMarginsAndOverconstraint(t *testing.T) {
	source := `<html><head><style>
		html, body { margin: 0; }
		.wrap { width: 400px; }
		.centered { width: 100px; margin-left: auto; margin-right: auto; }
		.left-auto { width: 100px; margin-left: auto; margin-right: 50px; }
		.right-auto { width: 100px; margin-left: 50px; margin-right: auto; }
		.overconstrained { width: 450px; margin-left: 20px; margin-right: 30px; }
		.auto-width { width: auto; margin-left: auto; margin-right: auto; }
		.min-centered { width: 100px; min-width: 200px; margin-left: auto; margin-right: auto; }
		.max-centered { width: 300px; max-width: 200px; margin-left: auto; margin-right: auto; }
		.percent-centered { width: 50%; margin-left: auto; margin-right: auto; }
		.border-centered { box-sizing: border-box; width: 200px; padding-left: 10px; padding-right: 10px; margin-left: auto; margin-right: auto; }
		.negative-auto { width: 450px; margin-left: auto; margin-right: auto; }
		.negative-min-auto { width: 100px; min-width: 450px; margin-left: auto; margin-right: auto; }
		.min-over-max { width: 300px; min-width: 250px; max-width: 200px; margin-left: auto; margin-right: auto; }
		.min-over-max-border { box-sizing: border-box; width: 300px; min-width: 250px; max-width: 200px; padding-left: 10px; padding-right: 10px; margin-left: auto; margin-right: auto; }
		.negative-min-ignored { width: 100px; min-width: -50px; margin-left: auto; margin-right: auto; }
		.negative-max-ignored { width: 300px; max-width: -50px; margin-left: auto; margin-right: auto; }
		.percent-min-centered { width: 100px; min-width: 50%; margin-left: auto; margin-right: auto; }
		.percent-max-centered { width: 300px; max-width: 25%; margin-left: auto; margin-right: auto; }
		.percent-border-min-centered { box-sizing: border-box; width: 100px; min-width: 50%; padding-left: 10px; padding-right: 10px; margin-left: auto; margin-right: auto; }
		.percent-border-max-centered { box-sizing: border-box; width: 300px; max-width: 50%; padding-left: 10px; padding-right: 10px; margin-left: auto; margin-right: auto; }
		.negative-auto-edges { width: 350px; padding-left: 30px; padding-right: 30px; margin-left: auto; margin-right: auto; }
		.negative-margin-percent { width: 50%; margin-left: -20px; margin-right: auto; }
		.auto-width-negative-margin { width: auto; margin-left: -20px; margin-right: 30px; }
	</style></head><body><div class="wrap">
		<div class="centered"></div>
		<div class="left-auto"></div>
		<div class="right-auto"></div>
		<div class="overconstrained"></div>
		<div class="auto-width"></div>
		<div class="min-centered"></div>
		<div class="max-centered"></div>
		<div class="percent-centered"></div>
		<div class="border-centered"></div>
		<div class="negative-auto"></div>
		<div class="negative-min-auto"></div>
		<div class="min-over-max"></div>
		<div class="min-over-max-border"></div>
		<div class="negative-min-ignored"></div>
		<div class="negative-max-ignored"></div>
		<div class="percent-min-centered"></div>
		<div class="percent-max-centered"></div>
		<div class="percent-border-min-centered"></div>
		<div class="percent-border-max-centered"></div>
		<div class="negative-auto-edges"></div>
		<div class="negative-margin-percent"></div>
		<div class="auto-width-negative-margin"></div>
	</div></body></html>`
	doc, err := parseDocument(strings.NewReader(source))
	if err != nil { t.Fatal(err) }
	boxes, err := doc.Layout(800, 600)
	if err != nil { t.Fatal(err) }
	if len(boxes) != 1 || len(boxes[0].Children) != 1 || len(boxes[0].Children[0].Children) != 1 {
		t.Fatalf("unexpected layout structure: %+v", boxes)
	}
	children := boxes[0].Children[0].Children[0].Children
	if len(children) != 22 { t.Fatalf("got %d boxes, want 22", len(children)) }
	tests := []struct {
		name string
		wantWidth float64
		wantLeft float64
		wantRight float64
	}{
		{name: "both auto margins center fixed width", wantWidth: 100, wantLeft: 150, wantRight: 150},
		{name: "left auto margin absorbs remaining space", wantWidth: 100, wantLeft: 250, wantRight: 50},
		{name: "right auto margin absorbs remaining space", wantWidth: 100, wantLeft: 50, wantRight: 250},
		{name: "LTR overconstraint adjusts right margin", wantWidth: 450, wantLeft: 20, wantRight: -70},
		{name: "auto width forces auto margins to zero", wantWidth: 400, wantLeft: 0, wantRight: 0},
		{name: "min-width is applied before centering", wantWidth: 200, wantLeft: 100, wantRight: 100},
		{name: "max-width is applied before centering", wantWidth: 200, wantLeft: 100, wantRight: 100},
		{name: "percentage width is centered", wantWidth: 200, wantLeft: 100, wantRight: 100},
		{name: "border-box width includes edges when centering", wantWidth: 180, wantLeft: 100, wantRight: 100},
		{name: "negative free space assigns zero to left auto margin in LTR", wantWidth: 450, wantLeft: 0, wantRight: -50},
		{name: "min-width overflow assigns negative free space to right margin", wantWidth: 450, wantLeft: 0, wantRight: -50},
		{name: "min-width overrides a smaller max-width before centering", wantWidth: 250, wantLeft: 75, wantRight: 75},
		{name: "border-box min-width overrides max-width before centering", wantWidth: 230, wantLeft: 75, wantRight: 75},
		{name: "negative min-width is ignored", wantWidth: 100, wantLeft: 150, wantRight: 150},
		{name: "negative max-width is ignored", wantWidth: 300, wantLeft: 50, wantRight: 50},
		{name: "percentage min-width is resolved against containing block", wantWidth: 200, wantLeft: 100, wantRight: 100},
		{name: "percentage max-width is resolved against containing block", wantWidth: 100, wantLeft: 150, wantRight: 150},
		{name: "border-box percentage min-width subtracts horizontal edges", wantWidth: 180, wantLeft: 100, wantRight: 100},
		{name: "border-box percentage max-width subtracts horizontal edges", wantWidth: 180, wantLeft: 100, wantRight: 100},
		{name: "negative free space includes padding edges", wantWidth: 350, wantLeft: 0, wantRight: -10},
		{name: "negative left margin contributes to percentage width free space", wantWidth: 200, wantLeft: -20, wantRight: 220},
		{name: "auto width expands around a negative margin", wantWidth: 390, wantLeft: -20, wantRight: 30},
	}
	for i, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			box := children[i]
			if box.Content.Width != tc.wantWidth || box.MarginLeft != tc.wantLeft || box.MarginRight != tc.wantRight {
				t.Errorf("used width/margins = (%v, %v, %v), want (%v, %v, %v)",
					box.Content.Width, box.MarginLeft, box.MarginRight,
					tc.wantWidth, tc.wantLeft, tc.wantRight)
			}
		})
	}
}


// Stage 1155: an empty BFC's own vertical margins do not collapse through itself
// or escape the content edges of its BFC parent.
func TestLayoutHiddenBFCContainsOnlyEmptyBFCChildMargins(t *testing.T) {
 tests := []struct {
  name string
  top string
  bottom string
  wantTop float64
  wantHeight float64
 }{
  {name: "positive margins remain separate", top: "20px", bottom: "30px", wantTop: 20, wantHeight: 50},
  {name: "mixed-sign margins remain separate", top: "20px", bottom: "-10px", wantTop: 20, wantHeight: 10},
 }
 for _, tt := range tests {
  t.Run(tt.name, func(t *testing.T) {
   source := `<html><head><style>
   body { margin: 0; }
   .outer { overflow: hidden; }
   .empty { display: flow-root; margin-top: ` + tt.top + `; margin-bottom: ` + tt.bottom + `; }
   </style></head><body><div class="outer"><div class="empty"></div></div></body></html>`
   doc, err := parseDocument(strings.NewReader(source))
   if err != nil { t.Fatal(err) }
   boxes, err := doc.Layout(800, 600)
   if err != nil { t.Fatal(err) }
   body := boxes[0].Children[0]
   if len(body.Children) != 1 || len(body.Children[0].Children) != 1 {
    t.Fatalf("unexpected outer/empty BFC structure: %+v", body.Children)
   }
   outer, empty := body.Children[0], body.Children[0].Children[0]
   if empty.Content.Height != 0 {
    t.Errorf("empty flow-root content height = %v, want 0", empty.Content.Height)
   }
   if got := empty.Content.Y - outer.Content.Y; got != tt.wantTop {
    t.Errorf("empty flow-root top margin offset = %v, want %v", got, tt.wantTop)
   }
   if outer.Content.Height != tt.wantHeight {
    t.Errorf("BFC parent content height = %v, want %v", outer.Content.Height, tt.wantHeight)
   }
  })
 }
}


// Percentage margins on every side resolve against the containing block's
// width. Negative percentage margins remain valid signed margin values.
func TestLayoutPercentageMarginsResolveAgainstContainingBlockWidth(t *testing.T) {
	source := `<html><head><style>
		html, body { margin: 0; }
		.wrap { width: 400px; }
		.percent { height: 10px; margin-top: 5%; margin-right: 5%; margin-bottom: 10%; margin-left: 10%; }
		.negative { width: 50%; height: 10px; margin-left: -5%; margin-right: auto; }
	</style></head><body><div class="wrap">
		<div class="percent"></div><div class="negative"></div>
	</div></body></html>`
	doc, err := parseDocument(strings.NewReader(source))
	if err != nil { t.Fatal(err) }
	boxes, err := doc.Layout(800, 600)
	if err != nil { t.Fatal(err) }
	if len(boxes) != 1 || len(boxes[0].Children) != 1 || len(boxes[0].Children[0].Children) != 1 {
		t.Fatalf("unexpected layout structure: %+v", boxes)
	}
	children := boxes[0].Children[0].Children[0].Children
	if len(children) != 2 { t.Fatalf("got %d child boxes, want 2: %+v", len(children), children) }

	percent := children[0]
	if percent.Content.Width != 340 || percent.MarginTop != 20 ||
		percent.MarginRight != 20 || percent.MarginBottom != 40 || percent.MarginLeft != 40 {
		t.Errorf("percentage margins/width = width:%v margins:(%v,%v,%v,%v), want width:340 margins:(20,20,40,40)",
			percent.Content.Width, percent.MarginTop, percent.MarginRight, percent.MarginBottom, percent.MarginLeft)
	}
	if percent.Content.X != 40 || percent.Content.Y != 20 {
		t.Errorf("percentage-margin content origin = (%v,%v), want (40,20)", percent.Content.X, percent.Content.Y)
	}

	negative := children[1]
	if negative.Content.Width != 200 || negative.MarginLeft != -20 || negative.MarginRight != 220 {
		t.Errorf("negative percentage margin sizing = width:%v left:%v right:%v, want width:200 left:-20 right:220",
			negative.Content.Width, negative.MarginLeft, negative.MarginRight)
	}
}


// RTL block-width equations mirror the LTR over-constraint rules: the
// left margin absorbs over-constraint, and the right auto margin becomes zero
// when paired auto margins have negative free space.
func TestLayoutRTLHorizontalAutoMarginsAndOverconstraint(t *testing.T) {
	source := `<html><head><style>
		html, body { margin: 0; }
		.wrap { width: 400px; direction: rtl; }
		.overconstrained { width: 450px; margin-left: 20px; margin-right: 30px; }
		.negative-auto { width: 450px; margin-left: auto; margin-right: auto; }
		.left-auto { width: 100px; margin-left: auto; margin-right: 50px; }
		.override-ltr { direction: ltr; width: 450px; margin-left: 20px; margin-right: 30px; }
		.wrap-ltr { width: 400px; direction: ltr; }
		.override-rtl { direction: rtl; width: 450px; margin-left: 20px; margin-right: 30px; }
	</style></head><body><div class="wrap">
		<div class="overconstrained"></div>
		<div class="negative-auto"></div>
		<div class="left-auto"></div>
		<div class="override-ltr"></div>
	</div><div class="wrap-ltr"><div class="override-rtl"></div></div></body></html>`
	doc, err := parseDocument(strings.NewReader(source))
	if err != nil { t.Fatal(err) }
	boxes, err := doc.Layout(800, 600)
	if err != nil { t.Fatal(err) }
	if len(boxes) != 1 || boxes[0].TagName != "html" {
		t.Fatalf("unexpected root layout: %#v", boxes)
	}
	if len(boxes[0].Children) != 1 || boxes[0].Children[0].TagName != "body" {
		t.Fatalf("unexpected html children: %#v", boxes[0].Children)
	}
	body := boxes[0].Children[0]
	if len(body.Children) != 2 {
		t.Fatalf("got %d body child boxes, want 2", len(body.Children))
	}
	wrapper := body.Children[0]
	if len(wrapper.Children) != 4 {
		t.Fatalf("got %d RTL wrapper child boxes, want 4", len(wrapper.Children))
	}
	children := wrapper.Children

	cases := []struct {
		name string
		width float64
		left float64
		right float64
	}{
		{name: "RTL overconstraint adjusts left margin", width: 450, left: -80, right: 30},
		{name: "negative free space assigns zero to right auto margin in RTL", width: 450, left: -50, right: 0},
		{name: "RTL single left auto margin absorbs positive free space", width: 100, left: 250, right: 50},
		{name: "child LTR override still uses RTL containing block direction", width: 450, left: -80, right: 30},
	}
	for i, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			box := children[i]
			if box.Content.Width != tc.width || box.MarginLeft != tc.left || box.MarginRight != tc.right {
				t.Errorf("used width/margins = (%v, %v, %v), want (%v, %v, %v)",
					box.Content.Width, box.MarginLeft, box.MarginRight,
					tc.width, tc.left, tc.right)
			}
		})
	}

	// A child RTL override must not change the LTR containing block equation.
	if len(boxes[0].Children[0].Children) != 2 {
		t.Fatalf("got %d body children, want 2", len(boxes[0].Children[0].Children))
	}
	ltrWrapper := boxes[0].Children[0].Children[1]
	if len(ltrWrapper.Children) != 1 { t.Fatalf("got %d children in LTR wrapper, want 1", len(ltrWrapper.Children)) }
	override := ltrWrapper.Children[0]
	if override.MarginLeft != 20 || override.MarginRight != -70 {
		t.Errorf("RTL child in LTR containing block margins = (%v,%v), want (20,-70)", override.MarginLeft, override.MarginRight)
	}
}


// Stage 1248: percentage margins on a BFC promoted through display: contents
// resolve against the formatting parent's content width, not the flattened
// wrapper's absent box or the viewport.
func TestLayoutDisplayContentsPromotedBFCResolvesPercentageMargins(t *testing.T) {
	source := `<html><head><style>
		html, body { margin: 0; }
		.parent { margin-top: 10px; margin-bottom: 15px; }
		.contents { display: contents; margin: 900px; padding: 40px; }
		.promoted { display: flow-root; margin-top: 10%; margin-bottom: 5%; }
		.grandchild { height: 10px; margin-top: 30px; margin-bottom: 40px; }
		.next { height: 10px; margin-top: 5px; }
	</style></head><body>
		<div class="parent"><div class="contents">
			<div style="display: contents"><section style="display: contents">
				<div class="promoted"><div class="grandchild"></div></div>
			</section></div>
		</div></div>
		<div class="next"></div>
	</body></html>`
	doc, err := parseDocument(strings.NewReader(source))
	if err != nil { t.Fatal(err) }
	boxes, err := doc.Layout(800, 600)
	if err != nil { t.Fatal(err) }
	if len(boxes) != 1 || len(boxes[0].Children) != 1 || len(boxes[0].Children[0].Children) != 2 {
		t.Fatalf("unexpected document/body layout: %+v", boxes)
	}
	body := boxes[0].Children[0]
	parent, next := body.Children[0], body.Children[1]
	if len(parent.Children) != 1 || len(parent.Children[0].Children) != 1 {
		t.Fatalf("promoted BFC tree = %+v", parent.Children)
	}
	promoted := parent.Children[0]
	grandchild := promoted.Children[0]
	if promoted.MarginTop != 80 || promoted.MarginBottom != 40 {
		t.Errorf("promoted BFC percentage margins = (%v,%v), want (80,40)", promoted.MarginTop, promoted.MarginBottom)
	}
	if grandchild.Content.Y != 120 {
		t.Errorf("descendant content Y = %v, want 120 (promoted BFC top margin plus contained child margin)", grandchild.Content.Y)
	}
	if parent.Content.Height != 200 {
		t.Errorf("parent content height = %v, want 200 (including promoted BFC external margins)", parent.Content.Height)
	}
	if next.Content.Y != 225 {
		t.Errorf("following sibling Y = %v, want 225", next.Content.Y)
	}
}


// Stage 1249: percentage margins on a promoted BFC use the constrained
// containing block content width rather than the viewport or border-box width.
func TestLayoutDisplayContentsPromotedBFCPercentageMarginsUseContentWidth(t *testing.T) {
	source := `<html><head><style>
		html, body { margin: 0; }
		.parent { box-sizing: border-box; width: 400px; padding-left: 20px; padding-right: 20px; margin-top: 10px; margin-bottom: 15px; }
		.contents { display: contents; padding: 900px; }
		.promoted { display: flow-root; margin-top: 10%; margin-bottom: 5%; }
		.grandchild { height: 10px; margin-top: 30px; margin-bottom: 40px; }
		.next { height: 10px; margin-top: 5px; }
	</style></head><body>
		<div class="parent"><div class="contents">
			<div style="display: contents"><div class="promoted"><div class="grandchild"></div></div></div>
		</div></div>
		<div class="next"></div>
	</body></html>`
	doc, err := parseDocument(strings.NewReader(source))
	if err != nil { t.Fatal(err) }
	boxes, err := doc.Layout(800, 600)
	if err != nil { t.Fatal(err) }
	body := boxes[0].Children[0]
	parent, next := body.Children[0], body.Children[1]
	if len(parent.Children) != 1 || len(parent.Children[0].Children) != 1 {
		t.Fatalf("unexpected promoted BFC layout tree: %+v", parent.Children)
	}
	promoted := parent.Children[0]
	grandchild := promoted.Children[0]
	if promoted.MarginTop != 36 || promoted.MarginBottom != 18 {
		t.Errorf("promoted BFC percentage margins = (%v,%v), want (36,18) from 360px content width", promoted.MarginTop, promoted.MarginBottom)
	}
	if grandchild.Content.Y != 76 {
		t.Errorf("grandchild content Y = %v, want 76", grandchild.Content.Y)
	}
	if parent.Content.Height != 134 {
		t.Errorf("parent content height = %v, want 134", parent.Content.Height)
	}
	if next.Content.Y != 159 {
		t.Errorf("following sibling Y = %v, want 159", next.Content.Y)
	}
}


// Stage 1250: percentage margins use the used content width after max-width
// clamps an auto-sized border-box block.
func TestLayoutDisplayContentsPromotedBFCPercentageMarginsUseMaxWidthContentSize(t *testing.T) {
	source := `<html><head><style>
		html, body { margin: 0; }
		.parent { box-sizing: border-box; max-width: 400px; padding-left: 20px; padding-right: 20px; margin-top: 10px; margin-bottom: 15px; }
		.contents { display: contents; padding: 900px; }
		.promoted { display: flow-root; margin-top: 10%; margin-bottom: 5%; }
		.grandchild { height: 10px; margin-top: 30px; margin-bottom: 40px; }
		.next { height: 10px; margin-top: 5px; }
	</style></head><body>
		<div class="parent"><div class="contents">
			<div style="display: contents"><div class="promoted"><div class="grandchild"></div></div></div>
		</div></div>
		<div class="next"></div>
	</body></html>`
	doc, err := parseDocument(strings.NewReader(source))
	if err != nil { t.Fatal(err) }
	boxes, err := doc.Layout(800, 600)
	if err != nil { t.Fatal(err) }
	body := boxes[0].Children[0]
	parent, next := body.Children[0], body.Children[1]
	if len(parent.Children) != 1 || len(parent.Children[0].Children) != 1 {
		t.Fatalf("unexpected promoted BFC layout tree: %+v", parent.Children)
	}
	promoted := parent.Children[0]
	grandchild := promoted.Children[0]
	if parent.Content.Width != 360 {
		t.Errorf("parent content width = %v, want 360 after max-width border-box clamp", parent.Content.Width)
	}
	if promoted.MarginTop != 36 || promoted.MarginBottom != 18 {
		t.Errorf("promoted BFC percentage margins = (%v,%v), want (36,18) from used 360px content width", promoted.MarginTop, promoted.MarginBottom)
	}
	if grandchild.Content.Y != 76 {
		t.Errorf("grandchild content Y = %v, want 76", grandchild.Content.Y)
	}
	if parent.Content.Height != 134 {
		t.Errorf("parent content height = %v, want 134", parent.Content.Height)
	}
	if next.Content.Y != 159 {
		t.Errorf("following sibling Y = %v, want 159", next.Content.Y)
	}
}


// Stage 1251: min-width overrides a smaller specified border-box width before
// percentage margins on a promoted BFC resolve against the used content size.
func TestLayoutDisplayContentsPromotedBFCPercentageMarginsUseMinWidthContentSize(t *testing.T) {
	source := `<html><head><style>
		html, body { margin: 0; }
		.parent { box-sizing: border-box; width: 200px; min-width: 400px; padding-left: 20px; padding-right: 20px; margin-top: 10px; margin-bottom: 15px; }
		.contents { display: contents; padding: 900px; }
		.promoted { display: flow-root; margin-top: 10%; margin-bottom: 5%; }
		.grandchild { height: 10px; margin-top: 30px; margin-bottom: 40px; }
		.next { height: 10px; margin-top: 5px; }
	</style></head><body>
		<div class="parent"><div class="contents">
			<div style="display: contents"><div class="promoted"><div class="grandchild"></div></div></div>
		</div></div>
		<div class="next"></div>
	</body></html>`
	doc, err := parseDocument(strings.NewReader(source))
	if err != nil { t.Fatal(err) }
	boxes, err := doc.Layout(800, 600)
	if err != nil { t.Fatal(err) }
	body := boxes[0].Children[0]
	parent, next := body.Children[0], body.Children[1]
	if len(parent.Children) != 1 || len(parent.Children[0].Children) != 1 {
		t.Fatalf("unexpected promoted BFC layout tree: %+v", parent.Children)
	}
	promoted := parent.Children[0]
	grandchild := promoted.Children[0]
	if parent.Content.Width != 360 {
		t.Errorf("parent content width = %v, want 360 after min-width border-box clamp", parent.Content.Width)
	}
	if promoted.MarginTop != 36 || promoted.MarginBottom != 18 {
		t.Errorf("promoted BFC percentage margins = (%v,%v), want (36,18) from used 360px content width", promoted.MarginTop, promoted.MarginBottom)
	}
	if grandchild.Content.Y != 76 {
		t.Errorf("grandchild content Y = %v, want 76", grandchild.Content.Y)
	}
	if parent.Content.Height != 134 {
		t.Errorf("parent content height = %v, want 134", parent.Content.Height)
	}
	if next.Content.Y != 159 {
		t.Errorf("following sibling Y = %v, want 159", next.Content.Y)
	}
}


// Stage 1252: when min-width exceeds max-width, the minimum wins and the
// promoted BFC resolves its percentage margins against that final content size.
func TestLayoutDisplayContentsPromotedBFCPercentageMarginsMinWidthOverridesMaxWidth(t *testing.T) {
	source := `<html><head><style>
		html, body { margin: 0; }
		.parent { box-sizing: border-box; width: 200px; min-width: 500px; max-width: 400px; padding-left: 20px; padding-right: 20px; margin-top: 10px; margin-bottom: 15px; }
		.contents { display: contents; padding: 900px; }
		.promoted { display: flow-root; margin-top: 10%; margin-bottom: 5%; }
		.grandchild { height: 10px; margin-top: 30px; margin-bottom: 40px; }
		.next { height: 10px; margin-top: 5px; }
	</style></head><body>
		<div class="parent"><div class="contents">
			<div style="display: contents"><div class="promoted"><div class="grandchild"></div></div></div>
		</div></div>
		<div class="next"></div>
	</body></html>`
	doc, err := parseDocument(strings.NewReader(source))
	if err != nil { t.Fatal(err) }
	boxes, err := doc.Layout(800, 600)
	if err != nil { t.Fatal(err) }
	body := boxes[0].Children[0]
	parent, next := body.Children[0], body.Children[1]
	if len(parent.Children) != 1 || len(parent.Children[0].Children) != 1 {
		t.Fatalf("unexpected promoted BFC layout tree: %+v", parent.Children)
	}
	promoted := parent.Children[0]
	grandchild := promoted.Children[0]
	if parent.Content.Width != 460 {
		t.Errorf("parent content width = %v, want 460 because min-width overrides max-width", parent.Content.Width)
	}
	if promoted.MarginTop != 46 || promoted.MarginBottom != 23 {
		t.Errorf("promoted BFC percentage margins = (%v,%v), want (46,23) from final 460px content width", promoted.MarginTop, promoted.MarginBottom)
	}
	if grandchild.Content.Y != 86 {
		t.Errorf("grandchild content Y = %v, want 86", grandchild.Content.Y)
	}
	if parent.Content.Height != 149 {
		t.Errorf("parent content height = %v, want 149", parent.Content.Height)
	}
	if next.Content.Y != 174 {
		t.Errorf("following sibling Y = %v, want 174", next.Content.Y)
	}
}


// Stage 1253: percentage min-width is resolved against the containing block,
// while the promoted BFC's percentage margins use the resulting content width.
func TestLayoutDisplayContentsPromotedBFCPercentageMarginsAfterPercentageMinWidth(t *testing.T) {
	source := `<html><head><style>
		html, body { margin: 0; }
		.parent { box-sizing: border-box; width: 200px; min-width: 50%; padding-left: 20px; padding-right: 20px; margin-top: 10px; margin-bottom: 15px; }
		.contents { display: contents; padding: 900px; }
		.promoted { display: flow-root; margin-top: 10%; margin-bottom: 5%; }
		.grandchild { height: 10px; margin-top: 30px; margin-bottom: 40px; }
		.next { height: 10px; margin-top: 5px; }
	</style></head><body>
		<div class="parent"><div class="contents">
			<div style="display: contents"><div class="promoted"><div class="grandchild"></div></div></div>
		</div></div>
		<div class="next"></div>
	</body></html>`
	doc, err := parseDocument(strings.NewReader(source))
	if err != nil { t.Fatal(err) }
	boxes, err := doc.Layout(800, 600)
	if err != nil { t.Fatal(err) }
	body := boxes[0].Children[0]
	parent, next := body.Children[0], body.Children[1]
	if len(parent.Children) != 1 || len(parent.Children[0].Children) != 1 {
		t.Fatalf("unexpected promoted BFC layout tree: %+v", parent.Children)
	}
	promoted := parent.Children[0]
	grandchild := promoted.Children[0]
	if parent.Content.Width != 360 {
		t.Errorf("parent content width = %v, want 360 after 50%% min-width resolves against 800px containing block", parent.Content.Width)
	}
	if promoted.MarginTop != 36 || promoted.MarginBottom != 18 {
		t.Errorf("promoted BFC percentage margins = (%v,%v), want (36,18) from used 360px content width", promoted.MarginTop, promoted.MarginBottom)
	}
	if grandchild.Content.Y != 76 {
		t.Errorf("grandchild content Y = %v, want 76", grandchild.Content.Y)
	}
	if parent.Content.Height != 134 {
		t.Errorf("parent content height = %v, want 134", parent.Content.Height)
	}
	if next.Content.Y != 159 {
		t.Errorf("following sibling Y = %v, want 159", next.Content.Y)
	}
}


// Stage 1254: percentage max-width resolves against the containing block;
// promoted BFC percentage margins then use the clamped content-box width.
func TestLayoutDisplayContentsPromotedBFCPercentageMarginsAfterPercentageMaxWidth(t *testing.T) {
	source := `<html><head><style>
		html, body { margin: 0; }
		.parent { box-sizing: border-box; width: 600px; max-width: 50%; padding-left: 20px; padding-right: 20px; margin-top: 10px; margin-bottom: 15px; }
		.contents { display: contents; padding: 900px; }
		.promoted { display: flow-root; margin-top: 10%; margin-bottom: 5%; }
		.grandchild { height: 10px; margin-top: 30px; margin-bottom: 40px; }
		.next { height: 10px; margin-top: 5px; }
	</style></head><body>
		<div class="parent"><div class="contents">
			<div style="display: contents"><div class="promoted"><div class="grandchild"></div></div></div>
		</div></div>
		<div class="next"></div>
	</body></html>`
	doc, err := parseDocument(strings.NewReader(source))
	if err != nil { t.Fatal(err) }
	boxes, err := doc.Layout(800, 600)
	if err != nil { t.Fatal(err) }
	body := boxes[0].Children[0]
	parent, next := body.Children[0], body.Children[1]
	if len(parent.Children) != 1 || len(parent.Children[0].Children) != 1 {
		t.Fatalf("unexpected promoted BFC layout tree: %+v", parent.Children)
	}
	promoted := parent.Children[0]
	grandchild := promoted.Children[0]
	if parent.Content.Width != 360 {
		t.Errorf("parent content width = %v, want 360 after 50%% max-width resolves to a 400px border box", parent.Content.Width)
	}
	if promoted.MarginTop != 36 || promoted.MarginBottom != 18 {
		t.Errorf("promoted BFC percentage margins = (%v,%v), want (36,18) from clamped 360px content width", promoted.MarginTop, promoted.MarginBottom)
	}
	if grandchild.Content.Y != 76 {
		t.Errorf("grandchild content Y = %v, want 76", grandchild.Content.Y)
	}
	if parent.Content.Height != 134 {
		t.Errorf("parent content height = %v, want 134", parent.Content.Height)
	}
	if next.Content.Y != 159 {
		t.Errorf("following sibling Y = %v, want 159", next.Content.Y)
	}
}


// Stage 1255: percentage min-width and max-width are both resolved against
// the containing block; when min-width is larger, it determines the used size.
func TestLayoutDisplayContentsPromotedBFCPercentageMinWidthOverridesMaxWidth(t *testing.T) {
	source := `<html><head><style>
		html, body { margin: 0; }
		.parent { box-sizing: border-box; width: 200px; min-width: 60%; max-width: 50%; padding-left: 20px; padding-right: 20px; margin-top: 10px; margin-bottom: 15px; }
		.contents { display: contents; padding: 900px; }
		.promoted { display: flow-root; margin-top: 10%; margin-bottom: 5%; }
		.grandchild { height: 10px; margin-top: 30px; margin-bottom: 40px; }
		.next { height: 10px; margin-top: 5px; }
	</style></head><body>
		<div class="parent"><div class="contents">
			<div style="display: contents"><div class="promoted"><div class="grandchild"></div></div></div>
		</div></div>
		<div class="next"></div>
	</body></html>`
	doc, err := parseDocument(strings.NewReader(source))
	if err != nil { t.Fatal(err) }
	boxes, err := doc.Layout(800, 600)
	if err != nil { t.Fatal(err) }
	body := boxes[0].Children[0]
	parent, next := body.Children[0], body.Children[1]
	if len(parent.Children) != 1 || len(parent.Children[0].Children) != 1 {
		t.Fatalf("unexpected promoted BFC layout tree: %+v", parent.Children)
	}
	promoted := parent.Children[0]
	grandchild := promoted.Children[0]
	if parent.Content.Width != 440 {
		t.Errorf("parent content width = %v, want 440 because 60%% min-width overrides 50%% max-width", parent.Content.Width)
	}
	if promoted.MarginTop != 44 || promoted.MarginBottom != 22 {
		t.Errorf("promoted BFC percentage margins = (%v,%v), want (44,22) from final 440px content width", promoted.MarginTop, promoted.MarginBottom)
	}
	if grandchild.Content.Y != 84 {
		t.Errorf("grandchild content Y = %v, want 84", grandchild.Content.Y)
	}
	if parent.Content.Height != 146 {
		t.Errorf("parent content height = %v, want 146", parent.Content.Height)
	}
	if next.Content.Y != 171 {
		t.Errorf("following sibling Y = %v, want 171", next.Content.Y)
	}
}


// Stage 1256: after max-width clamps an auto-width promoted BFC, horizontal
// auto margins must absorb the remaining space and center the used-width box.
func TestLayoutDisplayContentsPromotedBFCMaxWidthCentersAutoWidthWithAutoMargins(t *testing.T) {
	source := `<html><head><style>
		html, body { margin: 0; }
		.parent { width: 800px; margin-top: 10px; margin-bottom: 15px; }
		.contents { display: contents; padding: 900px; }
		.promoted { display: flow-root; max-width: 50%; margin: 10% auto 5%; }
		.grandchild { height: 10px; margin-top: 30px; margin-bottom: 40px; }
		.next { height: 10px; margin-top: 5px; }
	</style></head><body>
		<div class="parent"><div class="contents">
			<div style="display: contents"><div class="promoted"><div class="grandchild"></div></div></div>
		</div></div>
		<div class="next"></div>
	</body></html>`
	doc, err := parseDocument(strings.NewReader(source))
	if err != nil { t.Fatal(err) }
	boxes, err := doc.Layout(800, 600)
	if err != nil { t.Fatal(err) }
	body := boxes[0].Children[0]
	parent, next := body.Children[0], body.Children[1]
	if len(parent.Children) != 1 || len(parent.Children[0].Children) != 1 {
		t.Fatalf("unexpected promoted BFC layout tree: %+v", parent.Children)
	}
	promoted := parent.Children[0]
	grandchild := promoted.Children[0]
	if promoted.Content.Width != 400 {
		t.Errorf("promoted BFC content width = %v, want 400 after 50%% max-width", promoted.Content.Width)
	}
	if promoted.MarginLeft != 200 || promoted.MarginRight != 200 {
		t.Errorf("promoted BFC horizontal auto margins = (%v,%v), want (200,200)", promoted.MarginLeft, promoted.MarginRight)
	}
	if promoted.Content.X != 200 {
		t.Errorf("promoted BFC content X = %v, want 200 (centered in 800px parent)", promoted.Content.X)
	}
	if promoted.MarginTop != 80 || promoted.MarginBottom != 40 {
		t.Errorf("promoted BFC vertical percentage margins = (%v,%v), want (80,40) from 800px containing block", promoted.MarginTop, promoted.MarginBottom)
	}
	if grandchild.Content.Y != 120 {
		t.Errorf("grandchild content Y = %v, want 120", grandchild.Content.Y)
	}
	if parent.Content.Height != 200 {
		t.Errorf("parent content height = %v, want 200", parent.Content.Height)
	}
	if next.Content.Y != 225 {
		t.Errorf("following sibling Y = %v, want 225", next.Content.Y)
	}
}


// Stage 1257: min-width may force an auto-width promoted BFC to overflow.
// Its horizontal auto margins remain zero rather than becoming negative.
func TestLayoutDisplayContentsPromotedBFCMinWidthOverflowKeepsAutoMarginsZero(t *testing.T) {
	source := `<html><head><style>
		html, body { margin: 0; }
		.parent { width: 800px; margin-top: 10px; margin-bottom: 15px; }
		.contents { display: contents; padding: 900px; }
		.promoted { display: flow-root; min-width: 120%; margin: 10% auto 5%; }
		.grandchild { height: 10px; margin-top: 30px; margin-bottom: 40px; }
		.next { height: 10px; margin-top: 5px; }
	</style></head><body>
		<div class="parent"><div class="contents">
			<div style="display: contents"><div class="promoted"><div class="grandchild"></div></div></div>
		</div></div>
		<div class="next"></div>
	</body></html>`
	doc, err := parseDocument(strings.NewReader(source))
	if err != nil { t.Fatal(err) }
	boxes, err := doc.Layout(800, 600)
	if err != nil { t.Fatal(err) }
	body := boxes[0].Children[0]
	parent, next := body.Children[0], body.Children[1]
	if len(parent.Children) != 1 || len(parent.Children[0].Children) != 1 {
		t.Fatalf("unexpected promoted BFC layout tree: %+v", parent.Children)
	}
	promoted := parent.Children[0]
	grandchild := promoted.Children[0]
	if promoted.Content.Width != 960 {
		t.Errorf("promoted BFC content width = %v, want 960 after 120%% min-width", promoted.Content.Width)
	}
	if promoted.MarginLeft != 0 || promoted.MarginRight != 0 {
		t.Errorf("promoted BFC horizontal auto margins = (%v,%v), want (0,0) while min-width overflows", promoted.MarginLeft, promoted.MarginRight)
	}
	if promoted.Content.X != 0 {
		t.Errorf("promoted BFC content X = %v, want 0 when auto margins remain zero", promoted.Content.X)
	}
	if promoted.MarginTop != 80 || promoted.MarginBottom != 40 {
		t.Errorf("promoted BFC vertical percentage margins = (%v,%v), want (80,40) from 800px containing block", promoted.MarginTop, promoted.MarginBottom)
	}
	if grandchild.Content.Y != 120 {
		t.Errorf("grandchild content Y = %v, want 120", grandchild.Content.Y)
	}
	if parent.Content.Height != 200 {
		t.Errorf("parent content height = %v, want 200", parent.Content.Height)
	}
	if next.Content.Y != 225 {
		t.Errorf("following sibling Y = %v, want 225", next.Content.Y)
	}
}


// Stage 1258: min-width overflow must not be assigned to a single auto margin.
func TestLayoutMinWidthOverflowKeepsIndividualAutoMarginsZero(t *testing.T) {
	source := `<html><head><style>
		html, body { margin: 0; }
		.parent { width: 800px; }
		.rtl-parent { width: 800px; direction: rtl; }
		.left-auto { display: flow-root; min-width: 120%; margin-left: auto; margin-right: 12px; height: 10px; }
		.right-auto { display: flow-root; min-width: 120%; margin-left: 12px; margin-right: auto; height: 10px; }
		.both-auto-rtl { display: flow-root; min-width: 120%; margin-left: auto; margin-right: auto; height: 10px; }
	</style></head><body><div class="parent">
		<div class="left-auto"></div>
		<div class="right-auto"></div>
		</div><div class="rtl-parent"><div class="both-auto-rtl"></div></div></body></html>`
	doc, err := parseDocument(strings.NewReader(source))
	if err != nil { t.Fatal(err) }
	boxes, err := doc.Layout(800, 600)
	if err != nil { t.Fatal(err) }
	if len(boxes) != 1 || len(boxes[0].Children) != 1 {
		t.Fatalf("unexpected document/body layout tree: %+v", boxes)
	}
	body := boxes[0].Children[0]
	if len(body.Children) != 2 || len(body.Children[0].Children) != 2 || len(body.Children[1].Children) != 1 {
		t.Fatalf("unexpected LTR/RTL parent layout tree: %+v", body.Children)
	}
	children := []*LayoutBox{body.Children[0].Children[0], body.Children[0].Children[1], body.Children[1].Children[0]}
	cases := []struct {
		name string
		left, right, x float64
	}{
		{name: "left auto with fixed right", left: 0, right: 12, x: 0},
		{name: "right auto with fixed left", left: 12, right: 0, x: 12},
		{name: "both auto in RTL", left: 0, right: 0, x: 0},
	}
	for i, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			box := children[i]
			if box.Content.Width != 960 {
				t.Errorf("used content width = %v, want 960", box.Content.Width)
			}
			if box.MarginLeft != tc.left || box.MarginRight != tc.right {
				t.Errorf("used horizontal margins = (%v,%v), want (%v,%v)", box.MarginLeft, box.MarginRight, tc.left, tc.right)
			}
			if box.Content.X != tc.x {
				t.Errorf("content X = %v, want %v", box.Content.X, tc.x)
			}
		})
	}
}


// Stage 1259: border-box min-width overflow keeps auto margins at zero after converting the min-width constraint to the content-box dimension.
func TestLayoutBorderBoxMinWidthOverflowKeepsAutoMarginsZero(t *testing.T) {
	source := `<html><head><style>
		html, body { margin: 0; }
		.parent { width: 800px; }
		.border-box-auto { display: flow-root; box-sizing: border-box; min-width: 120%; padding-left: 10px; padding-right: 10px; border-left: 2px solid; border-right: 2px solid; margin-left: auto; margin-right: auto; height: 10px; }
		.border-box-fixed-left { display: flow-root; box-sizing: border-box; min-width: 120%; padding-left: 10px; padding-right: 10px; border-left: 2px solid; border-right: 2px solid; margin-left: -15px; margin-right: auto; height: 10px; }
	</style></head><body><div class="parent">
		<div class="border-box-auto"></div>
		<div class="border-box-fixed-left"></div>
	</div></body></html>`
	doc, err := parseDocument(strings.NewReader(source))
	if err != nil { t.Fatal(err) }
	boxes, err := doc.Layout(800, 600)
	if err != nil { t.Fatal(err) }
	if len(boxes) != 1 || len(boxes[0].Children) != 1 || len(boxes[0].Children[0].Children) != 1 {
		t.Fatalf("unexpected layout structure: %+v", boxes)
	}
	children := boxes[0].Children[0].Children[0].Children
	if len(children) != 2 { t.Fatalf("child count = %d, want 2", len(children)) }
	cases := []struct { name string; left, right, x float64 }{
		{name: "paired auto margins", left: 0, right: 0, x: 12},
		{name: "negative fixed left and auto right", left: -15, right: 0, x: -3},
	}
	for i, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			box := children[i]
			if box.Content.Width != 936 { t.Errorf("content width = %v, want 936 (960px border-box min-width minus 24px edges)", box.Content.Width) }
			if box.MarginLeft != tc.left || box.MarginRight != tc.right { t.Errorf("horizontal margins = (%v,%v), want (%v,%v)", box.MarginLeft, box.MarginRight, tc.left, tc.right) }
			if box.Content.X != tc.x { t.Errorf("content X = %v, want %v", box.Content.X, tc.x) }
			if box.PaddingLeft != 10 || box.PaddingRight != 10 || box.BorderLeft != 2 || box.BorderRight != 2 { t.Errorf("border-box edges changed: padding=(%v,%v), border=(%v,%v)", box.PaddingLeft, box.PaddingRight, box.BorderLeft, box.BorderRight) }
		})
	}
}


// Stage 1260: auto-width border-box blocks recenter after max-width clamps the used width.
func TestLayoutBorderBoxAutoWidthMaxWidthCentersAutoMargins(t *testing.T) {
	source := `<html><head><style>
		html, body { margin: 0; }
		.parent { width: 800px; }
		.box { display: flow-root; box-sizing: border-box; max-width: 50%; padding-left: 10px; padding-right: 10px; border-left: 2px solid; border-right: 2px solid; margin-left: auto; margin-right: auto; height: 10px; }
	</style></head><body><div class="parent"><div class="box"></div></div></body></html>`
	doc, err := parseDocument(strings.NewReader(source))
	if err != nil { t.Fatal(err) }
	boxes, err := doc.Layout(800, 600)
	if err != nil { t.Fatal(err) }
	if len(boxes) != 1 || len(boxes[0].Children) != 1 || len(boxes[0].Children[0].Children) != 1 || len(boxes[0].Children[0].Children[0].Children) != 1 {
		t.Fatalf("unexpected layout structure: %+v", boxes)
	}
	box := boxes[0].Children[0].Children[0].Children[0]
	if box.Content.Width != 376 {
		t.Errorf("content width = %v, want 376 (400px border-box max-width minus 24px edges)", box.Content.Width)
	}
	if box.MarginLeft != 200 || box.MarginRight != 200 {
		t.Errorf("horizontal auto margins = (%v,%v), want (200,200)", box.MarginLeft, box.MarginRight)
	}
	if box.Content.X != 212 {
		t.Errorf("content X = %v, want 212 (200px margin + 12px border/padding)", box.Content.X)
	}
	if box.PaddingLeft != 10 || box.PaddingRight != 10 || box.BorderLeft != 2 || box.BorderRight != 2 {
		t.Errorf("box edges changed: padding=(%v,%v), border=(%v,%v)", box.PaddingLeft, box.PaddingRight, box.BorderLeft, box.BorderRight)
	}
}


// Stage 1261: percentage min-width wins over max-width for border-box sizing,
// and RTL distributes negative free space to the direction-sensitive auto margin.
func TestLayoutPercentageBorderBoxMinOverMaxAndRTLAutoMargins(t *testing.T) {
	source := `<html><head><style>
		html, body { margin: 0; }
		.parent { width: 800px; }
		.min-over-max { display: flow-root; box-sizing: border-box; width: 100px; min-width: 50%; max-width: 25%; padding-left: 10px; padding-right: 10px; border-left: 2px solid; border-right: 2px solid; margin-left: auto; margin-right: auto; height: 10px; }
		.rtl-parent { width: 800px; direction: rtl; }
		.rtl-both-auto { display: flow-root; width: 120%; margin-left: auto; margin-right: auto; height: 10px; }
		.rtl-left-auto { display: flow-root; width: 120%; margin-left: auto; margin-right: 10px; height: 10px; }
	</style></head><body><div class="parent"><div class="min-over-max"></div></div><div class="rtl-parent"><div class="rtl-both-auto"></div><div class="rtl-left-auto"></div></div></body></html>`
	doc, err := parseDocument(strings.NewReader(source))
	if err != nil { t.Fatal(err) }
	boxes, err := doc.Layout(800, 600)
	if err != nil { t.Fatal(err) }
	if len(boxes) != 1 || len(boxes[0].Children) != 1 {
		t.Fatalf("unexpected document/body layout: %+v", boxes)
	}
	body := boxes[0].Children[0]
	if len(body.Children) != 2 || len(body.Children[0].Children) != 1 || len(body.Children[1].Children) != 2 {
		t.Fatalf("unexpected parent layout: %+v", body.Children)
	}
	minOverMax := body.Children[0].Children[0]
	if minOverMax.Content.Width != 376 || minOverMax.MarginLeft != 200 || minOverMax.MarginRight != 200 || minOverMax.Content.X != 212 {
		t.Errorf("percentage border-box min-over-max geometry = width:%v margins:(%v,%v) x:%v, want width:376 margins:(200,200) x:212", minOverMax.Content.Width, minOverMax.MarginLeft, minOverMax.MarginRight, minOverMax.Content.X)
	}
	for _, tc := range []struct { name string; box *LayoutBox; left, right, x float64 }{
		{name: "paired auto margins in RTL", box: body.Children[1].Children[0], left: -160, right: 0, x: -160},
		{name: "left auto margin with fixed right margin in RTL", box: body.Children[1].Children[1], left: -170, right: 10, x: -170},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if tc.box.Content.Width != 960 { t.Errorf("content width = %v, want 960", tc.box.Content.Width) }
			if tc.box.MarginLeft != tc.left || tc.box.MarginRight != tc.right { t.Errorf("horizontal margins = (%v,%v), want (%v,%v)", tc.box.MarginLeft, tc.box.MarginRight, tc.left, tc.right) }
			if tc.box.Content.X != tc.x { t.Errorf("content X = %v, want %v", tc.box.Content.X, tc.x) }
		})
	}
}


// Stage 1262: percentage width constraints resolve against the immediate
// containing block through nested BFCs and flattened display:contents wrappers.
func TestLayoutNestedBFCAndDisplayContentsPercentageWidthReference(t *testing.T) {
	source := `<html><head><style>
		html, body { margin: 0; }
		.outer { display: flow-root; width: 800px; }
		.middle { display: flow-root; width: 50%; }
		.inner { display: flow-root; width: 50%; }
		.nested-target { display: flow-root; width: 25%; min-width: 75%; max-width: 60%; height: 10px; }
		.contents-parent { display: flow-root; width: 800px; }
		.contents-wrapper { display: contents; padding: 999px; }
		.contents-nested { display: contents; margin: 999px; }
		.promoted-target { display: flow-root; width: 25%; min-width: 75%; max-width: 50%; height: 10px; }
	</style></head><body>
		<div class="outer"><div class="middle"><div class="inner"><div class="nested-target"></div></div></div></div>
		<div class="contents-parent"><div class="contents-wrapper"><div class="contents-nested"><div class="promoted-target"></div></div></div></div>
	</body></html>`
	doc, err := parseDocument(strings.NewReader(source))
	if err != nil { t.Fatal(err) }
	boxes, err := doc.Layout(800, 600)
	if err != nil { t.Fatal(err) }
	if len(boxes) != 1 || len(boxes[0].Children) != 1 || len(boxes[0].Children[0].Children) != 2 {
		t.Fatalf("unexpected document/body layout: %+v", boxes)
	}
	body := boxes[0].Children[0]
	nested := body.Children[0]
	if len(nested.Children) != 1 || len(nested.Children[0].Children) != 1 || len(nested.Children[0].Children[0].Children) != 1 {
		t.Fatalf("unexpected nested BFC tree: %+v", nested)
	}
	nestedTarget := nested.Children[0].Children[0].Children[0]
	// 800 -> 400 -> 200px containing blocks. The target's 75% minimum
	// (150px) overrides its 60% maximum (120px), both against 200px.
	if nestedTarget.Content.Width != 150 || nestedTarget.Content.X != 0 {
		t.Errorf("nested BFC target width/x = (%v,%v), want (150,0)", nestedTarget.Content.Width, nestedTarget.Content.X)
	}
	contentsParent := body.Children[1]
	if len(contentsParent.Children) != 1 {
		t.Fatalf("display:contents should promote one target box, got %d", len(contentsParent.Children))
	}
	promoted := contentsParent.Children[0]
	// The contents wrappers generate no boxes and do not become containing
	// blocks: the promoted child's 75% min-width is 600px of 800px.
	if promoted.Content.Width != 600 || promoted.Content.X != 0 {
		t.Errorf("display:contents promoted target width/x = (%v,%v), want (600,0)", promoted.Content.Width, promoted.Content.X)
	}
}


// Stage 1263: percentage width constraints use the final content width of
// constrained border-box BFC ancestors as the containing-block reference.
func TestLayoutNestedBorderBoxBFCUsesFinalContentWidthForPercentages(t *testing.T) {
	source := `<html><head><style>
		html, body { margin: 0; }
		.outer { display: flow-root; box-sizing: border-box; width: 1000px; max-width: 75%; padding-left: 20px; padding-right: 20px; border-left: 2px solid; border-right: 2px solid; }
		.middle { display: flow-root; box-sizing: border-box; width: 50%; padding-left: 10px; padding-right: 10px; border-left: 2px solid; border-right: 2px solid; }
		.target { display: flow-root; box-sizing: border-box; width: 50%; min-width: 75%; max-width: 60%; padding-left: 10px; padding-right: 10px; border-left: 2px solid; border-right: 2px solid; height: 10px; }
	</style></head><body><div class="outer"><div class="middle"><div class="target"></div></div></div></body></html>`
	doc, err := parseDocument(strings.NewReader(source))
	if err != nil { t.Fatal(err) }
	boxes, err := doc.Layout(800, 600)
	if err != nil { t.Fatal(err) }
	if len(boxes) != 1 || len(boxes[0].Children) != 1 || len(boxes[0].Children[0].Children) != 1 || len(boxes[0].Children[0].Children[0].Children) != 1 {
		t.Fatalf("unexpected nested border-box BFC layout: %+v", boxes)
	}
	outer := boxes[0].Children[0].Children[0]
	middle := outer.Children[0]
	target := middle.Children[0]
	// Outer border-box max-width is 600px; subtracting 44px edges leaves
	// 556px content. Middle is 50% of 556 = 278px border-box, leaving
	// 254px content after its 24px edges. Target min-width is 75% of
	// 254 = 190.5px border-box, leaving 166.5px content after 24px edges.
	if outer.Content.Width != 556 { t.Errorf("outer content width = %v, want 556", outer.Content.Width) }
	if middle.Content.Width != 254 { t.Errorf("middle content width = %v, want 254", middle.Content.Width) }
	if target.Content.Width != 166.5 { t.Errorf("target content width = %v, want 166.5", target.Content.Width) }
	if target.PaddingLeft != 10 || target.PaddingRight != 10 || target.BorderLeft != 2 || target.BorderRight != 2 {
		t.Errorf("target edges changed: padding=(%v,%v), border=(%v,%v)", target.PaddingLeft, target.PaddingRight, target.BorderLeft, target.BorderRight)
	}
}

// Stage 1263: overflow establishes a BFC without changing the containing
// block's content-box percentage reference for descendant width constraints.
func TestLayoutOverflowBFCPercentageMinMaxUsesContentWidth(t *testing.T) {
	source := `<html><head><style>
		html, body { margin: 0; }
		.parent { display: flow-root; width: 800px; padding-left: 20px; padding-right: 20px; border-left: 2px solid; border-right: 2px solid; }
		.scroller { overflow: hidden; box-sizing: border-box; width: 50%; padding-left: 10px; padding-right: 10px; border-left: 2px solid; border-right: 2px solid; }
		.target { display: flow-root; box-sizing: border-box; width: 20%; min-width: 75%; max-width: 60%; padding-left: 10px; padding-right: 10px; border-left: 2px solid; border-right: 2px solid; height: 10px; }
	</style></head><body><div class="parent"><div class="scroller"><div class="target"></div></div></div></body></html>`
	doc, err := parseDocument(strings.NewReader(source))
	if err != nil { t.Fatal(err) }
	boxes, err := doc.Layout(800, 600)
	if err != nil { t.Fatal(err) }
	if len(boxes) != 1 || len(boxes[0].Children) != 1 || len(boxes[0].Children[0].Children) != 1 || len(boxes[0].Children[0].Children[0].Children) != 1 {
		t.Fatalf("unexpected overflow BFC layout: %+v", boxes)
	}
	parent := boxes[0].Children[0].Children[0]
	scroller := parent.Children[0]
	target := scroller.Children[0]
	// Parent content width is 800px. Scroller border-box width is 400px,
	// so its content width is 376px. Target min-width is 75% of 376
	// (282px border-box), less 24px edges = 258px content.
	if parent.Content.Width != 800 { t.Errorf("parent content width = %v, want 800", parent.Content.Width) }
	if scroller.Content.Width != 376 { t.Errorf("overflow BFC content width = %v, want 376", scroller.Content.Width) }
	if target.Content.Width != 258 { t.Errorf("overflow BFC descendant content width = %v, want 258", target.Content.Width) }
}


// Stage 1264: percentage margins resolve against the containing block's
// content width even when the block itself is a constrained border-box BFC.
func TestLayoutNestedBFCPercentageMarginsUseContainingBlockContentWidth(t *testing.T) {
	source := `<html><head><style>
		html, body { margin: 0; }
		.outer { display: flow-root; box-sizing: border-box; width: 1000px; max-width: 75%; padding-left: 20px; padding-right: 20px; border-left: 2px solid; border-right: 2px solid; }
		.middle { display: flow-root; width: 50%; }
		.target { display: flow-root; width: auto; margin-left: 10%; margin-right: 5%; margin-top: 10%; margin-bottom: 5%; height: 10px; }
	</style></head><body><div class="outer"><div class="middle"><div class="target"></div></div></div></body></html>`
	doc, err := parseDocument(strings.NewReader(source))
	if err != nil { t.Fatal(err) }
	boxes, err := doc.Layout(800, 600)
	if err != nil { t.Fatal(err) }
	if len(boxes) != 1 || len(boxes[0].Children) != 1 || len(boxes[0].Children[0].Children) != 1 || len(boxes[0].Children[0].Children[0].Children) != 1 {
		t.Fatalf("unexpected nested percentage-margin layout: %+v", boxes)
	}
	outer := boxes[0].Children[0].Children[0]
	middle := outer.Children[0]
	target := middle.Children[0]
	// Outer content is 556px; middle width is 278px. All four target
	// percentage margins use that 278px containing-block inline size.
	const epsilon = 1e-9
	if math.Abs(middle.Content.Width-278) > epsilon { t.Errorf("middle content width = %v, want 278", middle.Content.Width) }
	if math.Abs(target.MarginLeft-27.8) > epsilon || math.Abs(target.MarginRight-13.9) > epsilon ||
		math.Abs(target.MarginTop-27.8) > epsilon || math.Abs(target.MarginBottom-13.9) > epsilon {
		t.Errorf("target percentage margins = (%v,%v,%v,%v), want (27.8,13.9,27.8,13.9)", target.MarginLeft, target.MarginRight, target.MarginTop, target.MarginBottom)
	}
	if math.Abs(target.Content.Width-236.3) > epsilon { t.Errorf("target auto content width = %v, want 236.3", target.Content.Width) }
	if math.Abs(target.Content.X-(middle.Content.X+27.8)) > epsilon { t.Errorf("target content X = %v, want %v", target.Content.X, middle.Content.X+27.8) }
}

// Stage 1264: display:contents promotion must preserve the real containing
// block as the percentage-margin reference for the promoted block.
func TestLayoutDisplayContentsPromotedPercentageMarginsUseRealContainingBlock(t *testing.T) {
	source := `<html><head><style>
		html, body { margin: 0; }
		.parent { display: flow-root; width: 800px; }
		.wrapper { display: contents; padding: 999px; margin: 999px; }
		.nested { display: contents; border: 99px solid; }
		.promoted { display: flow-root; width: auto; margin-left: 10%; margin-right: 5%; margin-top: 10%; margin-bottom: 5%; height: 10px; }
	</style></head><body><div class="parent"><div class="wrapper"><div class="nested"><div class="promoted"></div></div></div></div></body></html>`
	doc, err := parseDocument(strings.NewReader(source))
	if err != nil { t.Fatal(err) }
	boxes, err := doc.Layout(800, 600)
	if err != nil { t.Fatal(err) }
	if len(boxes) != 1 || len(boxes[0].Children) != 1 || len(boxes[0].Children[0].Children) != 1 {
		t.Fatalf("unexpected display:contents percentage-margin layout: %+v", boxes)
	}
	parent := boxes[0].Children[0].Children[0]
	if len(parent.Children) != 1 { t.Fatalf("display:contents should promote one child, got %d", len(parent.Children)) }
	promoted := parent.Children[0]
	// Both contents wrappers disappear. Percentage margins use the actual
	// 800px parent content width, not either wrapper's nonexistent box.
	if promoted.MarginLeft != 80 || promoted.MarginRight != 40 || promoted.MarginTop != 80 || promoted.MarginBottom != 40 {
		t.Errorf("promoted percentage margins = (%v,%v,%v,%v), want (80,40,80,40)", promoted.MarginLeft, promoted.MarginRight, promoted.MarginTop, promoted.MarginBottom)
	}
	if promoted.Content.Width != 680 || promoted.Content.X != 80 {
		t.Errorf("promoted geometry = width:%v x:%v, want width:680 x:80", promoted.Content.Width, promoted.Content.X)
	}
}


// Stage 1265: percentage min-width overrides max-width while negative
// percentage margins remain part of the final horizontal constraint equation.
func TestLayoutNegativePercentageMarginsWithMinOverMaxWidth(t *testing.T) {
	source := `<html><head><style>
		html, body { margin: 0; }
		.parent { display: flow-root; width: 800px; }
		.content-box { display: flow-root; width: 20%; min-width: 75%; max-width: 60%; margin-left: -10%; margin-right: 5%; height: 10px; }
		.border-box { display: flow-root; box-sizing: border-box; width: 20%; min-width: 75%; max-width: 60%; padding-left: 10px; padding-right: 10px; border-left: 2px solid; border-right: 2px solid; margin-left: -10%; margin-right: 5%; height: 10px; }
	</style></head><body><div class="parent"><div class="content-box"></div><div class="border-box"></div></div></body></html>`
	doc, err := parseDocument(strings.NewReader(source))
	if err != nil { t.Fatal(err) }
	boxes, err := doc.Layout(800, 600)
	if err != nil { t.Fatal(err) }
	if len(boxes) != 1 || len(boxes[0].Children) != 1 || len(boxes[0].Children[0].Children) != 1 || len(boxes[0].Children[0].Children[0].Children) != 2 {
		t.Fatalf("unexpected negative-margin min/max layout: %+v", boxes)
	}
	children := boxes[0].Children[0].Children[0].Children
	contentBox, borderBox := children[0], children[1]
	// For the content-box child, min-width 75% (600px) overrides max-width
	// 60% (480px). The negative left margin contributes -80px; the fixed
	// right margin is adjusted from 40px to 280px by the LTR equation.
	if contentBox.Content.Width != 600 || contentBox.MarginLeft != -80 || contentBox.MarginRight != 280 || contentBox.Content.X != -80 {
		t.Errorf("content-box geometry = width:%v margins:(%v,%v) x:%v, want width:600 margins:(-80,280) x:-80", contentBox.Content.Width, contentBox.MarginLeft, contentBox.MarginRight, contentBox.Content.X)
	}
	// Border-box constraints subtract 24px of horizontal edges: min-width
	// yields 576px content. The same margins apply; the 12px left edge moves
	// the content origin to -68px.
	if borderBox.Content.Width != 576 || borderBox.MarginLeft != -80 || borderBox.MarginRight != 280 || borderBox.Content.X != -68 {
		t.Errorf("border-box geometry = width:%v margins:(%v,%v) x:%v, want width:576 margins:(-80,280) x:-68", borderBox.Content.Width, borderBox.MarginLeft, borderBox.MarginRight, borderBox.Content.X)
	}
	if borderBox.PaddingLeft != 10 || borderBox.PaddingRight != 10 || borderBox.BorderLeft != 2 || borderBox.BorderRight != 2 {
		t.Errorf("border-box edges changed: padding=(%v,%v), border=(%v,%v)", borderBox.PaddingLeft, borderBox.PaddingRight, borderBox.BorderLeft, borderBox.BorderRight)
	}
}

// Stage 1265: a negative percentage margin and a single auto margin must
// preserve the direction-sensitive negative-free-space allocation after min-width.
func TestLayoutRTLNegativePercentageMarginWithMinWidthAndAutoMargin(t *testing.T) {
	source := `<html><head><style>
		html, body { margin: 0; }
		.parent { display: flow-root; width: 400px; direction: rtl; }
		.child { display: flow-root; width: 50%; min-width: 125%; margin-left: -10%; margin-right: auto; height: 10px; }
	</style></head><body><div class="parent"><div class="child"></div></div></body></html>`
	doc, err := parseDocument(strings.NewReader(source))
	if err != nil { t.Fatal(err) }
	boxes, err := doc.Layout(800, 600)
	if err != nil { t.Fatal(err) }
	if len(boxes) != 1 || len(boxes[0].Children) != 1 || len(boxes[0].Children[0].Children) != 1 || len(boxes[0].Children[0].Children[0].Children) != 1 {
		t.Fatalf("unexpected RTL negative-margin layout: %+v", boxes)
	}
	child := boxes[0].Children[0].Children[0].Children[0]
	// min-width is 500px; negative left margin is -40px. The right auto
	// margin absorbs the remaining -60px free space in the RTL equation.
	if child.Content.Width != 500 || child.MarginLeft != -40 || child.MarginRight != -60 || child.Content.X != -40 {
		t.Errorf("RTL geometry = width:%v margins:(%v,%v) x:%v, want width:500 margins:(-40,-60) x:-40", child.Content.Width, child.MarginLeft, child.MarginRight, child.Content.X)
	}
}


// Stage 1266: negative vertical percentage margins and auto width must use
// the nested containing block's content width on both axes.
func TestLayoutNestedBFCNegativePercentageMarginsUseContentWidth(t *testing.T) {
	source := `<html><head><style>
		html, body { margin: 0; }
		.parent { display: flow-root; width: 800px; }
		.middle { display: flow-root; width: 50%; }
		.target { display: flow-root; width: auto; margin-left: -10%; margin-right: 5%; margin-top: -12.5%; margin-bottom: -10%; height: 10px; }
	</style></head><body><div class="parent"><div class="middle"><div class="target"></div></div></div></body></html>`
	doc, err := parseDocument(strings.NewReader(source))
	if err != nil { t.Fatal(err) }
	boxes, err := doc.Layout(800, 600)
	if err != nil { t.Fatal(err) }
	if len(boxes) != 1 || len(boxes[0].Children) != 1 ||
		len(boxes[0].Children[0].Children) != 1 ||
		len(boxes[0].Children[0].Children[0].Children) != 1 ||
		len(boxes[0].Children[0].Children[0].Children[0].Children) != 1 {
		t.Fatalf("unexpected nested negative-percentage-margin layout: %+v", boxes)
	}
	middle := boxes[0].Children[0].Children[0].Children[0]
	target := middle.Children[0]
	// The middle BFC has a 400px content width. Percentage margins on all
	// four sides use that inline-size reference, including negative vertical
	// margins. Auto width absorbs the signed horizontal margins.
	const epsilon = 1e-9
	if math.Abs(middle.Content.Width-400) > epsilon {
		t.Errorf("middle content width = %v, want 400", middle.Content.Width)
	}
	if math.Abs(target.MarginLeft+40) > epsilon || math.Abs(target.MarginRight-20) > epsilon ||
		math.Abs(target.MarginTop+50) > epsilon || math.Abs(target.MarginBottom+40) > epsilon {
		t.Errorf("target margins = (%v,%v,%v,%v), want (-40,20,-50,-40)",
			target.MarginLeft, target.MarginRight, target.MarginTop, target.MarginBottom)
	}
	if math.Abs(target.Content.Width-420) > epsilon ||
		math.Abs(target.Content.X-(middle.Content.X-40)) > epsilon {
		t.Errorf("target horizontal geometry = width:%v x:%v, want width:420 x:%v",
			target.Content.Width, target.Content.X, middle.Content.X-40)
	}
	if math.Abs(target.Content.Y-(middle.Content.Y-50)) > epsilon {
		t.Errorf("target content Y = %v, want %v", target.Content.Y, middle.Content.Y-50)
	}
}


// Stage 1267: nested containing-block percentages must remain the reference
// for min/max width constraints and border-box edge deductions.
func TestLayoutNestedBFCPercentageMarginsWithBorderBoxMinMaxWidth(t *testing.T) {
	source := `<html><head><style>
		html, body { margin: 0; }
		.outer { display: flow-root; width: 800px; }
		.middle { display: flow-root; width: 50%; }
		.target { display: flow-root; box-sizing: border-box; width: 50%; min-width: 75%; max-width: 60%; padding-left: 10px; padding-right: 10px; border-left: 2px solid; border-right: 2px solid; margin-left: -10%; margin-right: 5%; height: 10px; }
	</style></head><body><div class="outer"><div class="middle"><div class="target"></div></div></div></body></html>`
	doc, err := parseDocument(strings.NewReader(source))
	if err != nil { t.Fatal(err) }
	boxes, err := doc.Layout(800, 600)
	if err != nil { t.Fatal(err) }
	if len(boxes) != 1 || len(boxes[0].Children) != 1 ||
		len(boxes[0].Children[0].Children) != 1 ||
		len(boxes[0].Children[0].Children[0].Children) != 1 ||
		len(boxes[0].Children[0].Children[0].Children[0].Children) != 1 {
		t.Fatalf("unexpected nested border-box min/max layout: %+v", boxes)
	}
	middle := boxes[0].Children[0].Children[0].Children[0]
	target := middle.Children[0]
	// The 400px middle BFC supplies every percentage reference. min-width
	// (300px border-box) wins over max-width (240px); subtracting 24px of
	// padding and border leaves 276px content. The fixed margins then apply
	// the LTR over-constraint adjustment to the right margin.
	const epsilon = 1e-9
	if math.Abs(middle.Content.Width-400) > epsilon {
		t.Errorf("middle content width = %v, want 400", middle.Content.Width)
	}
	if math.Abs(target.Content.Width-276) > epsilon ||
		math.Abs(target.MarginLeft+40) > epsilon ||
		math.Abs(target.MarginRight-140) > epsilon ||
		math.Abs(target.Content.X-(middle.Content.X-28)) > epsilon {
		t.Errorf("target geometry = width:%v margins:(%v,%v) x:%v, want width:276 margins:(-40,140) x:%v",
			target.Content.Width, target.MarginLeft, target.MarginRight, target.Content.X, middle.Content.X-28)
	}
}


// Stage 1268: RTL over-constraint resolution must remain correct when a
// nested BFC child uses border-box percentage min/max sizing and signed margins.
func TestLayoutNestedBFCRTLBorderBoxMinMaxPercentageMargins(t *testing.T) {
	source := `<html><head><style>
		html, body { margin: 0; }
		.outer { display: flow-root; width: 800px; }
		.middle { display: flow-root; width: 50%; direction: rtl; }
		.target { display: flow-root; box-sizing: border-box; width: 50%; min-width: 75%; max-width: 60%; padding-left: 10px; padding-right: 10px; border-left: 2px solid; border-right: 2px solid; margin-left: -10%; margin-right: 5%; height: 10px; }
	</style></head><body><div class="outer"><div class="middle"><div class="target"></div></div></div></body></html>`
	doc, err := parseDocument(strings.NewReader(source))
	if err != nil { t.Fatal(err) }
	boxes, err := doc.Layout(800, 600)
	if err != nil { t.Fatal(err) }
	if len(boxes) != 1 || len(boxes[0].Children) != 1 ||
		len(boxes[0].Children[0].Children) != 1 ||
		len(boxes[0].Children[0].Children[0].Children) != 1 ||
		len(boxes[0].Children[0].Children[0].Children[0].Children) != 1 {
		t.Fatalf("unexpected nested RTL border-box layout: %+v", boxes)
	}
	middle := boxes[0].Children[0].Children[0].Children[0]
	target := middle.Children[0]
	// The 400px RTL containing block resolves the border-box min-width to
	// 300px (276px content after edges). The 120px negative-free-space
	// correction is assigned to the left margin in RTL, changing -40px to
	// 80px while preserving the right margin at 20px.
	const epsilon = 1e-9
	if math.Abs(middle.Content.Width-400) > epsilon {
		t.Errorf("middle content width = %v, want 400", middle.Content.Width)
	}
	if math.Abs(target.Content.Width-276) > epsilon ||
		math.Abs(target.MarginLeft-80) > epsilon ||
		math.Abs(target.MarginRight-20) > epsilon ||
		math.Abs(target.Content.X-(middle.Content.X+92)) > epsilon {
		t.Errorf("target RTL geometry = width:%v margins:(%v,%v) x:%v, want width:276 margins:(80,20) x:%v",
			target.Content.Width, target.MarginLeft, target.MarginRight, target.Content.X, middle.Content.X+92)
	}
}


// Stage 1269: percentage margins on descendants must use a nested BFC's
// final content width after its own percentage min/max-width constraints.
func TestLayoutNestedBFCPercentageMarginsUseConstrainedContentWidth(t *testing.T) {
	source := `<html><head><style>
		html, body { margin: 0; }
		.outer { display: flow-root; width: 800px; }
		.middle { display: flow-root; width: 25%; min-width: 75%; max-width: 50%; }
		.target { display: flow-root; width: auto; margin-left: 10%; margin-right: 5%; margin-top: 10%; margin-bottom: 5%; height: 10px; }
	</style></head><body><div class="outer"><div class="middle"><div class="target"></div></div></div></body></html>`
	doc, err := parseDocument(strings.NewReader(source))
	if err != nil { t.Fatal(err) }
	boxes, err := doc.Layout(800, 600)
	if err != nil { t.Fatal(err) }
	if len(boxes) != 1 || len(boxes[0].Children) != 1 ||
		len(boxes[0].Children[0].Children) != 1 ||
		len(boxes[0].Children[0].Children[0].Children) != 1 ||
		len(boxes[0].Children[0].Children[0].Children[0].Children) != 1 {
		t.Fatalf("unexpected constrained nested BFC layout: %+v", boxes)
	}
	middle := boxes[0].Children[0].Children[0].Children[0]
	target := middle.Children[0]
	// The middle BFC's 75% min-width (600px) overrides its 50% max-width
	// (400px). Descendant margins then resolve against the resulting 600px
	// content width, not the pre-constraint 200px specified width.
	const epsilon = 1e-9
	if math.Abs(middle.Content.Width-600) > epsilon {
		t.Errorf("middle content width = %v, want 600", middle.Content.Width)
	}
	if math.Abs(target.MarginLeft-60) > epsilon ||
		math.Abs(target.MarginRight-30) > epsilon ||
		math.Abs(target.MarginTop-60) > epsilon ||
		math.Abs(target.MarginBottom-30) > epsilon {
		t.Errorf("target margins = (%v,%v,%v,%v), want (60,30,60,30)",
			target.MarginLeft, target.MarginRight, target.MarginTop, target.MarginBottom)
	}
	if math.Abs(target.Content.Width-510) > epsilon ||
		math.Abs(target.Content.X-(middle.Content.X+60)) > epsilon ||
		math.Abs(target.Content.Y-(middle.Content.Y+60)) > epsilon {
		t.Errorf("target geometry = width:%v x:%v y:%v, want width:510 x:%v y:%v",
			target.Content.Width, target.Content.X, target.Content.Y, middle.Content.X+60, middle.Content.Y+60)
	}
}


// Stage 1270: min-height constrains an auto-height BFC but does not make
// that block's content height definite for descendant percentage heights.
func TestLayoutNestedBFCMinHeightDoesNotResolveDescendantPercentageHeight(t *testing.T) {
	source := `<html><head><style>
		html, body { margin: 0; }
		.outer { display: flow-root; height: 400px; }
		.middle { display: flow-root; min-height: 50%; }
		.target { display: flow-root; height: 50%; }
		.content { height: 40px; }
	</style></head><body><div class="outer"><div class="middle"><div class="target"><div class="content"></div></div></div></div></body></html>`
	doc, err := parseDocument(strings.NewReader(source))
	if err != nil { t.Fatal(err) }
	boxes, err := doc.Layout(800, 600)
	if err != nil { t.Fatal(err) }
	if len(boxes) != 1 || len(boxes[0].Children) != 1 ||
		len(boxes[0].Children[0].Children) != 1 ||
		len(boxes[0].Children[0].Children[0].Children) != 1 ||
		len(boxes[0].Children[0].Children[0].Children[0].Children) != 1 ||
		len(boxes[0].Children[0].Children[0].Children[0].Children[0].Children) != 1 {
		t.Fatalf("unexpected nested min-height percentage layout: %+v", boxes)
	}
	// Document.Layout returns the html box; body is its child, followed by
	// the three fixture divs (outer, middle, target).
	outer := boxes[0].Children[0].Children[0]
	middle := outer.Children[0]
	target := middle.Children[0]
	content := target.Children[0]
	// The outer 400px height is definite, so middle's 50% min-height is
	// 200px. However, min-height does not turn middle's auto height into a
	// definite height: target's 50% height remains auto and its 40px child
	// supplies its natural content height.
	const epsilon = 1e-9
	if math.Abs(outer.Content.Height-400) > epsilon ||
		math.Abs(middle.Content.Height-200) > epsilon {
		t.Errorf("outer/middle heights = %v/%v, want 400/200", outer.Content.Height, middle.Content.Height)
	}
	if math.Abs(target.Content.Height-40) > epsilon ||
		math.Abs(content.Content.Height-40) > epsilon {
		t.Errorf("descendant percentage height incorrectly resolved: target/content heights = %v/%v, want 40/40",
			target.Content.Height, content.Content.Height)
	}
}


func TestLayoutNestedBFCAutoHeightMaxHeightDoesNotResolveDescendantPercentageHeight(t *testing.T) {
	source := `<!doctype html><html><head><style>
		.outer { display: flow-root; height: 400px; }
		.middle { display: flow-root; max-height: 100px; }
		.target { display: flow-root; height: 50%; }
		.content { height: 140px; }
	</style></head><body><div class="outer"><div class="middle"><div class="target"><div class="content"></div></div></div></div></body></html>`
	doc, err := parseDocument(strings.NewReader(source))
	if err != nil { t.Fatal(err) }
	boxes, err := doc.Layout(800, 600)
	if err != nil { t.Fatal(err) }
	if len(boxes) != 1 || len(boxes[0].Children) != 1 ||
		len(boxes[0].Children[0].Children) != 1 ||
		len(boxes[0].Children[0].Children[0].Children) != 1 ||
		len(boxes[0].Children[0].Children[0].Children[0].Children) != 1 ||
		len(boxes[0].Children[0].Children[0].Children[0].Children[0].Children) != 1 {
		t.Fatalf("unexpected nested max-height percentage layout: %+v", boxes)
	}
	outer := boxes[0].Children[0].Children[0]
	middle := outer.Children[0]
	target := middle.Children[0]
	content := target.Children[0]
	// max-height constrains the auto-height middle BFC to 100px, but does
	// not make that auto height definite for its descendant percentage.
	// The target therefore remains auto-height and follows its 140px child,
	// even though that content overflows the middle BFC's max-height.
	const epsilon = 1e-9
	if math.Abs(outer.Content.Height-400) > epsilon ||
		math.Abs(middle.Content.Height-100) > epsilon {
		t.Errorf("outer/middle heights = %v/%v, want 400/100", outer.Content.Height, middle.Content.Height)
	}
	if math.Abs(target.Content.Height-140) > epsilon ||
		math.Abs(content.Content.Height-140) > epsilon {
		t.Errorf("descendant percentage height incorrectly resolved: target/content heights = %v/%v, want 140/140",
			target.Content.Height, content.Content.Height)
	}
}


func TestLayoutNestedBFCBorderBoxPercentageMinHeightOverridesMaxHeight(t *testing.T) {
	source := `<!doctype html><html><head><style>
		.outer { display: flow-root; height: 400px; }
		.middle { display: flow-root; box-sizing: border-box; min-height: 50%; max-height: 25%; padding: 10px 0; border: 5px solid; }
		.target { display: flow-root; height: 50%; }
		.content { height: 40px; }
	</style></head><body><div class="outer"><div class="middle"><div class="target"><div class="content"></div></div></div></div></body></html>`
	doc, err := parseDocument(strings.NewReader(source))
	if err != nil { t.Fatal(err) }
	boxes, err := doc.Layout(800, 600)
	if err != nil { t.Fatal(err) }
	if len(boxes) != 1 || len(boxes[0].Children) != 1 ||
		len(boxes[0].Children[0].Children) != 1 ||
		len(boxes[0].Children[0].Children[0].Children) != 1 ||
		len(boxes[0].Children[0].Children[0].Children[0].Children) != 1 ||
		len(boxes[0].Children[0].Children[0].Children[0].Children[0].Children) != 1 {
		t.Fatalf("unexpected nested border-box percentage min/max-height layout: %+v", boxes)
	}
	outer := boxes[0].Children[0].Children[0]
	middle := outer.Children[0]
	target := middle.Children[0]
	content := target.Children[0]
	// The 50% min-height (200px border-box) overrides the conflicting
	// 25% max-height (100px border-box). Subtract 30px of vertical
	// padding/border to obtain the 170px content box. Since middle's
	// specified height remains auto, target's 50% height remains auto too.
	const epsilon = 1e-9
	if math.Abs(outer.Content.Height-400) > epsilon ||
		math.Abs(middle.Content.Height-170) > epsilon ||
		math.Abs(middle.PaddingTop+middle.PaddingBottom+middle.BorderTop+middle.BorderBottom-30) > epsilon {
		t.Errorf("outer/middle content/vertical edges = %v/%v/%v, want 400/170/30",
			outer.Content.Height, middle.Content.Height,
			middle.PaddingTop+middle.PaddingBottom+middle.BorderTop+middle.BorderBottom)
	}
	if math.Abs(target.Content.Height-40) > epsilon ||
		math.Abs(content.Content.Height-40) > epsilon {
		t.Errorf("descendant percentage height incorrectly resolved: target/content heights = %v/%v, want 40/40",
			target.Content.Height, content.Content.Height)
	}
}


func TestLayoutNestedBFCBorderBoxPercentageMaxHeightDoesNotResolveDescendantPercentageHeight(t *testing.T) {
	source := `<!doctype html><html><head><style>
		.outer { display: flow-root; height: 400px; }
		.middle { display: flow-root; box-sizing: border-box; max-height: 25%; padding: 10px 0; border: 5px solid; }
		.target { display: flow-root; height: 50%; }
		.content { height: 140px; }
	</style></head><body><div class="outer"><div class="middle"><div class="target"><div class="content"></div></div></div></div></body></html>`
	doc, err := parseDocument(strings.NewReader(source))
	if err != nil { t.Fatal(err) }
	boxes, err := doc.Layout(800, 600)
	if err != nil { t.Fatal(err) }
	if len(boxes) != 1 || len(boxes[0].Children) != 1 ||
		len(boxes[0].Children[0].Children) != 1 ||
		len(boxes[0].Children[0].Children[0].Children) != 1 ||
		len(boxes[0].Children[0].Children[0].Children[0].Children) != 1 ||
		len(boxes[0].Children[0].Children[0].Children[0].Children[0].Children) != 1 {
		t.Fatalf("unexpected nested border-box max-height layout: %+v", boxes)
	}
	outer := boxes[0].Children[0].Children[0]
	middle := outer.Children[0]
	target := middle.Children[0]
	content := target.Children[0]
	// 25% of the definite 400px containing block is a 100px border-box
	// maximum. Subtracting 30px of vertical padding/border leaves 70px
	// content height. The auto-height middle BFC remains indefinite, so
	// target's 50% height stays auto and follows its 140px child.
	const epsilon = 1e-9
	verticalEdges := middle.PaddingTop + middle.PaddingBottom + middle.BorderTop + middle.BorderBottom
	if math.Abs(outer.Content.Height-400) > epsilon ||
		math.Abs(middle.Content.Height-70) > epsilon ||
		math.Abs(verticalEdges-30) > epsilon {
		t.Errorf("outer/middle content/vertical edges = %v/%v/%v, want 400/70/30",
			outer.Content.Height, middle.Content.Height, verticalEdges)
	}
	if math.Abs(target.Content.Height-140) > epsilon ||
		math.Abs(content.Content.Height-140) > epsilon {
		t.Errorf("descendant percentage height incorrectly resolved: target/content heights = %v/%v, want 140/140",
			target.Content.Height, content.Content.Height)
	}
}


func TestLayoutNestedBFCClampedBorderBoxHeightResolvesDescendantPercentageAgainstUsedHeight(t *testing.T) {
	source := `<!doctype html><html><head><style>
		.outer { display: flow-root; height: 400px; }
		.middle { display: flow-root; box-sizing: border-box; height: 200px; max-height: 100px; padding: 10px 0; border: 5px solid; }
		.target { display: flow-root; height: 50%; }
		.content { height: 20px; }
	</style></head><body><div class="outer"><div class="middle"><div class="target"><div class="content"></div></div></div></div></body></html>`
	doc, err := parseDocument(strings.NewReader(source))
	if err != nil { t.Fatal(err) }
	boxes, err := doc.Layout(800, 600)
	if err != nil { t.Fatal(err) }
	if len(boxes) != 1 || len(boxes[0].Children) != 1 ||
		len(boxes[0].Children[0].Children) != 1 ||
		len(boxes[0].Children[0].Children[0].Children) != 1 ||
		len(boxes[0].Children[0].Children[0].Children[0].Children) != 1 ||
		len(boxes[0].Children[0].Children[0].Children[0].Children[0].Children) != 1 {
		t.Fatalf("unexpected nested constrained-height layout: %+v", boxes)
	}
	outer := boxes[0].Children[0].Children[0]
	middle := outer.Children[0]
	target := middle.Children[0]
	content := target.Children[0]
	// The specified 200px border-box height is clamped by max-height to
	// 100px. With 30px of vertical padding/border, the used content height
	// is 70px, so the descendant's 50% height must resolve to 35px.
	const epsilon = 1e-9
	verticalEdges := middle.PaddingTop + middle.PaddingBottom + middle.BorderTop + middle.BorderBottom
	if math.Abs(outer.Content.Height-400) > epsilon ||
		math.Abs(middle.Content.Height-70) > epsilon ||
		math.Abs(verticalEdges-30) > epsilon {
		t.Errorf("outer/middle content/vertical edges = %v/%v/%v, want 400/70/30",
			outer.Content.Height, middle.Content.Height, verticalEdges)
	}
	if math.Abs(target.Content.Height-35) > epsilon {
		t.Errorf("descendant percentage height = %v, want 35 from clamped used content height", target.Content.Height)
	}
	if math.Abs(content.Content.Height-20) > epsilon {
		t.Errorf("descendant content height = %v, want natural 20", content.Content.Height)
	}
}







func TestLayoutNestedBFCPercentageHeightPropagatesThroughDescendantChain(t *testing.T) {
	source := `<!doctype html><html><head><style>
		html, body { margin: 0; }
		.outer { display: flow-root; box-sizing: border-box; height: 400px; padding: 10px 0; border: 5px solid; }
		.middle { display: flow-root; box-sizing: border-box; height: 50%; min-height: 60%; max-height: 20%; padding: 10px 0; border: 5px solid; }
		.target { display: flow-root; height: 50%; }
		.nested { display: flow-root; height: 50%; }
		.content { height: 20px; }
	</style></head><body><div class="outer"><div class="middle"><div class="target"><div class="nested"><div class="content"></div></div></div></div></div></body></html>`
	doc, err := parseDocument(strings.NewReader(source))
	if err != nil { t.Fatal(err) }
	boxes, err := doc.Layout(800, 600)
	if err != nil { t.Fatal(err) }
	if len(boxes) != 1 || len(boxes[0].Children) != 1 ||
		len(boxes[0].Children[0].Children) != 1 ||
		len(boxes[0].Children[0].Children[0].Children) != 1 ||
		len(boxes[0].Children[0].Children[0].Children[0].Children) != 1 ||
		len(boxes[0].Children[0].Children[0].Children[0].Children[0].Children) != 1 ||
		len(boxes[0].Children[0].Children[0].Children[0].Children[0].Children[0].Children) != 1 {
		t.Fatalf("unexpected nested percentage-height descendant chain: %+v", boxes)
	}
	outer := boxes[0].Children[0].Children[0]
	middle := outer.Children[0]
	target := middle.Children[0]
	nested := target.Children[0]
	content := nested.Children[0]
	const epsilon = 1e-9
	if math.Abs(outer.Content.Height-370) > epsilon ||
		math.Abs(middle.Content.Height-192) > epsilon ||
		math.Abs(target.Content.Height-96) > epsilon ||
		math.Abs(nested.Content.Height-48) > epsilon ||
		math.Abs(content.Content.Height-20) > epsilon {
		t.Errorf("nested content heights outer/middle/target/nested/leaf = %v/%v/%v/%v/%v, want 370/192/96/48/20",
			outer.Content.Height, middle.Content.Height, target.Content.Height, nested.Content.Height, content.Content.Height)
	}
}

func TestLayoutNestedBFCPercentageHeightConstraintsUseParentContentBox(t *testing.T) {
	source := `<!doctype html><html><head><style>
		html, body { margin: 0; }
		.outer { display: flow-root; box-sizing: border-box; height: 400px; padding: 10px 0; border: 5px solid; }
		.middle { display: flow-root; box-sizing: border-box; height: 50%; min-height: 60%; max-height: 20%; padding: 10px 0; border: 5px solid; }
		.target { display: flow-root; height: 50%; }
		.content { height: 20px; }
	</style></head><body><div class="outer"><div class="middle"><div class="target"><div class="content"></div></div></div></div></body></html>`
	doc, err := parseDocument(strings.NewReader(source))
	if err != nil { t.Fatal(err) }
	boxes, err := doc.Layout(800, 600)
	if err != nil { t.Fatal(err) }
	if len(boxes) != 1 || len(boxes[0].Children) != 1 ||
		len(boxes[0].Children[0].Children) != 1 ||
		len(boxes[0].Children[0].Children[0].Children) != 1 ||
		len(boxes[0].Children[0].Children[0].Children[0].Children) != 1 ||
		len(boxes[0].Children[0].Children[0].Children[0].Children[0].Children) != 1 {
		t.Fatalf("unexpected nested parent-content-box percentage-height layout: %+v", boxes)
	}
	outer := boxes[0].Children[0].Children[0]
	middle := outer.Children[0]
	target := middle.Children[0]
	content := target.Children[0]
	const epsilon = 1e-9
	outerEdges := outer.PaddingTop + outer.PaddingBottom + outer.BorderTop + outer.BorderBottom
	middleEdges := middle.PaddingTop + middle.PaddingBottom + middle.BorderTop + middle.BorderBottom
	// The outer border-box is 400px, leaving 370px of content height.
	// The middle's 60% min-height (222px border-box) overrides its 20%
	// max-height (74px border-box), leaving 192px of content height.
	if math.Abs(outer.Content.Height-370) > epsilon || math.Abs(outerEdges-30) > epsilon ||
		math.Abs(middle.Content.Height-192) > epsilon || math.Abs(middleEdges-30) > epsilon {
		t.Errorf("outer/middle content/edges = %v/%v/%v/%v, want 370/30/192/30",
			outer.Content.Height, outerEdges, middle.Content.Height, middleEdges)
	}
	if math.Abs(target.Content.Height-96) > epsilon || math.Abs(content.Content.Height-20) > epsilon {
		t.Errorf("descendant/natural content heights = %v/%v, want 96/20 from nested used content height",
			target.Content.Height, content.Content.Height)
	}
}

func TestLayoutNestedBFCContentBoxPercentageHeightConstraintBoundaries(t *testing.T) {
	for _, tc := range []struct {
		name, minHeight, maxHeight string
		wantMiddle, wantTarget float64
	}{
		{name: "zero percent max-height", minHeight: "0%", maxHeight: "0%", wantMiddle: 0, wantTarget: 0},
		{name: "hundred percent min-height wins", minHeight: "100%", maxHeight: "50%", wantMiddle: 200, wantTarget: 100},
		{name: "one hundred fifty percent max-height does not clamp", minHeight: "0%", maxHeight: "150%", wantMiddle: 100, wantTarget: 50},
	} {
		t.Run(tc.name, func(t *testing.T) {
			source := fmt.Sprintf(`<!doctype html><html><head><style>
				html, body { margin: 0; }
				.outer { display: flow-root; height: 200px; }
				.middle { display: flow-root; box-sizing: content-box; height: 50%%; min-height: %s; max-height: %s; padding: 10px 0; border: 5px solid; }
				.target { display: flow-root; height: 50%%; }
				.content { height: 20px; }
			</style></head><body><div class="outer"><div class="middle"><div class="target"><div class="content"></div></div></div></div></body></html>`, tc.minHeight, tc.maxHeight)
			doc, err := parseDocument(strings.NewReader(source))
			if err != nil { t.Fatal(err) }
			boxes, err := doc.Layout(800, 600)
			if err != nil { t.Fatal(err) }
			if len(boxes) != 1 || len(boxes[0].Children) != 1 ||
				len(boxes[0].Children[0].Children) != 1 ||
				len(boxes[0].Children[0].Children[0].Children) != 1 ||
				len(boxes[0].Children[0].Children[0].Children[0].Children) != 1 ||
				len(boxes[0].Children[0].Children[0].Children[0].Children[0].Children) != 1 {
				t.Fatalf("unexpected nested content-box percentage-height boundary layout: %+v", boxes)
			}
			outer := boxes[0].Children[0].Children[0]
			middle := outer.Children[0]
			target := middle.Children[0]
			verticalEdges := middle.PaddingTop + middle.PaddingBottom + middle.BorderTop + middle.BorderBottom
			if math.Abs(outer.Content.Height-200) > 1e-9 ||
				math.Abs(middle.Content.Height-tc.wantMiddle) > 1e-9 ||
				math.Abs(verticalEdges-30) > 1e-9 {
				t.Errorf("outer/middle content/vertical edges = %v/%v/%v, want 200/%v/30",
					outer.Content.Height, middle.Content.Height, verticalEdges, tc.wantMiddle)
			}
			if math.Abs(target.Content.Height-tc.wantTarget) > 1e-9 {
				t.Errorf("descendant percentage height = %v, want %v from content-box constrained used height", target.Content.Height, tc.wantTarget)
			}
		})
	}
}

func TestLayoutNestedBFCPercentageHeightConstraintBoundaryValues(t *testing.T) {
	for _, tc := range []struct {
		name, minHeight, maxHeight string
		wantMiddle, wantTarget float64
	}{
		{name: "zero percent max-height", minHeight: "0%", maxHeight: "0%", wantMiddle: 0, wantTarget: 0},
		{name: "hundred percent min-height wins", minHeight: "100%", maxHeight: "50%", wantMiddle: 170, wantTarget: 85},
		{name: "one hundred fifty percent max-height does not clamp", minHeight: "0%", maxHeight: "150%", wantMiddle: 70, wantTarget: 35},
	} {
		t.Run(tc.name, func(t *testing.T) {
			source := fmt.Sprintf(`<!doctype html><html><head><style>
				html, body { margin: 0; }
				.outer { display: flow-root; height: 200px; }
				.middle { display: flow-root; box-sizing: border-box; height: 50%%; min-height: %s; max-height: %s; padding: 10px 0; border: 5px solid; }
				.target { display: flow-root; height: 50%%; }
				.content { height: 20px; }
			</style></head><body><div class="outer"><div class="middle"><div class="target"><div class="content"></div></div></div></div></body></html>`, tc.minHeight, tc.maxHeight)
			doc, err := parseDocument(strings.NewReader(source))
			if err != nil { t.Fatal(err) }
			boxes, err := doc.Layout(800, 600)
			if err != nil { t.Fatal(err) }
			if len(boxes) != 1 || len(boxes[0].Children) != 1 ||
				len(boxes[0].Children[0].Children) != 1 ||
				len(boxes[0].Children[0].Children[0].Children) != 1 ||
				len(boxes[0].Children[0].Children[0].Children[0].Children) != 1 ||
				len(boxes[0].Children[0].Children[0].Children[0].Children[0].Children) != 1 {
				t.Fatalf("unexpected nested percentage-height boundary layout: %+v", boxes)
			}
			outer := boxes[0].Children[0].Children[0]
			middle := outer.Children[0]
			target := middle.Children[0]
			if math.Abs(outer.Content.Height-200) > 1e-9 ||
				math.Abs(middle.Content.Height-tc.wantMiddle) > 1e-9 {
				t.Errorf("outer/middle content heights = %v/%v, want 200/%v", outer.Content.Height, middle.Content.Height, tc.wantMiddle)
			}
			if math.Abs(target.Content.Height-tc.wantTarget) > 1e-9 {
				t.Errorf("descendant percentage height = %v, want %v from boundary-clamped used height", target.Content.Height, tc.wantTarget)
			}
		})
	}
}

func TestLayoutNestedBFCPercentageHeightConstraintsResolveDescendantAgainstUsedHeight(t *testing.T) {
	for _, tc := range []struct {
		name, height, minHeight, maxHeight string
		wantMiddle, wantTarget float64
	}{
		{name: "percentage max-height clamp", height: "75%", maxHeight: "50%", wantMiddle: 170, wantTarget: 85},
		{name: "percentage min-height overrides max-height", height: "25%", minHeight: "50%", maxHeight: "40%", wantMiddle: 170, wantTarget: 85},
	} {
		t.Run(tc.name, func(t *testing.T) {
			source := fmt.Sprintf(`<!doctype html><html><head><style>
				html, body { margin: 0; }
				.outer { display: flow-root; height: 400px; }
				.middle { display: flow-root; box-sizing: border-box; height: %s; min-height: %s; max-height: %s; padding: 10px 0; border: 5px solid; }
				.target { display: flow-root; height: 50%%; }
				.content { height: 20px; }
			</style></head><body><div class="outer"><div class="middle"><div class="target"><div class="content"></div></div></div></div></body></html>`, tc.height, tc.minHeight, tc.maxHeight)
			doc, err := parseDocument(strings.NewReader(source))
			if err != nil { t.Fatal(err) }
			boxes, err := doc.Layout(800, 600)
			if err != nil { t.Fatal(err) }
			if len(boxes) != 1 || len(boxes[0].Children) != 1 ||
				len(boxes[0].Children[0].Children) != 1 ||
				len(boxes[0].Children[0].Children[0].Children) != 1 ||
				len(boxes[0].Children[0].Children[0].Children[0].Children) != 1 ||
				len(boxes[0].Children[0].Children[0].Children[0].Children[0].Children) != 1 {
				t.Fatalf("unexpected nested percentage-height constraint layout: %+v", boxes)
			}
			outer := boxes[0].Children[0].Children[0]
			middle := outer.Children[0]
			target := middle.Children[0]
			content := target.Children[0]
			if math.Abs(outer.Content.Height-400) > 1e-9 ||
				math.Abs(middle.Content.Height-tc.wantMiddle) > 1e-9 {
				t.Errorf("outer/middle content heights = %v/%v, want 400/%v", outer.Content.Height, middle.Content.Height, tc.wantMiddle)
			}
			if math.Abs(target.Content.Height-tc.wantTarget) > 1e-9 {
				t.Errorf("descendant percentage height = %v, want %v from constrained used content height", target.Content.Height, tc.wantTarget)
			}
			if math.Abs(content.Content.Height-20) > 1e-9 {
				t.Errorf("natural descendant content height = %v, want 20", content.Content.Height)
			}
		})
	}
}

func TestLayoutNestedBFCMinHeightClampResolvesDescendantPercentageAgainstUsedHeight(t *testing.T) {
	source := `<!doctype html><html><head><style>
		.outer { display: flow-root; height: 400px; }
		.middle { display: flow-root; box-sizing: border-box; height: 100px; min-height: 200px; max-height: 150px; padding: 10px 0; border: 5px solid; }
		.target { display: flow-root; height: 50%; }
		.content { height: 20px; }
	</style></head><body><div class="outer"><div class="middle"><div class="target"><div class="content"></div></div></div></div></body></html>`
	doc, err := parseDocument(strings.NewReader(source))
	if err != nil { t.Fatal(err) }
	boxes, err := doc.Layout(800, 600)
	if err != nil { t.Fatal(err) }
	if len(boxes) != 1 || len(boxes[0].Children) != 1 ||
		len(boxes[0].Children[0].Children) != 1 ||
		len(boxes[0].Children[0].Children[0].Children) != 1 ||
		len(boxes[0].Children[0].Children[0].Children[0].Children) != 1 ||
		len(boxes[0].Children[0].Children[0].Children[0].Children[0].Children) != 1 {
		t.Fatalf("unexpected nested min-height constrained layout: %+v", boxes)
	}
	outer := boxes[0].Children[0].Children[0]
	middle := outer.Children[0]
	target := middle.Children[0]
	content := target.Children[0]
	// The 200px border-box min-height wins over the 150px max-height.
	// Subtracting 30px of vertical edges leaves 170px content height;
	// the descendant's 50% height must therefore resolve to 85px.
	const epsilon = 1e-9
	verticalEdges := middle.PaddingTop + middle.PaddingBottom + middle.BorderTop + middle.BorderBottom
	if math.Abs(outer.Content.Height-400) > epsilon ||
		math.Abs(middle.Content.Height-170) > epsilon ||
		math.Abs(verticalEdges-30) > epsilon {
		t.Errorf("outer/middle content/vertical edges = %v/%v/%v, want 400/170/30",
			outer.Content.Height, middle.Content.Height, verticalEdges)
	}
	if math.Abs(target.Content.Height-85) > epsilon {
		t.Errorf("descendant percentage height = %v, want 85 from min-height-clamped used content height", target.Content.Height)
	}
	if math.Abs(content.Content.Height-20) > epsilon {
		t.Errorf("descendant content height = %v, want natural 20", content.Content.Height)
	}
}


// Stage 1276: an ancestor's min-height does not make its auto height definite
// for a nested percentage min-height or descendant percentage height.
func TestLayoutNestedBFCPercentageMinHeightIgnoresAncestorMinHeightDefiniteness(t *testing.T) {
	source := `<!doctype html><html><head><style>
		html, body { margin: 0; }
		.outer { display: flow-root; min-height: 400px; }
		.middle { display: flow-root; min-height: 50%; }
		.target { display: flow-root; height: 50%; }
		.content { height: 40px; }
	</style></head><body><div class="outer"><div class="middle"><div class="target"><div class="content"></div></div></div></div></body></html>`
	doc, err := parseDocument(strings.NewReader(source))
	if err != nil {
		t.Fatal(err)
	}
	boxes, err := doc.Layout(800, 600)
	if err != nil {
		t.Fatal(err)
	}
	if len(boxes) != 1 || len(boxes[0].Children) != 1 ||
		len(boxes[0].Children[0].Children) != 1 ||
		len(boxes[0].Children[0].Children[0].Children) != 1 ||
		len(boxes[0].Children[0].Children[0].Children[0].Children) != 1 ||
		len(boxes[0].Children[0].Children[0].Children[0].Children[0].Children) != 1 {
		t.Fatalf("unexpected nested indefinite percentage min-height layout: %+v", boxes)
	}
	outer := boxes[0].Children[0].Children[0]
	middle := outer.Children[0]
	target := middle.Children[0]
	content := target.Children[0]

	// outer's min-height constrains its used size to 400px, but its
	// specified height remains auto. Therefore middle's 50% min-height
	// has no definite containing-block height and does not resolve to
	// 200px. middle remains content-sized; its auto height likewise
	// cannot resolve target's 50% height.
	const epsilon = 1e-9
	if math.Abs(outer.Content.Height-400) > epsilon ||
		math.Abs(middle.Content.Height-40) > epsilon {
		t.Errorf("outer/middle content heights = %v/%v, want 400/40",
			outer.Content.Height, middle.Content.Height)
	}
	if math.Abs(target.Content.Height-40) > epsilon ||
		math.Abs(content.Content.Height-40) > epsilon {
		t.Errorf("nested percentage height unexpectedly resolved: target/content = %v/%v, want 40/40",
			target.Content.Height, content.Content.Height)
	}
}


// Stage 1277: an ancestor's min-height does not make its auto height definite
// for a nested percentage max-height or descendant percentage height.
func TestLayoutNestedBFCPercentageMaxHeightIgnoresAncestorMinHeightDefiniteness(t *testing.T) {
	source := `<!doctype html><html><head><style>
		html, body { margin: 0; }
		.outer { display: flow-root; min-height: 400px; }
		.middle { display: flow-root; max-height: 50%; }
		.target { display: flow-root; height: 50%; }
		.content { height: 140px; }
	</style></head><body><div class="outer"><div class="middle"><div class="target"><div class="content"></div></div></div></div></body></html>`
	doc, err := parseDocument(strings.NewReader(source))
	if err != nil {
		t.Fatal(err)
	}
	boxes, err := doc.Layout(800, 600)
	if err != nil {
		t.Fatal(err)
	}
	if len(boxes) != 1 || len(boxes[0].Children) != 1 ||
		len(boxes[0].Children[0].Children) != 1 ||
		len(boxes[0].Children[0].Children[0].Children) != 1 ||
		len(boxes[0].Children[0].Children[0].Children[0].Children) != 1 ||
		len(boxes[0].Children[0].Children[0].Children[0].Children[0].Children) != 1 {
		t.Fatalf("unexpected nested indefinite percentage max-height layout: %+v", boxes)
	}
	outer := boxes[0].Children[0].Children[0]
	middle := outer.Children[0]
	target := middle.Children[0]
	content := target.Children[0]

	// outer's min-height constrains its used size to 400px, but its
	// specified height remains auto. middle's 50% max-height therefore
	// has no definite containing-block height and behaves as none.
	// middle's auto height also remains indefinite for target's 50% height.
	const epsilon = 1e-9
	if math.Abs(outer.Content.Height-400) > epsilon ||
		math.Abs(middle.Content.Height-140) > epsilon {
		t.Errorf("outer/middle content heights = %v/%v, want 400/140",
			outer.Content.Height, middle.Content.Height)
	}
	if math.Abs(target.Content.Height-140) > epsilon ||
		math.Abs(content.Content.Height-140) > epsilon {
		t.Errorf("nested percentage height unexpectedly resolved: target/content = %v/%v, want 140/140",
			target.Content.Height, content.Content.Height)
	}
}


// Stage 1278: unresolved percentage max-height remains none for a
// border-box nested BFC, including its padding and border edges.
func TestLayoutNestedBFCBorderBoxPercentageMaxHeightIgnoresAncestorMinHeightDefiniteness(t *testing.T) {
	source := `<!doctype html><html><head><style>
		html, body { margin: 0; }
		.outer { display: flow-root; min-height: 400px; }
		.middle { display: flow-root; box-sizing: border-box; max-height: 50%; padding: 10px 0; border: 5px solid; }
		.target { display: flow-root; height: 50%; }
		.content { height: 140px; }
	</style></head><body><div class="outer"><div class="middle"><div class="target"><div class="content"></div></div></div></div></body></html>`
	doc, err := parseDocument(strings.NewReader(source))
	if err != nil {
		t.Fatal(err)
	}
	boxes, err := doc.Layout(800, 600)
	if err != nil {
		t.Fatal(err)
	}
	if len(boxes) != 1 || len(boxes[0].Children) != 1 ||
		len(boxes[0].Children[0].Children) != 1 ||
		len(boxes[0].Children[0].Children[0].Children) != 1 ||
		len(boxes[0].Children[0].Children[0].Children[0].Children) != 1 ||
		len(boxes[0].Children[0].Children[0].Children[0].Children[0].Children) != 1 {
		t.Fatalf("unexpected nested border-box percentage max-height layout: %+v", boxes)
	}
	outer := boxes[0].Children[0].Children[0]
	middle := outer.Children[0]
	target := middle.Children[0]
	content := target.Children[0]

	// The percentage max-height is unresolved because the outer BFC's
	// specified height remains auto despite its 400px min-height. It behaves
	// as none; the middle's natural 140px content plus 30px border/padding
	// remains intact, and its auto height cannot resolve target's 50%.
	const epsilon = 1e-9
	verticalEdges := middle.PaddingTop + middle.PaddingBottom + middle.BorderTop + middle.BorderBottom
	if math.Abs(outer.Content.Height-400) > epsilon ||
		math.Abs(middle.Content.Height-140) > epsilon ||
		math.Abs(verticalEdges-30) > epsilon {
		t.Errorf("outer/middle content/vertical edges = %v/%v/%v, want 400/140/30",
			outer.Content.Height, middle.Content.Height, verticalEdges)
	}
	if math.Abs(target.Content.Height-140) > epsilon ||
		math.Abs(content.Content.Height-140) > epsilon {
		t.Errorf("nested percentage height unexpectedly resolved: target/content = %v/%v, want 140/140",
			target.Content.Height, content.Content.Height)
	}
}


// Stage 1279: unresolved percentage min-height does not constrain a
// border-box nested BFC when its containing block has only min-height.
func TestLayoutNestedBFCBorderBoxPercentageMinHeightIgnoresAncestorMinHeightDefiniteness(t *testing.T) {
	source := `<!doctype html><html><head><style>
		html, body { margin: 0; }
		.outer { display: flow-root; min-height: 400px; }
		.middle { display: flow-root; box-sizing: border-box; min-height: 50%; padding: 10px 0; border: 5px solid; }
		.target { display: flow-root; height: 50%; }
		.content { height: 40px; }
	</style></head><body><div class="outer"><div class="middle"><div class="target"><div class="content"></div></div></div></div></body></html>`
	doc, err := parseDocument(strings.NewReader(source))
	if err != nil {
		t.Fatal(err)
	}
	boxes, err := doc.Layout(800, 600)
	if err != nil {
		t.Fatal(err)
	}
	if len(boxes) != 1 || len(boxes[0].Children) != 1 ||
		len(boxes[0].Children[0].Children) != 1 ||
		len(boxes[0].Children[0].Children[0].Children) != 1 ||
		len(boxes[0].Children[0].Children[0].Children[0].Children) != 1 ||
		len(boxes[0].Children[0].Children[0].Children[0].Children[0].Children) != 1 {
		t.Fatalf("unexpected nested border-box percentage min-height layout: %+v", boxes)
	}
	outer := boxes[0].Children[0].Children[0]
	middle := outer.Children[0]
	target := middle.Children[0]
	content := target.Children[0]

	// The outer min-height affects only its used size; its specified height
	// remains auto. The nested 50% min-height is unresolved, so it cannot
	// raise the middle BFC's natural content height. Its 30px vertical
	// padding/border remain, and the auto height cannot resolve target's 50%.
	const epsilon = 1e-9
	verticalEdges := middle.PaddingTop + middle.PaddingBottom + middle.BorderTop + middle.BorderBottom
	if math.Abs(outer.Content.Height-400) > epsilon ||
		math.Abs(middle.Content.Height-40) > epsilon ||
		math.Abs(verticalEdges-30) > epsilon {
		t.Errorf("outer/middle content/vertical edges = %v/%v/%v, want 400/40/30",
			outer.Content.Height, middle.Content.Height, verticalEdges)
	}
	if math.Abs(target.Content.Height-40) > epsilon ||
		math.Abs(content.Content.Height-40) > epsilon {
		t.Errorf("nested percentage height unexpectedly resolved: target/content = %v/%v, want 40/40",
			target.Content.Height, content.Content.Height)
	}
}


// Stage 1280: an ancestor's max-height does not make its auto height definite
// for a nested border-box percentage max-height or descendant percentage height.
func TestLayoutNestedBFCBorderBoxPercentageMaxHeightIgnoresAncestorMaxHeightDefiniteness(t *testing.T) {
	source := `<!doctype html><html><head><style>
		html, body { margin: 0; }
		.outer { display: flow-root; max-height: 100px; }
		.middle { display: flow-root; box-sizing: border-box; max-height: 50%; padding: 10px 0; border: 5px solid; }
		.target { display: flow-root; height: 50%; }
		.content { height: 140px; }
	</style></head><body><div class="outer"><div class="middle"><div class="target"><div class="content"></div></div></div></div></body></html>`
	doc, err := parseDocument(strings.NewReader(source))
	if err != nil {
		t.Fatal(err)
	}
	boxes, err := doc.Layout(800, 600)
	if err != nil {
		t.Fatal(err)
	}
	if len(boxes) != 1 || len(boxes[0].Children) != 1 ||
		len(boxes[0].Children[0].Children) != 1 ||
		len(boxes[0].Children[0].Children[0].Children) != 1 ||
		len(boxes[0].Children[0].Children[0].Children[0].Children) != 1 ||
		len(boxes[0].Children[0].Children[0].Children[0].Children[0].Children) != 1 {
		t.Fatalf("unexpected nested border-box percentage max-height layout: %+v", boxes)
	}
	outer := boxes[0].Children[0].Children[0]
	middle := outer.Children[0]
	target := middle.Children[0]
	content := target.Children[0]

	// The outer max-height caps its used size but does not turn its auto
	// specified height into a definite containing-block height. Therefore
	// middle's 50% max-height remains unresolved (none), preserving its
	// natural 140px content height plus 30px vertical edges. Its auto height
	// also cannot resolve target's 50% height.
	const epsilon = 1e-9
	verticalEdges := middle.PaddingTop + middle.PaddingBottom + middle.BorderTop + middle.BorderBottom
	if math.Abs(outer.Content.Height-100) > epsilon ||
		math.Abs(middle.Content.Height-140) > epsilon ||
		math.Abs(verticalEdges-30) > epsilon {
		t.Errorf("outer/middle content/vertical edges = %v/%v/%v, want 100/140/30",
			outer.Content.Height, middle.Content.Height, verticalEdges)
	}
	if math.Abs(target.Content.Height-140) > epsilon ||
		math.Abs(content.Content.Height-140) > epsilon {
		t.Errorf("nested percentage height unexpectedly resolved: target/content = %v/%v, want 140/140",
			target.Content.Height, content.Content.Height)
	}
}


// Stage 1281: conflicting ancestor min/max constraints do not establish
// definiteness for nested border-box percentage min/max-height constraints.
func TestLayoutNestedBFCBorderBoxPercentageMinMaxHeightIgnoreAncestorConflictingConstraints(t *testing.T) {
	source := `<!doctype html><html><head><style>
		html, body { margin: 0; }
		.outer { display: flow-root; min-height: 200px; max-height: 100px; }
		.middle { display: flow-root; box-sizing: border-box; min-height: 50%; max-height: 25%; padding: 10px 0; border: 5px solid; }
		.target { display: flow-root; height: 50%; }
		.content { height: 40px; }
	</style></head><body><div class="outer"><div class="middle"><div class="target"><div class="content"></div></div></div></div></body></html>`
	doc, err := parseDocument(strings.NewReader(source))
	if err != nil {
		t.Fatal(err)
	}
	boxes, err := doc.Layout(800, 600)
	if err != nil {
		t.Fatal(err)
	}
	if len(boxes) != 1 || len(boxes[0].Children) != 1 ||
		len(boxes[0].Children[0].Children) != 1 ||
		len(boxes[0].Children[0].Children[0].Children) != 1 ||
		len(boxes[0].Children[0].Children[0].Children[0].Children) != 1 ||
		len(boxes[0].Children[0].Children[0].Children[0].Children[0].Children) != 1 {
		t.Fatalf("unexpected nested border-box percentage min/max-height layout: %+v", boxes)
	}
	outer := boxes[0].Children[0].Children[0]
	middle := outer.Children[0]
	target := middle.Children[0]
	content := target.Children[0]

	// The outer specified height is auto. Its min-height wins over the
	// conflicting max-height for used sizing, but neither constraint makes
	// that auto height definite. Thus both nested percentage min/max-height
	// constraints remain unresolved; middle keeps its natural 40px content
	// height plus 30px vertical edges, and target's 50% height stays auto.
	const epsilon = 1e-9
	verticalEdges := middle.PaddingTop + middle.PaddingBottom + middle.BorderTop + middle.BorderBottom
	if math.Abs(outer.Content.Height-200) > epsilon ||
		math.Abs(middle.Content.Height-40) > epsilon ||
		math.Abs(verticalEdges-30) > epsilon {
		t.Errorf("outer/middle content/vertical edges = %v/%v/%v, want 200/40/30",
			outer.Content.Height, middle.Content.Height, verticalEdges)
	}
	if math.Abs(target.Content.Height-40) > epsilon ||
		math.Abs(content.Content.Height-40) > epsilon {
		t.Errorf("nested percentage height unexpectedly resolved: target/content = %v/%v, want 40/40",
			target.Content.Height, content.Content.Height)
	}
}


// Stage 1282: intermediate auto-height BFC min-height constraints must not
// leak definite-height state to a deeper percentage-sized BFC.
func TestLayoutNestedBFCPercentageMinHeightDoesNotInheritThroughIntermediateMinHeight(t *testing.T) {
	source := `<!doctype html><html><head><style>
		html, body { margin: 0; }
		.outer { display: flow-root; min-height: 400px; }
		.middle { display: flow-root; min-height: 300px; }
		.inner { display: flow-root; box-sizing: border-box; min-height: 50%; padding: 10px 0; border: 5px solid; }
		.target { display: flow-root; height: 50%; }
		.content { height: 40px; }
	</style></head><body><div class="outer"><div class="middle"><div class="inner"><div class="target"><div class="content"></div></div></div></div></div></body></html>`
	doc, err := parseDocument(strings.NewReader(source))
	if err != nil {
		t.Fatal(err)
	}
	boxes, err := doc.Layout(800, 600)
	if err != nil {
		t.Fatal(err)
	}
	if len(boxes) != 1 || len(boxes[0].Children) != 1 ||
		len(boxes[0].Children[0].Children) != 1 ||
		len(boxes[0].Children[0].Children[0].Children) != 1 ||
		len(boxes[0].Children[0].Children[0].Children[0].Children) != 1 ||
		len(boxes[0].Children[0].Children[0].Children[0].Children[0].Children) != 1 ||
		len(boxes[0].Children[0].Children[0].Children[0].Children[0].Children[0].Children) != 1 {
		t.Fatalf("unexpected three-level nested BFC percentage min-height layout: %+v", boxes)
	}
	outer := boxes[0].Children[0].Children[0]
	middle := outer.Children[0]
	inner := middle.Children[0]
	target := inner.Children[0]
	content := target.Children[0]

	// Both outer and middle have auto specified heights despite their
	// nonzero min-heights. Neither used-size constraint establishes a
	// definite containing-block height for inner's 50% min-height.
	// Consequently inner remains naturally 40px content-sized; its own
	// auto height cannot resolve target's 50% height.
	const epsilon = 1e-9
	verticalEdges := inner.PaddingTop + inner.PaddingBottom + inner.BorderTop + inner.BorderBottom
	if math.Abs(outer.Content.Height-400) > epsilon ||
		math.Abs(middle.Content.Height-300) > epsilon ||
		math.Abs(inner.Content.Height-40) > epsilon ||
		math.Abs(verticalEdges-30) > epsilon {
		t.Errorf("outer/middle/inner content and inner edges = %v/%v/%v/%v, want 400/300/40/30",
			outer.Content.Height, middle.Content.Height, inner.Content.Height, verticalEdges)
	}
	if math.Abs(target.Content.Height-40) > epsilon ||
		math.Abs(content.Content.Height-40) > epsilon {
		t.Errorf("deep descendant percentage height unexpectedly resolved: target/content = %v/%v, want 40/40",
			target.Content.Height, content.Content.Height)
	}
}


// Stage 1283: intermediate auto-height BFC max-height constraints must not
// leak definite-height state to a deeper percentage-sized BFC.
func TestLayoutNestedBFCPercentageMaxHeightDoesNotInheritThroughIntermediateMaxHeight(t *testing.T) {
	source := `<!doctype html><html><head><style>
		html, body { margin: 0; }
		.outer { display: flow-root; max-height: 100px; }
		.middle { display: flow-root; max-height: 80%; }
		.inner { display: flow-root; box-sizing: border-box; max-height: 50%; padding: 10px 0; border: 5px solid; }
		.target { display: flow-root; height: 50%; }
		.content { height: 140px; }
	</style></head><body><div class="outer"><div class="middle"><div class="inner"><div class="target"><div class="content"></div></div></div></div></div></body></html>`
	doc, err := parseDocument(strings.NewReader(source))
	if err != nil {
		t.Fatal(err)
	}
	boxes, err := doc.Layout(800, 600)
	if err != nil {
		t.Fatal(err)
	}
	if len(boxes) != 1 || len(boxes[0].Children) != 1 ||
		len(boxes[0].Children[0].Children) != 1 ||
		len(boxes[0].Children[0].Children[0].Children) != 1 ||
		len(boxes[0].Children[0].Children[0].Children[0].Children) != 1 ||
		len(boxes[0].Children[0].Children[0].Children[0].Children[0].Children) != 1 ||
		len(boxes[0].Children[0].Children[0].Children[0].Children[0].Children[0].Children) != 1 {
		t.Fatalf("unexpected three-level nested BFC percentage max-height layout: %+v", boxes)
	}
	outer := boxes[0].Children[0].Children[0]
	middle := outer.Children[0]
	inner := middle.Children[0]
	target := inner.Children[0]
	content := target.Children[0]

	// The outer's absolute max-height clamps its auto used height, but does
	// not make that specified height definite. The middle's 80% max-height
	// therefore remains unresolved; its auto height likewise cannot resolve
	// the inner's 50% max-height. Inner and target retain natural content size.
	const epsilon = 1e-9
	verticalEdges := inner.PaddingTop + inner.PaddingBottom + inner.BorderTop + inner.BorderBottom
	if math.Abs(outer.Content.Height-100) > epsilon ||
		math.Abs(middle.Content.Height-170) > epsilon ||
		math.Abs(inner.Content.Height-140) > epsilon ||
		math.Abs(verticalEdges-30) > epsilon {
		t.Errorf("outer/middle/inner content and inner edges = %v/%v/%v/%v, want 100/170/140/30",
			outer.Content.Height, middle.Content.Height, inner.Content.Height, verticalEdges)
	}
	if math.Abs(target.Content.Height-140) > epsilon ||
		math.Abs(content.Content.Height-140) > epsilon {
		t.Errorf("deep descendant percentage height unexpectedly resolved: target/content = %v/%v, want 140/140",
			target.Content.Height, content.Content.Height)
	}
}


func TestLayoutNestedBFCResolvedPercentageMaxHeightDoesNotEstablishDefiniteness(t *testing.T) {
	source := `<!doctype html><html><head><style>
		html, body { margin: 0; }
		.outer { display: flow-root; height: 400px; }
		.middle { display: flow-root; max-height: 50%; }
		.inner { display: flow-root; box-sizing: border-box; max-height: 50%; padding: 10px 0; border: 5px solid; }
		.target { display: flow-root; height: 50%; }
		.content { height: 260px; }
	</style></head><body><div class="outer"><div class="middle"><div class="inner"><div class="target"><div class="content"></div></div></div></div></div></body></html>`
	doc, err := parseDocument(strings.NewReader(source))
	if err != nil { t.Fatal(err) }
	boxes, err := doc.Layout(800, 600)
	if err != nil { t.Fatal(err) }
	if len(boxes) != 1 || len(boxes[0].Children) != 1 ||
		len(boxes[0].Children[0].Children) != 1 ||
		len(boxes[0].Children[0].Children[0].Children) != 1 ||
		len(boxes[0].Children[0].Children[0].Children[0].Children) != 1 ||
		len(boxes[0].Children[0].Children[0].Children[0].Children[0].Children) != 1 ||
		len(boxes[0].Children[0].Children[0].Children[0].Children[0].Children[0].Children) != 1 {
		t.Fatalf("unexpected nested BFC percentage max-height layout: %+v", boxes)
	}
	outer := boxes[0].Children[0].Children[0]
	middle := outer.Children[0]
	inner := middle.Children[0]
	target := inner.Children[0]
	content := target.Children[0]

	// The middle's 50% max-height resolves against the outer's definite
	// 400px height and clamps its auto used height to 200px. That clamp does
	// not make the middle's specified auto height definite: the inner's 50%
	// max-height and target's 50% height remain unresolved.
	const epsilon = 1e-9
	verticalEdges := inner.PaddingTop + inner.PaddingBottom + inner.BorderTop + inner.BorderBottom
	if math.Abs(outer.Content.Height-400) > epsilon ||
		math.Abs(middle.Content.Height-200) > epsilon ||
		math.Abs(inner.Content.Height-260) > epsilon ||
		math.Abs(verticalEdges-30) > epsilon {
		t.Errorf("outer/middle/inner content and inner edges = %v/%v/%v/%v, want 400/200/260/30",
			outer.Content.Height, middle.Content.Height, inner.Content.Height, verticalEdges)
	}
	if math.Abs(target.Content.Height-260) > epsilon ||
		math.Abs(content.Content.Height-260) > epsilon {
		t.Errorf("descendant percentage height unexpectedly resolved: target/content = %v/%v, want 260/260",
			target.Content.Height, content.Content.Height)
	}
}


// Stage 1285: a resolved percentage min-height clamp on an auto-height BFC
// must not establish a definite height for deeper percentage constraints.
func TestLayoutNestedBFCResolvedPercentageMinHeightDoesNotEstablishDefiniteness(t *testing.T) {
	source := `<!doctype html><html><head><style>
		html, body { margin: 0; }
		.outer { display: flow-root; height: 400px; }
		.middle { display: flow-root; min-height: 50%; }
		.inner { display: flow-root; box-sizing: border-box; min-height: 50%; padding: 10px 0; border: 5px solid; }
		.target { display: flow-root; height: 50%; }
		.content { height: 40px; }
	</style></head><body><div class="outer"><div class="middle"><div class="inner"><div class="target"><div class="content"></div></div></div></div></div></body></html>`
	doc, err := parseDocument(strings.NewReader(source))
	if err != nil { t.Fatal(err) }
	boxes, err := doc.Layout(800, 600)
	if err != nil { t.Fatal(err) }
	if len(boxes) != 1 || len(boxes[0].Children) != 1 ||
		len(boxes[0].Children[0].Children) != 1 ||
		len(boxes[0].Children[0].Children[0].Children) != 1 ||
		len(boxes[0].Children[0].Children[0].Children[0].Children) != 1 ||
		len(boxes[0].Children[0].Children[0].Children[0].Children[0].Children) != 1 ||
		len(boxes[0].Children[0].Children[0].Children[0].Children[0].Children[0].Children) != 1 {
		t.Fatalf("unexpected nested BFC resolved percentage min-height layout: %+v", boxes)
	}
	outer := boxes[0].Children[0].Children[0]
	middle := outer.Children[0]
	inner := middle.Children[0]
	target := inner.Children[0]
	content := target.Children[0]

	// Middle's 50% min-height resolves to 200px against the definite outer.
	// Middle remains auto-height, so its used min-height does not make the
	// inner's 50% min-height definite. Inner and target retain natural size.
	const epsilon = 1e-9
	verticalEdges := inner.PaddingTop + inner.PaddingBottom + inner.BorderTop + inner.BorderBottom
	if math.Abs(outer.Content.Height-400) > epsilon ||
		math.Abs(middle.Content.Height-200) > epsilon ||
		math.Abs(inner.Content.Height-40) > epsilon ||
		math.Abs(verticalEdges-30) > epsilon {
		t.Errorf("outer/middle/inner content and inner edges = %v/%v/%v/%v, want 400/200/40/30",
			outer.Content.Height, middle.Content.Height, inner.Content.Height, verticalEdges)
	}
	if math.Abs(target.Content.Height-40) > epsilon ||
		math.Abs(content.Content.Height-40) > epsilon {
		t.Errorf("descendant percentage height unexpectedly resolved: target/content = %v/%v, want 40/40",
			target.Content.Height, content.Content.Height)
	}
}


// Stage 1286: a resolved percentage min-height on an auto-height BFC must
// not make a descendant's percentage max-height resolvable.
func TestLayoutNestedBFCResolvedPercentageMinHeightDoesNotResolveDescendantPercentageMaxHeight(t *testing.T) {
	source := `<!doctype html><html><head><style>
		html, body { margin: 0; }
		.outer { display: flow-root; height: 400px; }
		.middle { display: flow-root; min-height: 50%; }
		.inner { display: flow-root; box-sizing: border-box; max-height: 50%; padding: 10px 0; border: 5px solid; }
		.target { display: flow-root; height: 50%; }
		.content { height: 100px; }
	</style></head><body><div class="outer"><div class="middle"><div class="inner"><div class="target"><div class="content"></div></div></div></div></div></body></html>`
	doc, err := parseDocument(strings.NewReader(source))
	if err != nil { t.Fatal(err) }
	boxes, err := doc.Layout(800, 600)
	if err != nil { t.Fatal(err) }
	if len(boxes) != 1 || len(boxes[0].Children) != 1 ||
		len(boxes[0].Children[0].Children) != 1 ||
		len(boxes[0].Children[0].Children[0].Children) != 1 ||
		len(boxes[0].Children[0].Children[0].Children[0].Children) != 1 ||
		len(boxes[0].Children[0].Children[0].Children[0].Children[0].Children) != 1 ||
		len(boxes[0].Children[0].Children[0].Children[0].Children[0].Children[0].Children) != 1 {
		t.Fatalf("unexpected nested BFC percentage max-height layout: %+v", boxes)
	}
	outer := boxes[0].Children[0].Children[0]
	middle := outer.Children[0]
	inner := middle.Children[0]
	target := inner.Children[0]
	content := target.Children[0]

	// Middle's 50% min-height resolves to 200px, but middle remains
	// auto-height. Therefore inner's 50% max-height is indefinite and must
	// not clamp its 100px natural content to 70px after border-box edges.
	const epsilon = 1e-9
	verticalEdges := inner.PaddingTop + inner.PaddingBottom + inner.BorderTop + inner.BorderBottom
	if math.Abs(outer.Content.Height-400) > epsilon ||
		math.Abs(middle.Content.Height-200) > epsilon ||
		math.Abs(inner.Content.Height-100) > epsilon ||
		math.Abs(verticalEdges-30) > epsilon {
		t.Errorf("outer/middle/inner content and inner edges = %v/%v/%v/%v, want 400/200/100/30",
			outer.Content.Height, middle.Content.Height, inner.Content.Height, verticalEdges)
	}
	if math.Abs(target.Content.Height-100) > epsilon ||
		math.Abs(content.Content.Height-100) > epsilon {
		t.Errorf("descendant percentage height unexpectedly resolved: target/content = %v/%v, want 100/100",
			target.Content.Height, content.Content.Height)
	}
}


// Stage 1287: a resolved percentage max-height clamp on an auto-height BFC
// must not make a descendant percentage min-height resolvable.
func TestLayoutNestedBFCResolvedPercentageMaxHeightDoesNotResolveDescendantPercentageMinHeight(t *testing.T) {
	source := `<!doctype html><html><head><style>
		html, body { margin: 0; }
		.outer { display: flow-root; height: 400px; }
		.middle { display: flow-root; max-height: 50%; }
		.inner { display: flow-root; box-sizing: border-box; min-height: 50%; padding: 10px 0; border: 5px solid; }
		.target { display: flow-root; height: 50%; }
		.content { height: 40px; }
		.filler { height: 260px; }
	</style></head><body><div class="outer"><div class="middle"><div class="inner"><div class="target"><div class="content"></div></div></div><div class="filler"></div></div></div></body></html>`
	doc, err := parseDocument(strings.NewReader(source))
	if err != nil { t.Fatal(err) }
	boxes, err := doc.Layout(800, 600)
	if err != nil { t.Fatal(err) }
	if len(boxes) != 1 || len(boxes[0].Children) != 1 ||
		len(boxes[0].Children[0].Children) != 1 ||
		len(boxes[0].Children[0].Children[0].Children) != 1 ||
		len(boxes[0].Children[0].Children[0].Children[0].Children) != 2 ||
		len(boxes[0].Children[0].Children[0].Children[0].Children[0].Children) != 1 ||
		len(boxes[0].Children[0].Children[0].Children[0].Children[0].Children[0].Children) != 1 {
		t.Fatalf("unexpected nested BFC percentage min-height layout: %+v", boxes)
	}
	outer := boxes[0].Children[0].Children[0]
	middle := outer.Children[0]
	inner := middle.Children[0]
	target := inner.Children[0]
	content := target.Children[0]

	// Middle's 50% max-height clamps its auto used height to 200px.
	// Its specified height remains auto, so inner's 50% min-height must
	// remain unresolved instead of raising its border-box to 100px
	// (70px content after the 30px vertical edges).
	const epsilon = 1e-9
	verticalEdges := inner.PaddingTop + inner.PaddingBottom + inner.BorderTop + inner.BorderBottom
	if math.Abs(outer.Content.Height-400) > epsilon ||
		math.Abs(middle.Content.Height-200) > epsilon ||
		math.Abs(inner.Content.Height-40) > epsilon ||
		math.Abs(verticalEdges-30) > epsilon {
		t.Errorf("outer/middle/inner content and inner edges = %v/%v/%v/%v, want 400/200/40/30",
			outer.Content.Height, middle.Content.Height, inner.Content.Height, verticalEdges)
	}
	if math.Abs(target.Content.Height-40) > epsilon ||
		math.Abs(content.Content.Height-40) > epsilon {
		t.Errorf("descendant percentage height unexpectedly resolved: target/content = %v/%v, want 40/40",
			target.Content.Height, content.Content.Height)
	}
}


// Stage 1288: the same percentage-min-height definiteness boundary applies
// when the descendant uses content-box sizing.
func TestLayoutNestedBFCResolvedPercentageMaxHeightDoesNotResolveDescendantContentBoxMinHeight(t *testing.T) {
	source := `<!doctype html><html><head><style>
		html, body { margin: 0; }
		.outer { display: flow-root; height: 400px; }
		.middle { display: flow-root; max-height: 50%; }
		.inner { display: flow-root; box-sizing: content-box; min-height: 50%; padding: 10px 0; border: 5px solid; }
		.target { display: flow-root; height: 50%; }
		.content { height: 40px; }
		.filler { height: 260px; }
	</style></head><body><div class="outer"><div class="middle"><div class="inner"><div class="target"><div class="content"></div></div></div><div class="filler"></div></div></div></body></html>`
	doc, err := parseDocument(strings.NewReader(source))
	if err != nil { t.Fatal(err) }
	boxes, err := doc.Layout(800, 600)
	if err != nil { t.Fatal(err) }
	if len(boxes) != 1 || len(boxes[0].Children) != 1 ||
		len(boxes[0].Children[0].Children) != 1 ||
		len(boxes[0].Children[0].Children[0].Children) != 1 ||
		len(boxes[0].Children[0].Children[0].Children[0].Children) != 2 ||
		len(boxes[0].Children[0].Children[0].Children[0].Children[0].Children) != 1 ||
		len(boxes[0].Children[0].Children[0].Children[0].Children[0].Children[0].Children) != 1 {
		t.Fatalf("unexpected nested content-box percentage min-height layout: %+v", boxes)
	}
	outer := boxes[0].Children[0].Children[0]
	middle := outer.Children[0]
	inner := middle.Children[0]
	target := inner.Children[0]
	content := target.Children[0]

	// The middle's used max-height is 200px, but its specified height is
	// still auto. The inner percentage min-height therefore remains
	// unresolved; content-box sizing would otherwise raise content to 100px.
	const epsilon = 1e-9
	verticalEdges := inner.PaddingTop + inner.PaddingBottom + inner.BorderTop + inner.BorderBottom
	if math.Abs(outer.Content.Height-400) > epsilon ||
		math.Abs(middle.Content.Height-200) > epsilon ||
		math.Abs(inner.Content.Height-40) > epsilon ||
		math.Abs(verticalEdges-30) > epsilon {
		t.Errorf("outer/middle/inner content and inner edges = %v/%v/%v/%v, want 400/200/40/30",
			outer.Content.Height, middle.Content.Height, inner.Content.Height, verticalEdges)
	}
	if math.Abs(target.Content.Height-40) > epsilon ||
		math.Abs(content.Content.Height-40) > epsilon {
		t.Errorf("descendant percentage height unexpectedly resolved: target/content = %v/%v, want 40/40",
			target.Content.Height, content.Content.Height)
	}
}


// Stage 1289: an auto-height BFC between a resolved max-height ancestor
// and a percentage-min-height descendant must not transmit definiteness.
func TestLayoutNestedBFCResolvedPercentageMaxHeightDoesNotResolveGrandchildPercentageMinHeight(t *testing.T) {
	source := `<!doctype html><html><head><style>
		html, body { margin: 0; }
		.outer { display: flow-root; height: 400px; }
		.middle { display: flow-root; max-height: 50%; }
		.wrapper { display: flow-root; }
		.inner { display: flow-root; box-sizing: border-box; min-height: 50%; padding: 10px 0; border: 5px solid; }
		.target { display: flow-root; height: 50%; }
		.content { height: 40px; }
		.wrapper-filler { height: 60px; }
		.filler { height: 260px; }
	</style></head><body><main class="outer"><section class="middle"><article class="wrapper"><aside class="inner"><nav class="target"><p class="content"></p></nav></aside><div class="wrapper-filler"></div></article><footer class="filler"></footer></section></main></body></html>`
	doc, err := parseDocument(strings.NewReader(source))
	if err != nil { t.Fatal(err) }
	boxes, err := doc.Layout(800, 600)
	if err != nil { t.Fatal(err) }

	// Locate fixture nodes by their distinct semantic tags. The layout
	// tree may omit or promote non-box DOM ancestors, so do not assume that
	// html/body occupy fixed child indexes.
	var findBox func([]*LayoutBox, string) *LayoutBox
	findBox = func(nodes []*LayoutBox, tag string) *LayoutBox {
		for _, node := range nodes {
			if node.TagName == tag {
				return node
			}
			if found := findBox(node.Children, tag); found != nil {
				return found
			}
		}
		return nil
	}
	outer := findBox(boxes, "main")
	middle := findBox(boxes, "section")
	wrapper := findBox(boxes, "article")
	inner := findBox(boxes, "aside")
	target := findBox(boxes, "nav")
	content := findBox(boxes, "p")
	if outer == nil || middle == nil || wrapper == nil || inner == nil || target == nil || content == nil {
		t.Fatalf("missing fixture layout boxes: outer=%v middle=%v wrapper=%v inner=%v target=%v content=%v",
			outer, middle, wrapper, inner, target, content)
	}
	findDirectChild := func(parent, child *LayoutBox) bool {
		for _, candidate := range parent.Children {
			if candidate == child {
				return true
			}
		}
		return false
	}
	if !findDirectChild(outer, middle) || !findDirectChild(middle, wrapper) ||
		!findDirectChild(wrapper, inner) || !findDirectChild(inner, target) ||
		!findDirectChild(target, content) {
		t.Fatalf("fixture layout boxes are not in the expected BFC ancestry")
	}

	// The middle's used max-height is 200px, but neither it nor the
	// intermediate auto-height wrapper establishes a definite height for
	// the inner percentage min-height.
	const epsilon = 1e-9
	verticalEdges := inner.PaddingTop + inner.PaddingBottom + inner.BorderTop + inner.BorderBottom
	if math.Abs(outer.Content.Height-400) > epsilon ||
		math.Abs(middle.Content.Height-200) > epsilon ||
		math.Abs(wrapper.Content.Height-130) > epsilon ||
		math.Abs(inner.Content.Height-40) > epsilon ||
		math.Abs(verticalEdges-30) > epsilon {
		t.Errorf("outer/middle/wrapper/inner content and inner edges = %v/%v/%v/%v/%v, want 400/200/130/40/30",
			outer.Content.Height, middle.Content.Height, wrapper.Content.Height, inner.Content.Height, verticalEdges)
	}
	if math.Abs(target.Content.Height-40) > epsilon ||
		math.Abs(content.Content.Height-40) > epsilon {
		t.Errorf("grandchild percentage height unexpectedly resolved: target/content = %v/%v, want 40/40",
			target.Content.Height, content.Content.Height)
	}
}


// Stage 1290: an auto-height BFC between a resolved max-height ancestor
// and a percentage-max-height descendant must not transmit definiteness.
func TestLayoutNestedBFCResolvedPercentageMaxHeightDoesNotResolveGrandchildPercentageMaxHeight(t *testing.T) {
	source := `<!doctype html><html><head><style>
		html, body { margin: 0; }
		.outer { display: flow-root; height: 400px; }
		.middle { display: flow-root; max-height: 50%; }
		.wrapper { display: flow-root; }
		.inner { display: flow-root; box-sizing: border-box; max-height: 50%; padding: 10px 0; border: 5px solid; }
		.target { display: flow-root; height: 50%; }
		.content { height: 100px; }
		.filler { height: 260px; }
	</style></head><body><main class="outer"><section class="middle"><article class="wrapper"><aside class="inner"><nav class="target"><p class="content"></p></nav></aside></article><footer class="filler"></footer></section></main></body></html>`
	doc, err := parseDocument(strings.NewReader(source))
	if err != nil { t.Fatal(err) }
	boxes, err := doc.Layout(800, 600)
	if err != nil { t.Fatal(err) }

	// Locate fixture nodes by their distinct semantic tags. The layout
	// tree may omit or promote non-box DOM ancestors, so do not assume that
	// html/body occupy fixed child indexes.
	var findBox func([]*LayoutBox, string) *LayoutBox
	findBox = func(nodes []*LayoutBox, tag string) *LayoutBox {
		for _, node := range nodes {
			if node.TagName == tag {
				return node
			}
			if found := findBox(node.Children, tag); found != nil {
				return found
			}
		}
		return nil
	}
	outer := findBox(boxes, "main")
	middle := findBox(boxes, "section")
	wrapper := findBox(boxes, "article")
	inner := findBox(boxes, "aside")
	target := findBox(boxes, "nav")
	content := findBox(boxes, "p")
	if outer == nil || middle == nil || wrapper == nil || inner == nil || target == nil || content == nil {
		t.Fatalf("missing fixture layout boxes: outer=%v middle=%v wrapper=%v inner=%v target=%v content=%v",
			outer, middle, wrapper, inner, target, content)
	}
	findDirectChild := func(parent, child *LayoutBox) bool {
		for _, candidate := range parent.Children {
			if candidate == child {
				return true
			}
		}
		return false
	}
	if !findDirectChild(outer, middle) || !findDirectChild(middle, wrapper) ||
		!findDirectChild(wrapper, inner) || !findDirectChild(inner, target) ||
		!findDirectChild(target, content) {
		t.Fatalf("fixture layout boxes are not in the expected BFC ancestry")
	}

	// The middle's used max-height is 200px, but its auto-height wrapper
	// does not establish a definite containing-block height for inner.
	const epsilon = 1e-9
	verticalEdges := inner.PaddingTop + inner.PaddingBottom + inner.BorderTop + inner.BorderBottom
	if math.Abs(outer.Content.Height-400) > epsilon ||
		math.Abs(middle.Content.Height-200) > epsilon ||
		math.Abs(wrapper.Content.Height-130) > epsilon ||
		math.Abs(inner.Content.Height-100) > epsilon ||
		math.Abs(verticalEdges-30) > epsilon {
		t.Errorf("outer/middle/wrapper/inner content and inner edges = %v/%v/%v/%v/%v, want 400/200/130/100/30",
			outer.Content.Height, middle.Content.Height, wrapper.Content.Height, inner.Content.Height, verticalEdges)
	}
	if math.Abs(target.Content.Height-100) > epsilon ||
		math.Abs(content.Content.Height-100) > epsilon {
		t.Errorf("grandchild percentage height unexpectedly resolved: target/content = %v/%v, want 100/100",
			target.Content.Height, content.Content.Height)
	}
}


// Stage 1291: an intermediate auto-height BFC wrapper must not transmit
// resolved percentage min-height definiteness to a grandchild.
func TestLayoutNestedBFCResolvedPercentageMinHeightDoesNotResolveGrandchildPercentageMinHeight(t *testing.T) {
	source := `<!doctype html><html><head><style>
		html, body { margin: 0; }
		.outer { display: flow-root; height: 400px; }
		.middle { display: flow-root; min-height: 50%; }
		.wrapper { display: flow-root; }
		.inner { display: flow-root; box-sizing: border-box; min-height: 50%; padding: 10px 0; border: 5px solid; }
		.target { display: flow-root; height: 50%; }
		.content { height: 40px; }
		.filler { height: 100px; }
	</style></head><body><main class="outer"><section class="middle"><article class="wrapper"><aside class="inner"><nav class="target"><p class="content"></p></nav></aside><footer class="filler"></footer></article></section></main></body></html>`
	doc, err := parseDocument(strings.NewReader(source))
	if err != nil {
		t.Fatal(err)
	}
	boxes, err := doc.Layout(800, 600)
	if err != nil {
		t.Fatal(err)
	}

	var findBox func([]*LayoutBox, string) *LayoutBox
	findBox = func(nodes []*LayoutBox, tag string) *LayoutBox {
		for _, node := range nodes {
			if node.TagName == tag {
				return node
			}
			if found := findBox(node.Children, tag); found != nil {
				return found
			}
		}
		return nil
	}
	outer := findBox(boxes, "main")
	middle := findBox(boxes, "section")
	wrapper := findBox(boxes, "article")
	inner := findBox(boxes, "aside")
	target := findBox(boxes, "nav")
	content := findBox(boxes, "p")
	if outer == nil || middle == nil || wrapper == nil || inner == nil || target == nil || content == nil {
		t.Fatalf("missing fixture layout boxes: outer=%v middle=%v wrapper=%v inner=%v target=%v content=%v",
			outer, middle, wrapper, inner, target, content)
	}
	findDirectChild := func(parent, child *LayoutBox) bool {
		for _, candidate := range parent.Children {
			if candidate == child {
				return true
			}
		}
		return false
	}
	if !findDirectChild(outer, middle) || !findDirectChild(middle, wrapper) ||
		!findDirectChild(wrapper, inner) || !findDirectChild(inner, target) ||
		!findDirectChild(target, content) {
		t.Fatalf("fixture layout boxes are not in the expected BFC ancestry")
	}

	// The middle's 50% min-height resolves to 200px against the outer's
	// definite 400px height. The wrapper remains auto-height, so its used
	// 170px content height must not make inner's 50% min-height definite.
	// If definiteness leaked, inner's border-box minimum would be 85px and
	// its content would grow from 40px to 55px.
	const epsilon = 1e-9
	verticalEdges := inner.PaddingTop + inner.PaddingBottom + inner.BorderTop + inner.BorderBottom
	if math.Abs(outer.Content.Height-400) > epsilon ||
		math.Abs(middle.Content.Height-200) > epsilon ||
		math.Abs(wrapper.Content.Height-170) > epsilon ||
		math.Abs(inner.Content.Height-40) > epsilon ||
		math.Abs(verticalEdges-30) > epsilon {
		t.Errorf("outer/middle/wrapper/inner content and inner edges = %v/%v/%v/%v/%v, want 400/200/170/40/30",
			outer.Content.Height, middle.Content.Height, wrapper.Content.Height, inner.Content.Height, verticalEdges)
	}
	if math.Abs(target.Content.Height-40) > epsilon ||
		math.Abs(content.Content.Height-40) > epsilon {
		t.Errorf("grandchild percentage height unexpectedly resolved: target/content = %v/%v, want 40/40",
			target.Content.Height, content.Content.Height)
	}
}

// Stage 1292: an auto-height BFC wrapper must not transmit resolved
// percentage min-height definiteness to a grandchild percentage max-height.
func TestLayoutNestedBFCResolvedPercentageMinHeightDoesNotResolveGrandchildPercentageMaxHeight(t *testing.T) {
	source := `<!doctype html><html><head><style>
		html, body { margin: 0; }
		.outer { display: flow-root; height: 400px; }
		.middle { display: flow-root; min-height: 50%; }
		.wrapper { display: flow-root; }
		.inner { display: flow-root; box-sizing: border-box; max-height: 50%; padding: 10px 0; border: 5px solid; }
		.target { display: flow-root; height: 50%; }
		.content { height: 100px; }
		.filler { height: 40px; }
	</style></head><body><main class="outer"><section class="middle"><article class="wrapper"><aside class="inner"><nav class="target"><p class="content"></p></nav></aside></article><footer class="filler"></footer></section></main></body></html>`
	doc, err := parseDocument(strings.NewReader(source))
	if err != nil {
		t.Fatal(err)
	}
	boxes, err := doc.Layout(800, 600)
	if err != nil {
		t.Fatal(err)
	}

	var findBox func([]*LayoutBox, string) *LayoutBox
	findBox = func(nodes []*LayoutBox, tag string) *LayoutBox {
		for _, node := range nodes {
			if node.TagName == tag {
				return node
			}
			if found := findBox(node.Children, tag); found != nil {
				return found
			}
		}
		return nil
	}
	outer := findBox(boxes, "main")
	middle := findBox(boxes, "section")
	wrapper := findBox(boxes, "article")
	inner := findBox(boxes, "aside")
	target := findBox(boxes, "nav")
	content := findBox(boxes, "p")
	if outer == nil || middle == nil || wrapper == nil || inner == nil || target == nil || content == nil {
		t.Fatalf("missing fixture layout boxes: outer=%v middle=%v wrapper=%v inner=%v target=%v content=%v",
			outer, middle, wrapper, inner, target, content)
	}
	findDirectChild := func(parent, child *LayoutBox) bool {
		for _, candidate := range parent.Children {
			if candidate == child {
				return true
			}
		}
		return false
	}
	if !findDirectChild(outer, middle) || !findDirectChild(middle, wrapper) ||
		!findDirectChild(wrapper, inner) || !findDirectChild(inner, target) ||
		!findDirectChild(target, content) {
		t.Fatalf("fixture layout boxes are not in the expected BFC ancestry")
	}

	// The middle's 50% min-height resolves to 200px against the outer's
	// definite 400px height. Its natural content is only 170px, so the
	// min-height expands it. The wrapper remains auto-height at 130px;
	// that used height must not resolve inner's percentage max-height.
	// If definiteness leaked, the 50% border-box max-height would clamp
	// inner's 130px border-box to 65px (35px content).
	const epsilon = 1e-9
	verticalEdges := inner.PaddingTop + inner.PaddingBottom + inner.BorderTop + inner.BorderBottom
	if math.Abs(outer.Content.Height-400) > epsilon ||
		math.Abs(middle.Content.Height-200) > epsilon ||
		math.Abs(wrapper.Content.Height-130) > epsilon ||
		math.Abs(inner.Content.Height-100) > epsilon ||
		math.Abs(verticalEdges-30) > epsilon {
		t.Errorf("outer/middle/wrapper/inner content and inner edges = %v/%v/%v/%v/%v, want 400/200/130/100/30",
			outer.Content.Height, middle.Content.Height, wrapper.Content.Height, inner.Content.Height, verticalEdges)
	}
	if math.Abs(target.Content.Height-100) > epsilon ||
		math.Abs(content.Content.Height-100) > epsilon {
		t.Errorf("grandchild percentage height unexpectedly resolved: target/content = %v/%v, want 100/100",
			target.Content.Height, content.Content.Height)
	}
}

// Stage 1293: transitive definiteness isolation also applies to content-box
// percentage max-height on an inner auto-height BFC.
func TestLayoutNestedBFCResolvedPercentageMinHeightDoesNotResolveGrandchildContentBoxPercentageMaxHeight(t *testing.T) {
	source := `<!doctype html><html><head><style>
		html, body { margin: 0; }
		.outer { display: flow-root; height: 400px; }
		.middle { display: flow-root; min-height: 50%; }
		.wrapper { display: flow-root; }
		.inner { display: flow-root; max-height: 50%; padding: 10px 0; border: 5px solid; }
		.target { display: flow-root; height: 50%; }
		.content { height: 100px; }
		.filler { height: 40px; }
	</style></head><body><main class="outer"><section class="middle"><article class="wrapper"><aside class="inner"><nav class="target"><p class="content"></p></nav></aside></article><footer class="filler"></footer></section></main></body></html>`
	doc, err := parseDocument(strings.NewReader(source))
	if err != nil {
		t.Fatal(err)
	}
	boxes, err := doc.Layout(800, 600)
	if err != nil {
		t.Fatal(err)
	}

	var findBox func([]*LayoutBox, string) *LayoutBox
	findBox = func(nodes []*LayoutBox, tag string) *LayoutBox {
		for _, node := range nodes {
			if node.TagName == tag {
				return node
			}
			if found := findBox(node.Children, tag); found != nil {
				return found
			}
		}
		return nil
	}
	outer := findBox(boxes, "main")
	middle := findBox(boxes, "section")
	wrapper := findBox(boxes, "article")
	inner := findBox(boxes, "aside")
	target := findBox(boxes, "nav")
	content := findBox(boxes, "p")
	if outer == nil || middle == nil || wrapper == nil || inner == nil || target == nil || content == nil {
		t.Fatalf("missing fixture layout boxes: outer=%v middle=%v wrapper=%v inner=%v target=%v content=%v",
			outer, middle, wrapper, inner, target, content)
	}
	findDirectChild := func(parent, child *LayoutBox) bool {
		for _, candidate := range parent.Children {
			if candidate == child {
				return true
			}
		}
		return false
	}
	if !findDirectChild(outer, middle) || !findDirectChild(middle, wrapper) ||
		!findDirectChild(wrapper, inner) || !findDirectChild(inner, target) ||
		!findDirectChild(target, content) {
		t.Fatalf("fixture layout boxes are not in the expected BFC ancestry")
	}

	// The middle's min-height resolves to 200px, but the wrapper remains
	// auto-height at 130px. Its used height must not resolve inner's
	// content-box max-height: inner content stays 100px rather than being
	// incorrectly clamped to 65px.
	const epsilon = 1e-9
	verticalEdges := inner.PaddingTop + inner.PaddingBottom + inner.BorderTop + inner.BorderBottom
	if math.Abs(outer.Content.Height-400) > epsilon ||
		math.Abs(middle.Content.Height-200) > epsilon ||
		math.Abs(wrapper.Content.Height-130) > epsilon ||
		math.Abs(inner.Content.Height-100) > epsilon ||
		math.Abs(verticalEdges-30) > epsilon {
		t.Errorf("outer/middle/wrapper/inner content and inner edges = %v/%v/%v/%v/%v, want 400/200/130/100/30",
			outer.Content.Height, middle.Content.Height, wrapper.Content.Height, inner.Content.Height, verticalEdges)
	}
	if math.Abs(target.Content.Height-100) > epsilon ||
		math.Abs(content.Content.Height-100) > epsilon {
		t.Errorf("grandchild percentage height unexpectedly resolved: target/content = %v/%v, want 100/100",
			target.Content.Height, content.Content.Height)
	}
}


// Stage 1294: a resolved percentage max-height and an auto-height BFC
// wrapper must not make a grandchild content-box percentage max-height definite.
func TestLayoutNestedBFCResolvedPercentageMaxHeightDoesNotResolveGrandchildContentBoxPercentageMaxHeight(t *testing.T) {
	source := `<!doctype html><html><head><style>
		html, body { margin: 0; }
		.outer { display: flow-root; height: 400px; }
		.middle { display: flow-root; max-height: 50%; }
		.wrapper { display: flow-root; }
		.inner { display: flow-root; box-sizing: content-box; max-height: 50%; padding: 10px 0; border: 5px solid; }
		.target { display: flow-root; height: 50%; }
		.content { height: 100px; }
		.filler { height: 260px; }
	</style></head><body><main class="outer"><section class="middle"><article class="wrapper"><aside class="inner"><nav class="target"><p class="content"></p></nav></aside></article><footer class="filler"></footer></section></main></body></html>`
	doc, err := parseDocument(strings.NewReader(source))
	if err != nil {
		t.Fatal(err)
	}
	boxes, err := doc.Layout(800, 600)
	if err != nil {
		t.Fatal(err)
	}

	var findBox func([]*LayoutBox, string) *LayoutBox
	findBox = func(nodes []*LayoutBox, tag string) *LayoutBox {
		for _, node := range nodes {
			if node.TagName == tag {
				return node
			}
			if found := findBox(node.Children, tag); found != nil {
				return found
			}
		}
		return nil
	}
	outer := findBox(boxes, "main")
	middle := findBox(boxes, "section")
	wrapper := findBox(boxes, "article")
	inner := findBox(boxes, "aside")
	target := findBox(boxes, "nav")
	content := findBox(boxes, "p")
	if outer == nil || middle == nil || wrapper == nil || inner == nil || target == nil || content == nil {
		t.Fatalf("missing fixture layout boxes: outer=%v middle=%v wrapper=%v inner=%v target=%v content=%v",
			outer, middle, wrapper, inner, target, content)
	}
	findDirectChild := func(parent, child *LayoutBox) bool {
		for _, candidate := range parent.Children {
			if candidate == child {
				return true
			}
		}
		return false
	}
	if !findDirectChild(outer, middle) || !findDirectChild(middle, wrapper) ||
		!findDirectChild(wrapper, inner) || !findDirectChild(inner, target) ||
		!findDirectChild(target, content) {
		t.Fatalf("fixture layout boxes are not in the expected BFC ancestry")
	}

	// Middle clamps to 200px, but its specified height remains auto. The
	// wrapper's 130px used height therefore cannot resolve inner's 50%
	// content-box max-height; inner must retain its natural 100px content.
	// Incorrect resolution would clamp inner content to 65px.
	const epsilon = 1e-9
	verticalEdges := inner.PaddingTop + inner.PaddingBottom + inner.BorderTop + inner.BorderBottom
	if math.Abs(outer.Content.Height-400) > epsilon ||
		math.Abs(middle.Content.Height-200) > epsilon ||
		math.Abs(wrapper.Content.Height-130) > epsilon ||
		math.Abs(inner.Content.Height-100) > epsilon ||
		math.Abs(verticalEdges-30) > epsilon {
		t.Errorf("outer/middle/wrapper/inner content and inner edges = %v/%v/%v/%v/%v, want 400/200/130/100/30",
			outer.Content.Height, middle.Content.Height, wrapper.Content.Height, inner.Content.Height, verticalEdges)
	}
	if math.Abs(target.Content.Height-100) > epsilon ||
		math.Abs(content.Content.Height-100) > epsilon {
		t.Errorf("grandchild percentage height unexpectedly resolved: target/content = %v/%v, want 100/100",
			target.Content.Height, content.Content.Height)
	}
}


// Stage 1295: a resolved percentage max-height must not make an
// auto-height BFC wrapper definite for a grandchild content-box min-height.
func TestLayoutNestedBFCResolvedPercentageMaxHeightDoesNotResolveGrandchildContentBoxPercentageMinHeight(t *testing.T) {
	source := `<!doctype html><html><head><style>
		html, body { margin: 0; }
		.outer { display: flow-root; height: 400px; }
		.middle { display: flow-root; max-height: 50%; }
		.wrapper { display: flow-root; }
		.inner { display: flow-root; box-sizing: content-box; min-height: 50%; padding: 10px 0; border: 5px solid; }
		.target { display: flow-root; height: 50%; }
		.content { height: 40px; }
		.wrapper-filler { height: 60px; }
		.filler { height: 260px; }
	</style></head><body><main class="outer"><section class="middle"><article class="wrapper"><aside class="inner"><nav class="target"><p class="content"></p></nav></aside><div class="wrapper-filler"></div></article><footer class="filler"></footer></section></main></body></html>`
	doc, err := parseDocument(strings.NewReader(source))
	if err != nil {
		t.Fatal(err)
	}
	boxes, err := doc.Layout(800, 600)
	if err != nil {
		t.Fatal(err)
	}

	var findBox func([]*LayoutBox, string) *LayoutBox
	findBox = func(nodes []*LayoutBox, tag string) *LayoutBox {
		for _, node := range nodes {
			if node.TagName == tag {
				return node
			}
			if found := findBox(node.Children, tag); found != nil {
				return found
			}
		}
		return nil
	}
	outer := findBox(boxes, "main")
	middle := findBox(boxes, "section")
	wrapper := findBox(boxes, "article")
	wrapperFiller := findBox(boxes, "div")
	inner := findBox(boxes, "aside")
	target := findBox(boxes, "nav")
	content := findBox(boxes, "p")
	if outer == nil || middle == nil || wrapper == nil || wrapperFiller == nil || inner == nil || target == nil || content == nil {
		t.Fatalf("missing fixture layout boxes: outer=%v middle=%v wrapper=%v wrapperFiller=%v inner=%v target=%v content=%v",
			outer, middle, wrapper, wrapperFiller, inner, target, content)
	}
	findDirectChild := func(parent, child *LayoutBox) bool {
		for _, candidate := range parent.Children {
			if candidate == child {
				return true
			}
		}
		return false
	}
	if !findDirectChild(outer, middle) || !findDirectChild(middle, wrapper) ||
		!findDirectChild(wrapper, inner) || !findDirectChild(wrapper, wrapperFiller) || !findDirectChild(inner, target) ||
		!findDirectChild(target, content) {
		t.Fatalf("fixture layout boxes are not in the expected BFC ancestry")
	}

	// Middle clamps to 200px, but its specified height remains auto. The
	// wrapper's 130px used height cannot resolve inner's 50% content-box
	// min-height; inner therefore retains its natural 40px content.
	// Incorrect resolution would raise inner content to 65px.
	const epsilon = 1e-9
	verticalEdges := inner.PaddingTop + inner.PaddingBottom + inner.BorderTop + inner.BorderBottom
	if math.Abs(outer.Content.Height-400) > epsilon ||
		math.Abs(middle.Content.Height-200) > epsilon ||
		math.Abs(wrapper.Content.Height-130) > epsilon ||
		math.Abs(inner.Content.Height-40) > epsilon ||
		math.Abs(verticalEdges-30) > epsilon {
		t.Errorf("outer/middle/wrapper/inner content and inner edges = %v/%v/%v/%v/%v, want 400/200/130/40/30",
			outer.Content.Height, middle.Content.Height, wrapper.Content.Height, inner.Content.Height, verticalEdges)
	}
	if math.Abs(target.Content.Height-40) > epsilon ||
		math.Abs(content.Content.Height-40) > epsilon {
		t.Errorf("grandchild percentage height unexpectedly resolved: target/content = %v/%v, want 40/40",
			target.Content.Height, content.Content.Height)
	}
}


// Stage 1296: unresolved content-box percentage min/max constraints must
// remain unresolved together; min-height must not be resolved from an
// intermediate auto-height BFC wrapper when max-height is also present.
func TestLayoutNestedBFCResolvedPercentageMaxHeightDoesNotResolveGrandchildContentBoxPercentageMinMaxHeight(t *testing.T) {
	source := `<!doctype html><html><head><style>
		html, body { margin: 0; }
		.outer { display: flow-root; height: 400px; }
		.middle { display: flow-root; max-height: 50%; }
		.wrapper { display: flow-root; }
		.inner { display: flow-root; box-sizing: content-box; min-height: 60%; max-height: 40%; padding: 10px 0; border: 5px solid; }
		.target { display: flow-root; height: 50%; }
		.content { height: 40px; }
		.wrapper-filler { height: 60px; }
		.filler { height: 260px; }
	</style></head><body><main class="outer"><section class="middle"><article class="wrapper"><aside class="inner"><nav class="target"><p class="content"></p></nav></aside><div class="wrapper-filler"></div></article><footer class="filler"></footer></section></main></body></html>`
	doc, err := parseDocument(strings.NewReader(source))
	if err != nil {
		t.Fatal(err)
	}
	boxes, err := doc.Layout(800, 600)
	if err != nil {
		t.Fatal(err)
	}

	var findBox func([]*LayoutBox, string) *LayoutBox
	findBox = func(nodes []*LayoutBox, tag string) *LayoutBox {
		for _, node := range nodes {
			if node.TagName == tag {
				return node
			}
			if found := findBox(node.Children, tag); found != nil {
				return found
			}
		}
		return nil
	}
	outer := findBox(boxes, "main")
	middle := findBox(boxes, "section")
	wrapper := findBox(boxes, "article")
	inner := findBox(boxes, "aside")
	target := findBox(boxes, "nav")
	content := findBox(boxes, "p")
	if outer == nil || middle == nil || wrapper == nil || inner == nil || target == nil || content == nil {
		t.Fatalf("missing fixture layout boxes: outer=%v middle=%v wrapper=%v inner=%v target=%v content=%v",
			outer, middle, wrapper, inner, target, content)
	}
	findDirectChild := func(parent, child *LayoutBox) bool {
		for _, candidate := range parent.Children {
			if candidate == child {
				return true
			}
		}
		return false
	}
	if !findDirectChild(outer, middle) || !findDirectChild(middle, wrapper) ||
		!findDirectChild(wrapper, inner) || !findDirectChild(inner, target) ||
		!findDirectChild(target, content) {
		t.Fatalf("fixture layout boxes are not in the expected BFC ancestry")
	}

	// The wrapper is 130px tall, but remains auto-sized. Neither percentage
	// constraint on the inner content box may resolve against that used
	// height. If both resolved, min-height (78px) wins over max-height
	// (52px), so the expected natural 40px content would become 78px.
	const epsilon = 1e-9
	verticalEdges := inner.PaddingTop + inner.PaddingBottom + inner.BorderTop + inner.BorderBottom
	if math.Abs(outer.Content.Height-400) > epsilon ||
		math.Abs(middle.Content.Height-200) > epsilon ||
		math.Abs(wrapper.Content.Height-130) > epsilon ||
		math.Abs(inner.Content.Height-40) > epsilon ||
		math.Abs(verticalEdges-30) > epsilon {
		t.Errorf("outer/middle/wrapper/inner content and inner edges = %v/%v/%v/%v/%v, want 400/200/130/40/30",
			outer.Content.Height, middle.Content.Height, wrapper.Content.Height, inner.Content.Height, verticalEdges)
	}
	if math.Abs(target.Content.Height-40) > epsilon ||
		math.Abs(content.Content.Height-40) > epsilon {
		t.Errorf("grandchild percentage height unexpectedly resolved: target/content = %v/%v, want 40/40",
			target.Content.Height, content.Content.Height)
	}
}


func TestLayoutNestedBFCResolvedPercentageMinMaxHeightDoesNotResolveGrandchildContentBoxPercentageMinMaxHeight(t *testing.T) {
	source := `<!doctype html><html><head><style>
		html, body { margin: 0; }
		.outer { display: flow-root; height: 400px; }
		.middle { display: flow-root; min-height: 25%; max-height: 50%; }
		.wrapper { display: flow-root; }
		.inner { display: flow-root; box-sizing: content-box; min-height: 60%; max-height: 40%; padding: 10px 0; border: 5px solid; }
		.target { display: flow-root; height: 50%; }
		.content { height: 40px; }
		.wrapper-filler { height: 60px; }
		.filler { height: 260px; }
	</style></head><body><main class="outer"><section class="middle"><article class="wrapper"><aside class="inner"><nav class="target"><p class="content"></p></nav></aside><div class="wrapper-filler"></div></article><footer class="filler"></footer></section></main></body></html>`
	doc, err := parseDocument(strings.NewReader(source))
	if err != nil {
		t.Fatal(err)
	}
	boxes, err := doc.Layout(800, 600)
	if err != nil {
		t.Fatal(err)
	}

	var findBox func([]*LayoutBox, string) *LayoutBox
	findBox = func(nodes []*LayoutBox, tag string) *LayoutBox {
		for _, node := range nodes {
			if node.TagName == tag {
				return node
			}
			if found := findBox(node.Children, tag); found != nil {
				return found
			}
		}
		return nil
	}
	outer := findBox(boxes, "main")
	middle := findBox(boxes, "section")
	wrapper := findBox(boxes, "article")
	wrapperFiller := findBox(boxes, "div")
	inner := findBox(boxes, "aside")
	target := findBox(boxes, "nav")
	content := findBox(boxes, "p")
	if outer == nil || middle == nil || wrapper == nil || wrapperFiller == nil || inner == nil || target == nil || content == nil {
		t.Fatalf("missing fixture layout boxes: outer=%v middle=%v wrapper=%v wrapperFiller=%v inner=%v target=%v content=%v",
			outer, middle, wrapper, wrapperFiller, inner, target, content)
	}
	findDirectChild := func(parent, child *LayoutBox) bool {
		for _, candidate := range parent.Children {
			if candidate == child {
				return true
			}
		}
		return false
	}
	if !findDirectChild(outer, middle) || !findDirectChild(middle, wrapper) ||
		!findDirectChild(wrapper, inner) || !findDirectChild(wrapper, wrapperFiller) || !findDirectChild(inner, target) ||
		!findDirectChild(target, content) {
		t.Fatalf("fixture layout boxes are not in the expected BFC ancestry")
	}

	// The middle has paired percentage min/max constraints and clamps to 200px,
	// but its specified height remains auto. The intermediate wrapper's used
	// 130px auto height must not resolve the inner percentage constraints.
	// If both resolved, min-height (78px) wins over max-height (52px).
	const epsilon = 1e-9
	verticalEdges := inner.PaddingTop + inner.PaddingBottom + inner.BorderTop + inner.BorderBottom
	if math.Abs(outer.Content.Height-400) > epsilon ||
		math.Abs(middle.Content.Height-200) > epsilon ||
		math.Abs(wrapper.Content.Height-130) > epsilon ||
		math.Abs(inner.Content.Height-40) > epsilon ||
		math.Abs(verticalEdges-30) > epsilon {
		t.Errorf("outer/middle/wrapper/inner content and inner edges = %v/%v/%v/%v/%v, want 400/200/130/40/30",
			outer.Content.Height, middle.Content.Height, wrapper.Content.Height, inner.Content.Height, verticalEdges)
	}
	if math.Abs(target.Content.Height-40) > epsilon ||
		math.Abs(content.Content.Height-40) > epsilon {
		t.Errorf("grandchild percentage height unexpectedly resolved: target/content = %v/%v, want 40/40",
			target.Content.Height, content.Content.Height)
	}
}



func TestLayoutNestedBFCResolvedPercentageMinHeightDoesNotResolveGrandchildContentBoxPercentageMinMaxHeight(t *testing.T) {
	source := `<!doctype html><html><head><style>
		html, body { margin: 0; }
		.outer { display: flow-root; height: 400px; }
		.middle { display: flow-root; min-height: 50%; max-height: 25%; }
		.wrapper { display: flow-root; }
		.inner { display: flow-root; box-sizing: content-box; min-height: 60%; max-height: 40%; padding: 10px 0; border: 5px solid; }
		.target { display: flow-root; height: 50%; }
		.content { height: 40px; }
		.wrapper-filler { height: 60px; }
		.filler { height: 260px; }
	</style></head><body><main class="outer"><section class="middle"><article class="wrapper"><aside class="inner"><nav class="target"><p class="content"></p></nav></aside><div class="wrapper-filler"></div></article><footer class="filler"></footer></section></main></body></html>`
	doc, err := parseDocument(strings.NewReader(source))
	if err != nil {
		t.Fatal(err)
	}
	boxes, err := doc.Layout(800, 600)
	if err != nil {
		t.Fatal(err)
	}

	var findBox func([]*LayoutBox, string) *LayoutBox
	findBox = func(nodes []*LayoutBox, tag string) *LayoutBox {
		for _, node := range nodes {
			if node.TagName == tag {
				return node
			}
			if found := findBox(node.Children, tag); found != nil {
				return found
			}
		}
		return nil
	}
	outer := findBox(boxes, "main")
	middle := findBox(boxes, "section")
	wrapper := findBox(boxes, "article")
	wrapperFiller := findBox(boxes, "div")
	inner := findBox(boxes, "aside")
	target := findBox(boxes, "nav")
	content := findBox(boxes, "p")
	if outer == nil || middle == nil || wrapper == nil || wrapperFiller == nil || inner == nil || target == nil || content == nil {
		t.Fatalf("missing fixture layout boxes: outer=%v middle=%v wrapper=%v wrapperFiller=%v inner=%v target=%v content=%v",
			outer, middle, wrapper, wrapperFiller, inner, target, content)
	}
	findDirectChild := func(parent, child *LayoutBox) bool {
		for _, candidate := range parent.Children {
			if candidate == child {
				return true
			}
		}
		return false
	}
	if !findDirectChild(outer, middle) || !findDirectChild(middle, wrapper) ||
		!findDirectChild(wrapper, inner) || !findDirectChild(wrapper, wrapperFiller) || !findDirectChild(inner, target) ||
		!findDirectChild(target, content) {
		t.Fatalf("fixture layout boxes are not in the expected BFC ancestry")
	}

	// The middle's percentage min-height wins over its smaller percentage
	// max-height (200px over 100px), but its specified height remains auto.
	// That used height and the wrapper's 130px auto height must not resolve
	// the inner content-box percentage constraints. If resolved, inner
	// min-height (78px) wins over max-height (52px).
	const epsilon = 1e-9
	verticalEdges := inner.PaddingTop + inner.PaddingBottom + inner.BorderTop + inner.BorderBottom
	if math.Abs(outer.Content.Height-400) > epsilon ||
		math.Abs(middle.Content.Height-200) > epsilon ||
		math.Abs(wrapper.Content.Height-130) > epsilon ||
		math.Abs(inner.Content.Height-40) > epsilon ||
		math.Abs(verticalEdges-30) > epsilon {
		t.Errorf("outer/middle/wrapper/inner content and inner edges = %v/%v/%v/%v/%v, want 400/200/130/40/30",
			outer.Content.Height, middle.Content.Height, wrapper.Content.Height, inner.Content.Height, verticalEdges)
	}
	if math.Abs(target.Content.Height-40) > epsilon ||
		math.Abs(content.Content.Height-40) > epsilon {
		t.Errorf("grandchild percentage height unexpectedly resolved: target/content = %v/%v, want 40/40",
			target.Content.Height, content.Content.Height)
	}
}




func TestLayoutNestedBFCMultipleAutoHeightBFCWrappersDoNotResolveGrandchildContentBoxPercentageMinMaxHeight(t *testing.T) {
	source := `<!doctype html><html><head><style>
		html, body { margin: 0; }
		.outer { display: flow-root; height: 400px; }
		.middle { display: flow-root; min-height: 25%; max-height: 50%; }
		.wrapper { display: flow-root; }
		.nested { display: flow-root; }
		.inner { display: flow-root; box-sizing: content-box; min-height: 60%; max-height: 40%; padding: 10px 0; border: 5px solid; }
		.target { display: flow-root; height: 50%; }
		.content { height: 40px; }
		.wrapper-filler { height: 60px; }
		.filler { height: 260px; }
	</style></head><body><main class="outer"><section class="middle"><article class="wrapper"><header class="nested"><aside class="inner"><nav class="target"><p class="content"></p></nav></aside><div class="wrapper-filler"></div></header></article><footer class="filler"></footer></section></main></body></html>`
	doc, err := parseDocument(strings.NewReader(source))
	if err != nil {
		t.Fatal(err)
	}
	boxes, err := doc.Layout(800, 600)
	if err != nil {
		t.Fatal(err)
	}

	var findBox func([]*LayoutBox, string) *LayoutBox
	findBox = func(nodes []*LayoutBox, tag string) *LayoutBox {
		for _, node := range nodes {
			if node.TagName == tag {
				return node
			}
			if found := findBox(node.Children, tag); found != nil {
				return found
			}
		}
		return nil
	}
	outer := findBox(boxes, "main")
	middle := findBox(boxes, "section")
	wrapper := findBox(boxes, "article")
	nested := findBox(boxes, "header")
	wrapperFiller := findBox(boxes, "div")
	inner := findBox(boxes, "aside")
	target := findBox(boxes, "nav")
	content := findBox(boxes, "p")
	if outer == nil || middle == nil || wrapper == nil || nested == nil || wrapperFiller == nil || inner == nil || target == nil || content == nil {
		t.Fatalf("missing fixture layout boxes: outer=%v middle=%v wrapper=%v nested=%v wrapperFiller=%v inner=%v target=%v content=%v",
			outer, middle, wrapper, nested, wrapperFiller, inner, target, content)
	}
	findDirectChild := func(parent, child *LayoutBox) bool {
		for _, candidate := range parent.Children {
			if candidate == child {
				return true
			}
		}
		return false
	}
	if !findDirectChild(outer, middle) || !findDirectChild(middle, wrapper) ||
		!findDirectChild(wrapper, nested) || !findDirectChild(nested, inner) || !findDirectChild(nested, wrapperFiller) || !findDirectChild(inner, target) ||
		!findDirectChild(target, content) {
		t.Fatalf("fixture layout boxes are not in the expected BFC ancestry")
	}

	// Two consecutive intermediate BFC wrappers are auto-sized to 130px.
	// Neither used auto height may resolve the inner content-box percentages.
	// If both resolved, min-height (78px) wins over max-height (52px).
	const epsilon = 1e-9
	verticalEdges := inner.PaddingTop + inner.PaddingBottom + inner.BorderTop + inner.BorderBottom
	if math.Abs(outer.Content.Height-400) > epsilon ||
		math.Abs(middle.Content.Height-200) > epsilon ||
		math.Abs(wrapper.Content.Height-130) > epsilon ||
		math.Abs(nested.Content.Height-130) > epsilon ||
		math.Abs(inner.Content.Height-40) > epsilon ||
		math.Abs(verticalEdges-30) > epsilon {
		t.Errorf("outer/middle/wrapper/nested/inner content and inner edges = %v/%v/%v/%v/%v/%v, want 400/200/130/130/40/30",
			outer.Content.Height, middle.Content.Height, wrapper.Content.Height, nested.Content.Height, inner.Content.Height, verticalEdges)
	}
	if math.Abs(target.Content.Height-40) > epsilon ||
		math.Abs(content.Content.Height-40) > epsilon {
		t.Errorf("grandchild percentage height unexpectedly resolved: target/content = %v/%v, want 40/40",
			target.Content.Height, content.Content.Height)
	}
}





func TestLayoutNestedBFCOverflowAutoHeightWrapperDoesNotResolveGrandchildContentBoxPercentageMinMaxHeight(t *testing.T) {
	source := `<!doctype html><html><head><style>
		html, body { margin: 0; }
		.outer { display: flow-root; height: 400px; }
		.middle { display: flow-root; min-height: 25%; max-height: 50%; }
		.wrapper { display: flow-root; }
		.nested { overflow: hidden; }
		.inner { display: flow-root; box-sizing: content-box; min-height: 60%; max-height: 40%; padding: 10px 0; border: 5px solid; }
		.target { display: flow-root; height: 50%; }
		.content { height: 40px; }
		.wrapper-filler { height: 60px; }
		.filler { height: 260px; }
	</style></head><body><main class="outer"><section class="middle"><article class="wrapper"><header class="nested"><aside class="inner"><nav class="target"><p class="content"></p></nav></aside><div class="wrapper-filler"></div></header></article><footer class="filler"></footer></section></main></body></html>`
	doc, err := parseDocument(strings.NewReader(source))
	if err != nil {
		t.Fatal(err)
	}
	boxes, err := doc.Layout(800, 600)
	if err != nil {
		t.Fatal(err)
	}

	var findBox func([]*LayoutBox, string) *LayoutBox
	findBox = func(nodes []*LayoutBox, tag string) *LayoutBox {
		for _, node := range nodes {
			if node.TagName == tag {
				return node
			}
			if found := findBox(node.Children, tag); found != nil {
				return found
			}
		}
		return nil
	}
	outer := findBox(boxes, "main")
	middle := findBox(boxes, "section")
	wrapper := findBox(boxes, "article")
	nested := findBox(boxes, "header")
	wrapperFiller := findBox(boxes, "div")
	inner := findBox(boxes, "aside")
	target := findBox(boxes, "nav")
	content := findBox(boxes, "p")
	if outer == nil || middle == nil || wrapper == nil || nested == nil || wrapperFiller == nil || inner == nil || target == nil || content == nil {
		t.Fatalf("missing fixture layout boxes: outer=%v middle=%v wrapper=%v nested=%v wrapperFiller=%v inner=%v target=%v content=%v",
			outer, middle, wrapper, nested, wrapperFiller, inner, target, content)
	}
	findDirectChild := func(parent, child *LayoutBox) bool {
		for _, candidate := range parent.Children {
			if candidate == child {
				return true
			}
		}
		return false
	}
	if !findDirectChild(outer, middle) || !findDirectChild(middle, wrapper) ||
		!findDirectChild(wrapper, nested) || !findDirectChild(nested, inner) || !findDirectChild(nested, wrapperFiller) || !findDirectChild(inner, target) ||
		!findDirectChild(target, content) {
		t.Fatalf("fixture layout boxes are not in the expected BFC ancestry")
	}

	// The outer wrapper establishes a flow-root BFC and the nested wrapper
	// establishes a BFC through overflow:hidden. Neither auto used height may
	// resolve the inner content-box percentages. If resolved, min-height
	// (78px) wins over max-height (52px).
	const epsilon = 1e-9
	verticalEdges := inner.PaddingTop + inner.PaddingBottom + inner.BorderTop + inner.BorderBottom
	if math.Abs(outer.Content.Height-400) > epsilon ||
		math.Abs(middle.Content.Height-200) > epsilon ||
		math.Abs(wrapper.Content.Height-130) > epsilon ||
		math.Abs(nested.Content.Height-130) > epsilon ||
		math.Abs(inner.Content.Height-40) > epsilon ||
		math.Abs(verticalEdges-30) > epsilon {
		t.Errorf("outer/middle/wrapper/nested/inner content and inner edges = %v/%v/%v/%v/%v/%v, want 400/200/130/130/40/30",
			outer.Content.Height, middle.Content.Height, wrapper.Content.Height, nested.Content.Height, inner.Content.Height, verticalEdges)
	}
	if math.Abs(target.Content.Height-40) > epsilon ||
		math.Abs(content.Content.Height-40) > epsilon {
		t.Errorf("grandchild percentage height unexpectedly resolved: target/content = %v/%v, want 40/40",
			target.Content.Height, content.Content.Height)
	}
}






func TestLayoutNestedBFCInlineBlockAutoHeightWrapperDoesNotResolveGrandchildContentBoxPercentageMinMaxHeight(t *testing.T) {
	for _, display := range []string{"inline-block", "inline flow-root", "flow-root inline", "inline flow-root list-item", "flow-root inline list-item", "flow-root list-item inline", "list-item inline flow-root", "list-item flow-root inline", "inline list-item flow-root"} {
		t.Run(display, func(t *testing.T) {
			testLayoutNestedBFCInlineBlockAutoHeightWrapperDoesNotResolveGrandchildContentBoxPercentageMinMaxHeight(t, display)
		})
	}
}

func testLayoutNestedBFCInlineBlockAutoHeightWrapperDoesNotResolveGrandchildContentBoxPercentageMinMaxHeight(t *testing.T, display string) {
	source := `<!doctype html><html><head><style>
		html, body { margin: 0; }
		.outer { display: flow-root; height: 400px; }
		.middle { display: flow-root; min-height: 25%; max-height: 50%; }
		.wrapper { display: flow-root; }
		.nested { display: inline-block; width: 100%; }
		.inner { display: flow-root; box-sizing: content-box; min-height: 60%; max-height: 40%; padding: 10px 0; border: 5px solid; }
		.target { display: flow-root; height: 50%; }
		.content { height: 40px; }
		.wrapper-filler { height: 60px; }
		.filler { height: 260px; }
	</style></head><body><main class="outer"><section class="middle"><article class="wrapper"><header class="nested"><aside class="inner"><nav class="target"><p class="content"></p></nav></aside><div class="wrapper-filler"></div></header></article><footer class="filler"></footer></section></main></body></html>`
	source = strings.Replace(source, "display: inline-block; width: 100%;", "display: "+display+"; width: 100%;", 1)
	doc, err := parseDocument(strings.NewReader(source))
	if err != nil {
		t.Fatal(err)
	}
	boxes, err := doc.Layout(800, 600)
	if err != nil {
		t.Fatal(err)
	}

	var findBox func([]*LayoutBox, string) *LayoutBox
	findBox = func(nodes []*LayoutBox, tag string) *LayoutBox {
		for _, node := range nodes {
			if node.TagName == tag {
				return node
			}
			if found := findBox(node.Children, tag); found != nil {
				return found
			}
		}
		return nil
	}
	outer := findBox(boxes, "main")
	middle := findBox(boxes, "section")
	wrapper := findBox(boxes, "article")
	nested := findBox(boxes, "header")
	wrapperFiller := findBox(boxes, "div")
	inner := findBox(boxes, "aside")
	target := findBox(boxes, "nav")
	content := findBox(boxes, "p")
	if outer == nil || middle == nil || wrapper == nil || nested == nil || wrapperFiller == nil || inner == nil || target == nil || content == nil {
		t.Fatalf("missing fixture layout boxes: outer=%v middle=%v wrapper=%v nested=%v wrapperFiller=%v inner=%v target=%v content=%v",
			outer, middle, wrapper, nested, wrapperFiller, inner, target, content)
	}
	findDirectChild := func(parent, child *LayoutBox) bool {
		for _, candidate := range parent.Children {
			if candidate == child {
				return true
			}
		}
		return false
	}
	if !findDirectChild(outer, middle) || !findDirectChild(middle, wrapper) ||
		!findDirectChild(wrapper, nested) || !findDirectChild(nested, inner) || !findDirectChild(nested, wrapperFiller) || !findDirectChild(inner, target) ||
		!findDirectChild(target, content) {
		t.Fatalf("fixture layout boxes are not in the expected BFC ancestry")
	}

	// The outer wrapper establishes a flow-root BFC and the nested wrapper
	// establishes a BFC through inline-block formatting. Neither auto used
	// height may resolve the inner content-box percentages. If resolved,
	// min-height (78px) wins over max-height (52px).
	const epsilon = 1e-9
	verticalEdges := inner.PaddingTop + inner.PaddingBottom + inner.BorderTop + inner.BorderBottom
	if math.Abs(outer.Content.Height-400) > epsilon ||
		math.Abs(middle.Content.Height-200) > epsilon ||
		math.Abs(wrapper.Content.Height-130) > epsilon ||
		math.Abs(nested.Content.Height-130) > epsilon ||
		math.Abs(inner.Content.Height-40) > epsilon ||
		math.Abs(verticalEdges-30) > epsilon {
		t.Errorf("outer/middle/wrapper/nested/inner content and inner edges = %v/%v/%v/%v/%v/%v, want 400/200/130/130/40/30",
			outer.Content.Height, middle.Content.Height, wrapper.Content.Height, nested.Content.Height, inner.Content.Height, verticalEdges)
	}
	if math.Abs(target.Content.Height-40) > epsilon ||
		math.Abs(content.Content.Height-40) > epsilon {
		t.Errorf("grandchild percentage height unexpectedly resolved: target/content = %v/%v, want 40/40",
			target.Content.Height, content.Content.Height)
	}
}







func TestLayoutNestedBFCFloatAutoHeightWrapperDoesNotResolveGrandchildContentBoxPercentageMinMaxHeight(t *testing.T) {
	source := `<!doctype html><html><head><style>
		html, body { margin: 0; }
		.outer { display: flow-root; height: 400px; }
		.middle { display: flow-root; min-height: 25%; max-height: 50%; }
		.wrapper { display: flow-root; }
		.nested { float: left; width: 100%; }
		.inner { display: flow-root; box-sizing: content-box; min-height: 60%; max-height: 40%; padding: 10px 0; border: 5px solid; }
		.target { display: flow-root; height: 50%; }
		.content { height: 40px; }
		.wrapper-filler { height: 60px; }
		.filler { height: 260px; }
	</style></head><body><main class="outer"><section class="middle"><article class="wrapper"><header class="nested"><aside class="inner"><nav class="target"><p class="content"></p></nav></aside><div class="wrapper-filler"></div></header></article><footer class="filler"></footer></section></main></body></html>`
	doc, err := parseDocument(strings.NewReader(source))
	if err != nil {
		t.Fatal(err)
	}
	boxes, err := doc.Layout(800, 600)
	if err != nil {
		t.Fatal(err)
	}

	var findBox func([]*LayoutBox, string) *LayoutBox
	findBox = func(nodes []*LayoutBox, tag string) *LayoutBox {
		for _, node := range nodes {
			if node.TagName == tag {
				return node
			}
			if found := findBox(node.Children, tag); found != nil {
				return found
			}
		}
		return nil
	}
	outer := findBox(boxes, "main")
	middle := findBox(boxes, "section")
	wrapper := findBox(boxes, "article")
	nested := findBox(boxes, "header")
	wrapperFiller := findBox(boxes, "div")
	inner := findBox(boxes, "aside")
	target := findBox(boxes, "nav")
	content := findBox(boxes, "p")
	if outer == nil || middle == nil || wrapper == nil || nested == nil || wrapperFiller == nil || inner == nil || target == nil || content == nil {
		t.Fatalf("missing fixture layout boxes: outer=%v middle=%v wrapper=%v nested=%v wrapperFiller=%v inner=%v target=%v content=%v",
			outer, middle, wrapper, nested, wrapperFiller, inner, target, content)
	}
	findDirectChild := func(parent, child *LayoutBox) bool {
		for _, candidate := range parent.Children {
			if candidate == child {
				return true
			}
		}
		return false
	}
	if !findDirectChild(outer, middle) || !findDirectChild(middle, wrapper) ||
		!findDirectChild(wrapper, nested) || !findDirectChild(nested, inner) || !findDirectChild(nested, wrapperFiller) || !findDirectChild(inner, target) ||
		!findDirectChild(target, content) {
		t.Fatalf("fixture layout boxes are not in the expected BFC ancestry")
	}

	// The outer wrapper establishes a flow-root BFC and the nested wrapper
	// establishes a BFC by floating. Neither auto used height may resolve
	// the inner content-box percentages. If resolved, min-height (78px)
	// wins over max-height (52px).
	const epsilon = 1e-9
	verticalEdges := inner.PaddingTop + inner.PaddingBottom + inner.BorderTop + inner.BorderBottom
	if math.Abs(outer.Content.Height-400) > epsilon ||
		math.Abs(middle.Content.Height-200) > epsilon ||
		math.Abs(wrapper.Content.Height-130) > epsilon ||
		math.Abs(nested.Content.Height-130) > epsilon ||
		math.Abs(inner.Content.Height-40) > epsilon ||
		math.Abs(verticalEdges-30) > epsilon {
		t.Errorf("outer/middle/wrapper/nested/inner content and inner edges = %v/%v/%v/%v/%v/%v, want 400/200/130/130/40/30",
			outer.Content.Height, middle.Content.Height, wrapper.Content.Height, nested.Content.Height, inner.Content.Height, verticalEdges)
	}
	if math.Abs(target.Content.Height-40) > epsilon ||
		math.Abs(content.Content.Height-40) > epsilon {
		t.Errorf("grandchild percentage height unexpectedly resolved: target/content = %v/%v, want 40/40",
			target.Content.Height, content.Content.Height)
	}
}








func TestDocumentLayoutKeepsBlockOuterDisplayRoots(t *testing.T) {
	displays := []string{
		"block", "flow-root", "block flow-root", "flow-root block",
		"block flex", "flex block", "block grid", "grid block",
	}
	for _, display := range displays {
		t.Run(display, func(t *testing.T) {
			source := fmt.Sprintf("<html style='display: %s'><body><div style='height: 20px'></div></body></html>", display)
			doc, err := parseDocument(strings.NewReader(source))
			if err != nil {
				t.Fatal(err)
			}
			boxes, err := doc.Layout(640, 480)
			if err != nil {
				t.Fatal(err)
			}
			if len(boxes) != 1 || boxes[0].TagName != "html" {
				t.Fatalf("Document.Layout returned %#v for block outer display %q; want one html root box", boxes, display)
			}
		})
	}
}


func TestDisplayEstablishesBlockFormattingContextMultiKeywordForms(t *testing.T) {
	tests := []struct {
		display string
		want    bool
	}{
		{"flow-root", true},
		{"inline-block", true},
		{"inline flow-root", true},
		{"flow-root inline", true},
		{"block flow-root", true},
		{"flow-root block", true},
		{"inline table", true},
		{"table inline", true},
		{"block table", true},
		{"table block", true},
		{"inline flex", true},
		{"flex inline", true},
		{"block flex", true},
		{"flex block", true},
		{"inline grid", true},
		{"grid inline", true},
		{"block grid", true},
		{"grid block", true},
		{"inline list-item flow-root", true},
		{"list-item inline flow-root", true},
		{"block list-item flow-root", true},
		{"list-item block flow-root", true},
		{"inline flow", false},
		{"flow inline", false},
		{"block flow", false},
		{"inline list-item", false},
		{"list-item inline", false},
		{"inline ruby", false},
		{"ruby inline", false},
		{"block list-item", false},
		{"list-item block", false},
		{"inline flow-root list-item", true},
		{"flow-root inline list-item", true},
		{"flow-root list-item inline", true},
		{"list-item inline flow-root", true},
		{"list-item flow-root inline", true},
		{"inline list-item flow-root", true},
		{"inline table flex", false},
	}
	for _, tt := range tests {
		t.Run(tt.display, func(t *testing.T) {
			if got := displayEstablishesBlockFormattingContext(tt.display); got != tt.want {
				t.Fatalf("displayEstablishesBlockFormattingContext(%q) = %v, want %v", tt.display, got, tt.want)
			}
		})
	}
}



func TestLayoutNonEmptyListItemDescendantMarginsCollapseAcrossAdjacentBFCs(t *testing.T) {
	displays := []string{
		"block flow list-item", "block list-item flow", "flow block list-item",
		"flow list-item block", "list-item block flow", "list-item flow block",
	}
	tests := []struct {
		name string
		firstBottom, itemTop, childTop, childBottom, itemBottom, secondTop string
		wantGap float64
	}{
		{name: "mixed-sign margins", firstBottom: "30px", itemTop: "-20px", childTop: "15px", childBottom: "25px", itemBottom: "-10px", secondTop: "20px", wantGap: 35},
		{name: "negative margin struts", firstBottom: "-20px", itemTop: "25px", childTop: "-35px", childBottom: "-10px", itemBottom: "-35px", secondTop: "-15px", wantGap: -35},
		{name: "positive margins", firstBottom: "12px", itemTop: "8px", childTop: "15px", childBottom: "10px", itemBottom: "15px", secondTop: "20px", wantGap: 45},
	}
	for _, display := range displays {
		for _, tc := range tests {
			t.Run(display+"/"+tc.name, func(t *testing.T) {
				source := `<html><head><style>
					body { margin: 0; }
					.first { display: flow-root; margin-bottom: FIRST_BOTTOM; }
					.item { display: DISPLAY; margin-top: ITEM_TOP; margin-bottom: ITEM_BOTTOM; }
					.item-content { height: 10px; margin-top: CHILD_TOP; margin-bottom: CHILD_BOTTOM; }
					.second { display: flow-root; margin-top: SECOND_TOP; }
					.bfc-content { height: 10px; }
				</style></head><body>
					<div class="first"><div class="bfc-content"></div></div>
					<div class="item"><div class="item-content"></div></div>
					<div class="second"><div class="bfc-content"></div></div>
				</body></html>`
				for old, value := range map[string]string{
					"DISPLAY": display, "FIRST_BOTTOM": tc.firstBottom,
					"ITEM_TOP": tc.itemTop, "CHILD_TOP": tc.childTop,
					"CHILD_BOTTOM": tc.childBottom, "ITEM_BOTTOM": tc.itemBottom,
					"SECOND_TOP": tc.secondTop,
				} {
					source = strings.ReplaceAll(source, old, value)
				}
				doc, err := parseDocument(strings.NewReader(source))
				if err != nil { t.Fatal(err) }
				boxes, err := doc.Layout(800, 600)
				if err != nil { t.Fatal(err) }
				body := boxes[0].Children[0]
				if len(body.Children) != 3 || len(body.Children[0].Children) != 1 ||
					len(body.Children[1].Children) != 1 || len(body.Children[2].Children) != 1 {
					t.Fatalf("unexpected adjacent-BFC/list-item structure: %+v", body.Children)
				}
				first, item, second := body.Children[0], body.Children[1], body.Children[2]
				content := item.Children[0]
				if item.Content.Height != 10 || content.Content.Height != 10 {
					t.Fatalf("list-item and its content heights = %v/%v, want 10/10", item.Content.Height, content.Content.Height)
				}
				got := second.Content.Y - (first.Content.Y + first.Content.Height)
				if got != tc.wantGap {
					t.Fatalf("descendant/list-item/BFC margin gap = %v, want %v; display=%q first=%+v item=%+v content=%+v second=%+v",
						got, tc.wantGap, display, first, item, content, second)
				}
			})
		}
	}
}



func TestLayoutListItemPaddingContainsDescendantMarginsAcrossAdjacentBFCs(t *testing.T) {
	displays := []string{
		"block flow list-item", "block list-item flow", "flow block list-item",
		"flow list-item block", "list-item block flow", "list-item flow block",
	}
	for _, display := range displays {
		t.Run(display, func(t *testing.T) {
			source := `<html><head><style>
				body { margin: 0; }
				.first { display: flow-root; margin-bottom: 30px; }
				.item { display: DISPLAY; margin-top: -20px; margin-bottom: -10px; padding-top: 1px; padding-bottom: 1px; }
				.item-content { height: 10px; margin-top: 40px; margin-bottom: 50px; }
				.second { display: flow-root; margin-top: 20px; }
				.bfc-content { height: 10px; }
			</style></head><body>
				<div class="first"><div class="bfc-content"></div></div>
				<div class="item"><div class="item-content"></div></div>
				<div class="second"><div class="bfc-content"></div></div>
			</body></html>`
			source = strings.ReplaceAll(source, "DISPLAY", display)
			doc, err := parseDocument(strings.NewReader(source))
			if err != nil { t.Fatal(err) }
			boxes, err := doc.Layout(800, 600)
			if err != nil { t.Fatal(err) }
			body := boxes[0].Children[0]
			if len(body.Children) != 3 || len(body.Children[1].Children) != 1 {
				t.Fatalf("unexpected adjacent-BFC/list-item structure: %+v", body.Children)
			}
			first, item, second := body.Children[0], body.Children[1], body.Children[2]
			if item.Content.Height != 100 {
				t.Fatalf("padded list-item content height = %v, want 100 (40px + 10px + 50px)", item.Content.Height)
			}
			if item.Children[0].Content.Height != 10 {
				t.Fatalf("descendant content height = %v, want 10", item.Children[0].Content.Height)
			}
			got := second.Content.Y - (first.Content.Y + first.Content.Height)
			if got != 122 {
				t.Fatalf("padding-contained descendant margins changed adjacent BFC gap: got %v, want 122; display=%q first=%+v item=%+v second=%+v",
					got, display, first, item, second)
			}
		})
	}
}



// Stage 1330: when the parent's top edge is separated from its first child,
// an unresolved percentage min-height must preserve the complete bottom
// margin strut across the parent boundary.
func TestLayoutIndefinitePercentageMinHeightPreservesBottomStrutWhenTopCollapseBlocked(t *testing.T) {
	tests := []struct {
		name string
		topEdge string
	}{
		{name: "border separates top edge", topEdge: "border-top: 1px solid;"},
		{name: "padding separates top edge", topEdge: "padding-top: 1px;"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			source := `<html><head><style>
				html, body { margin: 0; }
				.parent { min-height: 50%; margin-bottom: 7px; ` + tc.topEdge + ` }
				.child { height: 10px; margin-bottom: -15px; }
				.next { height: 5px; margin-top: 5px; }
			</style></head><body><div class="parent"><div class="child"></div></div><div class="next"></div></body></html>`
			doc, err := parseDocument(strings.NewReader(source))
			if err != nil {
				t.Fatal(err)
			}
			boxes, err := doc.Layout(800, 600)
			if err != nil {
				t.Fatal(err)
			}
			body := boxes[0].Children[0]
			if len(body.Children) != 2 {
				t.Fatalf("body children = %d, want parent and following sibling", len(body.Children))
			}
			parent, next := body.Children[0], body.Children[1]
			if len(parent.Children) != 1 {
				t.Fatalf("parent children = %d, want 1", len(parent.Children))
			}
			if got := parent.Content.Height; got != 10 {
				t.Errorf("parent content height = %v, want 10", got)
			}
			if got := parent.MarginBottom; got != -8 {
				t.Errorf("parent bottom margin = %v, want pairwise collapsed -8", got)
			}
			// The full adjoining chain is +7, -15, +5, so its strut
			// remains -8px. Reducing it to the parent's scalar -8px before
			// adjoining +5px would incorrectly produce -3px instead.
			wantNextY := parent.Content.Y + parent.Content.Height - 8
			if got := next.Content.Y; got != wantNextY {
				t.Errorf("following sibling Y = %v, want %v after preserving full bottom strut", got, wantNextY)
			}
		})
	}
}

// Stage 1331: a first-child BFC also blocks the parent's top-edge collapse.
// The last child's complete bottom strut must still cross the parent boundary.
func TestLayoutIndefinitePercentageMinHeightPreservesBottomStrutAfterFirstChildBFC(t *testing.T) {
	source := `<html><head><style>
		html, body { margin: 0; }
		.parent { min-height: 50%; margin-bottom: 7px; }
		.first { height: 1px; overflow: hidden; }
		.last { height: 10px; margin-bottom: -15px; }
		.next { height: 5px; margin-top: 5px; }
	</style></head><body>
		<div class="parent"><div class="first"></div><div class="last"></div></div>
		<div class="next"></div>
	</body></html>`
	doc, err := parseDocument(strings.NewReader(source))
	if err != nil {
		t.Fatal(err)
	}
	boxes, err := doc.Layout(800, 600)
	if err != nil {
		t.Fatal(err)
	}
	body := boxes[0].Children[0]
	if len(body.Children) != 2 {
		t.Fatalf("body children = %d, want parent and following sibling", len(body.Children))
	}
	parent, next := body.Children[0], body.Children[1]
	if len(parent.Children) != 2 {
		t.Fatalf("parent children = %d, want first BFC and last block", len(parent.Children))
	}
	if got := parent.Content.Height; got != 11 {
		t.Errorf("parent content height = %v, want 11", got)
	}
	if got := parent.MarginBottom; got != -8 {
		t.Errorf("parent bottom margin = %v, want pairwise collapsed -8", got)
	}
	wantNextY := parent.Content.Y + parent.Content.Height - 8
	if got := next.Content.Y; got != wantNextY {
		t.Errorf("following sibling Y = %v, want %v after preserving last-child bottom strut", got, wantNextY)
	}
}

// Stage 1332: a last-child BFC contains its own bottom margin instead of
// collapsing it through an auto-height parent with unresolved percentage min-height.
func TestLayoutIndefinitePercentageMinHeightDoesNotCollapseLastChildBFCBottomMargin(t *testing.T) {
	tests := []struct {
		name string
		bfc  string
	}{
		{name: "overflow hidden", bfc: "overflow: hidden;"},
		{name: "flow-root", bfc: "display: flow-root;"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			source := `<html><head><style>
				html, body { margin: 0; }
				.parent { min-height: 50%; margin-bottom: 7px; }
				.last { height: 10px; margin-bottom: -15px; ` + tc.bfc + ` }
				.next { height: 5px; margin-top: 5px; }
			</style></head><body>
				<div class="parent"><div class="last"></div></div>
				<div class="next"></div>
			</body></html>`
			doc, err := parseDocument(strings.NewReader(source))
			if err != nil {
				t.Fatal(err)
			}
			boxes, err := doc.Layout(800, 600)
			if err != nil {
				t.Fatal(err)
			}
			body := boxes[0].Children[0]
			if len(body.Children) != 2 {
				t.Fatalf("body children = %d, want parent and following sibling", len(body.Children))
			}
			parent, next := body.Children[0], body.Children[1]
			if len(parent.Children) != 1 {
				t.Fatalf("parent children = %d, want one BFC child", len(parent.Children))
			}
			if got := parent.Content.Height; got != 0 {
				t.Errorf("parent content height = %v, want 0 after unresolved percentage min-height", got)
			}
			if got := parent.MarginBottom; got != 7 {
				t.Errorf("parent bottom margin = %v, want 7 (last-child BFC margin is contained)", got)
			}
			wantNextY := parent.Content.Y + parent.Content.Height + 7
			if got := next.Content.Y; got != wantNextY {
				t.Errorf("following sibling Y = %v, want %v; last-child BFC bottom margin must not escape", got, wantNextY)
			}
		})
	}
}

// Stage 1333: when the parent itself establishes a BFC, its last child's
// bottom margin is contained in the parent's auto height rather than
// collapsing through the parent boundary.
func TestLayoutIndefinitePercentageMinHeightParentBFCContainsLastChildBottomMargin(t *testing.T) {
	tests := []struct {
		name string
		bfc  string
	}{
		{name: "overflow hidden", bfc: "overflow: hidden;"},
		{name: "flow-root", bfc: "display: flow-root;"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			source := `<html><head><style>
				html, body { margin: 0; }
				.parent { min-height: 50%; margin-bottom: 7px; ` + tc.bfc + ` }
				.last { height: 10px; margin-bottom: 15px; }
				.next { height: 5px; margin-top: 5px; }
			</style></head><body>
				<div class="parent"><div class="last"></div></div>
				<div class="next"></div>
			</body></html>`
			doc, err := parseDocument(strings.NewReader(source))
			if err != nil {
				t.Fatal(err)
			}
			boxes, err := doc.Layout(800, 600)
			if err != nil {
				t.Fatal(err)
			}
			body := boxes[0].Children[0]
			if len(body.Children) != 2 {
				t.Fatalf("body children = %d, want parent and following sibling", len(body.Children))
			}
			parent, next := body.Children[0], body.Children[1]
			if len(parent.Children) != 1 {
				t.Fatalf("parent children = %d, want one child", len(parent.Children))
			}
			if got := parent.Content.Height; got != 25 {
				t.Errorf("parent content height = %v, want 25 including contained child bottom margin", got)
			}
			if got := parent.MarginBottom; got != 7 {
				t.Errorf("parent bottom margin = %v, want 7", got)
			}
			wantNextY := parent.Content.Y + parent.Content.Height + 7
			if got := next.Content.Y; got != wantNextY {
				t.Errorf("following sibling Y = %v, want %v after parent BFC boundary", got, wantNextY)
			}
		})
	}
}

// Stage 1334: a parent's BFC contains a negative last-child bottom margin;
// the margin may reduce auto height, but must not escape as the parent's
// adjoining margin after the parent's height is clamped.
func TestLayoutIndefinitePercentageMinHeightParentBFCContainsNegativeLastChildBottomMargin(t *testing.T) {
	tests := []struct {
		name string
		bfc  string
	}{
		{name: "overflow hidden", bfc: "overflow: hidden;"},
		{name: "flow-root", bfc: "display: flow-root;"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			source := `<html><head><style>
				html, body { margin: 0; }
				.parent { min-height: 50%; margin-bottom: 7px; ` + tc.bfc + ` }
				.last { height: 10px; margin-bottom: -15px; }
				.next { height: 5px; margin-top: 5px; }
			</style></head><body>
				<div class="parent"><div class="last"></div></div>
				<div class="next"></div>
			</body></html>`
			doc, err := parseDocument(strings.NewReader(source))
			if err != nil {
				t.Fatal(err)
			}
			boxes, err := doc.Layout(800, 600)
			if err != nil {
				t.Fatal(err)
			}
			body := boxes[0].Children[0]
			if len(body.Children) != 2 {
				t.Fatalf("body children = %d, want parent and following sibling", len(body.Children))
			}
			parent, next := body.Children[0], body.Children[1]
			if got := parent.Content.Height; got != 0 {
				t.Errorf("parent content height = %v, want 0 after negative child margin and min-height clamp", got)
			}
			if got := parent.MarginBottom; got != 7 {
				t.Errorf("parent bottom margin = %v, want 7; child negative margin must remain inside parent BFC", got)
			}
			wantNextY := parent.Content.Y + parent.Content.Height + 7
			if got := next.Content.Y; got != wantNextY {
				t.Errorf("following sibling Y = %v, want %v; child negative margin must not escape parent BFC", got, wantNextY)
			}
		})
	}
}

// Stage 1335: an empty ordinary child collapses its own signed vertical
// margins into one strut, but the parent BFC must contain that strut.
func TestLayoutParentBFCContainsEmptyChildSignedMarginStrut(t *testing.T) {
	tests := []struct {
		name string
		bfc  string
		top  string
		bottom string
		wantHeight float64
	}{
		{name: "overflow hidden mixed-sign", bfc: "overflow: hidden;", top: "20px", bottom: "-10px", wantHeight: 10},
		{name: "flow-root mixed-sign", bfc: "display: flow-root;", top: "20px", bottom: "-10px", wantHeight: 10},
		{name: "overflow hidden negative clamps to zero", bfc: "overflow: hidden;", top: "-20px", bottom: "-10px", wantHeight: 0},
		{name: "flow-root positive", bfc: "display: flow-root;", top: "20px", bottom: "10px", wantHeight: 20},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			source := `<html><head><style>
				html, body { margin: 0; }
				.parent { min-height: 50%; margin-bottom: 7px; ` + tc.bfc + ` }
				.empty { height: 0; margin-top: ` + tc.top + `; margin-bottom: ` + tc.bottom + `; }
				.next { height: 5px; margin-top: 5px; }
			</style></head><body>
				<div class="parent"><div class="empty"></div></div>
				<div class="next"></div>
			</body></html>`
			doc, err := parseDocument(strings.NewReader(source))
			if err != nil {
				t.Fatal(err)
			}
			boxes, err := doc.Layout(800, 600)
			if err != nil {
				t.Fatal(err)
			}
			body := boxes[0].Children[0]
			if len(body.Children) != 2 {
				t.Fatalf("body children = %d, want parent and following sibling", len(body.Children))
			}
			parent, next := body.Children[0], body.Children[1]
			if len(parent.Children) != 1 {
				t.Fatalf("parent children = %d, want one empty child", len(parent.Children))
			}
			if got := parent.Content.Height; got != tc.wantHeight {
				t.Errorf("parent content height = %v, want %v from contained empty-child margin strut", got, tc.wantHeight)
			}
			if got := parent.MarginBottom; got != 7 {
				t.Errorf("parent bottom margin = %v, want 7", got)
			}
			wantNextY := parent.Content.Y + parent.Content.Height + 7
			if got := next.Content.Y; got != wantNextY {
				t.Errorf("following sibling Y = %v, want %v after parent BFC boundary", got, wantNextY)
			}
		})
	}
}

// Stage 1336: nested empty blocks collapse their signed margins into one
// strut, which must be contained by the ancestor BFC rather than escaping
// through its outer bottom edge.
func TestLayoutParentBFCContainsNestedEmptyBlockSignedMarginStrut(t *testing.T) {
	tests := []struct {
		name string
		outerTop string
		outerBottom string
		innerTop string
		innerBottom string
		wantHeight float64
		wantPositive float64
		wantNegative float64
		wantTopPositive float64
		wantTopNegative float64
		wantBottomPositive float64
		wantBottomNegative float64
	}{
		{name: "mixed signs", outerTop: "20px", outerBottom: "-10px", innerTop: "-5px", innerBottom: "15px", wantHeight: 10, wantPositive: 20, wantNegative: -10, wantTopPositive: 20, wantTopNegative: -5, wantBottomPositive: 15, wantBottomNegative: -10},
		{name: "mixed signs reversed edges", outerTop: "-10px", outerBottom: "20px", innerTop: "15px", innerBottom: "-5px", wantHeight: 10, wantPositive: 20, wantNegative: -10, wantTopPositive: 15, wantTopNegative: -10, wantBottomPositive: 20, wantBottomNegative: -5},
		{name: "mixed signs negative bottom extreme", outerTop: "15px", outerBottom: "-20px", innerTop: "-5px", innerBottom: "10px", wantHeight: 0, wantPositive: 15, wantNegative: -20, wantTopPositive: 15, wantTopNegative: -5, wantBottomPositive: 10, wantBottomNegative: -20},
		{name: "all positive", outerTop: "10px", outerBottom: "20px", innerTop: "5px", innerBottom: "30px", wantHeight: 30, wantPositive: 30, wantNegative: 0, wantTopPositive: 10, wantBottomPositive: 30},
		{name: "all negative clamps", outerTop: "-20px", outerBottom: "-10px", innerTop: "-5px", innerBottom: "-15px", wantHeight: 0, wantPositive: 0, wantNegative: -20, wantTopNegative: -20, wantBottomNegative: -15},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			source := `<html><head><style>
				html, body { margin: 0; }
				.parent { min-height: 50%; margin-bottom: 7px; display: flow-root; }
				.outer { margin-top: ` + tc.outerTop + `; margin-bottom: ` + tc.outerBottom + `; }
				.inner { margin-top: ` + tc.innerTop + `; margin-bottom: ` + tc.innerBottom + `; }
				.next { height: 5px; margin-top: 5px; }
			</style></head><body>
				<div class="parent"><div class="outer"><div class="inner"></div></div></div>
				<div class="next"></div>
			</body></html>`
			doc, err := parseDocument(strings.NewReader(source))
			if err != nil {
				t.Fatal(err)
			}
			boxes, err := doc.Layout(800, 600)
			if err != nil {
				t.Fatal(err)
			}
			body := boxes[0].Children[0]
			if len(body.Children) != 2 {
				t.Fatalf("body children = %d, want parent and following sibling", len(body.Children))
			}
			parent, next := body.Children[0], body.Children[1]
			if len(parent.Children) != 1 || len(parent.Children[0].Children) != 1 {
				t.Fatalf("unexpected nested empty block structure: parent=%+v", parent)
			}
			rules := collectCSSRules(doc)
			outerNode := doc.QuerySelector(".outer").node
			outerThrough := emptyBlockMarginStrut(outerNode, parent.Children[0], rules)
			topEdge := emptyBlockTopMarginStrut(outerNode, parent.Children[0], rules)
			bottomEdge := emptyBlockBottomMarginStrut(outerNode, parent.Children[0], rules)
			if topEdge.positive != tc.wantTopPositive || topEdge.negative != tc.wantTopNegative {
				t.Errorf("nested empty top-edge extrema = (+%v,%v), want (+%v,%v)",
					topEdge.positive, topEdge.negative, tc.wantTopPositive, tc.wantTopNegative)
			}
			if bottomEdge.positive != tc.wantBottomPositive || bottomEdge.negative != tc.wantBottomNegative {
				t.Errorf("nested empty bottom-edge extrema = (+%v,%v), want (+%v,%v)",
					bottomEdge.positive, bottomEdge.negative, tc.wantBottomPositive, tc.wantBottomNegative)
			}
			if outerThrough.positive != tc.wantPositive || outerThrough.negative != tc.wantNegative {
				t.Errorf("nested empty margin strut extrema = (+%v,%v), want (+%v,%v)",
					outerThrough.positive, outerThrough.negative, tc.wantPositive, tc.wantNegative)
			}
			if got := parent.Content.Height; got != tc.wantHeight {
				outer, inner := parent.Children[0], parent.Children[0].Children[0]
				innerNode := doc.QuerySelector(".inner").node
				outerEmpty := isEmptyBlockForMarginCollapse(outerNode, outer, false, 0, rules)
				innerEmpty := isEmptyBlockForMarginCollapse(innerNode, inner, false, 0, rules)
				outerTop := layoutBoxTopMarginStrut(outerNode, outer, rules)
				outerThrough := emptyBlockMarginStrut(outerNode, outer, rules)
				innerThrough := emptyBlockMarginStrut(innerNode, inner, rules)
				t.Errorf("parent content height = %v, want %v; parentY=%v outerY=%v outerH=%v outerMargins=(%v,%v) outerEmpty=%v outerTop=%+v outerThrough=%+v outerBottom=%+v innerY=%v innerH=%v innerMargins=(%v,%v) innerEmpty=%v innerThrough=%+v innerBottom=%+v",
					got, tc.wantHeight, parent.Content.Y, outer.Content.Y, outer.Content.Height,
					outer.MarginTop, outer.MarginBottom, outerEmpty, outerTop, outerThrough, outer.bottomMarginStrut,
					inner.Content.Y, inner.Content.Height, inner.MarginTop, inner.MarginBottom,
					innerEmpty, innerThrough, inner.bottomMarginStrut)
			}
			if got := parent.MarginBottom; got != 7 {
				t.Errorf("parent bottom margin = %v, want 7", got)
			}
			wantNextY := parent.Content.Y + parent.Content.Height + 7
			if got := next.Content.Y; got != wantNextY {
				t.Errorf("following sibling Y = %v, want %v; nested child strut must remain inside parent BFC", got, wantNextY)
			}
		})
	}
}

 
// Stage 1472: percentage bottom margins retain their containing-block
// resolution when the empty descendant's own content width is narrower.
func TestLayoutNestedEmptyBottomMarginPercentageUsesContainingBlockWidth(t *testing.T) {
	source := `<html><head><style>
		html, body { margin: 0; }
		.parent { display: flow-root; width: 800px; }
		.outer { width: 200px; margin-bottom: 10%; }
		.inner { height: 0; }
	</style></head><body>
		<div class="parent"><div class="outer"><div class="inner"></div></div></div>
	</body></html>`
	doc, err := parseDocument(strings.NewReader(source))
	if err != nil {
		t.Fatal(err)
	}
	boxes, err := doc.Layout(800, 600)
	if err != nil {
		t.Fatal(err)
	}
	body := boxes[0].Children[0]
	if len(body.Children) != 1 {
		t.Fatalf("body children = %d, want parent", len(body.Children))
	}
	parent := body.Children[0]
	if len(parent.Children) != 1 || len(parent.Children[0].Children) != 1 {
		t.Fatalf("unexpected nested empty block structure: parent=%+v", parent)
	}
	outer := parent.Children[0]
	if outer.Content.Width != 200 {
		t.Fatalf("outer content width = %v, want 200", outer.Content.Width)
	}
	if outer.authoredBottomMargin != 80 {
		t.Fatalf("resolved authored bottom margin = %v, want 80 (10%% of containing-block width 800)", outer.authoredBottomMargin)
	}
	rules := collectCSSRules(doc)
	node := doc.QuerySelector(".outer").node
	got := emptyBlockBottomMarginStrut(node, outer, rules)
	if got.positive != 80 || got.negative != 0 {
		t.Fatalf("nested bottom-edge extrema = (+%v,%v), want (+80,0)", got.positive, got.negative)
	}
}

 
// Stage 1473: an intermediate BFC terminates bottom-edge strut collection.
func TestLayoutNestedEmptyBottomMarginStrutStopsAtDescendantBFC(t *testing.T) {
	source := `<html><head><style>
		html, body { margin: 0; }
		.outer { margin-bottom: 12px; }
		.isolated { display: flow-root; margin-bottom: 90px; }
		.inner { height: 0; margin-bottom: -40px; }
	</style></head><body>
		<div class="outer"><div class="isolated"><div class="inner"></div></div></div>
	</body></html>`
	doc, err := parseDocument(strings.NewReader(source))
	if err != nil {
		t.Fatal(err)
	}
	boxes, err := doc.Layout(800, 600)
	if err != nil {
		t.Fatal(err)
	}
	body := boxes[0].Children[0]
	if len(body.Children) != 1 {
		t.Fatalf("body children = %d, want outer", len(body.Children))
	}
	outer := body.Children[0]
	if len(outer.Children) != 1 || len(outer.Children[0].Children) != 1 {
		t.Fatalf("unexpected nested BFC structure: outer=%+v", outer)
	}
	rules := collectCSSRules(doc)
	node := doc.QuerySelector(".outer").node
	got := emptyBlockBottomMarginStrut(node, outer, rules)
	if got.positive != 12 || got.negative != 0 {
		t.Fatalf("outer bottom-edge extrema = (+%v,%v), want (+12,0); descendant BFC margins must remain isolated", got.positive, got.negative)
	}
}

 
// Stage 1474: an intermediate BFC terminates top-edge strut collection.
func TestLayoutNestedEmptyTopMarginStrutStopsAtDescendantBFC(t *testing.T) {
	source := `<html><head><style>
		html, body { margin: 0; }
		.outer { margin-top: 12px; }
		.isolated { display: flow-root; margin-top: 90px; }
		.inner { height: 0; margin-top: -40px; }
	</style></head><body>
		<div class="outer"><div class="isolated"><div class="inner"></div></div></div>
	</body></html>`
	doc, err := parseDocument(strings.NewReader(source))
	if err != nil {
		t.Fatal(err)
	}
	boxes, err := doc.Layout(800, 600)
	if err != nil {
		t.Fatal(err)
	}
	body := boxes[0].Children[0]
	if len(body.Children) != 1 {
		t.Fatalf("body children = %d, want outer", len(body.Children))
	}
	outer := body.Children[0]
	if len(outer.Children) != 1 || len(outer.Children[0].Children) != 1 {
		t.Fatalf("unexpected nested BFC structure: outer=%+v", outer)
	}
	rules := collectCSSRules(doc)
	node := doc.QuerySelector(".outer").node
	got := emptyBlockTopMarginStrut(node, outer, rules)
	if got.positive != 12 || got.negative != 0 {
		t.Fatalf("outer top-edge extrema = (+%v,%v), want (+12,0); descendant BFC margins must remain isolated", got.positive, got.negative)
	}
}

 
// Stage 1475: a first-child BFC also blocks later siblings from the outer top strut.
func TestLayoutEmptyTopMarginStrutDoesNotSkipPastFirstChildBFC(t *testing.T) {
	source := `<html><head><style>
		html, body { margin: 0; }
		.outer { margin-top: 12px; }
		.isolated { display: flow-root; margin-top: 90px; }
		.later { height: 0; margin-top: 70px; }
	</style></head><body>
		<div class="outer">
			<div class="isolated"></div>
			<div class="later"></div>
		</div>
	</body></html>`
	doc, err := parseDocument(strings.NewReader(source))
	if err != nil {
		t.Fatal(err)
	}
	boxes, err := doc.Layout(800, 600)
	if err != nil {
		t.Fatal(err)
	}
	body := boxes[0].Children[0]
	if len(body.Children) != 1 || len(body.Children[0].Children) != 2 {
		t.Fatalf("unexpected outer child structure: body=%+v", body)
	}
	outer := body.Children[0]
	rules := collectCSSRules(doc)
	got := emptyBlockTopMarginStrut(doc.QuerySelector(".outer").node, outer, rules)
	if got.positive != 12 || got.negative != 0 {
		t.Fatalf("outer top-edge extrema = (+%v,%v), want (+12,0); later sibling must not cross first-child BFC boundary", got.positive, got.negative)
	}
}

 

// Stage 1527: same-tag DOM siblings are not interchangeable layout children.
func TestLayoutEmptyBlockSubtreeRejectsSameTagWrongDOMNode(t *testing.T) {
	source := `<html><head><style>
		html, body { margin: 0; }
		.outer { margin-top: 12px; }
		.first { height: 0; margin-top: 90px; }
		.other { height: 0; margin-top: 70px; }
	</style></head><body>
		<div class="outer"><div class="first"></div><div class="other"></div></div>
	</body></html>`
	doc, err := parseDocument(strings.NewReader(source))
	if err != nil {
		t.Fatal(err)
	}
	outer := doc.QuerySelector(".outer").node
	first := doc.QuerySelector(".first").node
	other := doc.QuerySelector(".other").node
	box := &LayoutBox{
		TagName: "div",
		sourceNode: outer,
		Children: []*LayoutBox{{TagName: "div", sourceNode: other}},
	}
	if emptyBlockSubtree(outer, box, collectCSSRules(doc), false, 600) {
		t.Fatal("empty subtree accepted a same-tag layout box belonging to a different DOM sibling")
	}
	if layoutBoxMatchesNode(&LayoutBox{TagName: "div", sourceNode: first}, other) {
		t.Fatal("layout box matched a different same-tag DOM node")
	}
}

// Stage 1526: an empty-subtree walk must reject mismatched child boxes.
func TestLayoutEmptyBlockSubtreeRejectsMismatchedChildBox(t *testing.T) {
	source := `<html><head><style>
		html, body { margin: 0; }
		.outer { margin-top: 12px; }
		.first { height: 0; margin-top: 90px; }
	</style></head><body>
		<div class="outer"><div class="first"></div></div>
	</body></html>`
	doc, err := parseDocument(strings.NewReader(source))
	if err != nil {
		t.Fatal(err)
	}
	node := doc.QuerySelector(".outer").node
	box := &LayoutBox{
		TagName: "div",
		Children: []*LayoutBox{{TagName: "unrelated"}},
	}
	if emptyBlockSubtree(node, box, collectCSSRules(doc), false, 600) {
		t.Fatal("empty subtree accepted a layout child unrelated to the first flattened DOM child")
	}
}

// Stage 1525: do not recurse through a layout box that does not represent
// the first flattened in-flow DOM child.
func TestLayoutEmptyTopMarginStrutRejectsMismatchedFirstChildBox(t *testing.T) {
	source := `<html><head><style>
		html, body { margin: 0; }
		.outer { margin-top: 12px; }
		.first { height: 0; margin-top: 90px; }
	</style></head><body>
		<div class="outer"><div class="first"></div></div>
	</body></html>`
	doc, err := parseDocument(strings.NewReader(source))
	if err != nil {
		t.Fatal(err)
	}
	node := doc.QuerySelector(".outer").node
	box := &LayoutBox{
		TagName: "div",
		authoredTopMargin: 12,
		Children: []*LayoutBox{{TagName: "not-first"}},
	}
	got := emptyBlockTopMarginStrut(node, box, collectCSSRules(doc))
	if got.positive != 12 || got.negative != 0 {
		t.Fatalf("top-edge extrema with mismatched child box = (+%v,%v), want (+12,0); mismatched layout boxes must not be traversed", got.positive, got.negative)
	}
}

// Stage 1568: top-edge reconstruction must reject a mismatched first layout child.
func TestLayoutBoxTopMarginStrutRejectsMismatchedFirstChildBox(t *testing.T) {
	source := `<html><head><style>
		html, body { margin: 0; }
		.outer { margin-top: 12px; }
		.first { height: 0; margin-top: 90px; }
	</style></head><body>
		<div class="outer"><div class="first"></div></div>
	</body></html>`
	doc, err := parseDocument(strings.NewReader(source))
	if err != nil {
		t.Fatal(err)
	}
	node := doc.QuerySelector(".outer").node
	box := &LayoutBox{
		TagName: "div",
		MarginTop: 12,
		Children: []*LayoutBox{{TagName: "not-first", MarginTop: 900}},
	}
	got := layoutBoxTopMarginStrut(node, box, collectCSSRules(doc))
	if got.positive != 12 || got.negative != 0 {
		t.Fatalf("top-edge strut with mismatched first child box = (+%v,%v), want (+12,0); unrelated layout margins must not leak into the ancestor",
			got.positive, got.negative)
	}
}

// Stage 1524: non-whitespace inline content before the first block prevents
// its top margin from collapsing through the parent's top edge.
func TestLayoutEmptyTopMarginStrutStopsAtLeadingInlineText(t *testing.T) {
	source := `<html><head><style>
		html, body { margin: 0; }
		.outer { margin-top: 12px; }
		.first { height: 0; margin-top: 90px; }
	</style></head><body>
		<div class="outer">leading inline text<div class="first"></div></div>
	</body></html>`
	doc, err := parseDocument(strings.NewReader(source))
	if err != nil {
		t.Fatal(err)
	}
	boxes, err := doc.Layout(800, 600)
	if err != nil {
		t.Fatal(err)
	}
	body := boxes[0].Children[0]
	if len(body.Children) != 1 {
		t.Fatalf("body children = %d, want outer", len(body.Children))
	}
	outer := body.Children[0]
	rules := collectCSSRules(doc)
	got := emptyBlockTopMarginStrut(doc.QuerySelector(".outer").node, outer, rules)
	if got.positive != 12 || got.negative != 0 {
		t.Fatalf("outer top-edge extrema before leading inline text = (+%v,%v), want (+12,0); first block margin must not cross inline content", got.positive, got.negative)
	}
}

// Stage 1476: display:contents wrappers preserve first-child BFC top-edge boundaries.
func TestLayoutEmptyTopMarginStrutStopsAtBFCThroughDisplayContents(t *testing.T) {
	source := `<html><head><style>
		html, body { margin: 0; }
		.outer { margin-top: 12px; }
		.contents-one, .contents-two { display: contents; }
		.isolated { display: flow-root; margin-top: 90px; }
		.later { height: 0; margin-top: 70px; }
	</style></head><body>
		<div class="outer">
			<div class="contents-one">
				<div class="contents-two"><div class="isolated"></div></div>
			</div>
			<div class="later"></div>
		</div>
	</body></html>`
	doc, err := parseDocument(strings.NewReader(source))
	if err != nil {
		t.Fatal(err)
	}
	boxes, err := doc.Layout(800, 600)
	if err != nil {
		t.Fatal(err)
	}
	body := boxes[0].Children[0]
	if len(body.Children) != 1 || len(body.Children[0].Children) != 2 {
		t.Fatalf("unexpected flattened outer child structure: body=%+v", body)
	}
	outer := body.Children[0]
	rules := collectCSSRules(doc)
	got := emptyBlockTopMarginStrut(doc.QuerySelector(".outer").node, outer, rules)
	if got.positive != 12 || got.negative != 0 {
		t.Fatalf("outer top-edge extrema through display:contents = (+%v,%v), want (+12,0); later sibling must remain beyond the first-child BFC boundary", got.positive, got.negative)
	}
}

 


// Stage 1530: trailing inline content prevents a final empty block's bottom
// margin from crossing the parent's bottom edge, including after contents flattening.

func TestLayoutEmptyBottomMarginStrutStopsAtBFCThroughDisplayContents(t *testing.T) {
	tests := []struct {
		name string
		after string
	}{
		{name: "BFC is final flattened child"},
		{name: "trailing inline content blocks last-child adjacency", after: "trailing text"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			source := `<html><head><style>
				html, body { margin: 0; }
				.outer { margin-bottom: 12px; }
				.contents-one, .contents-two { display: contents; }
				.isolated { display: flow-root; margin-bottom: 90px; }
				.inner { height: 0; margin-bottom: -40px; }
			</style></head><body>
				<div class="outer">
					<div class="contents-one"><div class="contents-two"><div class="isolated"><div class="inner"></div></div></div></div>
				` + tc.after + `
				</div>
			</body></html>`
			doc, err := parseDocument(strings.NewReader(source))
			if err != nil {
				t.Fatal(err)
			}
			boxes, err := doc.Layout(800, 600)
			if err != nil {
				t.Fatal(err)
			}
			body := boxes[0].Children[0]
			if len(body.Children) != 1 {
				t.Fatalf("body children = %d, want outer", len(body.Children))
			}
			outer := body.Children[0]
			rules := collectCSSRules(doc)
			got := emptyBlockBottomMarginStrut(doc.QuerySelector(".outer").node, outer, rules)
			if got.positive != 12 || got.negative != 0 {
				t.Fatalf("outer bottom-edge extrema = (+%v,%v), want (+12,0); descendant BFC margins must not leak through display:contents", got.positive, got.negative)
			}
		})
	}
}

 
// Stage 1478: display:none siblings are absent from both margin-collapse edges.
func TestLayoutEmptyMarginStrutsIgnoreDisplayNoneSiblings(t *testing.T) {
	source := `<html><head><style>
		html, body { margin: 0; }
		.outer { margin-top: 12px; margin-bottom: 12px; }
		.contents { display: contents; }
		.hidden { display: none; margin-top: 500px; margin-bottom: -600px; }
		.empty { height: 0; margin-top: 25px; margin-bottom: 30px; }
	</style></head><body>
		<div class="outer">
			<div class="hidden"></div>
			<div class="contents"><div class="empty"></div></div>
			<div class="hidden"></div>
		</div>
	</body></html>`
	doc, err := parseDocument(strings.NewReader(source))
	if err != nil {
		t.Fatal(err)
	}
	boxes, err := doc.Layout(800, 600)
	if err != nil {
		t.Fatal(err)
	}
	body := boxes[0].Children[0]
	if len(body.Children) != 1 || len(body.Children[0].Children) != 1 {
		t.Fatalf("unexpected display:none/contents layout structure: body=%+v", body)
	}
	outer := body.Children[0]
	rules := collectCSSRules(doc)
	node := doc.QuerySelector(".outer").node
	top := emptyBlockTopMarginStrut(node, outer, rules)
	if top.positive != 25 || top.negative != 0 {
		t.Fatalf("top-edge extrema with display:none siblings = (+%v,%v), want (+25,0)", top.positive, top.negative)
	}
	bottom := emptyBlockBottomMarginStrut(node, outer, rules)
	if bottom.positive != 30 || bottom.negative != 0 {
		t.Fatalf("bottom-edge extrema with display:none siblings = (+%v,%v), want (+30,0)", bottom.positive, bottom.negative)
	}
}

// Stage 1337: changing an empty descendant's signed margin inside a nested
// flow-root must change only the containing BFC flow height, not its
// external sibling margin gaps.
func TestLayoutParentBFCContainsNestedEmptyFlowRootDescendantMargins(t *testing.T) {
	layout := func(childTop string) (*LayoutBox, *LayoutBox, *LayoutBox, *LayoutBox, *LayoutBox, *LayoutBox) {
		t.Helper()
		source := `<html><head><style>
			html, body { margin: 0; }
			.previous { height: 10px; margin-bottom: 17px; }
			.parent { overflow: hidden; margin-top: 11px; margin-bottom: 13px; }
			.before { height: 10px; margin-bottom: 5px; }
			.isolated { display: flow-root; margin-top: 7px; margin-bottom: -3px; }
			.empty { margin-top: CHILD_TOP; margin-bottom: -5px; }
			.after { height: 10px; margin-top: 4px; }
			.next { height: 10px; margin-top: 19px; }
		</style></head><body>
			<div class="previous"></div>
			<div class="parent">
				<div class="before"></div>
				<div class="isolated"><div class="empty"></div></div>
				<div class="after"></div>
			</div>
			<div class="next"></div>
		</body></html>`
		source = strings.ReplaceAll(source, "CHILD_TOP", childTop)
		doc, err := parseDocument(strings.NewReader(source))
		if err != nil {
			t.Fatal(err)
		}
		boxes, err := doc.Layout(800, 600)
		if err != nil {
			t.Fatal(err)
		}
		body := boxes[0].Children[0]
		if len(body.Children) != 3 {
			t.Fatalf("body children = %d, want previous, parent, next", len(body.Children))
		}
		previous, parent, next := body.Children[0], body.Children[1], body.Children[2]
		if len(parent.Children) != 3 || len(parent.Children[1].Children) != 1 {
			t.Fatalf("unexpected parent BFC descendants: %+v", parent)
		}
		return previous, parent, parent.Children[0], parent.Children[1], parent.Children[2], next
	}

	previousSmall, parentSmall, beforeSmall, isolatedSmall, afterSmall, nextSmall := layout("20px")
	previousLarge, parentLarge, beforeLarge, isolatedLarge, afterLarge, nextLarge := layout("50px")

	if isolatedSmall.Content.Height != 15 || isolatedLarge.Content.Height != 45 {
		t.Fatalf("nested flow-root should contain empty child's collapsed margin: small=%v large=%v, want 15/45",
			isolatedSmall.Content.Height, isolatedLarge.Content.Height)
	}
	if parentLarge.Content.Height-parentSmall.Content.Height != 30 ||
		isolatedLarge.Content.Height-isolatedSmall.Content.Height != 30 ||
		afterLarge.Content.Y-afterSmall.Content.Y != 30 ||
		nextLarge.Content.Y-nextSmall.Content.Y != 30 {
		t.Fatalf("descendant margin change should add 30px only to contained flow: small parent/isolated/after/next=%+v/%+v/%+v/%+v; large=%+v/%+v/%+v/%+v",
			parentSmall, isolatedSmall, afterSmall, nextSmall, parentLarge, isolatedLarge, afterLarge, nextLarge)
	}
	if previousSmall.Content.Y != previousLarge.Content.Y ||
		parentSmall.Content.Y != parentLarge.Content.Y ||
		beforeSmall.Content.Y != beforeLarge.Content.Y ||
		isolatedSmall.Content.Y != isolatedLarge.Content.Y {
		t.Fatalf("descendant margin escaped through an ancestor or BFC top boundary: small=%+v/%+v/%+v/%+v; large=%+v/%+v/%+v/%+v",
			previousSmall, parentSmall, beforeSmall, isolatedSmall,
			previousLarge, parentLarge, beforeLarge, isolatedLarge)
	}
	previousGapSmall := parentSmall.Content.Y - (previousSmall.Content.Y + previousSmall.Content.Height)
	previousGapLarge := parentLarge.Content.Y - (previousLarge.Content.Y + previousLarge.Content.Height)
	nextGapSmall := nextSmall.Content.Y - (parentSmall.Content.Y + parentSmall.Content.Height)
	nextGapLarge := nextLarge.Content.Y - (parentLarge.Content.Y + parentLarge.Content.Height)
	if previousGapSmall != previousGapLarge || nextGapSmall != nextGapLarge {
		t.Fatalf("external sibling gaps changed: previous=%v/%v next=%v/%v",
			previousGapSmall, previousGapLarge, nextGapSmall, nextGapLarge)
	}
}


// Stage 1339: preserve signed margin extrema across a three-level empty
// descendant chain contained by a parent BFC. This extends Stage 1338 beyond
// the two-level reproducer and moves the positive/negative extrema between
// different boxes to catch order-dependent or repeated bottom-strut folding.
func TestLayoutParentBFCContainsThreeLevelEmptyBlockMarginStrut(t *testing.T) {
	tests := []struct {
		name string
		outerTop, outerBottom string
		middleTop, middleBottom string
		innerTop, innerBottom string
		wantHeight float64
	}{
		{
			name: "outer positive and inner negative extrema",
			outerTop: "30px", outerBottom: "-12px",
			middleTop: "18px", middleBottom: "-8px",
			innerTop: "25px", innerBottom: "-20px",
			wantHeight: 10,
		},
		{
			name: "inner positive and middle negative extrema",
			outerTop: "-15px", outerBottom: "7px",
			middleTop: "12px", middleBottom: "-25px",
			innerTop: "28px", innerBottom: "-9px",
			wantHeight: 3,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			source := `<html><head><style>
				html, body { margin: 0; }
				.parent { display: flow-root; min-height: 50%; margin-bottom: 7px; }
				.outer { margin-top: ` + tc.outerTop + `; margin-bottom: ` + tc.outerBottom + `; }
				.middle { margin-top: ` + tc.middleTop + `; margin-bottom: ` + tc.middleBottom + `; }
				.inner { margin-top: ` + tc.innerTop + `; margin-bottom: ` + tc.innerBottom + `; }
				.next { height: 5px; margin-top: 5px; }
			</style></head><body>
				<div class="parent"><div class="outer"><div class="middle"><div class="inner"></div></div></div></div>
				<div class="next"></div>
			</body></html>`
			doc, err := parseDocument(strings.NewReader(source))
			if err != nil {
				t.Fatal(err)
			}
			boxes, err := doc.Layout(800, 600)
			if err != nil {
				t.Fatal(err)
			}
			body := boxes[0].Children[0]
			if len(body.Children) != 2 {
				t.Fatalf("body children = %d, want parent and following sibling", len(body.Children))
			}
			parent, next := body.Children[0], body.Children[1]
			if len(parent.Children) != 1 ||
				len(parent.Children[0].Children) != 1 ||
				len(parent.Children[0].Children[0].Children) != 1 {
				t.Fatalf("unexpected three-level empty block chain: parent=%+v", parent)
			}
			if got := parent.Content.Height; got != tc.wantHeight {
				t.Errorf("parent content height = %v, want %v from three-level signed margin extrema", got, tc.wantHeight)
			}
			if got := parent.MarginBottom; got != 7 {
				t.Errorf("parent bottom margin = %v, want 7", got)
			}
			wantNextY := parent.Content.Y + parent.Content.Height + 7
			if got := next.Content.Y; got != wantNextY {
				t.Errorf("following sibling Y = %v, want %v; descendant strut must remain inside parent BFC", got, wantNextY)
			}
		})
	}
}


// Stage 1340: the same nested signed empty-block strut must be contained when
// the parent establishes its BFC through overflow or layout containment, not
// only through display: flow-root.
func TestLayoutParentBFCContainsNestedEmptyBlockStrutAcrossBFCTriggers(t *testing.T) {
	tests := []struct {
		name string
		bfc string
		wantHeight float64
	}{
		{name: "overflow hidden", bfc: "overflow: hidden;", wantHeight: 10},
		{name: "contain layout", bfc: "contain: layout;", wantHeight: 10},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			source := `<html><head><style>
				html, body { margin: 0; }
				.parent { ` + tc.bfc + ` min-height: 50%; margin-bottom: 7px; }
				.outer { margin-top: 30px; margin-bottom: -12px; }
				.middle { margin-top: 18px; margin-bottom: -8px; }
				.inner { margin-top: 25px; margin-bottom: -20px; }
				.next { height: 5px; margin-top: 5px; }
			</style></head><body>
				<div class="parent"><div class="outer"><div class="middle"><div class="inner"></div></div></div></div>
				<div class="next"></div>
			</body></html>`
			doc, err := parseDocument(strings.NewReader(source))
			if err != nil {
				t.Fatal(err)
			}
			boxes, err := doc.Layout(800, 600)
			if err != nil {
				t.Fatal(err)
			}
			body := boxes[0].Children[0]
			if len(body.Children) != 2 {
				t.Fatalf("body children = %d, want parent and following sibling", len(body.Children))
			}
			parent, next := body.Children[0], body.Children[1]
			if got := parent.Content.Height; got != tc.wantHeight {
				t.Errorf("parent content height = %v, want %v with %s BFC", got, tc.wantHeight, tc.name)
			}
			if got := parent.MarginBottom; got != 7 {
				t.Errorf("parent bottom margin = %v, want 7", got)
			}
			wantNextY := parent.Content.Y + parent.Content.Height + 7
			if got := next.Content.Y; got != wantNextY {
				t.Errorf("following sibling Y = %v, want %v; nested strut escaped %s BFC", got, wantNextY, tc.name)
			}
		})
	}
}


// Stage 1341: display: contents wrappers do not create a box or interrupt
// the adjoining empty-block margin chain. The promoted descendants' signed
// extrema must still be contained by the ancestor BFC.
func TestLayoutParentBFCContainsEmptyBlockStrutThroughDisplayContents(t *testing.T) {
	tests := []struct {
		name string
		contents string
		wantHeight float64
	}{
		{name: "contents between outer and middle", contents: `<div class="outer"><div class="contents"><div class="middle"><div class="inner"></div></div></div></div>`, wantHeight: 10},
		{name: "contents around middle and inner", contents: `<div class="outer"><div class="middle"><div class="contents"><div class="inner"></div></div></div></div>`, wantHeight: 10},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			source := `<html><head><style>
				html, body { margin: 0; }
				.parent { display: flow-root; min-height: 50%; margin-bottom: 7px; }
				.contents { display: contents; }
				.outer { margin-top: 30px; margin-bottom: -12px; }
				.middle { margin-top: 18px; margin-bottom: -8px; }
				.inner { margin-top: 25px; margin-bottom: -20px; }
				.next { height: 5px; margin-top: 5px; }
			</style></head><body>
				<div class="parent">` + tc.contents + `</div>
				<div class="next"></div>
			</body></html>`
			doc, err := parseDocument(strings.NewReader(source))
			if err != nil {
				t.Fatal(err)
			}
			boxes, err := doc.Layout(800, 600)
			if err != nil {
				t.Fatal(err)
			}
			body := boxes[0].Children[0]
			if len(body.Children) != 2 {
				t.Fatalf("body children = %d, want parent and following sibling", len(body.Children))
			}
			parent, next := body.Children[0], body.Children[1]
			if got := parent.Content.Height; got != tc.wantHeight {
				t.Errorf("parent content height = %v, want %v through display: contents", got, tc.wantHeight)
			}
			if got := parent.MarginBottom; got != 7 {
				t.Errorf("parent bottom margin = %v, want 7", got)
			}
			wantNextY := parent.Content.Y + parent.Content.Height + 7
			if got := next.Content.Y; got != wantNextY {
				t.Errorf("following sibling Y = %v, want %v; promoted descendant strut escaped parent BFC", got, wantNextY)
			}
		})
	}
}


// Stage 1342: display: contents can promote multiple empty block siblings,
// not just one descendant chain. Their adjoining signed margins must collapse
// as siblings while remaining inside the ancestor BFC.
func TestLayoutParentBFCContainsPromotedEmptySiblingStrutThroughDisplayContents(t *testing.T) {
	tests := []struct {
		name string
		contents string
	}{
		{
			name: "two promoted empty siblings",
			contents: `<div class="first"></div><div class="second"></div>`,
		},
		{
			name: "whitespace comment and hidden subtree between promoted siblings",
			contents: `
				<div class="first"></div>
				<!-- comments do not generate boxes -->
				<div style="display:none"><div class="hidden"></div></div>
				<div class="second"></div>
			`,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			source := `<html><head><style>
				html, body { margin: 0; }
				.parent { display: flow-root; min-height: 50%; margin-bottom: 7px; }
				.contents { display: contents; }
				.first { margin-top: 30px; margin-bottom: -12px; }
				.second { margin-top: 18px; margin-bottom: -20px; }
				.hidden { margin-top: 100px; margin-bottom: 100px; }
				.next { height: 5px; margin-top: 5px; }
			</style></head><body>
				<div class="parent"><div class="contents">` + tc.contents + `</div></div>
				<div class="next"></div>
			</body></html>`
			doc, err := parseDocument(strings.NewReader(source))
			if err != nil {
				t.Fatal(err)
			}
			boxes, err := doc.Layout(800, 600)
			if err != nil {
				t.Fatal(err)
			}
			body := boxes[0].Children[0]
			if len(body.Children) != 2 {
				t.Fatalf("body children = %d, want parent and following sibling", len(body.Children))
			}
			parent, next := body.Children[0], body.Children[1]
			if len(parent.Children) != 2 {
				t.Fatalf("promoted child boxes = %d, want two visible empty siblings", len(parent.Children))
			}
			if got := parent.Content.Height; got != 10 {
				t.Errorf("parent content height = %v, want 10 from promoted sibling margin extrema", got)
			}
			if got := parent.MarginBottom; got != 7 {
				t.Errorf("parent bottom margin = %v, want 7", got)
			}
			wantNextY := parent.Content.Y + parent.Content.Height + 7
			if got := next.Content.Y; got != wantNextY {
				t.Errorf("following sibling Y = %v, want %v; promoted sibling strut escaped parent BFC", got, wantNextY)
			}
		})
	}
}


// Stage 1343: nested display: contents wrappers are flattened recursively;
// their promoted block children must retain DOM order and the correct layout
// box association while sibling margin extrema collapse in the parent BFC.
func TestLayoutParentBFCContainsPromotedEmptySiblingsThroughNestedDisplayContents(t *testing.T) {
	source := `<html><head><style>
		html, body { margin: 0; }
		.parent { display: flow-root; min-height: 50%; margin-bottom: 7px; }
		.contents { display: contents; }
		.first { margin-top: 30px; margin-bottom: -12px; }
		.second { margin-top: 18px; margin-bottom: -20px; }
		.third { margin-top: 11px; margin-bottom: -4px; }
		.next { height: 5px; margin-top: 5px; }
	</style></head><body>
		<div class="parent">
			<div class="contents">
				<div class="contents">
					<div class="first"></div>
					<div class="contents">
						<div class="second"></div>
					</div>
				</div>
				<div class="third"></div>
			</div>
		</div>
		<div class="next"></div>
	</body></html>`
	doc, err := parseDocument(strings.NewReader(source))
	if err != nil {
		t.Fatal(err)
	}
	boxes, err := doc.Layout(800, 600)
	if err != nil {
		t.Fatal(err)
	}
	body := boxes[0].Children[0]
	if len(body.Children) != 2 {
		t.Fatalf("body children = %d, want parent and following sibling", len(body.Children))
	}
	parent, next := body.Children[0], body.Children[1]
	if len(parent.Children) != 3 {
		t.Fatalf("promoted child boxes = %d, want three in-flow blocks", len(parent.Children))
	}
	for i, child := range parent.Children {
		if child.TagName != "div" {
			t.Errorf("promoted child %d tag = %q, want div", i, child.TagName)
		}
	}
	// The adjoining strut uses the largest positive margin (+30px) and
	// smallest negative margin (-20px), independent of wrapper depth.
	if got := parent.Content.Height; got != 10 {
		t.Errorf("parent content height = %v, want 10 from nested promoted sibling extrema", got)
	}
	if got := parent.MarginBottom; got != 7 {
		t.Errorf("parent bottom margin = %v, want 7", got)
	}
	wantNextY := parent.Content.Y + parent.Content.Height + 7
	if got := next.Content.Y; got != wantNextY {
		t.Errorf("following sibling Y = %v, want %v; nested promoted strut escaped parent BFC", got, wantNextY)
	}
}



// Stage 1364: atomic inline-level boxes separate adjoining block margins.
// Their own layout boxes are retained by this block-layout subset, but their
// inline outer display type prevents margin collapse on both sides.
// TestLayoutAdjacentAtomicInlineBoxesKeepTheirOwnMargins verifies that
// adjacent atomic inline boxes remain separate margin boundaries in block flow.
func TestLayoutAdjacentAtomicInlineBoxesKeepTheirOwnMargins(t *testing.T) {
	source := `<html><head><style>
		html, body { margin: 0; }
		.parent { display: flow-root; }
		.first { height: 10px; margin-bottom: 12px; }
		.atomic { display: inline-block; width: 40px; height: 10px; margin-top: 18px; margin-bottom: 15px; }
		.last { height: 10px; margin-top: 25px; }
	</style></head><body><div class="parent">
		<div class="first"></div>
		<div class="atomic"></div>
		<div class="atomic"></div>
		<div class="last"></div>
	</div></body></html>`
	doc, err := parseDocument(strings.NewReader(source))
	if err != nil {
		t.Fatal(err)
	}
	boxes, err := doc.Layout(800, 600)
	if err != nil {
		t.Fatal(err)
	}
	parent := boxes[0].Children[0].Children[0]
	if len(parent.Children) != 4 {
		t.Fatalf("parent child boxes = %d, want first block, two atomic inline-blocks, and last block", len(parent.Children))
	}
	first, atomicA, atomicB, last := parent.Children[0], parent.Children[1], parent.Children[2], parent.Children[3]
	for i, atomic := range []*LayoutBox{atomicA, atomicB} {
		if atomic.Content.Width != 40 || atomic.Content.Height != 10 {
			t.Errorf("atomic box %d content size = %vx%v, want 40x10", i, atomic.Content.Width, atomic.Content.Height)
		}
	}
	gaps := []struct {
		name string
		got float64
		want float64
	}{
		// Separate margins on either side of an inline-level boundary add;
		// they do not collapse into one adjoining block-margin strut.
		{name: "block to atomic", got: atomicA.Content.Y - (first.Content.Y + first.Content.Height), want: 30}, // 12px + 18px
		{name: "atomic to atomic", got: atomicB.Content.Y - (atomicA.Content.Y + atomicA.Content.Height), want: 33}, // 15px + 18px
		{name: "atomic to block", got: last.Content.Y - (atomicB.Content.Y + atomicB.Content.Height), want: 40}, // 15px + 25px
	}
	for _, gap := range gaps {
		if gap.got != gap.want {
			t.Errorf("%s content gap = %v, want %v; atomic inline margins must not collapse with adjacent block/atomic margins",
				gap.name, gap.got, gap.want)
		}
	}
}


// TestLayoutAdjacentAtomicInlineBoxesKeepMixedSignMargins verifies that
// negative margins remain independent across each atomic inline boundary.
// The adjoining values add rather than collapsing into a positive/negative
// margin strut, including the overlapping atomic-to-atomic case.
func TestLayoutAdjacentAtomicInlineBoxesKeepMixedSignMargins(t *testing.T) {
	source := `<html><head><style>
		html, body { margin: 0; }
		.parent { display: flow-root; }
		.first { height: 10px; margin-bottom: 12px; }
		.atomic { display: inline-block; width: 40px; height: 10px; margin-top: -8px; margin-bottom: -15px; }
		.atomic.second { margin-top: 6px; margin-bottom: 7px; }
		.last { height: 10px; margin-top: -20px; }
	</style></head><body><div class="parent">
		<div class="first"></div>
		<div class="atomic"></div>
		<div class="atomic second"></div>
		<div class="last"></div>
	</div></body></html>`
	doc, err := parseDocument(strings.NewReader(source))
	if err != nil {
		t.Fatal(err)
	}
	boxes, err := doc.Layout(800, 600)
	if err != nil {
		t.Fatal(err)
	}
	parent := boxes[0].Children[0].Children[0]
	if len(parent.Children) != 4 {
		t.Fatalf("parent child boxes = %d, want first block, two atomic inline-blocks, and last block", len(parent.Children))
	}
	first, atomicA, atomicB, last := parent.Children[0], parent.Children[1], parent.Children[2], parent.Children[3]
	gaps := []struct {
		name string
		got  float64
		want float64
	}{
		{name: "block to atomic", got: atomicA.Content.Y - (first.Content.Y + first.Content.Height), want: 4}, // 12px + -8px
		{name: "atomic to atomic", got: atomicB.Content.Y - (atomicA.Content.Y + atomicA.Content.Height), want: -9}, // -15px + 6px
		{name: "atomic to block", got: last.Content.Y - (atomicB.Content.Y + atomicB.Content.Height), want: -13}, // 7px + -20px
	}
	for _, gap := range gaps {
		if gap.got != gap.want {
			t.Errorf("%s content gap = %v, want %v; mixed-sign margins across atomic inline boundaries must remain separate", gap.name, gap.got, gap.want)
		}
	}
}


// TestLayoutAdjacentModernInlineFlowRootsKeepMixedSignMargins verifies that
// both modern inline flow-root keyword orders preserve separate margins
// between neighboring block and atomic inline-level boxes.
func TestLayoutAdjacentModernInlineFlowRootsKeepMixedSignMargins(t *testing.T) {
	// Every accepted ordering of the inline, flow-root, and list-item
	// display keywords must retain the same atomic outer-margin boundaries.
	for _, display := range []string{
		"inline flow-root", "flow-root inline",
		"inline flow-root list-item", "inline list-item flow-root",
		"flow-root inline list-item", "flow-root list-item inline",
		"list-item inline flow-root", "list-item flow-root inline",
	} {
		for _, promoted := range []bool{false, true} {
			name := "direct"
			atomicMarkup := `<div class="atomic"></div><div class="atomic second"></div>`
			if promoted {
				name = "nested display contents"
				atomicMarkup = `<div class="contents"><div class="contents"><div class="atomic"></div></div></div><div class="contents"><div class="atomic second"></div></div>`
			}
			t.Run(name+"/"+strings.ReplaceAll(display, " ", "_"), func(t *testing.T) {
				source := fmt.Sprintf(`<html><head><style>
					html, body { margin: 0; }
					.parent { display: flow-root; }
					.contents { display: contents; }
					.first { height: 10px; margin-bottom: 12px; }
					.atomic { display: %s; width: 40px; height: 10px; margin-top: -8px; margin-bottom: -15px; }
					.atomic.second { margin-top: 6px; margin-bottom: 7px; }
					.last { height: 10px; margin-top: -20px; }
				</style></head><body><div class="parent">
					<div class="first"></div>
					%s
					<div class="last"></div>
				</div></body></html>`, display, atomicMarkup)
				doc, err := parseDocument(strings.NewReader(source))
				if err != nil { t.Fatal(err) }
				boxes, err := doc.Layout(800, 600)
				if err != nil { t.Fatal(err) }
				parent := boxes[0].Children[0].Children[0]
				if len(parent.Children) != 4 {
					t.Fatalf("parent child boxes = %d, want first block, two atomic inline flow-roots, and last block", len(parent.Children))
				}
				first, atomicA, atomicB, last := parent.Children[0], parent.Children[1], parent.Children[2], parent.Children[3]
				for i, atomic := range []*LayoutBox{atomicA, atomicB} {
					if atomic.Content.Width != 40 || atomic.Content.Height != 10 {
						t.Errorf("atomic box %d content size = %vx%v, want 40x10", i, atomic.Content.Width, atomic.Content.Height)
					}
				}
				gaps := []struct {
					name string
					got, want float64
				}{
					{name: "block to atomic", got: atomicA.Content.Y - (first.Content.Y + first.Content.Height), want: 4},
					{name: "atomic to atomic", got: atomicB.Content.Y - (atomicA.Content.Y + atomicA.Content.Height), want: -9},
					{name: "atomic to block", got: last.Content.Y - (atomicB.Content.Y + atomicB.Content.Height), want: -13},
				}
				for _, gap := range gaps {
					if gap.got != gap.want {
						t.Errorf("%s content gap = %v, want %v for display %q (%s)", gap.name, gap.got, gap.want, display, name)
					}
				}
			})
		}
	}
}

func TestLayoutAtomicInlineBlockSeparatesAdjacentBlockMargins(t *testing.T) {
	source := `<html><head><style>
		html, body { margin: 0; }
		.parent { display: flow-root; }
		.first { margin-top: 30px; margin-bottom: 12px; }
		.atomic { display: inline-block; margin-top: 18px; margin-bottom: 15px; }
		.atomic-child { height: 10px; }
		.last { margin-top: 25px; }
	</style></head><body>
		<div class="parent">
			<div class="first"></div>
			<div class="atomic"><div class="atomic-child"></div></div>
			<div class="last"></div>
		</div>
	</body></html>`
	doc, err := parseDocument(strings.NewReader(source))
	if err != nil {
		t.Fatal(err)
	}
	boxes, err := doc.Layout(800, 600)
	if err != nil {
		t.Fatal(err)
	}
	parent := boxes[0].Children[0].Children[0]
	if len(parent.Children) != 3 {
		t.Fatalf("parent child boxes = %d, want first block, atomic inline-block, and last block", len(parent.Children))
	}
	first, atomic, last := parent.Children[0], parent.Children[1], parent.Children[2]
	if len(atomic.Children) != 1 || atomic.Content.Height != 10 {
		t.Fatalf("atomic inline-block should retain its non-empty child layout: %+v", atomic)
	}
	if got := atomic.Content.Y - (first.Content.Y + first.Content.Height); got != 18 {
		t.Errorf("first-to-inline-block content gap = %v, want 18; block bottom and inline-block top margins must remain separate", got)
	}
	if got := last.Content.Y - (atomic.Content.Y + atomic.Content.Height); got != 40 {
		t.Errorf("inline-block-to-last content gap = %v, want 40; inline-block bottom and block top margins must remain separate", got)
	}
}




 
// Stage 1702: padding and borders contribute to content-edge measurements,
// but must not change the independent outer-margin gaps at atomic boundaries.
func TestLayoutAdjacentModernInlineFlowRootsKeepMarginsWithPaddingAndBorders(t *testing.T) {
	for _, display := range []string{"inline flow-root", "flow-root inline"} {
		for _, promoted := range []bool{false, true} {
			name := "direct"
			atomicMarkup := `<div class="atomic"></div><div class="atomic second"></div>`
			if promoted {
				name = "nested display contents"
				atomicMarkup = `<div class="contents"><div class="contents"><div class="atomic"></div></div></div><div class="contents"><div class="atomic second"></div></div>`
			}
			t.Run(name+"/"+strings.ReplaceAll(display, " ", "_"), func(t *testing.T) {
				source := fmt.Sprintf(`<html><head><style>
					html, body { margin: 0; }
					.parent { display: flow-root; }
					.contents { display: contents; }
					.first { height: 10px; margin-bottom: 12px; }
					.atomic { display: %s; box-sizing: content-box; width: 40px; height: 10px;
						padding: 3px; border: 2px solid; margin-top: -8px; margin-bottom: -15px; }
					.atomic.second { margin-top: 6px; margin-bottom: 7px; }
					.last { height: 10px; margin-top: -20px; }
				</style></head><body><div class="parent">
					<div class="first"></div>
					%s
					<div class="last"></div>
				</div></body></html>`, display, atomicMarkup)
				doc, err := parseDocument(strings.NewReader(source))
				if err != nil { t.Fatal(err) }
				boxes, err := doc.Layout(800, 600)
				if err != nil { t.Fatal(err) }
				parent := boxes[0].Children[0].Children[0]
				if len(parent.Children) != 4 {
					t.Fatalf("parent child boxes = %d, want first block, two atomic inline flow-roots, and last block", len(parent.Children))
				}
				first, atomicA, atomicB, last := parent.Children[0], parent.Children[1], parent.Children[2], parent.Children[3]
				for i, atomic := range []*LayoutBox{atomicA, atomicB} {
					if atomic.Content.Width != 40 || atomic.Content.Height != 10 {
						t.Errorf("atomic box %d content size = %vx%v, want 40x10", i, atomic.Content.Width, atomic.Content.Height)
					}
					if atomic.PaddingTop != 3 || atomic.PaddingBottom != 3 || atomic.BorderTop != 2 || atomic.BorderBottom != 2 {
						t.Errorf("atomic box %d vertical edges = padding %v/%v border %v/%v, want padding 3/3 and border 2/2", i, atomic.PaddingTop, atomic.PaddingBottom, atomic.BorderTop, atomic.BorderBottom)
					}
				}
				// Content-edge gaps include the adjacent box's 5px padding+border
				// while preserving the separate margins on each side.
				gaps := []struct {
					name string
					got, want float64
				}{
					{name: "block to atomic", got: atomicA.Content.Y - (first.Content.Y + first.Content.Height), want: 9},
					{name: "atomic to atomic", got: atomicB.Content.Y - (atomicA.Content.Y + atomicA.Content.Height), want: 1},
					{name: "atomic to block", got: last.Content.Y - (atomicB.Content.Y + atomicB.Content.Height), want: -8},
				}
				for _, gap := range gaps {
					if gap.got != gap.want {
						t.Errorf("%s content gap = %v, want %v for display %q (%s)", gap.name, gap.got, gap.want, display, name)
					}
				}
			})
		}
	}
}

// Stage 1372: explicitly sized empty inline flow-root boxes retain atomic geometry.
func TestLayoutExplicitlySizedEmptyInlineFlowRootRetainsGeometry(t *testing.T) {
	for _, boxSizing := range []struct {
		name          string
		contentWidth  float64
		contentHeight float64
	}{
		{name: "content-box", contentWidth: 24, contentHeight: 16},
		{name: "border-box", contentWidth: 14, contentHeight: 6},
	} {
		for _, display := range []string{"inline flow-root", "flow-root inline"} {
			for _, promoted := range []bool{false, true} {
				name := "direct"
				atomicMarkup := `<div class="atomic"></div>`
				if promoted {
					name = "nested display contents"
					atomicMarkup = `<div class="contents"><div class="contents">` + atomicMarkup + `</div></div>`
				}
				t.Run(boxSizing.name+"/"+name+"/"+strings.ReplaceAll(display, " ", "_"), func(t *testing.T) {
					source := fmt.Sprintf(`<html><head><style>
						html, body { margin: 0; }
						.parent { display: flow-root; height: 200px; }
						.first { height: 10px; margin-bottom: 12px; }
						.contents { display: contents; }
						.atomic { display: %s; box-sizing: %s; width: 24px; height: 16px;
							padding: 3px; border: 2px solid; margin-top: 18px; margin-bottom: 15px; }
						.last { height: 10px; margin-top: 25px; }
					</style></head><body>
						<div class="parent">
							<div class="first"></div>
							%s
							<div class="last"></div>
						</div>
					</body></html>`, display, boxSizing.name, atomicMarkup)
					doc, err := parseDocument(strings.NewReader(source))
					if err != nil {
						t.Fatal(err)
					}
					boxes, err := doc.Layout(800, 600)
					if err != nil {
						t.Fatal(err)
					}
					parent := boxes[0].Children[0].Children[0]
					if len(parent.Children) != 3 {
						t.Fatalf("parent child boxes = %d, want first block, empty atomic inline flow-root, and last block", len(parent.Children))
					}
					first, atomic, last := parent.Children[0], parent.Children[1], parent.Children[2]
					if len(atomic.Children) != 0 {
						t.Fatalf("empty atomic inline flow-root unexpectedly has children: %+v", atomic.Children)
					}
					if atomic.Content.Width != boxSizing.contentWidth || atomic.Content.Height != boxSizing.contentHeight {
						t.Errorf("empty atomic content size = %vx%v, want %vx%v", atomic.Content.Width, atomic.Content.Height, boxSizing.contentWidth, boxSizing.contentHeight)
					}
					if atomic.PaddingTop != 3 || atomic.PaddingRight != 3 || atomic.PaddingBottom != 3 || atomic.PaddingLeft != 3 ||
						atomic.BorderTop != 2 || atomic.BorderRight != 2 || atomic.BorderBottom != 2 || atomic.BorderLeft != 2 {
						t.Errorf("empty atomic edge sizes = padding %+v borders %+v, want 3px padding and 2px borders", []float64{atomic.PaddingTop, atomic.PaddingRight, atomic.PaddingBottom, atomic.PaddingLeft}, []float64{atomic.BorderTop, atomic.BorderRight, atomic.BorderBottom, atomic.BorderLeft})
					}
					atomicOuterTop := atomic.Content.Y - atomic.PaddingTop - atomic.BorderTop
					atomicOuterBottom := atomic.Content.Y + atomic.Content.Height + atomic.PaddingBottom + atomic.BorderBottom
					if got := atomicOuterTop - (first.Content.Y + first.Content.Height); got != 30 {
						t.Errorf("leading border-edge gap = %v, want 30", got)
					}
					if got := last.Content.Y - atomicOuterBottom; got != 40 {
						t.Errorf("trailing border-edge gap = %v, want 40", got)
					}
				})
			}
		}
	}
}

// Stage 1369: negative margins on both sides of a modern atomic inline
// flow-root remain independent across block-flow boundaries.
// Empty atomic inline flow-root boxes use their intrinsic zero width when
// width is auto; unlike block boxes, they must not stretch or center via auto margins.
func TestLayoutEmptyInlineFlowRootAutoWidthShrinkToFit(t *testing.T) {
	for _, display := range []string{"inline flow-root", "flow-root inline"} {
		for _, promoted := range []bool{false, true} {
			name := "direct"
			atomicMarkup := `<div class="atomic"></div>`
			if promoted {
				name = "nested display contents"
				atomicMarkup = `<div class="contents"><div class="contents">` + atomicMarkup + `</div></div>`
			}
			t.Run(name+"/"+strings.ReplaceAll(display, " ", "_"), func(t *testing.T) {
				source := fmt.Sprintf(`<html><head><style>
					html, body { margin: 0; }
					.parent { display: flow-root; width: 240px; }
					.contents { display: contents; }
					.atomic { display: %s; width: auto; margin-left: auto; margin-right: auto;
						padding: 3px; border: 2px solid; }
				</style></head><body><div class="parent">%s</div></body></html>`, display, atomicMarkup)
				doc, err := parseDocument(strings.NewReader(source))
				if err != nil {
					t.Fatal(err)
				}
				boxes, err := doc.Layout(800, 600)
				if err != nil {
					t.Fatal(err)
				}
				parent := boxes[0].Children[0].Children[0]
				if len(parent.Children) != 1 {
					t.Fatalf("parent child boxes = %d, want one empty atomic inline flow-root", len(parent.Children))
				}
				atomic := parent.Children[0]
				if atomic.Content.Width != 0 {
					t.Errorf("auto-width empty atomic content width = %v, want intrinsic zero", atomic.Content.Width)
				}
				if atomic.MarginLeft != 0 || atomic.MarginRight != 0 {
					t.Errorf("inline auto margins = %v/%v, want 0/0", atomic.MarginLeft, atomic.MarginRight)
				}
				if atomic.PaddingLeft != 3 || atomic.PaddingRight != 3 || atomic.BorderLeft != 2 || atomic.BorderRight != 2 {
					t.Errorf("horizontal edges = padding %v/%v, border %v/%v; want 3px/3px and 2px/2px", atomic.PaddingLeft, atomic.PaddingRight, atomic.BorderLeft, atomic.BorderRight)
				}
				if got := atomic.Content.X - parent.Content.X; got != 5 {
					t.Errorf("atomic content left offset = %v, want 5", got)
				}
			})
		}
	}
}

// Empty atomic inline flow-root auto width still obeys min/max-width and box-sizing.
func TestLayoutEmptyInlineFlowRootAutoWidthConstraints(t *testing.T) {
	for _, tc := range []struct {
		name, boxSizing, minWidth, maxWidth string
		wantContentWidth float64
	}{
		{name: "min-width content-box", boxSizing: "content-box", minWidth: "12px", maxWidth: "none", wantContentWidth: 12},
		{name: "max-width content-box", boxSizing: "content-box", minWidth: "0", maxWidth: "0", wantContentWidth: 0},
		{name: "min-width border-box", boxSizing: "border-box", minWidth: "20px", maxWidth: "none", wantContentWidth: 10},
	} {
		t.Run(tc.name, func(t *testing.T) {
			source := fmt.Sprintf(`<html><head><style>
				html, body { margin: 0; }
				.parent { display: flow-root; width: 240px; }
				.atomic { display: inline flow-root; width: auto; min-width: %s; max-width: %s;
					box-sizing: %s; padding: 3px; border: 2px solid; margin-left: auto; margin-right: auto; }
			</style></head><body><div class="parent"><div class="atomic"></div></div></body></html>`,
				tc.minWidth, tc.maxWidth, tc.boxSizing)
			doc, err := parseDocument(strings.NewReader(source))
			if err != nil { t.Fatal(err) }
			boxes, err := doc.Layout(800, 600)
			if err != nil { t.Fatal(err) }
			parent := boxes[0].Children[0].Children[0]
			if len(parent.Children) != 1 { t.Fatalf("parent child boxes = %d, want one", len(parent.Children)) }
			atomic := parent.Children[0]
			if atomic.Content.Width != tc.wantContentWidth {
				t.Errorf("content width = %v, want %v", atomic.Content.Width, tc.wantContentWidth)
			}
			if atomic.MarginLeft != 0 || atomic.MarginRight != 0 {
				t.Errorf("inline auto margins = %v/%v, want 0/0", atomic.MarginLeft, atomic.MarginRight)
			}
		})
	}
}

// Positive minimum dimensions give an otherwise empty atomic inline box geometry.
func TestLayoutEmptyInlineFlowRootPositiveMinimumSizeIsLaidOut(t *testing.T) {
	for _, tc := range []struct {
		name, constraint string
		wantWidth, wantHeight float64
	}{
		{name: "min-width", constraint: "min-width: 18px;", wantWidth: 18},
		{name: "min-height", constraint: "min-height: 14px;", wantHeight: 14},
	} {
		t.Run(tc.name, func(t *testing.T) {
			source := fmt.Sprintf(`<html><head><style>
				html, body { margin: 0; }
				.parent { display: flow-root; width: 240px; }
				.atomic { display: inline flow-root; width: auto; height: auto; %s }
			</style></head><body><div class="parent"><div class="atomic"></div></div></body></html>`, tc.constraint)
			doc, err := parseDocument(strings.NewReader(source))
			if err != nil { t.Fatal(err) }
			boxes, err := doc.Layout(800, 600)
			if err != nil { t.Fatal(err) }
			parent := boxes[0].Children[0].Children[0]
			if len(parent.Children) != 1 {
				t.Fatalf("parent child boxes = %d, want one empty atomic inline flow-root", len(parent.Children))
			}
			atomic := parent.Children[0]
			if atomic.Content.Width != tc.wantWidth {
				t.Errorf("content width = %v, want %v", atomic.Content.Width, tc.wantWidth)
			}
			if atomic.Content.Height != tc.wantHeight {
				t.Errorf("content height = %v, want %v", atomic.Content.Height, tc.wantHeight)
			}
		})
	}
}


// Percentage width is resolvable against the containing block even when the
// empty atomic inline flow-root has no block-flow descendants.
func TestLayoutEmptyInlineFlowRootPercentageWidthIsLaidOut(t *testing.T) {
	source := `<html><head><style>
		html, body { margin: 0; }
		.parent { display: flow-root; width: 240px; }
		.atomic { display: inline flow-root; width: 25%; height: auto; }
	</style></head><body><div class="parent"><div class="atomic"></div></div></body></html>`
	doc, err := parseDocument(strings.NewReader(source))
	if err != nil { t.Fatal(err) }
	boxes, err := doc.Layout(800, 600)
	if err != nil { t.Fatal(err) }
	parent := boxes[0].Children[0].Children[0]
	if len(parent.Children) != 1 {
		t.Fatalf("parent child boxes = %d, want one percentage-width atomic inline flow-root", len(parent.Children))
	}
	if got := parent.Children[0].Content.Width; got != 60 {
		t.Errorf("content width = %v, want 60 (25%% of 240px)", got)
	}
}


 // Percentage width constraints on empty atomic inline flow-root boxes retain
 // the content-box/border-box distinction after min/max clamping.
func TestLayoutEmptyInlineFlowRootPercentageWidthBoxSizingAndConstraints(t *testing.T) {
	for _, tc := range []struct {
		name, boxSizing, constraint string
		wantContentWidth, wantOuterWidth float64
	}{
		{name: "content-box", boxSizing: "content-box", wantContentWidth: 120, wantOuterWidth: 144},
		{name: "border-box", boxSizing: "border-box", wantContentWidth: 96, wantOuterWidth: 120},
		{name: "content-box max-width", boxSizing: "content-box", constraint: "max-width: 100px;", wantContentWidth: 100, wantOuterWidth: 124},
		{name: "border-box max-width", boxSizing: "border-box", constraint: "max-width: 100px;", wantContentWidth: 76, wantOuterWidth: 100},
		{name: "content-box min-width", boxSizing: "content-box", constraint: "min-width: 130px;", wantContentWidth: 130, wantOuterWidth: 154},
		{name: "border-box min-width", boxSizing: "border-box", constraint: "min-width: 130px;", wantContentWidth: 106, wantOuterWidth: 130},
	} {
		t.Run(tc.name, func(t *testing.T) {
			source := fmt.Sprintf(`<html><head><style>
				html, body { margin: 0; }
				.parent { display: flow-root; width: 240px; }
				.atomic { display: inline flow-root; width: 50%%; box-sizing: %s;
					padding-left: 10px; padding-right: 10px;
					border-left: 2px solid; border-right: 2px solid;
					margin-left: auto; margin-right: auto; %s }
			</style></head><body><div class="parent"><div class="atomic"></div></div></body></html>`, tc.boxSizing, tc.constraint)
			doc, err := parseDocument(strings.NewReader(source))
			if err != nil { t.Fatal(err) }
			boxes, err := doc.Layout(800, 600)
			if err != nil { t.Fatal(err) }
			parent := boxes[0].Children[0].Children[0]
			if len(parent.Children) != 1 {
				t.Fatalf("parent child boxes = %d, want one percentage-width atomic inline flow-root", len(parent.Children))
			}
			atomic := parent.Children[0]
			if got := atomic.Content.Width; got != tc.wantContentWidth {
				t.Errorf("content width = %v, want %v", got, tc.wantContentWidth)
			}
			outerWidth := atomic.Content.Width + atomic.PaddingLeft + atomic.PaddingRight + atomic.BorderLeft + atomic.BorderRight
			if outerWidth != tc.wantOuterWidth {
				t.Errorf("outer width = %v, want %v", outerWidth, tc.wantOuterWidth)
			}
			if atomic.MarginLeft != 0 || atomic.MarginRight != 0 {
				t.Errorf("inline auto margins = %v/%v, want 0/0", atomic.MarginLeft, atomic.MarginRight)
			}
		})
	}
}

// Percentage height is an explicit atomic size only when the containing
// block's height is definite; unresolved percentages remain unlaid out.
func TestLayoutEmptyInlineFlowRootPercentageHeightRequiresDefiniteContainingHeight(t *testing.T) {
	for _, tc := range []struct {
		name, parentHeight string
		wantChild bool
		wantHeight float64
	}{
		{name: "definite containing height", parentHeight: "200px", wantChild: true, wantHeight: 50},
		{name: "indefinite containing height", parentHeight: "auto", wantChild: false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			source := fmt.Sprintf(`<html><head><style>
				html, body { margin: 0; }
				.parent { display: flow-root; width: 240px; height: %s; }
				.atomic { display: inline flow-root; width: auto; height: 25%%; }
			</style></head><body><div class="parent"><div class="atomic"></div></div></body></html>`, tc.parentHeight)
			doc, err := parseDocument(strings.NewReader(source))
			if err != nil { t.Fatal(err) }
			boxes, err := doc.Layout(800, 600)
			if err != nil { t.Fatal(err) }
			parent := boxes[0].Children[0].Children[0]
			if !tc.wantChild {
				if len(parent.Children) != 0 {
					t.Errorf("parent child boxes = %d, want no box for unresolved percentage height", len(parent.Children))
				}
				return
			}
			if len(parent.Children) != 1 {
				t.Fatalf("parent child boxes = %d, want one percentage-height atomic inline flow-root", len(parent.Children))
			}
			if got := parent.Children[0].Content.Height; got != tc.wantHeight {
				t.Errorf("content height = %v, want %v", got, tc.wantHeight)
			}
		})
	}
}

// Percentage min-width is resolved against the containing block's inline size.
func TestLayoutEmptyInlineFlowRootPercentageMinimumWidthIsLaidOut(t *testing.T) {
	source := `<html><head><style>
		html, body { margin: 0; }
		.parent { display: flow-root; width: 240px; }
		.atomic { display: inline flow-root; width: auto; min-width: 25%; }
	</style></head><body><div class="parent"><div class="atomic"></div></div></body></html>`
	doc, err := parseDocument(strings.NewReader(source))
	if err != nil { t.Fatal(err) }
	boxes, err := doc.Layout(800, 600)
	if err != nil { t.Fatal(err) }
	parent := boxes[0].Children[0].Children[0]
	if len(parent.Children) != 1 {
		t.Fatalf("parent child boxes = %d, want one empty atomic inline flow-root", len(parent.Children))
	}
	if got := parent.Children[0].Content.Width; got != 60 {
		t.Errorf("content width = %v, want 60 (25%% of 240px)", got)
	}
}

// Percentage min-height promotes an empty atomic inline box only with a definite containing height.
func TestLayoutEmptyInlineFlowRootPercentageMinimumHeightRequiresDefiniteContainingHeight(t *testing.T) {
	for _, tc := range []struct {
		name, parentHeight string
		wantChild bool
		wantHeight float64
	}{
		{name: "definite containing height", parentHeight: "200px", wantChild: true, wantHeight: 50},
		{name: "indefinite containing height", parentHeight: "auto", wantChild: false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			source := fmt.Sprintf(`<html><head><style>
				html, body { margin: 0; }
				.parent { display: flow-root; width: 240px; height: %s; }
				.atomic { display: inline flow-root; width: auto; height: auto; min-height: 25%%; }
			</style></head><body><div class="parent"><div class="atomic"></div></div></body></html>`, tc.parentHeight)
			doc, err := parseDocument(strings.NewReader(source))
			if err != nil { t.Fatal(err) }
			boxes, err := doc.Layout(800, 600)
			if err != nil { t.Fatal(err) }
			parent := boxes[0].Children[0].Children[0]
			if tc.wantChild {
				if len(parent.Children) != 1 { t.Fatalf("parent child boxes = %d, want one percentage-min-height atomic box", len(parent.Children)) }
				if got := parent.Children[0].Content.Height; got != tc.wantHeight {
					t.Errorf("atomic content height = %v, want %v", got, tc.wantHeight)
				}
			} else if len(parent.Children) != 0 {
				t.Errorf("parent child boxes = %d, want no layout box for unresolved percentage min-height", len(parent.Children))
			}
		})
	}
}


 // Percentage height and vertical min/max constraints share the ordinary
 // block sizing path; verify border-box edge conversion for atomic inline boxes.
func TestLayoutEmptyInlineFlowRootPercentageHeightBoxSizingAndConstraints(t *testing.T) {
	for _, tc := range []struct {
		name, boxSizing, constraint string
		wantContentHeight, wantOuterHeight float64
	}{
		{name: "content-box", boxSizing: "content-box", wantContentHeight: 100, wantOuterHeight: 114},
		{name: "border-box", boxSizing: "border-box", wantContentHeight: 86, wantOuterHeight: 100},
		{name: "content-box max-height", boxSizing: "content-box", constraint: "max-height: 80px;", wantContentHeight: 80, wantOuterHeight: 94},
		{name: "border-box max-height", boxSizing: "border-box", constraint: "max-height: 80px;", wantContentHeight: 66, wantOuterHeight: 80},
		{name: "content-box min-height", boxSizing: "content-box", constraint: "min-height: 120px;", wantContentHeight: 120, wantOuterHeight: 134},
		{name: "border-box min-height", boxSizing: "border-box", constraint: "min-height: 120px;", wantContentHeight: 106, wantOuterHeight: 120},
	} {
		t.Run(tc.name, func(t *testing.T) {
			source := fmt.Sprintf(`<html><head><style>
				html, body { margin: 0; }
				.parent { display: flow-root; width: 240px; height: 200px; }
				.atomic { display: inline flow-root; width: auto; height: 50%%; box-sizing: %s;
					padding-top: 5px; padding-bottom: 5px;
					border-top: 2px solid; border-bottom: 2px solid; %s }
			</style></head><body><div class="parent"><div class="atomic"></div></div></body></html>`, tc.boxSizing, tc.constraint)
			doc, err := parseDocument(strings.NewReader(source))
			if err != nil { t.Fatal(err) }
			boxes, err := doc.Layout(800, 600)
			if err != nil { t.Fatal(err) }
			parent := boxes[0].Children[0].Children[0]
			if len(parent.Children) != 1 {
				t.Fatalf("parent child boxes = %d, want one percentage-height atomic inline flow-root", len(parent.Children))
			}
			atomic := parent.Children[0]
			if got := atomic.Content.Height; got != tc.wantContentHeight {
				t.Errorf("content height = %v, want %v", got, tc.wantContentHeight)
			}
			outerHeight := atomic.Content.Height + atomic.PaddingTop + atomic.PaddingBottom + atomic.BorderTop + atomic.BorderBottom
			if outerHeight != tc.wantOuterHeight {
				t.Errorf("outer height = %v, want %v", outerHeight, tc.wantOuterHeight)
			}
		})
	}
}

// Percentage min-height keeps the box-sizing distinction for an empty atomic inline box.
func TestLayoutEmptyInlineFlowRootPercentageMinimumHeightBoxSizing(t *testing.T) {
	for _, tc := range []struct {
		name, boxSizing string
		wantContentHeight float64
	}{
		{name: "content-box", boxSizing: "content-box", wantContentHeight: 50},
		{name: "border-box", boxSizing: "border-box", wantContentHeight: 36},
	} {
		t.Run(tc.name, func(t *testing.T) {
			source := fmt.Sprintf(`<html><head><style>
				html, body { margin: 0; }
				.parent { display: flow-root; width: 240px; height: 200px; }
				.atomic { display: inline flow-root; width: auto; height: auto;
					min-height: 25%%; box-sizing: %s;
					padding-top: 5px; padding-bottom: 5px;
					border-top: 2px solid; border-bottom: 2px solid; }
			</style></head><body><div class="parent"><div class="atomic"></div></div></body></html>`, tc.boxSizing)
			doc, err := parseDocument(strings.NewReader(source))
			if err != nil { t.Fatal(err) }
			boxes, err := doc.Layout(800, 600)
			if err != nil { t.Fatal(err) }
			parent := boxes[0].Children[0].Children[0]
			if len(parent.Children) != 1 { t.Fatalf("atomic layout boxes = %d, want one", len(parent.Children)) }
			atomic := parent.Children[0]
			if got := atomic.Content.Height; got != tc.wantContentHeight {
				t.Errorf("content height = %v, want %v", got, tc.wantContentHeight)
			}
			outerHeight := atomic.Content.Height + atomic.PaddingTop + atomic.PaddingBottom + atomic.BorderTop + atomic.BorderBottom
			wantOuterHeight := 64.0
			if tc.boxSizing == "border-box" { wantOuterHeight = 50 }
			if outerHeight != wantOuterHeight {
				t.Errorf("outer height = %v, want %v", outerHeight, wantOuterHeight)
			}
		})
	}
}

func TestLayoutModernInlineFlowRootPreservesNegativeSiblingMarginsAsSeparate(t *testing.T) {
	// The list-item flag must not change the inline outer boundary. Exercise
	// every accepted ordering alongside the two-keyword forms.
	for _, display := range []string{
		"inline flow-root", "flow-root inline",
		"inline flow-root list-item", "inline list-item flow-root",
		"flow-root inline list-item", "flow-root list-item inline",
		"list-item inline flow-root", "list-item flow-root inline",
	} {
		for _, promoted := range []bool{false, true} {
			name := "direct"
			atomicMarkup := `<div class="atomic"><div class="atomic-child"></div></div>`
			if promoted {
				name = "nested display contents"
				atomicMarkup = `<div class="contents"><div class="contents">` + atomicMarkup + `</div></div>`
			}
			t.Run(name+"/"+strings.ReplaceAll(display, " ", "_"), func(t *testing.T) {
				source := fmt.Sprintf(`<html><head><style>
					html, body { margin: 0; }
					.parent { display: flow-root; }
					.first { height: 10px; margin-bottom: -12px; }
					.contents { display: contents; }
					.atomic { display: %s; margin-top: -18px; margin-bottom: -15px; }
					.atomic-child { height: 10px; }
					.last { height: 10px; margin-top: -25px; }
				</style></head><body>
					<div class="parent">
						<div class="first"></div>
						%s
						<div class="last"></div>
					</div>
				</body></html>`, display, atomicMarkup)
				doc, err := parseDocument(strings.NewReader(source))
				if err != nil {
					t.Fatal(err)
				}
				boxes, err := doc.Layout(800, 600)
				if err != nil {
					t.Fatal(err)
				}
				parent := boxes[0].Children[0].Children[0]
				if len(parent.Children) != 3 {
					t.Fatalf("parent child boxes = %d, want first block, atomic inline flow-root, and last block", len(parent.Children))
				}
				first, atomic, last := parent.Children[0], parent.Children[1], parent.Children[2]
				if len(atomic.Children) != 1 || atomic.Content.Height != 10 {
					t.Fatalf("atomic inline flow-root should retain its child layout: %+v", atomic)
				}
				// Negative margins remain separate across an inline-level box:
				// -12px + -18px before it, and -15px + -25px after it.
				if got := atomic.Content.Y - (first.Content.Y + first.Content.Height); got != -30 {
					t.Errorf("leading content gap = %v, want -30", got)
				}
				if got := last.Content.Y - (atomic.Content.Y + atomic.Content.Height); got != -40 {
					t.Errorf("trailing content gap = %v, want -40", got)
				}
			})
		}
	}
}


// Stage 1372: all inline/flow-root/list-item keyword permutations preserve
// positive and negative sibling margins, both directly and through contents.
func TestLayoutModernInlineFlowRootListItemSeparatesAdjacentBlockMargins(t *testing.T) {
	displays := []string{
		"inline flow-root list-item",
		"inline list-item flow-root",
		"flow-root inline list-item",
		"flow-root list-item inline",
		"list-item inline flow-root",
		"list-item flow-root inline",
	}
	marginCases := []struct {
		name string
		firstBottom, atomicTop, atomicBottom, lastTop float64
		wantLeading, wantTrailing float64
	}{
		{name: "positive margins", firstBottom: 12, atomicTop: 18, atomicBottom: 15, lastTop: 25, wantLeading: 30, wantTrailing: 40},
		{name: "negative margins", firstBottom: -12, atomicTop: -18, atomicBottom: -15, lastTop: -25, wantLeading: -30, wantTrailing: -40},
		{name: "mixed margins with negative leading gap", firstBottom: 12, atomicTop: -18, atomicBottom: -15, lastTop: 25, wantLeading: -6, wantTrailing: 10},
		{name: "mixed margins with positive leading gap", firstBottom: -12, atomicTop: 18, atomicBottom: 15, lastTop: -25, wantLeading: 6, wantTrailing: -10},
	}
	for _, display := range displays {
		for _, margins := range marginCases {
			for _, promoted := range []bool{false, true} {
				placement := "direct"
				atomicMarkup := `<div class="atomic"><div class="atomic-child"></div></div>`
				if promoted {
					placement = "nested display contents"
					atomicMarkup = `<div class="contents"><div class="contents">` + atomicMarkup + `</div></div>`
				}
				name := placement + "/" + strings.ReplaceAll(display, " ", "_") + "/" + margins.name
				t.Run(name, func(t *testing.T) {
					source := fmt.Sprintf(`<html><head><style>
						html, body { margin: 0; }
						.parent { display: flow-root; }
						.first { height: 10px; margin-bottom: %gpx; }
						.contents { display: contents; }
						.atomic { display: %s; margin-top: %gpx; margin-bottom: %gpx; }
						.atomic-child { height: 10px; }
						.last { height: 10px; margin-top: %gpx; }
					</style></head><body>
						<div class="parent">
							<div class="first"></div>
							%s
							<div class="last"></div>
						</div>
					</body></html>`,
						margins.firstBottom, display, margins.atomicTop, margins.atomicBottom, margins.lastTop, atomicMarkup)
					doc, err := parseDocument(strings.NewReader(source))
					if err != nil {
						t.Fatal(err)
					}
					boxes, err := doc.Layout(800, 600)
					if err != nil {
						t.Fatal(err)
					}
					parent := boxes[0].Children[0].Children[0]
					if len(parent.Children) != 3 {
						t.Fatalf("parent child boxes = %d, want first block, atomic inline list-item flow-root, and last block", len(parent.Children))
					}
					first, atomic, last := parent.Children[0], parent.Children[1], parent.Children[2]
					if len(atomic.Children) != 1 || atomic.Content.Height != 10 {
						t.Fatalf("atomic inline list-item flow-root should retain its child layout: %+v", atomic)
					}
					if got := atomic.Content.Y - (first.Content.Y + first.Content.Height); got != margins.wantLeading {
						t.Errorf("leading content gap = %v, want %v", got, margins.wantLeading)
					}
					if got := last.Content.Y - (atomic.Content.Y + atomic.Content.Height); got != margins.wantTrailing {
						t.Errorf("trailing content gap = %v, want %v", got, margins.wantTrailing)
					}
				})
			}
		}
	}
}


// Stage 1367: nested display:contents promotion must preserve the atomic
// boundary for both modern inline flow-root keyword orders.
func TestLayoutNestedContentsPromotesModernInlineFlowRootBoundary(t *testing.T) {
	for _, display := range []string{"inline flow-root", "flow-root inline"} {
		t.Run(display, func(t *testing.T) {
			source := fmt.Sprintf(`<html><head><style>
				html, body { margin: 0; }
				.parent { display: flow-root; }
				.first { margin-bottom: 12px; }
				.contents { display: contents; }
				.atomic { display: %s; margin-top: 18px; margin-bottom: 15px; }
				.atomic-child { height: 10px; }
				.last { margin-top: 25px; }
			</style></head><body>
				<div class="parent">
					<div class="first"></div>
					<div class="contents"><div class="contents">
						<div class="atomic"><div class="atomic-child"></div></div>
					</div></div>
					<div class="last"></div>
				</div>
			</body></html>`, display)
			doc, err := parseDocument(strings.NewReader(source))
			if err != nil { t.Fatal(err) }
			boxes, err := doc.Layout(800, 600)
			if err != nil { t.Fatal(err) }
			parent := boxes[0].Children[0].Children[0]
			if len(parent.Children) != 3 {
				t.Fatalf("parent child boxes = %d, want first block, promoted atomic box, and last block", len(parent.Children))
			}
			first, atomic, last := parent.Children[0], parent.Children[1], parent.Children[2]
			if len(atomic.Children) != 1 || atomic.Content.Height != 10 {
				t.Fatalf("promoted atomic inline flow-root should retain its child: %+v", atomic)
			}
			// The empty first block contributes its 12px bottom margin; the atomic
			// inline box contributes 18px top margin. The inline boundary keeps
			// them separate, so the visible gap is their 30px sum.
			if got := atomic.Content.Y - (first.Content.Y + first.Content.Height); got != 30 {
				t.Errorf("first-to-atomic content gap = %v, want 30", got)
			}
			if got := last.Content.Y - (atomic.Content.Y + atomic.Content.Height); got != 40 {
				t.Errorf("atomic-to-last content gap = %v, want 40", got)
			}
		})
	}
}


// Stage 1365: display:contents promotion must preserve atomic inline margin
// boundaries; the promoted inline-block is still an inline-level separator.
func TestLayoutPromotedAtomicInlineBlockSeparatesAdjacentBlockMargins(t *testing.T) {
	source := `<html><head><style>
		html, body { margin: 0; }
		.parent { display: flow-root; }
		.first { margin-top: 30px; margin-bottom: 12px; }
		.contents { display: contents; }
		.atomic { display: inline-block; margin-top: 18px; margin-bottom: 15px; }
		.atomic-child { height: 10px; }
		.last { margin-top: 25px; }
	</style></head><body>
		<div class="parent">
			<div class="first"></div>
			<div class="contents"><div class="atomic"><div class="atomic-child"></div></div></div>
			<div class="last"></div>
		</div>
	</body></html>`
	doc, err := parseDocument(strings.NewReader(source))
	if err != nil {
		t.Fatal(err)
	}
	boxes, err := doc.Layout(800, 600)
	if err != nil {
		t.Fatal(err)
	}
	parent := boxes[0].Children[0].Children[0]
	if len(parent.Children) != 3 {
		t.Fatalf("parent child boxes = %d, want first block, promoted inline-block, and last block", len(parent.Children))
	}
	first, atomic, last := parent.Children[0], parent.Children[1], parent.Children[2]
	if len(atomic.Children) != 1 || atomic.Content.Height != 10 {
		t.Fatalf("promoted atomic inline-block should retain its child layout: %+v", atomic)
	}
	if got := atomic.Content.Y - (first.Content.Y + first.Content.Height); got != 18 {
		t.Errorf("first-to-promoted-inline-block content gap = %v, want 18", got)
	}
	if got := last.Content.Y - (atomic.Content.Y + atomic.Content.Height); got != 40 {
		t.Errorf("promoted-inline-block-to-last content gap = %v, want 40", got)
	}
}



// Stage 1366: modern multi-keyword inline flow-root displays share the
// atomic inline-block margin-boundary behavior of the legacy inline-block alias.
func TestLayoutModernInlineFlowRootSeparatesAdjacentBlockMargins(t *testing.T) {
	for _, display := range []string{"inline flow-root", "flow-root inline"} {
		t.Run(display, func(t *testing.T) {
			source := fmt.Sprintf(`<html><head><style>
				html, body { margin: 0; }
				.parent { display: flow-root; }
				.first { margin-bottom: 12px; }
				.atomic { display: %s; margin-top: 18px; margin-bottom: 15px; }
				.atomic-child { height: 10px; }
				.last { margin-top: 25px; }
			</style></head><body>
				<div class="parent">
					<div class="first"></div>
					<div class="atomic"><div class="atomic-child"></div></div>
					<div class="last"></div>
				</div>
			</body></html>`, display)
			doc, err := parseDocument(strings.NewReader(source))
			if err != nil {
				t.Fatal(err)
			}
			boxes, err := doc.Layout(800, 600)
			if err != nil {
				t.Fatal(err)
			}
			parent := boxes[0].Children[0].Children[0]
			if len(parent.Children) != 3 {
				t.Fatalf("parent child boxes = %d, want first block, atomic inline flow-root, and last block", len(parent.Children))
			}
			first, atomic, last := parent.Children[0], parent.Children[1], parent.Children[2]
			if len(atomic.Children) != 1 || atomic.Content.Height != 10 {
				t.Fatalf("atomic inline flow-root should retain its child layout: %+v", atomic)
			}
			// The empty first block contributes its 12px bottom margin; the atomic
			// inline box contributes 18px top margin. The inline boundary keeps
			// them separate, so the visible gap is their 30px sum.
			if got := atomic.Content.Y - (first.Content.Y + first.Content.Height); got != 30 {
				t.Errorf("leading content gap = %v, want 30", got)
			}
			if got := last.Content.Y - (atomic.Content.Y + atomic.Content.Height); got != 40 {
				t.Errorf("trailing content gap = %v, want 40", got)
			}
		})
	}
}


// Stages 1458–1460: visibility:hidden must not erase the atomic inline
// margin boundary or signed margin arithmetic of a modern inline flow-root
// promoted through contents.
func TestLayoutHiddenPromotedModernInlineFlowRootSeparatesAdjacentBlockMargins(t *testing.T) {
	marginCases := []struct {
		name string
		firstBottom, atomicTop, atomicBottom, lastTop, childHeight, childMarginTop, childMarginBottom, nestedMarginTop, nestedMarginBottom, deepMarginTop, deepMarginBottom, wantAtomicHeight float64
		wantLeading, wantTrailing float64
	}{
		{name: "positive margins", firstBottom: 12, atomicTop: 18, atomicBottom: 15, lastTop: 25, childHeight: 10, wantAtomicHeight: 10, wantLeading: 30, wantTrailing: 40},
		{name: "negative margins", firstBottom: -12, atomicTop: -18, atomicBottom: -15, lastTop: -25, childHeight: 10, wantAtomicHeight: 10, wantLeading: -30, wantTrailing: -40},
		{name: "mixed margins with negative leading gap", firstBottom: 12, atomicTop: -18, atomicBottom: -15, lastTop: 25, childHeight: 10, wantAtomicHeight: 10, wantLeading: -6, wantTrailing: 10},
		{name: "mixed margins with positive leading gap", firstBottom: -12, atomicTop: 18, atomicBottom: 15, lastTop: -25, childHeight: 10, wantAtomicHeight: 10, wantLeading: 6, wantTrailing: -10},
		{name: "empty atomic child", firstBottom: 12, atomicTop: 18, atomicBottom: 15, lastTop: 25, childHeight: 0, wantAtomicHeight: 0, wantLeading: 30, wantTrailing: 40},
		{name: "empty child positive margins collapse internally", firstBottom: 12, atomicTop: 18, atomicBottom: 15, lastTop: 25, childHeight: 0, childMarginTop: 7, childMarginBottom: 11, wantAtomicHeight: 11, wantLeading: 30, wantTrailing: 40},
		{name: "empty child negative margins collapse internally", firstBottom: 12, atomicTop: 18, atomicBottom: 15, lastTop: 25, childHeight: 0, childMarginTop: -7, childMarginBottom: -11, wantAtomicHeight: 0, wantLeading: 30, wantTrailing: 40},
		{name: "empty child mixed margins collapse internally", firstBottom: 12, atomicTop: 18, atomicBottom: 15, lastTop: 25, childHeight: 0, childMarginTop: 11, childMarginBottom: -7, wantAtomicHeight: 4, wantLeading: 30, wantTrailing: 40},
		{name: "empty child mixed internal and external margins", firstBottom: 12, atomicTop: -18, atomicBottom: -15, lastTop: 25, childHeight: 0, childMarginTop: 11, childMarginBottom: -7, wantAtomicHeight: 4, wantLeading: -6, wantTrailing: 10},
		{name: "empty child negative internal margins with positive external gap", firstBottom: -12, atomicTop: 18, atomicBottom: 15, lastTop: -25, childHeight: 0, childMarginTop: -7, childMarginBottom: -11, wantAtomicHeight: 0, wantLeading: 6, wantTrailing: -10},
		{name: "nested empty descendants positive margins propagate", firstBottom: 12, atomicTop: 18, atomicBottom: 15, lastTop: 25, nestedMarginTop: 7, nestedMarginBottom: 11, wantAtomicHeight: 11, wantLeading: 30, wantTrailing: 40},
		{name: "nested empty descendants mixed margins propagate", firstBottom: -12, atomicTop: 18, atomicBottom: 15, lastTop: -25, nestedMarginTop: 11, nestedMarginBottom: -7, wantAtomicHeight: 4, wantLeading: 6, wantTrailing: -10},
		{name: "two nested empty levels positive margins use greatest edge", firstBottom: 12, atomicTop: 18, atomicBottom: 15, lastTop: 25, nestedMarginTop: 7, nestedMarginBottom: 11, deepMarginTop: 13, deepMarginBottom: 5, wantAtomicHeight: 13, wantLeading: 30, wantTrailing: 40},
		{name: "two nested empty levels negative margins clamp content height", firstBottom: -12, atomicTop: 18, atomicBottom: 15, lastTop: -25, nestedMarginTop: -7, nestedMarginBottom: -11, deepMarginTop: -5, deepMarginBottom: -13, wantAtomicHeight: 0, wantLeading: 6, wantTrailing: -10},
	}
	for _, display := range []string{"inline flow-root", "flow-root inline"} {
		for _, margins := range marginCases {
			t.Run(display+"/"+margins.name, func(t *testing.T) {
				source := fmt.Sprintf(`<html><head><style>
					html, body { margin: 0; }
					.parent { display: flow-root; }
					.first { height: 10px; margin-bottom: %gpx; }
					.contents { display: contents; }
					.atomic { display: %s; visibility: hidden; margin-top: %gpx; margin-bottom: %gpx; }
					.atomic-child { height: %gpx; margin-top: %gpx; margin-bottom: %gpx; }
					.nested-empty { margin-top: %gpx; margin-bottom: %gpx; }
					.deep-empty { margin-top: %gpx; margin-bottom: %gpx; }
					.last { height: 10px; margin-top: %gpx; }
				</style></head><body><div class="parent">
					<div class="first"></div>
					<div class="contents"><div class="contents"><div class="atomic"><div class="atomic-child"><div class="nested-empty"><div class="deep-empty"><div class="leaf-empty"></div></div></div></div></div></div></div>
					<div class="last"></div>
				</div></body></html>`,
					margins.firstBottom, display, margins.atomicTop, margins.atomicBottom, margins.childHeight, margins.childMarginTop, margins.childMarginBottom, margins.nestedMarginTop, margins.nestedMarginBottom, margins.deepMarginTop, margins.deepMarginBottom, margins.lastTop)
				doc, err := parseDocument(strings.NewReader(source))
				if err != nil { t.Fatal(err) }
				boxes, err := doc.Layout(800, 600)
				if err != nil { t.Fatal(err) }
				parent := boxes[0].Children[0].Children[0]
				if len(parent.Children) != 3 {
					t.Fatalf("parent child boxes = %d, want first, promoted hidden atomic, and last", len(parent.Children))
				}
				first, atomic, last := parent.Children[0], parent.Children[1], parent.Children[2]
				if len(atomic.Children) != 1 || atomic.Content.Height != margins.wantAtomicHeight || atomic.Children[0].Content.Height != margins.childHeight {
					t.Fatalf("hidden atomic inline flow-root must contain child margin geometry: %+v", atomic)
				}
				if got := atomic.Content.Y - (first.Content.Y + first.Content.Height); got != margins.wantLeading {
					t.Errorf("leading gap around hidden atomic inline flow-root = %v, want %v", got, margins.wantLeading)
				}
				if got := last.Content.Y - (atomic.Content.Y + atomic.Content.Height); got != margins.wantTrailing {
					t.Errorf("trailing gap around hidden atomic inline flow-root = %v, want %v", got, margins.wantTrailing)
				}
			})
		}
	}
}
// Stage 1344: a promoted non-empty block must remain a margin-collapse
// boundary between empty siblings, even when all three are nested under
// recursively flattened display: contents wrappers.
func TestLayoutParentBFCNonEmptyPromotedBlockSeparatesEmptySiblingStruts(t *testing.T) {
	source := `<html><head><style>
		html, body { margin: 0; }
		.parent { display: flow-root; }
		.contents { display: contents; }
		.first { margin-top: 30px; margin-bottom: -12px; }
		.middle { height: 10px; margin-top: 18px; margin-bottom: -20px; }
		.last { margin-top: 25px; margin-bottom: -30px; }
	</style></head><body>
		<div class="parent">
			<div class="contents">
				<div class="first"></div>
				<div class="contents"><div class="middle"></div></div>
				<div class="contents"><div class="last"></div></div>
			</div>
		</div>
	</body></html>`
	doc, err := parseDocument(strings.NewReader(source))
	if err != nil {
		t.Fatal(err)
	}
	boxes, err := doc.Layout(800, 600)
	if err != nil {
		t.Fatal(err)
	}
	parent := boxes[0].Children[0].Children[0]
	if len(parent.Children) != 3 {
		t.Fatalf("promoted child boxes = %d, want empty/non-empty/empty blocks", len(parent.Children))
	}
	first, middle, last := parent.Children[0], parent.Children[1], parent.Children[2]
	if first.Content.Height != 0 || last.Content.Height != 0 {
		t.Fatalf("outer promoted blocks should be empty: first=%v last=%v", first.Content.Height, last.Content.Height)
	}
	if middle.Content.Height != 10 {
		t.Fatalf("middle promoted block height = %v, want 10", middle.Content.Height)
	}
	// The first empty block's +30px top and -12px bottom margins collapse
	// through to the middle block's +18px top margin. The resulting strut is
	// +30px/-12px (=18px) from the parent's flow origin. Since the first
	// empty block's own Content.Y already includes its +30px top margin,
	// the measured gap from that content edge to the middle is -12px.
	// The middle block's non-zero content height prevents its top/bottom
	// margins from joining; its bottom (-20px) then collapses only with the
	// last block's top (+25px), yielding a separate 5px gap.
	if got := middle.Content.Y - (first.Content.Y + first.Content.Height); got != -12 {
		t.Errorf("first-to-middle content-edge offset = %v, want -12 after empty-block top margin is accounted for", got)
	}
	if got := last.Content.Y - (middle.Content.Y + middle.Content.Height); got != 5 {
		t.Errorf("middle-to-last gap = %v, want 5; margin struts must not cross non-empty content", got)
	}
}


// Stage 1345: inline content promoted through nested display: contents
// wrappers interrupts the adjoining empty-block margin chain. Each empty
// block keeps its own internal top/bottom collapse, but the two struts must
// not merge across the inline formatting boundary.
func TestLayoutParentBFCInlineContentThroughDisplayContentsSeparatesEmptyStruts(t *testing.T) {
	tests := []struct {
		name string
		separator string
		separatorStyle string
		wantGap float64
	}{
		{
			name: "text node through nested contents",
			separator: `inline text`,
			wantGap: 23,
		},
		{
			name: "inline element through nested contents",
			separator: `<span class="inline">x</span>`,
			separatorStyle: `.inline { display: inline; }`,
			wantGap: 23,
		},
		{
			name: "whitespace through nested contents remains transparent",
			separator: `   `,
			wantGap: 10,
		},
		{
			name: "whitespace around text through nested contents remains a boundary",
			separator: `   inline text   `,
			wantGap: 23,
		},
		{
			name: "whitespace around inline element through nested contents remains a boundary",
			separator: `  <span class="inline">x</span>  `,
			separatorStyle: `.inline { display: inline; }`,
			wantGap: 23,
		},
		{
			name: "whitespace-only contents siblings do not erase a nested text boundary",
			separator: `<div class="contents">   </div><div class="contents"><div class="contents">inline text</div></div><div class="contents">   </div>`,
			wantGap: 23,
		},
		{
			name: "whitespace-only contents siblings do not erase a nested inline-element boundary",
			separator: `<div class="contents">   </div><div class="contents"><span class="inline">x</span></div><div class="contents">   </div>`,
			separatorStyle: `.inline { display: inline; }`,
			wantGap: 23,
		},
		{
			name: "display-none inline element does not separate empty struts",
			separator: `<span class="hidden">hidden inline</span>`,
			separatorStyle: `.hidden { display: none; }`,
			wantGap: 10,
		},
		{
			name: "display-none contents descendant does not separate empty struts",
			separator: `<div class="contents"><span class="hidden">hidden text</span></div>`,
			separatorStyle: `.hidden { display: none; }`,
			wantGap: 10,
		},
		{
			name: "display-none inline after text preserves existing boundary",
			separator: `inline text<span class="hidden">hidden inline</span>`,
			separatorStyle: `.hidden { display: none; }`,
			wantGap: 23,
		},
		{
			name: "display-none inline after nested inline element preserves existing boundary",
			separator: `<span class="inline">x</span><span class="hidden">hidden inline</span>`,
			separatorStyle: `.inline { display: inline; } .hidden { display: none; }`,
			wantGap: 23,
		},
		{
			name: "visibility-hidden inline still separates empty struts",
			separator: `<span class="invisible">hidden inline</span>`,
			separatorStyle: `.invisible { display: inline; visibility: hidden; }`,
			wantGap: 23,
		},
		{
			name: "visibility-hidden contents wrapper preserves inherited inline boundary",
			separator: `<div class="invisible contents"><div class="contents"><span class="inline">hidden text</span></div></div>`,
			separatorStyle: `.invisible { visibility: hidden; } .inline { display: inline; }`,
			wantGap: 23,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			source := `<html><head><style>
				html, body { margin: 0; }
				.parent { display: flow-root; }
				.contents { display: contents; }
				.first { margin-top: 30px; margin-bottom: -12px; }
				.second { margin-top: 25px; margin-bottom: -20px; }
				.next { height: 5px; margin-top: 5px; }
				` + tc.separatorStyle + `
			</style></head><body>
				<div class="parent">
					<div class="contents">
						<div class="first"></div>
						<div class="contents">` + tc.separator + `</div>
						<div class="second"></div>
					</div>
				</div>
				<div class="next"></div>
			</body></html>`
			doc, err := parseDocument(strings.NewReader(source))
			if err != nil {
				t.Fatal(err)
			}
			boxes, err := doc.Layout(800, 600)
			if err != nil {
				t.Fatal(err)
			}
			body := boxes[0].Children[0]
			if len(body.Children) != 2 {
				t.Fatalf("body children = %d, want parent and next sibling", len(body.Children))
			}
			parent := body.Children[0]
			if len(parent.Children) != 2 {
				t.Fatalf("promoted block boxes = %d, want two empty blocks", len(parent.Children))
			}
			first, second := parent.Children[0], parent.Children[1]
			if first.Content.Height != 0 || second.Content.Height != 0 {
				t.Fatalf("promoted blocks should remain empty: first=%v second=%v", first.Content.Height, second.Content.Height)
			}
			gotGap := second.Content.Y - (first.Content.Y + first.Content.Height)
			if gotGap != tc.wantGap {
				firstStrut := newVerticalMarginStrut(first.MarginTop).addStrut(first.bottomMarginStrut)
				secondStrut := newVerticalMarginStrut(second.MarginTop).addStrut(second.bottomMarginStrut)
				t.Errorf("empty-block gap across separator = %v, want %v; firstY=%v firstHeight=%v firstChildren=%d first=%+v margin-strut=(positive=%v negative=%v value=%v); secondY=%v secondHeight=%v secondChildren=%d second=%+v margin-strut=(positive=%v negative=%v value=%v)",
					gotGap, tc.wantGap,
					first.Content.Y, first.Content.Height, len(first.Children),
					first, firstStrut.positive, firstStrut.negative, firstStrut.value(),
					second.Content.Y, second.Content.Height, len(second.Children),
					second, secondStrut.positive, secondStrut.negative, secondStrut.value())
			}
		})
	}
}


// Stage 1405: a percentage min-height larger than max-height wins for an
// empty atomic inline flow-root, with both box-sizing edge conversions.
func TestLayoutEmptyInlineFlowRootPercentageMinHeightOverridesMaxHeight(t *testing.T) {
	for _, tc := range []struct {
		name, boxSizing string
		wantContentHeight, wantOuterHeight float64
	}{
		{name: "content-box", boxSizing: "content-box", wantContentHeight: 50, wantOuterHeight: 64},
		{name: "border-box", boxSizing: "border-box", wantContentHeight: 36, wantOuterHeight: 50},
	} {
		t.Run(tc.name, func(t *testing.T) {
			source := fmt.Sprintf(`<html><head><style>
				html, body { margin: 0; }
				.parent { display: flow-root; width: 240px; height: 200px; }
				.atomic { display: inline flow-root; width: auto; height: auto;
					min-height: 25%%; max-height: 20%%; box-sizing: %s;
					padding-top: 5px; padding-bottom: 5px;
					border-top: 2px solid; border-bottom: 2px solid; }
			</style></head><body><div class="parent"><div class="atomic"></div></div></body></html>`, tc.boxSizing)
			doc, err := parseDocument(strings.NewReader(source))
			if err != nil { t.Fatal(err) }
			boxes, err := doc.Layout(800, 600)
			if err != nil { t.Fatal(err) }
			parent := boxes[0].Children[0].Children[0]
			if len(parent.Children) != 1 {
				t.Fatalf("parent child boxes = %d, want one constrained atomic inline flow-root", len(parent.Children))
			}
			atomic := parent.Children[0]
			if got := atomic.Content.Height; got != tc.wantContentHeight {
				t.Errorf("content height = %v, want %v (min-height:25%% must override max-height:20%%)", got, tc.wantContentHeight)
			}
			outerHeight := atomic.Content.Height + atomic.PaddingTop + atomic.PaddingBottom + atomic.BorderTop + atomic.BorderBottom
			if outerHeight != tc.wantOuterHeight {
				t.Errorf("outer height = %v, want %v", outerHeight, tc.wantOuterHeight)
			}
		})
	}
}


// Stage 1406: an unresolved percentage max-height must not clamp a definite min-height.
func TestLayoutEmptyInlineFlowRootUnresolvedPercentageMaxHeightDoesNotClampMinHeight(t *testing.T) {
	for _, tc := range []struct {
		name, boxSizing string
		wantContentHeight, wantOuterHeight float64
	}{
		{name: "content-box", boxSizing: "content-box", wantContentHeight: 40, wantOuterHeight: 54},
		{name: "border-box", boxSizing: "border-box", wantContentHeight: 26, wantOuterHeight: 40},
	} {
		t.Run(tc.name, func(t *testing.T) {
			source := fmt.Sprintf(`<html><head><style>
				html, body { margin: 0; }
				.parent { display: flow-root; width: 240px; height: auto; }
				.atomic { display: inline flow-root; width: auto; height: auto;
					min-height: 40px; max-height: 25%%; box-sizing: %s;
					padding-top: 5px; padding-bottom: 5px;
					border-top: 2px solid; border-bottom: 2px solid; }
			</style></head><body><div class="parent"><div class="atomic"></div></div></body></html>`, tc.boxSizing)
			doc, err := parseDocument(strings.NewReader(source))
			if err != nil { t.Fatal(err) }
			boxes, err := doc.Layout(800, 600)
			if err != nil { t.Fatal(err) }
			parent := boxes[0].Children[0].Children[0]
			if len(parent.Children) != 1 {
				t.Fatalf("parent child boxes = %d, want one min-height-constrained atomic inline flow-root", len(parent.Children))
			}
			atomic := parent.Children[0]
			if got := atomic.Content.Height; got != tc.wantContentHeight {
				t.Errorf("content height = %v, want %v; unresolved percentage max-height must behave as none", got, tc.wantContentHeight)
			}
			outerHeight := atomic.Content.Height + atomic.PaddingTop + atomic.PaddingBottom + atomic.BorderTop + atomic.BorderBottom
			if outerHeight != tc.wantOuterHeight {
				t.Errorf("outer height = %v, want %v", outerHeight, tc.wantOuterHeight)
			}
		})
	}
}


// Stage 1407: an unresolved percentage min-height must not override a definite max-height.
func TestLayoutEmptyInlineFlowRootUnresolvedPercentageMinHeightRespectsMaxHeight(t *testing.T) {
	for _, tc := range []struct {
		name, boxSizing string
		wantContentHeight, wantOuterHeight float64
	}{
		{name: "content-box", boxSizing: "content-box", wantContentHeight: 40, wantOuterHeight: 54},
		{name: "border-box", boxSizing: "border-box", wantContentHeight: 26, wantOuterHeight: 40},
	} {
		t.Run(tc.name, func(t *testing.T) {
			source := fmt.Sprintf(`<html><head><style>
				html, body { margin: 0; }
				.parent { display: flow-root; width: 240px; height: auto; }
				.atomic { display: inline flow-root; width: auto; height: auto;
					min-height: 50%%; max-height: 40px; box-sizing: %s;
					padding-top: 5px; padding-bottom: 5px;
					border-top: 2px solid; border-bottom: 2px solid; }
				.content { height: 80px; }
			</style></head><body><div class="parent"><div class="atomic"><div class="content"></div></div></div></body></html>`, tc.boxSizing)
			doc, err := parseDocument(strings.NewReader(source))
			if err != nil { t.Fatal(err) }
			boxes, err := doc.Layout(800, 600)
			if err != nil { t.Fatal(err) }
			parent := boxes[0].Children[0].Children[0]
			if len(parent.Children) != 1 {
				t.Fatalf("parent child boxes = %d, want one max-height-constrained atomic inline flow-root", len(parent.Children))
			}
			atomic := parent.Children[0]
			if len(atomic.Children) != 1 {
				t.Fatalf("atomic child boxes = %d, want one natural-height child", len(atomic.Children))
			}
			if got := atomic.Content.Height; got != tc.wantContentHeight {
				t.Errorf("content height = %v, want %v; unresolved percentage min-height must behave as auto while definite max-height applies", got, tc.wantContentHeight)
			}
			outerHeight := atomic.Content.Height + atomic.PaddingTop + atomic.PaddingBottom + atomic.BorderTop + atomic.BorderBottom
			if outerHeight != tc.wantOuterHeight {
				t.Errorf("outer height = %v, want %v", outerHeight, tc.wantOuterHeight)
			}
			if got := atomic.Children[0].Content.Height; got != 80 {
				t.Errorf("natural child content height = %v, want 80", got)
			}
		})
	}
}


// Stage 1408: percentage min-height resolves against the containing block content box.
func TestLayoutEmptyInlineFlowRootPercentageMinHeightUsesContainingContentHeight(t *testing.T) {
	for _, tc := range []struct {
		name, boxSizing string
		wantContentHeight, wantOuterHeight float64
	}{
		{name: "content-box", boxSizing: "content-box", wantContentHeight: 50, wantOuterHeight: 64},
		{name: "border-box", boxSizing: "border-box", wantContentHeight: 36, wantOuterHeight: 50},
	} {
		t.Run(tc.name, func(t *testing.T) {
			source := fmt.Sprintf(`<html><head><style>
				html, body { margin: 0; }
				.parent { display: flow-root; width: 240px; height: 200px;
					padding-top: 13px; padding-bottom: 17px;
					border-top: 3px solid; border-bottom: 4px solid; }
				.atomic { display: inline flow-root; width: auto; height: auto;
					min-height: 25%%; box-sizing: %s;
					padding-top: 5px; padding-bottom: 5px;
					border-top: 2px solid; border-bottom: 2px solid; }
			</style></head><body><div class="parent"><div class="atomic"></div></div></body></html>`, tc.boxSizing)
			doc, err := parseDocument(strings.NewReader(source))
			if err != nil { t.Fatal(err) }
			boxes, err := doc.Layout(800, 600)
			if err != nil { t.Fatal(err) }
			parent := boxes[0].Children[0].Children[0]
			if len(parent.Children) != 1 {
				t.Fatalf("parent child boxes = %d, want one percentage-min-height atomic inline flow-root", len(parent.Children))
			}
			atomic := parent.Children[0]
			if got := parent.Content.Height; got != 200 {
				t.Errorf("containing block content height = %v, want 200", got)
			}
			if got := atomic.Content.Height; got != tc.wantContentHeight {
				t.Errorf("atomic content height = %v, want %v from 25%% of the containing content height", got, tc.wantContentHeight)
			}
			outerHeight := atomic.Content.Height + atomic.PaddingTop + atomic.PaddingBottom + atomic.BorderTop + atomic.BorderBottom
			if outerHeight != tc.wantOuterHeight {
				t.Errorf("atomic outer height = %v, want %v", outerHeight, tc.wantOuterHeight)
			}
		})
	}
}


// Stage 1409: percentage max-height resolves against the containing block content box.
func TestLayoutEmptyInlineFlowRootPercentageMaxHeightUsesContainingContentHeight(t *testing.T) {
	for _, tc := range []struct {
		name, boxSizing string
		wantContentHeight, wantOuterHeight float64
	}{
		{name: "content-box", boxSizing: "content-box", wantContentHeight: 50, wantOuterHeight: 64},
		{name: "border-box", boxSizing: "border-box", wantContentHeight: 36, wantOuterHeight: 50},
	} {
		t.Run(tc.name, func(t *testing.T) {
			source := fmt.Sprintf(`<html><head><style>
				html, body { margin: 0; }
				.parent { display: flow-root; width: 240px; height: 200px;
					padding-top: 13px; padding-bottom: 17px;
					border-top: 3px solid; border-bottom: 4px solid; }
				.atomic { display: inline flow-root; width: auto; height: auto;
					max-height: 25%%; box-sizing: %s;
					padding-top: 5px; padding-bottom: 5px;
					border-top: 2px solid; border-bottom: 2px solid; }
				.content { height: 80px; }
			</style></head><body><div class="parent"><div class="atomic"><div class="content"></div></div></div></body></html>`, tc.boxSizing)
			doc, err := parseDocument(strings.NewReader(source))
			if err != nil { t.Fatal(err) }
			boxes, err := doc.Layout(800, 600)
			if err != nil { t.Fatal(err) }
			parent := boxes[0].Children[0].Children[0]
			if len(parent.Children) != 1 {
				t.Fatalf("parent child boxes = %d, want one percentage-max-height atomic inline flow-root", len(parent.Children))
			}
			atomic := parent.Children[0]
			if len(atomic.Children) != 1 {
				t.Fatalf("atomic child boxes = %d, want one natural-height child", len(atomic.Children))
			}
			if got := parent.Content.Height; got != 200 {
				t.Errorf("containing block content height = %v, want 200", got)
			}
			if got := atomic.Content.Height; got != tc.wantContentHeight {
				t.Errorf("atomic content height = %v, want %v from 25%% of the containing content height", got, tc.wantContentHeight)
			}
			outerHeight := atomic.Content.Height + atomic.PaddingTop + atomic.PaddingBottom + atomic.BorderTop + atomic.BorderBottom
			if outerHeight != tc.wantOuterHeight {
				t.Errorf("atomic outer height = %v, want %v", outerHeight, tc.wantOuterHeight)
			}
			if got := atomic.Children[0].Content.Height; got != 80 {
				t.Errorf("natural descendant content height = %v, want 80", got)
			}
		})
	}
}


// Stage 1410: descendant percentage max-height uses the containing block's clamped used content height.
func TestLayoutInlineFlowRootPercentageMaxHeightUsesContainingBlockMinHeightClamp(t *testing.T) {
	for _, tc := range []struct {
		name, boxSizing string
		wantContentHeight, wantOuterHeight float64
	}{
		{name: "content-box", boxSizing: "content-box", wantContentHeight: 120, wantOuterHeight: 134},
		{name: "border-box", boxSizing: "border-box", wantContentHeight: 106, wantOuterHeight: 120},
	} {
		t.Run(tc.name, func(t *testing.T) {
			source := fmt.Sprintf(`<html><head><style>
				html, body { margin: 0; }
				.parent { display: flow-root; width: 240px; height: 200px; min-height: 240px; }
				.atomic { display: inline flow-root; width: auto; height: auto;
					max-height: 50%%; box-sizing: %s;
					padding-top: 5px; padding-bottom: 5px;
					border-top: 2px solid; border-bottom: 2px solid; }
				.content { height: 180px; }
			</style></head><body><div class="parent"><div class="atomic"><div class="content"></div></div></div></body></html>`, tc.boxSizing)
			doc, err := parseDocument(strings.NewReader(source))
			if err != nil { t.Fatal(err) }
			boxes, err := doc.Layout(800, 600)
			if err != nil { t.Fatal(err) }
			parent := boxes[0].Children[0].Children[0]
			if len(parent.Children) != 1 || len(parent.Children[0].Children) != 1 {
				t.Fatalf("unexpected parent/atomic child structure: %+v", parent.Children)
			}
			atomic := parent.Children[0]
			if got := parent.Content.Height; got != 240 {
				t.Errorf("containing block used content height = %v, want 240 after min-height clamp", got)
			}
			if got := atomic.Content.Height; got != tc.wantContentHeight {
				t.Errorf("atomic content height = %v, want %v from 50%% of clamped containing content height", got, tc.wantContentHeight)
			}
			outerHeight := atomic.Content.Height + atomic.PaddingTop + atomic.PaddingBottom + atomic.BorderTop + atomic.BorderBottom
			if outerHeight != tc.wantOuterHeight {
				t.Errorf("atomic outer height = %v, want %v", outerHeight, tc.wantOuterHeight)
			}
			if got := atomic.Children[0].Content.Height; got != 180 {
				t.Errorf("natural descendant content height = %v, want 180", got)
			}
		})
	}
}


// Stage 1411: descendant percentage max-height uses the containing block's max-height-clamped used content height.
func TestLayoutInlineFlowRootPercentageMaxHeightUsesContainingBlockMaxHeightClamp(t *testing.T) {
	for _, tc := range []struct {
		name, boxSizing string
		wantContentHeight, wantOuterHeight float64
	}{
		{name: "content-box", boxSizing: "content-box", wantContentHeight: 120, wantOuterHeight: 134},
		{name: "border-box", boxSizing: "border-box", wantContentHeight: 106, wantOuterHeight: 120},
	} {
		t.Run(tc.name, func(t *testing.T) {
			source := fmt.Sprintf(`<html><head><style>
				html, body { margin: 0; }
				.parent { display: flow-root; width: 240px; height: 300px; max-height: 240px; }
				.atomic { display: inline flow-root; width: auto; height: auto;
					max-height: 50%%; box-sizing: %s;
					padding-top: 5px; padding-bottom: 5px;
					border-top: 2px solid; border-bottom: 2px solid; }
				.content { height: 180px; }
			</style></head><body><div class="parent"><div class="atomic"><div class="content"></div></div></div></body></html>`, tc.boxSizing)
			doc, err := parseDocument(strings.NewReader(source))
			if err != nil { t.Fatal(err) }
			boxes, err := doc.Layout(800, 600)
			if err != nil { t.Fatal(err) }
			parent := boxes[0].Children[0].Children[0]
			if len(parent.Children) != 1 || len(parent.Children[0].Children) != 1 {
				t.Fatalf("unexpected parent/atomic child structure: %+v", parent.Children)
			}
			atomic := parent.Children[0]
			if got := parent.Content.Height; got != 240 {
				t.Errorf("containing block used content height = %v, want 240 after max-height clamp", got)
			}
			if got := atomic.Content.Height; got != tc.wantContentHeight {
				t.Errorf("atomic content height = %v, want %v from 50%% of max-height-clamped containing content height", got, tc.wantContentHeight)
			}
			outerHeight := atomic.Content.Height + atomic.PaddingTop + atomic.PaddingBottom + atomic.BorderTop + atomic.BorderBottom
			if outerHeight != tc.wantOuterHeight {
				t.Errorf("atomic outer height = %v, want %v", outerHeight, tc.wantOuterHeight)
			}
			if got := atomic.Children[0].Content.Height; got != 180 {
				t.Errorf("natural descendant content height = %v, want 180", got)
			}
		})
	}
}


// Stage 1412: min-height wins over max-height when both constrain the containing block.
func TestLayoutInlineFlowRootPercentageMaxHeightUsesContainingBlockMinMaxResolution(t *testing.T) {
	for _, tc := range []struct {
		name, boxSizing string
		wantContentHeight, wantOuterHeight float64
	}{
		{name: "content-box", boxSizing: "content-box", wantContentHeight: 130, wantOuterHeight: 144},
		{name: "border-box", boxSizing: "border-box", wantContentHeight: 116, wantOuterHeight: 130},
	} {
		t.Run(tc.name, func(t *testing.T) {
			source := fmt.Sprintf(`<html><head><style>
				html, body { margin: 0; }
				.parent { display: flow-root; width: 240px; height: 300px;
					min-height: 260px; max-height: 240px; }
				.atomic { display: inline flow-root; width: auto; height: auto;
					max-height: 50%%; box-sizing: %s;
					padding-top: 5px; padding-bottom: 5px;
					border-top: 2px solid; border-bottom: 2px solid; }
				.content { height: 180px; }
			</style></head><body><div class="parent"><div class="atomic"><div class="content"></div></div></div></body></html>`, tc.boxSizing)
			doc, err := parseDocument(strings.NewReader(source))
			if err != nil { t.Fatal(err) }
			boxes, err := doc.Layout(800, 600)
			if err != nil { t.Fatal(err) }
			parent := boxes[0].Children[0].Children[0]
			if len(parent.Children) != 1 || len(parent.Children[0].Children) != 1 {
				t.Fatalf("unexpected parent/atomic child structure: %+v", parent.Children)
			}
			atomic := parent.Children[0]
			if got := parent.Content.Height; got != 260 {
				t.Errorf("containing block used content height = %v, want 260 because min-height overrides max-height", got)
			}
			if got := atomic.Content.Height; got != tc.wantContentHeight {
				t.Errorf("atomic content height = %v, want %v from 50%% of min/max-resolved containing content height", got, tc.wantContentHeight)
			}
			outerHeight := atomic.Content.Height + atomic.PaddingTop + atomic.PaddingBottom + atomic.BorderTop + atomic.BorderBottom
			if outerHeight != tc.wantOuterHeight {
				t.Errorf("atomic outer height = %v, want %v", outerHeight, tc.wantOuterHeight)
			}
			if got := atomic.Children[0].Content.Height; got != 180 {
				t.Errorf("natural descendant content height = %v, want 180", got)
			}
		})
	}
}


// Stage 1413: a percentage min-height on an atomic inline flow-root overrides its smaller percentage max-height.
func TestLayoutInlineFlowRootPercentageMinHeightOverridesMaxHeightWithContent(t *testing.T) {
	for _, tc := range []struct {
		name, boxSizing string
		wantContentHeight, wantOuterHeight float64
	}{
		{name: "content-box", boxSizing: "content-box", wantContentHeight: 150, wantOuterHeight: 164},
		{name: "border-box", boxSizing: "border-box", wantContentHeight: 136, wantOuterHeight: 150},
	} {
		t.Run(tc.name, func(t *testing.T) {
			source := fmt.Sprintf(`<html><head><style>
				html, body { margin: 0; }
				.parent { display: flow-root; width: 240px; height: 200px; }
				.atomic { display: inline flow-root; width: auto; height: auto;
					min-height: 75%%; max-height: 50%%; box-sizing: %s;
					padding-top: 5px; padding-bottom: 5px;
					border-top: 2px solid; border-bottom: 2px solid; }
				.content { height: 80px; }
			</style></head><body><div class="parent"><div class="atomic"><div class="content"></div></div></div></body></html>`, tc.boxSizing)
			doc, err := parseDocument(strings.NewReader(source))
			if err != nil { t.Fatal(err) }
			boxes, err := doc.Layout(800, 600)
			if err != nil { t.Fatal(err) }
			parent := boxes[0].Children[0].Children[0]
			if len(parent.Children) != 1 || len(parent.Children[0].Children) != 1 {
				t.Fatalf("unexpected parent/atomic child structure: %+v", parent.Children)
			}
			atomic := parent.Children[0]
			if got := parent.Content.Height; got != 200 {
				t.Errorf("containing block content height = %v, want 200", got)
			}
			if got := atomic.Content.Height; got != tc.wantContentHeight {
				t.Errorf("atomic content height = %v, want %v (min-height:75%% must override max-height:50%%)", got, tc.wantContentHeight)
			}
			outerHeight := atomic.Content.Height + atomic.PaddingTop + atomic.PaddingBottom + atomic.BorderTop + atomic.BorderBottom
			if outerHeight != tc.wantOuterHeight {
				t.Errorf("atomic outer height = %v, want %v", outerHeight, tc.wantOuterHeight)
			}
			if got := atomic.Children[0].Content.Height; got != 80 {
				t.Errorf("natural descendant content height = %v, want 80", got)
			}
		})
	}
}


// Stage 1414: max-height clamps natural content first; min-height then raises it when the limits conflict.
func TestLayoutInlineFlowRootPercentageMinHeightOverridesMaxHeightWithNaturalContentAboveBothLimits(t *testing.T) {
	for _, boxSizing := range []string{"content-box", "border-box"} {
		t.Run(boxSizing, func(t *testing.T) {
			source := fmt.Sprintf(`<html><head><style>
				html, body { margin: 0; }
				.parent { display: flow-root; width: 240px; height: 200px; }
				.atomic { display: inline flow-root; width: auto; height: auto;
					min-height: 75%%; max-height: 50%%; box-sizing: %s;
					padding-top: 5px; padding-bottom: 5px;
					border-top: 2px solid; border-bottom: 2px solid; }
				.content { height: 180px; }
			</style></head><body><div class="parent"><div class="atomic"><div class="content"></div></div></div></body></html>`, boxSizing)
			doc, err := parseDocument(strings.NewReader(source))
			if err != nil { t.Fatal(err) }
			boxes, err := doc.Layout(800, 600)
			if err != nil { t.Fatal(err) }
			parent := boxes[0].Children[0].Children[0]
			if len(parent.Children) != 1 || len(parent.Children[0].Children) != 1 {
				t.Fatalf("unexpected parent/atomic child structure: %+v", parent.Children)
			}
			atomic := parent.Children[0]
			wantContentHeight := 150.0
			if boxSizing == "border-box" { wantContentHeight = 136 }
			if got := atomic.Content.Height; got != wantContentHeight {
				t.Errorf("atomic content height = %v, want %vpx after max-height then min-height clamping", got, wantContentHeight)
			}
			outerHeight := atomic.Content.Height + atomic.PaddingTop + atomic.PaddingBottom + atomic.BorderTop + atomic.BorderBottom
			wantOuterHeight := 164.0
			if boxSizing == "border-box" { wantOuterHeight = 150 }
			if outerHeight != wantOuterHeight {
				t.Errorf("atomic outer height = %v, want %v", outerHeight, wantOuterHeight)
			}
			if got := atomic.Children[0].Content.Height; got != 180 {
				t.Errorf("natural descendant content height = %v, want 180", got)
			}
		})
	}
}


// Stage 1415: min-height must override max-height when natural content lies between both percentage limits.
func TestLayoutInlineFlowRootPercentageMinHeightOverridesMaxHeightBetweenLimits(t *testing.T) {
	for _, tc := range []struct {
		name, boxSizing string
		wantContentHeight, wantOuterHeight float64
	}{
		{name: "content-box", boxSizing: "content-box", wantContentHeight: 150, wantOuterHeight: 164},
		{name: "border-box", boxSizing: "border-box", wantContentHeight: 136, wantOuterHeight: 150},
	} {
		t.Run(tc.name, func(t *testing.T) {
			source := fmt.Sprintf(`<html><head><style>
				html, body { margin: 0; }
				.parent { display: flow-root; width: 240px; height: 200px; }
				.atomic { display: inline flow-root; width: auto; height: auto;
					min-height: 75%%; max-height: 50%%; box-sizing: %s;
					padding-top: 5px; padding-bottom: 5px;
					border-top: 2px solid; border-bottom: 2px solid; }
				.content { height: 120px; }
			</style></head><body><div class="parent"><div class="atomic"><div class="content"></div></div></div></body></html>`, tc.boxSizing)
			doc, err := parseDocument(strings.NewReader(source))
			if err != nil {
				t.Fatal(err)
			}
			boxes, err := doc.Layout(800, 600)
			if err != nil {
				t.Fatal(err)
			}
			parent := boxes[0].Children[0].Children[0]
			if len(parent.Children) != 1 || len(parent.Children[0].Children) != 1 {
				t.Fatalf("unexpected parent/atomic child structure: %+v", parent.Children)
			}
			atomic := parent.Children[0]
			if got := atomic.Content.Height; got != tc.wantContentHeight {
				t.Errorf("atomic content height = %v, want %v because min-height:75%% overrides max-height:50%% when natural content is 120px", got, tc.wantContentHeight)
			}
			outerHeight := atomic.Content.Height + atomic.PaddingTop + atomic.PaddingBottom + atomic.BorderTop + atomic.BorderBottom
			if outerHeight != tc.wantOuterHeight {
				t.Errorf("atomic outer height = %v, want %v", outerHeight, tc.wantOuterHeight)
			}
			if got := atomic.Children[0].Content.Height; got != 120 {
				t.Errorf("natural descendant content height = %v, want 120", got)
			}
		})
	}
}


// Stage 1416: percentage min-height must override a smaller percentage
// max-height even when natural content exceeds both constraints.
func TestLayoutInlineFlowRootPercentageMinHeightOverridesMaxHeightAboveBothLimits(t *testing.T) {
	for _, tc := range []struct {
		name, boxSizing string
		wantContentHeight, wantOuterHeight float64
	}{
		{name: "content-box", boxSizing: "content-box", wantContentHeight: 150, wantOuterHeight: 164},
		{name: "border-box", boxSizing: "border-box", wantContentHeight: 136, wantOuterHeight: 150},
	} {
		t.Run(tc.name, func(t *testing.T) {
			source := fmt.Sprintf(`<html><head><style>
				html, body { margin: 0; }
				.parent { display: flow-root; width: 240px; height: 200px; }
				.atomic { display: inline flow-root; width: auto; height: auto;
					min-height: 75%%; max-height: 50%%; box-sizing: %s;
					padding-top: 5px; padding-bottom: 5px;
					border-top: 2px solid; border-bottom: 2px solid; }
				.content { height: 180px; }
			</style></head><body><div class="parent"><div class="atomic"><div class="content"></div></div></div></body></html>`, tc.boxSizing)
			doc, err := parseDocument(strings.NewReader(source))
			if err != nil {
				t.Fatal(err)
			}
			boxes, err := doc.Layout(800, 600)
			if err != nil {
				t.Fatal(err)
			}
			parent := boxes[0].Children[0].Children[0]
			if len(parent.Children) != 1 || len(parent.Children[0].Children) != 1 {
				t.Fatalf("unexpected parent/atomic child structure: %+v", parent.Children)
			}
			atomic := parent.Children[0]
			if got := atomic.Content.Height; got != tc.wantContentHeight {
				t.Errorf("atomic content height = %v, want %v because min-height:75%% overrides max-height:50%% even when natural content is 180px", got, tc.wantContentHeight)
			}
			outerHeight := atomic.Content.Height + atomic.PaddingTop + atomic.PaddingBottom + atomic.BorderTop + atomic.BorderBottom
			if outerHeight != tc.wantOuterHeight {
				t.Errorf("atomic outer height = %v, want %v", outerHeight, tc.wantOuterHeight)
			}
			if got := atomic.Children[0].Content.Height; got != 180 {
				t.Errorf("natural descendant content height = %v, want 180", got)
			}
		})
	}
}


// Stage 1479: first/last in-flow child discovery skips hidden siblings after
// display:contents flattening. These helpers drive parent-edge margin collapse.
func TestLayoutFirstAndLastInFlowBlockChildIgnoreDisplayNoneSiblings(t *testing.T) {
	source := `<html><head><style>
		html, body { margin: 0; }
		.contents-one, .contents-two { display: contents; }
		.hidden { display: none; margin-top: 500px; margin-bottom: -600px; }
		.visible-first, .visible-last { height: 10px; }
		.inline { display: inline; }
	</style></head><body>
		<div class="outer">
			<div class="hidden"></div>
			<div class="contents-one"><div class="contents-two"><div class="visible-first"></div></div></div>
			<div class="visible-last"></div>
			<div class="hidden"></div>
	</div>
	</body></html>`
	doc, err := parseDocument(strings.NewReader(source))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := doc.Layout(800, 600); err != nil {
		t.Fatal(err)
	}
	rules := collectCSSRules(doc)
	outer := doc.QuerySelector(".outer").node
	first := firstInFlowBlockChild(outer, rules)
	if first == nil || first != doc.QuerySelector(".visible-first").node {
		t.Fatalf("first in-flow child = %v, want visible-first after hidden/contents siblings", first)
	}
	last := lastInFlowBlockChild(outer, rules)
	if last == nil || last != doc.QuerySelector(".visible-last").node {
		t.Fatalf("last in-flow child = %v, want visible-last before hidden sibling", last)
	}
}


// Stage 1480: inline content at an edge prevents block-child margin adjacency,
// while whitespace and inline content before a later block do not hide that
// later block from last-child discovery.
func TestLayoutInFlowBlockChildDiscoveryRespectsInlineEdges(t *testing.T) {
	tests := []struct {
		name string
		children string
		wantFirst string
		wantLast string
	}{
		{name: "leading inline blocks first-child adjacency", children: `<span class="inline">lead</span><div class="block first"></div>`, wantLast: "first"},
		{name: "trailing inline blocks last-child adjacency", children: `<div class="block first"></div><span class="inline">tail</span>`, wantFirst: "first"},
		{name: "whitespace does not block either edge", children: "\n  <div class=\"block first\"></div> \n", wantFirst: "first", wantLast: "first"},
		{name: "inline before later block does not hide last block", children: `<div class="block first"></div><span class="inline">middle</span><div class="block last"></div>`, wantFirst: "first", wantLast: "last"},
		{name: "inline at both edges blocks both edges", children: `<span class="inline">lead</span><div class="block first"></div><span class="inline">tail</span>`},
		{name: "leading inline promoted through nested contents", children: `<div class="contents"><div class="contents"><span class="inline">lead</span></div></div><div class="block first"></div>`, wantLast: "first"},
		{name: "trailing inline promoted through contents", children: `<div class="block first"></div><div class="contents"><span class="inline">tail</span></div>`, wantFirst: "first"},
		{name: "middle inline promoted through contents preserves later last block", children: `<div class="block first"></div><div class="contents"><span class="inline">middle</span></div><div class="block last"></div>`, wantFirst: "first", wantLast: "last"},
		{name: "leading text promoted through contents blocks first edge", children: `<div class="contents">lead</div><div class="block first"></div>`, wantLast: "first"},
		{name: "trailing text promoted through contents blocks last edge", children: `<div class="block first"></div><div class="contents">tail</div>`, wantFirst: "first"},
		{name: "middle text promoted through contents preserves later last block", children: `<div class="block first"></div><div class="contents">middle</div><div class="block last"></div>`, wantFirst: "first", wantLast: "last"},
		{name: "leading whitespace promoted through contents does not block first edge", children: `<div class="contents"> 
  </div><div class="block first"></div>`, wantFirst: "first", wantLast: "first"},
		{name: "trailing whitespace promoted through nested contents does not block last edge", children: `<div class="block first"></div><div class="contents"><div class="contents"> 
  </div></div>`, wantFirst: "first", wantLast: "first"},
		{name: "leading NBSP promoted through contents blocks first edge", children: `<div class="contents">&nbsp;</div><div class="block first"></div>`, wantLast: "first"},
		{name: "trailing NBSP promoted through nested contents blocks last edge", children: `<div class="block first"></div><div class="contents"><div class="contents">&nbsp;</div></div>`, wantFirst: "first"},
		{name: "hidden inline before first block does not block first edge", children: `<span class="hidden-inline">ignored</span><div class="block first"></div>`, wantFirst: "first", wantLast: "first"},
		{name: "hidden inline after last block does not block last edge", children: `<div class="block first"></div><span class="hidden-inline">ignored</span>`, wantFirst: "first", wantLast: "first"},
		{name: "hidden inline inside nested contents does not create an edge boundary", children: `<div class="contents"><div class="contents"><span class="hidden-inline">ignored</span></div></div><div class="block first"></div>`, wantFirst: "first", wantLast: "first"},
		{name: "hidden inline inside nested contents after last block does not create an edge boundary", children: `<div class="block first"></div><div class="contents"><div class="contents"><span class="hidden-inline">ignored</span></div></div>`, wantFirst: "first", wantLast: "first"},
		{name: "hidden block subtree inside contents before first block is ignored", children: `<div class="contents"><div class="hidden-subtree"><div class="block">ignored</div></div></div><div class="block first"></div>`, wantFirst: "first", wantLast: "first"},
		{name: "hidden block subtree inside contents after last block is ignored", children: `<div class="block first"></div><div class="contents"><div class="hidden-subtree"><div class="block">ignored</div></div></div>`, wantFirst: "first", wantLast: "first"},
		{name: "empty contents wrappers do not hide either edge block", children: `<div class="contents"></div><div class="block first"></div><div class="contents"></div><div class="block last"></div><div class="contents"></div>`, wantFirst: "first", wantLast: "last"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			source := `<html><head><style>
				html, body { margin: 0; }
				.inline { display: inline; }
				.hidden-inline { display: none; margin-top: 500px; margin-bottom: 600px; }
				.hidden-subtree { display: none; margin-top: 700px; margin-bottom: 800px; }
				.contents { display: contents; }
				.block { height: 10px; }
			</style></head><body><div class="outer">` + tc.children + `</div></body></html>`
			doc, err := parseDocument(strings.NewReader(source))
			if err != nil { t.Fatal(err) }
			if _, err := doc.Layout(800, 600); err != nil { t.Fatal(err) }
			rules := collectCSSRules(doc)
			outer := doc.QuerySelector(".outer").node
			first := firstInFlowBlockChild(outer, rules)
			if tc.wantFirst == "" {
				if first != nil { t.Fatalf("first in-flow block child = %v, want nil due to leading inline content", first) }
			} else if first == nil || first != doc.QuerySelector("."+tc.wantFirst).node {
				t.Fatalf("first in-flow block child = %v, want .%s", first, tc.wantFirst)
			}
			last := lastInFlowBlockChild(outer, rules)
			if tc.wantLast == "" {
				if last != nil { t.Fatalf("last in-flow block child = %v, want nil due to trailing inline content", last) }
			} else if last == nil || last != doc.QuerySelector("."+tc.wantLast).node {
				t.Fatalf("last in-flow block child = %v, want .%s", last, tc.wantLast)
			}
		})
	}
}


// Stage 1481: display:none siblings do not hide a flattened BFC boundary
// from the first/last edge margin-strut collectors.
// Stage 1531: leading and trailing inline content promoted through nested
// display:contents wrappers independently block the corresponding parent edge.
// Stage 1532: inline boundaries and a nested BFC remain independent
// barriers for the two external empty-block margin edges.
func TestLayoutEmptyMarginStrutsRespectInlineAndBFCBoundariesTogether(t *testing.T) {
	source := `<html><head><style>
		html, body { margin: 0; }
		.outer { margin-top: 11px; margin-bottom: 13px; }
		.contents { display: contents; }
		.isolated { display: flow-root; margin-top: 90px; margin-bottom: 80px; }
		.inner { height: 0; margin-top: 700px; margin-bottom: 800px; }
		.inline { display: inline; }
	</style></head><body>
		<div class="outer">
			<div class="contents"><div class="contents">leading inline text</div></div>
			<div class="contents"><div class="contents"><div class="isolated"><div class="inner"></div></div></div></div>
			<div class="contents"><div class="contents"><span class="inline">trailing inline</span></div></div>
		</div>
	</body></html>`
	doc, err := parseDocument(strings.NewReader(source))
	if err != nil {
		t.Fatal(err)
	}
	boxes, err := doc.Layout(800, 600)
	if err != nil {
		t.Fatal(err)
	}
	body := boxes[0].Children[0]
	if len(body.Children) != 1 {
		t.Fatalf("body children = %d, want one outer box", len(body.Children))
	}
	outer := body.Children[0]
	node := doc.QuerySelector(".outer").node
	rules := collectCSSRules(doc)
	top := emptyBlockTopMarginStrut(node, outer, rules)
	if top.positive != 11 || top.negative != 0 {
		t.Errorf("top-edge extrema with leading inline before nested BFC = (+%v,%v), want (+11,0)", top.positive, top.negative)
	}
	bottom := emptyBlockBottomMarginStrut(node, outer, rules)
	if bottom.positive != 13 || bottom.negative != 0 {
		t.Errorf("bottom-edge extrema with trailing inline after nested BFC = (+%v,%v), want (+13,0)", bottom.positive, bottom.negative)
	}
}

func TestLayoutEmptyMarginStrutsStopAtBothPromotedInlineEdges(t *testing.T) {
	source := `<html><head><style>
		html, body { margin: 0; }
		.outer { margin-top: 11px; margin-bottom: 13px; }
		.contents { display: contents; }
		.hidden { display: none; margin-top: 700px; margin-bottom: 800px; }
		.first, .last { height: 0; }
		.first { margin-top: 90px; }
		.last { margin-bottom: 80px; }
		.inline { display: inline; }
	</style></head><body>
		<div class="outer">
			<div class="contents"><div class="contents">leading inline text</div></div>
			<div class="contents"><div class="first"></div></div>
			<div class="hidden"></div>
			<div class="contents"><div class="contents"><div class="last"></div></div></div>
			<div class="contents"><div class="contents"><span class="inline">trailing inline</span></div></div>
		</div>
	</body></html>`
	doc, err := parseDocument(strings.NewReader(source))
	if err != nil {
		t.Fatal(err)
	}
	boxes, err := doc.Layout(800, 600)
	if err != nil {
		t.Fatal(err)
	}
	body := boxes[0].Children[0]
	if len(body.Children) != 1 {
		t.Fatalf("body children = %d, want one outer box", len(body.Children))
	}
	outer := body.Children[0]
	node := doc.QuerySelector(".outer").node
	rules := collectCSSRules(doc)
	top := emptyBlockTopMarginStrut(node, outer, rules)
	if top.positive != 11 || top.negative != 0 {
		t.Errorf("top-edge extrema with promoted leading inline content = (+%v,%v), want (+11,0)", top.positive, top.negative)
	}
	bottom := emptyBlockBottomMarginStrut(node, outer, rules)
	if bottom.positive != 13 || bottom.negative != 0 {
		t.Errorf("bottom-edge extrema with promoted trailing inline content = (+%v,%v), want (+13,0)", bottom.positive, bottom.negative)
	}
}

func TestLayoutEmptyMarginStrutsKeepBFCBoundariesBesideDisplayNoneSiblings(t *testing.T) {
	tests := []struct {
		name string
		markup string
		selector string
		wantTop bool
	}{
		{
			name: "hidden leading sibling does not let top strut cross BFC",
			markup: `<div class="outer top-case">
				<div class="hidden"></div>
				<div class="contents"><div class="contents"><div class="isolated top-bfc"></div></div></div>
				<div class="later"></div>
			</div>`,
			selector: ".top-case",
			wantTop: true,
		},
		{
			name: "hidden trailing sibling does not let bottom strut cross BFC",
			markup: `<div class="outer bottom-case">
				<div class="earlier"></div>
				<div class="contents"><div class="contents"><div class="isolated bottom-bfc"></div></div></div>
				<div class="hidden"></div>
			</div>`,
			selector: ".bottom-case",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			source := `<html><head><style>
				html, body { margin: 0; }
				.outer { margin-top: 12px; margin-bottom: 12px; }
				.contents { display: contents; }
				.hidden { display: none; margin-top: 500px; margin-bottom: 600px; }
				.isolated { display: flow-root; margin-top: 90px; margin-bottom: 90px; }
				.later, .earlier { height: 0; margin-top: 70px; margin-bottom: 70px; }
			</style></head><body>` + tc.markup + `</body></html>`
			doc, err := parseDocument(strings.NewReader(source))
			if err != nil { t.Fatal(err) }
			boxes, err := doc.Layout(800, 600)
			if err != nil { t.Fatal(err) }
			if len(boxes) == 0 { t.Fatal("layout returned no root box") }
			rules := collectCSSRules(doc)
			node := doc.QuerySelector(tc.selector).node
			var box *LayoutBox
			for _, candidate := range boxes[0].Children[0].Children {
				if candidate.TagName == "div" {
					// The test document has one outer layout box per case; match
					// the class-bearing source node rather than relying on order.
					box = candidate
					break
				}
			}
			if box == nil { t.Fatal("outer layout box not found") }
			if tc.wantTop {
				got := emptyBlockTopMarginStrut(node, box, rules)
				if got.positive != 12 || got.negative != 0 {
					t.Fatalf("top-edge extrema = (+%v,%v), want (+12,0); hidden siblings must not bypass first flattened BFC", got.positive, got.negative)
				}
			} else {
				got := emptyBlockBottomMarginStrut(node, box, rules)
				if got.positive != 12 || got.negative != 0 {
					t.Fatalf("bottom-edge extrema = (+%v,%v), want (+12,0); hidden siblings must not bypass last flattened BFC", got.positive, got.negative)
				}
			}
		})
	}
}


// Stage 1486: layout inline-boundary detection follows CSS whitespace, not
// Go's broader Unicode whitespace classification. NBSP is visible inline text.
func TestLayoutWhitespaceClassificationUsesCSSCharacters(t *testing.T) {
	tests := []struct {
		name string
		value string
		wantWhitespace bool
	}{
		{name: "empty", value: "", wantWhitespace: true},
		{name: "css spaces", value: " " + string([]byte{'\t', '\n', '\f', '\r'}), wantWhitespace: true},
		{name: "non-breaking space", value: "\u00a0"},
		{name: "em space", value: "\u2003"},
		{name: "mixed css whitespace and nbsp", value: " " + string([]byte{'\n'}) + "\u00a0" + string([]byte{'\t'}), wantWhitespace: false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := isLayoutWhitespaceText(tc.value); got != tc.wantWhitespace {
				t.Errorf("isLayoutWhitespaceText(%q) = %v, want %v", tc.value, got, tc.wantWhitespace)
			}
		})
	}
}


// Stage 1488: CSS value parsing must trim only CSS whitespace. NBSP is part
// of the authored token and must not turn an otherwise invalid dimension into
// a valid length or percentage.
func TestLayoutCSSValueTrimmingUsesCSSWhitespace(t *testing.T) {
	tests := []struct {
		name string
		value string
		check func(string) bool
		want bool
	}{
		{name: "length accepts CSS whitespace", value: " \t10px\n", check: func(v string) bool { _, ok := layoutLengthValue(v); return ok }, want: true},
		{name: "length rejects leading NBSP", value: "\u00a010px", check: func(v string) bool { _, ok := layoutLengthValue(v); return ok }},
		{name: "length rejects trailing NBSP", value: "10px\u00a0", check: func(v string) bool { _, ok := layoutLengthValue(v); return ok }},
		{name: "percentage accepts CSS whitespace", value: " \f50%\r", check: func(v string) bool { _, ok := layoutPercentValue(v); return ok }, want: true},
		{name: "percentage rejects NBSP", value: "\u00a050%", check: func(v string) bool { _, ok := layoutPercentValue(v); return ok }},
		{name: "signed length rejects NBSP", value: "\u00a0-2px", check: func(v string) bool { _, ok := layoutSignedLengthValue(v); return ok }},
		{name: "signed percentage rejects NBSP", value: "5%\u00a0", check: func(v string) bool { _, ok := layoutSignedPercentValue(v); return ok }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.check(tt.value); got != tt.want {
				t.Errorf("check(%q) = %v, want %v", tt.value, got, tt.want)
			}
		})
	}
}


func TestLayoutLengthParsingPreservesDimensionTokenBoundaries(t *testing.T) {
	tests := []struct {
		name string
		value string
		parse func(string) (float64, bool)
		want float64
		wantOK bool
	}{
		{name: "ordinary length", value: "10px", parse: layoutLengthValue, want: 10, wantOK: true},
		{name: "CSS surrounding whitespace", value: " \t10px\n", parse: layoutLengthValue, want: 10, wantOK: true},
		{name: "whitespace between number and unit is invalid", value: "10 px", parse: layoutLengthValue},
		{name: "escaped unit identifier", value: "10p\\78", parse: layoutLengthValue, want: 10, wantOK: true},
		{name: "escaped unit with trailing terminator whitespace", value: "10p\\78 ", parse: layoutLengthValue, want: 10, wantOK: true},
		{name: "escaped unit followed by a second unit is invalid", value: "10p\\78 px", parse: layoutLengthValue},
		{name: "signed ordinary length", value: "-2px", parse: layoutSignedLengthValue, want: -2, wantOK: true},
		{name: "signed escaped unit identifier", value: "-2p\\78", parse: layoutSignedLengthValue, want: -2, wantOK: true},
		{name: "signed whitespace between number and unit is invalid", value: "-2 px", parse: layoutSignedLengthValue},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := tt.parse(tt.value)
			if ok != tt.wantOK || (ok && got != tt.want) {
				t.Errorf("parse(%q) = (%v, %v), want (%v, %v)", tt.value, got, ok, tt.want, tt.wantOK)
			}
		})
	}
}


func TestLayoutCSSNumericTokensUseStrictNumberGrammar(t *testing.T) {
	tests := []struct {
		name string
		value string
		parse func(string) (float64, bool)
		want float64
		wantOK bool
	}{
		{name: "integer length", value: "1px", parse: layoutLengthValue, want: 1, wantOK: true},
		{name: "fraction length", value: ".5px", parse: layoutLengthValue, want: .5, wantOK: true},
		{name: "decimal length", value: "1.25px", parse: layoutLengthValue, want: 1.25, wantOK: true},
		{name: "exponent length", value: "1e2px", parse: layoutLengthValue, want: 100, wantOK: true},
		{name: "signed exponent length", value: "-1.5E+1px", parse: layoutSignedLengthValue, want: -15, wantOK: true},
		{name: "trailing decimal point is invalid", value: "1.px", parse: layoutLengthValue},
		{name: "exponent without digits is invalid", value: "1e+px", parse: layoutLengthValue},
		{name: "sign without digits is invalid", value: "+px", parse: layoutLengthValue},
		{name: "fraction percentage", value: ".5%", parse: layoutPercentValue, want: .5, wantOK: true},
		{name: "exponent percentage", value: "2e2%", parse: layoutPercentValue, want: 200, wantOK: true},
		{name: "trailing decimal percentage is invalid", value: "1.%", parse: layoutPercentValue},
		{name: "signed negative percentage", value: "-2.5%", parse: layoutSignedPercentValue, want: -2.5, wantOK: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := tt.parse(tt.value)
			if ok != tt.wantOK || (ok && got != tt.want) {
				t.Errorf("parse(%q) = (%v, %v), want (%v, %v)", tt.value, got, ok, tt.want, tt.wantOK)
			}
		})
	}
}


func TestLayoutInvalidDimensionTokensDoNotCreateSizingOrMarginBarriers(t *testing.T) {
	invalid := []string{"1.px", "1e+px", "1 px", "1.%", "1 %", "NaNpx", "1px\u00a0"}
	for _, value := range invalid {
		t.Run(value, func(t *testing.T) {
			if _, ok := layoutLengthValue(value); ok {
				t.Errorf("layoutLengthValue(%q) accepted invalid token", value)
			}
			if _, ok := layoutPercentValue(value); ok {
				t.Errorf("layoutPercentValue(%q) accepted invalid token", value)
			}
			if _, ok := layoutSignedLengthValue(value); ok {
				t.Errorf("layoutSignedLengthValue(%q) accepted invalid token", value)
			}
			if _, ok := layoutSignedPercentValue(value); ok {
				t.Errorf("layoutSignedPercentValue(%q) accepted invalid token", value)
			}
			if !layoutHeightAllowsMarginCollapse(value, true) {
				t.Errorf("invalid height %q created a margin-collapse barrier", value)
			}
			if !layoutMinHeightAllowsMarginCollapse(value, true) {
				t.Errorf("invalid min-height %q created a margin-collapse barrier", value)
			}
			if !layoutMaxHeightAllowsEmptyBlockCollapse(value, true, 100) {
				t.Errorf("invalid max-height %q created a margin-collapse barrier", value)
			}
			if got := layoutMarginLength(value, 100); got != 0 {
				t.Errorf("invalid margin dimension %q resolved to %v, want 0", value, got)
			}
		})
	}
}

func TestLayoutValidDimensionTokensRetainSizingAndMarginBarriers(t *testing.T) {
	if !layoutHeightAllowsMarginCollapse("auto", true) {
		t.Fatal("auto height should allow margin collapse")
	}
	if layoutHeightAllowsMarginCollapse("10px", true) {
		t.Fatal("valid fixed height should block margin collapse")
	}
	if layoutMinHeightAllowsMarginCollapse("10px", true) {
		t.Fatal("valid positive min-height should block margin collapse")
	}
	if layoutMaxHeightAllowsEmptyBlockCollapse("10px", true, 100) {
		t.Fatal("valid positive max-height should block empty-through collapse")
	}
	if got := layoutMarginLength("-2.5px", 100); got != -2.5 {
		t.Fatalf("valid negative margin = %v, want -2.5", got)
	}
	if got := layoutMarginLength("-2.5%", 100); got != -2.5 {
		t.Fatalf("valid negative percentage margin = %v, want -2.5", got)
	}
}


func TestLayoutBorderBoxIgnoresMalformedMinMaxDimensions(t *testing.T) {
	source := `<html><head><style>
		html, body { margin: 0; }
		.box {
			box-sizing: border-box; overflow: hidden;
			width: 100px; min-width: 1.px; max-width: 1e+px;
			height: 80px; min-height: 1.% ; max-height: 1e+%;
			padding: 5px; border: 5px solid;
		}
	</style></head><body><div class="box"></div></body></html>`
	doc, err := parseDocument(strings.NewReader(source))
	if err != nil {
		t.Fatal(err)
	}
	boxes, err := doc.Layout(800, 600)
	if err != nil {
		t.Fatal(err)
	}
	if len(boxes) != 1 || len(boxes[0].Children) != 1 || len(boxes[0].Children[0].Children) != 1 {
		t.Fatalf("unexpected layout structure: %+v", boxes)
	}
	box := boxes[0].Children[0].Children[0]
	if box.Content.Width != 80 {
		t.Errorf("content width = %v, want 80; malformed min/max-width must be ignored", box.Content.Width)
	}
	if box.Content.Height != 60 {
		t.Errorf("content height = %v, want 60; malformed min/max-height must be ignored", box.Content.Height)
	}
	if outer := box.Content.Width + box.PaddingLeft + box.PaddingRight + box.BorderLeft + box.BorderRight; outer != 100 {
		t.Errorf("border-box outer width = %v, want 100", outer)
	}
	if outer := box.Content.Height + box.PaddingTop + box.PaddingBottom + box.BorderTop + box.BorderBottom; outer != 80 {
		t.Errorf("border-box outer height = %v, want 80", outer)
	}
}

func TestLayoutCSSKeywordParsingUsesCSSWhitespace(t *testing.T) {
	tests := []struct {
		name string
		value string
		wantInline bool
		wantBFC bool
		wantAtomic bool
		wantContainmentBFC bool
	}{
		{
			name: "CSS whitespace separates display keywords",
			value: "inline flow-root",
			wantInline: true,
			wantBFC: true,
			wantAtomic: true,
		},
		{
			name: "NBSP does not separate display keywords",
			value: "inline\u00a0flow-root",
		},
		{
			name: "NBSP is not trimmed before display keyword",
			value: "\u00a0inline",
		},
		{
			name: "NBSP does not separate containment keywords",
			value: "layout\u00a0paint",
		},
		{
			name: "CSS whitespace separates containment keywords",
			value: "layout paint",
			wantContainmentBFC: true,
		},
		{
			name: "NBSP is not trimmed before containment keyword",
			value: "\u00a0strict",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := isInlineLevelDisplay(tt.value); got != tt.wantInline {
				t.Errorf("isInlineLevelDisplay(%q) = %v, want %v", tt.value, got, tt.wantInline)
			}
			if got := displayEstablishesBlockFormattingContext(tt.value); got != tt.wantBFC {
				t.Errorf("displayEstablishesBlockFormattingContext(%q) = %v, want %v", tt.value, got, tt.wantBFC)
			}
			if got := isAtomicInlineBlockDisplay(tt.value); got != tt.wantAtomic {
				t.Errorf("isAtomicInlineBlockDisplay(%q) = %v, want %v", tt.value, got, tt.wantAtomic)
			}
			if got := containmentEstablishesBlockFormattingContext(tt.value); got != tt.wantContainmentBFC {
				t.Errorf("containmentEstablishesBlockFormattingContext(%q) = %v, want %v", tt.value, got, tt.wantContainmentBFC)
			}
		})
	}
}


// Stage 1502: fixed border-box min-height must override a smaller max-height.
func TestLayoutBorderBoxMinHeightOverridesMaxHeight(t *testing.T) {
	source := `<html><head><style>
		html, body { margin: 0; }
		.parent { height: 200px; }
		.box {
			box-sizing: border-box;
			height: 100px; min-height: 120px; max-height: 80px;
			padding-top: 5px; padding-bottom: 5px;
			border-top: 2px solid; border-bottom: 2px solid;
		}
	</style></head><body><div class="parent"><div class="box"></div></div></body></html>`
	doc, err := parseDocument(strings.NewReader(source))
	if err != nil {
		t.Fatal(err)
	}
	boxes, err := doc.Layout(800, 600)
	if err != nil {
		t.Fatal(err)
	}
	if len(boxes) != 1 || len(boxes[0].Children) != 1 ||
		len(boxes[0].Children[0].Children) != 1 ||
		len(boxes[0].Children[0].Children[0].Children) != 1 {
		t.Fatalf("unexpected layout structure: %+v", boxes)
	}
	box := boxes[0].Children[0].Children[0].Children[0]
	// min-height wins over max-height. The 120px border-box minimum includes
	// 10px of padding and 4px of border, leaving 106px of content height.
	if box.Content.Height != 106 {
		t.Errorf("border-box content height = %v, want 106", box.Content.Height)
	}
	outerHeight := box.Content.Height + box.PaddingTop + box.PaddingBottom + box.BorderTop + box.BorderBottom
	if outerHeight != 120 {
		t.Errorf("border-box outer height = %v, want 120", outerHeight)
	}
}

// Stage 1503: descendants resolve percentage height against the used border-box height.
func TestLayoutBorderBoxMinHeightOverrideSetsDescendantPercentageHeight(t *testing.T) {
	source := `<html><head><style>
		html, body { margin: 0; }
		.parent { height: 200px; }
		.box {
			box-sizing: border-box;
			height: 100px; min-height: 120px; max-height: 80px;
			padding-top: 5px; padding-bottom: 5px;
			border-top: 2px solid; border-bottom: 2px solid;
		}
		.child { height: 50%; overflow: hidden; }
	</style></head><body><div class="parent"><div class="box"><div class="child"></div></div></div></body></html>`
	doc, err := parseDocument(strings.NewReader(source))
	if err != nil {
		t.Fatal(err)
	}
	boxes, err := doc.Layout(800, 600)
	if err != nil {
		t.Fatal(err)
	}
	if len(boxes) != 1 || len(boxes[0].Children) != 1 ||
		len(boxes[0].Children[0].Children) != 1 ||
		len(boxes[0].Children[0].Children[0].Children) != 1 ||
		len(boxes[0].Children[0].Children[0].Children[0].Children) != 1 {
		t.Fatalf("unexpected layout structure: %+v", boxes)
	}
	box := boxes[0].Children[0].Children[0].Children[0]
	child := box.Children[0]
	// The parent's used border-box minimum is 120px, leaving 106px of
	// content height after its 14px vertical padding and border. The
	// descendant's 50% height must resolve against that used content height.
	if box.Content.Height != 106 {
		t.Errorf("parent content height = %v, want 106", box.Content.Height)
	}
	if child.Content.Height != 53 {
		t.Errorf("descendant percentage content height = %v, want 53", child.Content.Height)
	}
}

// Stage 1504: conflicting border-box constraints below the vertical edges never produce negative content height.
func TestLayoutBorderBoxConflictingMinMaxBelowVerticalEdges(t *testing.T) {
	source := `<html><head><style>
		html, body { margin: 0; }
		.box {
			box-sizing: border-box;
			height: 30px; min-height: 8px; max-height: 4px;
			padding-top: 6px; padding-bottom: 4px;
			border-top: 2px solid; border-bottom: 3px solid;
		}
	</style></head><body><div class="box"></div></body></html>`
	doc, err := parseDocument(strings.NewReader(source))
	if err != nil {
		t.Fatal(err)
	}
	boxes, err := doc.Layout(800, 600)
	if err != nil {
		t.Fatal(err)
	}
	if len(boxes) != 1 || len(boxes[0].Children) != 1 ||
		len(boxes[0].Children[0].Children) != 1 {
		t.Fatalf("unexpected layout structure: %+v", boxes)
	}
	box := boxes[0].Children[0].Children[0]
	verticalEdges := box.PaddingTop + box.PaddingBottom + box.BorderTop + box.BorderBottom
	if verticalEdges != 15 {
		t.Fatalf("vertical edges = %v, want 15", verticalEdges)
	}
	// Both border-box constraints are smaller than the 15px vertical edges.
	// min-height still wins over max-height, but the content-box result must
	// be floored at zero rather than becoming negative.
	if box.Content.Height != 0 {
		t.Errorf("content height = %v, want 0", box.Content.Height)
	}
	outerHeight := box.Content.Height + verticalEdges
	if outerHeight != 15 {
		t.Errorf("used outer height = %v, want 15 (the vertical edges alone)", outerHeight)
	}
}

// Stage 1505: a positive border-box min-height blocks empty-through margin collapse even when its content-box floor is zero.
func TestLayoutBorderBoxMinHeightBelowVerticalEdgesBlocksEmptyThroughMarginCollapse(t *testing.T) {
	source := `<html><head><style>
		html, body { margin: 0; }
		.before { height: 10px; margin-bottom: 10px; }
		.empty {
			box-sizing: border-box;
			min-height: 8px; max-height: 4px;
			padding-top: 6px; padding-bottom: 4px;
			border-top: 2px solid; border-bottom: 3px solid;
			margin-top: 20px; margin-bottom: 30px;
		}
		.after { height: 10px; margin-top: 40px; }
	</style></head><body><div class="parent">
		<div class="before"></div><div class="empty"></div><div class="after"></div>
	</div></body></html>`
	doc, err := parseDocument(strings.NewReader(source))
	if err != nil {
		t.Fatal(err)
	}
	boxes, err := doc.Layout(800, 600)
	if err != nil {
		t.Fatal(err)
	}
	parent := boxes[0].Children[0].Children[0]
	if len(parent.Children) != 3 {
		t.Fatalf("parent children = %d, want 3", len(parent.Children))
	}
	before, empty, after := parent.Children[0], parent.Children[1], parent.Children[2]
	verticalEdges := empty.PaddingTop + empty.PaddingBottom + empty.BorderTop + empty.BorderBottom
	if verticalEdges != 15 {
		t.Fatalf("vertical edges = %v, want 15", verticalEdges)
	}
	if empty.Content.Height != 0 {
		t.Errorf("empty content height = %v, want 0 after nonnegative floor", empty.Content.Height)
	}
	if got := after.Content.Y - (before.Content.Y + before.Content.Height); got != 75 {
		t.Errorf("gap across border-box min-height block = %v, want 75 (20px leading margin + 15px vertical edges + 40px trailing margin)", got)
	}
	if parent.Content.Height != 95 {
		t.Errorf("parent content height = %v, want 95", parent.Content.Height)
	}
}

// Stage 1506: conflicting border-box min/max constraints below the vertical edges do not make an auto-height BFC definite for descendants.
func TestLayoutNestedBFCBorderBoxMinMaxBelowVerticalEdgesDoesNotResolveDescendantPercentageHeight(t *testing.T) {
	source := `<!doctype html><html><head><style>
		html, body { margin: 0; }
		.outer { display: flow-root; height: 400px; }
		.middle {
			display: flow-root;
			box-sizing: border-box;
			min-height: 8px; max-height: 4px;
			padding: 6px 0 4px;
			border-top: 2px solid; border-bottom: 3px solid;
		}
		.target { display: flow-root; height: 50%; }
		.content { height: 40px; }
	</style></head><body><div class="outer"><div class="middle"><div class="target"><div class="content"></div></div></div></div></body></html>`
	doc, err := parseDocument(strings.NewReader(source))
	if err != nil {
		t.Fatal(err)
	}
	boxes, err := doc.Layout(800, 600)
	if err != nil {
		t.Fatal(err)
	}
	if len(boxes) != 1 || len(boxes[0].Children) != 1 ||
		len(boxes[0].Children[0].Children) != 1 ||
		len(boxes[0].Children[0].Children[0].Children) != 1 ||
		len(boxes[0].Children[0].Children[0].Children[0].Children) != 1 ||
		len(boxes[0].Children[0].Children[0].Children[0].Children[0].Children) != 1 {
		t.Fatalf("unexpected nested border-box BFC layout: %+v", boxes)
	}
	outer := boxes[0].Children[0].Children[0]
	middle := outer.Children[0]
	target := middle.Children[0]
	content := target.Children[0]
	verticalEdges := middle.PaddingTop + middle.PaddingBottom + middle.BorderTop + middle.BorderBottom
	if outer.Content.Height != 400 || verticalEdges != 15 {
		t.Errorf("outer height/vertical edges = %v/%v, want 400/15", outer.Content.Height, verticalEdges)
	}
	if middle.Content.Height != 0 {
		t.Errorf("middle used content height = %v, want 0 after border-box min-over-max constraints floor below edges", middle.Content.Height)
	}
	// middle's specified height is still auto: its min/max constraints affect
	// its used size but must not make target's 50% height definite.
	if target.Content.Height != 40 || content.Content.Height != 40 {
		t.Errorf("descendant percentage height incorrectly resolved: target/content = %v/%v, want natural 40/40", target.Content.Height, content.Content.Height)
	}
}

// Stage 1507: a border-box max-height clamp on an auto-height BFC does not make descendant percentage heights definite.
func TestLayoutNestedBFCAutoHeightBorderBoxMaxHeightDoesNotResolveDescendantPercentageHeight(t *testing.T) {
	source := `<!doctype html><html><head><style>
		html, body { margin: 0; }
		.outer { display: flow-root; height: 400px; }
		.middle {
			display: flow-root;
			box-sizing: border-box;
			max-height: 100px;
			padding: 10px 0;
			border: 5px solid;
		}
		.target { display: flow-root; height: 50%; }
		.content { height: 140px; }
	</style></head><body><div class="outer"><div class="middle"><div class="target"><div class="content"></div></div></div></div></body></html>`
	doc, err := parseDocument(strings.NewReader(source))
	if err != nil {
		t.Fatal(err)
	}
	boxes, err := doc.Layout(800, 600)
	if err != nil {
		t.Fatal(err)
	}
	if len(boxes) != 1 || len(boxes[0].Children) != 1 ||
		len(boxes[0].Children[0].Children) != 1 ||
		len(boxes[0].Children[0].Children[0].Children) != 1 ||
		len(boxes[0].Children[0].Children[0].Children[0].Children) != 1 ||
		len(boxes[0].Children[0].Children[0].Children[0].Children[0].Children) != 1 {
		t.Fatalf("unexpected nested border-box max-height layout: %+v", boxes)
	}
	outer := boxes[0].Children[0].Children[0]
	middle := outer.Children[0]
	target := middle.Children[0]
	content := target.Children[0]
	verticalEdges := middle.PaddingTop + middle.PaddingBottom + middle.BorderTop + middle.BorderBottom
	if outer.Content.Height != 400 || verticalEdges != 30 {
		t.Errorf("outer height/vertical edges = %v/%v, want 400/30", outer.Content.Height, verticalEdges)
	}
	// The 100px border-box max-height leaves 70px for middle's content.
	// Its specified height is still auto, so target's 50% height must not
	// resolve against the clamped 70px used content height.
	if middle.Content.Height != 70 {
		t.Errorf("middle used content height = %v, want 70 after border-box max-height conversion", middle.Content.Height)
	}
	if target.Content.Height != 140 || content.Content.Height != 140 {
		t.Errorf("descendant percentage height incorrectly resolved: target/content = %v/%v, want natural 140/140", target.Content.Height, content.Content.Height)
	}
}

// Stage 1508: natural content above conflicting border-box min/max constraints overflows without resolving descendant percentage height.
func TestLayoutNestedBFCAutoHeightBorderBoxMinHeightOverridesMaxHeightAboveNaturalContent(t *testing.T) {
	source := `<!doctype html><html><head><style>
		html, body { margin: 0; }
		.outer { display: flow-root; height: 400px; }
		.middle {
			display: flow-root;
			box-sizing: border-box;
			min-height: 160px;
			max-height: 100px;
			padding: 10px 0;
			border: 5px solid;
		}
		.target { display: flow-root; height: 50%; }
		.content { height: 180px; }
	</style></head><body><div class="outer"><div class="middle"><div class="target"><div class="content"></div></div></div></div></body></html>`
	doc, err := parseDocument(strings.NewReader(source))
	if err != nil {
		t.Fatal(err)
	}
	boxes, err := doc.Layout(800, 600)
	if err != nil {
		t.Fatal(err)
	}
	if len(boxes) != 1 || len(boxes[0].Children) != 1 ||
		len(boxes[0].Children[0].Children) != 1 ||
		len(boxes[0].Children[0].Children[0].Children) != 1 ||
		len(boxes[0].Children[0].Children[0].Children[0].Children) != 1 ||
		len(boxes[0].Children[0].Children[0].Children[0].Children[0].Children) != 1 {
		t.Fatalf("unexpected nested border-box min/max layout: %+v", boxes)
	}
	outer := boxes[0].Children[0].Children[0]
	middle := outer.Children[0]
	target := middle.Children[0]
	content := target.Children[0]
	verticalEdges := middle.PaddingTop + middle.PaddingBottom + middle.BorderTop + middle.BorderBottom
	if outer.Content.Height != 400 || verticalEdges != 30 {
		t.Errorf("outer height/vertical edges = %v/%v, want 400/30", outer.Content.Height, verticalEdges)
	}
	// min-height wins over max-height: the 160px border-box minimum leaves
	// 130px content after vertical edges. Natural content is 180px, so it
	// overflows the middle BFC; its specified height remains auto and must
	// not resolve target's percentage height against the 130px used height.
	if middle.Content.Height != 130 {
		t.Errorf("middle content height = %v, want 130 from border-box min-height", middle.Content.Height)
	}
	if target.Content.Height != 180 || content.Content.Height != 180 {
		t.Errorf("descendant percentage height incorrectly resolved: target/content = %v/%v, want natural 180/180", target.Content.Height, content.Content.Height)
	}
}

// Stage 1509: overflow:auto establishes a BFC but its auto height does not make descendant percentage heights definite.
func TestLayoutNestedBFCOverflowAutoHeightScrollContainerDoesNotResolveDescendantPercentageMinMaxHeight(t *testing.T) {
	source := `<!doctype html><html><head><style>
		html, body { margin: 0; }
		.outer { display: flow-root; height: 400px; }
		.scroller { overflow: auto; }
		.inner { display: flow-root; box-sizing: content-box; min-height: 60%; max-height: 40%; padding: 10px 0; border: 5px solid; }
		.target { display: flow-root; height: 50%; }
		.content { height: 40px; }
		.filler { height: 60px; }
	</style></head><body><main class="outer"><section class="scroller"><article class="inner"><nav class="target"><p class="content"></p></nav></article><footer class="filler"></footer></section></main></body></html>`
	doc, err := parseDocument(strings.NewReader(source))
	if err != nil {
		t.Fatal(err)
	}
	boxes, err := doc.Layout(800, 600)
	if err != nil {
		t.Fatal(err)
	}
	var findBox func([]*LayoutBox, string) *LayoutBox
	findBox = func(nodes []*LayoutBox, tag string) *LayoutBox {
		for _, node := range nodes {
			if node.TagName == tag {
				return node
			}
			if found := findBox(node.Children, tag); found != nil {
				return found
			}
		}
		return nil
	}
	outer := findBox(boxes, "main")
	scroller := findBox(boxes, "section")
	inner := findBox(boxes, "article")
	target := findBox(boxes, "nav")
	content := findBox(boxes, "p")
	filler := findBox(boxes, "footer")
	if outer == nil || scroller == nil || inner == nil || target == nil || content == nil || filler == nil {
		t.Fatalf("missing overflow:auto fixture boxes: outer=%v scroller=%v inner=%v target=%v content=%v filler=%v",
			outer, scroller, inner, target, content, filler)
	}
	if len(outer.Children) != 1 || outer.Children[0] != scroller ||
		len(scroller.Children) != 2 || scroller.Children[0] != inner || scroller.Children[1] != filler ||
		len(inner.Children) != 1 || inner.Children[0] != target ||
		len(target.Children) != 1 || target.Children[0] != content {
		t.Fatal("overflow:auto fixture boxes are not in the expected BFC ancestry")
	}
	// The scroll container's auto height is 130px (70px inner border-box
	// plus 60px filler), but that used auto height is not a definite
	// containing-block height. If the inner percentages were resolved,
	// its 60% min-height (78px) would override its 40% max-height (52px).
	// Instead the inner and its percentage-height descendant remain natural.
	const epsilon = 1e-9
	verticalEdges := inner.PaddingTop + inner.PaddingBottom + inner.BorderTop + inner.BorderBottom
	if math.Abs(outer.Content.Height-400) > epsilon ||
		math.Abs(scroller.Content.Height-130) > epsilon ||
		math.Abs(inner.Content.Height-40) > epsilon ||
		math.Abs(verticalEdges-30) > epsilon ||
		math.Abs(filler.Content.Height-60) > epsilon {
		t.Errorf("outer/scroller/inner content/filler/inner edges = %v/%v/%v/%v/%v, want 400/130/40/60/30",
			outer.Content.Height, scroller.Content.Height, inner.Content.Height, filler.Content.Height, verticalEdges)
	}
	if math.Abs(target.Content.Height-40) > epsilon || math.Abs(content.Content.Height-40) > epsilon {
		t.Errorf("descendant percentage height unexpectedly resolved: target/content = %v/%v, want natural 40/40",
			target.Content.Height, content.Content.Height)
	}
}

// Stage 1510: overflow:scroll (including the axis longhand form) preserves auto-height BFC indefiniteness.
func TestLayoutNestedBFCOverflowScrollAutoHeightDoesNotResolveDescendantPercentageMinMaxHeight(t *testing.T) {
	for _, overflow := range []struct {
		name        string
		declarations string
	}{
		{name: "shorthand", declarations: "overflow: scroll;"},
		{name: "y-axis", declarations: "overflow-x: visible; overflow-y: scroll;"},
	} {
		t.Run(overflow.name, func(t *testing.T) {
			source := `<!doctype html><html><head><style>
				html, body { margin: 0; }
				.outer { display: flow-root; height: 400px; }
				.scroller { OVERFLOW_DECLARATIONS }
				.inner { display: flow-root; box-sizing: content-box; min-height: 60%; max-height: 40%; padding: 10px 0; border: 5px solid; }
				.target { display: flow-root; height: 50%; }
				.content { height: 40px; }
				.filler { height: 60px; }
			</style></head><body><main class="outer"><section class="scroller"><article class="inner"><nav class="target"><p class="content"></p></nav></article><footer class="filler"></footer></section></main></body></html>`
			source = strings.Replace(source, "OVERFLOW_DECLARATIONS", overflow.declarations, 1)
			doc, err := parseDocument(strings.NewReader(source))
			if err != nil {
				t.Fatal(err)
			}
			boxes, err := doc.Layout(800, 600)
			if err != nil {
				t.Fatal(err)
			}
			var findBox func([]*LayoutBox, string) *LayoutBox
			findBox = func(nodes []*LayoutBox, tag string) *LayoutBox {
				for _, node := range nodes {
					if node.TagName == tag {
						return node
					}
					if found := findBox(node.Children, tag); found != nil {
						return found
					}
				}
				return nil
			}
			outer := findBox(boxes, "main")
			scroller := findBox(boxes, "section")
			inner := findBox(boxes, "article")
			target := findBox(boxes, "nav")
			content := findBox(boxes, "p")
			filler := findBox(boxes, "footer")
			if outer == nil || scroller == nil || inner == nil || target == nil || content == nil || filler == nil {
				t.Fatalf("missing overflow:scroll fixture boxes: outer=%v scroller=%v inner=%v target=%v content=%v filler=%v",
					outer, scroller, inner, target, content, filler)
			}
			if len(outer.Children) != 1 || outer.Children[0] != scroller ||
				len(scroller.Children) != 2 || scroller.Children[0] != inner || scroller.Children[1] != filler ||
				len(inner.Children) != 1 || inner.Children[0] != target ||
				len(target.Children) != 1 || target.Children[0] != content {
				t.Fatal("overflow:scroll fixture boxes are not in the expected BFC ancestry")
			}
			const epsilon = 1e-9
			verticalEdges := inner.PaddingTop + inner.PaddingBottom + inner.BorderTop + inner.BorderBottom
			if math.Abs(outer.Content.Height-400) > epsilon ||
				math.Abs(scroller.Content.Height-130) > epsilon ||
				math.Abs(inner.Content.Height-40) > epsilon ||
				math.Abs(verticalEdges-30) > epsilon ||
				math.Abs(filler.Content.Height-60) > epsilon {
				t.Errorf("outer/scroller/inner content/filler/inner edges = %v/%v/%v/%v/%v, want 400/130/40/60/30",
					outer.Content.Height, scroller.Content.Height, inner.Content.Height, filler.Content.Height, verticalEdges)
			}
			if math.Abs(target.Content.Height-40) > epsilon || math.Abs(content.Content.Height-40) > epsilon {
				t.Errorf("descendant percentage height unexpectedly resolved: target/content = %v/%v, want natural 40/40",
					target.Content.Height, content.Content.Height)
			}
		})
	}
}

// Stage 1511: overflow:clip alone is not a BFC trigger, but flow-root still isolates its auto-height descendants.
func TestLayoutNestedBFCFlowRootOverflowClipAutoHeightDoesNotResolveDescendantPercentageMinMaxHeight(t *testing.T) {
	source := `<!doctype html><html><head><style>
		html, body { margin: 0; }
		.outer { display: flow-root; height: 400px; }
		.clipper { display: flow-root; overflow: clip; }
		.inner { display: flow-root; box-sizing: content-box; min-height: 60%; max-height: 40%; padding: 10px 0; border: 5px solid; }
		.target { display: flow-root; height: 50%; }
		.content { height: 40px; }
		.filler { height: 60px; }
	</style></head><body><main class="outer"><section class="clipper"><article class="inner"><nav class="target"><p class="content"></p></nav></article><footer class="filler"></footer></section></main></body></html>`
	doc, err := parseDocument(strings.NewReader(source))
	if err != nil {
		t.Fatal(err)
	}
	boxes, err := doc.Layout(800, 600)
	if err != nil {
		t.Fatal(err)
	}
	var findBox func([]*LayoutBox, string) *LayoutBox
	findBox = func(nodes []*LayoutBox, tag string) *LayoutBox {
		for _, node := range nodes {
			if node.TagName == tag {
				return node
			}
			if found := findBox(node.Children, tag); found != nil {
				return found
			}
		}
		return nil
	}
	outer := findBox(boxes, "main")
	clipper := findBox(boxes, "section")
	inner := findBox(boxes, "article")
	target := findBox(boxes, "nav")
	content := findBox(boxes, "p")
	filler := findBox(boxes, "footer")
	if outer == nil || clipper == nil || inner == nil || target == nil || content == nil || filler == nil {
		t.Fatalf("missing flow-root/overflow:clip fixture boxes: outer=%v clipper=%v inner=%v target=%v content=%v filler=%v",
			outer, clipper, inner, target, content, filler)
	}
	if len(outer.Children) != 1 || outer.Children[0] != clipper ||
		len(clipper.Children) != 2 || clipper.Children[0] != inner || clipper.Children[1] != filler ||
		len(inner.Children) != 1 || inner.Children[0] != target ||
		len(target.Children) != 1 || target.Children[0] != content {
		t.Fatal("flow-root/overflow:clip fixture boxes are not in the expected BFC ancestry")
	}
	// overflow:clip itself does not establish a BFC; display:flow-root does.
	// The clipper's auto used height (130px) remains indefinite for percentage
	// sizing. The inner min/max percentages and target's 50% height stay auto.
	const epsilon = 1e-9
	verticalEdges := inner.PaddingTop + inner.PaddingBottom + inner.BorderTop + inner.BorderBottom
	if math.Abs(outer.Content.Height-400) > epsilon ||
		math.Abs(clipper.Content.Height-130) > epsilon ||
		math.Abs(inner.Content.Height-40) > epsilon ||
		math.Abs(verticalEdges-30) > epsilon ||
		math.Abs(filler.Content.Height-60) > epsilon {
		t.Errorf("outer/clipper/inner content/filler/inner edges = %v/%v/%v/%v/%v, want 400/130/40/60/30",
			outer.Content.Height, clipper.Content.Height, inner.Content.Height, filler.Content.Height, verticalEdges)
	}
	if math.Abs(target.Content.Height-40) > epsilon || math.Abs(content.Content.Height-40) > epsilon {
		t.Errorf("descendant percentage height unexpectedly resolved: target/content = %v/%v, want natural 40/40",
			target.Content.Height, content.Content.Height)
	}
}
 
// Stage 1512: overflow:clip does not establish a BFC, while scrollable overflow does.
func TestEstablishesBlockFormattingContextOverflowAxisValues(t *testing.T) {
	for _, tc := range []struct {
		name string
		x, y string
		want bool
	}{
		{name: "visible_visible", x: "visible", y: "visible", want: false},
		{name: "clip_visible", x: "clip", y: "visible", want: false},
		{name: "visible_clip", x: "visible", y: "clip", want: false},
		{name: "clip_clip", x: "clip", y: "clip", want: false},
		{name: "hidden_visible", x: "hidden", y: "visible", want: true},
		{name: "visible_auto", x: "visible", y: "auto", want: true},
		{name: "scroll_visible", x: "scroll", y: "visible", want: true},
		{name: "overlay_visible", x: "overlay", y: "visible", want: true},
		{name: "scroll_clip_computes_clip_to_hidden", x: "scroll", y: "clip", want: true},
		{name: "clip_auto_computes_clip_to_hidden", x: "clip", y: "auto", want: true},
		{name: "auto_clip_computes_clip_to_hidden", x: "auto", y: "clip", want: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			style := map[string]string{"overflow-x": tc.x, "overflow-y": tc.y}
			if got := establishesBlockFormattingContext(style); got != tc.want {
				t.Errorf("establishesBlockFormattingContext(overflow-x:%s, overflow-y:%s) = %v, want %v",
					tc.x, tc.y, got, tc.want)
			}
		})
	}
}

// Stage 1513: overflow:clip preserves parent/first-child margin collapse; hidden establishes a BFC boundary.
func TestLayoutOverflowClipPreservesFirstChildTopMarginCollapse(t *testing.T) {
	for _, tc := range []struct {
		name string
		overflow string
		wantOuterGap float64
		wantChildOffset float64
		wantContainerHeight float64
	}{
		{name: "clip collapses through", overflow: "clip", wantOuterGap: 20, wantChildOffset: 0, wantContainerHeight: 10},
		{name: "hidden establishes BFC", overflow: "hidden", wantOuterGap: 12, wantChildOffset: 20, wantContainerHeight: 30},
	} {
		t.Run(tc.name, func(t *testing.T) {
			source := `<html><head><style>
				html, body { margin: 0; }
				.before { height: 10px; margin-bottom: 12px; }
				.container { overflow: ` + tc.overflow + `; margin-top: 8px; }
				.child { height: 10px; margin-top: 20px; }
			</style></head><body>
				<div class="before"></div>
				<div class="container"><div class="child"></div></div>
			</body></html>`
			doc, err := parseDocument(strings.NewReader(source))
			if err != nil { t.Fatal(err) }
			boxes, err := doc.Layout(800, 600)
			if err != nil { t.Fatal(err) }
			body := boxes[0].Children[0]
			if len(body.Children) != 2 || len(body.Children[1].Children) != 1 {
				t.Fatalf("unexpected before/container/child structure: %+v", body.Children)
			}
			before, container := body.Children[0], body.Children[1]
			child := container.Children[0]
			if got := container.Content.Y - (before.Content.Y + before.Content.Height); got != tc.wantOuterGap {
				t.Errorf("preceding sibling gap = %v, want %v", got, tc.wantOuterGap)
			}
			if got := child.Content.Y - container.Content.Y; got != tc.wantChildOffset {
				t.Errorf("first-child top offset = %v, want %v", got, tc.wantChildOffset)
			}
			if container.Content.Height != tc.wantContainerHeight {
				t.Errorf("container content height = %v, want %v", container.Content.Height, tc.wantContainerHeight)
			}
		})
	}
}

// Stage 1514: overflow:clip preserves last-child bottom margin collapse; hidden contains it.
func TestLayoutOverflowClipPreservesLastChildBottomMarginCollapse(t *testing.T) {
	for _, tc := range []struct {
		name string
		overflow string
		wantContainerHeight float64
		wantSiblingGap float64
	}{
		{name: "clip collapses through", overflow: "clip", wantContainerHeight: 10, wantSiblingGap: 20},
		{name: "hidden establishes BFC", overflow: "hidden", wantContainerHeight: 30, wantSiblingGap: 12},
	} {
		t.Run(tc.name, func(t *testing.T) {
			source := `<html><head><style>
				html, body { margin: 0; }
				.container { overflow: ` + tc.overflow + `; margin-bottom: 8px; }
				.child { height: 10px; margin-bottom: 20px; }
				.after { height: 10px; margin-top: 12px; }
			</style></head><body>
				<div class="container"><div class="child"></div></div>
				<div class="after"></div>
			</body></html>`
			doc, err := parseDocument(strings.NewReader(source))
			if err != nil { t.Fatal(err) }
			boxes, err := doc.Layout(800, 600)
			if err != nil { t.Fatal(err) }
			body := boxes[0].Children[0]
			if len(body.Children) != 2 || len(body.Children[0].Children) != 1 {
				t.Fatalf("unexpected container/child/after structure: %+v", body.Children)
			}
			container, after := body.Children[0], body.Children[1]
			if container.Content.Height != tc.wantContainerHeight {
				t.Errorf("container content height = %v, want %v", container.Content.Height, tc.wantContainerHeight)
			}
			if got := after.Content.Y - (container.Content.Y + container.Content.Height); got != tc.wantSiblingGap {
				t.Errorf("following sibling gap = %v, want %v", got, tc.wantSiblingGap)
			}
		})
	}
}

// Stage 1515: mixed-sign margins collapse through an overflow:clip wrapper with its first/last child.
func TestLayoutOverflowClipMixedSignMarginsCollapseThrough(t *testing.T) {
	tests := []struct {
		name string
		beforeBottom, containerTop, childTop string
		childBottom, containerBottom, afterTop string
		wantBeforeGap, wantAfterGap float64
	}{
		{
			name: "negative preceding and positive child top; negative child bottom and positive following",
				beforeBottom: "-12px", containerTop: "8px", childTop: "5px",
				childBottom: "-2px", containerBottom: "-15px", afterTop: "20px",
				wantBeforeGap: -4, wantAfterGap: 5,
		},
		{
			name: "positive preceding and negative child top; positive child bottom and negative following",
				beforeBottom: "12px", containerTop: "-8px", childTop: "-5px",
				childBottom: "15px", containerBottom: "-2px", afterTop: "-20px",
				wantBeforeGap: 4, wantAfterGap: -5,
		},
		{
			name: "positive margins choose the largest adjoining value",
				beforeBottom: "12px", containerTop: "8px", childTop: "5px",
				childBottom: "15px", containerBottom: "10px", afterTop: "20px",
				wantBeforeGap: 12, wantAfterGap: 20,
			},
		{
			name: "negative margins choose the most negative adjoining value",
				beforeBottom: "-12px", containerTop: "-8px", childTop: "-5px",
				childBottom: "-15px", containerBottom: "-10px", afterTop: "-20px",
				wantBeforeGap: -12, wantAfterGap: -20,
			},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			source := `<html><head><style>
				html, body { margin: 0; }
				.outer { display: flow-root; }
				.before, .after { overflow: hidden; }
				.before { margin-bottom: ` + tt.beforeBottom + `; }
				.container { overflow: clip; margin-top: ` + tt.containerTop + `; margin-bottom: ` + tt.containerBottom + `; }
				.child { height: 10px; margin-top: ` + tt.childTop + `; margin-bottom: ` + tt.childBottom + `; }
				.after { margin-top: ` + tt.afterTop + `; }
				.edge { height: 10px; }
			</style></head><body><div class="outer">
				<div class="before"><div class="edge"></div></div>
				<div class="container"><div class="child"></div></div>
				<div class="after"><div class="edge"></div></div>
			</div></body></html>`
			doc, err := parseDocument(strings.NewReader(source))
			if err != nil { t.Fatal(err) }
			boxes, err := doc.Layout(800, 600)
			if err != nil { t.Fatal(err) }
			body := boxes[0].Children[0]
			if len(body.Children) != 1 || len(body.Children[0].Children) != 3 {
				t.Fatalf("unexpected outer/before/container/after structure: %+v", body.Children)
			}
			outer := body.Children[0]
			before, container, after := outer.Children[0], outer.Children[1], outer.Children[2]
			if len(container.Children) != 1 { t.Fatalf("clip container should have one child: %+v", container) }
			child := container.Children[0]
			if got := container.Content.Y - (before.Content.Y + before.Content.Height); got != tt.wantBeforeGap {
				t.Errorf("preceding-to-clip-container gap = %v, want %v", got, tt.wantBeforeGap)
			}
			if got := after.Content.Y - (container.Content.Y + container.Content.Height); got != tt.wantAfterGap {
				t.Errorf("clip-container-to-following gap = %v, want %v", got, tt.wantAfterGap)
			}
			if child.Content.Y != container.Content.Y || container.Content.Height != 10 {
				t.Errorf("first/last child margins should collapse through clip wrapper: child offset=%v, container height=%v; want 0 and 10", child.Content.Y-container.Content.Y, container.Content.Height)
			}
		})
	}
}

// Stage 1516: empty descendants and their signed vertical margins collapse through overflow:clip.
func TestLayoutOverflowClipEmptyDescendantMarginStrutCollapsesThrough(t *testing.T) {
	tests := []struct {
		name string
		beforeBottom, clipTop, emptyTop string
		emptyBottom, clipBottom, afterTop string
		wantTopPositive, wantTopNegative float64
		wantBottomPositive, wantBottomNegative float64
		wantThroughPositive, wantThroughNegative float64
	}{
		{
			name: "positive margins select largest value",
			beforeBottom: "12px", clipTop: "8px", emptyTop: "20px",
			emptyBottom: "15px", clipBottom: "10px", afterTop: "25px",
			wantTopPositive: 20, wantBottomPositive: 20, wantThroughPositive: 20,
		},
		{
			name: "mixed signs preserve both extrema",
			beforeBottom: "-12px", clipTop: "8px", emptyTop: "-5px",
			emptyBottom: "-15px", clipBottom: "10px", afterTop: "-20px",
			wantTopPositive: 8, wantTopNegative: -15,
			wantBottomPositive: 10, wantBottomNegative: -15,
			wantThroughPositive: 10, wantThroughNegative: -15,
		},
		{
			name: "all negative margins select most negative value",
			beforeBottom: "-12px", clipTop: "-8px", emptyTop: "-5px",
			emptyBottom: "-15px", clipBottom: "-10px", afterTop: "-20px",
			wantTopNegative: -15, wantBottomNegative: -15,
			wantThroughNegative: -15,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			source := `<html><head><style>
				html, body { margin: 0; }
				.outer { display: flow-root; }
				.before, .after { overflow: hidden; }
				.before { margin-bottom: ` + tt.beforeBottom + `; }
				.clip { overflow: clip; margin-top: ` + tt.clipTop + `; margin-bottom: ` + tt.clipBottom + `; }
				.empty { margin-top: ` + tt.emptyTop + `; margin-bottom: ` + tt.emptyBottom + `; }
				.after { margin-top: ` + tt.afterTop + `; }
				.edge { height: 10px; }
			</style></head><body><div class="outer">
				<div class="before"><div class="edge"></div></div>
				<div class="clip"><div class="empty"></div></div>
				<div class="after"><div class="edge"></div></div>
			</div></body></html>`
			doc, err := parseDocument(strings.NewReader(source))
			if err != nil { t.Fatal(err) }
			boxes, err := doc.Layout(800, 600)
			if err != nil { t.Fatal(err) }
			body := boxes[0].Children[0]
			if len(body.Children) != 1 || len(body.Children[0].Children) != 3 {
				t.Fatalf("unexpected outer/before/clip/after structure: %+v", body.Children)
			}
			outer := body.Children[0]
			clip := outer.Children[1]
			if len(clip.Children) != 1 { t.Fatalf("clip wrapper should contain empty block: %+v", clip) }
			rules := collectCSSRules(doc)
			clipNode := doc.QuerySelector(".clip").node
			top := emptyBlockTopMarginStrut(clipNode, clip, rules)
			bottom := emptyBlockBottomMarginStrut(clipNode, clip, rules)
			through := emptyBlockMarginStrut(clipNode, clip, rules)
			if top.positive != tt.wantTopPositive || top.negative != tt.wantTopNegative {
				t.Errorf("empty clip top-edge extrema = (+%v,%v), want (+%v,%v)",
					top.positive, top.negative, tt.wantTopPositive, tt.wantTopNegative)
			}
			if bottom.positive != tt.wantBottomPositive || bottom.negative != tt.wantBottomNegative {
				t.Errorf("empty clip bottom-edge extrema = (+%v,%v), want (+%v,%v)",
					bottom.positive, bottom.negative, tt.wantBottomPositive, tt.wantBottomNegative)
			}
			if through.positive != tt.wantThroughPositive || through.negative != tt.wantThroughNegative {
				t.Errorf("empty clip through-strut extrema = (+%v,%v), want (+%v,%v)",
					through.positive, through.negative, tt.wantThroughPositive, tt.wantThroughNegative)
			}
			if clip.Content.Height != 0 || clip.Children[0].Content.Height != 0 {
				t.Errorf("empty clip/descendant heights = %v/%v, want 0/0", clip.Content.Height, clip.Children[0].Content.Height)
			}
		})
	}
}

// Stage 1549: an empty overflow:clip box with no descendants collapses its own vertical margins through.
func TestLayoutOverflowClipWithoutChildrenKeepsOwnThroughStrut(t *testing.T) {
	source := `<html><head><style>
		html, body { margin: 0; }
		.parent { display: flow-root; }
		.clip { overflow: clip; margin-top: 12px; margin-bottom: -7px; }
	</style></head><body><div class="parent"><div class="clip"></div></div></body></html>`
	doc, err := parseDocument(strings.NewReader(source))
	if err != nil { t.Fatal(err) }
	boxes, err := doc.Layout(800, 600)
	if err != nil { t.Fatal(err) }
	if len(boxes) != 1 || len(boxes[0].Children) != 1 || len(boxes[0].Children[0].Children) != 1 {
		t.Fatalf("unexpected root/body/parent/clip structure: %+v", boxes)
	}
	parent := boxes[0].Children[0].Children[0]
	if len(parent.Children) != 1 || len(parent.Children[0].Children) != 0 {
		t.Fatalf("expected one childless clip box: %+v", parent.Children)
	}
	clipNode := doc.QuerySelector(".clip").node
	if clipNode == nil { t.Fatal("expected clip source node") }
	rules := collectCSSRules(doc)
	clip := parent.Children[0]
	top := emptyBlockTopMarginStrut(clipNode, clip, rules)
	bottom := emptyBlockBottomMarginStrut(clipNode, clip, rules)
	through := emptyBlockMarginStrut(clipNode, clip, rules)
	if top.positive != 12 || top.negative != 0 {
		t.Errorf("childless clip top strut = (+%v,%v), want (+12,0)", top.positive, top.negative)
	}
	if bottom.positive != 0 || bottom.negative != -7 {
		t.Errorf("childless clip bottom strut = (+%v,%v), want (0,-7)", bottom.positive, bottom.negative)
	}
	if through.positive != 12 || through.negative != -7 {
		t.Errorf("childless clip through-strut = (+%v,%v), want (+12,-7)", through.positive, through.negative)
	}
	// The ancestor BFC remains a hard boundary for the empty clip's margins.
	parentNode := doc.QuerySelector(".parent").node
	parentTop := emptyBlockTopMarginStrut(parentNode, parent, rules)
	parentBottom := emptyBlockBottomMarginStrut(parentNode, parent, rules)
	if parentTop.positive != 0 || parentTop.negative != 0 ||
		parentBottom.positive != 0 || parentBottom.negative != 0 {
		t.Errorf("ancestor BFC edge struts = top(+%v,%v), bottom(+%v,%v), want all zero",
			parentTop.positive, parentTop.negative, parentBottom.positive, parentBottom.negative)
	}
}

// Stage 1550: childless clip margin propagation follows the computed overflow axes.
func TestLayoutChildlessOverflowClipMarginsUseComputedAxes(t *testing.T) {
	tests := []struct {
		name, declarations string
		wantX, wantY string
		wantThrough bool
	}{
		{name: "shorthand clip", declarations: "overflow: clip;", wantX: "clip", wantY: "clip", wantThrough: true},
		{name: "x clip y visible", declarations: "overflow-x: clip; overflow-y: visible;", wantX: "clip", wantY: "visible", wantThrough: true},
		{name: "y clip x visible", declarations: "overflow-x: visible; overflow-y: clip;", wantX: "visible", wantY: "clip", wantThrough: true},
		{name: "clip overridden by hidden y", declarations: "overflow: clip; overflow-y: hidden;", wantX: "hidden", wantY: "hidden", wantThrough: false},
		{name: "clip overridden by auto y", declarations: "overflow: clip; overflow-y: auto;", wantX: "hidden", wantY: "auto", wantThrough: false},
		{name: "visible x computes to auto beside scroll y", declarations: "overflow-x: visible; overflow-y: scroll;", wantX: "auto", wantY: "scroll", wantThrough: false},
		{name: "clip x computes to hidden beside scroll y", declarations: "overflow-x: clip; overflow-y: scroll;", wantX: "hidden", wantY: "scroll", wantThrough: false},
		{name: "visible y computes to auto beside scroll x", declarations: "overflow-x: scroll; overflow-y: visible;", wantX: "scroll", wantY: "auto", wantThrough: false},
		{name: "clip y computes to hidden beside scroll x", declarations: "overflow-x: scroll; overflow-y: clip;", wantX: "scroll", wantY: "hidden", wantThrough: false},
		{name: "clip x computes to hidden beside auto y", declarations: "overflow-x: clip; overflow-y: auto;", wantX: "hidden", wantY: "auto", wantThrough: false},
		{name: "clip y computes to hidden beside auto x", declarations: "overflow-x: auto; overflow-y: clip;", wantX: "auto", wantY: "hidden", wantThrough: false},
		{name: "overlay shorthand", declarations: "overflow: overlay;", wantX: "overlay", wantY: "overlay", wantThrough: false},
		{name: "visible x computes to auto beside overlay y shorthand", declarations: "overflow: visible overlay;", wantX: "auto", wantY: "overlay", wantThrough: false},
		{name: "clip x computes to hidden beside overlay y shorthand", declarations: "overflow: clip overlay;", wantX: "hidden", wantY: "overlay", wantThrough: false},
		{name: "visible x computes to auto beside overlay y", declarations: "overflow-x: visible; overflow-y: overlay;", wantX: "auto", wantY: "overlay", wantThrough: false},
		{name: "clip x computes to hidden beside overlay y", declarations: "overflow-x: clip; overflow-y: overlay;", wantX: "hidden", wantY: "overlay", wantThrough: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			source := `<html><head><style>
				html, body { margin: 0; }
				.parent { display: flow-root; }
				.clip { ` + tt.declarations + ` margin-top: 14px; margin-bottom: -9px; }
			</style></head><body><div class="parent"><div class="clip"></div></div></body></html>`
			doc, err := parseDocument(strings.NewReader(source))
			if err != nil { t.Fatal(err) }
			boxes, err := doc.Layout(800, 600)
			if err != nil { t.Fatal(err) }
			parent := boxes[0].Children[0].Children[0]
			if len(parent.Children) != 1 { t.Fatalf("expected one clip child: %+v", parent.Children) }
			clip := parent.Children[0]
			node := doc.QuerySelector(".clip").node
			rules := collectCSSRules(doc)
			style := computeNodeStyle(node, rules)
			x, y := computedOverflowAxes(style)
			if x != tt.wantX || y != tt.wantY {
				t.Fatalf("computed overflow axes = (%q,%q), want (%q,%q)", x, y, tt.wantX, tt.wantY)
			}
			empty := emptyBlockSubtree(node, clip, rules, false, 600)
			if empty != tt.wantThrough {
				t.Errorf("empty subtree through-collapse = %v, want %v", empty, tt.wantThrough)
			}
			if tt.wantThrough {
				through := emptyBlockMarginStrut(node, clip, rules)
				if through.positive != 14 || through.negative != -9 {
					t.Errorf("clip through-strut = (+%v,%v), want (+14,-9)", through.positive, through.negative)
				}
			} else if !establishesBlockFormattingContext(style) {
				t.Errorf("computed overflow (%q,%q) should establish a BFC", x, y)
			}
		})
	}
}

// Stage 1517: nested display:contents wrappers preserve empty margin chains
// through overflow:clip, while promoted BFC descendants remain boundaries.
// Stage 1533: overflow:clip may merge an empty descendant's top and
// bottom margins through both edges only when inline content does not interrupt
// either edge of the flattened child sequence.
func TestLayoutOverflowClipEmptyThroughStrutStopsAtPromotedInlineEdges(t *testing.T) {
	tests := []struct {
		name string
		before, after string
		wantTopPositive, wantBottomPositive float64
	}{
		{
			name: "leading inline blocks top edge but bottom still collapses",
			before: `<div class="contents"><div class="contents">leading text</div></div>`,
			wantTopPositive: 8, wantBottomPositive: 90,
		},
		{
			name: "trailing inline blocks bottom edge but top still collapses",
			after: `<div class="contents"><div class="contents"><span class="inline">trailing</span></div></div>`,
			wantTopPositive: 20, wantBottomPositive: 10,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			source := `<html><head><style>
				html, body { margin: 0; }
				.clip { overflow: clip; margin-top: 8px; margin-bottom: 10px; }
				.contents { display: contents; }
				.empty { height: 0; margin-top: 20px; margin-bottom: 90px; }
				.inline { display: inline; }
			</style></head><body><div class="clip">` + tc.before + `
				<div class="contents"><div class="contents"><div class="empty"></div></div></div>
				` + tc.after + `
			</div></body></html>`
			doc, err := parseDocument(strings.NewReader(source))
			if err != nil {
				t.Fatal(err)
			}
			boxes, err := doc.Layout(800, 600)
			if err != nil {
				t.Fatal(err)
			}
			body := boxes[0].Children[0]
			if len(body.Children) != 1 || len(body.Children[0].Children) != 1 {
				t.Fatalf("unexpected clip/empty layout structure: %+v", body)
			}
			clip := body.Children[0]
			node := doc.QuerySelector(".clip").node
			rules := collectCSSRules(doc)
			top := emptyBlockTopMarginStrut(node, clip, rules)
			bottom := emptyBlockBottomMarginStrut(node, clip, rules)
			if top.positive != tc.wantTopPositive || top.negative != 0 {
				t.Errorf("clip top-edge extrema = (+%v,%v), want (+%v,0)", top.positive, top.negative, tc.wantTopPositive)
			}
			if bottom.positive != tc.wantBottomPositive || bottom.negative != 0 {
				t.Errorf("clip bottom-edge extrema = (+%v,%v), want (+%v,0)", bottom.positive, bottom.negative, tc.wantBottomPositive)
			}
		})
	}
}

// Stage 1534: inline edge barriers must preserve both positive and negative
// extrema when overflow:clip propagates the opposite edge's empty margin.
func TestLayoutOverflowClipInlineEdgesPreserveMixedSignedMarginExtrema(t *testing.T) {
	tests := []struct {
		name string
		before, after string
		clipTop, clipBottom, emptyTop, emptyBottom string
		wantTopPositive, wantTopNegative float64
		wantBottomPositive, wantBottomNegative float64
	}{
		{
			name: "leading inline blocks top but bottom keeps mixed extrema",
			before: `<div class="contents"><div class="contents">leading text</div></div>`,
			clipTop: "8px", clipBottom: "10px", emptyTop: "-5px", emptyBottom: "-15px",
			wantTopPositive: 8, wantBottomPositive: 10, wantBottomNegative: -15,
		},
		{
			name: "trailing inline blocks bottom but top keeps mixed extrema",
			after: `<div class="contents"><div class="contents"><span class="inline">trailing</span></div></div>`,
			clipTop: "8px", clipBottom: "10px", emptyTop: "-5px", emptyBottom: "-15px",
			wantTopPositive: 8, wantTopNegative: -5, wantBottomPositive: 10,
		},
		{
			name: "leading inline with negative clip edge preserves negative bottom",
			before: `<div class="contents">leading text</div>`,
			clipTop: "-8px", clipBottom: "-10px", emptyTop: "5px", emptyBottom: "15px",
			wantTopNegative: -8, wantBottomPositive: 15, wantBottomNegative: -10,
		},
		{
			name: "trailing inline with negative clip edge preserves positive top",
			after: `<div class="contents"><span class="inline">trailing</span></div>`,
			clipTop: "-8px", clipBottom: "-10px", emptyTop: "5px", emptyBottom: "15px",
			wantTopPositive: 5, wantTopNegative: -8, wantBottomNegative: -10,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			source := `<html><head><style>
				html, body { margin: 0; }
				.clip { overflow: clip; margin-top: ` + tc.clipTop + `; margin-bottom: ` + tc.clipBottom + `; }
				.contents { display: contents; }
				.empty { height: 0; margin-top: ` + tc.emptyTop + `; margin-bottom: ` + tc.emptyBottom + `; }
				.inline { display: inline; }
			</style></head><body><div class="clip">` + tc.before + `
				<div class="contents"><div class="contents"><div class="empty"></div></div></div>
				` + tc.after + `
			</div></body></html>`
			doc, err := parseDocument(strings.NewReader(source))
			if err != nil { t.Fatal(err) }
			boxes, err := doc.Layout(800, 600)
			if err != nil { t.Fatal(err) }
			body := boxes[0].Children[0]
			if len(body.Children) != 1 || len(body.Children[0].Children) != 1 {
				t.Fatalf("unexpected clip/empty layout structure: %+v", body)
			}
			clip := body.Children[0]
			node := doc.QuerySelector(".clip").node
			rules := collectCSSRules(doc)
			top := emptyBlockTopMarginStrut(node, clip, rules)
			bottom := emptyBlockBottomMarginStrut(node, clip, rules)
			if top.positive != tc.wantTopPositive || top.negative != tc.wantTopNegative {
				t.Errorf("clip top-edge extrema = (+%v,%v), want (+%v,%v)", top.positive, top.negative, tc.wantTopPositive, tc.wantTopNegative)
			}
			if bottom.positive != tc.wantBottomPositive || bottom.negative != tc.wantBottomNegative {
				t.Errorf("clip bottom-edge extrema = (+%v,%v), want (+%v,%v)", bottom.positive, bottom.negative, tc.wantBottomPositive, tc.wantBottomNegative)
			}
		})
	}
}

func TestLayoutOverflowClipEmptyMarginsThroughNestedDisplayContents(t *testing.T) {
	tests := []struct {
		name string
		contents string
		clipTop, clipBottom string
		wantTopPositive, wantTopNegative float64
		wantBottomPositive, wantBottomNegative float64
		wantThroughPositive, wantThroughNegative float64
	}{
		{
			name: "nested contents preserve positive extrema",
			contents: `<div class="contents-one"><div class="contents-two"><div class="empty"></div></div></div>`,
			clipTop: "8px", clipBottom: "10px",
			wantTopPositive: 20, wantBottomPositive: 20, wantThroughPositive: 20,
		},
		{
			name: "nested contents preserve mixed signed extrema",
			contents: `<div class="contents-one"><div class="contents-two"><div class="empty"></div></div></div>`,
			clipTop: "8px", clipBottom: "10px",
			wantTopPositive: 8, wantTopNegative: -15,
			wantBottomPositive: 10, wantBottomNegative: -15,
			wantThroughPositive: 10, wantThroughNegative: -15,
		},
		{
			name: "promoted BFC stops both edge chains",
			contents: `<div class="contents-one"><div class="contents-two"><div class="isolated"></div></div></div>`,
			clipTop: "8px", clipBottom: "10px",
			wantTopPositive: 8, wantBottomPositive: 10, wantThroughPositive: 10,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			emptyMargins := ".empty { margin-top: 20px; margin-bottom: 15px; }"
			if strings.Contains(tc.name, "mixed") {
				emptyMargins = ".empty { margin-top: -5px; margin-bottom: -15px; }"
			}
			source := `<html><head><style>
				html, body { margin: 0; }
				.clip { overflow: clip; margin-top: ` + tc.clipTop + `; margin-bottom: ` + tc.clipBottom + `; }
				.contents-one, .contents-two { display: contents; }
				.isolated { display: flow-root; margin-top: 90px; margin-bottom: -90px; }
				` + emptyMargins + `
			</style></head><body><div class="clip">` + tc.contents + `</div></body></html>`
			doc, err := parseDocument(strings.NewReader(source))
			if err != nil { t.Fatal(err) }
			boxes, err := doc.Layout(800, 600)
			if err != nil { t.Fatal(err) }
			body := boxes[0].Children[0]
			if len(body.Children) != 1 || len(body.Children[0].Children) != 1 {
				t.Fatalf("unexpected clip/descendant layout structure: %+v", body)
			}
			clip := body.Children[0]
			rules := collectCSSRules(doc)
			clipNode := doc.QuerySelector(".clip").node
			top := emptyBlockTopMarginStrut(clipNode, clip, rules)
			bottom := emptyBlockBottomMarginStrut(clipNode, clip, rules)
			through := emptyBlockMarginStrut(clipNode, clip, rules)
			if top.positive != tc.wantTopPositive || top.negative != tc.wantTopNegative {
				t.Errorf("nested-contents top extrema = (+%v,%v), want (+%v,%v)", top.positive, top.negative, tc.wantTopPositive, tc.wantTopNegative)
			}
			if bottom.positive != tc.wantBottomPositive || bottom.negative != tc.wantBottomNegative {
				t.Errorf("nested-contents bottom extrema = (+%v,%v), want (+%v,%v)", bottom.positive, bottom.negative, tc.wantBottomPositive, tc.wantBottomNegative)
			}
			if through.positive != tc.wantThroughPositive || through.negative != tc.wantThroughNegative {
				t.Errorf("nested-contents through extrema = (+%v,%v), want (+%v,%v)", through.positive, through.negative, tc.wantThroughPositive, tc.wantThroughNegative)
			}
		})
	}
}

// Stage 1551: display:none descendants stay transparent inside nested display:contents margin chains.
func TestLayoutOverflowClipNestedContentsIgnoreDisplayNoneMarginExtrema(t *testing.T) {
	tests := []struct {
		name, hiddenMarkup string
	}{
		{name: "hidden before and after empty descendant", hiddenMarkup: `<div class="hidden before"></div><div class="contents-one"><div class="contents-two"><div class="empty"></div></div></div><div class="hidden after"></div>`},
		{name: "hidden nodes interleaved through nested contents", hiddenMarkup: `<div class="contents-one"><div class="hidden before"></div><div class="contents-two"><div class="empty"></div><div class="hidden after"></div></div></div>`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			source := `<html><head><style>
				html, body { margin: 0; }
				.clip { overflow: clip; margin-top: 8px; margin-bottom: 10px; }
				.contents-one, .contents-two { display: contents; }
				.empty { margin-top: 40px; margin-bottom: -30px; }
				.hidden { display: none; margin-top: 900px; margin-bottom: -800px; }
			</style></head><body><div class="clip">` + tt.hiddenMarkup + `</div></body></html>`
			doc, err := parseDocument(strings.NewReader(source))
			if err != nil { t.Fatal(err) }
			boxes, err := doc.Layout(800, 600)
			if err != nil { t.Fatal(err) }
			body := boxes[0].Children[0]
			if len(body.Children) != 1 { t.Fatalf("expected one clip box: %+v", body.Children) }
			clip := body.Children[0]
			node := doc.QuerySelector(".clip").node
			rules := collectCSSRules(doc)
			top := emptyBlockTopMarginStrut(node, clip, rules)
			bottom := emptyBlockBottomMarginStrut(node, clip, rules)
			through := emptyBlockMarginStrut(node, clip, rules)
			if top.positive != 40 || top.negative != -30 {
				t.Errorf("top extrema = (+%v,%v), want (+40,-30); the sole empty descendant's through-strut reaches both clip edges, while display:none margins are ignored", top.positive, top.negative)
			}
			if bottom.positive != 40 || bottom.negative != -30 {
				t.Errorf("bottom extrema = (+%v,%v), want (+40,-30); the sole empty descendant's through-strut reaches both clip edges, while display:none margins are ignored", bottom.positive, bottom.negative)
			}
			if through.positive != 40 || through.negative != -30 {
				t.Errorf("through extrema = (+%v,%v), want (+40,-30)", through.positive, through.negative)
			}
			if clip.Content.Height != 0 {
				t.Errorf("clip content height = %v, want 0", clip.Content.Height)
			}
		})
	}
}

// Stage 1518: multiple empty siblings promoted through nested display:contents
// share one signed margin strut in overflow:clip; overflow:hidden contains it.
// Stage 1535: inline content between multiple empty block siblings must not
// merge the siblings into one clip through-strut or contaminate outer edges.
// Stage 1536: display:none and whitespace stay transparent to edge discovery,
// while real inline content blocks only the corresponding outer edge.
// Stage 1537: nested BFC roots are hard margin-collapse boundaries even
// when promoted through display:contents inside an overflow:clip container.
func TestLayoutOverflowClipPromotedBFCStopsOnlyItsAdjacentOuterEdge(t *testing.T) {
	tests := []struct {
		name string
		content string
		wantTopPositive, wantTopNegative float64
		wantBottomPositive, wantBottomNegative float64
	}{
		{
			name: "leading flow-root blocks top but trailing empty block reaches bottom",
			content: `<div class="contents"><div class="flow"></div></div>
				<div class="contents"><div class="empty"></div></div>`,
			wantTopPositive: 7, wantBottomPositive: 9, wantBottomNegative: -20,
		},
		{
			name: "trailing flow-root blocks bottom but leading empty block reaches top",
			content: `<div class="contents"><div class="empty"></div></div>
				<div class="contents"><div class="flow"></div></div>`,
			wantTopPositive: 30, wantBottomPositive: 9,
		},
		{
			name: "flow-root between empty siblings blocks neither outer edge",
			content: `<div class="contents"><div class="empty"></div></div>
				<div class="contents"><div class="flow"></div></div>
				<div class="contents"><div class="empty"></div></div>`,
			wantTopPositive: 30, wantBottomPositive: 9, wantBottomNegative: -20,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			source := `<html><head><style>
				html, body { margin: 0; }
				.clip { overflow: clip; margin-top: 7px; margin-bottom: 9px; }
				.contents { display: contents; }
				.flow { display: flow-root; height: 0; margin-top: 300px; margin-bottom: -300px; }
				.empty { height: 0; margin-top: 30px; margin-bottom: -20px; }
			</style></head><body><div class="clip">` + tc.content + `
			</div></body></html>`
			doc, err := parseDocument(strings.NewReader(source))
			if err != nil { t.Fatal(err) }
			boxes, err := doc.Layout(800, 600)
			if err != nil { t.Fatal(err) }
			body := boxes[0].Children[0]
			if len(body.Children) != 1 {
				t.Fatalf("clip boxes = %d, want 1", len(body.Children))
			}
			clip := body.Children[0]
			node := doc.QuerySelector(".clip").node
			rules := collectCSSRules(doc)
			top := emptyBlockTopMarginStrut(node, clip, rules)
			bottom := emptyBlockBottomMarginStrut(node, clip, rules)
			if top.positive != tc.wantTopPositive || top.negative != tc.wantTopNegative {
				t.Errorf("top edge extrema = (+%v,%v), want (+%v,%v)", top.positive, top.negative, tc.wantTopPositive, tc.wantTopNegative)
			}
			if bottom.positive != tc.wantBottomPositive || bottom.negative != tc.wantBottomNegative {
				t.Errorf("bottom edge extrema = (+%v,%v), want (+%v,%v)", bottom.positive, bottom.negative, tc.wantBottomPositive, tc.wantBottomNegative)
			}
		})
	}
}

func TestLayoutOverflowClipEdgeDiscoverySkipsHiddenAndWhitespaceButHonorsInline(t *testing.T) {
	tests := []struct {
		name string
		before, between, after string
		wantFirst, wantLast bool
		wantTopPositive, wantTopNegative float64
		wantBottomPositive, wantBottomNegative float64
	}{
		{
			name: "hidden siblings and whitespace do not block either edge",
			before: `<div class="hidden"></div>`,
			between: " \n\t <div class=\"hidden\"></div> ",
			after: `<div class="contents"><div class="hidden"></div></div>`,
			wantFirst: true, wantLast: true,
			wantTopPositive: 30, wantBottomPositive: 9, wantBottomNegative: -20,
		},
		{
			name: "leading inline blocks only top after hidden sibling",
			before: `<div class="hidden"></div><div class="contents">lead</div>`,
			between: `<div class="hidden"></div>`,
			wantLast: true,
			wantTopPositive: 7, wantBottomPositive: 9, wantBottomNegative: -20,
		},
		{
			name: "trailing inline blocks only bottom before hidden sibling",
			between: `<div class="hidden"></div>`,
			after: `<div class="contents"><span class="inline">tail</span></div><div class="hidden"></div>`,
			wantFirst: true,
			wantTopPositive: 30, wantBottomPositive: 9,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			source := `<html><head><style>
				html, body { margin: 0; }
				.clip { overflow: clip; margin-top: 7px; margin-bottom: 9px; }
				.contents { display: contents; }
				.hidden { display: none; margin-top: 500px; margin-bottom: -500px; }
				.inline { display: inline; }
				.first { height: 0; margin-top: 30px; margin-bottom: 60px; }
				.second { height: 0; margin-top: 40px; margin-bottom: -20px; }
			</style></head><body><div class="clip">` + tc.before + `
				<div class="contents"><div class="first"></div></div>
				` + tc.between + `
				<div class="contents"><div class="second"></div></div>
				` + tc.after + `
			</div></body></html>`
			doc, err := parseDocument(strings.NewReader(source))
			if err != nil { t.Fatal(err) }
			boxes, err := doc.Layout(800, 600)
			if err != nil { t.Fatal(err) }
			body := boxes[0].Children[0]
			if len(body.Children) != 1 || len(body.Children[0].Children) != 2 {
				t.Fatalf("clip should expose two block boxes, got body=%+v", body)
			}
			clip := body.Children[0]
			node := doc.QuerySelector(".clip").node
			rules := collectCSSRules(doc)
			first, last := firstInFlowBlockChild(node, rules), lastInFlowBlockChild(node, rules)
			if (first != nil) != tc.wantFirst || (last != nil) != tc.wantLast {
				t.Errorf("first/last in-flow block present = %t/%t, want %t/%t", first != nil, last != nil, tc.wantFirst, tc.wantLast)
			}
			top := emptyBlockTopMarginStrut(node, clip, rules)
			bottom := emptyBlockBottomMarginStrut(node, clip, rules)
			if top.positive != tc.wantTopPositive || top.negative != tc.wantTopNegative {
				t.Errorf("top edge extrema = (+%v,%v), want (+%v,%v)", top.positive, top.negative, tc.wantTopPositive, tc.wantTopNegative)
			}
			if bottom.positive != tc.wantBottomPositive || bottom.negative != tc.wantBottomNegative {
				t.Errorf("bottom edge extrema = (+%v,%v), want (+%v,%v)", bottom.positive, bottom.negative, tc.wantBottomPositive, tc.wantBottomNegative)
			}
		})
	}
}

func TestLayoutOverflowClipInterleavedInlineKeepsSiblingAndOuterStrutsSeparate(t *testing.T) {
	tests := []struct {
		name string
		separator string
	}{
		{
			name: "inline content between empty siblings",
			separator: `<div class="contents"><span class="inline">middle</span></div>`,
		},
		{
			name: "whitespace between empty siblings remains transparent",
			separator: "   \n\t   ",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			source := `<html><head><style>
				html, body { margin: 0; }
				.clip { overflow: clip; margin-top: 7px; margin-bottom: 9px; }
				.contents { display: contents; }
				.inline { display: inline; }
				.first { height: 0; margin-top: 30px; margin-bottom: 60px; }
				.second { height: 0; margin-top: 40px; margin-bottom: -20px; }
			</style></head><body><div class="clip">
				<div class="contents"><div class="first"></div></div>
				` + tc.separator + `
				<div class="contents"><div class="second"></div></div>
			</div></body></html>`
			doc, err := parseDocument(strings.NewReader(source))
			if err != nil { t.Fatal(err) }
			boxes, err := doc.Layout(800, 600)
			if err != nil { t.Fatal(err) }
			body := boxes[0].Children[0]
			if len(body.Children) != 1 || len(body.Children[0].Children) != 2 {
				t.Fatalf("clip should expose two block siblings, got body=%+v", body)
			}
			clip := body.Children[0]
			node := doc.QuerySelector(".clip").node
			rules := collectCSSRules(doc)
			first := firstInFlowBlockChild(node, rules)
			last := lastInFlowBlockChild(node, rules)
			if first == nil || last == nil || first == last {
				t.Fatalf("first/last block siblings = %p/%p, want distinct non-nil nodes", first, last)
			}
			top := emptyBlockTopMarginStrut(node, clip, rules)
			bottom := emptyBlockBottomMarginStrut(node, clip, rules)
			through := emptyBlockMarginStrut(node, clip, rules)
			if top.positive != 30 || top.negative != 0 {
				t.Errorf("clip top edge = (+%v,%v), want (+30,0)", top.positive, top.negative)
			}
			if bottom.positive != 9 || bottom.negative != -20 {
				t.Errorf("clip bottom edge = (+%v,%v), want (+9,-20)", bottom.positive, bottom.negative)
			}
			if through.positive != 30 || through.negative != -20 {
				t.Errorf("clip combined edge extrema = (+%v,%v), want (+30,-20)", through.positive, through.negative)
			}
		})
	}
}

func TestLayoutOverflowClipPromotedEmptySiblingMarginStrut(t *testing.T) {
	tests := []struct {
		name string
		overflowCSS string
		wantTopPositive, wantTopNegative float64
		wantBottomPositive, wantBottomNegative float64
		wantThroughPositive, wantThroughNegative float64
	}{
		{
			name: "clip merges promoted empty siblings",
			overflowCSS: "overflow: clip;",
			wantTopPositive: 30,
			wantBottomPositive: 9, wantBottomNegative: -20,
			wantThroughPositive: 30, wantThroughNegative: -20,
		},
		{
			name: "single-axis clip merges promoted empty siblings",
			overflowCSS: "overflow-x: clip; overflow-y: visible;",
			wantTopPositive: 30,
			wantBottomPositive: 9, wantBottomNegative: -20,
			wantThroughPositive: 30, wantThroughNegative: -20,
		},
		{
			name: "clip auto computes to hidden auto and contains siblings",
			overflowCSS: "overflow: clip auto;",
			wantTopPositive: 7,
			wantBottomPositive: 9,
			wantThroughPositive: 9,
		},
		{
			name: "clip scroll computes to hidden scroll and contains siblings",
			overflowCSS: "overflow-x: clip; overflow-y: scroll;",
			wantTopPositive: 7,
			wantBottomPositive: 9,
			wantThroughPositive: 9,
		},
		{
			name: "hidden contains promoted empty siblings",
			overflowCSS: "overflow: hidden;",
			wantTopPositive: 7,
			wantBottomPositive: 9,
			wantThroughPositive: 9,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			source := `<html><head><style>
				html, body { margin: 0; }
				.wrapper { ` + tt.overflowCSS + ` margin-top: 7px; margin-bottom: 9px; }
				.contents-one, .contents-two { display: contents; }
				.first { margin-top: 30px; margin-bottom: 60px; }
				.ignored { display: none; margin-top: 500px; margin-bottom: -500px; }
				.second { margin-top: 40px; margin-bottom: -20px; }
			</style></head><body>
				<div class="wrapper"><div class="contents-one"><div class="contents-two">
					<div class="first"></div><div class="ignored"></div><div class="second"></div>
				</div></div></div>
			</body></html>`
			doc, err := parseDocument(strings.NewReader(source))
			if err != nil { t.Fatal(err) }
			boxes, err := doc.Layout(800, 600)
			if err != nil { t.Fatal(err) }
			body := boxes[0].Children[0]
			if len(body.Children) != 1 {
				t.Fatalf("wrapper layout boxes = %d, want 1", len(body.Children))
			}
			wrapper := body.Children[0]
			rules := collectCSSRules(doc)
			node := doc.QuerySelector(".wrapper").node
			// Only the non-BFC clip cases expose the promoted siblings as
			// adjoining children of this wrapper. BFC cases intentionally stop
			// that promotion at the wrapper boundary.
			if overflowClipAllowsEmptyThrough(computeNodeStyle(node, rules)) && len(wrapper.Children) != 2 {
				t.Fatalf("promoted empty sibling boxes = %d, want 2", len(wrapper.Children))
			}
			top := emptyBlockTopMarginStrut(node, wrapper, rules)
			bottom := emptyBlockBottomMarginStrut(node, wrapper, rules)
			through := emptyBlockMarginStrut(node, wrapper, rules)
			if top.positive != tt.wantTopPositive || top.negative != tt.wantTopNegative {
				t.Errorf("promoted siblings top extrema = (+%v,%v), want (+%v,%v)", top.positive, top.negative, tt.wantTopPositive, tt.wantTopNegative)
			}
			if bottom.positive != tt.wantBottomPositive || bottom.negative != tt.wantBottomNegative {
				t.Errorf("promoted siblings bottom extrema = (+%v,%v), want (+%v,%v)", bottom.positive, bottom.negative, tt.wantBottomPositive, tt.wantBottomNegative)
			}
			if through.positive != tt.wantThroughPositive || through.negative != tt.wantThroughNegative {
				t.Errorf("promoted siblings through extrema = (+%v,%v), want (+%v,%v)", through.positive, through.negative, tt.wantThroughPositive, tt.wantThroughNegative)
			}
		})
	}
}


// Stage 1517 regression coverage: clip propagation and BFC detection must
// consume the same computed overflow axes after shorthand/longhand cascading.
func TestLayoutOverflowClipUsesComputedOverflowAxes(t *testing.T) {
	source := `<html><head><style>
		.clip { overflow: clip; }
		.clip-x { overflow-x: clip; overflow-y: visible; }
		.clip-with-hidden-axis { overflow: clip; overflow-y: hidden; }
		.clip-auto { overflow: clip auto; }
		.clip-scroll { overflow-x: clip; overflow-y: scroll; }
		.longhand-overrides-shorthand { overflow: hidden; overflow-x: clip; overflow-y: visible; }
	</style></head><body>
		<div class="clip"></div>
		<div class="clip-x"></div>
		<div class="clip-with-hidden-axis"></div>
		<div class="clip-auto"></div>
		<div class="clip-scroll"></div>
		<div class="longhand-overrides-shorthand"></div>
	</body></html>`
	doc, err := parseDocument(strings.NewReader(source))
	if err != nil { t.Fatal(err) }
	rules := collectCSSRules(doc)
	cases := []struct {
		selector string
		wantX, wantY string
		wantClipThrough, wantBFC bool
	}{
		{".clip", "clip", "clip", true, false},
		{".clip-x", "clip", "visible", true, false},
		{".clip-with-hidden-axis", "hidden", "hidden", false, true},
		{".clip-auto", "hidden", "auto", false, true},
		{".clip-scroll", "hidden", "scroll", false, true},
		{".longhand-overrides-shorthand", "clip", "visible", true, false},
	}
	for _, tc := range cases {
		t.Run(tc.selector, func(t *testing.T) {
			node := doc.QuerySelector(tc.selector).node
			if node == nil { t.Fatalf("selector %q did not match", tc.selector) }
			style := computeNodeStyle(node, rules)
			x, y := computedOverflowAxes(style)
			if x != tc.wantX || y != tc.wantY {
				t.Fatalf("computed overflow axes = (%q,%q), want (%q,%q)", x, y, tc.wantX, tc.wantY)
			}
			if got := overflowClipAllowsEmptyThrough(style); got != tc.wantClipThrough {
				t.Errorf("clip-through = %v, want %v", got, tc.wantClipThrough)
			}
			if got := establishesBlockFormattingContext(style); got != tc.wantBFC {
				t.Errorf("establishes BFC = %v, want %v", got, tc.wantBFC)
			}
		})
	}
}


// Stage 1528: repeated same-tag siblings remain associated with their exact
// DOM nodes after display:contents flattening and display:none filtering.
func TestLayoutEmptyMarginStrutsMatchRepeatedTagNodesAcrossDisplayContents(t *testing.T) {
	source := `<html><head><style>
		html, body { margin: 0; }
		.wrapper { overflow: clip; margin-top: 7px; margin-bottom: 9px; }
		.contents-one, .contents-two { display: contents; }
		.first { margin-top: 30px; margin-bottom: 60px; }
		.hidden { display: none; margin-top: 500px; margin-bottom: -500px; }
		.last { margin-top: 40px; margin-bottom: -20px; }
	</style></head><body>
		<div class="wrapper"><div class="contents-one"><div class="contents-two">
			<div class="first"></div><div class="hidden"></div><div class="last"></div>
		</div></div></div>
	</body></html>`
	doc, err := parseDocument(strings.NewReader(source))
	if err != nil {
		t.Fatal(err)
	}
	boxes, err := doc.Layout(800, 600)
	if err != nil {
		t.Fatal(err)
	}
	if len(boxes) != 1 || len(boxes[0].Children) != 1 {
		t.Fatalf("unexpected root/body layout structure: %+v", boxes)
	}
	bodyBox := boxes[0].Children[0]
	if len(bodyBox.Children) != 1 {
		t.Fatalf("body layout boxes = %d, want one wrapper", len(bodyBox.Children))
	}
	wrapperBox := bodyBox.Children[0]
	if len(wrapperBox.Children) != 2 {
		t.Fatalf("promoted in-flow sibling boxes = %d, want 2", len(wrapperBox.Children))
	}
	wrapperNode := doc.QuerySelector(".wrapper").node
	firstNode := doc.QuerySelector(".first").node
	lastNode := doc.QuerySelector(".last").node
	if wrapperNode == nil || firstNode == nil || lastNode == nil {
		t.Fatal("expected wrapper and both visible sibling nodes")
	}
	if !layoutBoxMatchesNode(wrapperBox.Children[0], firstNode) ||
		!layoutBoxMatchesNode(wrapperBox.Children[1], lastNode) {
		t.Fatalf("layout boxes do not preserve exact flattened DOM identity: first=%+v last=%+v",
			wrapperBox.Children[0], wrapperBox.Children[1])
	}
	rules := collectCSSRules(doc)
	top := emptyBlockTopMarginStrut(wrapperNode, wrapperBox, rules)
	bottom := emptyBlockBottomMarginStrut(wrapperNode, wrapperBox, rules)
	through := emptyBlockMarginStrut(wrapperNode, wrapperBox, rules)
	if top.positive != 30 || top.negative != 0 {
		t.Errorf("top edge extrema = (+%v,%v), want (+30,0)", top.positive, top.negative)
	}
	if bottom.positive != 9 || bottom.negative != -20 {
		t.Errorf("bottom edge extrema = (+%v,%v), want (+9,-20)", bottom.positive, bottom.negative)
	}
	if through.positive != 30 || through.negative != -20 {
		t.Errorf("through extrema = (+%v,%v), want (+30,-20)", through.positive, through.negative)
	}
}


// Stage 1538: descendant margins inside a promoted nested BFC must not leak into overflow:clip outer-edge struts.
func TestLayoutOverflowClipNestedBFCContainsDescendantMarginExtrema(t *testing.T) {
	tests := []struct {
		name string
		childTop, childBottom string
	}{
		{name: "large positive and negative descendant margins", childTop: "400px", childBottom: "-500px"},
		{name: "reversed signed descendant margins", childTop: "-400px", childBottom: "500px"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			source := `<html><head><style>
				html, body { margin: 0; }
				.clip { overflow: clip; margin-top: 7px; margin-bottom: 9px; }
				.contents-one, .contents-two { display: contents; }
				.flow { display: flow-root; height: 10px; margin-top: 30px; margin-bottom: -20px; }
				.child { height: 1px; margin-top: ` + tc.childTop + `; margin-bottom: ` + tc.childBottom + `; }
			</style></head><body>
				<div class="clip"><div class="contents-one"><div class="contents-two">
					<div class="flow"><div class="child"></div></div>
				</div></div></div>
			</body></html>`
			doc, err := parseDocument(strings.NewReader(source))
			if err != nil {
				t.Fatal(err)
			}
			boxes, err := doc.Layout(800, 600)
			if err != nil {
				t.Fatal(err)
			}
			if len(boxes) != 1 || len(boxes[0].Children) != 1 || len(boxes[0].Children[0].Children) != 1 {
				t.Fatalf("unexpected root/body/clip layout structure: %+v", boxes)
			}
			clip := boxes[0].Children[0].Children[0]
			if len(clip.Children) != 1 {
				t.Fatalf("clip should expose exactly one promoted BFC box, got %d", len(clip.Children))
			}
			clipNode := doc.QuerySelector(".clip").node
			rules := collectCSSRules(doc)
			top := emptyBlockTopMarginStrut(clipNode, clip, rules)
			bottom := emptyBlockBottomMarginStrut(clipNode, clip, rules)
			if top.positive != 7 || top.negative != 0 {
				t.Errorf("clip top-edge extrema = (+%v,%v), want (+7,0)", top.positive, top.negative)
			}
			if bottom.positive != 9 || bottom.negative != 0 {
				t.Errorf("clip bottom-edge extrema = (+%v,%v), want (+9,0)", bottom.positive, bottom.negative)
			}
		})
	}
}


// Stage 1539: an overflow:clip through-strut remains internal to its ancestor BFC.
func TestLayoutParentBFCContainsNestedOverflowClipThroughStrut(t *testing.T) {
	source := `<html><head><style>
		html, body { margin: 0; }
		.parent { display: flow-root; margin-top: 11px; margin-bottom: 13px; }
		.clip { overflow: clip; margin-top: 17px; margin-bottom: 19px; }
		.empty { height: 0; margin-top: 30px; margin-bottom: -20px; }
	</style></head><body>
		<div class="parent"><div class="clip"><div class="empty"></div></div></div>
		<div class="next" style="height:5px"></div>
	</body></html>`
	doc, err := parseDocument(strings.NewReader(source))
	if err != nil {
		t.Fatal(err)
	}
	boxes, err := doc.Layout(800, 600)
	if err != nil {
		t.Fatal(err)
	}
	body := boxes[0].Children[0]
	if len(body.Children) != 2 {
		t.Fatalf("body children = %d, want parent and following sibling", len(body.Children))
	}
	parent, next := body.Children[0], body.Children[1]
	if len(parent.Children) != 1 || len(parent.Children[0].Children) != 1 {
		t.Fatalf("unexpected parent/clip/empty layout structure: %+v", parent)
	}
	clip := parent.Children[0]
	if clip.Content.Height != 0 || clip.Children[0].Content.Height != 0 {
		t.Fatalf("clip/empty heights = %v/%v, want 0/0", clip.Content.Height, clip.Children[0].Content.Height)
	}
	rules := collectCSSRules(doc)
	parentNode := doc.QuerySelector(".parent").node
	clipNode := doc.QuerySelector(".clip").node
	parentTop := emptyBlockTopMarginStrut(parentNode, parent, rules)
	parentBottom := emptyBlockBottomMarginStrut(parentNode, parent, rules)
	clipThrough := emptyBlockMarginStrut(clipNode, clip, rules)
	if parentTop.positive != 11 || parentTop.negative != 0 {
		t.Errorf("parent BFC top edge = (+%v,%v), want (+11,0)", parentTop.positive, parentTop.negative)
	}
	if parentBottom.positive != 13 || parentBottom.negative != 0 {
		t.Errorf("parent BFC bottom edge = (+%v,%v), want (+13,0)", parentBottom.positive, parentBottom.negative)
	}
	if clipThrough.positive != 30 || clipThrough.negative != -20 {
		t.Errorf("nested clip through-strut = (+%v,%v), want (+30,-20)", clipThrough.positive, clipThrough.negative)
	}
	wantNextY := parent.Content.Y + parent.Content.Height + parent.MarginBottom
	if next.Content.Y != wantNextY {
		t.Errorf("following sibling Y = %v, want %v; nested clip strut must remain contained by parent BFC", next.Content.Y, wantNextY)
	}
}



// Stage 1540: a nested overflow:clip through-strut stays inside an ancestor
// BFC when the clip box is promoted through multiple display:contents wrappers.
func TestLayoutParentBFCContainsPromotedNestedOverflowClipThroughStrut(t *testing.T) {
	source := `<html><head><style>
		html, body { margin: 0; }
		.parent { display: flow-root; margin-top: 11px; margin-bottom: 13px; }
		.contents-one, .contents-two { display: contents; }
		.clip { overflow: clip; margin-top: 17px; margin-bottom: 19px; }
		.empty { height: 0; margin-top: 30px; margin-bottom: -20px; }
	</style></head><body>
		<div class="parent"><div class="contents-one"><div class="contents-two">
			<div class="clip"><div class="empty"></div></div>
		</div></div></div>
	</body></html>`
	doc, err := parseDocument(strings.NewReader(source))
	if err != nil { t.Fatal(err) }
	boxes, err := doc.Layout(800, 600)
	if err != nil { t.Fatal(err) }
	if len(boxes) != 1 || len(boxes[0].Children) != 1 || len(boxes[0].Children[0].Children) != 1 {
		t.Fatalf("unexpected root/body/parent layout structure: %+v", boxes)
	}
	parent := boxes[0].Children[0].Children[0]
	if len(parent.Children) != 1 || len(parent.Children[0].Children) != 1 {
		t.Fatalf("unexpected promoted parent/clip/empty structure: %+v", parent)
	}
	parentNode := doc.QuerySelector(".parent").node
	clipNode := doc.QuerySelector(".clip").node
	if parentNode == nil || clipNode == nil || !layoutBoxMatchesNode(parent.Children[0], clipNode) {
		t.Fatal("promoted clip layout box does not retain its source DOM node")
	}
	rules := collectCSSRules(doc)
	parentTop := emptyBlockTopMarginStrut(parentNode, parent, rules)
	parentBottom := emptyBlockBottomMarginStrut(parentNode, parent, rules)
	clipThrough := emptyBlockMarginStrut(clipNode, parent.Children[0], rules)
	if parentTop.positive != 11 || parentTop.negative != 0 {
		t.Errorf("ancestor BFC top edge = (+%v,%v), want (+11,0)", parentTop.positive, parentTop.negative)
	}
	if parentBottom.positive != 13 || parentBottom.negative != 0 {
		t.Errorf("ancestor BFC bottom edge = (+%v,%v), want (+13,0)", parentBottom.positive, parentBottom.negative)
	}
	if clipThrough.positive != 30 || clipThrough.negative != -20 {
		t.Errorf("promoted nested clip through-strut = (+%v,%v), want (+30,-20)", clipThrough.positive, clipThrough.negative)
	}
}


// Stage 1541: a promoted overflow:clip remains a distinct sibling boundary;
// its descendant through-strut must not merge into adjacent empty siblings.
func TestLayoutParentBFCKeepsPromotedOverflowClipSiblingStrutsSeparate(t *testing.T) {
	source := `<html><head><style>
		html, body { margin: 0; }
		.parent { display: flow-root; margin-top: 11px; margin-bottom: 13px; }
		.contents-one, .contents-two { display: contents; }
		.first { height: 0; margin-top: 30px; margin-bottom: -12px; }
		.clip { overflow: clip; margin-top: 17px; margin-bottom: 19px; }
		.descendant { height: 0; margin-top: 40px; margin-bottom: -30px; }
		.last { height: 0; margin-top: 25px; margin-bottom: -8px; }
	</style></head><body>
		<div class="parent">
			<div class="contents-one">
				<div class="first"></div>
				<div class="contents-two"><div class="clip"><div class="descendant"></div></div></div>
				<div class="contents-two"><div class="last"></div></div>
			</div>
		</div>
	</body></html>`
	doc, err := parseDocument(strings.NewReader(source))
	if err != nil { t.Fatal(err) }
	boxes, err := doc.Layout(800, 600)
	if err != nil { t.Fatal(err) }
	if len(boxes) != 1 || len(boxes[0].Children) != 1 || len(boxes[0].Children[0].Children) != 1 {
		t.Fatalf("unexpected root/body/parent layout structure: %+v", boxes)
	}
	parent := boxes[0].Children[0].Children[0]
	if len(parent.Children) != 3 || len(parent.Children[1].Children) != 1 {
		t.Fatalf("promoted parent children = %+v, want first/clip/last with one clip descendant", parent.Children)
	}
	parentNode := doc.QuerySelector(".parent").node
	firstNode := doc.QuerySelector(".first").node
	clipNode := doc.QuerySelector(".clip").node
	lastNode := doc.QuerySelector(".last").node
	if parentNode == nil || firstNode == nil || clipNode == nil || lastNode == nil {
		t.Fatal("expected all source nodes to exist")
	}
	if !layoutBoxMatchesNode(parent.Children[0], firstNode) ||
		!layoutBoxMatchesNode(parent.Children[1], clipNode) ||
		!layoutBoxMatchesNode(parent.Children[2], lastNode) {
		t.Fatal("promoted sibling boxes do not retain their exact source DOM nodes")
	}
	rules := collectCSSRules(doc)
	parentTop := emptyBlockTopMarginStrut(parentNode, parent, rules)
	parentBottom := emptyBlockBottomMarginStrut(parentNode, parent, rules)
	if parentTop.positive != 11 || parentTop.negative != 0 {
		t.Errorf("ancestor BFC top edge = (+%v,%v), want (+11,0)", parentTop.positive, parentTop.negative)
	}
	if parentBottom.positive != 13 || parentBottom.negative != 0 {
		t.Errorf("ancestor BFC bottom edge = (+%v,%v), want (+13,0)", parentBottom.positive, parentBottom.negative)
	}
	firstStrut := emptyBlockMarginStrut(firstNode, parent.Children[0], rules)
	if firstStrut.positive != 30 || firstStrut.negative != -12 {
		t.Errorf("first sibling strut = (+%v,%v), want (+30,-12)", firstStrut.positive, firstStrut.negative)
	}
	clipStrut := emptyBlockMarginStrut(clipNode, parent.Children[1], rules)
	if clipStrut.positive != 40 || clipStrut.negative != -30 {
		t.Errorf("promoted clip through-strut = (+%v,%v), want (+40,-30)", clipStrut.positive, clipStrut.negative)
	}
	lastStrut := emptyBlockMarginStrut(lastNode, parent.Children[2], rules)
	if lastStrut.positive != 25 || lastStrut.negative != -8 {
		t.Errorf("last sibling strut = (+%v,%v), want (+25,-8)", lastStrut.positive, lastStrut.negative)
	}
}


// Stage 1542: promoted overflow:clip participates in adjacent sibling margin
// collapse by its own edges, while its non-empty child remains inside it.
func TestLayoutPromotedOverflowClipSiblingMarginCollapseUsesClipEdges(t *testing.T) {
	source := `<html><head><style>
		html, body { margin: 0; }
		.parent { display: flow-root; }
		.contents-one, .contents-two { display: contents; }
		.first { height: 10px; margin-bottom: 30px; }
		.clip { overflow: clip; margin-top: 17px; margin-bottom: 19px; }
		.child { height: 10px; }
		.last { height: 10px; margin-top: 25px; }
	</style></head><body>
		<div class="parent"><div class="contents-one">
			<div class="first"></div>
			<div class="contents-two"><div class="clip"><div class="child"></div></div></div>
			<div class="contents-two"><div class="last"></div></div>
		</div></div>
	</body></html>`
	doc, err := parseDocument(strings.NewReader(source))
	if err != nil { t.Fatal(err) }
	boxes, err := doc.Layout(800, 600)
	if err != nil { t.Fatal(err) }
	if len(boxes) != 1 || len(boxes[0].Children) != 1 || len(boxes[0].Children[0].Children) != 1 {
		t.Fatalf("unexpected root/body/parent structure: %+v", boxes)
	}
	parent := boxes[0].Children[0].Children[0]
	if len(parent.Children) != 3 || len(parent.Children[1].Children) != 1 {
		t.Fatalf("promoted children = %+v, want first/clip/last", parent.Children)
	}
	first, clip, last := parent.Children[0], parent.Children[1], parent.Children[2]
	if first.Content.Height != 10 || clip.Content.Height != 10 || last.Content.Height != 10 {
		t.Fatalf("sibling heights = %v/%v/%v, want 10/10/10", first.Content.Height, clip.Content.Height, last.Content.Height)
	}
	if len(clip.Children) != 1 || clip.Children[0].Content.Height != 10 {
		t.Fatalf("clip child structure/height = %+v, want one 10px child", clip.Children)
	}
	if got := clip.Content.Y - (first.Content.Y + first.Content.Height); got != 30 {
		t.Errorf("first-to-clip gap = %v, want 30px (max of adjacent 30px and 17px margins)", got)
	}
	if got := last.Content.Y - (clip.Content.Y + clip.Content.Height); got != 25 {
		t.Errorf("clip-to-last gap = %v, want 25px (max of adjacent 19px and 25px margins)", got)
	}
	if got := parent.Content.Height; got != 85 {
		t.Errorf("parent BFC content height = %v, want 85px including sibling gaps", got)
	}
}


// Stage 1543: mixed-sign adjacent margins collapse across a promoted
// overflow:clip using the greatest positive and most negative contributions.
func TestLayoutPromotedOverflowClipSiblingMixedSignMarginGeometry(t *testing.T) {
	source := `<html><head><style>
		html, body { margin: 0; }
		.parent { display: flow-root; }
		.contents-one, .contents-two { display: contents; }
		.first { height: 10px; margin-bottom: -12px; }
		.clip { overflow: clip; margin-top: 17px; margin-bottom: -19px; }
		.child { height: 10px; }
		.last { height: 10px; margin-top: 25px; }
	</style></head><body>
		<div class="parent"><div class="contents-one">
			<div class="first"></div>
			<div class="contents-two"><div class="clip"><div class="child"></div></div></div>
			<div class="contents-two"><div class="last"></div></div>
		</div></div>
	</body></html>`
	doc, err := parseDocument(strings.NewReader(source))
	if err != nil { t.Fatal(err) }
	boxes, err := doc.Layout(800, 600)
	if err != nil { t.Fatal(err) }
	if len(boxes) != 1 || len(boxes[0].Children) != 1 || len(boxes[0].Children[0].Children) != 1 {
		t.Fatalf("unexpected root/body/parent structure: %+v", boxes)
	}
	parent := boxes[0].Children[0].Children[0]
	if len(parent.Children) != 3 || len(parent.Children[1].Children) != 1 {
		t.Fatalf("promoted children = %+v, want first/clip/last", parent.Children)
	}
	first, clip, last := parent.Children[0], parent.Children[1], parent.Children[2]
	if first.Content.Height != 10 || clip.Content.Height != 10 || last.Content.Height != 10 {
		t.Fatalf("sibling heights = %v/%v/%v, want 10/10/10", first.Content.Height, clip.Content.Height, last.Content.Height)
	}
	if got := clip.Content.Y - (first.Content.Y + first.Content.Height); got != 5 {
		t.Errorf("first-to-clip mixed-sign gap = %v, want 5px (17 + -12)", got)
	}
	if got := last.Content.Y - (clip.Content.Y + clip.Content.Height); got != 6 {
		t.Errorf("clip-to-last mixed-sign gap = %v, want 6px (25 + -19)", got)
	}
	if got := parent.Content.Height; got != 41 {
		t.Errorf("parent BFC content height = %v, want 41px including mixed-sign sibling gaps", got)
	}
}


// Stage 1544: consecutive promoted overflow:clip siblings must each retain
// their own child layout while adjacent outer margins collapse pairwise.
func TestLayoutConsecutivePromotedOverflowClipSiblingMarginGeometry(t *testing.T) {
	source := `<html><head><style>
		html, body { margin: 0; }
		.parent { display: flow-root; }
		.contents-one, .contents-two { display: contents; }
		.first { height: 10px; margin-bottom: 14px; }
		.clip-one { overflow: clip; margin-top: 22px; margin-bottom: 14px; }
		.clip-two { overflow: clip; margin-top: 22px; margin-bottom: -9px; }
		.child { height: 10px; }
		.last { height: 10px; margin-top: 18px; }
	</style></head><body>
		<div class="parent"><div class="contents-one">
			<div class="first"></div>
			<div class="contents-two"><div class="clip-one"><div class="child"></div></div></div>
			<div class="contents-two"><div class="clip-two"><div class="child"></div></div></div>
			<div class="last"></div>
		</div></div>
	</body></html>`
	doc, err := parseDocument(strings.NewReader(source))
	if err != nil { t.Fatal(err) }
	boxes, err := doc.Layout(800, 600)
	if err != nil { t.Fatal(err) }
	if len(boxes) != 1 || len(boxes[0].Children) != 1 || len(boxes[0].Children[0].Children) != 1 {
		t.Fatalf("unexpected root/body/parent structure: %+v", boxes)
	}
	parent := boxes[0].Children[0].Children[0]
	if len(parent.Children) != 4 {
		t.Fatalf("promoted child count = %d, want four siblings", len(parent.Children))
	}
	first, clipOne, clipTwo, last := parent.Children[0], parent.Children[1], parent.Children[2], parent.Children[3]
	for i, clip := range []*LayoutBox{clipOne, clipTwo} {
		if len(clip.Children) != 1 || clip.Children[0].Content.Height != 10 {
			t.Errorf("clip %d child structure/height = %+v, want one 10px child", i+1, clip.Children)
		}
		if clip.Content.Height != 10 {
			t.Errorf("clip %d content height = %v, want 10px", i+1, clip.Content.Height)
		}
	}
	if got := clipOne.Content.Y - (first.Content.Y + first.Content.Height); got != 22 {
		t.Errorf("first-to-clip-one gap = %v, want 22px", got)
	}
	if got := clipTwo.Content.Y - (clipOne.Content.Y + clipOne.Content.Height); got != 22 {
		t.Errorf("clip-one-to-clip-two gap = %v, want 22px", got)
	}
	if got := last.Content.Y - (clipTwo.Content.Y + clipTwo.Content.Height); got != 9 {
		t.Errorf("clip-two-to-last mixed-sign gap = %v, want 9px (18 + -9)", got)
	}
	if got := parent.Content.Height; got != 93 {
		t.Errorf("parent BFC content height = %v, want 93px including all sibling gaps", got)
	}
}


// Stage 1552: display:none nodes inside nested display:contents wrappers do not
// perturb promoted overflow:clip sibling margin geometry.
func TestLayoutPromotedOverflowClipSiblingGeometryIgnoresHiddenContents(t *testing.T) {
	source := `<html><head><style>
		html, body { margin: 0; }
		.parent { display: flow-root; }
		.contents-one, .contents-two { display: contents; }
		.first { height: 10px; margin-bottom: -12px; }
		.clip { overflow: clip; margin-top: 17px; margin-bottom: -19px; }
		.child { height: 10px; }
		.last { height: 10px; margin-top: 25px; }
		.hidden { display: none; margin-top: 900px; margin-bottom: -800px; }
	</style></head><body>
		<div class="parent"><div class="contents-one">
			<div class="first"></div>
			<div class="hidden"></div>
			<div class="contents-two"><div class="clip"><div class="child"></div></div></div>
			<div class="contents-two"><div class="hidden"></div><div class="last"></div></div>
		</div></div>
	</body></html>`
	doc, err := parseDocument(strings.NewReader(source))
	if err != nil { t.Fatal(err) }
	boxes, err := doc.Layout(800, 600)
	if err != nil { t.Fatal(err) }
	if len(boxes) != 1 || len(boxes[0].Children) != 1 || len(boxes[0].Children[0].Children) != 1 {
		t.Fatalf("unexpected root/body/parent structure: %+v", boxes)
	}
	parent := boxes[0].Children[0].Children[0]
	if len(parent.Children) != 3 {
		t.Fatalf("promoted children = %d, want first/clip/last only", len(parent.Children))
	}
	first, clip, last := parent.Children[0], parent.Children[1], parent.Children[2]
	if !layoutBoxMatchesNode(first, doc.QuerySelector(".first").node) ||
		!layoutBoxMatchesNode(clip, doc.QuerySelector(".clip").node) ||
		!layoutBoxMatchesNode(last, doc.QuerySelector(".last").node) {
		t.Fatal("promoted layout boxes do not match first/clip/last source nodes")
	}
	if len(clip.Children) != 1 || !layoutBoxMatchesNode(clip.Children[0], doc.QuerySelector(".child").node) {
		t.Fatalf("clip child mapping = %+v, want its .child source node", clip.Children)
	}
	if got := clip.Content.Y - (first.Content.Y + first.Content.Height); got != 5 {
		t.Errorf("first-to-clip gap = %v, want 5px; hidden margins must not affect collapse of +17/-12", got)
	}
	if got := last.Content.Y - (clip.Content.Y + clip.Content.Height); got != 6 {
		t.Errorf("clip-to-last gap = %v, want 6px; hidden margins must not affect collapse of +25/-19", got)
	}
	if parent.Content.Height != 41 {
		t.Errorf("parent BFC content height = %v, want 41px", parent.Content.Height)
	}
}

// Stage 1545: a clip containing multiple empty siblings exposes only its
// first/last outer-edge margins; interior sibling margins stay internal.
func TestLayoutOverflowClipMultipleEmptyChildrenKeepInteriorMarginsInternal(t *testing.T) {
	source := `<html><head><style>
		html, body { margin: 0; }
		.parent { display: flow-root; }
		.contents { display: contents; }
		.clip { overflow: clip; margin-top: 5px; margin-bottom: 6px; }
		.first { height: 0; margin-top: -11px; margin-bottom: 100px; }
		.second { height: 0; margin-top: 90px; margin-bottom: -23px; }
	</style></head><body>
		<div class="parent"><div class="contents">
			<div class="clip"><div class="first"></div><div class="second"></div></div>
		</div></div>
	</body></html>`
	doc, err := parseDocument(strings.NewReader(source))
	if err != nil { t.Fatal(err) }
	boxes, err := doc.Layout(800, 600)
	if err != nil { t.Fatal(err) }
	if len(boxes) != 1 || len(boxes[0].Children) != 1 || len(boxes[0].Children[0].Children) != 1 {
		t.Fatalf("unexpected root/body/parent structure: %+v", boxes)
	}
	parent := boxes[0].Children[0].Children[0]
	if len(parent.Children) != 1 || len(parent.Children[0].Children) != 2 {
		t.Fatalf("parent/clip child structure = %+v, want one clip with two empty children", parent.Children)
	}
	parentNode := doc.QuerySelector(".parent").node
	clipNode := doc.QuerySelector(".clip").node
	if parentNode == nil || clipNode == nil {
		t.Fatal("expected parent and clip source nodes")
	}
	if !layoutBoxMatchesNode(parent.Children[0], clipNode) {
		t.Fatal("clip layout box does not match its source DOM node")
	}
	rules := collectCSSRules(doc)
	clipBox := parent.Children[0]
	clipTop := emptyBlockTopMarginStrut(clipNode, clipBox, rules)
	if clipTop.positive != 5 || clipTop.negative != -11 {
		t.Errorf("clip top-edge strut = (+%v,%v), want (+5,-11); interior +100/+90 margins must not escape", clipTop.positive, clipTop.negative)
	}
	clipBottom := emptyBlockBottomMarginStrut(clipNode, clipBox, rules)
	if clipBottom.positive != 6 || clipBottom.negative != -23 {
		t.Errorf("clip bottom-edge strut = (+%v,%v), want (+6,-23); interior +100/+90 margins must not escape", clipBottom.positive, clipBottom.negative)
	}
	through := emptyBlockMarginStrut(clipNode, clipBox, rules)
	if through.positive != 6 || through.negative != -23 {
		t.Errorf("clip combined outer-edge strut = (+%v,%v), want (+6,-23)", through.positive, through.negative)
	}
	// The ancestor is a flow-root BFC: descendant clip margins must stop here.
	parentTop := emptyBlockTopMarginStrut(parentNode, parent, rules)
	parentBottom := emptyBlockBottomMarginStrut(parentNode, parent, rules)
	if parentTop.positive != 0 || parentTop.negative != 0 {
		t.Errorf("parent BFC top-edge strut = (+%v,%v), want (0,0)", parentTop.positive, parentTop.negative)
	}
	if parentBottom.positive != 0 || parentBottom.negative != 0 {
		t.Errorf("parent BFC bottom-edge strut = (+%v,%v), want (0,0); clip descendants must not cross BFC boundary", parentBottom.positive, parentBottom.negative)
	}
}

// Stage 1547: multiple empty clip-edge descendants promoted through nested display:contents wrappers.
func TestLayoutOverflowClipMultipleEmptyChildrenAcrossNestedDisplayContents(t *testing.T) {
	source := `<html><head><style>
		html, body { margin: 0; }
		.parent { display: flow-root; }
		.clip { overflow: clip; margin-top: 5px; margin-bottom: 6px; }
		.contents-one, .contents-two, .contents-three { display: contents; }
		.first { height: 0; margin-top: -11px; margin-bottom: 100px; }
		.hidden { display: none; margin-top: 700px; margin-bottom: -700px; }
		.second { height: 0; margin-top: 90px; margin-bottom: -23px; }
	</style></head><body>
		<div class="parent"><div class="clip">
			<div class="contents-one"><div class="first"></div>
				<div class="hidden"></div>
				<div class="contents-two"><div class="contents-three"><div class="second"></div></div></div>
			</div>
		</div></div>
	</body></html>`
	doc, err := parseDocument(strings.NewReader(source))
	if err != nil { t.Fatal(err) }
	boxes, err := doc.Layout(800, 600)
	if err != nil { t.Fatal(err) }
	if len(boxes) != 1 || len(boxes[0].Children) != 1 || len(boxes[0].Children[0].Children) != 1 {
		t.Fatalf("unexpected root/body/parent layout structure: %+v", boxes)
	}
	parent := boxes[0].Children[0].Children[0]
	if len(parent.Children) != 1 || len(parent.Children[0].Children) != 2 {
		t.Fatalf("clip promoted children = %+v, want first and last empty blocks only", parent.Children)
	}
	parentNode := doc.QuerySelector(".parent").node
	clipNode := doc.QuerySelector(".clip").node
	firstNode := doc.QuerySelector(".first").node
	secondNode := doc.QuerySelector(".second").node
	if parentNode == nil || clipNode == nil || firstNode == nil || secondNode == nil {
		t.Fatal("expected parent, clip, first, and second source nodes")
	}
	clipBox := parent.Children[0]
	if !layoutBoxMatchesNode(clipBox.Children[0], firstNode) || !layoutBoxMatchesNode(clipBox.Children[1], secondNode) {
		t.Fatal("flattened layout children do not match the first and last visible source nodes")
	}
	rules := collectCSSRules(doc)
	top := emptyBlockTopMarginStrut(clipNode, clipBox, rules)
	bottom := emptyBlockBottomMarginStrut(clipNode, clipBox, rules)
	through := emptyBlockMarginStrut(clipNode, clipBox, rules)
	if top.positive != 5 || top.negative != -11 {
		t.Errorf("nested-contents clip top edge = (+%v,%v), want (+5,-11); interior sibling margins must not escape", top.positive, top.negative)
	}
	if bottom.positive != 6 || bottom.negative != -23 {
		t.Errorf("nested-contents clip bottom edge = (+%v,%v), want (+6,-23); interior sibling margins must not escape", bottom.positive, bottom.negative)
	}
	if through.positive != 6 || through.negative != -23 {
		t.Errorf("nested-contents clip through extrema = (+%v,%v), want (+6,-23)", through.positive, through.negative)
	}
	parentTop := emptyBlockTopMarginStrut(parentNode, parent, rules)
	parentBottom := emptyBlockBottomMarginStrut(parentNode, parent, rules)
	if parentTop.positive != 0 || parentTop.negative != 0 {
		t.Errorf("ancestor BFC top edge = (+%v,%v), want (0,0)", parentTop.positive, parentTop.negative)
	}
	if parentBottom.positive != 0 || parentBottom.negative != 0 {
		t.Errorf("ancestor BFC bottom edge = (+%v,%v), want (0,0)", parentBottom.positive, parentBottom.negative)
	}
}



// Stage 1554: each visible sibling pair in a multi-child overflow:clip
// maintains its own adjoining margin strut after display:contents flattening.
func TestLayoutOverflowClipThreeChildSiblingMarginsRemainPairwise(t *testing.T) {
	source := `<html><head><style>
		html, body { margin: 0; }
		.parent { display: flow-root; }
		.clip { overflow: clip; }
		.contents-one, .contents-two { display: contents; }
		.first, .second, .third { height: 10px; }
		.first { margin-bottom: -12px; }
		.second { margin-top: 25px; margin-bottom: 40px; }
		.third { margin-top: -5px; }
		.hidden { display: none; margin-top: 900px; margin-bottom: -800px; }
	</style></head><body>
		<div class="parent"><div class="clip">
			<div class="contents-one">
				<div class="hidden before"></div>
				<div class="first"></div>
				<div class="contents-two">
					<div class="hidden between-one"></div>
					<div class="second"></div>
					<div class="hidden between-two"></div>
					<div class="third"></div>
				</div>
				<div class="hidden after"></div>
			</div>
		</div></div>
	</body></html>`
	doc, err := parseDocument(strings.NewReader(source))
	if err != nil {
		t.Fatal(err)
	}
	boxes, err := doc.Layout(800, 600)
	if err != nil {
		t.Fatal(err)
	}
	if len(boxes) != 1 || len(boxes[0].Children) != 1 || len(boxes[0].Children[0].Children) != 1 {
		t.Fatalf("unexpected root/body/parent layout structure: %+v", boxes)
	}
	parent := boxes[0].Children[0].Children[0]
	if len(parent.Children) != 1 || len(parent.Children[0].Children) != 3 {
		t.Fatalf("clip promoted children = %+v, want first, second, and third only", parent.Children)
	}
	clip := parent.Children[0]
	selectors := []string{".first", ".second", ".third"}
	for i, selector := range selectors {
		node := doc.QuerySelector(selector)
		if node == nil || node.node == nil {
			t.Fatalf("missing source node for %s", selector)
		}
		if !layoutBoxMatchesNode(clip.Children[i], node.node) {
			t.Errorf("clip child %d does not match source node %s", i, selector)
		}
	}
	first, second, third := clip.Children[0], clip.Children[1], clip.Children[2]
	if got := second.Content.Y - (first.Content.Y + first.Content.Height); got != 13 {
		t.Errorf("first/second sibling gap = %v, want 13px from +25/-12", got)
	}
	if got := third.Content.Y - (second.Content.Y + second.Content.Height); got != 35 {
		t.Errorf("second/third sibling gap = %v, want 35px from +40/-5; prior sibling margins must not leak", got)
	}
	if clip.Content.Height != 78 {
		t.Errorf("clip content height = %v, want 78px (10 + 13 + 10 + 35 + 10)", clip.Content.Height)
	}
}


// Stage 1555: three empty clip children keep interior margin extrema internal.
func TestLayoutOverflowClipThreeEmptyChildrenKeepInteriorMarginsInternal(t *testing.T) {
	source := `<html><head><style>
		html, body { margin: 0; }
		.parent { display: flow-root; }
		.clip { overflow: clip; margin-top: 5px; margin-bottom: 6px; }
		.contents-one, .contents-two { display: contents; }
		.first { height: 0; margin-top: -11px; margin-bottom: 100px; }
		.middle { height: 0; margin-top: 90px; margin-bottom: -130px; }
		.last { height: 0; margin-top: 80px; margin-bottom: -23px; }
		.hidden { display: none; margin-top: 700px; margin-bottom: -700px; }
	</style></head><body>
		<div class="parent"><div class="clip">
			<div class="contents-one">
				<div class="hidden before"></div>
				<div class="first"></div>
				<div class="contents-two">
					<div class="hidden between-one"></div>
					<div class="middle"></div>
					<div class="hidden between-two"></div>
					<div class="last"></div>
				</div>
				<div class="hidden after"></div>
			</div>
		</div></div>
	</body></html>`
	doc, err := parseDocument(strings.NewReader(source))
	if err != nil {
		t.Fatal(err)
	}
	boxes, err := doc.Layout(800, 600)
	if err != nil {
		t.Fatal(err)
	}
	if len(boxes) != 1 || len(boxes[0].Children) != 1 || len(boxes[0].Children[0].Children) != 1 {
		t.Fatalf("unexpected root/body/parent structure: %+v", boxes)
	}
	parent := boxes[0].Children[0].Children[0]
	if len(parent.Children) != 1 || len(parent.Children[0].Children) != 3 {
		t.Fatalf("clip children = %+v, want three visible empty blocks", parent.Children)
	}
	clipNode := doc.QuerySelector(".clip").node
	if clipNode == nil || !layoutBoxMatchesNode(parent.Children[0], clipNode) {
		t.Fatal("clip layout box does not match its source DOM node")
	}
	for i, selector := range []string{".first", ".middle", ".last"} {
		node := doc.QuerySelector(selector)
		if node == nil || node.node == nil || !layoutBoxMatchesNode(parent.Children[0].Children[i], node.node) {
			t.Errorf("clip child %d does not match source node %s", i, selector)
		}
	}
	rules := collectCSSRules(doc)
	clipBox := parent.Children[0]
	top := emptyBlockTopMarginStrut(clipNode, clipBox, rules)
	bottom := emptyBlockBottomMarginStrut(clipNode, clipBox, rules)
	through := emptyBlockMarginStrut(clipNode, clipBox, rules)
	if top.positive != 5 || top.negative != -11 {
		t.Errorf("three-empty clip top edge = (+%v,%v), want (+5,-11); interior margins must not escape", top.positive, top.negative)
	}
	if bottom.positive != 6 || bottom.negative != -23 {
		t.Errorf("three-empty clip bottom edge = (+%v,%v), want (+6,-23); interior margins must not escape", bottom.positive, bottom.negative)
	}
	if through.positive != 6 || through.negative != -23 {
		t.Errorf("three-empty clip combined outer-edge strut = (+%v,%v), want (+6,-23)", through.positive, through.negative)
	}
}



// Stage 1556: outer empty wrappers inherit only the clip's external edge extrema.
func TestLayoutNestedEmptyWrapperPreservesThreeChildClipOuterEdges(t *testing.T) {
	source := `<html><head><style>
		html, body { margin: 0; }
		.parent { display: flow-root; }
		.wrapper { margin-top: 13px; margin-bottom: -17px; }
		.clip { overflow: clip; margin-top: 5px; margin-bottom: 6px; }
		.contents-one, .contents-two { display: contents; }
		.first { height: 0; margin-top: -11px; margin-bottom: 100px; }
		.middle { height: 0; margin-top: 90px; margin-bottom: -130px; }
		.last { height: 0; margin-top: 80px; margin-bottom: -23px; }
		.hidden { display: none; margin-top: 700px; margin-bottom: -700px; }
	</style></head><body>
		<div class="parent"><div class="wrapper"><div class="clip">
			<div class="contents-one">
				<div class="hidden before"></div>
				<div class="first"></div>
				<div class="contents-two">
					<div class="hidden between-one"></div>
					<div class="middle"></div>
					<div class="hidden between-two"></div>
					<div class="last"></div>
				</div>
				<div class="hidden after"></div>
			</div>
		</div></div></div>
	</body></html>`
	doc, err := parseDocument(strings.NewReader(source))
	if err != nil {
		t.Fatal(err)
	}
	boxes, err := doc.Layout(800, 600)
	if err != nil {
		t.Fatal(err)
	}
	if len(boxes) != 1 || len(boxes[0].Children) != 1 || len(boxes[0].Children[0].Children) != 1 {
		t.Fatalf("unexpected root/body/parent structure: %+v", boxes)
	}
	parent := boxes[0].Children[0].Children[0]
	if len(parent.Children) != 1 || len(parent.Children[0].Children) != 1 || len(parent.Children[0].Children[0].Children) != 3 {
		t.Fatalf("expected one empty wrapper, one clip, and three promoted empty children: %+v", parent.Children)
	}
	wrapperNode := doc.QuerySelector(".wrapper").node
	clipNode := doc.QuerySelector(".clip").node
	if wrapperNode == nil || clipNode == nil ||
		!layoutBoxMatchesNode(parent.Children[0], wrapperNode) ||
		!layoutBoxMatchesNode(parent.Children[0].Children[0], clipNode) {
		t.Fatal("wrapper/clip layout boxes do not match their source nodes")
	}
	rules := collectCSSRules(doc)
	wrapper := parent.Children[0]
	top := emptyBlockTopMarginStrut(wrapperNode, wrapper, rules)
	bottom := emptyBlockBottomMarginStrut(wrapperNode, wrapper, rules)
	through := emptyBlockMarginStrut(wrapperNode, wrapper, rules)
	if top.positive != 13 || top.negative != -11 {
		t.Errorf("nested wrapper top edge = (+%v,%v), want (+13,-11); clip interior margins must remain internal", top.positive, top.negative)
	}
	if bottom.positive != 6 || bottom.negative != -23 {
		t.Errorf("nested wrapper bottom edge = (+%v,%v), want (+6,-23); clip interior margins must remain internal", bottom.positive, bottom.negative)
	}
	if through.positive != 13 || through.negative != -23 {
		t.Errorf("nested wrapper through-strut = (+%v,%v), want (+13,-23)", through.positive, through.negative)
	}
}


// Stage 1557: nested empty ancestors stop edge propagation at a promoted BFC.
func TestLayoutNestedEmptyAncestorsStopAtPromotedClipBFC(t *testing.T) {
	source := `<html><head><style>
		html, body { margin: 0; }
		.parent { display: flow-root; }
		.outer { margin-top: 13px; margin-bottom: -17px; }
		.middle { margin-top: 20px; margin-bottom: -30px; }
		.clip { overflow: clip; margin-top: 5px; margin-bottom: 6px; }
		.contents-one, .contents-two { display: contents; }
		.flow { display: flow-root; height: 10px; margin-top: 400px; margin-bottom: -500px; }
		.inner { height: 1px; margin-top: 900px; margin-bottom: -800px; }
		.hidden { display: none; margin-top: 700px; margin-bottom: -700px; }
	</style></head><body>
		<div class="parent"><div class="outer"><div class="middle"><div class="clip">
			<div class="contents-one">
				<div class="hidden before"></div>
				<div class="contents-two">
					<div class="flow"><div class="inner"></div></div>
				</div>
				<div class="hidden after"></div>
			</div>
		</div></div></div></div>
	</body></html>`
	doc, err := parseDocument(strings.NewReader(source))
	if err != nil {
		t.Fatal(err)
	}
	boxes, err := doc.Layout(800, 600)
	if err != nil {
		t.Fatal(err)
	}
	if len(boxes) != 1 || len(boxes[0].Children) != 1 || len(boxes[0].Children[0].Children) != 1 {
		t.Fatalf("unexpected root/body/parent structure: %+v", boxes)
	}
	parent := boxes[0].Children[0].Children[0]
	if len(parent.Children) != 1 || len(parent.Children[0].Children) != 1 ||
		len(parent.Children[0].Children[0].Children) != 1 ||
		len(parent.Children[0].Children[0].Children[0].Children) != 1 {
		t.Fatalf("expected outer > middle > clip > promoted flow-root: %+v", parent.Children)
	}
	outerNode := doc.QuerySelector(".outer").node
	middleNode := doc.QuerySelector(".middle").node
	clipNode := doc.QuerySelector(".clip").node
	flowNode := doc.QuerySelector(".flow").node
	outerBox := parent.Children[0]
	middleBox := outerBox.Children[0]
	clipBox := middleBox.Children[0]
	if outerNode == nil || middleNode == nil || clipNode == nil || flowNode == nil ||
		!layoutBoxMatchesNode(outerBox, outerNode) ||
		!layoutBoxMatchesNode(middleBox, middleNode) ||
		!layoutBoxMatchesNode(clipBox, clipNode) ||
		!layoutBoxMatchesNode(clipBox.Children[0], flowNode) {
		t.Fatal("nested ancestor/BFC layout boxes do not match their source DOM nodes")
	}
	rules := collectCSSRules(doc)
	top := emptyBlockTopMarginStrut(outerNode, outerBox, rules)
	bottom := emptyBlockBottomMarginStrut(outerNode, outerBox, rules)
	// The ordinary outer/middle/clip edges still collapse together. CSS
	// margin collapse keeps the greatest positive and most-negative values;
	// it does not add same-sign margins. The promoted flow-root's +400/-500
	// margins and its inner descendant's +900/-800 margins must stop here.
	if top.positive != 20 || top.negative != 0 {
		t.Errorf("outer top edge = (+%v,%v), want (+20,0); promoted BFC descendant margins must not escape", top.positive, top.negative)
	}
	if bottom.positive != 6 || bottom.negative != -30 {
		t.Errorf("outer bottom edge = (+%v,%v), want (+6,-30); promoted BFC descendant margins must not escape", bottom.positive, bottom.negative)
	}
}


// Stage 1558: descendant margins inside a promoted BFC do not move outer sibling geometry.
func TestLayoutPromotedClipBFCDescendantMarginsDoNotMoveOuterSiblings(t *testing.T) {
	layout := func(innerTop, innerBottom string) (*LayoutBox, *LayoutBox, *LayoutBox, *LayoutBox, *LayoutBox, *LayoutBox) {
		t.Helper()
		source := `<html><head><style>
			html, body { margin: 0; }
			.parent { display: flow-root; }
			.before { height: 10px; margin-bottom: 7px; }
			.outer { height: 60px; margin-top: 13px; margin-bottom: -17px; }
			.middle { height: 50px; margin-top: 20px; margin-bottom: -30px; }
			.clip { overflow: clip; height: 40px; margin-top: 5px; margin-bottom: 6px; }
			.contents { display: contents; }
			.flow { display: flow-root; height: 10px; margin-top: 4px; margin-bottom: 3px; }
			.inner { height: 1px; margin-top: INNER_TOP; margin-bottom: INNER_BOTTOM; }
			.after { height: 10px; margin-top: 9px; }
		</style></head><body>
			<div class="parent">
				<div class="before"></div>
				<div class="outer"><div class="middle"><div class="clip"><div class="contents">
					<div class="flow"><div class="inner"></div></div>
				</div></div></div></div>
				<div class="after"></div>
			</div>
		</body></html>`
		source = strings.ReplaceAll(source, "INNER_TOP", innerTop)
		source = strings.ReplaceAll(source, "INNER_BOTTOM", innerBottom)
		doc, err := parseDocument(strings.NewReader(source))
		if err != nil {
			t.Fatal(err)
		}
		boxes, err := doc.Layout(800, 600)
		if err != nil {
			t.Fatal(err)
		}
		if len(boxes) != 1 || len(boxes[0].Children) != 1 || len(boxes[0].Children[0].Children) != 1 {
			t.Fatalf("unexpected root/body/parent structure: %+v", boxes)
		}
		parent := boxes[0].Children[0].Children[0]
		if len(parent.Children) != 3 || len(parent.Children[1].Children) != 1 ||
			len(parent.Children[1].Children[0].Children) != 1 ||
			len(parent.Children[1].Children[0].Children[0].Children) != 1 ||
			len(parent.Children[1].Children[0].Children[0].Children[0].Children) != 1 {
			t.Fatalf("unexpected nested promoted BFC tree: %+v", parent.Children)
		}
		return parent.Children[0], parent.Children[1], parent.Children[1].Children[0],
			parent.Children[1].Children[0].Children[0], parent.Children[1].Children[0].Children[0].Children[0],
			parent.Children[2]
	}

	beforeA, outerA, middleA, clipA, flowA, afterA := layout("20px", "-15px")
	beforeB, outerB, middleB, clipB, flowB, afterB := layout("80px", "-70px")
	for name, pair := range map[string][2]*LayoutBox{
		"before": {beforeA, beforeB},
		"outer": {outerA, outerB},
		"middle": {middleA, middleB},
		"clip": {clipA, clipB},
		"flow-root": {flowA, flowB},
		"after": {afterA, afterB},
	} {
		if pair[0].Content.Y != pair[1].Content.Y || pair[0].Content.Height != pair[1].Content.Height {
			t.Errorf("%s geometry changed when only its BFC descendant margins changed: A=(y:%v,h:%v) B=(y:%v,h:%v)",
				name, pair[0].Content.Y, pair[0].Content.Height, pair[1].Content.Y, pair[1].Content.Height)
		}
	}
	if flowA.Content.Height != 10 || flowB.Content.Height != 10 {
		t.Errorf("promoted flow-root heights = %v/%v, want 10px", flowA.Content.Height, flowB.Content.Height)
	}
	if clipA.Content.Height != 40 || clipB.Content.Height != 40 ||
		outerA.Content.Height != 60 || outerB.Content.Height != 60 {
		t.Errorf("fixed ancestor heights changed: clip=%v/%v outer=%v/%v, want 40/40 and 60/60",
			clipA.Content.Height, clipB.Content.Height, outerA.Content.Height, outerB.Content.Height)
	}
}
// Stage 1553: hidden nodes inside nested display:contents wrappers do not
// perturb the internal sibling geometry of a multi-child overflow:clip.
func TestLayoutOverflowClipMultipleChildrenIgnoreHiddenContentsGeometry(t *testing.T) {
	source := `<html><head><style>
		html, body { margin: 0; }
		.parent { display: flow-root; }
		.clip { overflow: clip; margin-top: 7px; margin-bottom: 9px; }
		.contents-one, .contents-two { display: contents; }
		.first { height: 10px; margin-bottom: -12px; }
		.second { height: 10px; margin-top: 25px; }
		.hidden { display: none; margin-top: 900px; margin-bottom: -800px; }
	</style></head><body>
		<div class="parent"><div class="clip">
			<div class="contents-one">
				<div class="hidden before"></div>
				<div class="first"></div>
				<div class="contents-two">
					<div class="hidden between"></div>
					<div class="second"></div>
				</div>
				<div class="hidden after"></div>
			</div>
		</div></div>
	</body></html>`
	doc, err := parseDocument(strings.NewReader(source))
	if err != nil {
		t.Fatal(err)
	}
	boxes, err := doc.Layout(800, 600)
	if err != nil {
		t.Fatal(err)
	}
	if len(boxes) != 1 || len(boxes[0].Children) != 1 || len(boxes[0].Children[0].Children) != 1 {
		t.Fatalf("unexpected root/body/parent layout structure: %+v", boxes)
	}
	parent := boxes[0].Children[0].Children[0]
	if len(parent.Children) != 1 || len(parent.Children[0].Children) != 2 {
		t.Fatalf("clip promoted children = %+v, want first and second only", parent.Children)
	}
	firstNode, secondNode := doc.QuerySelector(".first"), doc.QuerySelector(".second")
	if firstNode == nil || secondNode == nil || firstNode.node == nil || secondNode.node == nil {
		t.Fatal("expected both visible source nodes")
	}
	clip := parent.Children[0]
	first, second := clip.Children[0], clip.Children[1]
	if !layoutBoxMatchesNode(first, firstNode.node) || !layoutBoxMatchesNode(second, secondNode.node) {
		t.Fatal("clip child boxes do not match the visible first/second source nodes")
	}
	if got := second.Content.Y - (first.Content.Y + first.Content.Height); got != 13 {
		t.Errorf("visible sibling gap = %v, want 13px from +25/-12; hidden-node margins must not participate", got)
	}
	if clip.Content.Height != 33 {
		t.Errorf("clip content height = %v, want 33px (10 + 13 + 10)", clip.Content.Height)
	}
}


// Stage 1560: margins on a promoted BFC do not escape through empty clip ancestors.
func TestLayoutNestedPromotedClipBFCMarginsDoNotAffectSiblingGeometry(t *testing.T) {
	layout := func(flowTop, flowBottom, innerTop, innerBottom string) (*LayoutBox, *LayoutBox, *LayoutBox, *LayoutBox, *LayoutBox, *LayoutBox, *LayoutBox) {
		t.Helper()
		source := `<html><head><style>
			html, body { margin: 0; }
			.parent { display: flow-root; height: 200px; }
			.before { height: 10px; margin-bottom: 7px; }
			.outer { height: 60px; margin-top: 13px; margin-bottom: -17px; }
			.middle { height: 50px; margin-top: 20px; margin-bottom: -30px; }
			.clip { overflow: clip; height: 40px; margin-top: 5px; margin-bottom: 6px; }
			.contents { display: contents; }
			.flow { display: flow-root; height: 10px; margin-top: FLOW_TOP; margin-bottom: FLOW_BOTTOM; }
			.inner { height: 1px; margin-top: INNER_TOP; margin-bottom: INNER_BOTTOM; }
			.after { height: 10px; margin-top: 9px; }
			.hidden { display: none; margin-top: 900px; margin-bottom: -800px; }
		</style></head><body>
			<div class="parent">
				<div class="before"></div>
				<div class="outer"><div class="middle"><div class="clip"><div class="contents">
					<div class="hidden"></div><div class="flow"><div class="inner"></div></div>
				</div></div></div></div>
				<div class="after"></div>
			</div>
		</body></html>`
		source = strings.ReplaceAll(source, "FLOW_TOP", flowTop)
		source = strings.ReplaceAll(source, "FLOW_BOTTOM", flowBottom)
		source = strings.ReplaceAll(source, "INNER_TOP", innerTop)
		source = strings.ReplaceAll(source, "INNER_BOTTOM", innerBottom)
		doc, err := parseDocument(strings.NewReader(source))
		if err != nil {
			t.Fatal(err)
		}
		boxes, err := doc.Layout(800, 600)
		if err != nil {
			t.Fatal(err)
		}
		if len(boxes) != 1 || len(boxes[0].Children) != 1 || len(boxes[0].Children[0].Children) != 1 {
			t.Fatalf("unexpected root/body/parent structure: %+v", boxes)
		}
		parent := boxes[0].Children[0].Children[0]
		if len(parent.Children) != 3 || len(parent.Children[1].Children) != 1 ||
			len(parent.Children[1].Children[0].Children) != 1 ||
			len(parent.Children[1].Children[0].Children[0].Children) != 1 ||
			len(parent.Children[1].Children[0].Children[0].Children[0].Children) != 1 {
			t.Fatalf("unexpected nested empty-ancestor/BFC tree: %+v", parent.Children)
		}
		return parent, parent.Children[0], parent.Children[1],
			parent.Children[1].Children[0], parent.Children[1].Children[0].Children[0],
			parent.Children[1].Children[0].Children[0].Children[0], parent.Children[2]
	}

	parentBase, beforeBase, outerBase, middleBase, clipBase, flowBase, afterBase := layout("4px", "-3px", "20px", "-15px")
	// Change only the promoted BFC's own margins, then only its descendant's
	// margins. Keeping these dimensions independent makes a failure identify
	// which margin boundary leaked into the outer flow.
	parentFlow, beforeFlow, outerFlow, middleFlow, clipFlow, flowBoxFlow, afterFlow := layout("400px", "-500px", "20px", "-15px")
	parentInner, beforeInner, outerInner, middleInner, clipInner, flowBoxInner, afterInner := layout("4px", "-3px", "900px", "-800px")
	// The parent BFC and each nested outer/middle/clip ancestor have fixed
	// heights. This isolates both the outer sibling flow and every ancestor
	// geometry from the promoted BFC's own margins and its descendant margins.
	for name, cases := range map[string][3]*LayoutBox{
		"parent BFC": {parentBase, parentFlow, parentInner},
		"preceding sibling": {beforeBase, beforeFlow, beforeInner},
		"following sibling": {afterBase, afterFlow, afterInner},
	} {
		for i := 1; i < len(cases); i++ {
			if cases[0].Content.Y != cases[i].Content.Y || cases[0].Content.Height != cases[i].Content.Height {
				t.Errorf("%s geometry changed in isolated margin variant %d: base=(y:%v,h:%v) variant=(y:%v,h:%v)",
					name, i, cases[0].Content.Y, cases[0].Content.Height, cases[i].Content.Y, cases[i].Content.Height)
			}
		}
	}
	for name, cases := range map[string][3]*LayoutBox{
		"outer ancestor": {outerBase, outerFlow, outerInner},
		"middle ancestor": {middleBase, middleFlow, middleInner},
		"overflow clip": {clipBase, clipFlow, clipInner},
	} {
		for i := 1; i < len(cases); i++ {
			if cases[0].Content.Y != cases[i].Content.Y || cases[0].Content.Height != cases[i].Content.Height {
				t.Errorf("%s geometry changed in isolated margin variant %d: base=(y:%v,h:%v) variant=(y:%v,h:%v)",
					name, i, cases[0].Content.Y, cases[0].Content.Height, cases[i].Content.Y, cases[i].Content.Height)
			}
		}
	}
	for _, tc := range []struct {
		name string
		boxes [3]*LayoutBox
		want float64
	}{
		{"parent BFC", [3]*LayoutBox{parentBase, parentFlow, parentInner}, 200},
		{"outer ancestor", [3]*LayoutBox{outerBase, outerFlow, outerInner}, 60},
		{"middle ancestor", [3]*LayoutBox{middleBase, middleFlow, middleInner}, 50},
		{"overflow clip", [3]*LayoutBox{clipBase, clipFlow, clipInner}, 40},
		{"promoted flow-root", [3]*LayoutBox{flowBase, flowBoxFlow, flowBoxInner}, 10},
	} {
		for variant, box := range tc.boxes {
			if box.Content.Height != tc.want {
				t.Errorf("%s content height in variant %d = %v, want fixed CSS height %vpx",
					tc.name, variant, box.Content.Height, tc.want)
			}
		}
	}
	if flowBase.authoredTopMargin != 4 || flowBase.authoredBottomMargin != -3 ||
		flowBoxFlow.authoredTopMargin != 400 || flowBoxFlow.authoredBottomMargin != -500 ||
		flowBoxInner.authoredTopMargin != 4 || flowBoxInner.authoredBottomMargin != -3 {
		t.Errorf("promoted flow-root authored margins = (%v,%v)/(%v,%v)/(%v,%v), want (4,-3)/(400,-500)/(4,-3)",
			flowBase.authoredTopMargin, flowBase.authoredBottomMargin,
			flowBoxFlow.authoredTopMargin, flowBoxFlow.authoredBottomMargin,
			flowBoxInner.authoredTopMargin, flowBoxInner.authoredBottomMargin)
	}
}


func TestLayoutNestedOverflowClipInternalSiblingMarginsDoNotMoveOuterFlow(t *testing.T) {
	layout := func(secondTop, secondBottom string) (*LayoutBox, *LayoutBox, *LayoutBox, *LayoutBox, *LayoutBox) {
		t.Helper()
		source := `<html><head><style>
			html, body { margin: 0; }
			.parent { display: flow-root; height: 300px; }
			.before { height: 10px; margin-bottom: 7px; }
			.outer { height: 100px; margin-top: 13px; margin-bottom: -17px; }
			.clip { overflow: clip; height: 80px; margin-top: 5px; margin-bottom: 6px; }
			.first { height: 10px; margin-top: 4px; margin-bottom: 8px; }
			.second { height: 10px; margin-top: SECOND_TOP; margin-bottom: SECOND_BOTTOM; }
			.third { height: 10px; margin-top: 9px; margin-bottom: 3px; }
			.after { height: 10px; margin-top: 9px; }
			.hidden { display: none; margin-top: 900px; margin-bottom: -800px; }
		</style></head><body>
			<div class="parent">
				<div class="before"></div>
				<div class="outer"><div class="clip">
					<div class="hidden"></div><div class="first"></div>
					<div class="second"></div><div class="third"></div>
				</div></div>
				<div class="after"></div>
			</div>
		</body></html>`
		source = strings.ReplaceAll(source, "SECOND_TOP", secondTop)
		source = strings.ReplaceAll(source, "SECOND_BOTTOM", secondBottom)
		doc, err := parseDocument(strings.NewReader(source))
		if err != nil {
			t.Fatal(err)
		}
		roots, err := doc.Layout(800, 600)
		if err != nil {
			t.Fatal(err)
		}
		if len(roots) != 1 || len(roots[0].Children) != 1 || len(roots[0].Children[0].Children) != 1 {
			t.Fatalf("unexpected root/body/parent structure: %+v", roots)
		}
		parent := roots[0].Children[0].Children[0]
		if len(parent.Children) != 3 || len(parent.Children[1].Children) != 1 ||
			len(parent.Children[1].Children[0].Children) != 3 {
			t.Fatalf("unexpected nested overflow:clip structure: %+v", parent.Children)
		}
		return parent, parent.Children[0], parent.Children[1], parent.Children[1].Children[0], parent.Children[2]
	}

	baseParent, baseBefore, baseOuter, baseClip, baseAfter := layout("12px", "-5px")
	positiveParent, positiveBefore, positiveOuter, positiveClip, positiveAfter := layout("700px", "600px")
	negativeParent, negativeBefore, negativeOuter, negativeClip, negativeAfter := layout("-800px", "-900px")
	for name, boxes := range map[string][3]*LayoutBox{
		"parent BFC": {baseParent, positiveParent, negativeParent},
		"preceding sibling": {baseBefore, positiveBefore, negativeBefore},
		"outer ancestor": {baseOuter, positiveOuter, negativeOuter},
		"overflow clip": {baseClip, positiveClip, negativeClip},
		"following sibling": {baseAfter, positiveAfter, negativeAfter},
	} {
		for variant := 1; variant < len(boxes); variant++ {
			if boxes[0].Content.Y != boxes[variant].Content.Y ||
				boxes[0].Content.Height != boxes[variant].Content.Height {
				t.Errorf("%s geometry changed when only an interior sibling margin changed (variant %d): base=(y:%v,h:%v), variant=(y:%v,h:%v)",
					name, variant, boxes[0].Content.Y, boxes[0].Content.Height,
					boxes[variant].Content.Y, boxes[variant].Content.Height)
			}
		}
	}
}


func TestLayoutNestedOverflowClipInternalSiblingMarginsAcrossDisplayContents(t *testing.T) {
	layout := func(secondTop, secondBottom string) (*LayoutBox, *LayoutBox, *LayoutBox, *LayoutBox, *LayoutBox) {
		t.Helper()
		source := `<html><head><style>
			html, body { margin: 0; }
			.parent { display: flow-root; height: 300px; }
			.before { height: 10px; margin-bottom: 7px; }
			.outer { height: 100px; margin-top: 13px; margin-bottom: -17px; }
			.clip { overflow: clip; height: 80px; margin-top: 5px; margin-bottom: 6px; }
			.contents { display: contents; }
			.first { height: 10px; margin-top: 4px; margin-bottom: 8px; }
			.second { height: 10px; margin-top: SECOND_TOP; margin-bottom: SECOND_BOTTOM; }
			.third { height: 10px; margin-top: 9px; margin-bottom: 3px; }
			.after { height: 10px; margin-top: 9px; }
			.hidden { display: none; margin-top: 900px; margin-bottom: -800px; }
		</style></head><body>
			<div class="parent">
				<div class="before"></div>
				<div class="outer"><div class="clip">
					<div class="contents"><div class="hidden"></div><div class="first"></div></div>
					<div class="contents"><div class="second"></div></div>
					<div class="contents"><div class="hidden"></div><div class="third"></div><div class="hidden"></div></div>
				</div></div>
				<div class="after"></div>
			</div>
		</body></html>`
		source = strings.ReplaceAll(source, "SECOND_TOP", secondTop)
		source = strings.ReplaceAll(source, "SECOND_BOTTOM", secondBottom)
		doc, err := parseDocument(strings.NewReader(source))
		if err != nil {
			t.Fatal(err)
		}
		roots, err := doc.Layout(800, 600)
		if err != nil {
			t.Fatal(err)
		}
		if len(roots) != 1 || len(roots[0].Children) != 1 || len(roots[0].Children[0].Children) != 1 {
			t.Fatalf("unexpected root/body/parent structure: %+v", roots)
		}
		parent := roots[0].Children[0].Children[0]
		if len(parent.Children) != 3 || len(parent.Children[1].Children) != 1 ||
			len(parent.Children[1].Children[0].Children) != 3 {
			t.Fatalf("display:contents children were not flattened as expected: %+v", parent.Children)
		}
		return parent, parent.Children[0], parent.Children[1], parent.Children[1].Children[0], parent.Children[2]
	}

	baseParent, baseBefore, baseOuter, baseClip, baseAfter := layout("12px", "-5px")
	positiveParent, positiveBefore, positiveOuter, positiveClip, positiveAfter := layout("700px", "600px")
	negativeParent, negativeBefore, negativeOuter, negativeClip, negativeAfter := layout("-800px", "-900px")
	for name, boxes := range map[string][3]*LayoutBox{
		"parent BFC": {baseParent, positiveParent, negativeParent},
		"preceding sibling": {baseBefore, positiveBefore, negativeBefore},
		"outer ancestor": {baseOuter, positiveOuter, negativeOuter},
		"overflow clip": {baseClip, positiveClip, negativeClip},
		"following sibling": {baseAfter, positiveAfter, negativeAfter},
	} {
		for variant := 1; variant < len(boxes); variant++ {
			if boxes[0].Content.Y != boxes[variant].Content.Y ||
				boxes[0].Content.Height != boxes[variant].Content.Height {
				t.Errorf("%s geometry changed across nested display:contents margin variant %d: base=(y:%v,h:%v), variant=(y:%v,h:%v)",
					name, variant, boxes[0].Content.Y, boxes[0].Content.Height,
					boxes[variant].Content.Y, boxes[variant].Content.Height)
			}
		}
	}
}


// Stage 1563: three empty siblings keep both interior margin boundaries out of clip outer-edge struts.


// Stage 1564: nested empty wrappers preserve pairwise sibling margin collapse inside overflow:clip.
func TestLayoutNestedEmptyWrapperPreservesThreeChildClipSiblingGaps(t *testing.T) {
	source := `<html><head><style>
		html, body { margin: 0; }
		.parent { display: flow-root; }
		.wrapper { margin-top: 13px; margin-bottom: -17px; }
		.clip { overflow: clip; }
		.contents-one, .contents-two { display: contents; }
		.first, .second, .third { height: 10px; }
		.first { margin-bottom: -12px; }
		.second { margin-top: 25px; margin-bottom: 40px; }
		.third { margin-top: -5px; }
		.hidden { display: none; margin-top: 900px; margin-bottom: -800px; }
	</style></head><body>
		<div class="parent"><div class="wrapper"><div class="clip">
			<div class="contents-one">
				<div class="hidden before"></div>
				<div class="first"></div>
				<div class="contents-two">
					<div class="hidden between-one"></div>
					<div class="second"></div>
					<div class="hidden between-two"></div>
					<div class="third"></div>
				</div>
				<div class="hidden after"></div>
			</div>
		</div></div></div>
	</body></html>`
	doc, err := parseDocument(strings.NewReader(source))
	if err != nil {
		t.Fatal(err)
	}
	roots, err := doc.Layout(800, 600)
	if err != nil {
		t.Fatal(err)
	}
	if len(roots) != 1 || len(roots[0].Children) != 1 || len(roots[0].Children[0].Children) != 1 {
		t.Fatalf("unexpected root/body/parent structure: %+v", roots)
	}
	parent := roots[0].Children[0].Children[0]
	if len(parent.Children) != 1 || len(parent.Children[0].Children) != 1 ||
		len(parent.Children[0].Children[0].Children) != 3 {
		t.Fatalf("expected one wrapper, one clip, and three flattened children: %+v", parent.Children)
	}
	wrapper, clip := parent.Children[0], parent.Children[0].Children[0]
	wrapperNode := doc.QuerySelector(".wrapper").node
	clipNode := doc.QuerySelector(".clip").node
	if wrapperNode == nil || clipNode == nil ||
		!layoutBoxMatchesNode(wrapper, wrapperNode) || !layoutBoxMatchesNode(clip, clipNode) {
		t.Fatal("wrapper/clip layout boxes do not match their source DOM nodes")
	}
	for i, selector := range []string{".first", ".second", ".third"} {
		node := doc.QuerySelector(selector)
		if node == nil || node.node == nil || !layoutBoxMatchesNode(clip.Children[i], node.node) {
			t.Errorf("flattened clip child %d does not match source node %s", i, selector)
		}
	}
	first, second, third := clip.Children[0], clip.Children[1], clip.Children[2]
	if got := second.Content.Y - (first.Content.Y + first.Content.Height); got != 13 {
		t.Errorf("nested first/second sibling gap = %v, want 13px from +25/-12", got)
	}
	if got := third.Content.Y - (second.Content.Y + second.Content.Height); got != 35 {
		t.Errorf("nested second/third sibling gap = %v, want 35px from +40/-5; earlier sibling margins must not leak", got)
	}
	if clip.Content.Height != 78 {
		t.Errorf("nested clip content height = %v, want 78px", clip.Content.Height)
	}
	if wrapper.Content.Height != 78 {
		t.Errorf("empty wrapper content height = %v, want nested clip height 78px", wrapper.Content.Height)
	}
}


// Stage 1565: changing only interior margins under a nested empty wrapper must not move outer flow.
func TestLayoutNestedWrapperInteriorClipMarginsDoNotMoveOuterFlow(t *testing.T) {
	type fixture struct {
		parent, before, wrapper, clip, after *LayoutBox
	}

	layout := func(secondTop, secondBottom string) fixture {
		t.Helper()
		source := `<html><head><style>
			html, body { margin: 0; }
			.parent { display: flow-root; height: 300px; }
			.before { height: 10px; margin-bottom: 7px; }
			.wrapper { height: 100px; margin-top: 13px; margin-bottom: -17px; }
			.clip { overflow: clip; height: 80px; margin-top: 5px; margin-bottom: 6px; }
			.contents { display: contents; }
			.first { height: 10px; margin-top: 4px; margin-bottom: 8px; }
			.second { height: 10px; margin-top: SECOND_TOP; margin-bottom: SECOND_BOTTOM; }
			.third { height: 10px; margin-top: 9px; margin-bottom: 3px; }
			.after { height: 10px; margin-top: 9px; }
			.hidden { display: none; margin-top: 900px; margin-bottom: -800px; }
		</style></head><body>
			<div class="parent">
				<div class="before"></div>
				<div class="wrapper"><div class="clip">
					<div class="contents"><div class="hidden"></div><div class="first"></div></div>
					<div class="contents"><div class="hidden"></div><div class="second"></div></div>
					<div class="contents"><div class="third"></div><div class="hidden"></div></div>
				</div></div>
				<div class="after"></div>
			</div>
		</body></html>`
		source = strings.ReplaceAll(source, "SECOND_TOP", secondTop)
		source = strings.ReplaceAll(source, "SECOND_BOTTOM", secondBottom)
		doc, err := parseDocument(strings.NewReader(source))
		if err != nil {
			t.Fatal(err)
		}
		roots, err := doc.Layout(800, 600)
		if err != nil {
			t.Fatal(err)
		}
		if len(roots) != 1 || len(roots[0].Children) != 1 || len(roots[0].Children[0].Children) != 1 {
			t.Fatalf("unexpected root/body/parent structure: %+v", roots)
		}
		parent := roots[0].Children[0].Children[0]
		if len(parent.Children) != 3 || len(parent.Children[1].Children) != 1 ||
			len(parent.Children[1].Children[0].Children) != 3 {
			t.Fatalf("expected before/wrapper/after and wrapper/clip/three flattened children: %+v", parent.Children)
		}
		return fixture{
			parent: parent,
			before: parent.Children[0],
			wrapper: parent.Children[1],
			clip: parent.Children[1].Children[0],
			after: parent.Children[2],
		}
	}

	base := layout("12px", "-5px")
	positive := layout("700px", "600px")
	negative := layout("-800px", "-900px")

	for name, boxes := range map[string][3]*LayoutBox{
		"parent BFC": {base.parent, positive.parent, negative.parent},
		"preceding sibling": {base.before, positive.before, negative.before},
		"outer wrapper": {base.wrapper, positive.wrapper, negative.wrapper},
		"overflow clip": {base.clip, positive.clip, negative.clip},
		"following sibling": {base.after, positive.after, negative.after},
	} {
		for variant := 1; variant < len(boxes); variant++ {
			if boxes[0].Content.Y != boxes[variant].Content.Y ||
				boxes[0].Content.Height != boxes[variant].Content.Height {
				t.Errorf("%s geometry changed when only interior sibling margins changed (variant %d): base=(y:%v,h:%v), variant=(y:%v,h:%v)",
					name, variant, boxes[0].Content.Y, boxes[0].Content.Height,
					boxes[variant].Content.Y, boxes[variant].Content.Height)
			}
		}
	}

	for name, boxes := range map[string][3]*LayoutBox{
		"parent BFC": {base.parent, positive.parent, negative.parent},
		"outer wrapper": {base.wrapper, positive.wrapper, negative.wrapper},
		"overflow clip": {base.clip, positive.clip, negative.clip},
	} {
		for variant, box := range boxes {
			if box.Content.Height == 0 {
				t.Errorf("%s content height in variant %d unexpectedly collapsed to zero", name, variant)
			}
		}
	}
	for variant, box := range []fixture{base, positive, negative} {
		for name, item := range map[string]struct {
			box  *LayoutBox
			want float64
		}{
			"parent BFC": {box.parent, 300},
			"outer wrapper": {box.wrapper, 100},
			"overflow clip": {box.clip, 80},
		} {
			if item.box.Content.Height != item.want {
				t.Errorf("variant %d %s content height = %v, want fixed CSS height %vpx", variant, name, item.box.Content.Height, item.want)
			}
		}
		if len(box.clip.Children) != 3 {
			t.Errorf("variant %d flattened clip child count = %d, want 3", variant, len(box.clip.Children))
			continue
		}
		first, second, third := box.clip.Children[0], box.clip.Children[1], box.clip.Children[2]
		firstGap := second.Content.Y - (first.Content.Y + first.Content.Height)
		secondGap := third.Content.Y - (second.Content.Y + second.Content.Height)
		// CSS vertical margin collapse: opposite signs add, same positive signs take max,
		// and same negative signs add. These expected gaps intentionally cover all three.
		wantFirst, wantSecond := [3]float64{12, 700, -792}[variant], [3]float64{4, 600, -891}[variant]
		if firstGap != wantFirst || secondGap != wantSecond {
			t.Errorf("variant %d interior sibling gaps = (%v,%v), want (%v,%v); fixture must exercise distinct internal margin extrema",
				variant, firstGap, secondGap, wantFirst, wantSecond)
		}
	}
}


// Stage 1566: nested empty wrappers preserve only the outer edge extrema
// of a multi-child overflow:clip when interior sibling margins vary.
func TestLayoutNestedEmptyWrappersKeepClipInteriorMarginsOutOfOuterStruts(t *testing.T) {
	layout := func(secondTop, secondBottom string) (*Document, *LayoutBox, *LayoutBox, *LayoutBox) {
		t.Helper()
		source := `<html><head><style>
			html, body { margin: 0; }
			.parent { display: flow-root; }
			.outer { margin-top: 13px; margin-bottom: -17px; }
			.middle { margin-top: 20px; margin-bottom: -30px; }
			.clip { overflow: clip; margin-top: 5px; margin-bottom: 6px; }
			.contents { display: contents; }
			.first { height: 0; margin-top: -11px; margin-bottom: 100px; }
			.second { height: 0; margin-top: SECOND_TOP; margin-bottom: SECOND_BOTTOM; }
			.last { height: 0; margin-top: 80px; margin-bottom: -23px; }
			.hidden { display: none; margin-top: 900px; margin-bottom: -800px; }
		</style></head><body>
			<div class="parent"><div class="outer"><div class="middle"><div class="clip">
				<div class="contents"><div class="hidden"></div><div class="first"></div></div>
				<div class="contents"><div class="second"></div></div>
				<div class="contents"><div class="last"></div><div class="hidden"></div></div>
			</div></div></div></div>
		</body></html>`
		source = strings.ReplaceAll(source, "SECOND_TOP", secondTop)
		source = strings.ReplaceAll(source, "SECOND_BOTTOM", secondBottom)
		doc, err := parseDocument(strings.NewReader(source))
		if err != nil {
			t.Fatal(err)
		}
		boxes, err := doc.Layout(800, 600)
		if err != nil {
			t.Fatal(err)
		}
		if len(boxes) != 1 || len(boxes[0].Children) != 1 || len(boxes[0].Children[0].Children) != 1 {
			t.Fatalf("unexpected root/body/parent structure: %+v", boxes)
		}
		parent := boxes[0].Children[0].Children[0]
		if len(parent.Children) != 1 || len(parent.Children[0].Children) != 1 ||
			len(parent.Children[0].Children[0].Children) != 1 ||
			len(parent.Children[0].Children[0].Children[0].Children) != 3 {
			t.Fatalf("expected parent > outer > middle > clip > three visible children: %+v", parent.Children)
		}
		outer, middle := parent.Children[0], parent.Children[0].Children[0]
		clip := middle.Children[0]
		for box, selector := range map[*LayoutBox]string{
			outer: ".outer", middle: ".middle", clip: ".clip",
		} {
			node := doc.QuerySelector(selector)
			if node == nil || node.node == nil || !layoutBoxMatchesNode(box, node.node) {
				t.Fatalf("%s layout box does not match its source node", selector)
			}
		}
		return doc, outer, middle, clip
	}

	variants := []struct {
		name, top, bottom string
	}{
		{name: "baseline", top: "90px", bottom: "-130px"},
		{name: "large interior extrema", top: "900px", bottom: "-800px"},
	}
	for _, variant := range variants {
		t.Run(variant.name, func(t *testing.T) {
			doc, outer, middle, clip := layout(variant.top, variant.bottom)
			rules := collectCSSRules(doc)
			for _, item := range []struct {
				selector string
				box      *LayoutBox
				wantTop  verticalMarginStrut
				wantBottom verticalMarginStrut
			}{
				{selector: ".outer", box: outer, wantTop: newVerticalMarginStrut(20).add(-11), wantBottom: newVerticalMarginStrut(6).add(-30)},
				{selector: ".middle", box: middle, wantTop: newVerticalMarginStrut(20).add(-11), wantBottom: newVerticalMarginStrut(6).add(-30)},
				{selector: ".clip", box: clip, wantTop: newVerticalMarginStrut(5).add(-11), wantBottom: newVerticalMarginStrut(6).add(-23)},
			} {
				node := doc.QuerySelector(item.selector)
				if node == nil || node.node == nil {
					t.Fatalf("missing source node %s", item.selector)
				}
				top := emptyBlockTopMarginStrut(node.node, item.box, rules)
				bottom := emptyBlockBottomMarginStrut(node.node, item.box, rules)
				if top.positive != item.wantTop.positive || top.negative != item.wantTop.negative {
					t.Errorf("%s top-edge extrema = (+%v,%v), want (+%v,%v)",
						item.selector, top.positive, top.negative, item.wantTop.positive, item.wantTop.negative)
				}
				if bottom.positive != item.wantBottom.positive || bottom.negative != item.wantBottom.negative {
					t.Errorf("%s bottom-edge extrema = (+%v,%v), want (+%v,%v)",
						item.selector, bottom.positive, bottom.negative, item.wantBottom.positive, item.wantBottom.negative)
				}
			}
		})
	}
}


// Stage 1567: leading inline content inside flattened display:contents wrappers
// blocks only the outer top-edge collapse; whitespace and display:none remain transparent.
func TestLayoutEmptyTopMarginStrutStopsAtLeadingInlineContentThroughDisplayContents(t *testing.T) {
	tests := []struct {
		name   string
		before string
		want   verticalMarginStrut
	}{
		{name: "leading text", before: "leading inline text", want: newVerticalMarginStrut(12)},
		{name: "leading inline element", before: `<span class="inline">inline</span>`, want: newVerticalMarginStrut(12)},
		{name: "leading whitespace remains transparent", before: "   ", want: newVerticalMarginStrut(90)},
		{name: "leading display none remains transparent", before: `<span class="hidden">hidden</span>`, want: newVerticalMarginStrut(90)},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			source := `<html><head><style>
				html, body { margin: 0; }
				.outer { margin-top: 12px; }
				.contents-one, .contents-two { display: contents; }
				.empty { height: 0; margin-top: 90px; }
				.inline { display: inline; }
				.hidden { display: none; }
			</style></head><body>
				<div class="outer"><div class="contents-one"><div class="contents-two">` + tc.before + `<div class="empty"></div></div></div></div>
			</body></html>`
			doc, err := parseDocument(strings.NewReader(source))
			if err != nil {
				t.Fatal(err)
			}
			boxes, err := doc.Layout(800, 600)
			if err != nil {
				t.Fatal(err)
			}
			body := boxes[0].Children[0]
			if len(body.Children) != 1 || len(body.Children[0].Children) != 1 {
				t.Fatalf("unexpected outer/empty layout structure: %+v", body.Children)
			}
			outer := body.Children[0]
			node := doc.QuerySelector(".outer")
			if node == nil || node.node == nil || !layoutBoxMatchesNode(outer, node.node) {
				t.Fatal("outer layout box does not match its source node")
			}
			got := emptyBlockTopMarginStrut(node.node, outer, collectCSSRules(doc))
			if got.positive != tc.want.positive || got.negative != tc.want.negative {
				t.Errorf("top-edge extrema = (+%v,%v), want (+%v,%v)",
					got.positive, got.negative, tc.want.positive, tc.want.negative)
			}
		})
	}
}


// Stage 1568: trailing inline content inside flattened display:contents wrappers
// blocks only the outer bottom-edge collapse; whitespace and display:none remain transparent.
func TestLayoutEmptyBottomMarginStrutStopsAtTrailingInlineContentThroughDisplayContents(t *testing.T) {
	tests := []struct {
		name   string
		after  string
		want   verticalMarginStrut
	}{
		{name: "trailing text", after: "trailing inline text", want: newVerticalMarginStrut(12)},
		{name: "trailing inline element", after: `<span class="inline">inline</span>`, want: newVerticalMarginStrut(12)},
		{name: "trailing whitespace remains transparent", after: "   ", want: newVerticalMarginStrut(90).add(12)},
		{name: "trailing display none remains transparent", after: `<span class="hidden">hidden</span>`, want: newVerticalMarginStrut(90).add(12)},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			source := `<html><head><style>
				html, body { margin: 0; }
				.outer { margin-bottom: 12px; }
				.contents-one, .contents-two { display: contents; }
				.empty { height: 0; margin-bottom: 90px; }
				.inline { display: inline; }
				.hidden { display: none; }
			</style></head><body>
				<div class="outer"><div class="contents-one"><div class="contents-two"><div class="empty"></div>` + tc.after + `</div></div></div>
			</body></html>`
			doc, err := parseDocument(strings.NewReader(source))
			if err != nil {
				t.Fatal(err)
			}
			boxes, err := doc.Layout(800, 600)
			if err != nil {
				t.Fatal(err)
			}
			body := boxes[0].Children[0]
			if len(body.Children) != 1 {
				t.Fatalf("body children = %d, want one outer block", len(body.Children))
			}
			outer := body.Children[0]
			node := doc.QuerySelector(".outer")
			if node == nil || node.node == nil || !layoutBoxMatchesNode(outer, node.node) {
				t.Fatal("outer layout box does not match its source node")
			}
			got := emptyBlockBottomMarginStrut(node.node, outer, collectCSSRules(doc))
			if got.positive != tc.want.positive || got.negative != tc.want.negative {
				t.Errorf("bottom-edge extrema = (+%v,%v), want (+%v,%v)",
					got.positive, got.negative, tc.want.positive, tc.want.negative)
			}
		})
	}
}

// Stage 1703: box-sizing changes the declared border-box dimensions, but
// equivalent content dimensions and edge sizes preserve atomic margin gaps.
func TestLayoutAdjacentModernInlineFlowRootsKeepMarginsAcrossBoxSizing(t *testing.T) {
	for _, sizing := range []struct {
		name, dimensions string
	}{
		{name: "content-box", dimensions: "width: 40px; height: 10px;"},
		{name: "border-box", dimensions: "width: 50px; height: 20px;"},
	} {
		for _, display := range []string{"inline flow-root", "flow-root inline"} {
			for _, promoted := range []bool{false, true} {
				name := "direct"
				atomicMarkup := `<div class="atomic"><div class="child"></div></div><div class="atomic second"><div class="child"></div></div>`
				if promoted {
					name = "nested display contents"
					atomicMarkup = `<div class="contents"><div class="contents"><div class="atomic"><div class="child"></div></div></div></div><div class="contents"><div class="atomic second"><div class="child"></div></div></div>`
				}
				t.Run(sizing.name+"/"+name+"/"+strings.ReplaceAll(display, " ", "_"), func(t *testing.T) {
					source := fmt.Sprintf(`<html><head><style>
						html, body { margin: 0; }
						.parent { display: flow-root; }
						.contents { display: contents; }
						.first { height: 10px; margin-bottom: 12px; }
						.atomic { display: %s; box-sizing: %s; %s
							padding: 3px; border: 2px solid; margin-top: -8px; margin-bottom: -15px; }
						.atomic.second { margin-top: 6px; margin-bottom: 7px; }
						.child { height: 10px; }
						.last { height: 10px; margin-top: -20px; }
					</style></head><body><div class="parent">
						<div class="first"></div>
						%s
						<div class="last"></div>
					</div></body></html>`, display, sizing.name, sizing.dimensions, atomicMarkup)
					doc, err := parseDocument(strings.NewReader(source))
					if err != nil { t.Fatal(err) }
					boxes, err := doc.Layout(800, 600)
					if err != nil { t.Fatal(err) }
					parent := boxes[0].Children[0].Children[0]
					if len(parent.Children) != 4 {
						t.Fatalf("parent child boxes = %d, want first block, two atomic inline flow-roots, and last block", len(parent.Children))
					}
					first, atomicA, atomicB, last := parent.Children[0], parent.Children[1], parent.Children[2], parent.Children[3]
					for i, atomic := range []*LayoutBox{atomicA, atomicB} {
						if atomic.Content.Width != 40 || atomic.Content.Height != 10 || len(atomic.Children) != 1 {
							t.Errorf("atomic box %d content = %vx%v with %d children, want 40x10 with one child (%s)", i, atomic.Content.Width, atomic.Content.Height, len(atomic.Children), sizing.name)
						}
						if atomic.PaddingTop != 3 || atomic.PaddingBottom != 3 || atomic.BorderTop != 2 || atomic.BorderBottom != 2 {
							t.Errorf("atomic box %d edges = padding %v/%v border %v/%v, want 3/3 and 2/2", i, atomic.PaddingTop, atomic.PaddingBottom, atomic.BorderTop, atomic.BorderBottom)
						}
					}
					gaps := []struct { name string; got, want float64 }{
						{name: "block to atomic", got: atomicA.Content.Y - (first.Content.Y + first.Content.Height), want: 9},
						{name: "atomic to atomic", got: atomicB.Content.Y - (atomicA.Content.Y + atomicA.Content.Height), want: 1},
						{name: "atomic to block", got: last.Content.Y - (atomicB.Content.Y + atomicB.Content.Height), want: -8},
					}
					for _, gap := range gaps {
						if gap.got != gap.want {
							t.Errorf("%s content gap = %v, want %v (%s, %s, %s)", gap.name, gap.got, gap.want, sizing.name, display, name)
						}
					}
				})
			}
		}
	}
}

// Stage 1704: vertical auto margins on atomic inline flow-root boxes resolve
// to zero and do not absorb the neighboring block margins.
func TestLayoutAdjacentModernInlineFlowRootsTreatVerticalAutoMarginsAsZero(t *testing.T) {
	for _, display := range []string{"inline flow-root", "flow-root inline"} {
		for _, promoted := range []bool{false, true} {
			name := "direct"
			atomicMarkup := `<div class="atomic"><div class="child"></div></div>`
			if promoted {
				name = "nested display contents"
				atomicMarkup = `<div class="contents"><div class="contents">` + atomicMarkup + `</div></div>`
			}
			t.Run(name+"/"+strings.ReplaceAll(display, " ", "_"), func(t *testing.T) {
				source := fmt.Sprintf(`<html><head><style>
					html, body { margin: 0; }
					.parent { display: flow-root; }
					.contents { display: contents; }
					.first { height: 10px; margin-bottom: 12px; }
					.atomic { display: %s; width: 40px; margin-top: auto; margin-bottom: auto; }
					.child { height: 10px; }
					.last { height: 10px; margin-top: 25px; }
				</style></head><body><div class="parent">
					<div class="first"></div>
					%s
					<div class="last"></div>
				</div></body></html>`, display, atomicMarkup)
				doc, err := parseDocument(strings.NewReader(source))
				if err != nil { t.Fatal(err) }
				boxes, err := doc.Layout(800, 600)
				if err != nil { t.Fatal(err) }
				parent := boxes[0].Children[0].Children[0]
				if len(parent.Children) != 3 {
					t.Fatalf("parent child boxes = %d, want first block, atomic inline flow-root, and last block", len(parent.Children))
				}
				first, atomic, last := parent.Children[0], parent.Children[1], parent.Children[2]
				if len(atomic.Children) != 1 || atomic.Content.Height != 10 {
					t.Fatalf("atomic inline flow-root should retain its child layout: %+v", atomic)
				}
				if atomic.MarginTop != 0 || atomic.MarginBottom != 0 {
					t.Errorf("vertical auto margins = %v/%v, want 0/0", atomic.MarginTop, atomic.MarginBottom)
				}
				if got := atomic.Content.Y - (first.Content.Y + first.Content.Height); got != 12 {
					t.Errorf("leading content gap = %v, want 12; vertical auto margin must resolve to zero", got)
				}
				if got := last.Content.Y - (atomic.Content.Y + atomic.Content.Height); got != 25 {
					t.Errorf("trailing content gap = %v, want 25; vertical auto margin must resolve to zero", got)
				}
			})
		}
	}
}

// Stage 1705: horizontal auto margins on atomic inline flow-root boxes
// resolve to zero rather than centering the atomic box in its containing block.
func TestLayoutAdjacentModernInlineFlowRootsTreatHorizontalAutoMarginsAsZero(t *testing.T) {
	for _, display := range []string{"inline flow-root", "flow-root inline"} {
		for _, promoted := range []bool{false, true} {
			name := "direct"
			atomicMarkup := `<div class="atomic"><div class="child"></div></div>`
			if promoted {
				name = "nested display contents"
				atomicMarkup = `<div class="contents"><div class="contents">` + atomicMarkup + `</div></div>`
			}
			t.Run(name+"/"+strings.ReplaceAll(display, " ", "_"), func(t *testing.T) {
				source := fmt.Sprintf(`<html><head><style>
					html, body { margin: 0; }
					.parent { display: flow-root; width: 240px; }
					.contents { display: contents; }
					.atomic { display: %s; width: 40px; margin-left: auto; margin-right: auto; }
					.child { height: 10px; }
				</style></head><body><div class="parent">%s</div></body></html>`, display, atomicMarkup)
				doc, err := parseDocument(strings.NewReader(source))
				if err != nil { t.Fatal(err) }
				boxes, err := doc.Layout(800, 600)
				if err != nil { t.Fatal(err) }
				parent := boxes[0].Children[0].Children[0]
				if len(parent.Children) != 1 {
					t.Fatalf("parent child boxes = %d, want one atomic inline flow-root", len(parent.Children))
				}
				atomic := parent.Children[0]
				if atomic.Content.Width != 40 || atomic.Content.Height != 10 || len(atomic.Children) != 1 {
					t.Fatalf("atomic inline flow-root content = %+v, children = %d; want 40x10 with one child", atomic.Content, len(atomic.Children))
				}
				if atomic.MarginLeft != 0 || atomic.MarginRight != 0 {
					t.Errorf("horizontal auto margins = %v/%v, want 0/0 for an atomic inline-level box", atomic.MarginLeft, atomic.MarginRight)
				}
			})
		}
	}
}


// Stage 1706: RTL direction must not cause auto margins on an atomic
// inline-level flow-root box to absorb free horizontal space.
func TestLayoutRTLAdjacentModernInlineFlowRootsTreatHorizontalAutoMarginsAsZero(t *testing.T) {
	for _, display := range []string{"inline flow-root", "flow-root inline"} {
		for _, promoted := range []bool{false, true} {
			name := "direct"
			atomicMarkup := `<div class="atomic"><div class="child"></div></div>`
			if promoted {
				name = "nested display contents"
				atomicMarkup = `<div class="contents"><div class="contents">` + atomicMarkup + `</div></div>`
			}
			t.Run(name+"/"+strings.ReplaceAll(display, " ", "_"), func(t *testing.T) {
				source := fmt.Sprintf(`<html><head><style>
					html, body { margin: 0; }
					.parent { display: flow-root; width: 240px; direction: rtl; }
					.contents { display: contents; }
					.atomic { display: %s; width: 40px; margin-left: auto; margin-right: auto; }
					.child { height: 10px; }
				</style></head><body><div class="parent">%s</div></body></html>`, display, atomicMarkup)
				doc, err := parseDocument(strings.NewReader(source))
				if err != nil { t.Fatal(err) }
				boxes, err := doc.Layout(800, 600)
				if err != nil { t.Fatal(err) }
				parent := boxes[0].Children[0].Children[0]
				if len(parent.Children) != 1 {
					t.Fatalf("parent child boxes = %d, want one RTL atomic inline flow-root", len(parent.Children))
				}
				atomic := parent.Children[0]
				if atomic.Content.Width != 40 || atomic.Content.Height != 10 || len(atomic.Children) != 1 {
					t.Fatalf("atomic inline flow-root content = %+v, children = %d; want 40x10 with one child", atomic.Content, len(atomic.Children))
				}
				if atomic.MarginLeft != 0 || atomic.MarginRight != 0 {
					t.Errorf("RTL horizontal auto margins = %v/%v, want 0/0", atomic.MarginLeft, atomic.MarginRight)
				}
			})
		}
	}
}

// Stage 1709: atomic inline auto-margin normalization must preserve fixed
// margins on the opposite side, regardless of containing-block direction.
func TestLayoutModernInlineFlowRootsPreserveFixedHorizontalMargins(t *testing.T) {
	for _, direction := range []string{"ltr", "rtl"} {
		for _, display := range []string{"inline flow-root", "flow-root inline"} {
			for _, promoted := range []bool{false, true} {
				name := "direct"
				atomicMarkup := `<div class="atomic"><div class="child"></div></div>`
				if promoted {
					name = "nested display contents"
					atomicMarkup = `<div class="contents"><div class="contents">` + atomicMarkup + `</div></div>`
				}
				for _, margins := range []struct {
					name, left, right string
					wantLeft, wantRight float64
				}{
					{name: "fixed-left-auto-right", left: "13px", right: "auto", wantLeft: 13},
					{name: "auto-left-fixed-right", left: "auto", right: "17px", wantRight: 17},
					{name: "both-fixed", left: "13px", right: "17px", wantLeft: 13, wantRight: 17},
				} {
					t.Run(direction+"/"+name+"/"+strings.ReplaceAll(display, " ", "_")+"/"+margins.name, func(t *testing.T) {
						source := fmt.Sprintf(`<html><head><style>
							html, body { margin: 0; }
							.parent { display: flow-root; width: 240px; direction: %s; }
							.contents { display: contents; }
							.atomic { display: %s; width: 40px; margin-left: %s; margin-right: %s; }
							.child { height: 10px; }
						</style></head><body><div class="parent">%s</div></body></html>`,
							direction, display, margins.left, margins.right, atomicMarkup)
						doc, err := parseDocument(strings.NewReader(source))
						if err != nil { t.Fatal(err) }
						boxes, err := doc.Layout(800, 600)
						if err != nil { t.Fatal(err) }
						parent := boxes[0].Children[0].Children[0]
						if len(parent.Children) != 1 {
							t.Fatalf("parent child boxes = %d, want one atomic inline flow-root", len(parent.Children))
						}
						atomic := parent.Children[0]
						if atomic.Content.Width != 40 || atomic.Content.Height != 10 || len(atomic.Children) != 1 {
							t.Fatalf("atomic inline flow-root content = %+v, children = %d; want 40x10 with one child", atomic.Content, len(atomic.Children))
						}
						if atomic.MarginLeft != margins.wantLeft || atomic.MarginRight != margins.wantRight {
							t.Errorf("horizontal margins = %v/%v, want %v/%v (%s)", atomic.MarginLeft, atomic.MarginRight, margins.wantLeft, margins.wantRight, margins.name)
						}
						if wantX := parent.Content.X + margins.wantLeft; atomic.Content.X != wantX {
							t.Errorf("atomic content X = %v, want %v from containing block and used left margin (%s)", atomic.Content.X, wantX, margins.name)
						}
					})
				}
			}
		}
	}
}


// Stage 1711: min/max width clamping must not reintroduce block-level
// margin balancing for atomic inline flow-root boxes.
func TestLayoutModernInlineFlowRootsKeepFixedMarginsAcrossWidthClamping(t *testing.T) {
	for _, direction := range []string{"ltr", "rtl"} {
		for _, display := range []string{"inline flow-root", "flow-root inline"} {
			for _, sizing := range []struct {
				name, width, minWidth, maxWidth string
				wantWidth float64
			}{
				{name: "min-width-clamps", width: "60px", minWidth: "80px", maxWidth: "100px", wantWidth: 80},
				{name: "max-width-clamps", width: "120px", minWidth: "80px", maxWidth: "90px", wantWidth: 90},
			} {
				t.Run(direction+"/"+strings.ReplaceAll(display, " ", "_")+"/"+sizing.name, func(t *testing.T) {
					source := fmt.Sprintf(`<html><head><style>
						html, body { margin: 0; }
						.parent { display: flow-root; width: 240px; direction: %s; }
						.atomic { display: %s; width: %s; min-width: %s; max-width: %s; margin-left: 13px; margin-right: 17px; }
						.child { height: 10px; }
					</style></head><body><div class="parent"><div class="atomic"><div class="child"></div></div></div></body></html>`,
						direction, display, sizing.width, sizing.minWidth, sizing.maxWidth)
					doc, err := parseDocument(strings.NewReader(source))
					if err != nil { t.Fatal(err) }
					boxes, err := doc.Layout(800, 600)
					if err != nil { t.Fatal(err) }
					parent := boxes[0].Children[0].Children[0]
					if len(parent.Children) != 1 {
						t.Fatalf("parent child boxes = %d, want one atomic inline flow-root", len(parent.Children))
					}
					atomic := parent.Children[0]
					if atomic.Content.Width != sizing.wantWidth || atomic.Content.Height != 10 || len(atomic.Children) != 1 {
						t.Errorf("atomic content = %vx%v with %d children, want %vx10 with one child", atomic.Content.Width, atomic.Content.Height, len(atomic.Children), sizing.wantWidth)
					}
					if atomic.MarginLeft != 13 || atomic.MarginRight != 17 {
						t.Errorf("fixed margins = %v/%v, want 13/17 after width clamping", atomic.MarginLeft, atomic.MarginRight)
					}
					if wantX := parent.Content.X + 13; atomic.Content.X != wantX {
						t.Errorf("atomic content X = %v, want %v after width clamping", atomic.Content.X, wantX)
					}
				})
			}
		}
	}
}


// Stage 1712: border-box min/max width constraints must subtract padding
// and borders without changing atomic inline used margins or placement.
func TestLayoutModernInlineFlowRootsKeepFixedMarginsAcrossBorderBoxClamping(t *testing.T) {
	for _, direction := range []string{"ltr", "rtl"} {
		for _, display := range []string{"inline flow-root", "flow-root inline"} {
			for _, sizing := range []struct {
				name, width, minWidth, maxWidth string
				wantContentWidth float64
			}{
				{name: "min-width-clamps-border-box", width: "60px", minWidth: "100px", maxWidth: "120px", wantContentWidth: 90},
				{name: "max-width-clamps-border-box", width: "140px", minWidth: "80px", maxWidth: "100px", wantContentWidth: 90},
			} {
				t.Run(direction+"/"+strings.ReplaceAll(display, " ", "_")+"/"+sizing.name, func(t *testing.T) {
					source := fmt.Sprintf(`<html><head><style>
						html, body { margin: 0; }
						.parent { display: flow-root; width: 260px; direction: %s; }
						.atomic { display: %s; box-sizing: border-box; width: %s; min-width: %s; max-width: %s; padding: 3px; border: 2px solid; margin-left: 13px; margin-right: 17px; }
						.child { height: 10px; }
					</style></head><body><div class="parent"><div class="atomic"><div class="child"></div></div></div></body></html>`,
						direction, display, sizing.width, sizing.minWidth, sizing.maxWidth)
					doc, err := parseDocument(strings.NewReader(source))
					if err != nil { t.Fatal(err) }
					boxes, err := doc.Layout(800, 600)
					if err != nil { t.Fatal(err) }
					parent := boxes[0].Children[0].Children[0]
					if len(parent.Children) != 1 {
						t.Fatalf("parent child boxes = %d, want one atomic inline flow-root", len(parent.Children))
					}
					atomic := parent.Children[0]
					if atomic.Content.Width != sizing.wantContentWidth || len(atomic.Children) != 1 {
						t.Errorf("atomic content width = %v with %d children, want %v with one child", atomic.Content.Width, len(atomic.Children), sizing.wantContentWidth)
					}
					if atomic.PaddingLeft != 3 || atomic.PaddingRight != 3 || atomic.BorderLeft != 2 || atomic.BorderRight != 2 {
						t.Errorf("horizontal edges padding=%v/%v border=%v/%v, want 3/3 and 2/2", atomic.PaddingLeft, atomic.PaddingRight, atomic.BorderLeft, atomic.BorderRight)
					}
					if atomic.MarginLeft != 13 || atomic.MarginRight != 17 {
						t.Errorf("fixed margins = %v/%v, want 13/17 after border-box clamping", atomic.MarginLeft, atomic.MarginRight)
					}
					if wantX := parent.Content.X + 13 + 2 + 3; atomic.Content.X != wantX {
						t.Errorf("atomic content X = %v, want %v after border-box clamping", atomic.Content.X, wantX)
					}
				})
			}
		}
	}
}


// Stage 1713: percentage width constraints on atomic inline flow-root boxes
// must resolve against the containing block while preserving fixed margins.
func TestLayoutModernInlineFlowRootsKeepFixedMarginsAcrossPercentageWidthClamping(t *testing.T) {
	for _, direction := range []string{"ltr", "rtl"} {
		for _, display := range []string{"inline flow-root", "flow-root inline"} {
			for _, sizing := range []struct {
				name, width, minWidth, maxWidth string
				wantWidth float64
			}{
				{name: "percentage-min-width", width: "40%", minWidth: "60%", maxWidth: "80%", wantWidth: 156},
				{name: "percentage-max-width", width: "90%", minWidth: "20%", maxWidth: "70%", wantWidth: 182},
			} {
				t.Run(direction+"/"+strings.ReplaceAll(display, " ", "_")+"/"+sizing.name, func(t *testing.T) {
					source := fmt.Sprintf(`<html><head><style>
						html, body { margin: 0; }
						.parent { display: flow-root; width: 260px; direction: %s; }
						.atomic { display: %s; width: %s; min-width: %s; max-width: %s; margin-left: 13px; margin-right: 17px; }
						.child { height: 10px; }
					</style></head><body><div class="parent"><div class="atomic"><div class="child"></div></div></div></body></html>`,
						direction, display, sizing.width, sizing.minWidth, sizing.maxWidth)
					doc, err := parseDocument(strings.NewReader(source))
					if err != nil { t.Fatal(err) }
					boxes, err := doc.Layout(800, 600)
					if err != nil { t.Fatal(err) }
					parent := boxes[0].Children[0].Children[0]
					if len(parent.Children) != 1 {
						t.Fatalf("parent child boxes = %d, want one atomic inline flow-root", len(parent.Children))
					}
					atomic := parent.Children[0]
					if atomic.Content.Width != sizing.wantWidth || atomic.Content.Height != 10 || len(atomic.Children) != 1 {
						t.Errorf("atomic content = %vx%v with %d children, want %vx10 with one child", atomic.Content.Width, atomic.Content.Height, len(atomic.Children), sizing.wantWidth)
					}
					if atomic.MarginLeft != 13 || atomic.MarginRight != 17 {
						t.Errorf("fixed margins = %v/%v, want 13/17 after percentage width clamping", atomic.MarginLeft, atomic.MarginRight)
					}
					if wantX := parent.Content.X + 13; atomic.Content.X != wantX {
						t.Errorf("atomic content X = %v, want %v after percentage width clamping", atomic.Content.X, wantX)
					}
				})
			}
		}
	}
}


// Stage 1714: percentage border-box constraints must resolve before the
// padding/border subtraction, while preserving atomic inline fixed margins.
func TestLayoutModernInlineFlowRootsKeepFixedMarginsAcrossPercentageBorderBoxClamping(t *testing.T) {
	for _, direction := range []string{"ltr", "rtl"} {
		for _, display := range []string{"inline flow-root", "flow-root inline"} {
			for _, sizing := range []struct {
				name, width, minWidth, maxWidth string
				wantContentWidth float64
			}{
				{name: "percentage-min-width", width: "40%", minWidth: "60%", maxWidth: "80%", wantContentWidth: 146},
				{name: "percentage-max-width", width: "90%", minWidth: "20%", maxWidth: "70%", wantContentWidth: 172},
			} {
				t.Run(direction+"/"+strings.ReplaceAll(display, " ", "_")+"/"+sizing.name, func(t *testing.T) {
					source := fmt.Sprintf(`<html><head><style>
						html, body { margin: 0; }
						.parent { display: flow-root; width: 260px; direction: %s; }
						.atomic { display: %s; box-sizing: border-box; width: %s; min-width: %s; max-width: %s; padding: 3px; border: 2px solid; margin-left: 13px; margin-right: 17px; }
						.child { height: 10px; }
					</style></head><body><div class="parent"><div class="atomic"><div class="child"></div></div></div></body></html>`,
						direction, display, sizing.width, sizing.minWidth, sizing.maxWidth)
					doc, err := parseDocument(strings.NewReader(source))
					if err != nil { t.Fatal(err) }
					boxes, err := doc.Layout(800, 600)
					if err != nil { t.Fatal(err) }
					parent := boxes[0].Children[0].Children[0]
					if len(parent.Children) != 1 {
						t.Fatalf("parent child boxes = %d, want one atomic inline flow-root", len(parent.Children))
					}
					atomic := parent.Children[0]
					if atomic.Content.Width != sizing.wantContentWidth || len(atomic.Children) != 1 {
						t.Errorf("atomic content width = %v with %d children, want %v with one child", atomic.Content.Width, len(atomic.Children), sizing.wantContentWidth)
					}
					if atomic.PaddingLeft != 3 || atomic.PaddingRight != 3 || atomic.BorderLeft != 2 || atomic.BorderRight != 2 {
						t.Errorf("horizontal edges padding=%v/%v border=%v/%v, want 3/3 and 2/2", atomic.PaddingLeft, atomic.PaddingRight, atomic.BorderLeft, atomic.BorderRight)
					}
					if atomic.MarginLeft != 13 || atomic.MarginRight != 17 {
						t.Errorf("fixed margins = %v/%v, want 13/17", atomic.MarginLeft, atomic.MarginRight)
					}
					if wantX := parent.Content.X + 13 + 2 + 3; atomic.Content.X != wantX {
						t.Errorf("atomic content X = %v, want %v", atomic.Content.X, wantX)
					}
				})
			}
		}
	}
}


// Stage 1715: auto horizontal margins stay zero when percentage border-box
// constraints clamp an atomic inline flow-root in either writing direction.
func TestLayoutModernInlineFlowRootsKeepAutoMarginsZeroAcrossPercentageBorderBoxClamping(t *testing.T) {
	for _, direction := range []string{"ltr", "rtl"} {
		for _, display := range []string{"inline flow-root", "flow-root inline"} {
			for _, sizing := range []struct {
				name, width, minWidth, maxWidth string
				wantContentWidth float64
			}{
				{name: "min-width-clamps", width: "40%", minWidth: "60%", maxWidth: "80%", wantContentWidth: 146},
				{name: "max-width-clamps", width: "90%", minWidth: "20%", maxWidth: "70%", wantContentWidth: 172},
			} {
				t.Run(direction+"/"+strings.ReplaceAll(display, " ", "_")+"/"+sizing.name, func(t *testing.T) {
					source := fmt.Sprintf(`<html><head><style>
						html, body { margin: 0; }
						.parent { display: flow-root; width: 260px; direction: %s; }
						.atomic { display: %s; box-sizing: border-box; width: %s; min-width: %s; max-width: %s; padding: 3px; border: 2px solid; margin-left: auto; margin-right: auto; }
						.child { height: 10px; }
					</style></head><body><div class="parent"><div class="atomic"><div class="child"></div></div></div></body></html>`,
						direction, display, sizing.width, sizing.minWidth, sizing.maxWidth)
					doc, err := parseDocument(strings.NewReader(source))
					if err != nil { t.Fatal(err) }
					boxes, err := doc.Layout(800, 600)
					if err != nil { t.Fatal(err) }
					parent := boxes[0].Children[0].Children[0]
					if len(parent.Children) != 1 {
						t.Fatalf("parent child boxes = %d, want one atomic inline flow-root", len(parent.Children))
					}
					atomic := parent.Children[0]
					if atomic.Content.Width != sizing.wantContentWidth || len(atomic.Children) != 1 {
						t.Errorf("atomic content width = %v with %d children, want %v with one child", atomic.Content.Width, len(atomic.Children), sizing.wantContentWidth)
					}
					if atomic.MarginLeft != 0 || atomic.MarginRight != 0 {
						t.Errorf("auto margins = %v/%v, want 0/0 for atomic inline-level box", atomic.MarginLeft, atomic.MarginRight)
					}
					if wantX := parent.Content.X + 2 + 3; atomic.Content.X != wantX {
						t.Errorf("atomic content X = %v, want %v with zero auto margin and border-box edges", atomic.Content.X, wantX)
					}
				})
			}
		}
	}
}


// Stage 1716: percentage padding on border-box atomic inline flow-root boxes
// resolves against the containing block before min/max width edge subtraction.
func TestLayoutModernInlineFlowRootsResolvePercentagePaddingWithBorderBoxClamping(t *testing.T) {
	for _, direction := range []string{"ltr", "rtl"} {
		for _, display := range []string{"inline flow-root", "flow-root inline"} {
			for _, sizing := range []struct {
				name, width, minWidth, maxWidth string
				wantContentWidth float64
			}{
				{name: "percentage-min-width", width: "40%", minWidth: "60%", maxWidth: "80%", wantContentWidth: 136.4},
				{name: "percentage-max-width", width: "90%", minWidth: "20%", maxWidth: "70%", wantContentWidth: 162.4},
			} {
				t.Run(direction+"/"+strings.ReplaceAll(display, " ", "_")+"/"+sizing.name, func(t *testing.T) {
					source := fmt.Sprintf(`<html><head><style>
						html, body { margin: 0; }
						.parent { display: flow-root; width: 260px; direction: %s; }
						.atomic { display: %s; box-sizing: border-box; width: %s; min-width: %s; max-width: %s; padding-left: 3%%; padding-right: 3%%; border-left: 2px solid; border-right: 2px solid; margin-left: 13px; margin-right: 17px; }
						.child { height: 10px; }
					</style></head><body><div class="parent"><div class="atomic"><div class="child"></div></div></div></body></html>`,
						direction, display, sizing.width, sizing.minWidth, sizing.maxWidth)
					doc, err := parseDocument(strings.NewReader(source))
					if err != nil { t.Fatal(err) }
					computed, err := doc.ComputedStyle(".atomic")
					if err != nil { t.Fatal(err) }
					if direction == "rtl" {
						left, _ := computed.Get("padding-left")
						right, _ := computed.Get("padding-right")
						if left != "3%" || right != "3%" {
							t.Errorf("RTL computed horizontal padding = %q/%q, want 3%%/3%% before layout", left, right)
						}
					}
					boxes, err := doc.Layout(800, 600)
					if err != nil { t.Fatal(err) }
					parent := boxes[0].Children[0].Children[0]
					if len(parent.Children) != 1 {
						t.Fatalf("parent child boxes = %d, want one atomic inline flow-root", len(parent.Children))
					}
					atomic := parent.Children[0]
					if atomic.Content.Width != sizing.wantContentWidth || len(atomic.Children) != 1 {
						t.Errorf("atomic content width = %v with %d children, want %v with one child", atomic.Content.Width, len(atomic.Children), sizing.wantContentWidth)
					}
					if atomic.PaddingLeft != 7.8 || atomic.PaddingRight != 7.8 || atomic.BorderLeft != 2 || atomic.BorderRight != 2 {
						t.Errorf("horizontal edges padding=%v/%v border=%v/%v, want 7.8/7.8 and 2/2", atomic.PaddingLeft, atomic.PaddingRight, atomic.BorderLeft, atomic.BorderRight)
					}
					if atomic.MarginLeft != 13 || atomic.MarginRight != 17 {
						t.Errorf("fixed margins = %v/%v, want 13/17", atomic.MarginLeft, atomic.MarginRight)
					}
					if wantX := parent.Content.X + 13 + 2 + 7.8; atomic.Content.X != wantX {
						t.Errorf("atomic content X = %v, want %v after percentage padding resolution", atomic.Content.X, wantX)
					}
				})
			}
		}
	}
}

// Stage 1717: vertical percentage padding on atomic inline flow-root boxes
// resolves against the containing block's width and participates in border-box
// height geometry.
func TestLayoutModernInlineFlowRootsResolveVerticalPercentagePaddingAgainstContainingWidth(t *testing.T) {
	for _, display := range []string{"inline flow-root", "flow-root inline"} {
		t.Run(strings.ReplaceAll(display, " ", "_"), func(t *testing.T) {
			source := fmt.Sprintf(`<html><head><style>
				html, body { margin: 0; }
				.parent { display: flow-root; width: 260px; }
				.atomic { display: %s; box-sizing: border-box; width: 100px; height: 80px; padding-top: 5%%; padding-bottom: 10%%; border-top: 2px solid; border-bottom: 3px solid; }
				.child { height: 10px; }
			</style></head><body><div class="parent"><div class="atomic"><div class="child"></div></div></div></body></html>`, display)
			doc, err := parseDocument(strings.NewReader(source))
			if err != nil { t.Fatal(err) }
			boxes, err := doc.Layout(800, 600)
			if err != nil { t.Fatal(err) }
			parent := boxes[0].Children[0].Children[0]
			if len(parent.Children) != 1 { t.Fatalf("parent child boxes = %d, want one atomic inline flow-root", len(parent.Children)) }
			atomic := parent.Children[0]
			if atomic.PaddingTop != 13 || atomic.PaddingBottom != 26 {
				t.Errorf("vertical percentage padding = %v/%v, want 13/26 (percentages of 260px containing width)", atomic.PaddingTop, atomic.PaddingBottom)
			}
			if atomic.Content.Height != 36 {
				t.Errorf("content height = %v, want 36 after subtracting 13px + 26px padding and 2px + 3px borders from 80px border-box height", atomic.Content.Height)
			}
		})
	}
}


// Stage 1719: vertical percentage padding remains width-relative when
// percentage border-box min/max constraints clamp an atomic inline flow-root.
func TestLayoutModernInlineFlowRootsKeepVerticalPercentagePaddingAcrossBorderBoxClamping(t *testing.T) {
	for _, direction := range []string{"ltr", "rtl"} {
		for _, display := range []string{"inline flow-root", "flow-root inline"} {
			for _, sizing := range []struct {
				name, width, minWidth, maxWidth string
				wantContentWidth float64
			}{
				{name: "percentage-min-width", width: "40%", minWidth: "60%", maxWidth: "80%", wantContentWidth: 156},
				{name: "percentage-max-width", width: "90%", minWidth: "20%", maxWidth: "70%", wantContentWidth: 182},
			} {
				t.Run(direction+"/"+strings.ReplaceAll(display, " ", "_")+"/"+sizing.name, func(t *testing.T) {
					source := fmt.Sprintf(`<html><head><style>
						html, body { margin: 0; }
						.parent { display: flow-root; width: 260px; direction: %s; }
						.atomic { display: %s; box-sizing: border-box; width: %s; min-width: %s; max-width: %s; height: 80px; padding-top: 5%%; padding-bottom: 10%%; border-top: 2px solid; border-bottom: 3px solid; }
						.child { height: 10px; }
					</style></head><body><div class="parent"><div class="atomic"><div class="child"></div></div></div></body></html>`,
						direction, display, sizing.width, sizing.minWidth, sizing.maxWidth)
					doc, err := parseDocument(strings.NewReader(source))
					if err != nil { t.Fatal(err) }
					boxes, err := doc.Layout(800, 600)
					if err != nil { t.Fatal(err) }
					parent := boxes[0].Children[0].Children[0]
					if len(parent.Children) != 1 { t.Fatalf("parent child boxes = %d, want one atomic inline flow-root", len(parent.Children)) }
					atomic := parent.Children[0]
					if atomic.Content.Width != sizing.wantContentWidth {
						t.Errorf("content width = %v, want %v after percentage border-box clamping", atomic.Content.Width, sizing.wantContentWidth)
					}
					if atomic.PaddingTop != 13 || atomic.PaddingBottom != 26 || atomic.Content.Height != 36 {
						t.Errorf("vertical geometry padding=%v/%v content height=%v, want 13/26/36 using 260px containing width", atomic.PaddingTop, atomic.PaddingBottom, atomic.Content.Height)
					}
					if atomic.BorderTop != 2 || atomic.BorderBottom != 3 || len(atomic.Children) != 1 {
						t.Errorf("vertical borders=%v/%v children=%d, want 2/3 and one child", atomic.BorderTop, atomic.BorderBottom, len(atomic.Children))
					}
				})
			}
		}
	}
}


// Stage 1720: percentages on all padding sides use the nearest containing
// block's content width, not a wider ancestor's width.
func TestLayoutModernInlineFlowRootsResolvePercentagePaddingAgainstNestedContainingBlockWidth(t *testing.T) {
	for _, direction := range []string{"ltr", "rtl"} {
		for _, display := range []string{"inline flow-root", "flow-root inline"} {
			t.Run(direction+"/"+strings.ReplaceAll(display, " ", "_"), func(t *testing.T) {
				source := fmt.Sprintf(`<html><head><style>
					html, body { margin: 0; }
					.outer { display: flow-root; width: 400px; }
					.parent { display: flow-root; width: 200px; direction: %s; }
					.atomic { display: %s; box-sizing: border-box; width: 100px; height: 100px; padding: 10%%; border: 2px solid; }
					.child { height: 10px; }
				</style></head><body><div class="outer"><div class="parent"><div class="atomic"><div class="child"></div></div></div></div></body></html>`, direction, display)
				doc, err := parseDocument(strings.NewReader(source))
				if err != nil { t.Fatal(err) }
				boxes, err := doc.Layout(800, 600)
				if err != nil { t.Fatal(err) }
				outer := boxes[0].Children[0].Children[0]
				if len(outer.Children) != 1 { t.Fatalf("outer child boxes = %d, want one parent", len(outer.Children)) }
				parent := outer.Children[0]
				if len(parent.Children) != 1 { t.Fatalf("parent child boxes = %d, want one atomic inline flow-root", len(parent.Children)) }
				atomic := parent.Children[0]
				if atomic.PaddingTop != 20 || atomic.PaddingRight != 20 || atomic.PaddingBottom != 20 || atomic.PaddingLeft != 20 {
					t.Errorf("padding top/right/bottom/left = %v/%v/%v/%v, want 20px each (10%% of 200px containing block)", atomic.PaddingTop, atomic.PaddingRight, atomic.PaddingBottom, atomic.PaddingLeft)
				}
				if atomic.Content.Width != 56 || atomic.Content.Height != 56 {
					t.Errorf("content size = %v x %v, want 56 x 56 after subtracting 20px padding and 2px borders on each axis", atomic.Content.Width, atomic.Content.Height)
				}
				if atomic.BorderTop != 2 || atomic.BorderRight != 2 || atomic.BorderBottom != 2 || atomic.BorderLeft != 2 || len(atomic.Children) != 1 {
					t.Errorf("borders = %v/%v/%v/%v children=%d, want 2px on each edge and one child", atomic.BorderTop, atomic.BorderRight, atomic.BorderBottom, atomic.BorderLeft, len(atomic.Children))
				}
			})
		}
	}
}


// Stage 1721: descendants resolve percentage padding against the used content
// width after the containing block's own percentage min/max width clamping.
func TestLayoutModernInlineFlowRootsResolvePercentagePaddingAgainstClampedParentContentWidth(t *testing.T) {
	for _, direction := range []string{"ltr", "rtl"} {
		for _, display := range []string{"inline flow-root", "flow-root inline"} {
			t.Run(direction+"/"+strings.ReplaceAll(display, " ", "_"), func(t *testing.T) {
				source := fmt.Sprintf(`<html><head><style>
					html, body { margin: 0; }
					.outer { display: flow-root; width: 400px; }
					.parent { display: flow-root; box-sizing: border-box; width: 50%%; min-width: 60%%; max-width: 80%%; direction: %s; }
					.atomic { display: %s; box-sizing: border-box; width: 100px; height: 100px; padding: 10%%; border: 2px solid; }
					.child { height: 10px; }
				</style></head><body><div class="outer"><div class="parent"><div class="atomic"><div class="child"></div></div></div></div></body></html>`, direction, display)
				doc, err := parseDocument(strings.NewReader(source))
				if err != nil { t.Fatal(err) }
				boxes, err := doc.Layout(800, 600)
				if err != nil { t.Fatal(err) }
				outer := boxes[0].Children[0].Children[0]
				if len(outer.Children) != 1 { t.Fatalf("outer child boxes = %d, want one clamped parent", len(outer.Children)) }
				parent := outer.Children[0]
				if parent.Content.Width != 240 {
					t.Errorf("parent content width = %v, want 240 after 50%% width is raised to 60%% of 400px", parent.Content.Width)
				}
				if len(parent.Children) != 1 { t.Fatalf("parent child boxes = %d, want one atomic inline flow-root", len(parent.Children)) }
				atomic := parent.Children[0]
				if atomic.PaddingTop != 24 || atomic.PaddingRight != 24 || atomic.PaddingBottom != 24 || atomic.PaddingLeft != 24 {
					t.Errorf("child padding = %v/%v/%v/%v, want 24px each (10%% of clamped 240px parent content width)", atomic.PaddingTop, atomic.PaddingRight, atomic.PaddingBottom, atomic.PaddingLeft)
				}
				if atomic.Content.Width != 48 || atomic.Content.Height != 48 {
					t.Errorf("child content size = %v x %v, want 48 x 48 after padding and borders are subtracted from its 100px border-box", atomic.Content.Width, atomic.Content.Height)
				}
				if atomic.BorderTop != 2 || atomic.BorderRight != 2 || atomic.BorderBottom != 2 || atomic.BorderLeft != 2 || len(atomic.Children) != 1 {
					t.Errorf("child borders = %v/%v/%v/%v children=%d, want 2px each and one child", atomic.BorderTop, atomic.BorderRight, atomic.BorderBottom, atomic.BorderLeft, len(atomic.Children))
				}
			})
		}
	}
}


// Stage 1722: descendants resolve percentage padding against a parent's
// final content width after max-width contracts its percentage border-box.
func TestLayoutModernInlineFlowRootsResolvePercentagePaddingAgainstMaxClampedParentContentWidth(t *testing.T) {
	for _, direction := range []string{"ltr", "rtl"} {
		for _, display := range []string{"inline flow-root", "flow-root inline"} {
			t.Run(direction+"/"+strings.ReplaceAll(display, " ", "_"), func(t *testing.T) {
				source := fmt.Sprintf(`<html><head><style>
					html, body { margin: 0; }
					.outer { display: flow-root; width: 400px; }
					.parent { display: flow-root; box-sizing: border-box; width: 80%%; min-width: 20%%; max-width: 40%%; direction: %s; }
					.atomic { display: %s; box-sizing: border-box; width: 100px; height: 100px; padding: 10%%; border: 2px solid; }
					.child { height: 10px; }
				</style></head><body><div class="outer"><div class="parent"><div class="atomic"><div class="child"></div></div></div></div></body></html>`, direction, display)
				doc, err := parseDocument(strings.NewReader(source))
				if err != nil { t.Fatal(err) }
				boxes, err := doc.Layout(800, 600)
				if err != nil { t.Fatal(err) }
				outer := boxes[0].Children[0].Children[0]
				if len(outer.Children) != 1 { t.Fatalf("outer child boxes = %d, want one max-width-clamped parent", len(outer.Children)) }
				parent := outer.Children[0]
				if parent.Content.Width != 160 {
					t.Errorf("parent content width = %v, want 160 after 80%% width is clamped to 40%% of 400px", parent.Content.Width)
				}
				if len(parent.Children) != 1 { t.Fatalf("parent child boxes = %d, want one atomic inline flow-root", len(parent.Children)) }
				atomic := parent.Children[0]
				if atomic.PaddingTop != 16 || atomic.PaddingRight != 16 || atomic.PaddingBottom != 16 || atomic.PaddingLeft != 16 {
					t.Errorf("child padding = %v/%v/%v/%v, want 16px each (10%% of max-width-clamped 160px parent content width)", atomic.PaddingTop, atomic.PaddingRight, atomic.PaddingBottom, atomic.PaddingLeft)
				}
				if atomic.Content.Width != 64 || atomic.Content.Height != 64 {
					t.Errorf("child content size = %v x %v, want 64 x 64 after padding and borders are subtracted from its 100px border-box", atomic.Content.Width, atomic.Content.Height)
				}
				if atomic.BorderTop != 2 || atomic.BorderRight != 2 || atomic.BorderBottom != 2 || atomic.BorderLeft != 2 || len(atomic.Children) != 1 {
					t.Errorf("child borders = %v/%v/%v/%v children=%d, want 2px each and one child", atomic.BorderTop, atomic.BorderRight, atomic.BorderBottom, atomic.BorderLeft, len(atomic.Children))
				}
			})
		}
	}
}


// Stage 1723: a descendant's percentage padding uses the containing block's
// content width, excluding the containing block's own border-box edges.
func TestLayoutModernInlineFlowRootsResolvePercentagePaddingAgainstParentContentBox(t *testing.T) {
	for _, direction := range []string{"ltr", "rtl"} {
		for _, display := range []string{"inline flow-root", "flow-root inline"} {
			t.Run(direction+"/"+strings.ReplaceAll(display, " ", "_"), func(t *testing.T) {
				source := fmt.Sprintf(`<html><head><style>
					html, body { margin: 0; }
					.outer { display: flow-root; width: 400px; }
					.parent { display: flow-root; box-sizing: border-box; width: 50%%; padding: 10px; border: 2px solid; direction: %s; }
					.atomic { display: %s; box-sizing: border-box; width: 100px; height: 100px; padding: 10%%; border: 2px solid; }
					.child { height: 10px; }
				</style></head><body><div class="outer"><div class="parent"><div class="atomic"><div class="child"></div></div></div></div></body></html>`, direction, display)
				doc, err := parseDocument(strings.NewReader(source))
				if err != nil { t.Fatal(err) }
				boxes, err := doc.Layout(800, 600)
				if err != nil { t.Fatal(err) }
				outer := boxes[0].Children[0].Children[0]
				if len(outer.Children) != 1 { t.Fatalf("outer child boxes = %d, want one border-box parent", len(outer.Children)) }
				parent := outer.Children[0]
				if parent.Content.Width != 176 {
					t.Errorf("parent content width = %v, want 176 after subtracting 20px padding and 4px borders from its 200px border-box", parent.Content.Width)
				}
				if len(parent.Children) != 1 { t.Fatalf("parent child boxes = %d, want one atomic inline flow-root", len(parent.Children)) }
				atomic := parent.Children[0]
				const childPadding = 17.6
				if atomic.PaddingTop != childPadding || atomic.PaddingRight != childPadding || atomic.PaddingBottom != childPadding || atomic.PaddingLeft != childPadding {
					t.Errorf("child padding = %v/%v/%v/%v, want 17.6px each (10%% of parent content width 176px)", atomic.PaddingTop, atomic.PaddingRight, atomic.PaddingBottom, atomic.PaddingLeft)
				}
				const childContentSize = 60.8
				if atomic.Content.Width != childContentSize || atomic.Content.Height != childContentSize {
					t.Errorf("child content size = %v x %v, want 60.8 x 60.8 after subtracting percentage padding and 2px borders", atomic.Content.Width, atomic.Content.Height)
				}
				if parent.PaddingTop != 10 || parent.PaddingRight != 10 || parent.PaddingBottom != 10 || parent.PaddingLeft != 10 ||
					parent.BorderTop != 2 || parent.BorderRight != 2 || parent.BorderBottom != 2 || parent.BorderLeft != 2 {
					t.Errorf("parent padding=%v/%v/%v/%v borders=%v/%v/%v/%v, want 10px padding and 2px borders on every edge", parent.PaddingTop, parent.PaddingRight, parent.PaddingBottom, parent.PaddingLeft, parent.BorderTop, parent.BorderRight, parent.BorderBottom, parent.BorderLeft)
				}
				if atomic.BorderTop != 2 || atomic.BorderRight != 2 || atomic.BorderBottom != 2 || atomic.BorderLeft != 2 || len(atomic.Children) != 1 {
					t.Errorf("child borders=%v/%v/%v/%v children=%d, want 2px borders and one child", atomic.BorderTop, atomic.BorderRight, atomic.BorderBottom, atomic.BorderLeft, len(atomic.Children))
				}
			})
		}
	}
}


// Stage 1724: percentage padding on a border-box containing block participates
// in its own width calculation before descendants resolve percentages.
func TestLayoutModernInlineFlowRootsResolveDescendantPaddingAfterParentPercentagePadding(t *testing.T) {
	for _, direction := range []string{"ltr", "rtl"} {
		for _, display := range []string{"inline flow-root", "flow-root inline"} {
			t.Run(direction+"/"+strings.ReplaceAll(display, " ", "_"), func(t *testing.T) {
				source := fmt.Sprintf(`<html><head><style>
					html, body { margin: 0; }
					.outer { display: flow-root; width: 400px; }
					.parent { display: flow-root; box-sizing: border-box; width: 50%%; padding: 10%%; border: 2px solid; direction: %s; }
					.atomic { display: %s; box-sizing: border-box; width: 100px; height: 100px; padding: 10%%; border: 2px solid; }
					.child { height: 10px; }
				</style></head><body><div class="outer"><div class="parent"><div class="atomic"><div class="child"></div></div></div></div></body></html>`, direction, display)
				doc, err := parseDocument(strings.NewReader(source))
				if err != nil { t.Fatal(err) }
				boxes, err := doc.Layout(800, 600)
				if err != nil { t.Fatal(err) }
				outer := boxes[0].Children[0].Children[0]
				if len(outer.Children) != 1 { t.Fatalf("outer child boxes = %d, want one percentage-padded parent", len(outer.Children)) }
				parent := outer.Children[0]
				if parent.Content.Width != 116 {
					t.Errorf("parent content width = %v, want 116 after subtracting 40px horizontal percentage padding and 2px borders from its 200px border-box", parent.Content.Width)
				}
				if parent.PaddingTop != 40 || parent.PaddingRight != 40 || parent.PaddingBottom != 40 || parent.PaddingLeft != 40 {
					t.Errorf("parent padding = %v/%v/%v/%v, want 40px each (10%% of the 400px ancestor content width)", parent.PaddingTop, parent.PaddingRight, parent.PaddingBottom, parent.PaddingLeft)
				}
				if len(parent.Children) != 1 { t.Fatalf("parent child boxes = %d, want one atomic inline flow-root", len(parent.Children)) }
				atomic := parent.Children[0]
				const childPadding = 11.6
				if atomic.PaddingTop != childPadding || atomic.PaddingRight != childPadding || atomic.PaddingBottom != childPadding || atomic.PaddingLeft != childPadding {
					t.Errorf("child padding = %v/%v/%v/%v, want 11.6px each (10%% of final 116px parent content width)", atomic.PaddingTop, atomic.PaddingRight, atomic.PaddingBottom, atomic.PaddingLeft)
				}
				const childContentSize = 72.8
				if atomic.Content.Width != childContentSize || atomic.Content.Height != childContentSize {
					t.Errorf("child content size = %v x %v, want 72.8 x 72.8 after subtracting percentage padding and borders from its 100px border-box", atomic.Content.Width, atomic.Content.Height)
				}
				if parent.BorderTop != 2 || parent.BorderRight != 2 || parent.BorderBottom != 2 || parent.BorderLeft != 2 ||
					atomic.BorderTop != 2 || atomic.BorderRight != 2 || atomic.BorderBottom != 2 || atomic.BorderLeft != 2 || len(atomic.Children) != 1 {
					t.Errorf("parent borders=%v/%v/%v/%v child borders=%v/%v/%v/%v children=%d, want 2px borders on both boxes and one child", parent.BorderTop, parent.BorderRight, parent.BorderBottom, parent.BorderLeft, atomic.BorderTop, atomic.BorderRight, atomic.BorderBottom, atomic.BorderLeft, len(atomic.Children))
				}
			})
		}
	}
}


// Stage 1725: descendant percentage padding follows the final content width
// after a percentage min-width clamp and percentage parent padding are applied.
func TestLayoutModernInlineFlowRootsResolveDescendantPaddingAfterMinWidthAndParentPadding(t *testing.T) {
	for _, direction := range []string{"ltr", "rtl"} {
		for _, display := range []string{"inline flow-root", "flow-root inline"} {
			t.Run(direction+"/"+strings.ReplaceAll(display, " ", "_"), func(t *testing.T) {
				source := fmt.Sprintf(`<html><head><style>
					html, body { margin: 0; }
					.outer { display: flow-root; width: 400px; }
					.parent { display: flow-root; box-sizing: border-box; width: 50%%; min-width: 60%%; padding: 10%%; border: 2px solid; direction: %s; }
					.atomic { display: %s; box-sizing: border-box; width: 100px; height: 100px; padding: 10%%; border: 2px solid; }
					.child { height: 10px; }
				</style></head><body><div class="outer"><div class="parent"><div class="atomic"><div class="child"></div></div></div></div></body></html>`, direction, display)
				doc, err := parseDocument(strings.NewReader(source))
				if err != nil { t.Fatal(err) }
				boxes, err := doc.Layout(800, 600)
				if err != nil { t.Fatal(err) }
				outer := boxes[0].Children[0].Children[0]
				if len(outer.Children) != 1 { t.Fatalf("outer child boxes = %d, want one min-width-clamped parent", len(outer.Children)) }
				parent := outer.Children[0]
				if parent.Content.Width != 156 {
					t.Errorf("parent content width = %v, want 156 after 50%% width is raised to 60%% (240px border-box), then subtracting 80px padding and 4px borders", parent.Content.Width)
				}
				if parent.PaddingTop != 40 || parent.PaddingRight != 40 || parent.PaddingBottom != 40 || parent.PaddingLeft != 40 {
					t.Errorf("parent padding = %v/%v/%v/%v, want 40px each (10%% of the 400px ancestor content width)", parent.PaddingTop, parent.PaddingRight, parent.PaddingBottom, parent.PaddingLeft)
				}
				if len(parent.Children) != 1 { t.Fatalf("parent child boxes = %d, want one atomic inline flow-root", len(parent.Children)) }
				atomic := parent.Children[0]
				const childPadding = 15.6
				if atomic.PaddingTop != childPadding || atomic.PaddingRight != childPadding || atomic.PaddingBottom != childPadding || atomic.PaddingLeft != childPadding {
					t.Errorf("child padding = %v/%v/%v/%v, want 15.6px each (10%% of final 156px parent content width)", atomic.PaddingTop, atomic.PaddingRight, atomic.PaddingBottom, atomic.PaddingLeft)
				}
				const childContentSize = 64.8
				if atomic.Content.Width != childContentSize || atomic.Content.Height != childContentSize {
					t.Errorf("child content size = %v x %v, want 64.8 x 64.8 after subtracting percentage padding and borders from its 100px border-box", atomic.Content.Width, atomic.Content.Height)
				}
				if parent.BorderTop != 2 || parent.BorderRight != 2 || parent.BorderBottom != 2 || parent.BorderLeft != 2 ||
					atomic.BorderTop != 2 || atomic.BorderRight != 2 || atomic.BorderBottom != 2 || atomic.BorderLeft != 2 || len(atomic.Children) != 1 {
					t.Errorf("parent borders=%v/%v/%v/%v child borders=%v/%v/%v/%v children=%d, want 2px borders on both boxes and one child", parent.BorderTop, parent.BorderRight, parent.BorderBottom, parent.BorderLeft, atomic.BorderTop, atomic.BorderRight, atomic.BorderBottom, atomic.BorderLeft, len(atomic.Children))
				}
			})
		}
	}
}


// Stage 1726: descendant percentage padding follows the final content width
// after a percentage max-width clamp and percentage parent padding are applied.
func TestLayoutModernInlineFlowRootsResolveDescendantPaddingAfterMaxWidthAndParentPadding(t *testing.T) {
	for _, direction := range []string{"ltr", "rtl"} {
		for _, display := range []string{"inline flow-root", "flow-root inline"} {
			t.Run(direction+"/"+strings.ReplaceAll(display, " ", "_"), func(t *testing.T) {
				source := fmt.Sprintf(`<html><head><style>
					html, body { margin: 0; }
					.outer { display: flow-root; width: 400px; }
					.parent { display: flow-root; box-sizing: border-box; width: 80%%; max-width: 60%%; padding: 10%%; border: 2px solid; direction: %s; }
					.atomic { display: %s; box-sizing: border-box; width: 100px; height: 100px; padding: 10%%; border: 2px solid; }
					.child { height: 10px; }
				</style></head><body><div class="outer"><div class="parent"><div class="atomic"><div class="child"></div></div></div></div></body></html>`, direction, display)
				doc, err := parseDocument(strings.NewReader(source))
				if err != nil { t.Fatal(err) }
				boxes, err := doc.Layout(800, 600)
				if err != nil { t.Fatal(err) }
				outer := boxes[0].Children[0].Children[0]
				if len(outer.Children) != 1 { t.Fatalf("outer child boxes = %d, want one max-width-clamped parent", len(outer.Children)) }
				parent := outer.Children[0]
				if parent.Content.Width != 156 {
					t.Errorf("parent content width = %v, want 156 after 80%% width is contracted to 60%% (240px border-box), then subtracting 80px padding and 4px borders", parent.Content.Width)
				}
				if parent.PaddingTop != 40 || parent.PaddingRight != 40 || parent.PaddingBottom != 40 || parent.PaddingLeft != 40 {
					t.Errorf("parent padding = %v/%v/%v/%v, want 40px each (10%% of the 400px ancestor content width)", parent.PaddingTop, parent.PaddingRight, parent.PaddingBottom, parent.PaddingLeft)
				}
				if len(parent.Children) != 1 { t.Fatalf("parent child boxes = %d, want one atomic inline flow-root", len(parent.Children)) }
				atomic := parent.Children[0]
				const childPadding = 15.6
				if atomic.PaddingTop != childPadding || atomic.PaddingRight != childPadding || atomic.PaddingBottom != childPadding || atomic.PaddingLeft != childPadding {
					t.Errorf("child padding = %v/%v/%v/%v, want 15.6px each (10%% of final 156px parent content width)", atomic.PaddingTop, atomic.PaddingRight, atomic.PaddingBottom, atomic.PaddingLeft)
				}
				const childContentSize = 64.8
				if atomic.Content.Width != childContentSize || atomic.Content.Height != childContentSize {
					t.Errorf("child content size = %v x %v, want 64.8 x 64.8 after subtracting percentage padding and borders from its 100px border-box", atomic.Content.Width, atomic.Content.Height)
				}
				if parent.BorderTop != 2 || parent.BorderRight != 2 || parent.BorderBottom != 2 || parent.BorderLeft != 2 ||
					atomic.BorderTop != 2 || atomic.BorderRight != 2 || atomic.BorderBottom != 2 || atomic.BorderLeft != 2 || len(atomic.Children) != 1 {
					t.Errorf("parent borders=%v/%v/%v/%v child borders=%v/%v/%v/%v children=%d, want 2px borders on both boxes and one child", parent.BorderTop, parent.BorderRight, parent.BorderBottom, parent.BorderLeft, atomic.BorderTop, atomic.BorderRight, atomic.BorderBottom, atomic.BorderLeft, len(atomic.Children))
				}
			})
		}
	}
}


// Stage 2119: inline images participate as atomic replaced boxes and use
// decoded intrinsic dimensions when CSS leaves one or both dimensions auto.
func TestLayoutInlineImageUsesIntrinsicDimensions(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><head><style>html,body{margin:0}</style></head><body><img id="photo" src="/photo.png"></body></html>`))
	if err != nil { t.Fatal(err) }
	source := image.NewRGBA(image.Rect(0, 0, 80, 40))
	doc.setImageResource(doc.QuerySelector("img").node, source)
	boxes, err := doc.Layout(320, 200)
	if err != nil { t.Fatal(err) }
	if len(boxes) != 1 || len(boxes[0].Children) != 1 { t.Fatalf("root layout = %#v", boxes) }
	body := boxes[0].Children[0]
	if len(body.Children) != 1 { t.Fatalf("body child boxes = %d, want one inline image", len(body.Children)) }
	img := body.Children[0]
	if img.TagName != "img" || img.Content.Width != 80 || img.Content.Height != 40 {
		t.Fatalf("inline image content box = %+v, want 80x40", img.Content)
	}
}

func TestLayoutInlineImagePreservesAspectRatioForCSSWidth(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><head><style>html,body{margin:0} img{width:40px;height:auto}</style></head><body><img id="photo" src="/photo.png"></body></html>`))
	if err != nil { t.Fatal(err) }
	source := image.NewRGBA(image.Rect(0, 0, 80, 40))
	doc.setImageResource(doc.QuerySelector("img").node, source)
	boxes, err := doc.Layout(320, 200)
	if err != nil { t.Fatal(err) }
	img := boxes[0].Children[0].Children[0]
	if img.Content.Width != 40 || img.Content.Height != 20 {
		t.Fatalf("scaled image content box = %+v, want 40x20", img.Content)
	}
}


func TestLayoutInlineImagePreservesAspectRatioForCSSHeight(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><head><style>html,body{margin:0} img{width:auto;height:20px}</style></head><body><img id="photo" src="/photo.png"></body></html>`))
	if err != nil { t.Fatal(err) }
	source := image.NewRGBA(image.Rect(0, 0, 80, 40))
	doc.setImageResource(doc.QuerySelector("img").node, source)
	boxes, err := doc.Layout(320, 200)
	if err != nil { t.Fatal(err) }
	img := boxes[0].Children[0].Children[0]
	if img.Content.Width != 40 || img.Content.Height != 20 {
		t.Fatalf("height-scaled image content box = %+v, want 40x20", img.Content)
	}
}


// HTML dimension attributes remain effective when only one intrinsic axis is
// available (for example, before the image resource has decoded).
func TestLayoutInlineImageHTMLDimensionsRequireNonNegativeIntegers(t *testing.T) {
	for _, tc := range []struct {
		value string
		want float64
	}{
		{value: "48", want: 48},
		{value: " 24 ", want: 24},
		{value: "0", want: 0},
		{value: "-1", want: 0},
		{value: "24.5", want: 0},
		{value: "24px", want: 0},
	} {
		if got := htmlImageDimension(tc.value); got != tc.want {
			t.Errorf("htmlImageDimension(%q) = %v, want %v", tc.value, got, tc.want)
		}
	}
}

func TestLayoutInlineImageHonorsSingleHTMLDimensionAttribute(t *testing.T) {
	for _, tc := range []struct {
		name, attributes string
		wantWidth, wantHeight float64
	}{
		{name: "width only", attributes: "width='48'", wantWidth: 48},
		{name: "height only", attributes: "height='24'", wantWidth: 320, wantHeight: 24},
	} {
		t.Run(tc.name, func(t *testing.T) {
			doc, err := parseDocument(strings.NewReader("<html><head><style>html,body{margin:0}</style></head><body><img " + tc.attributes + " src='/not-decoded.png'></body></html>"))
			if err != nil { t.Fatal(err) }
			imageNode := findFirst(doc.root, func(node *xhtml.Node) bool {
				return node.Type == xhtml.ElementNode && strings.EqualFold(node.Data, "img")
			})
			if imageNode == nil { t.Fatal("parsed image element is missing") }
			if tc.wantWidth != 320 && htmlImageAttributeDimension(imageNode, "width") != tc.wantWidth {
				t.Fatalf("parsed HTML width attribute = %v, want %v", htmlImageAttributeDimension(imageNode, "width"), tc.wantWidth)
			}
			if tc.wantHeight != 0 && htmlImageAttributeDimension(imageNode, "height") != tc.wantHeight {
				t.Fatalf("parsed HTML height attribute = %v, want %v", htmlImageAttributeDimension(imageNode, "height"), tc.wantHeight)
			}
			boxes, err := doc.Layout(320, 200)
			if err != nil { t.Fatal(err) }
			img := boxes[0].Children[0].Children[0]
			if img.Content.Width != tc.wantWidth || img.Content.Height != tc.wantHeight {
				t.Fatalf("image content box = %+v, want %vx%v", img.Content, tc.wantWidth, tc.wantHeight)
			}
		})
	}
}
