package goheadless

import (
	"strings"
	"testing"
)

func TestDocumentBlockLayout(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<!doctype html><html><head><style>
		body { margin: 0; } .panel { width: 200px; padding: 10px; margin-bottom: 5px; }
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
