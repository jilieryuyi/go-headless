package goheadless

import (
	"bytes"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"math"
	"strconv"
	"strings"
	"testing"

	xhtml "github.com/jilieryuyi/go-headless/internal/html5"
)

func TestDisplayListWithTextShaperInterleavesTextAndBlockPaint(t *testing.T) {
	doc, err := parseDocument(strings.NewReader("<html><head><style>html,body,div,p{margin:0} div{background-color:blue} p{height:10px;background-color:red}</style></head><body><div>before<p>inside</p>after</div></body></html>"))
	if err != nil {
		t.Fatal(err)
	}
	shaper := fixtureTextShaper{results: map[string]ShapedText{
		"before": {Clusters: []ShapedCluster{{Text: "before", Advance: 24}}, Ascent: 8, Descent: 2},
		"inside": {Clusters: []ShapedCluster{{Text: "inside", Advance: 20}}, Ascent: 8, Descent: 2},
		"after":  {Clusters: []ShapedCluster{{Text: "after", Advance: 20}}, Ascent: 8, Descent: 2},
	}}
	list, err := doc.DisplayListWithTextShaper(100, 100, shaper)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	var kinds []PaintCommandKind
	for _, item := range list.Items {
		if item.Kind == PaintText {
			got = append(got, item.Text)
		}
		kinds = append(kinds, item.Kind)
	}
	if strings.Join(got, ",") != "before,inside,after" {
		t.Fatalf("text paint order = %v", got)
	}
	firstText, paragraphBackground, secondText := -1, -1, -1
	for i, item := range list.Items {
		if item.Kind == PaintText && item.Text == "before" {
			firstText = i
		}
		if item.Kind == PaintBackground && item.TagName == "p" {
			paragraphBackground = i
		}
		if item.Kind == PaintText && item.Text == "inside" {
			secondText = i
		}
	}
	if firstText < 0 || paragraphBackground <= firstText || secondText <= paragraphBackground {
		t.Fatalf("block/text paint order is incorrect: %v", kinds)
	}
	if list.Items[secondText].Baseline == 0 || list.Items[secondText].TextStyle.FontSize == "" {
		t.Fatalf("text command lost baseline/style metadata: %+v", list.Items[secondText])
	}
}

func TestDisplayListWithoutTextShaperRemainsTextFree(t *testing.T) {
	doc, err := parseDocument(strings.NewReader("<html><body><p>hello</p></body></html>"))
	if err != nil {
		t.Fatal(err)
	}
	list, err := doc.DisplayList(100, 100)
	if err != nil {
		t.Fatal(err)
	}
	for _, item := range list.Items {
		if item.Kind == PaintText {
			t.Fatal("legacy DisplayList unexpectedly emitted text")
		}
	}
}

func TestDocumentDisplayListBuildsParentBeforeChildPaintOrder(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<!doctype html>
<html><head><style>
html, body { margin: 0; }
.outer { width: 100px; height: 60px; padding: 4px; border: 2px solid blue; background-color: red; }
.inner { width: 20px; height: 10px; border-bottom: 1px solid black; background-color: green; }
.hidden { display: none; background-color: yellow; border: 5px solid yellow; }
</style></head><body>
<div class="outer"><div class="inner"></div><div class="hidden"></div></div>
</body></html>`))
	if err != nil {
		t.Fatal(err)
	}

	list, err := doc.DisplayList(320, 240)
	if err != nil {
		t.Fatal(err)
	}
	if list.Viewport != (Rect{Width: 320, Height: 240}) {
		t.Fatalf("viewport = %+v", list.Viewport)
	}
	// The parent emits a background, four straight border strips, and
	// eight triangular corner joins before either child command.
	if got, want := len(list.Items), 15; got != want {
		t.Fatalf("paint command count = %d, want %d: %#v", got, want, list.Items)
	}

	outer := list.Items[:13]
	if outer[0].Kind != PaintBackground || outer[0].TagName != "div" || outer[0].Color != "red" {
		t.Fatalf("outer background command = %+v", outer[0])
	}
	wantOuterClip := Rect{X: 0, Y: 0, Width: 112, Height: 72}
	if outer[0].Rect.Width != 112 || outer[0].Rect.Height != 72 || outer[0].ClipRect != wantOuterClip {
		t.Fatalf("outer border-box background rect = %+v clip=%+v, want border-box clip %+v", outer[0].Rect, outer[0].ClipRect, wantOuterClip)
	}
	for i, side := range []string{"top", "right", "bottom", "left"} {
		command := outer[i+1]
		if command.Kind != PaintBorder || command.BorderSide != side || command.Color != "blue" || command.BorderStyle != "solid" {
			t.Fatalf("outer border command %d = %+v, want %s solid blue border", i, command, side)
		}
		if command.Rect.Width <= 0 || command.Rect.Height <= 0 {
			t.Fatalf("outer %s border has empty geometry: %+v", side, command.Rect)
		}
	}
	// Top/bottom own the corner bands; side edges begin/end at the padding
	// box, so no two border commands paint the same corner pixels.
	if got, want := outer[2].Rect.Y, 2.0; got != want {
		t.Fatalf("right border starts at y=%v, want %v", got, want)
	}
	if got, want := outer[2].Rect.Height, 68.0; got != want {
		t.Fatalf("right border height=%v, want %v", got, want)
	}
	if got, want := outer[4].Rect.Y, 2.0; got != want {
		t.Fatalf("left border starts at y=%v, want %v", got, want)
	}
	if got, want := outer[4].Rect.Height, 68.0; got != want {
		t.Fatalf("left border height=%v, want %v", got, want)
	}
	for i := 1; i < 5; i++ {
		for j := i + 1; j < 5; j++ {
			a, b := outer[i].Rect, outer[j].Rect
			if a.X < b.X+b.Width && b.X < a.X+a.Width &&
				a.Y < b.Y+b.Height && b.Y < a.Y+a.Height {
				t.Fatalf("border commands overlap at corner: %s=%+v %s=%+v",
					outer[i].BorderSide, a, outer[j].BorderSide, b)
			}
		}
	}
	for i := 5; i < len(outer); i++ {
		if outer[i].Kind != PaintBorderCorner {
			t.Fatalf("parent corner command %d = %+v, want triangular corner paint", i, outer[i])
		}
	}
	if list.Items[13].Kind != PaintBackground || list.Items[13].Color != "green" {
		t.Fatalf("child background should follow parent paint commands: %+v", list.Items[13])
	}
	if list.Items[14].Kind != PaintBorder || list.Items[14].BorderSide != "bottom" || list.Items[14].Color != "black" {
		t.Fatalf("child border command = %+v", list.Items[14])
	}
	for _, command := range list.Items {
		if command.Color == "yellow" {
			t.Fatalf("display:none subtree leaked into display list: %+v", command)
		}
	}
}

func TestDocumentDisplayListKeepsAsymmetricBorderWidthsAtCorners(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<!doctype html>
<html><head><style>
html, body { margin: 0; }
.box {
	width: 20px;
	height: 10px;
	padding: 0;
	border-width: 4px 3px 2px 6px;
	border-style: solid;
	border-top-color: red;
	border-right-color: green;
	border-bottom-color: blue;
	border-left-color: purple;
}
</style></head><body><div class="box"></div></body></html>`))
	if err != nil {
		t.Fatal(err)
	}
	list, err := doc.DisplayList(100, 80)
	if err != nil {
		t.Fatal(err)
	}
	var borders []PaintCommand
	for _, item := range list.Items {
		if item.Kind == PaintBorder {
			borders = append(borders, item)
		}
	}
	if len(borders) != 4 {
		t.Fatalf("border commands = %d, want 4: %+v", len(borders), borders)
	}
	want := []struct {
		side          string
		width, height float64
	}{
		{"top", 20, 4},
		{"right", 3, 10},
		{"bottom", 20, 2},
		{"left", 6, 10},
	}
	for i, expected := range want {
		got := borders[i]
		if got.BorderSide != expected.side || got.Rect.Width != expected.width || got.Rect.Height != expected.height {
			t.Errorf("%s border geometry = %+v, want width=%v height=%v",
				expected.side, got, expected.width, expected.height)
		}
	}
	// The side strips start and end exactly at the padding-box edges;
	// unequal horizontal widths therefore leave no corner gaps or overlaps.
	top, right, bottom, left := borders[0].Rect, borders[1].Rect, borders[2].Rect, borders[3].Rect
	if right.Y != top.Y+top.Height || left.Y != top.Y+top.Height {
		t.Errorf("vertical edges do not start below top corner band: right=%+v left=%+v top=%+v", right, left, top)
	}
	if right.Y+right.Height != bottom.Y || left.Y+left.Height != bottom.Y {
		t.Errorf("vertical edges do not end above bottom corner band: right=%+v left=%+v bottom=%+v", right, left, bottom)
	}
	for i := range borders {
		for j := i + 1; j < len(borders); j++ {
			a, b := borders[i].Rect, borders[j].Rect
			if a.X < b.X+b.Width && b.X < a.X+a.Width &&
				a.Y < b.Y+b.Height && b.Y < a.Y+a.Height {
				t.Errorf("%s and %s border strips overlap: %+v / %+v",
					borders[i].BorderSide, borders[j].BorderSide, a, b)
			}
		}
	}
}

func TestDocumentDisplayListRejectsInvalidViewport(t *testing.T) {
	doc, err := parseDocument(strings.NewReader("<html><body></body></html>"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := doc.DisplayList(0, 480); err == nil {
		t.Fatal("expected invalid viewport error")
	}
}

func TestPageDisplayListUsesConfiguredViewport(t *testing.T) {
	browser, err := New(WithViewport(640, 480))
	if err != nil {
		t.Fatal(err)
	}
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil {
		t.Fatal(err)
	}
	page.document, err = parseDocument(strings.NewReader("<html><body><div style='height: 20px; background-color: red'></div></body></html>"))
	if err != nil {
		t.Fatal(err)
	}
	list, err := page.DisplayList()
	if err != nil {
		t.Fatal(err)
	}
	if list.Viewport != (Rect{Width: 640, Height: 480}) {
		t.Fatalf("page display-list viewport = %+v", list.Viewport)
	}
	if len(list.Items) != 1 || list.Items[0].Color != "red" {
		t.Fatalf("page display-list commands = %#v", list.Items)
	}
}

func TestDisplayListWithTextShaperInterleavesMultipleBlockChildren(t *testing.T) {
	doc, err := parseDocument(strings.NewReader("<html><head><style>html,body,div,p,section{margin:0} div{background-color:blue} p{height:10px;background-color:red} section{height:10px;background-color:green}</style></head><body><div>before<p>first</p>between<section>second</section>after</div></body></html>"))
	if err != nil {
		t.Fatal(err)
	}
	shaper := fixtureTextShaper{results: map[string]ShapedText{
		"before":  {Clusters: []ShapedCluster{{Text: "before", Advance: 24}}, Ascent: 8, Descent: 2},
		"first":   {Clusters: []ShapedCluster{{Text: "first", Advance: 20}}, Ascent: 8, Descent: 2},
		"between": {Clusters: []ShapedCluster{{Text: "between", Advance: 28}}, Ascent: 8, Descent: 2},
		"second":  {Clusters: []ShapedCluster{{Text: "second", Advance: 24}}, Ascent: 8, Descent: 2},
		"after":   {Clusters: []ShapedCluster{{Text: "after", Advance: 20}}, Ascent: 8, Descent: 2},
	}}
	list, err := doc.DisplayListWithTextShaper(100, 100, shaper)
	if err != nil {
		t.Fatal(err)
	}
	var gotText []string
	var positions = map[string]int{}
	for i, item := range list.Items {
		if item.Kind == PaintText {
			gotText = append(gotText, item.Text)
			positions[item.Text] = i
		}
		if item.Kind == PaintBackground && (item.TagName == "p" || item.TagName == "section") {
			positions[item.TagName] = i
		}
	}
	if got, want := strings.Join(gotText, ","), "before,first,between,second,after"; got != want {
		t.Fatalf("text paint order = %q, want %q", got, want)
	}
	for _, pair := range [][2]string{{"before", "p"}, {"p", "first"}, {"first", "between"}, {"between", "section"}, {"section", "second"}, {"second", "after"}} {
		if positions[pair[0]] < 0 || positions[pair[1]] <= positions[pair[0]] {
			t.Fatalf("paint order %q before %q not preserved: positions=%v", pair[0], pair[1], positions)
		}
	}
	boxes, err := doc.LayoutWithTextShaper(100, 100, shaper)
	if err != nil {
		t.Fatal(err)
	}
	div := boxes[0].Children[0].Children[0]
	if len(div.Children) != 2 || len(div.InlineGroups) != 3 {
		t.Fatalf("mixed flow segmentation = %d block children, %d inline groups; want 2 and 3", len(div.Children), len(div.InlineGroups))
	}
	for i, group := range div.InlineGroups {
		if group.BeforeChildIndex != i {
			t.Fatalf("inline group %d child boundary = %d, want %d", i, group.BeforeChildIndex, i)
		}
		if len(group.Lines) != 1 || len(group.Lines[0].Fragments) != 1 {
			t.Fatalf("inline group %d geometry = %#v", i, group)
		}
	}
	if div.Children[0].Content.Y < div.InlineGroups[0].Y+div.InlineGroups[0].Height {
		t.Fatalf("first block overlaps preceding inline group: block=%+v group=%+v", div.Children[0], div.InlineGroups[0])
	}
	if div.InlineGroups[1].Y < div.Children[0].Content.Y+div.Children[0].Content.Height {
		t.Fatalf("middle inline group overlaps first block: group=%+v block=%+v", div.InlineGroups[1], div.Children[0])
	}
	if div.Children[1].Content.Y < div.InlineGroups[1].Y+div.InlineGroups[1].Height {
		t.Fatalf("second block overlaps middle inline group: block=%+v group=%+v", div.Children[1], div.InlineGroups[1])
	}
	if div.InlineGroups[2].Y < div.Children[1].Content.Y+div.Children[1].Content.Height {
		t.Fatalf("trailing inline group overlaps second block: group=%+v block=%+v", div.InlineGroups[2], div.Children[1])
	}
}

func TestDisplayListWithTextShaperPreservesInlineStylesAcrossBlockBoundaries(t *testing.T) {
	doc, err := parseDocument(strings.NewReader("<html><head><style>html,body,div,p{margin:0} div{background-color:blue} p{height:10px} .accent{color:red;font-weight:700} .muted{color:green;font-style:italic}</style></head><body><div>lead<span class='accent'>bold</span><p>inside</p><span class='muted'>tail</span>end</div></body></html>"))
	if err != nil {
		t.Fatal(err)
	}
	shaper := fixtureTextShaper{results: map[string]ShapedText{
		"lead":   {Clusters: []ShapedCluster{{Text: "lead", Advance: 16}}, Ascent: 8, Descent: 2},
		"bold":   {Clusters: []ShapedCluster{{Text: "bold", Advance: 16}}, Ascent: 8, Descent: 2},
		"inside": {Clusters: []ShapedCluster{{Text: "inside", Advance: 24}}, Ascent: 8, Descent: 2},
		"tail":   {Clusters: []ShapedCluster{{Text: "tail", Advance: 16}}, Ascent: 8, Descent: 2},
		"end":    {Clusters: []ShapedCluster{{Text: "end", Advance: 12}}, Ascent: 8, Descent: 2},
	}}
	list, err := doc.DisplayListWithTextShaper(120, 100, shaper)
	if err != nil {
		t.Fatal(err)
	}
	var texts []string
	byText := make(map[string]PaintCommand)
	for _, item := range list.Items {
		if item.Kind != PaintText {
			continue
		}
		texts = append(texts, item.Text)
		byText[item.Text] = item
	}
	if got, want := strings.Join(texts, ","), "lead,bold,inside,tail,end"; got != want {
		t.Fatalf("mixed inline text order = %q, want %q", got, want)
	}
	if got := byText["bold"].TextStyle.Color; got != "red" {
		t.Fatalf("accent text color = %q, want red: %+v", got, byText["bold"])
	}
	if got := byText["bold"].TextStyle.FontWeight; got != "700" {
		t.Fatalf("accent text weight = %q, want 700: %+v", got, byText["bold"])
	}
	if got := byText["tail"].TextStyle.Color; got != "green" {
		t.Fatalf("muted text color = %q, want green: %+v", got, byText["tail"])
	}
	if got := byText["tail"].TextStyle.FontStyle; got != "italic" {
		t.Fatalf("muted text style = %q, want italic: %+v", got, byText["tail"])
	}
	if byText["lead"].Baseline <= 0 || byText["tail"].Baseline <= byText["inside"].Baseline {
		t.Fatalf("inline group baselines do not follow block flow: lead=%+v inside=%+v tail=%+v", byText["lead"], byText["inside"], byText["tail"])
	}
}

func TestDisplayListWithTextShaperPreservesHardBreaksAcrossBlockBoundaries(t *testing.T) {
	doc, err := parseDocument(strings.NewReader("<html><head><style>html,body,div,p{margin:0} div{line-height:12px} p{height:10px;line-height:12px;background-color:red}</style></head><body><div>first<br>second<p>middle</p>third<br>fourth</div></body></html>"))
	if err != nil {
		t.Fatal(err)
	}
	shaper := fixtureTextShaper{results: map[string]ShapedText{
		"":       {Ascent: 8, Descent: 2},
		"first":  {Clusters: []ShapedCluster{{Text: "first", Advance: 20}}, Ascent: 8, Descent: 2},
		"second": {Clusters: []ShapedCluster{{Text: "second", Advance: 24}}, Ascent: 8, Descent: 2},
		"middle": {Clusters: []ShapedCluster{{Text: "middle", Advance: 24}}, Ascent: 8, Descent: 2},
		"third":  {Clusters: []ShapedCluster{{Text: "third", Advance: 20}}, Ascent: 8, Descent: 2},
		"fourth": {Clusters: []ShapedCluster{{Text: "fourth", Advance: 24}}, Ascent: 8, Descent: 2},
	}}
	list, err := doc.DisplayListWithTextShaper(120, 100, shaper)
	if err != nil {
		t.Fatal(err)
	}
	var texts []string
	baselines := make(map[string]float64)
	for _, item := range list.Items {
		if item.Kind == PaintText {
			texts = append(texts, item.Text)
			baselines[item.Text] = item.Baseline
		}
	}
	if got, want := strings.Join(texts, ","), "first,second,middle,third,fourth"; got != want {
		t.Fatalf("text paint order around hard breaks = %q, want %q", got, want)
	}
	if !(baselines["second"] > baselines["first"] &&
		baselines["third"] > baselines["middle"] &&
		baselines["fourth"] > baselines["third"]) {
		t.Fatalf("hard-break baselines did not advance within each inline group: %v", baselines)
	}
	if baselines["third"] <= baselines["middle"] {
		t.Fatalf("trailing inline group did not follow block content: %v", baselines)
	}
	boxes, err := doc.LayoutWithTextShaper(120, 100, shaper)
	if err != nil {
		t.Fatal(err)
	}
	div := boxes[0].Children[0].Children[0]
	if len(div.InlineGroups) != 2 {
		t.Fatalf("inline groups = %d, want leading and trailing groups: %#v", len(div.InlineGroups), div.InlineGroups)
	}
	for i, group := range div.InlineGroups {
		if len(group.Lines) != 2 {
			t.Fatalf("inline group %d lines = %d, want two hard-break-separated lines: %#v", i, len(group.Lines), group.Lines)
		}
		if group.Height != 24 {
			t.Fatalf("inline group %d height = %v, want 24", i, group.Height)
		}
	}
}

func TestDisplayListWithTextShaperWrapsInlineGroupsAroundBlockChildren(t *testing.T) {
	doc, err := parseDocument(strings.NewReader("<html><head><style>html,body,div,p{margin:0} div{width:30px} p{height:10px;background-color:red}</style></head><body><div>one two<p>middle</p>three four</div></body></html>"))
	if err != nil {
		t.Fatal(err)
	}
	shaper := fixtureTextShaper{results: map[string]ShapedText{
		"one two": {Clusters: []ShapedCluster{
			{Text: "one", Advance: 15},
			{Text: " ", Advance: 4, BreakAfter: true},
			{Text: "two", Advance: 15},
		}, Ascent: 8, Descent: 2},
		"middle": {Clusters: []ShapedCluster{{Text: "middle", Advance: 24}}, Ascent: 8, Descent: 2},
		"three four": {Clusters: []ShapedCluster{
			{Text: "three", Advance: 15},
			{Text: " ", Advance: 4, BreakAfter: true},
			{Text: "four", Advance: 15},
		}, Ascent: 8, Descent: 2},
	}}
	list, err := doc.DisplayListWithTextShaper(100, 100, shaper)
	if err != nil {
		t.Fatal(err)
	}
	var painted []string
	for _, item := range list.Items {
		if item.Kind == PaintText {
			painted = append(painted, item.Text)
		}
	}
	if got, want := strings.Join(painted, "|"), "one |two|middle|three |four"; got != want {
		t.Fatalf("wrapped mixed-flow text paint order = %q, want %q", got, want)
	}
	boxes, err := doc.LayoutWithTextShaper(100, 100, shaper)
	if err != nil {
		t.Fatal(err)
	}
	div := boxes[0].Children[0].Children[0]
	if len(div.InlineGroups) != 2 {
		t.Fatalf("inline groups = %d, want 2: %#v", len(div.InlineGroups), div.InlineGroups)
	}
	for i, group := range div.InlineGroups {
		if len(group.Lines) != 2 {
			t.Fatalf("inline group %d has %d lines, want 2: %#v", i, len(group.Lines), group.Lines)
		}
		if group.Height != 20 {
			t.Fatalf("inline group %d height = %v, want 20", i, group.Height)
		}
		if group.Lines[1].Y != group.Lines[0].Y+group.Lines[0].Height {
			t.Fatalf("inline group %d line positions are discontinuous: %#v", i, group.Lines)
		}
	}
	p := div.Children[0]
	if p.Content.Y < div.InlineGroups[0].Y+div.InlineGroups[0].Height {
		t.Fatalf("block child overlaps wrapped leading group: p=%+v group=%+v", p, div.InlineGroups[0])
	}
	if div.InlineGroups[1].Y < p.Content.Y+p.Content.Height {
		t.Fatalf("wrapped trailing group overlaps block child: group=%+v p=%+v", div.InlineGroups[1], p)
	}
}

func TestDisplayListWithTextShaperRespectsNoWrapInlineGroupAroundBlockChildren(t *testing.T) {
	doc, err := parseDocument(strings.NewReader("<html><head><style>html,body,div,p{margin:0} div{width:30px} .nowrap{white-space:nowrap} p{height:10px;background-color:red}</style></head><body><div><span class='nowrap'>one two</span><p>middle</p>three four</div></body></html>"))
	if err != nil {
		t.Fatal(err)
	}
	shaper := fixtureTextShaper{results: map[string]ShapedText{
		"one two": {Clusters: []ShapedCluster{
			{Text: "one", Advance: 15, BreakAfter: true},
			{Text: " ", Advance: 4, BreakAfter: true},
			{Text: "two", Advance: 15},
		}, Ascent: 8, Descent: 2},
		"middle": {Clusters: []ShapedCluster{{Text: "middle", Advance: 24}}, Ascent: 8, Descent: 2},
		"three four": {Clusters: []ShapedCluster{
			{Text: "three", Advance: 15},
			{Text: " ", Advance: 4, BreakAfter: true},
			{Text: "four", Advance: 15},
		}, Ascent: 8, Descent: 2},
	}}
	list, err := doc.DisplayListWithTextShaper(100, 100, shaper)
	if err != nil {
		t.Fatal(err)
	}
	var painted []string
	for _, item := range list.Items {
		if item.Kind == PaintText {
			painted = append(painted, item.Text)
		}
	}
	if got, want := strings.Join(painted, "|"), "one two|middle|three |four"; got != want {
		t.Fatalf("nowrap mixed-flow paint order = %q, want %q", got, want)
	}
	boxes, err := doc.LayoutWithTextShaper(100, 100, shaper)
	if err != nil {
		t.Fatal(err)
	}
	div := boxes[0].Children[0].Children[0]
	if len(div.InlineGroups) != 2 {
		t.Fatalf("inline groups = %d, want 2: %#v", len(div.InlineGroups), div.InlineGroups)
	}
	leading := div.InlineGroups[0]
	if len(leading.Lines) != 1 || leading.Lines[0].Width != 34 {
		t.Fatalf("nowrap group should remain one overflowing line, got %#v", leading.Lines)
	}
	if len(leading.Lines[0].Fragments) != 1 || leading.Lines[0].Fragments[0].Text != "one two" {
		t.Fatalf("nowrap fragment was split at a provider break opportunity: %#v", leading.Lines[0].Fragments)
	}
	trailing := div.InlineGroups[1]
	if len(trailing.Lines) != 2 || trailing.Height != 20 {
		t.Fatalf("normal trailing group should wrap into two lines: %#v", trailing)
	}
	if div.Children[0].Content.Y < leading.Y+leading.Height {
		t.Fatalf("block child overlaps nowrap group: p=%+v group=%+v", div.Children[0], leading)
	}
	if trailing.Y < div.Children[0].Content.Y+div.Children[0].Content.Height {
		t.Fatalf("trailing group overlaps block child: group=%+v p=%+v", trailing, div.Children[0])
	}
}

func TestDisplayListWithTextShaperPreservesPreWrapWhitespaceAcrossBlockChildren(t *testing.T) {
	doc, err := parseDocument(strings.NewReader("<html><head><style>html,body,div,p{margin:0} div{width:30px} .preserved{white-space:pre-wrap} p{height:10px;background-color:red}</style></head><body><div><span class='preserved'>one  two\nthree</span><p>middle</p>tail</div></body></html>"))
	if err != nil {
		t.Fatal(err)
	}
	shaper := fixtureTextShaper{results: map[string]ShapedText{
		"one  two": {Clusters: []ShapedCluster{
			{Text: "one", Advance: 15},
			{Text: " ", Advance: 4, BreakAfter: true},
			{Text: " ", Advance: 4, BreakAfter: true},
			{Text: "two", Advance: 15},
		}, Ascent: 8, Descent: 2},
		"":       {Ascent: 8, Descent: 2},
		"three":  {Clusters: []ShapedCluster{{Text: "three", Advance: 20}}, Ascent: 8, Descent: 2},
		"middle": {Clusters: []ShapedCluster{{Text: "middle", Advance: 24}}, Ascent: 8, Descent: 2},
		"tail":   {Clusters: []ShapedCluster{{Text: "tail", Advance: 16}}, Ascent: 8, Descent: 2},
	}}
	list, err := doc.DisplayListWithTextShaper(100, 100, shaper)
	if err != nil {
		t.Fatal(err)
	}
	var painted []string
	for _, item := range list.Items {
		if item.Kind == PaintText {
			painted = append(painted, item.Text)
		}
	}
	if got, want := strings.Join(painted, "|"), "one  |two|three|middle|tail"; got != want {
		t.Fatalf("pre-wrap mixed-flow paint order/text = %q, want %q", got, want)
	}
	boxes, err := doc.LayoutWithTextShaper(100, 100, shaper)
	if err != nil {
		t.Fatal(err)
	}
	div := boxes[0].Children[0].Children[0]
	if len(div.InlineGroups) != 2 {
		t.Fatalf("inline groups = %d, want leading and trailing groups: %#v", len(div.InlineGroups), div.InlineGroups)
	}
	leading := div.InlineGroups[0]
	if len(leading.Lines) != 3 || leading.Height != 30 {
		t.Fatalf("pre-wrap group should contain a soft-wrapped continuation and a preserved-break line (3 lines total): %#v", leading)
	}
	wantLineTexts := []string{"one  ", "two", "three"}
	for i, want := range wantLineTexts {
		if len(leading.Lines[i].Fragments) != 1 || leading.Lines[i].Fragments[0].Text != want {
			t.Fatalf("pre-wrap line %d text = %#v, want %q", i, leading.Lines[i].Fragments, want)
		}
	}
	if leading.Lines[0].Width != 23 {
		t.Fatalf("pre-wrap first line width = %v, want 23 (including both spaces)", leading.Lines[0].Width)
	}
	for i := 1; i < len(leading.Lines); i++ {
		if leading.Lines[i].Y != leading.Lines[i-1].Y+leading.Lines[i-1].Height {
			t.Fatalf("pre-wrap line %d does not follow previous line: %#v", i, leading.Lines)
		}
	}
	p := div.Children[0]
	if p.Content.Y < leading.Y+leading.Height {
		t.Fatalf("block child overlaps pre-wrap group: p=%+v group=%+v", p, leading)
	}
	trailing := div.InlineGroups[1]
	if len(trailing.Lines) != 1 || trailing.Y < p.Content.Y+p.Content.Height {
		t.Fatalf("trailing text should follow the block child on one line: %#v, p=%+v", trailing, p)
	}
}

func TestDisplayListWithTextShaperTrimsPreLineWhitespaceAcrossBlockChildren(t *testing.T) {
	doc, err := parseDocument(strings.NewReader("<html><head><style>html,body,div,p{margin:0} div{width:100px;white-space:pre-line} p{height:10px;background-color:red}</style></head><body><div>  one  <span> \ttwo  \n  three  </span><p>middle</p>tail</div></body></html>"))
	if err != nil {
		t.Fatal(err)
	}
	shaper := fixtureTextShaper{results: map[string]ShapedText{
		"": {Ascent: 8, Descent: 2},
		"one two": {Clusters: []ShapedCluster{
			{Text: "one", Advance: 15},
			{Text: " ", Advance: 4},
			{Text: "two", Advance: 15},
		}, Ascent: 8, Descent: 2},
		"three":  {Clusters: []ShapedCluster{{Text: "three", Advance: 20}}, Ascent: 8, Descent: 2},
		"middle": {Clusters: []ShapedCluster{{Text: "middle", Advance: 24}}, Ascent: 8, Descent: 2},
		"tail":   {Clusters: []ShapedCluster{{Text: "tail", Advance: 16}}, Ascent: 8, Descent: 2},
	}}
	list, err := doc.DisplayListWithTextShaper(120, 100, shaper)
	if err != nil {
		t.Fatal(err)
	}
	var painted []string
	for _, item := range list.Items {
		if item.Kind == PaintText {
			painted = append(painted, item.Text)
		}
	}
	if got, want := strings.Join(painted, "|"), "one two|three|middle|tail"; got != want {
		t.Fatalf("pre-line mixed-flow paint order/text = %q, want %q", got, want)
	}
	boxes, err := doc.LayoutWithTextShaper(120, 100, shaper)
	if err != nil {
		t.Fatal(err)
	}
	div := boxes[0].Children[0].Children[0]
	if len(div.InlineGroups) != 2 {
		t.Fatalf("inline groups = %d, want 2: %#v", len(div.InlineGroups), div.InlineGroups)
	}
	leading := div.InlineGroups[0]
	if len(leading.Lines) != 2 || leading.Height != 20 {
		t.Fatalf("pre-line group should preserve one segment break and trim line-edge spaces: %#v", leading)
	}
	if leading.Lines[0].Width != 34 || len(leading.Lines[0].Fragments) != 1 || leading.Lines[0].Fragments[0].Text != "one two" {
		t.Fatalf("pre-line spaces should collapse to one interior space: %#v", leading.Lines[0])
	}
	p := div.Children[0]
	if p.Content.Y < leading.Y+leading.Height {
		t.Fatalf("block child overlaps pre-line group: p=%+v group=%+v", p, leading)
	}
	trailing := div.InlineGroups[1]
	if len(trailing.Lines) != 1 || trailing.Y < p.Content.Y+p.Content.Height {
		t.Fatalf("trailing text should follow block child: %#v, p=%+v", trailing, p)
	}
}

func TestDocumentDisplayListPaintsLoadedBlockImageAtLayoutBounds(t *testing.T) {
	doc, err := parseDocument(strings.NewReader("<html><head><style>html,body{margin:0} img{display:block;width:2px;height:1px;margin:0}</style></head><body><img id='photo' src='/photo.png'></body></html>"))
	if err != nil {
		t.Fatal(err)
	}
	source := image.NewRGBA(image.Rect(0, 0, 2, 1))
	source.Set(0, 0, color.RGBA{R: 255, A: 255})
	source.Set(1, 0, color.RGBA{G: 255, A: 255})
	node := doc.QuerySelector("img").node
	if node == nil {
		t.Fatal("image node missing")
	}
	doc.setImageResource(node, source)
	list, err := doc.DisplayList(4, 2)
	if err != nil {
		t.Fatal(err)
	}
	if len(list.Items) != 1 || list.Items[0].Kind != PaintImage {
		t.Fatalf("display list = %#v, want one image command", list.Items)
	}
	command := list.Items[0]
	if command.Rect.Width != 2 || command.Rect.Height != 1 {
		t.Fatalf("image rect = %+v, want 2x1", command.Rect)
	}
	got, err := RasterizeDisplayList(list)
	if err != nil {
		t.Fatal(err)
	}
	if c := color.RGBAModel.Convert(got.At(0, 0)).(color.RGBA); c.R != 255 || c.G != 0 {
		t.Fatalf("first pixel = %#v", c)
	}
	if c := color.RGBAModel.Convert(got.At(1, 0)).(color.RGBA); c.G != 255 || c.R != 0 {
		t.Fatalf("second pixel = %#v", c)
	}
}

func TestDocumentDisplayListPaintsCSSBackgroundImageLayers(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><head><style>
		html,body{margin:0} #tile{width:2px;height:1px;margin:0;background-image:url('/back.png'),url('/front.png')}
	</style></head><body><div id="tile"></div></body></html>`))
	if err != nil {
		t.Fatal(err)
	}
	node := doc.QuerySelector("#tile").node
	back := image.NewRGBA(image.Rect(0, 0, 2, 1))
	back.Set(0, 0, color.RGBA{B: 255, A: 255})
	front := image.NewRGBA(image.Rect(0, 0, 2, 1))
	front.Set(0, 0, color.RGBA{R: 255, A: 255})
	// Resource association follows CSS discovery order: the first
	// declared layer is frontmost, followed by subsequent back layers.
	doc.setBackgroundImageResource(node, front)
	doc.setBackgroundImageResource(node, back)
	list, err := doc.DisplayList(2, 1)
	if err != nil {
		t.Fatal(err)
	}
	var images []PaintCommand
	for _, item := range list.Items {
		if item.Kind == PaintImage && item.TagName == "div" {
			images = append(images, item)
		}
	}
	if len(images) != 2 {
		t.Fatalf("background image commands = %d, want 2", len(images))
	}
	got, err := RasterizeDisplayList(list)
	if err != nil {
		t.Fatal(err)
	}
	pixel := color.RGBAModel.Convert(got.At(0, 0)).(color.RGBA)
	if pixel.R != 255 || pixel.B != 0 {
		t.Fatalf("frontmost background pixel = %#v, want red front layer", pixel)
	}
}

func TestRasterizeCSSBackgroundRepeatModes(t *testing.T) {
	cases := []struct {
		name   string
		repeat string
		want   [3][2]bool
	}{
		{name: "default repeat", repeat: "", want: [3][2]bool{{true, true}, {true, true}, {true, true}}},
		{name: "no-repeat", repeat: "no-repeat", want: [3][2]bool{{true, false}, {false, false}, {false, false}}},
		{name: "repeat-x", repeat: "repeat-x", want: [3][2]bool{{true, false}, {true, false}, {true, false}}},
		{name: "repeat-y", repeat: "repeat-y", want: [3][2]bool{{true, true}, {false, false}, {false, false}}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			repeatX, repeatY := cssBackgroundRepeatAxes(tc.repeat)
			if tc.repeat == "" {
				repeatX, repeatY = true, true
			}
			tile := image.NewRGBA(image.Rect(0, 0, 1, 1))
			tile.Set(0, 0, color.RGBA{R: 255, A: 255})
			list := &DisplayList{Viewport: Rect{Width: 3, Height: 2}, Items: []PaintCommand{{
				Kind: PaintImage, Rect: Rect{Width: 3, Height: 2}, Image: tile,
				SourceRect: tile.Bounds(), TileImage: true, RepeatX: repeatX, RepeatY: repeatY,
			}}}
			pixels, err := RasterizeDisplayList(list)
			if err != nil {
				t.Fatal(err)
			}
			for y := 0; y < 2; y++ {
				for x := 0; x < 3; x++ {
					got := color.RGBAModel.Convert(pixels.At(x, y)).(color.RGBA).A > 0
					want := tc.want[x][y]
					if got != want {
						t.Errorf("pixel (%d,%d) painted = %v, want %v", x, y, got, want)
					}
				}
			}
		})
	}
}

func TestCSSBackgroundRepeatLayerSelection(t *testing.T) {
	layers := splitCSS("no-repeat, repeat-x, repeat-y, repeat no-repeat, no-repeat repeat", ',')
	want := [][2]bool{{false, false}, {true, false}, {false, true}, {true, false}, {false, true}}
	for i, layer := range layers {
		x, y := cssBackgroundRepeatAxes(layer)
		if x != want[i][0] || y != want[i][1] {
			t.Errorf("layer %d (%q) axes = (%v,%v), want (%v,%v)", i, layer, x, y, want[i][0], want[i][1])
		}
	}
}

func TestCSSBackgroundPositionOffsets(t *testing.T) {
	cases := []struct {
		name, value             string
		width, height           float64
		imageWidth, imageHeight int
		wantX, wantY            float64
	}{
		{name: "default", value: "", width: 10, height: 8, imageWidth: 4, imageHeight: 2, wantX: 0, wantY: 0},
		{name: "center", value: "center", width: 10, height: 8, imageWidth: 4, imageHeight: 2, wantX: 3, wantY: 3},
		{name: "right bottom", value: "right bottom", width: 10, height: 8, imageWidth: 4, imageHeight: 2, wantX: 6, wantY: 6},
		{name: "center left reversed axes", value: "center left", width: 10, height: 8, imageWidth: 4, imageHeight: 2, wantX: 0, wantY: 3},
		{name: "center right reversed axes", value: "center right", width: 10, height: 8, imageWidth: 4, imageHeight: 2, wantX: 6, wantY: 3},
		{name: "bottom center reversed axes", value: "bottom center", width: 10, height: 8, imageWidth: 4, imageHeight: 2, wantX: 3, wantY: 6},
		{name: "top center reversed axes", value: "top center", width: 10, height: 8, imageWidth: 4, imageHeight: 2, wantX: 3, wantY: 0},
		{name: "percentage", value: "25% 75%", width: 10, height: 8, imageWidth: 4, imageHeight: 2, wantX: 1.5, wantY: 4.5},
		{name: "length", value: "3px -2px", width: 10, height: 8, imageWidth: 4, imageHeight: 2, wantX: 3, wantY: -2},
		{name: "single vertical keyword", value: "top", width: 10, height: 8, imageWidth: 4, imageHeight: 2, wantX: 3, wantY: 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			x, y := cssBackgroundPositionOffset(tc.value, tc.width, tc.height, float64(tc.imageWidth), float64(tc.imageHeight))
			if x != tc.wantX || y != tc.wantY {
				t.Errorf("offset=(%v,%v), want (%v,%v)", x, y, tc.wantX, tc.wantY)
			}
		})
	}
}

func TestCSSBackgroundPositionEdgeOffsets(t *testing.T) {
	cases := []struct {
		name, value  string
		wantX, wantY float64
	}{
		{name: "four value right bottom offsets", value: "right 10px bottom 20px", wantX: -4, wantY: -14},
		{name: "four value left bottom offsets", value: "left 10px bottom 20px", wantX: 10, wantY: -14},
		{name: "four value reversed axis order", value: "bottom 5px right 2px", wantX: 4, wantY: 1},
		{name: "percentage edge offsets", value: "right 25% bottom 50%", wantX: 3.5, wantY: 2},
		{name: "three value horizontal edge offset", value: "right 10px bottom", wantX: -4, wantY: 6},
		{name: "three value vertical edge offset", value: "top 5px left", wantX: 0, wantY: 5},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			x, y := cssBackgroundPositionOffset(tc.value, 10, 8, 4, 2)
			if x != tc.wantX || y != tc.wantY {
				t.Errorf("offset for %q = (%v, %v), want (%v, %v)", tc.value, x, y, tc.wantX, tc.wantY)
			}
		})
	}
}

func TestRasterizeCSSBackgroundPositionEdgeOffsets(t *testing.T) {
	tile := image.NewRGBA(image.Rect(0, 0, 1, 1))
	tile.Set(0, 0, color.RGBA{R: 255, A: 255})
	x, y := cssBackgroundPositionOffset("right 1px bottom 1px", 4, 3, 1, 1)
	list := &DisplayList{
		Viewport: Rect{Width: 4, Height: 3},
		Items:    []PaintCommand{{Kind: PaintImage, Rect: Rect{Width: 4, Height: 3}, Image: tile, SourceRect: tile.Bounds(), TileImage: true, RepeatX: false, RepeatY: false, TileOffsetX: x, TileOffsetY: y}},
	}
	pixels, err := RasterizeDisplayList(list)
	if err != nil {
		t.Fatal(err)
	}
	for py := 0; py < 3; py++ {
		for px := 0; px < 4; px++ {
			got := color.RGBAModel.Convert(pixels.At(px, py)).(color.RGBA).A > 0
			want := px == 2 && py == 1
			if got != want {
				t.Errorf("pixel (%d,%d) painted=%v, want %v", px, py, got, want)
			}
		}
	}
}

func TestRasterizeCSSBackgroundPosition(t *testing.T) {
	tile := image.NewRGBA(image.Rect(0, 0, 1, 1))
	tile.Set(0, 0, color.RGBA{R: 255, A: 255})
	x, y := cssBackgroundPositionOffset("right bottom", 3, 2, 1, 1)
	list := &DisplayList{Viewport: Rect{Width: 3, Height: 2}, Items: []PaintCommand{{Kind: PaintImage, Rect: Rect{Width: 3, Height: 2}, Image: tile, SourceRect: tile.Bounds(), TileImage: true, RepeatX: false, RepeatY: false, TileOffsetX: x, TileOffsetY: y}}}
	pixels, err := RasterizeDisplayList(list)
	if err != nil {
		t.Fatal(err)
	}
	for py := 0; py < 2; py++ {
		for px := 0; px < 3; px++ {
			got := color.RGBAModel.Convert(pixels.At(px, py)).(color.RGBA).A > 0
			want := px == 2 && py == 1
			if got != want {
				t.Errorf("pixel (%d,%d) painted=%v, want %v", px, py, got, want)
			}
		}
	}
}

func TestCSSBackgroundSize(t *testing.T) {
	cases := []struct {
		name, value                                string
		areaW, areaH, imageW, imageH, wantW, wantH float64
	}{
		{name: "default auto", value: "", areaW: 100, areaH: 80, imageW: 40, imageH: 20, wantW: 40, wantH: 20},
		{name: "explicit dimensions", value: "20px 10px", areaW: 100, areaH: 80, imageW: 40, imageH: 20, wantW: 20, wantH: 10},
		{name: "one dimension preserves ratio", value: "20px", areaW: 100, areaH: 80, imageW: 40, imageH: 20, wantW: 20, wantH: 10},
		{name: "auto width", value: "auto 10px", areaW: 100, areaH: 80, imageW: 40, imageH: 20, wantW: 20, wantH: 10},
		{name: "percentage", value: "50% 25%", areaW: 100, areaH: 80, imageW: 40, imageH: 20, wantW: 50, wantH: 20},
		{name: "cover", value: "cover", areaW: 100, areaH: 80, imageW: 40, imageH: 20, wantW: 160, wantH: 80},
		{name: "contain", value: "contain", areaW: 100, areaH: 80, imageW: 40, imageH: 20, wantW: 100, wantH: 50},
		{name: "zero width", value: "0px 10px", areaW: 100, areaH: 80, imageW: 40, imageH: 20, wantW: 0, wantH: 10},
		{name: "zero height", value: "10px 0px", areaW: 100, areaH: 80, imageW: 40, imageH: 20, wantW: 10, wantH: 0},
		{name: "zero width with automatic height", value: "0px", areaW: 100, areaH: 80, imageW: 40, imageH: 20, wantW: 0, wantH: 0},
		{name: "negative width is invalid", value: "-1px 10px", areaW: 100, areaH: 80, imageW: 40, imageH: 20, wantW: 40, wantH: 20},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w, h := cssBackgroundSize(tc.value, tc.areaW, tc.areaH, tc.imageW, tc.imageH)
			if w != tc.wantW || h != tc.wantH {
				t.Errorf("size=(%v,%v), want (%v,%v)", w, h, tc.wantW, tc.wantH)
			}
		})
	}
}

func TestRasterizeCSSBackgroundSizeScalesTiles(t *testing.T) {
	tile := image.NewRGBA(image.Rect(0, 0, 2, 1))
	tile.Set(0, 0, color.RGBA{R: 255, A: 255})
	tile.Set(1, 0, color.RGBA{B: 255, A: 255})
	w, h := cssBackgroundSize("4px 2px", 4, 2, 2, 1)
	list := &DisplayList{Viewport: Rect{Width: 4, Height: 2}, Items: []PaintCommand{{Kind: PaintImage, Rect: Rect{Width: 4, Height: 2}, Image: tile, SourceRect: tile.Bounds(), TileImage: true, RepeatX: false, RepeatY: false, TileWidth: w, TileHeight: h}}}
	pixels, err := RasterizeDisplayList(list)
	if err != nil {
		t.Fatal(err)
	}
	red := color.RGBAModel.Convert(pixels.At(0, 0)).(color.RGBA)
	blue := color.RGBAModel.Convert(pixels.At(3, 0)).(color.RGBA)
	if red.R == 0 || blue.B == 0 {
		t.Fatalf("scaled tile endpoints = red %#v, blue %#v", red, blue)
	}
}

func TestCSSBackgroundRepeatSpaceAndRoundModes(t *testing.T) {
	cases := []struct {
		value        string
		wantX, wantY string
	}{
		{value: "space", wantX: "space", wantY: "space"},
		{value: "round", wantX: "round", wantY: "round"},
		{value: "space no-repeat", wantX: "space", wantY: "no-repeat"},
		{value: "round space", wantX: "round", wantY: "space"},
		{value: "repeat-x", wantX: "repeat", wantY: "no-repeat"},
		{value: "repeat-y", wantX: "no-repeat", wantY: "repeat"},
		{value: "invalid repeat", wantX: "repeat", wantY: "repeat"},
	}
	for _, tc := range cases {
		t.Run(tc.value, func(t *testing.T) {
			x, y := cssBackgroundRepeatModes(tc.value)
			if x != tc.wantX || y != tc.wantY {
				t.Fatalf("modes=(%q,%q), want (%q,%q)", x, y, tc.wantX, tc.wantY)
			}
		})
	}
}

func TestCSSBackgroundSpaceAxis(t *testing.T) {
	cases := []struct {
		name                   string
		area, tile, positioned float64
		wantGap                float64
		wantRepeat             bool
		wantOffset             float64
	}{
		{name: "multiple whole tiles", area: 8, tile: 3, positioned: 2, wantGap: 2, wantRepeat: true, wantOffset: 0},
		{name: "single tile keeps position", area: 5, tile: 3, positioned: 1, wantGap: 0, wantRepeat: false, wantOffset: 1},
		{name: "tile larger than area keeps position", area: 2, tile: 3, positioned: -0.5, wantGap: 0, wantRepeat: false, wantOffset: -0.5},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			gap, repeat, offset := cssBackgroundSpaceAxis(tc.area, tc.tile, tc.positioned)
			if gap != tc.wantGap || repeat != tc.wantRepeat || offset != tc.wantOffset {
				t.Fatalf("space axis=(gap %v, repeat %v, offset %v), want (%v,%v,%v)", gap, repeat, offset, tc.wantGap, tc.wantRepeat, tc.wantOffset)
			}
		})
	}
}

func TestCSSBackgroundOriginAndClipGeometry(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><head><style>
html,body{margin:0}
.box{width:20px;height:10px;padding:4px;border:2px solid black;
 background-color:red;background-image:url('/tile.png');
 background-origin:content-box;background-clip:padding-box}
</style></head><body><div class="box"></div></body></html>`))
	if err != nil {
		t.Fatal(err)
	}
	boxes, err := doc.Layout(100, 80)
	if err != nil {
		t.Fatal(err)
	}
	var target *LayoutBox
	var findBox func(*LayoutBox)
	findBox = func(current *LayoutBox) {
		if current == nil || target != nil {
			return
		}
		if current.TagName == "div" {
			target = current
			return
		}
		for _, child := range current.Children {
			findBox(child)
		}
	}
	for _, root := range boxes {
		findBox(root)
	}
	if target == nil {
		t.Fatalf("styled div layout box not found in %d root boxes", len(boxes))
	}
	tile := image.NewRGBA(image.Rect(0, 0, 2, 2))
	tile.Set(0, 0, color.RGBA{R: 255, A: 255})
	list := &DisplayList{Viewport: Rect{Width: 100, Height: 80}}
	backgrounds := map[*xhtml.Node][]image.Image{target.sourceNode: []image.Image{tile}}
	appendLayoutPaintCommands(list, target, collectCSSRules(doc), nil, backgrounds)
	var background, imageCommand *PaintCommand
	for i := range list.Items {
		switch list.Items[i].Kind {
		case PaintBackground:
			background = &list.Items[i]
		case PaintImage:
			imageCommand = &list.Items[i]
		}
	}
	if background == nil || imageCommand == nil {
		t.Fatalf("background commands missing: %+v", list.Items)
	}
	if got, want := background.ClipRect, (Rect{X: 2, Y: 2, Width: 28, Height: 18}); got != want {
		t.Fatalf("background color clip = %+v, want padding box %+v", got, want)
	}
	if got, want := imageCommand.Rect, (Rect{X: 6, Y: 6, Width: 20, Height: 10}); got != want {
		t.Fatalf("background image positioning area = %+v, want content box %+v", got, want)
	}
	if got, want := imageCommand.ClipRect, (Rect{X: 2, Y: 2, Width: 28, Height: 18}); got != want {
		t.Fatalf("background image clip = %+v, want padding box %+v", got, want)
	}
}

func TestCSSBackgroundColorClipUsesFinalImageLayerValue(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><head><style>
html,body{margin:0}
.box{width:20px;height:10px;padding:4px;border:2px solid black;
 background-color:red;background-image:url('/back.png'),url('/front.png');
 background-clip:content-box,padding-box}
</style></head><body><div class="box"></div></body></html>`))
	if err != nil {
		t.Fatal(err)
	}
	boxes, err := doc.Layout(100, 80)
	if err != nil {
		t.Fatal(err)
	}
	var target *LayoutBox
	var findBox func(*LayoutBox)
	findBox = func(current *LayoutBox) {
		if current == nil || target != nil {
			return
		}
		if current.TagName == "div" {
			target = current
			return
		}
		for _, child := range current.Children {
			findBox(child)
		}
	}
	for _, root := range boxes {
		findBox(root)
	}
	if target == nil {
		t.Fatal("styled div layout box not found")
	}
	tile := image.NewRGBA(image.Rect(0, 0, 1, 1))
	backgrounds := map[*xhtml.Node][]image.Image{target.sourceNode: []image.Image{tile, tile}}
	list := &DisplayList{Viewport: Rect{Width: 100, Height: 80}}
	appendLayoutPaintCommands(list, target, collectCSSRules(doc), nil, backgrounds)
	var colorCommand *PaintCommand
	for i := range list.Items {
		if list.Items[i].Kind == PaintBackground {
			colorCommand = &list.Items[i]
			break
		}
	}
	if colorCommand == nil {
		t.Fatal("background color command missing")
	}
	want := Rect{X: 2, Y: 2, Width: 28, Height: 18}
	if colorCommand.ClipRect != want {
		t.Fatalf("background color clip = %+v, want final image layer's padding-box %+v", colorCommand.ClipRect, want)
	}
	// Transparent image layers must leave the clipped background color visible,
	// while the background color must not leak beyond the selected clip box.
	got, err := RasterizeDisplayList(list)
	if err != nil {
		t.Fatal(err)
	}
	assertPixel := func(x, y int, expected color.RGBA) {
		t.Helper()
		actual := color.RGBAModel.Convert(got.At(x, y)).(color.RGBA)
		if actual != expected {
			t.Errorf("raster pixel (%d,%d) = %#v, want %#v", x, y, actual, expected)
		}
	}
	assertPixel(3, 3, color.RGBA{R: 255, A: 255}) // padding-box background
	assertPixel(5, 5, color.RGBA{R: 255, A: 255}) // outside content, inside padding
	assertPixel(1, 1, color.RGBA{A: 255})         // opaque border, outside background clip
	assertPixel(33, 23, color.RGBA{})             // outside border and background clip
}

func TestRasterizeBackgroundImageRespectsClipRect(t *testing.T) {
	tile := image.NewRGBA(image.Rect(0, 0, 1, 1))
	tile.Set(0, 0, color.RGBA{R: 255, A: 255})
	list := &DisplayList{
		Viewport: Rect{Width: 6, Height: 6},
		Items: []PaintCommand{{
			Kind:     PaintImage,
			Rect:     Rect{X: 1, Y: 1, Width: 4, Height: 4},
			ClipRect: Rect{X: 2, Y: 2, Width: 2, Height: 2},
			Image:    tile, SourceRect: tile.Bounds(), TileImage: true, RepeatX: true, RepeatY: true,
			TileWidth: 1, TileHeight: 1,
		}},
	}
	got, err := RasterizeDisplayList(list)
	if err != nil {
		t.Fatal(err)
	}
	for y := 0; y < 6; y++ {
		for x := 0; x < 6; x++ {
			_, _, _, alpha := got.At(x, y).RGBA()
			inside := x >= 2 && x < 4 && y >= 2 && y < 4
			if inside && alpha == 0 {
				t.Fatalf("pixel (%d,%d) was clipped inside clip rect", x, y)
			}
			if !inside && alpha != 0 {
				t.Fatalf("pixel (%d,%d) escaped clip rect", x, y)
			}
		}
	}
}

func TestCSSBackgroundRoundTileSize(t *testing.T) {
	cases := []struct{ area, tile, want float64 }{
		{area: 10, tile: 3, want: 10.0 / 3.0},
		{area: 8, tile: 3, want: 8.0 / 3.0},
		{area: 2, tile: 3, want: 2},
		{area: 0, tile: 3, want: 3},
	}
	for _, tc := range cases {
		if got := cssBackgroundRoundTileSize(tc.area, tc.tile); got != tc.want {
			t.Errorf("round tile size(%v,%v) = %v, want %v", tc.area, tc.tile, got, tc.want)
		}
	}
}

func TestRasterizeCSSBackgroundSpaceTiles(t *testing.T) {
	tile := image.NewRGBA(image.Rect(0, 0, 3, 1))
	for x := 0; x < 3; x++ {
		tile.Set(x, 0, color.RGBA{R: 255, A: 255})
	}
	list := &DisplayList{
		Viewport: Rect{Width: 8, Height: 1},
		Items: []PaintCommand{{
			Kind: PaintImage, Rect: Rect{Width: 8, Height: 1}, Image: tile,
			SourceRect: tile.Bounds(), TileImage: true, RepeatX: true,
			TileWidth: 3, TileHeight: 1, SpaceX: true, TileGapX: 2,
		}},
	}
	pixels, err := RasterizeDisplayList(list)
	if err != nil {
		t.Fatal(err)
	}
	for x := 0; x < 8; x++ {
		got := color.RGBAModel.Convert(pixels.At(x, 0)).(color.RGBA).A > 0
		want := x < 3 || x >= 5
		if got != want {
			t.Errorf("pixel x=%d painted=%v, want %v", x, got, want)
		}
	}
}

func TestRasterizeCSSBackgroundRoundTiles(t *testing.T) {
	tile := image.NewRGBA(image.Rect(0, 0, 3, 1))
	for x := 0; x < 3; x++ {
		tile.Set(x, 0, color.RGBA{G: 255, A: 255})
	}
	width := cssBackgroundRoundTileSize(10, 3)
	list := &DisplayList{
		Viewport: Rect{Width: 10, Height: 1},
		Items: []PaintCommand{{
			Kind: PaintImage, Rect: Rect{Width: 10, Height: 1}, Image: tile,
			SourceRect: tile.Bounds(), TileImage: true, RepeatX: true,
			TileWidth: width, TileHeight: 1,
		}},
	}
	pixels, err := RasterizeDisplayList(list)
	if err != nil {
		t.Fatal(err)
	}
	for x := 0; x < 10; x++ {
		got := color.RGBAModel.Convert(pixels.At(x, 0)).(color.RGBA).A > 0
		if !got {
			t.Errorf("round tile left pixel x=%d unpainted", x)
		}
	}
}

func TestDocumentDisplayListAppliesCSSBackgroundRepeatModes(t *testing.T) {
	cases := []struct {
		name, repeat           string
		width                  int
		wantSpace              bool
		wantGap, wantTileWidth float64
	}{
		{name: "space", repeat: "space no-repeat", width: 8, wantSpace: true, wantGap: 2, wantTileWidth: 3},
		{name: "round", repeat: "round no-repeat", width: 10, wantTileWidth: 10.0 / 3.0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			doc, err := parseDocument(strings.NewReader(`<html><head><style>
				html,body{margin:0} #tile{width:` + strconv.Itoa(tc.width) + `px;height:1px;margin:0;
				background-image:url('/tile.png');background-repeat:` + tc.repeat + `;
				background-size:3px 1px}
			</style></head><body><div id="tile"></div></body></html>`))
			if err != nil {
				t.Fatal(err)
			}
			node := doc.QuerySelector("#tile").node
			tile := image.NewRGBA(image.Rect(0, 0, 3, 1))
			for x := 0; x < 3; x++ {
				tile.Set(x, 0, color.RGBA{R: 255, A: 255})
			}
			doc.setBackgroundImageResource(node, tile)
			list, err := doc.DisplayList(tc.width, 1)
			if err != nil {
				t.Fatal(err)
			}
			var command *PaintCommand
			for i := range list.Items {
				if list.Items[i].Kind == PaintImage && list.Items[i].TagName == "div" {
					command = &list.Items[i]
					break
				}
			}
			if command == nil {
				t.Fatal("background image paint command not found")
			}
			if command.SpaceX != tc.wantSpace {
				t.Errorf("SpaceX=%v, want %v", command.SpaceX, tc.wantSpace)
			}
			if math.Abs(command.TileGapX-tc.wantGap) > 1e-9 {
				t.Errorf("TileGapX=%v, want %v", command.TileGapX, tc.wantGap)
			}
			if math.Abs(command.TileWidth-tc.wantTileWidth) > 1e-9 {
				t.Errorf("TileWidth=%v, want %v", command.TileWidth, tc.wantTileWidth)
			}
			if command.RepeatY || command.SpaceY {
				t.Errorf("vertical repeat metadata = repeat:%v space:%v, want no-repeat", command.RepeatY, command.SpaceY)
			}
		})
	}
}

// Exercise background-repeat through CSS parsing, display-list generation,
// and final raster sampling rather than testing only paint-command metadata.
func TestDocumentDisplayListRasterizesBackgroundRepeatModes(t *testing.T) {
	cases := []struct {
		name, repeat          string
		width, height         int
		tileWidth, tileHeight int
		wantRows              []string
	}{
		{name: "repeat-x", repeat: "repeat-x", width: 8, height: 1, tileWidth: 3, tileHeight: 1, wantRows: []string{"########"}},
		{name: "repeat-y", repeat: "no-repeat repeat", width: 1, height: 6, tileWidth: 1, tileHeight: 2, wantRows: []string{"#", "#", "#", "#", "#", "#"}},
		{name: "no-repeat", repeat: "no-repeat", width: 8, height: 1, tileWidth: 3, tileHeight: 1, wantRows: []string{"###....."}},
		{name: "space-x", repeat: "space no-repeat", width: 8, height: 1, tileWidth: 3, tileHeight: 1, wantRows: []string{"###..###"}},
		{name: "round-x", repeat: "round no-repeat", width: 10, height: 1, tileWidth: 3, tileHeight: 1, wantRows: []string{"##########"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			doc, err := parseDocument(strings.NewReader(`<html><head><style>
html,body{margin:0} #tile{width:` + strconv.Itoa(tc.width) + `px;height:` + strconv.Itoa(tc.height) + `px;
background-image:url('/tile.png');background-repeat:` + tc.repeat + `;
background-size:` + strconv.Itoa(tc.tileWidth) + `px ` + strconv.Itoa(tc.tileHeight) + `px}
</style></head><body><div id="tile"></div></body></html>`))
			if err != nil {
				t.Fatal(err)
			}
			node := doc.QuerySelector("#tile").node
			tile := image.NewRGBA(image.Rect(0, 0, tc.tileWidth, tc.tileHeight))
			for y := 0; y < tc.tileHeight; y++ {
				for x := 0; x < tc.tileWidth; x++ {
					tile.Set(x, y, color.RGBA{R: 255, A: 255})
				}
			}
			doc.setBackgroundImageResource(node, tile)
			list, err := doc.DisplayList(tc.width, tc.height)
			if err != nil {
				t.Fatal(err)
			}
			pixels, err := RasterizeDisplayList(list)
			if err != nil {
				t.Fatal(err)
			}
			for y, row := range tc.wantRows {
				for x, expected := range row {
					got := color.RGBAModel.Convert(pixels.At(x, y)).(color.RGBA).A > 0
					want := expected == '#'
					if got != want {
						t.Errorf("pixel (%d,%d) painted=%v, want %v; row=%q", x, y, got, want, row)
					}
				}
			}
		})
	}
}

// Every background-image layer has its own repeat, position and size values.
// The display list stores back-to-front paint order while retaining the CSS
// front-to-back layer-to-resource association.
func TestDocumentDisplayListResolvesBackgroundPropertiesPerLayer(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><head><style>
		html,body{margin:0} #tile{width:10px;height:8px;
		background-image:url('/front.png'),url('/back.png');
		background-repeat:no-repeat,repeat-x;
		background-position:left top,right bottom;
		background-size:4px 2px,6px 3px;
		padding:2px;border:1px solid black;
		background-origin:content-box,padding-box;
		background-clip:content-box,padding-box}
	</style></head><body><div id="tile"></div></body></html>`))
	if err != nil {
		t.Fatal(err)
	}
	node := doc.QuerySelector("#tile").node
	front := image.NewRGBA(image.Rect(0, 0, 2, 1))
	back := image.NewRGBA(image.Rect(0, 0, 2, 1))
	doc.setBackgroundImageResource(node, front)
	doc.setBackgroundImageResource(node, back)
	list, err := doc.DisplayList(10, 8)
	if err != nil {
		t.Fatal(err)
	}
	var commands []PaintCommand
	for _, item := range list.Items {
		if item.Kind == PaintImage && item.TagName == "div" {
			commands = append(commands, item)
		}
	}
	if len(commands) != 2 {
		t.Fatalf("background image commands = %d, want 2", len(commands))
	}
	// Back layer is emitted first for back-to-front compositing.
	backLayer, frontLayer := commands[0], commands[1]
	if backLayer.Image != back || frontLayer.Image != front {
		t.Fatalf("layer resource order = (%p,%p), want back %p then front %p", backLayer.Image, frontLayer.Image, back, front)
	}
	if backLayer.TileWidth != 6 || backLayer.TileHeight != 3 || backLayer.TileOffsetX != 8 || backLayer.TileOffsetY != 9 {
		t.Errorf("back layer size/offset = (%v,%v)/(%v,%v), want (6,3)/(8,9)", backLayer.TileWidth, backLayer.TileHeight, backLayer.TileOffsetX, backLayer.TileOffsetY)
	}
	if got, want := backLayer.Rect, (Rect{X: 1, Y: 1, Width: 14, Height: 12}); got != want {
		t.Errorf("back layer positioning area = %+v, want padding box %+v", got, want)
	}
	if got, want := backLayer.ClipRect, (Rect{X: 1, Y: 1, Width: 14, Height: 12}); got != want {
		t.Errorf("back layer clip = %+v, want padding box %+v", got, want)
	}
	if !backLayer.RepeatX || backLayer.RepeatY {
		t.Errorf("back layer repeat = (%v,%v), want (true,false)", backLayer.RepeatX, backLayer.RepeatY)
	}
	if frontLayer.TileWidth != 4 || frontLayer.TileHeight != 2 || frontLayer.TileOffsetX != 0 || frontLayer.TileOffsetY != 0 {
		t.Errorf("front layer size/offset = (%v,%v)/(%v,%v), want (4,2)/(0,0)", frontLayer.TileWidth, frontLayer.TileHeight, frontLayer.TileOffsetX, frontLayer.TileOffsetY)
	}
	if got, want := frontLayer.Rect, (Rect{X: 3, Y: 3, Width: 10, Height: 8}); got != want {
		t.Errorf("front layer positioning area = %+v, want content box %+v", got, want)
	}
	if got, want := frontLayer.ClipRect, (Rect{X: 3, Y: 3, Width: 10, Height: 8}); got != want {
		t.Errorf("front layer clip = %+v, want content box %+v", got, want)
	}
	if frontLayer.RepeatX || frontLayer.RepeatY {
		t.Errorf("front layer repeat = (%v,%v), want (false,false)", frontLayer.RepeatX, frontLayer.RepeatY)
	}
}

// Four-value background-position edge offsets must survive style resolution
// and reach the generated paint command relative to the selected origin box.
func TestDocumentDisplayListAppliesBackgroundPositionEdgeOffsets(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><head><style>
		html,body{margin:0} #tile{width:10px;height:8px;
		background-image:url('/tile.png');background-repeat:no-repeat;
		background-size:3px 2px;background-position:right 2px bottom 1px;
		padding:2px;border:1px solid black;background-origin:padding-box}
	</style></head><body><div id="tile"></div></body></html>`))
	if err != nil {
		t.Fatal(err)
	}
	node := doc.QuerySelector("#tile").node
	tile := image.NewRGBA(image.Rect(0, 0, 3, 2))
	doc.setBackgroundImageResource(node, tile)
	list, err := doc.DisplayList(20, 16)
	if err != nil {
		t.Fatal(err)
	}
	var command *PaintCommand
	for i := range list.Items {
		item := &list.Items[i]
		if item.Kind == PaintImage && item.TagName == "div" {
			command = item
			break
		}
	}
	if command == nil {
		t.Fatal("missing background image paint command")
	}
	if command.TileOffsetX != 9 || command.TileOffsetY != 9 {
		t.Errorf("edge-offset tile position = (%v,%v), want (9,9)", command.TileOffsetX, command.TileOffsetY)
	}
	if got, want := command.Rect, (Rect{X: 1, Y: 1, Width: 14, Height: 12}); got != want {
		t.Errorf("positioning area = %+v, want padding box %+v", got, want)
	}
	if command.RepeatX || command.RepeatY {
		t.Errorf("repeat axes = (%v,%v), want (false,false)", command.RepeatX, command.RepeatY)
	}
}

// Cover and contain sizing must resolve against the selected background positioning area
// and carry the centered crop/letterbox offset into the paint command.
func TestDocumentDisplayListAppliesCSSBackgroundCoverAndContain(t *testing.T) {
	cases := []struct {
		name, size                          string
		wantWidth, wantHeight, wantX, wantY float64
	}{
		{name: "cover", size: "cover", wantWidth: 160, wantHeight: 80, wantX: -30, wantY: 0},
		{name: "contain", size: "contain", wantWidth: 100, wantHeight: 50, wantX: 0, wantY: 15},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			doc, err := parseDocument(strings.NewReader(`<html><head><style>
				html,body{margin:0} #tile{width:100px;height:80px;
				background-image:url('/tile.png');background-repeat:no-repeat;
				background-size:` + tc.size + `;background-position:center center}
			</style></head><body><div id="tile"></div></body></html>`))
			if err != nil {
				t.Fatal(err)
			}
			node := doc.QuerySelector("#tile").node
			tile := image.NewRGBA(image.Rect(0, 0, 40, 20))
			doc.setBackgroundImageResource(node, tile)
			list, err := doc.DisplayList(100, 80)
			if err != nil {
				t.Fatal(err)
			}
			var command *PaintCommand
			for i := range list.Items {
				if list.Items[i].Kind == PaintImage && list.Items[i].TagName == "div" {
					command = &list.Items[i]
					break
				}
			}
			if command == nil {
				t.Fatal("background image paint command not found")
			}
			if command.TileWidth != tc.wantWidth || command.TileHeight != tc.wantHeight {
				t.Errorf("tile size=(%v,%v), want (%v,%v)", command.TileWidth, command.TileHeight, tc.wantWidth, tc.wantHeight)
			}
			if command.TileOffsetX != tc.wantX || command.TileOffsetY != tc.wantY {
				t.Errorf("tile offset=(%v,%v), want (%v,%v)", command.TileOffsetX, command.TileOffsetY, tc.wantX, tc.wantY)
			}
			if command.RepeatX || command.RepeatY {
				t.Errorf("cover/contain no-repeat metadata = (%v,%v), want (false,false)", command.RepeatX, command.RepeatY)
			}
		})
	}
}

// Zero-sized CSS background images are valid but have no painted area. They
// must not fall back to the decoded image's intrinsic dimensions.
func TestDocumentDisplayListSkipsZeroSizedCSSBackgroundImages(t *testing.T) {
	for _, size := range []string{"0px 10px", "10px 0px", "0px"} {
		t.Run(size, func(t *testing.T) {
			doc, err := parseDocument(strings.NewReader(`<html><head><style>
html,body{margin:0} #tile{width:4px;height:4px;background-image:url('/tile.png');background-size:` + size + `;}
</style></head><body><div id="tile"></div></body></html>`))
			if err != nil {
				t.Fatal(err)
			}
			node := doc.QuerySelector("#tile").node
			tile := image.NewRGBA(image.Rect(0, 0, 2, 1))
			tile.Set(0, 0, color.RGBA{R: 255, A: 255})
			doc.setBackgroundImageResource(node, tile)
			list, err := doc.DisplayList(4, 4)
			if err != nil {
				t.Fatal(err)
			}
			for _, command := range list.Items {
				if command.Kind == PaintImage && command.TagName == "div" {
					t.Fatalf("zero-sized background-size %q emitted image command: %+v", size, command)
				}
			}
		})
	}
}

// Fixed CSS backgrounds use the viewport for image positioning while keeping
// the element's background-clip as the raster clip.
func TestDocumentDisplayListFixedBackgroundAttachmentUsesViewportOrigin(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><head><style>
html,body{margin:0} #tile{width:2px;height:1px;margin-left:1px;background-image:url('/tile.png');
background-attachment:fixed;background-repeat:no-repeat;background-size:2px 1px;}
</style></head><body><div id="tile"></div></body></html>`))
	if err != nil {
		t.Fatal(err)
	}
	node := doc.QuerySelector("#tile").node
	tile := image.NewRGBA(image.Rect(0, 0, 2, 1))
	tile.Set(0, 0, color.RGBA{R: 255, A: 255})
	tile.Set(1, 0, color.RGBA{B: 255, A: 255})
	doc.setBackgroundImageResource(node, tile)
	list, err := doc.DisplayList(4, 1)
	if err != nil {
		t.Fatal(err)
	}
	var command *PaintCommand
	for i := range list.Items {
		if list.Items[i].Kind == PaintImage && list.Items[i].TagName == "div" {
			command = &list.Items[i]
			break
		}
	}
	if command == nil {
		t.Fatal("fixed background image paint command not found")
	}
	if command.Rect != list.Viewport {
		t.Errorf("fixed background positioning rect = %+v, want viewport %+v", command.Rect, list.Viewport)
	}
	if command.ClipRect.X != 1 || command.ClipRect.Width != 2 {
		t.Errorf("fixed background clip = %+v, want element box x=1 width=2", command.ClipRect)
	}
	pixels, err := RasterizeDisplayList(list)
	if err != nil {
		t.Fatal(err)
	}
	got := color.RGBAModel.Convert(pixels.At(1, 0)).(color.RGBA)
	if got.B == 0 || got.R != 0 {
		t.Fatalf("viewport-anchored fixed background pixel = %#v, want blue source pixel", got)
	}
}

// Scroll is the initial attachment value; local currently uses the same
// non-fixed positioning until scroll-container offsets are modeled.
func TestDocumentDisplayListBackgroundAttachmentScrollDefaults(t *testing.T) {
	for _, declaration := range []string{"", "background-attachment:scroll;"} {
		t.Run(declaration, func(t *testing.T) {
			doc, err := parseDocument(strings.NewReader(`<html><head><style>
html,body{margin:0} #tile{width:2px;height:1px;margin-left:1px;background-image:url('/tile.png');` + declaration + `}
</style></head><body><div id="tile"></div></body></html>`))
			if err != nil {
				t.Fatal(err)
			}
			node := doc.QuerySelector("#tile").node
			tile := image.NewRGBA(image.Rect(0, 0, 1, 1))
			tile.Set(0, 0, color.RGBA{R: 255, A: 255})
			doc.setBackgroundImageResource(node, tile)
			list, err := doc.DisplayList(4, 1)
			if err != nil {
				t.Fatal(err)
			}
			for _, command := range list.Items {
				if command.Kind == PaintImage && command.TagName == "div" {
					if command.Rect.X != 1 {
						t.Errorf("scroll positioning rect x=%v, want element x=1", command.Rect.X)
					}
					return
				}
			}
			t.Fatal("background image paint command not found")
		})
	}
}

// Each comma-separated background layer resolves its own attachment value.
// The first CSS layer is frontmost but paint commands are emitted back-to-front.
func TestDocumentDisplayListResolvesBackgroundAttachmentPerLayer(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><head><style>
html,body{margin:0} #tile{width:2px;height:1px;margin-left:1px;
background-image:url('/fixed.png'),url('/scroll.png');
background-attachment:fixed,scroll;background-repeat:no-repeat;background-size:2px 1px;}
</style></head><body><div id="tile"></div></body></html>`))
	if err != nil {
		t.Fatal(err)
	}
	node := doc.QuerySelector("#tile").node
	fixed := image.NewRGBA(image.Rect(0, 0, 2, 1))
	// The element begins at viewport x=1, so a viewport-anchored image
	// must sample its second source pixel at the clipped left edge.
	fixed.Set(1, 0, color.RGBA{R: 255, A: 255})
	scroll := image.NewRGBA(image.Rect(0, 0, 2, 1))
	scroll.Set(0, 0, color.RGBA{B: 255, A: 255})
	// Resources are associated in CSS declaration order (front to back).
	doc.setBackgroundImageResource(node, fixed)
	doc.setBackgroundImageResource(node, scroll)
	list, err := doc.DisplayList(4, 1)
	if err != nil {
		t.Fatal(err)
	}
	var images []PaintCommand
	for _, command := range list.Items {
		if command.Kind == PaintImage && command.TagName == "div" {
			images = append(images, command)
		}
	}
	if len(images) != 2 {
		t.Fatalf("background image commands = %d, want 2", len(images))
	}
	// Backmost scroll layer is emitted first and remains element-relative.
	if images[0].Rect.X != 1 {
		t.Errorf("back scroll layer rect = %+v, want element x=1", images[0].Rect)
	}
	// Frontmost fixed layer is emitted last and uses the viewport origin.
	if images[1].Rect != list.Viewport {
		t.Errorf("front fixed layer rect = %+v, want viewport %+v", images[1].Rect, list.Viewport)
	}
	for i, command := range images {
		if command.ClipRect.X != 1 || command.ClipRect.Width != 2 {
			t.Errorf("layer %d clip = %+v, want element clip x=1 width=2", i, command.ClipRect)
		}
	}
	pixels, err := RasterizeDisplayList(list)
	if err != nil {
		t.Fatal(err)
	}
	got := color.RGBAModel.Convert(pixels.At(1, 0)).(color.RGBA)
	if got.R != 255 || got.B != 0 {
		t.Fatalf("mixed attachment compositing pixel = %#v, want front fixed red over back scroll blue", got)
	}
}

// Background image layers composite back-to-front with source alpha preserved.
// The front no-repeat layer covers only the first pixel; the second pixel
// exposes the translucent back layer over the element background color.
func TestDocumentDisplayListRasterizesLayeredBackgroundAlphaInPaintOrder(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><head><style>
html,body{margin:0} #tile{width:2px;height:1px;background-color:#00ff00;
background-image:url('/front.png'),url('/back.png');
background-repeat:no-repeat;background-position:left top;
background-size:1px 1px,2px 1px}
</style></head><body><div id="tile"></div></body></html>`))
	if err != nil {
		t.Fatal(err)
	}
	node := doc.QuerySelector("#tile").node
	front := image.NewRGBA(image.Rect(0, 0, 1, 1))
	front.SetRGBA(0, 0, color.RGBA{R: 128, A: 128})
	back := image.NewRGBA(image.Rect(0, 0, 1, 1))
	back.SetRGBA(0, 0, color.RGBA{B: 128, A: 128})
	doc.setBackgroundImageResource(node, front)
	doc.setBackgroundImageResource(node, back)

	list, err := doc.DisplayList(2, 1)
	if err != nil {
		t.Fatal(err)
	}
	var layers []PaintCommand
	for _, command := range list.Items {
		if command.Kind == PaintImage && command.TagName == "div" {
			layers = append(layers, command)
		}
	}
	if len(layers) != 2 {
		t.Fatalf("background image commands = %d, want 2", len(layers))
	}
	if layers[0].Image != back || layers[1].Image != front {
		t.Fatal("background image commands are not emitted back-to-front")
	}
	pixels, err := RasterizeDisplayList(list)
	if err != nil {
		t.Fatal(err)
	}

	// Build reference pixels with the required CSS order: background color,
	// back image, then front image. draw.Over also checks alpha accumulation.
	want := image.NewRGBA(image.Rect(0, 0, 2, 1))
	draw.Draw(want, want.Bounds(), &image.Uniform{C: color.RGBA{G: 255, A: 255}}, image.Point{}, draw.Src)
	for x := 0; x < 2; x++ {
		draw.Draw(want, image.Rect(x, 0, x+1, 1), back, image.Point{}, draw.Over)
	}
	draw.Draw(want, image.Rect(0, 0, 1, 1), front, image.Point{}, draw.Over)
	for x := 0; x < 2; x++ {
		got := color.RGBAModel.Convert(pixels.At(x, 0)).(color.RGBA)
		expected := want.RGBAAt(x, 0)
		if got != expected {
			t.Errorf("pixel x=%d = %#v, want %#v (background, back layer, front layer)", x, got, expected)
		}
	}
}

// Each image layer must apply its own background-clip during final raster
// compositing: the back layer reaches the padding box, while the front layer
// is restricted to the content box.
func TestDocumentDisplayListRasterizesPerLayerBackgroundClips(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><head><style>
html,body{margin:0}
#tile{width:4px;height:2px;padding:2px;border:1px solid black;
background-color:#00ff00;
background-image:url('/front.png'),url('/back.png');
background-repeat:repeat;background-size:1px 1px;
background-origin:padding-box;
background-clip:content-box,padding-box}
</style></head><body><div id="tile"></div></body></html>`))
	if err != nil {
		t.Fatal(err)
	}
	node := doc.QuerySelector("#tile").node
	front := image.NewRGBA(image.Rect(0, 0, 1, 1))
	front.SetRGBA(0, 0, color.RGBA{R: 128, A: 128})
	back := image.NewRGBA(image.Rect(0, 0, 1, 1))
	back.SetRGBA(0, 0, color.RGBA{B: 128, A: 128})
	doc.setBackgroundImageResource(node, front)
	doc.setBackgroundImageResource(node, back)

	list, err := doc.DisplayList(12, 10)
	if err != nil {
		t.Fatal(err)
	}
	var layers []PaintCommand
	for _, command := range list.Items {
		if command.Kind == PaintImage && command.TagName == "div" {
			layers = append(layers, command)
		}
	}
	if len(layers) != 2 {
		t.Fatalf("background image commands = %d, want 2", len(layers))
	}
	backLayer, frontLayer := layers[0], layers[1]
	if backLayer.Image != back || frontLayer.Image != front {
		t.Fatal("background image commands are not emitted back-to-front")
	}
	if backLayer.ClipRect == frontLayer.ClipRect {
		t.Fatalf("per-layer clip rectangles are identical: back=%+v front=%+v", backLayer.ClipRect, frontLayer.ClipRect)
	}
	if frontLayer.ClipRect.Width >= backLayer.ClipRect.Width || frontLayer.ClipRect.Height >= backLayer.ClipRect.Height {
		t.Fatalf("content-box clip %+v should be strictly inside padding-box clip %+v", frontLayer.ClipRect, backLayer.ClipRect)
	}
	pixels, err := RasterizeDisplayList(list)
	if err != nil {
		t.Fatal(err)
	}

	insideX := int(math.Floor(frontLayer.ClipRect.X + frontLayer.ClipRect.Width/2))
	insideY := int(math.Floor(frontLayer.ClipRect.Y + frontLayer.ClipRect.Height/2))
	paddingX, paddingY := -1, -1
	for y := int(math.Floor(backLayer.ClipRect.Y)); y < int(math.Ceil(backLayer.ClipRect.Y+backLayer.ClipRect.Height)); y++ {
		for x := int(math.Floor(backLayer.ClipRect.X)); x < int(math.Ceil(backLayer.ClipRect.X+backLayer.ClipRect.Width)); x++ {
			if float64(x)+0.5 < frontLayer.ClipRect.X || float64(x)+0.5 >= frontLayer.ClipRect.X+frontLayer.ClipRect.Width ||
				float64(y)+0.5 < frontLayer.ClipRect.Y || float64(y)+0.5 >= frontLayer.ClipRect.Y+frontLayer.ClipRect.Height {
				paddingX, paddingY = x, y
				break
			}
		}
		if paddingX >= 0 {
			break
		}
	}
	if paddingX < 0 {
		t.Fatalf("fixture has no padding-box-only pixel: back=%+v front=%+v", backLayer.ClipRect, frontLayer.ClipRect)
	}

	wantInside := image.NewRGBA(image.Rect(0, 0, 1, 1))
	wantInside.SetRGBA(0, 0, color.RGBA{G: 255, A: 255})
	draw.Draw(wantInside, wantInside.Bounds(), back, image.Point{}, draw.Over)
	draw.Draw(wantInside, wantInside.Bounds(), front, image.Point{}, draw.Over)
	gotInside := color.RGBAModel.Convert(pixels.At(insideX, insideY)).(color.RGBA)
	if want := wantInside.RGBAAt(0, 0); gotInside != want {
		t.Errorf("content-box pixel = %#v, want back+front layers over background %#v", gotInside, want)
	}

	wantPadding := image.NewRGBA(image.Rect(0, 0, 1, 1))
	wantPadding.SetRGBA(0, 0, color.RGBA{G: 255, A: 255})
	draw.Draw(wantPadding, wantPadding.Bounds(), back, image.Point{}, draw.Over)
	gotPadding := color.RGBAModel.Convert(pixels.At(paddingX, paddingY)).(color.RGBA)
	if want := wantPadding.RGBAAt(0, 0); gotPadding != want {
		t.Errorf("padding-only pixel (%d,%d) = %#v, want back layer over background %#v", paddingX, paddingY, gotPadding, want)
	}
}

// Background painting is clipped independently from the border: the image
// stays in the content box, padding remains clear, and the border stays visible.
func TestDocumentDisplayListRasterizesBackgroundClipAlongsideBorder(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><head><style>
html,body{margin:0}
#tile{width:4px;height:2px;padding:2px;border:2px solid red;
background-color:green;background-image:url('/tile.png');
background-repeat:no-repeat;background-size:1px 1px;
background-origin:content-box;background-clip:content-box}
</style></head><body><div id="tile"></div></body></html>`))
	if err != nil {
		t.Fatal(err)
	}
	node := doc.QuerySelector("#tile").node
	tile := image.NewRGBA(image.Rect(0, 0, 1, 1))
	tile.SetRGBA(0, 0, color.RGBA{B: 255, A: 255})
	doc.setBackgroundImageResource(node, tile)

	list, err := doc.DisplayList(16, 14)
	if err != nil {
		t.Fatal(err)
	}
	var imageCommand *PaintCommand
	var borderCommands int
	for i := range list.Items {
		command := &list.Items[i]
		if command.Kind == PaintImage && command.TagName == "div" {
			imageCommand = command
		}
		if command.Kind == PaintBorder && command.TagName == "div" {
			borderCommands++
		}
	}
	if imageCommand == nil {
		t.Fatal("background image command missing")
	}
	if borderCommands == 0 {
		t.Fatal("border paint commands missing")
	}
	pixels, err := RasterizeDisplayList(list)
	if err != nil {
		t.Fatal(err)
	}

	assertPixel := func(x, y int, want color.RGBA, description string) {
		t.Helper()
		got := color.RGBAModel.Convert(pixels.At(x, y)).(color.RGBA)
		if got != want {
			t.Errorf("%s pixel (%d,%d) = %#v, want %#v", description, x, y, got, want)
		}
	}
	// The two-pixel border is outside the content-box background clip.
	assertPixel(0, 0, color.RGBA{R: 255, A: 255}, "border")
	// The padding area is neither background image nor background color.
	assertPixel(3, 3, color.RGBA{}, "padding")
	// The one-pixel image is painted at the content-box origin.
	contentX, contentY := int(math.Floor(imageCommand.ClipRect.X)), int(math.Floor(imageCommand.ClipRect.Y))
	assertPixel(contentX, contentY, color.RGBA{B: 255, A: 255}, "content background image")
}

func TestDocumentDisplayListClipsDescendantPaintAtOverflowPaddingBox(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<!doctype html>
<html><body style="margin: 0">
<div style="width: 20px; height: 20px; padding: 5px; border-right-width: 5px; border-right-color: red; overflow: hidden; background-color: red">
  <div style="width: 40px; height: 40px; background-color: blue"></div>
</div>
</body></html>`))
	if err != nil {
		t.Fatal(err)
	}
	list, err := doc.DisplayList(80, 80)
	if err != nil {
		t.Fatal(err)
	}

	var child PaintCommand
	found := false
	for _, command := range list.Items {
		if command.Kind == PaintBackground && command.Color == "blue" {
			child, found = command, true
			break
		}
	}
	if !found {
		t.Fatal("missing descendant background command")
	}
	// The descendant's own background box begins at (5, 5), so its
	// effective paint clip is the intersection of that box and the
	// ancestor's 30×30 padding-box overflow clip.
	wantClip := Rect{X: 5, Y: 5, Width: 25, Height: 25}
	if child.ClipRect != wantClip {
		t.Fatalf("descendant clip = %+v, want descendant/ancestor clip intersection %+v", child.ClipRect, wantClip)
	}
	if child.Rect.Width < wantClip.Width || child.Rect.Height < wantClip.Height {
		t.Fatalf("fixture child should overflow the scrollport: %+v", child.Rect)
	}

	pixels, err := RasterizeDisplayList(list)
	if err != nil {
		t.Fatal(err)
	}
	inside := color.RGBAModel.Convert(pixels.At(29, 29)).(color.RGBA)
	outside := color.RGBAModel.Convert(pixels.At(32, 15)).(color.RGBA)
	if inside.B == 0 || inside.R != 0 {
		t.Fatalf("pixel inside overflow clip = %#v, want blue descendant", inside)
	}
	if outside.R == 0 || outside.B != 0 {
		t.Fatalf("pixel beyond overflow clip = %#v, want the parent's visible right border", outside)
	}
}

func TestDocumentDisplayListOverflowXDoesNotClipVisibleY(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<!doctype html>
<html><body style="margin: 0">
<div style="width: 20px; height: 20px; overflow-x: clip; overflow-y: visible">
  <div style="width: 40px; height: 40px; background-color: blue"></div>
</div>
</body></html>`))
	if err != nil {
		t.Fatal(err)
	}
	list, err := doc.DisplayList(80, 80)
	if err != nil {
		t.Fatal(err)
	}
	for _, command := range list.Items {
		if command.Kind != PaintBackground || command.Color != "blue" {
			continue
		}
		want := Rect{X: 0, Y: 0, Width: 20, Height: 40}
		if command.ClipRect != want {
			t.Fatalf("overflow-x clip = %+v, want axis-specific clip %+v", command.ClipRect, want)
		}
		pixels, err := RasterizeDisplayList(list)
		if err != nil {
			t.Fatal(err)
		}
		below := color.RGBAModel.Convert(pixels.At(10, 30)).(color.RGBA)
		if below.B == 0 {
			t.Fatalf("visible-y descendant pixel = %#v, want blue", below)
		}
		return
	}
	t.Fatal("missing descendant background command")
}

func TestDocumentDisplayListOverflowYDoesNotClipVisibleX(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<!doctype html>
<html><body style="margin: 0">
<div style="width: 20px; height: 20px; overflow-x: visible; overflow-y: clip">
  <div style="width: 40px; height: 40px; background-color: blue"></div>
</div>
</body></html>`))
	if err != nil {
		t.Fatal(err)
	}
	list, err := doc.DisplayList(80, 80)
	if err != nil {
		t.Fatal(err)
	}
	for _, command := range list.Items {
		if command.Kind != PaintBackground || command.Color != "blue" {
			continue
		}
		want := Rect{X: 0, Y: 0, Width: 40, Height: 20}
		if command.ClipRect != want {
			t.Fatalf("overflow-y clip = %+v, want axis-specific clip %+v", command.ClipRect, want)
		}
		pixels, err := RasterizeDisplayList(list)
		if err != nil {
			t.Fatal(err)
		}
		right := color.RGBAModel.Convert(pixels.At(30, 10)).(color.RGBA)
		if right.B == 0 {
			t.Fatalf("visible-x descendant pixel = %#v, want blue", right)
		}
		return
	}
	t.Fatal("missing descendant background command")
}

func TestDocumentDisplayListNestedOverflowClipsIntersect(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<!doctype html>
<html><body style="margin: 0">
<div style="width: 50px; height: 50px; overflow: hidden">
  <div style="width: 20px; height: 20px; overflow: clip">
    <div style="width: 80px; height: 80px; background-color: blue"></div>
  </div>
</div>
</body></html>`))
	if err != nil {
		t.Fatal(err)
	}
	list, err := doc.DisplayList(100, 100)
	if err != nil {
		t.Fatal(err)
	}
	for _, command := range list.Items {
		if command.Kind == PaintBackground && command.Color == "blue" {
			if command.ClipRect.Width != 20 || command.ClipRect.Height != 20 {
				t.Fatalf("nested overflow clip = %+v, want intersection of 20x20 inner and 50x50 outer", command.ClipRect)
			}
			return
		}
	}
	t.Fatal("missing nested descendant background command")
}

func TestDocumentDisplayListRasterizesAsymmetricSolidBorderCornerTransitions(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<!doctype html><html><head><style>
html,body{margin:0}.box{width:20px;height:10px;padding:0;border-width:4px 3px 2px 6px;border-style:solid;border-top-color:red;border-right-color:green;border-bottom-color:blue;border-left-color:purple}
</style></head><body><div class="box"></div></body></html>`))
	if err != nil {
		t.Fatal(err)
	}
	list, err := doc.DisplayList(80, 60)
	if err != nil {
		t.Fatal(err)
	}
	corners := 0
	for _, item := range list.Items {
		if item.Kind == PaintBorderCorner {
			corners++
		}
	}
	if corners != 8 {
		t.Fatalf("solid border corner triangles=%d,want 8", corners)
	}
	img, err := RasterizeDisplayList(list)
	if err != nil {
		t.Fatal(err)
	}
	red := color.RGBAModel.Convert(img.At(4, 1)).(color.RGBA)
	purple := color.RGBAModel.Convert(img.At(1, 4)).(color.RGBA)
	if red.R <= red.B || red.R <= red.G {
		t.Fatalf("top-owned corner pixel=%#v,want red", red)
	}
	if purple != (color.RGBA{R: 0x80, G: 0, B: 0x80, A: 0xff}) {
		t.Fatalf("left-owned corner pixel=%#v,want opaque CSS purple (128,0,128)", purple)
	}
}

func TestDisplayListPreservesNonContiguousLigatureSourceSpan(t *testing.T) {
	const source = "A\uFE0FB C"
	doc, err := parseDocument(strings.NewReader("<html><head><style>\nhtml, body, p { margin: 0; }\np { width: 10px; font-size: 10px; line-height: 12px; }\n</style></head><body><p>A\uFE0FB C</p></body></html>"))
	if err != nil {
		t.Fatal(err)
	}
	shaper := fixtureTextShaper{results: map[string]ShapedText{
		source: {
			Clusters: []ShapedCluster{
				{Text: "A", GlyphID: 3, HasGlyph: true, Advance: 10},
				{Text: "\uFE0F", HasGlyph: false, LigatureSpanContinuation: true},
				{Text: "B", HasGlyph: false, LigatureSpanContinuation: true, BreakAfter: true},
				{Text: " C", GlyphID: 4, HasGlyph: true, Advance: 10},
			},
			Ascent: 8, Descent: 2,
		},
	}}
	list, err := doc.DisplayListWithTextShaper(100, 100, shaper)
	if err != nil {
		t.Fatal(err)
	}
	var commands []PaintCommand
	for _, command := range list.Items {
		if command.Kind == PaintText {
			commands = append(commands, command)
		}
	}
	if len(commands) != 2 {
		t.Fatalf("text paint command count = %d, want 2: %#v", len(commands), commands)
	}
	if commands[0].Text != "A\uFE0FB" || commands[1].Text != " C" {
		t.Fatalf("painted source fragments = [%q %q], want complete ligature span followed by trailing text", commands[0].Text, commands[1].Text)
	}
	if commands[0].Rect.Width != 10 || commands[1].Rect.Width != 10 {
		t.Fatalf("paint command widths = (%v, %v), want (10, 10)", commands[0].Rect.Width, commands[1].Rect.Width)
	}
	if commands[0].Baseline == 0 || commands[1].Baseline <= commands[0].Baseline {
		t.Fatalf("paint baselines = (%v, %v), want ordered line baselines", commands[0].Baseline, commands[1].Baseline)
	}
}

func TestPageScreenshotUsesConfiguredTextRenderer(t *testing.T) {
	browser, err := New(WithViewport(160, 80), WithOutputFormat(FormatPNG), WithTextRenderer(BitmapFont{}, BitmapFont{}))
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil {
		t.Fatalf("NewPage: %v", err)
	}
	page.document, err = parseDocument(strings.NewReader("<html><body><div style='font-size:12px;color:red'>HELLO</div></body></html>"))
	if err != nil {
		t.Fatalf("parse document: %v", err)
	}
	data, err := page.ScreenshotPNG()
	if err != nil {
		t.Fatalf("ScreenshotPNG with configured text renderer: %v", err)
	}
	img, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		t.Fatalf("decode screenshot: %v", err)
	}
	found := false
	for y := img.Bounds().Min.Y; y < img.Bounds().Max.Y && !found; y++ {
		for x := img.Bounds().Min.X; x < img.Bounds().Max.X; x++ {
			r, g, b, a := img.At(x, y).RGBA()
			if a > 0 && r > 50000 && g < 10000 && b < 10000 {
				found = true
				break
			}
		}
	}
	if !found {
		t.Fatal("ScreenshotPNG omitted glyph pixels from configured text renderer")
	}
}

func TestDisplayListWithTextShaperPreservesGlyphPositioningForPaint(t *testing.T) {
	doc, err := parseDocument(strings.NewReader("<html><body><p>AB</p></body></html>"))
	if err != nil {
		t.Fatal(err)
	}
	shaper := fixtureTextShaper{results: map[string]ShapedText{
		"AB": {Clusters: []ShapedCluster{
			{Text: "A", Advance: 8, GlyphID: 17, HasGlyph: true, XOffset: 1.25, YOffset: -2.5, Font: &FontContainer{}},
			{Text: "B", Advance: 9, GlyphID: 23, HasGlyph: true, XOffset: -0.5, YOffset: 3.75},
		}, Ascent: 8, Descent: 2},
	}}
	list, err := doc.DisplayListWithTextShaper(100, 100, shaper)
	if err != nil {
		t.Fatal(err)
	}
	for _, command := range list.Items {
		if command.Kind != PaintText {
			continue
		}
		if len(command.ShapedClusters) != 2 {
			t.Fatalf("paint command lost shaped clusters: %+v", command.ShapedClusters)
		}
		first, second := command.ShapedClusters[0], command.ShapedClusters[1]
		if first.GlyphID != 17 || !first.HasGlyph || first.XOffset != 1.25 || first.YOffset != -2.5 || first.Font == nil {
			t.Fatalf("first paint cluster lost glyph positioning: %+v", first)
		}
		if second.GlyphID != 23 || !second.HasGlyph || second.XOffset != -0.5 || second.YOffset != 3.75 {
			t.Fatalf("second paint cluster lost glyph positioning: %+v", second)
		}
		return
	}
	t.Fatal("display list contains no text paint command")
}

func TestDisplayListPreservesFontVariationMetadata(t *testing.T) {
	doc, err := parseDocument(strings.NewReader("<html><head><style>html,body,p{margin:0}</style></head><body><p>A</p></body></html>"))
	if err != nil {
		t.Fatal(err)
	}
	font := &FontContainer{}
	coordinates := map[string]float64{"wght": 650, "wdth": 90}
	shaper := fixtureTextShaper{results: map[string]ShapedText{
		"A": {
			Clusters: []ShapedCluster{{
				Text: "A", Advance: 8, Font: font,
				VariationCoordinates: coordinates,
			}},
			Ascent: 11, Descent: 3,
		},
	}}
	list, err := doc.DisplayListWithTextShaper(100, 100, shaper)
	if err != nil {
		t.Fatal(err)
	}
	var cluster *ShapedCluster
	for i := range list.Items {
		if list.Items[i].Kind == PaintText && len(list.Items[i].ShapedClusters) > 0 {
			cluster = &list.Items[i].ShapedClusters[0]
			break
		}
	}
	if cluster == nil {
		t.Fatalf("display list has no shaped text cluster: %#v", list.Items)
	}
	if cluster.Font != font || cluster.VariationCoordinates["wght"] != 650 || cluster.VariationCoordinates["wdth"] != 90 {
		t.Fatalf("paint command lost font instance metadata: %+v", *cluster)
	}
	coordinates["wght"] = 400
	if cluster.VariationCoordinates["wght"] != 650 {
		t.Fatalf("paint command aliases mutable shaper coordinates: %#v", cluster.VariationCoordinates)
	}
	cluster.VariationCoordinates["wdth"] = 100
	if coordinates["wdth"] != 90 {
		t.Fatalf("paint command mutation escaped into shaper coordinates: %#v", coordinates)
	}
}

