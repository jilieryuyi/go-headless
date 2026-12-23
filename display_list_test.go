package goheadless

import (
	"strings"
	"testing"
)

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
	if err != nil { t.Fatal(err) }

	list, err := doc.DisplayList(320, 240)
	if err != nil { t.Fatal(err) }
	if list.Viewport != (Rect{Width: 320, Height: 240}) {
		t.Fatalf("viewport = %+v", list.Viewport)
	}
	if got, want := len(list.Items), 7; got != want {
		t.Fatalf("paint command count = %d, want %d: %#v", got, want, list.Items)
	}

	outer := list.Items[:5]
	if outer[0].Kind != PaintBackground || outer[0].TagName != "div" || outer[0].Color != "red" {
		t.Fatalf("outer background command = %+v", outer[0])
	}
	if outer[0].Rect.Width != 108 || outer[0].Rect.Height != 68 {
		t.Fatalf("outer padding-box background rect = %+v, want 108x68", outer[0].Rect)
	}
	for i, side := range []string{"top", "right", "bottom", "left"} {
		command := outer[i+1]
		if command.Kind != PaintBorder || command.BorderSide != side || command.Color != "black" || command.BorderStyle != "solid" {
			t.Fatalf("outer border command %d = %+v, want %s solid current-color border", i, command, side)
		}
		if command.Rect.Width <= 0 || command.Rect.Height <= 0 {
			t.Fatalf("outer %s border has empty geometry: %+v", side, command.Rect)
		}
	}
	if list.Items[5].Kind != PaintBackground || list.Items[5].Color != "green" {
		t.Fatalf("child background should follow parent paint commands: %+v", list.Items[5])
	}
	if list.Items[6].Kind != PaintBorder || list.Items[6].BorderSide != "bottom" || list.Items[6].Color != "black" {
		t.Fatalf("child border command = %+v", list.Items[6])
	}
	for _, command := range list.Items {
		if command.Color == "yellow" {
			t.Fatalf("display:none subtree leaked into display list: %+v", command)
		}
	}
}

func TestDocumentDisplayListRejectsInvalidViewport(t *testing.T) {
	doc, err := parseDocument(strings.NewReader("<html><body></body></html>"))
	if err != nil { t.Fatal(err) }
	if _, err := doc.DisplayList(0, 480); err == nil {
		t.Fatal("expected invalid viewport error")
	}
}

func TestPageDisplayListUsesConfiguredViewport(t *testing.T) {
	browser, err := New(WithViewport(640, 480))
	if err != nil { t.Fatal(err) }
	defer browser.Close()
	page, err := browser.NewPage()
	if err != nil { t.Fatal(err) }
	page.document, err = parseDocument(strings.NewReader("<html><body><div style='height: 20px; background-color: red'></div></body></html>"))
	if err != nil { t.Fatal(err) }
	list, err := page.DisplayList()
	if err != nil { t.Fatal(err) }
	if list.Viewport != (Rect{Width: 640, Height: 480}) {
		t.Fatalf("page display-list viewport = %+v", list.Viewport)
	}
	if len(list.Items) != 1 || list.Items[0].Color != "red" {
		t.Fatalf("page display-list commands = %#v", list.Items)
	}
}
