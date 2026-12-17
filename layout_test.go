package goheadless

import (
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
	body := boxes[0].Children[1]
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
	body := boxes[0].Children[1]
	box := body.Children[0]
	if box.Content.Width != 156 { t.Fatalf("border-box content width = %v, want 156", box.Content.Width) }
	if box.PaddingTop != 10 || box.PaddingRight != 20 || box.PaddingBottom != 10 || box.PaddingLeft != 20 {
		t.Fatalf("padding shorthand expansion = %+v", box)
	}
	if box.MarginTop != 1 || box.MarginRight != 2 || box.MarginBottom != 3 || box.MarginLeft != 4 {
		t.Fatalf("margin shorthand expansion = %+v", box)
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
	wrap := boxes[0].Children[1].Children[0]
	negative, limited := wrap.Children[0], wrap.Children[1]
	percentMin, percentMax, borderBox := wrap.Children[2], wrap.Children[3], wrap.Children[4]

	if negative.MarginLeft != -12 || negative.MarginTop != -5 || negative.MarginBottom != -7 {
		t.Fatalf("negative margins were not retained: %+v", negative)
	}
	if negative.Content.X != wrap.Content.X-12 || negative.Content.Y != wrap.Content.Y-5 {
		t.Fatalf("negative margin positioning = %+v, wrap=%+v", negative, wrap)
	}
	if limited.Content.Width != 240 { t.Fatalf("max-width clamp = %v, want 240", limited.Content.Width) }
	if percentMin.Content.Width != 240 { t.Fatalf("percentage min-width = %v, want 240", percentMin.Content.Width) }
	if percentMax.Content.Width != 200 { t.Fatalf("percentage max-width = %v, want 200", percentMax.Content.Width) }
	if borderBox.Content.Width != 236 { t.Fatalf("border-box min/max content width = %v, want 236", borderBox.Content.Width) }
}

func TestLayoutHorizontalAutoMarginsAndAutoWidth(t *testing.T) {
	source := `<html><head><style>
		.container { width: 400px; }
		.auto-width { margin-left: 10px; margin-right: 20px; padding: 5px; border: 2px solid; }
		.centered { width: 200px; margin-left: auto; margin-right: auto; }
		.left-auto { width: 100px; margin-left: auto; margin-right: 15px; }
		.right-auto { width: 100px; margin-left: 10px; margin-right: auto; }
		.over { width: 500px; margin-left: 10px; margin-right: 20px; }
		.constrained { width: 100px; min-width: 250px; margin-left: auto; margin-right: auto; }
	</style></head><body><div class="container">
		<div class="auto-width"></div><div class="centered"></div><div class="left-auto"></div>
		<div class="right-auto"></div><div class="over"></div><div class="constrained"></div>
	</div></body></html>`
	doc, err := parseDocument(strings.NewReader(source))
	if err != nil { t.Fatal(err) }
	boxes, err := doc.Layout(800, 600)
	if err != nil { t.Fatal(err) }
	container := boxes[0].Children[1].Children[0]
	auto, centered, leftAuto := container.Children[0], container.Children[1], container.Children[2]
	rightAuto, over, constrained := container.Children[3], container.Children[4], container.Children[5]

	if auto.Content.Width != 356 { t.Fatalf("auto width = %v, want 356", auto.Content.Width) }
	if centered.MarginLeft != 100 || centered.MarginRight != 100 { t.Fatalf("center margins = %v/%v, want 100/100", centered.MarginLeft, centered.MarginRight) }
	if leftAuto.MarginLeft != 285 || leftAuto.MarginRight != 15 { t.Fatalf("left auto margin = %v/%v, want 285/15", leftAuto.MarginLeft, leftAuto.MarginRight) }
	if rightAuto.MarginLeft != 10 || rightAuto.MarginRight != 290 { t.Fatalf("right auto margin = %v/%v, want 10/290", rightAuto.MarginLeft, rightAuto.MarginRight) }
	if over.MarginRight != -120 { t.Fatalf("over-constrained right margin = %v, want -120", over.MarginRight) }
	if constrained.Content.Width != 250 || constrained.MarginLeft != 75 || constrained.MarginRight != 75 {
		t.Fatalf("min-width with auto margins = %+v", constrained)
	}
}
