package goheadless

import (
	"strings"
	"testing"
)

func TestComputedStyleCascadeAndInheritance(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<!doctype html><html><head><style>
		body { color: navy; font-size: 18px; }
		.card { color: green; padding: 4px; }
		div.card { color: purple; }
		#target { margin: 2px; color: red !important; }
	</style></head><body><div class="card" id="target" style="color: orange; border: 1px solid black"><span>hello</span></div></body></html>`))
	if err != nil { t.Fatal(err) }
	style, err := doc.ComputedStyle("#target")
	if err != nil { t.Fatal(err) }
	for property, want := range map[string]string{"color":"red", "font-size":"18px", "padding":"4px", "margin":"2px", "border":"1px solid black", "display":"block"} {
		if got, ok := style.Get(property); !ok || got != want { t.Errorf("%s = %q (present %v), want %q", property, got, ok, want) }
	}
	child, err := doc.ComputedStyle("span")
	if err != nil { t.Fatal(err) }
	if got, _ := child.Get("color"); got != "red" { t.Fatalf("inherited color = %q, want red", got) }
	if got, _ := child.Get("font-size"); got != "18px" { t.Fatalf("inherited font-size = %q, want 18px", got) }
}

func TestCSSSelectorListAndDescendant(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body><main class="wrap"><p class="note">ok</p></main></body></html>`))
	if err != nil { t.Fatal(err) }
	if got := findCSSMatch(doc.root, "main.wrap p.note"); got == nil || got.Data != "p" { t.Fatal("descendant selector did not match") }
	if got := findCSSMatch(doc.root, "p, .missing"); got == nil || got.Data != "p" { t.Fatal("selector list did not match") }
}

func TestParseCSSDeclarationsHandlesFunctionsAndImportant(t *testing.T) {
	got := ParseInlineStyle("background: url('data:image/svg+xml;a;b'); color: red !important; margin: 1px 2px")
	if got["background"] != "url('data:image/svg+xml;a;b')" { t.Fatalf("background = %q", got["background"]) }
	if got["color"] != "red !important" { t.Fatalf("color = %q", got["color"]) }
	if got["margin"] != "1px 2px" { t.Fatalf("margin = %q", got["margin"]) }
}

func TestComputedStyleMissingSelector(t *testing.T) {
	doc, err := parseDocument(strings.NewReader("<p>hello</p>"))
	if err != nil { t.Fatal(err) }
	if _, err := doc.ComputedStyle(".absent"); err == nil { t.Fatal("expected no-match error") }
}
