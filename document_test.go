package goheadless

import (
	"strings"
	"testing"

	xhtml "golang.org/x/net/html"
)

func TestElementAttributeMutation(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<!doctype html><html><body><div id="target" title="old"></div></body></html>`))
	if err != nil {
		t.Fatal(err)
	}
	element := doc.GetElementByID("target")
	if element == nil {
		t.Fatal("GetElementByID(target) returned nil")
	}

	if !element.HasAttribute("TITLE") {
		t.Fatal("HasAttribute should match names case-insensitively")
	}
	if err := element.SetAttribute("DATA-State", "ready"); err != nil {
		t.Fatal(err)
	}
	if err := element.SetAttribute("title", "a&b"); err != nil {
		t.Fatal(err)
	}
	if err := element.SetAttribute("data-note", "a&b"); err != nil {
		t.Fatal(err)
	}
	if got, ok := element.GetAttribute("data-state"); !ok || got != "ready" {
		t.Fatalf("GetAttribute(data-state) = %q, %v; want ready, true", got, ok)
	}
	if got, ok := element.GetAttribute("TITLE"); !ok || got != "a&b" {
		t.Fatalf("GetAttribute(TITLE) = %q, %v; want a&b, true", got, ok)
	}

	element.RemoveAttribute("TiTlE")
	if element.HasAttribute("title") {
		t.Fatal("RemoveAttribute did not remove title")
	}
	element.RemoveAttribute("missing") // Removing a missing attribute is a no-op.

	html, err := doc.HTML()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(html, `data-state="ready"`) {
		t.Fatalf("serialized HTML is missing data-state: %s", html)
	}
	if !strings.Contains(html, `data-note="a&amp;b"`) {
		t.Fatalf("serialized HTML did not escape the attribute value: %s", html)
	}
	if strings.Contains(html, "title=") {
		t.Fatalf("serialized HTML still contains title: %s", html)
	}
}

func TestElementSetAttributeRejectsInvalidNames(t *testing.T) {
	doc, err := parseDocument(strings.NewReader("<div></div>"))
	if err != nil {
		t.Fatal(err)
	}
	element := doc.QuerySelector("div")
	for _, name := range []string{"", "bad name", "bad/name", "bad=name", "bad<name"} {
		t.Run(name, func(t *testing.T) {
			if err := element.SetAttribute(name, "value"); err == nil {
				t.Fatalf("SetAttribute(%q) succeeded, want error", name)
			}
		})
	}
}

func TestElementMutationHandlesInvalidReceiver(t *testing.T) {
	var element *Element
	if err := element.SetAttribute("id", "x"); err == nil {
		t.Fatal("SetAttribute on nil element succeeded, want error")
	}
	if element.HasAttribute("id") {
		t.Fatal("nil element unexpectedly has an attribute")
	}
	element.RemoveAttribute("id") // Must be safe on a nil receiver.
}

func TestElementSetTextContentReplacesChildren(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<div id="target"><span>old</span><!-- comment --><b>value</b></div>`))
	if err != nil {
		t.Fatal(err)
	}
	element := doc.GetElementByID("target")
	if err := element.SetTextContent(`<strong>new & ready</strong>`); err != nil {
		t.Fatal(err)
	}
	if got := element.TextContent(); got != `<strong>new & ready</strong>` {
		t.Fatalf("TextContent() = %q, want literal markup text", got)
	}
	if got := doc.QuerySelectorAll("span"); len(got) != 0 {
		t.Fatalf("SetTextContent left %d old span elements in the document", len(got))
	}
	if got := doc.QuerySelectorAll("b"); len(got) != 0 {
		t.Fatalf("SetTextContent left %d old b elements in the document", len(got))
	}
	html, err := element.HTML()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(html, "&lt;strong&gt;new &amp; ready&lt;/strong&gt;") {
		t.Fatalf("Element.HTML() did not escape text content: %s", html)
	}
}

func TestElementSetTextContentEmptyRemovesChildren(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<div id="target"><span>old</span>text</div>`))
	if err != nil {
		t.Fatal(err)
	}
	element := doc.GetElementByID("target")
	if err := element.SetTextContent(""); err != nil {
		t.Fatal(err)
	}
	if got := element.TextContent(); got != "" {
		t.Fatalf("TextContent() = %q, want empty", got)
	}
	html, err := element.HTML()
	if err != nil {
		t.Fatal(err)
	}
	if html != "<div id=\"target\"></div>" {
		t.Fatalf("Element.HTML() = %q, want empty div", html)
	}
}

func TestElementTextMutationHandlesInvalidReceiver(t *testing.T) {
	var element *Element
	if err := element.SetTextContent("text"); err == nil {
		t.Fatal("SetTextContent on nil element succeeded, want error")
	}
	if _, err := element.HTML(); err == nil {
		t.Fatal("HTML on nil element succeeded, want error")
	}
}

func TestDocumentQuerySelectorAttributeSelectors(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<main><input disabled><input type="text" data-state="ready"><input type='text' data-state="pending"><div data-state=""></div><div data-state="a]b"></div><div data-state="a=b"></div></main>`))
	if err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		selector string
		want     int
	}{
		{"[disabled]", 1},
		{"[type=text]", 2},
		{`[type="text"]`, 2},
		{"[data-state=ready]", 1},
		{`[data-state="a]b"]`, 1},
		{`[data-state="a=b"]`, 1},
		{`[data-state=""]`, 1},
		{"[missing]", 0},
		{"[type]", 2},
	}
	for _, tt := range tests {
		t.Run(tt.selector, func(t *testing.T) {
			if got := len(doc.QuerySelectorAll(tt.selector)); got != tt.want {
				t.Fatalf("QuerySelectorAll(%q) returned %d matches, want %d", tt.selector, got, tt.want)
			}
		})
	}
	if got := doc.QuerySelector(`[data-state="ready"]`); got == nil || got.TagName() != "input" {
		t.Fatal("QuerySelector did not return the first matching element")
	}
}


func TestDocumentQuerySelectorCompoundSelectors(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<main>
		<input id="first" class="field active" type="text" disabled>
		<input id="second" class="field" type="email">
		<div id="target" class="card active" data-state="ready"></div>
		<div id="other" class="card" data-state="pending"></div>
	</main>`))
	if err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		selector string
		want     int
	}{
		{"input[disabled]", 1},
		{"input[type=text]", 1},
		{".field.active", 1},
		{"#target.active", 1},
		{".card[data-state=ready]", 1},
		{"div#target.card[data-state=ready]", 1},
		{"input#missing[type=text]", 0},
	}
	for _, tt := range tests {
		t.Run(tt.selector, func(t *testing.T) {
			if got := len(doc.QuerySelectorAll(tt.selector)); got != tt.want {
				t.Fatalf("QuerySelectorAll(%q) returned %d matches, want %d", tt.selector, got, tt.want)
			}
		})
	}
}

func TestDocumentQuerySelectorRejectsUnsupportedCompoundSyntax(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<div id="parent"><span class="child"></span></div>`))
	if err != nil {
		t.Fatal(err)
	}
	for _, selector := range []string{"div > span", "div, span", "div..bad", "div[attr=]"} {
		t.Run(selector, func(t *testing.T) {
			if got := doc.QuerySelectorAll(selector); len(got) != 0 {
				t.Fatalf("QuerySelectorAll(%q) returned %d matches for unsupported selector", selector, len(got))
			}
		})
	}
}

func TestDocumentQuerySelectorRejectsInvalidAttributeSelectors(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<div id="x" data-state="ready"></div>`))
	if err != nil {
		t.Fatal(err)
	}
	for _, selector := range []string{"[]", "[bad name]", "[=value]", "[attr=two words]", "[attr='unterminated]", "[attr=value]tail", "[attr=value][id]", `[attr="unterminated]`, "[attr=a=b]"} {
		t.Run(selector, func(t *testing.T) {
			if got := doc.QuerySelectorAll(selector); len(got) != 0 {
				t.Fatalf("QuerySelectorAll(%q) returned %d matches for invalid selector", selector, len(got))
			}
		})
	}
}


func FuzzSelectorPredicateNoPanic(f *testing.F) {
	for _, seed := range []string{
		"div", "#target", ".active", "[disabled]", "[type=text]",
		"input[type=text]", ".card.active", "div#target.card[data-state=ready]",
		"[data-state=\"a]b\"]", "[data-state=\"a=b\"]",
		"", ".", "#", "[]", "[attr=]", "[attr=a=b]",
		"div span", "div > span", "div, span", "div..bad",
		"input[type=\"unterminated]", "[attr=value]tail",
	} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, selector string) {
		doc, err := parseDocument(strings.NewReader("<main><div id=\"target\" class=\"card active\" data-state=\"ready\"><input type=\"text\" disabled></div></main>"))
		if err != nil {
			t.Fatal(err)
		}
		// Querying arbitrary selector text must be safe and deterministic.
		first := doc.QuerySelectorAll(selector)
		second := doc.QuerySelectorAll(selector)
		if len(first) != len(second) {
			t.Fatalf("QuerySelectorAll(%q) returned inconsistent match counts: %d and %d", selector, len(first), len(second))
		}
	})
}


func TestDocumentQuerySelectorDescendantSelectors(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<main>
		<div class="outer"><section class="middle"><input id="target" type="text"></section></div>
		<div class="outer"><input id="other" type="email"></div>
		<input id="root" type="text">
	</main>`))
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		selector string
		want     int
	}{
		{"div input", 2},
		{".outer .middle input", 1},
		{"main input[type=text]", 2},
		{"main div input[type=text]", 1},
		{"section input", 1},
		{"input", 3},
		{`div[data-note="two words"] input`, 0},
	}
	for _, tc := range cases {
		t.Run(tc.selector, func(t *testing.T) {
			if got := len(doc.QuerySelectorAll(tc.selector)); got != tc.want {
				t.Fatalf("QuerySelectorAll(%q) returned %d matches, want %d", tc.selector, got, tc.want)
			}
		})
	}
	if got := doc.QuerySelector("main div input"); got == nil || func() bool { value, _ := got.GetAttribute("id"); return value != "target" }() {
		t.Fatal("QuerySelector did not return the first descendant match")
	}
}

func TestDocumentQuerySelectorDescendantQuotedWhitespace(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<div data-note="two words"><span></span></div>`))
	if err != nil {
		t.Fatal(err)
	}
	if got := doc.QuerySelectorAll(`[data-note="two words"] span`); len(got) != 1 {
		t.Fatalf("quoted whitespace split attribute selector: got %d matches, want 1", len(got))
	}
}

func TestDocumentQuerySelectorRejectsUnsupportedCombinatorsAndLists(t *testing.T) {
	doc, err := parseDocument(strings.NewReader("<div><span></span></div>"))
	if err != nil {
		t.Fatal(err)
	}
	for _, selector := range []string{"div > span", "div+span", "div~span", "div,span", "div,,span", "div [broken"} {
		t.Run(selector, func(t *testing.T) {
			if got := doc.QuerySelectorAll(selector); len(got) != 0 {
				t.Fatalf("QuerySelectorAll(%q) returned %d matches, want none", selector, len(got))
			}
		})
	}
}


func TestElementInnerHTMLSerializesOnlyChildren(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body><div id="target"><span>one &amp; two</span>tail</div></body></html>`))
	if err != nil {
		t.Fatal(err)
	}
	element := doc.GetElementByID("target")
	if element == nil {
		t.Fatal("target element was not found")
	}

	got, err := element.InnerHTML()
	if err != nil {
		t.Fatal(err)
	}
	if want := `<span>one &amp; two</span>tail`; got != want {
		t.Fatalf("InnerHTML() = %q, want %q", got, want)
	}
	outer, err := element.HTML()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(outer, `<div id="target">`) || !strings.HasSuffix(outer, `</div>`) {
		t.Fatalf("HTML() should remain outer-element serialization, got %q", outer)
	}
}

func TestElementSetInnerHTMLReplacesChildren(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body><div id="target"><i>old</i></div><p id="sibling">keep</p></body></html>`))
	if err != nil {
		t.Fatal(err)
	}
	element := doc.GetElementByID("target")
	if element == nil {
		t.Fatal("target element was not found")
	}

	if err := element.SetInnerHTML(`<strong>new &amp; safe</strong>plain text`); err != nil {
		t.Fatal(err)
	}
	if got, want := element.TextContent(), "new & safeplain text"; got != want {
		t.Fatalf("TextContent() after SetInnerHTML = %q, want %q", got, want)
	}
	if element.node.FirstChild == nil || element.node.FirstChild.Type != xhtml.ElementNode || element.node.FirstChild.Data != "strong" {
		t.Fatal("SetInnerHTML did not install the parsed strong element as a child")
	}
	if got := doc.QuerySelector("#target strong"); got == nil {
		t.Fatal("SetInnerHTML child was not discoverable through the descendant selector")
	}
	if got := doc.GetElementByID("sibling"); got == nil || got.TextContent() != "keep" {
		t.Fatal("SetInnerHTML changed a sibling outside the target element")
	}
	if got, _ := element.InnerHTML(); got != `<strong>new &amp; safe</strong>plain text` {
		t.Fatalf("InnerHTML() after replacement = %q", got)
	}

	if err := element.SetInnerHTML(""); err != nil {
		t.Fatal(err)
	}
	if got, _ := element.InnerHTML(); got != "" {
		t.Fatalf("InnerHTML() after empty replacement = %q, want empty", got)
	}
}

func TestElementSetInnerHTMLUsesHTMLFragmentContext(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body><table id="target"></table></body></html>`))
	if err != nil {
		t.Fatal(err)
	}
	element := doc.GetElementByID("target")
	if element == nil {
		t.Fatal("table element was not found")
	}

	if err := element.SetInnerHTML(`<tr><td>cell</td></tr>`); err != nil {
		t.Fatal(err)
	}
	if got, _ := element.InnerHTML(); got != `<tbody><tr><td>cell</td></tr></tbody>` {
		t.Fatalf("table InnerHTML() = %q, want context-normalized tbody fragment", got)
	}
}

func TestElementInnerHTMLHandlesInvalidReceiver(t *testing.T) {
	var element *Element
	if _, err := element.InnerHTML(); err == nil {
		t.Fatal("InnerHTML on nil element succeeded, want error")
	}
	if err := element.SetInnerHTML("<b>ignored</b>"); err == nil {
		t.Fatal("SetInnerHTML on nil element succeeded, want error")
	}

	nonElement := &Element{node: &xhtml.Node{Type: xhtml.TextNode, Data: "text"}}
	if _, err := nonElement.InnerHTML(); err == nil {
		t.Fatal("InnerHTML on non-element node succeeded, want error")
	}
	if err := nonElement.SetInnerHTML("<b>ignored</b>"); err == nil {
		t.Fatal("SetInnerHTML on non-element node succeeded, want error")
	}
}
