package goheadless

import (
	"image"
	"net/url"
	"reflect"
	"strings"
	"sync"
	"testing"

	headlessjs "github.com/jilieryuyi/go-headless/js"

	xhtml "github.com/jilieryuyi/go-headless/internal/html5"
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


func TestElementClassListReadsLiveOrderedUniqueTokens(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body><div id="target" class="alpha&#9;beta alpha&#10;gamma"></div></body></html>`))
	if err != nil {
		t.Fatal(err)
	}
	element := doc.GetElementByID("target")
	if element == nil {
		t.Fatal("target element was not found")
	}

	list := element.ClassList()
	if list == nil {
		t.Fatal("ClassList() returned nil for an element")
	}
	if got, want := list.Length(), 3; got != want {
		t.Fatalf("Length() = %d, want %d", got, want)
	}
	for index, want := range []string{"alpha", "beta", "gamma"} {
		if got, ok := list.Item(index); !ok || got != want {
			t.Fatalf("Item(%d) = %q, %v; want %q, true", index, got, ok, want)
		}
	}
	if _, ok := list.Item(-1); ok {
		t.Fatal("Item(-1) unexpectedly succeeded")
	}
	if _, ok := list.Item(3); ok {
		t.Fatal("Item(3) unexpectedly succeeded")
	}
	if got := list.Value(); got != "alpha\tbeta alpha\ngamma" {
		t.Fatalf("Value() = %q, want original class attribute", got)
	}

	if err := element.SetAttribute("class", "later token"); err != nil {
		t.Fatal(err)
	}
	if got, want := list.Length(), 2; got != want {
		t.Fatalf("live list Length() = %d after attribute update, want %d", got, want)
	}
	if got, ok := list.Item(0); !ok || got != "later" {
		t.Fatalf("live list Item(0) = %q, %v; want later, true", got, ok)
	}
}

func TestElementClassListMutations(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body><div id="target" class="alpha beta"></div></body></html>`))
	if err != nil {
		t.Fatal(err)
	}
	element := doc.GetElementByID("target")
	list := element.ClassList()

	if err := list.Add("gamma", "alpha", "delta"); err != nil {
		t.Fatal(err)
	}
	if got, want := list.Value(), "alpha beta gamma delta"; got != want {
		t.Fatalf("Value() after Add = %q, want %q", got, want)
	}
	if err := list.Remove("beta", "missing"); err != nil {
		t.Fatal(err)
	}
	if got, want := list.Value(), "alpha gamma delta"; got != want {
		t.Fatalf("Value() after Remove = %q, want %q", got, want)
	}
	if added, err := list.Toggle("epsilon"); err != nil || !added {
		t.Fatalf("Toggle(epsilon) = %v, %v; want true, nil", added, err)
	}
	if added, err := list.Toggle("alpha"); err != nil || added {
		t.Fatalf("Toggle(alpha) = %v, %v; want false, nil", added, err)
	}
	if added, err := list.Toggle("alpha", true); err != nil || !added {
		t.Fatalf("Toggle(alpha, true) = %v, %v; want true, nil", added, err)
	}
	if added, err := list.Toggle("alpha", false); err != nil || added {
		t.Fatalf("Toggle(alpha, false) = %v, %v; want false, nil", added, err)
	}
	if replaced, err := list.Replace("gamma", "zeta"); err != nil || !replaced {
		t.Fatalf("Replace(gamma, zeta) = %v, %v; want true, nil", replaced, err)
	}
	if replaced, err := list.Replace("missing", "eta"); err != nil || replaced {
		t.Fatalf("Replace(missing, eta) = %v, %v; want false, nil", replaced, err)
	}
	if got, want := list.Value(), "zeta delta epsilon"; got != want {
		t.Fatalf("final class list = %q, want %q", got, want)
	}
	if !element.HasAttribute("class") {
		t.Fatal("classList mutations did not update the class attribute")
	}
}

func TestElementClassListValidationIsAtomic(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body><div id="target" class="alpha beta"></div></body></html>`))
	if err != nil {
		t.Fatal(err)
	}
	list := doc.GetElementByID("target").ClassList()
	original := list.Value()

	if err := list.Add("gamma", "bad token"); err == nil {
		t.Fatal("Add accepted a token containing ASCII whitespace")
	}
	if got := list.Value(); got != original {
		t.Fatalf("Add partially mutated class attribute: got %q, want %q", got, original)
	}
	if err := list.Remove("alpha", ""); err == nil {
		t.Fatal("Remove accepted an empty token")
	}
	if got := list.Value(); got != original {
		t.Fatalf("Remove partially mutated class attribute: got %q, want %q", got, original)
	}
	if _, err := list.Contains("two\ttokens"); err == nil {
		t.Fatal("Contains accepted a token containing ASCII whitespace")
	}
	if _, err := list.Toggle(""); err == nil {
		t.Fatal("Toggle accepted an empty token")
	}
	if _, err := list.Toggle("alpha", true, false); err == nil {
		t.Fatal("Toggle accepted more than one force argument")
	}
	if _, err := list.Replace("alpha", "bad\ntoken"); err == nil {
		t.Fatal("Replace accepted a replacement token containing ASCII whitespace")
	}
	if got := list.Value(); got != original {
		t.Fatalf("invalid operation mutated class attribute: got %q, want %q", got, original)
	}
}

func TestElementClassListValueAndASCIIWhitespace(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body><div id="target"></div></body></html>`))
	if err != nil {
		t.Fatal(err)
	}
	list := doc.GetElementByID("target").ClassList()
	if err := list.SetValue("one\ftwo\rthree four"); err != nil {
		t.Fatal(err)
	}
	if got, want := list.Length(), 4; got != want {
		t.Fatalf("Length() = %d, want %d", got, want)
	}
	if err := list.Add("with\u00a0nbsp"); err != nil {
		t.Fatalf("Add should not treat non-ASCII whitespace as a separator: %v", err)
	}
	if got, want := list.Length(), 5; got != want {
		t.Fatalf("Length() after non-ASCII whitespace token = %d, want %d", got, want)
	}
	if got := list.Value(); !strings.Contains(got, "with\u00a0nbsp") {
		t.Fatalf("Value() = %q, missing non-ASCII whitespace token", got)
	}
}

func TestElementClassListInvalidReceiver(t *testing.T) {
	var element *Element
	if list := element.ClassList(); list != nil {
		t.Fatal("ClassList() on nil element returned a list")
	}
	nonElement := &Element{node: &xhtml.Node{Type: xhtml.TextNode, Data: "text"}}
	if list := nonElement.ClassList(); list != nil {
		t.Fatal("ClassList() on non-element node returned a list")
	}
}


func TestElementDatasetMapsNamesAndReflectsLiveAttributes(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body><div id="target" data-user-id="42" data-ready="yes" title="ignored" data-foo--bar="dash"></div></body></html>`))
	if err != nil {
		t.Fatal(err)
	}
	element := doc.GetElementByID("target")
	if element == nil {
		t.Fatal("target element was not found")
	}
	dataset := element.Dataset()
	if dataset == nil {
		t.Fatal("Dataset() returned nil for an element")
	}

	if got, ok, err := dataset.Get("userId"); err != nil || !ok || got != "42" {
		t.Fatalf("Get(userId) = %q, %v, %v; want 42, true, nil", got, ok, err)
	}
	if got, ok, err := dataset.Get("foo-Bar"); err != nil || !ok || got != "dash" {
		t.Fatalf("Get(foo-Bar) = %q, %v, %v; want dash, true, nil", got, ok, err)
	}
	if got, want := dataset.Keys(), []string{"userId", "ready", "foo-Bar"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("Keys() = %#v, want %#v", got, want)
	}

	if err := dataset.Set("pageCount", "3"); err != nil {
		t.Fatal(err)
	}
	if got, ok := element.GetAttribute("data-page-count"); !ok || got != "3" {
		t.Fatalf("data-page-count = %q, %v; want 3, true", got, ok)
	}
	if err := dataset.Set("foo-Bar", "updated"); err != nil {
		t.Fatal(err)
	}
	if got, ok := element.GetAttribute("data-foo--bar"); !ok || got != "updated" {
		t.Fatalf("data-foo--bar = %q, %v; want updated, true", got, ok)
	}

	if err := element.SetAttribute("data-live-key", "live"); err != nil {
		t.Fatal(err)
	}
	if got, ok, err := dataset.Get("liveKey"); err != nil || !ok || got != "live" {
		t.Fatalf("live Get(liveKey) = %q, %v, %v; want live, true, nil", got, ok, err)
	}
	if got, want := dataset.Keys(), []string{"userId", "ready", "foo-Bar", "pageCount", "liveKey"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("live Keys() = %#v, want %#v", got, want)
	}
}

func TestElementDatasetHasAndDelete(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body><div id="target" data-mode="fast"></div></body></html>`))
	if err != nil {
		t.Fatal(err)
	}
	dataset := doc.GetElementByID("target").Dataset()

	if has, err := dataset.Has("mode"); err != nil || !has {
		t.Fatalf("Has(mode) = %v, %v; want true, nil", has, err)
	}
	if err := dataset.Delete("mode"); err != nil {
		t.Fatal(err)
	}
	if has, err := dataset.Has("mode"); err != nil || has {
		t.Fatalf("Has(mode) after Delete = %v, %v; want false, nil", has, err)
	}
	if err := dataset.Delete("missing"); err != nil {
		t.Fatalf("Delete(missing) = %v, want nil", err)
	}
}

func TestElementDatasetRejectsInvalidPropertyNames(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body><div id="target" data-safe="value"></div></body></html>`))
	if err != nil {
		t.Fatal(err)
	}
	dataset := doc.GetElementByID("target").Dataset()

	for _, name := range []string{"", "foo-bar", "two words"} {
		if _, _, err := dataset.Get(name); err == nil {
			t.Errorf("Get(%q) succeeded, want invalid property name error", name)
		}
		if err := dataset.Set(name, "value"); err == nil {
			t.Errorf("Set(%q) succeeded, want invalid property name error", name)
		}
		if err := dataset.Delete(name); err == nil {
			t.Errorf("Delete(%q) succeeded, want invalid property name error", name)
		}
	}
	if got, ok := doc.GetElementByID("target").GetAttribute("data-safe"); !ok || got != "value" {
		t.Fatalf("invalid dataset operations changed existing data: %q, %v", got, ok)
	}
}

func TestElementDatasetInvalidReceiver(t *testing.T) {
	var element *Element
	if dataset := element.Dataset(); dataset != nil {
		t.Fatal("Dataset() on nil element returned a dataset")
	}
	nonElement := &Element{node: &xhtml.Node{Type: xhtml.TextNode, Data: "text"}}
	if dataset := nonElement.Dataset(); dataset != nil {
		t.Fatal("Dataset() on non-element node returned a dataset")
	}
}


func TestElementMatchesUsesDocumentSelectorSubset(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body><main id="outer"><section class="container"><div id="target" class="item"><span class="leaf"></span></div></section></main></body></html>`))
	if err != nil {
		t.Fatal(err)
	}
	element := doc.GetElementByID("target")
	if element == nil {
		t.Fatal("target element was not found")
	}

	for _, selector := range []string{"div", ".item", "div.item", "main .item", "#outer .container .item"} {
		if !element.Matches(selector) {
			t.Errorf("Matches(%q) = false, want true", selector)
		}
	}
	for _, selector := range []string{"span", ".missing", "section .item .leaf", "div > section", ""} {
		if element.Matches(selector) {
			t.Errorf("Matches(%q) = true, want false", selector)
		}
	}
}

func TestElementClosestReturnsNearestMatchingElement(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body><main id="outer"><section class="container"><div id="target" class="item"><span id="leaf" class="leaf"></span></div></section></main></body></html>`))
	if err != nil {
		t.Fatal(err)
	}
	leaf := doc.GetElementByID("leaf")
	if leaf == nil {
		t.Fatal("leaf element was not found")
	}

	if got := leaf.Closest(".leaf"); got == nil || got.TagName() != "span" {
		t.Fatal("Closest(.leaf) did not return the element itself")
	}
	if got := leaf.Closest(".item"); got == nil || got.TagName() != "div" {
		t.Fatal("Closest(.item) did not return the nearest matching ancestor")
	}
	if got := leaf.Closest(".container"); got == nil || got.TagName() != "section" {
		t.Fatal("Closest(.container) did not return the matching section ancestor")
	}
	if got := leaf.Closest("main"); got == nil || got.TagName() != "main" {
		t.Fatal("Closest(main) did not return the matching main ancestor")
	}
	if got := leaf.Closest(".missing"); got != nil {
		t.Fatalf("Closest(.missing) = %#v, want nil", got)
	}
	if got := leaf.Closest("div > span"); got != nil {
		t.Fatalf("Closest(unsupported selector) = %#v, want nil", got)
	}
}

func TestElementMatchesAndClosestHandleInvalidReceivers(t *testing.T) {
	var element *Element
	if element.Matches("div") {
		t.Fatal("Matches on nil element returned true")
	}
	if got := element.Closest("div"); got != nil {
		t.Fatal("Closest on nil element returned a match")
	}
	nonElement := &Element{node: &xhtml.Node{Type: xhtml.TextNode, Data: "text"}}
	if nonElement.Matches("div") {
		t.Fatal("Matches on non-element node returned true")
	}
	if got := nonElement.Closest("div"); got != nil {
		t.Fatal("Closest on non-element node returned a match")
	}
}


func TestElementTreeNavigation(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body><main id="parent">before<span id="first"></span>middle<div id="last"></div>after</main></body></html>`))
	if err != nil {
		t.Fatal(err)
	}
	parent := doc.GetElementByID("parent")
	first := doc.GetElementByID("first")
	last := doc.GetElementByID("last")

	if got := first.ParentElement(); got == nil || got.node != parent.node {
		t.Fatal("ParentElement() did not return the direct parent")
	}
	assertElementChildren(t, parent, first, last)
	if got := parent.FirstElementChild(); got == nil || got.node != first.node {
		t.Fatal("FirstElementChild() did not skip leading text")
	}
	if got := parent.LastElementChild(); got == nil || got.node != last.node {
		t.Fatal("LastElementChild() did not skip trailing text")
	}
	if got := first.NextElementSibling(); got == nil || got.node != last.node {
		t.Fatal("NextElementSibling() did not skip intervening text")
	}
	if got := last.PreviousElementSibling(); got == nil || got.node != first.node {
		t.Fatal("PreviousElementSibling() did not skip intervening text")
	}
	if first.PreviousElementSibling() != nil || last.NextElementSibling() != nil {
		t.Fatal("boundary sibling navigation should return nil")
	}
}

func TestElementTreeAppendPrependAndReparent(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body><main id="left"><i id="a"></i><i id="b"></i></main><section id="right"><b id="c"></b></section></body></html>`))
	if err != nil {
		t.Fatal(err)
	}
	left := doc.GetElementByID("left")
	right := doc.GetElementByID("right")
	a := doc.GetElementByID("a")
	b := doc.GetElementByID("b")
	c := doc.GetElementByID("c")

	if err := right.AppendChild(a); err != nil {
		t.Fatal(err)
	}
	if got := a.ParentElement(); got == nil || got.node != right.node {
		t.Fatal("AppendChild did not reparent child")
	}
	assertElementChildren(t, left, b)
	if err := right.PrependChild(c); err != nil {
		t.Fatal(err)
	}
	assertElementChildren(t, right, c, a)
	if err := right.AppendChild(c); err != nil {
		t.Fatal(err)
	}
	assertElementChildren(t, right, a, c)
}

func TestElementTreeReplaceAndRemove(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body><main id="parent"><i id="old"></i><b id="new"></b><u id="tail"></u></main><aside id="other"></aside></body></html>`))
	if err != nil {
		t.Fatal(err)
	}
	parent := doc.GetElementByID("parent")
	other := doc.GetElementByID("other")
	old := doc.GetElementByID("old")
	newChild := doc.GetElementByID("new")
	tail := doc.GetElementByID("tail")

	if err := parent.ReplaceChild(newChild, old); err != nil {
		t.Fatal(err)
	}
	if old.ParentElement() != nil {
		t.Fatal("replaced old child is still attached")
	}
	assertElementChildren(t, parent, newChild, tail)

	if err := newChild.Remove(); err != nil {
		t.Fatal(err)
	}
	if newChild.ParentElement() != nil {
		t.Fatal("Remove did not detach element")
	}
	if err := newChild.Remove(); err != nil {
		t.Fatalf("Remove on detached element = %v, want nil", err)
	}
	if err := other.ReplaceChild(tail, newChild); err == nil {
		t.Fatal("ReplaceChild accepted an old child that is not a direct child")
	}
}

func TestElementTreeMutationRejectsCyclesAndInvalidReceivers(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body><main id="parent"><section id="child"><i id="leaf"></i></section></main></body></html>`))
	if err != nil {
		t.Fatal(err)
	}
	parent := doc.GetElementByID("parent")
	child := doc.GetElementByID("child")
	leaf := doc.GetElementByID("leaf")

	if err := child.AppendChild(parent); err == nil {
		t.Fatal("AppendChild accepted an ancestor and would create a cycle")
	}
	if err := parent.PrependChild(parent); err == nil {
		t.Fatal("PrependChild accepted the element itself")
	}
	if err := parent.ReplaceChild(leaf, child); err != nil {
		t.Fatalf("ReplaceChild with descendant as new child should be safe: %v", err)
	}
	if err := leaf.AppendChild(parent); err == nil {
		t.Fatal("AppendChild accepted an ancestor after replacement")
	}

	var nilElement *Element
	if nilElement.ParentElement() != nil || nilElement.Children() != nil ||
		nilElement.FirstElementChild() != nil || nilElement.LastElementChild() != nil ||
		nilElement.NextElementSibling() != nil || nilElement.PreviousElementSibling() != nil {
		t.Fatal("navigation on nil receiver returned a non-nil result")
	}
	if err := nilElement.AppendChild(child); err == nil {
		t.Fatal("AppendChild on nil receiver succeeded")
	}
	if err := parent.AppendChild(nilElement); err == nil {
		t.Fatal("AppendChild accepted nil child")
	}
}


func assertElementChildren(t *testing.T, parent *Element, want ...*Element) {
	t.Helper()
	got := parent.Children()
	if len(got) != len(want) {
		t.Fatalf("Children() length = %d, want %d", len(got), len(want))
	}
	for i := range want {
		if got[i].node != want[i].node {
			t.Errorf("Children()[%d] is not the expected node", i)
		}
	}
}


func TestDocumentGetElementsByTagName(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body><main><i id="first"></i><section><i id="nested"></i></section><b></b></main></body></html>`))
	if err != nil {
		t.Fatal(err)
	}
	got := doc.GetElementsByTagName("I")
	if len(got) != 2 || got[0].node != doc.GetElementByID("first").node || got[1].node != doc.GetElementByID("nested").node {
		t.Fatalf("GetElementsByTagName(I) returned unexpected document-order results: %#v", got)
	}
	if all := doc.GetElementsByTagName("*"); len(all) == 0 {
		t.Fatal("GetElementsByTagName(*) returned no elements")
	}
	if empty := doc.GetElementsByTagName(""); len(empty) != 0 {
		t.Fatalf("GetElementsByTagName(empty) = %#v, want empty", empty)
	}
}

func TestElementGetElementsByTagNameIsDescendantScoped(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body><main id="outer"><i id="self"></i><section><i id="nested"></i></section></main><aside><i id="outside"></i></aside></body></html>`))
	if err != nil {
		t.Fatal(err)
	}
	outer := doc.GetElementByID("outer")
	got := outer.GetElementsByTagName("i")
	if len(got) != 2 || got[0].node != doc.GetElementByID("self").node || got[1].node != doc.GetElementByID("nested").node {
		t.Fatalf("Element.GetElementsByTagName returned self/outside nodes or wrong order: %#v", got)
	}
	if all := outer.GetElementsByTagName("*"); len(all) != 3 {
		t.Fatalf("Element.GetElementsByTagName(*) returned %d nodes, want 3", len(all))
	}
}

func TestGetElementsByClassNameRequiresAllTokens(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body><main id="outer"><i id="first" class="alpha beta"></i><i id="second" class="alpha"></i><section><i id="third" class="alpha beta gamma"></i></section></main><i id="outside" class="alpha beta"></i></body></html>`))
	if err != nil {
		t.Fatal(err)
	}
	first := doc.GetElementByID("first")
	third := doc.GetElementByID("third")
	got := doc.GetElementsByClassName("alpha beta")
	if len(got) != 3 || got[0].node != first.node || got[1].node != third.node || got[2].node != doc.GetElementByID("outside").node {
		t.Fatalf("Document.GetElementsByClassName returned unexpected results: %#v", got)
	}
	got = doc.GetElementByID("outer").GetElementsByClassName("beta alpha")
	if len(got) != 2 || got[0].node != first.node || got[1].node != third.node {
		t.Fatalf("Element.GetElementsByClassName returned unexpected descendant results: %#v", got)
	}
	if empty := doc.GetElementsByClassName("  \t\n"); len(empty) != 0 {
		t.Fatalf("empty class query returned %#v, want no matches", empty)
	}
}

func TestGetElementsByClassNameUsesHTMLASCIIWhitespace(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body><i id="ascii" class="alpha beta"></i><i id="nbsp" class="alpha beta"></i></body></html>`))
	if err != nil {
		t.Fatal(err)
	}
	got := doc.GetElementsByClassName("alpha beta")
	if len(got) != 1 || got[0].node != doc.GetElementByID("ascii").node {
		t.Fatalf("class query did not use HTML ASCII whitespace semantics: %#v", got)
	}
}

func TestGetElementsCollectionInvalidReceivers(t *testing.T) {
	var doc *Document
	var element *Element
	if doc.GetElementsByTagName("div") != nil || doc.GetElementsByClassName("x") != nil {
		t.Fatal("collection lookup on nil document returned a non-nil result")
	}
	if element.GetElementsByTagName("div") != nil || element.GetElementsByClassName("x") != nil {
		t.Fatal("collection lookup on nil element returned a non-nil result")
	}
}


func TestElementAttributeNamesAndCount(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body><div id="target" title="hello" data-mode="fast"></div></body></html>`))
	if err != nil {
		t.Fatal(err)
	}
	element := doc.GetElementByID("target")
	if got, want := element.AttributeNames(), []string{"id", "title", "data-mode"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("AttributeNames() = %#v, want %#v", got, want)
	}
	if got := element.AttributeCount(); got != 3 {
		t.Fatalf("AttributeCount() = %d, want 3", got)
	}
	if err := element.SetAttribute("aria-label", "target"); err != nil {
		t.Fatal(err)
	}
	if got, want := element.AttributeNames(), []string{"id", "title", "data-mode", "aria-label"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("AttributeNames() after SetAttribute = %#v, want %#v", got, want)
	}
	if got := element.AttributeCount(); got != 4 {
		t.Fatalf("AttributeCount() after SetAttribute = %d, want 4", got)
	}
}

func TestElementToggleAttribute(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body><div id="target" hidden=""></div></body></html>`))
	if err != nil {
		t.Fatal(err)
	}
	element := doc.GetElementByID("target")

	if present, err := element.ToggleAttribute("hidden"); err != nil || present {
		t.Fatalf("ToggleAttribute(hidden) = %v, %v; want false, nil", present, err)
	}
	if element.HasAttribute("hidden") {
		t.Fatal("ToggleAttribute did not remove existing attribute")
	}
	if present, err := element.ToggleAttribute("disabled"); err != nil || !present {
		t.Fatalf("ToggleAttribute(disabled) = %v, %v; want true, nil", present, err)
	}
	if value, ok := element.GetAttribute("disabled"); !ok || value != "" {
		t.Fatalf("new boolean attribute = %q, %v; want empty value, true", value, ok)
	}
	if present, err := element.ToggleAttribute("disabled", true); err != nil || !present {
		t.Fatalf("ToggleAttribute(disabled, true) = %v, %v; want true, nil", present, err)
	}
	if present, err := element.ToggleAttribute("disabled", false); err != nil || present {
		t.Fatalf("ToggleAttribute(disabled, false) = %v, %v; want false, nil", present, err)
	}
	if present, err := element.ToggleAttribute("hidden", true); err != nil || !present {
		t.Fatalf("ToggleAttribute(hidden, true) = %v, %v; want true, nil", present, err)
	}
	if _, err := element.ToggleAttribute("bad name"); err == nil {
		t.Fatal("ToggleAttribute accepted an invalid attribute name")
	}
	if _, err := element.ToggleAttribute("disabled", true, false); err == nil {
		t.Fatal("ToggleAttribute accepted multiple force arguments")
	}
	if element.HasAttribute("bad name") {
		t.Fatal("invalid toggle unexpectedly mutated attributes")
	}
}

func TestElementAttributeIntrospectionInvalidReceiver(t *testing.T) {
	var element *Element
	if element.AttributeNames() != nil || element.AttributeCount() != 0 {
		t.Fatal("attribute introspection on nil receiver returned data")
	}
	if _, err := element.ToggleAttribute("hidden"); err == nil {
		t.Fatal("ToggleAttribute on nil receiver succeeded")
	}
}


func TestElementQuerySelectorScopesDescendantsInDocumentOrder(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body><main id="outer"><section id="scope"><i id="first" class="match"></i><div><i id="second" class="match"></i></div></section><i id="outside" class="match"></i></main></body></html>`))
	if err != nil {
		t.Fatal(err)
	}
	scope := doc.GetElementByID("scope")

	if got := scope.QuerySelector(".match"); got == nil || got.node != doc.GetElementByID("first").node {
		t.Fatal("QuerySelector did not return the first matching descendant")
	}
	got := scope.QuerySelectorAll(".match")
	if len(got) != 2 || got[0].node != doc.GetElementByID("first").node || got[1].node != doc.GetElementByID("second").node {
		t.Fatalf("QuerySelectorAll returned unexpected scoped results: %#v", got)
	}
	if scope.QuerySelector("#scope") != nil {
		t.Fatal("QuerySelector included the receiver itself")
	}
	if scope.QuerySelector(".outside") != nil {
		t.Fatal("QuerySelector escaped the receiver's subtree")
	}
}

func TestElementQuerySelectorUsesDocumentSelectorGrammar(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body><main><section id="scope"><i class="match"></i></section></main></body></html>`))
	if err != nil {
		t.Fatal(err)
	}
	scope := doc.GetElementByID("scope")

	if got := scope.QuerySelectorAll("main .match"); len(got) != 1 {
		t.Fatalf("ancestor-chain selector outside scope returned %d matches, want 1", len(got))
	}
	if got := scope.QuerySelectorAll("i.match"); len(got) != 1 {
		t.Fatalf("compound selector returned %d matches, want 1", len(got))
	}
	for _, selector := range []string{"", "div > span", ".missing"} {
		if got := scope.QuerySelectorAll(selector); len(got) != 0 {
			t.Errorf("QuerySelectorAll(%q) = %#v, want no matches", selector, got)
		}
		if got := scope.QuerySelector(selector); got != nil {
			t.Errorf("QuerySelector(%q) = %#v, want nil", selector, got)
		}
	}
}

func TestElementQuerySelectorInvalidReceiver(t *testing.T) {
	var element *Element
	if element.QuerySelector("div") != nil || element.QuerySelectorAll("div") != nil {
		t.Fatal("selector query on nil receiver returned a match")
	}
}


func TestElementMutationsNotifyOwningDocument(t *testing.T) {
	doc, err := parseDocument(strings.NewReader("<html><body><div id='target'><span id='old'>old</span></div><p id='new'>new</p></body></html>"))
	if err != nil { t.Fatal(err) }
	changes := 0
	doc.onChange = func() { changes++ }

	target := doc.GetElementByID("target")
	if err := target.SetAttribute("title", "new"); err != nil { t.Fatal(err) }
	if changes != 1 { t.Fatalf("attribute mutation notifications = %d, want 1", changes) }
	target.RemoveAttribute("missing")
	if changes != 1 { t.Fatalf("no-op attribute removal notifications = %d, want 1", changes) }
	target.RemoveAttribute("title")
	if changes != 2 { t.Fatalf("attribute removal notifications = %d, want 2", changes) }
	if err := target.AppendChild(doc.GetElementByID("new")); err != nil { t.Fatal(err) }
	if changes != 3 { t.Fatalf("tree insertion notifications = %d, want 3", changes) }
	if err := doc.GetElementByID("old").Remove(); err != nil { t.Fatal(err) }
	if changes != 4 { t.Fatalf("tree removal notifications = %d, want 4", changes) }
	if err := target.SetTextContent("updated"); err != nil { t.Fatal(err) }
	if changes != 5 { t.Fatalf("text mutation notifications = %d, want 5", changes) }
	if got := target.TextContent(); got != "updated" {
		t.Fatalf("TextContent() = %q, want updated", got)
	}
}


func TestJavaScriptDOMBridgeReflectsElementPropertiesAndMethods(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><head><title>before</title></head><body><div id="target">before</div></body></html>`))
	if err != nil { t.Fatal(err) }
	changes := 0
	doc.onChange = func() { changes++ }
	runtime := headlessjs.New()
	bridge := newJSDOMBridge(runtime, doc, NewStorage(), NewStorage())
	if err := bridge.install(); err != nil { t.Fatal(err) }
	if _, err := runtime.RunString(`
		var target = document.getElementById("target");
		target.textContent = "after";
		target.setAttribute("data-state", "ready");
		target.className = "active";
		document.title = "updated";
	`); err != nil { t.Fatal(err) }

	target := doc.GetElementByID("target")
	if got := target.TextContent(); got != "after" { t.Fatalf("TextContent() = %q, want after", got) }
	if changes != 4 { t.Fatalf("DOM bridge change notifications = %d, want 4", changes) }
	if got := doc.Title(); got != "updated" { t.Fatalf("Document.Title() = %q, want updated", got) }
	if got, ok := target.GetAttribute("data-state"); !ok || got != "ready" {
		t.Fatalf("data-state = %q, %v; want ready", got, ok)
	}
	if got, ok := target.GetAttribute("class"); !ok || got != "active" {
		t.Fatalf("class = %q, %v; want active", got, ok)
	}
}

func TestDocumentCreateElementAndRemoveChild(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body id="root"></body></html>`))
	if err != nil { t.Fatal(err) }
	other, err := parseDocument(strings.NewReader(`<html><body></body></html>`))
	if err != nil { t.Fatal(err) }
	changes := 0
	doc.onChange = func() { changes++ }

	created, err := doc.CreateElement("My-Custom")
	if err != nil { t.Fatal(err) }
	if created.node.Data != "my-custom" { t.Fatalf("created tag = %q, want lowercase", created.node.Data) }
	if err := doc.GetElementByID("root").AppendChild(created); err != nil { t.Fatal(err) }
	if changes != 1 { t.Fatalf("append notifications = %d, want 1", changes) }
	if err := doc.GetElementByID("root").RemoveChild(created); err != nil { t.Fatal(err) }
	if changes != 2 { t.Fatalf("remove notifications = %d, want 2", changes) }

	if _, err := doc.CreateElement("bad tag"); err == nil {
		t.Fatal("CreateElement accepted a tag name containing whitespace")
	}
	crossDocument, err := other.CreateElement("span")
	if err != nil { t.Fatal(err) }
	if err := doc.GetElementByID("root").AppendChild(crossDocument); err == nil {
		t.Fatal("AppendChild accepted an element owned by another document")
	}
	if err := doc.GetElementByID("root").RemoveChild(crossDocument); err == nil {
		t.Fatal("RemoveChild accepted a child not attached to the parent")
	}
	nonElement := &Element{node: &xhtml.Node{Type: xhtml.TextNode, Data: "text"}, document: doc}
	if err := doc.GetElementByID("root").RemoveChild(nonElement); err == nil {
		t.Fatal("RemoveChild accepted a non-element node")
	}
}

func TestJavaScriptDOMBridgeCreatesAndRemovesElements(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body><main id="root"></main></body></html>`))
	if err != nil { t.Fatal(err) }
	changes := 0
	doc.onChange = func() { changes++ }
	runtime := headlessjs.New()
	bridge := newJSDOMBridge(runtime, doc, NewStorage(), NewStorage())
	if err := bridge.install(); err != nil { t.Fatal(err) }
	if _, err := runtime.RunString(`
		var root = document.getElementById("root");
		var child = document.createElement("span");
		child.id = "created";
		child.textContent = "hello";
		root.appendChild(child);
		if (root.children.length !== 1) throw new Error("expected one child");
		root.removeChild(child);
	`); err != nil { t.Fatal(err) }
	if doc.GetElementByID("created") != nil { t.Fatal("removed element is still in the document") }
	if changes != 2 { t.Fatalf("DOM tree bridge notifications = %d, want 2 connected-tree mutations", changes) }
}


func TestElementValueSupportsTextControlsOnly(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body><input id="text" value="old"><input id="check" type="checkbox"><textarea id="area">before</textarea></body></html>`))
	if err != nil { t.Fatal(err) }
	textInput := doc.GetElementByID("text")
	if got := textInput.Value(); got != "old" { t.Fatalf("input Value() = %q, want old", got) }
	if err := textInput.SetValue("new & safe"); err != nil { t.Fatal(err) }
	if got := textInput.Value(); got != "new & safe" { t.Fatalf("input Value() after SetValue = %q", got) }
	textarea := doc.GetElementByID("area")
	if got := textarea.Value(); got != "before" { t.Fatalf("textarea Value() = %q, want before", got) }
	if err := textarea.SetValue("updated text"); err != nil { t.Fatal(err) }
	if got := textarea.Value(); got != "updated text" { t.Fatalf("textarea Value() after SetValue = %q", got) }
	if err := doc.GetElementByID("check").SetValue("on"); err == nil {
		t.Fatal("SetValue accepted checkbox input")
	}
	if err := doc.GetElementByID("text").SetValue("bad"); err != nil { t.Fatalf("text input SetValue: %v", err) }
}

func TestJavaScriptDOMBridgeTextControlValueProperty(t *testing.T) {
	document, err := parseDocument(strings.NewReader(`<html><body><input id="field" value="initial"><textarea id="memo">start</textarea></body></html>`))
	if err != nil { t.Fatal(err) }
	runtime := headlessjs.New()
	bridge := newJSDOMBridge(runtime, document, NewStorage(), NewStorage())
	if err := bridge.install(); err != nil { t.Fatal(err) }
	value, err := runtime.RunString(`document.querySelector("#field").value = "changed"; document.querySelector("#field").value`)
	if err != nil { t.Fatal(err) }
	if got := value.String(); got != "changed" { t.Fatalf("input value property = %q, want changed", got) }
	value, err = runtime.RunString(`document.querySelector("#memo").value = "edited"; document.querySelector("#memo").value`)
	if err != nil { t.Fatal(err) }
	if got := value.String(); got != "edited" { t.Fatalf("textarea value property = %q, want edited", got) }
}


func TestBackgroundImageResourceSnapshotPreservesNilAndEmptySlices(t *testing.T) {
	doc := newDocument()
	nilNode := &xhtml.Node{Type: xhtml.ElementNode, Data: "div"}
	emptyNode := &xhtml.Node{Type: xhtml.ElementNode, Data: "section"}
	populatedNode := &xhtml.Node{Type: xhtml.ElementNode, Data: "article"}
	decoded := image.NewRGBA(image.Rect(0, 0, 1, 1))

	doc.resourceMu.Lock()
	doc.backgroundImageResources = map[*xhtml.Node][]image.Image{
		nilNode:       nil,
		emptyNode:     {},
		populatedNode: {decoded},
	}
	doc.resourceMu.Unlock()

	snapshot := doc.backgroundImageResourcesSnapshot()
	if snapshot[nilNode] != nil {
		t.Fatal("snapshot converted a nil background-image slice to non-nil")
	}
	if snapshot[emptyNode] == nil || len(snapshot[emptyNode]) != 0 {
		t.Fatal("snapshot did not preserve a non-nil empty background-image slice")
	}
	if len(snapshot[populatedNode]) != 1 || snapshot[populatedNode][0] != decoded {
		t.Fatalf("snapshot lost populated background-image layers: %#v", snapshot[populatedNode])
	}
	snapshot[populatedNode][0] = nil
	if got := doc.backgroundImageResourcesSnapshot()[populatedNode][0]; got != decoded {
		t.Fatal("mutating snapshot slice changed the stored background-image layers")
	}
}

func TestDocumentResourceMapsConcurrentAccess(t *testing.T) {
	doc := newDocument()
	node := &xhtml.Node{Type: xhtml.ElementNode, Data: "img"}
	decoded := image.NewRGBA(image.Rect(0, 0, 1, 1))

	var workers sync.WaitGroup
	for worker := 0; worker < 8; worker++ {
		workers.Add(1)
		go func() {
			defer workers.Done()
			for iteration := 0; iteration < 250; iteration++ {
				doc.setImageResource(node, decoded)
				doc.setBackgroundImageResource(node, decoded)
				doc.setParsedStylesheet(node, []cssRule{{}}, nil)
				doc.setExternalStylesheet(node, "a { color: red }", []cssRule{{}}, nil)
				if !doc.hasParsedStylesheet(node) {
					t.Error("stylesheet resource disappeared during concurrent writes")
					return
				}
				doc.imageResourcesSnapshot()
				doc.backgroundImageResourcesSnapshot()
				doc.stylesheetResourcesSnapshot()
			}
		}()
	}
	workers.Wait()

	if got := len(doc.imageResourcesSnapshot()); got != 1 {
		t.Fatalf("image resource snapshot contains %d entries, want 1", got)
	}
	if got := len(doc.backgroundImageResourcesSnapshot()[node]); got != 8*250 {
		t.Fatalf("background image layers = %d, want %d", got, 8*250)
	}
	sources, parsed, _ := doc.stylesheetResourcesSnapshot()
	if sources[node] != "a { color: red }" {
		t.Fatalf("external stylesheet source = %q", sources[node])
	}
	if len(parsed[node]) != 1 {
		t.Fatalf("parsed stylesheet rules = %d, want 1", len(parsed[node]))
	}
}


func TestRemovingSubtreeReleasesCachedResources(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><head></head><body><section id="container"><img id="image"><style id="style">img { color: red }</style></section></body></html>`))
	if err != nil {
		t.Fatal(err)
	}
	container := doc.GetElementByID("container")
	imageElement := doc.GetElementByID("image")
	styleElement := doc.GetElementByID("style")
	if container == nil || imageElement == nil || styleElement == nil {
		t.Fatal("resource fixture elements were not found")
	}
	decoded := image.NewRGBA(image.Rect(0, 0, 1, 1))
	baseURL := &url.URL{Scheme: "https", Host: "example.test", Path: "/style.css"}
	doc.setImageResource(imageElement.node, decoded)
	doc.setBackgroundImageResource(container.node, decoded)
	doc.setParsedStylesheet(styleElement.node, parseCSS("img { color: red }", 0), baseURL)

	if err := container.Remove(); err != nil {
		t.Fatal(err)
	}
	if got := len(doc.imageResourcesSnapshot()); got != 0 {
		t.Fatalf("image resources after subtree removal = %d, want 0", got)
	}
	if got := len(doc.backgroundImageResourcesSnapshot()); got != 0 {
		t.Fatalf("background image resources after subtree removal = %d, want 0", got)
	}
	sources, parsed, baseURLs := doc.stylesheetResourcesSnapshot()
	if len(sources) != 0 || len(parsed) != 0 || len(baseURLs) != 0 {
		t.Fatalf("stylesheet resources remained after subtree removal: sources=%d parsed=%d baseURLs=%d", len(sources), len(parsed), len(baseURLs))
	}
}

func TestImageResourceSettersIgnoreNilInputs(t *testing.T) {
	doc := newDocument()
	node := &xhtml.Node{Type: xhtml.ElementNode, Data: "img"}
	decoded := image.NewRGBA(image.Rect(0, 0, 1, 1))

	doc.setImageResource(nil, decoded)
	doc.setImageResource(node, nil)
	doc.setImageResource(nil, nil)
	doc.setBackgroundImageResource(nil, decoded)
	doc.setBackgroundImageResource(node, nil)
	doc.setBackgroundImageResource(nil, nil)

	var nilDoc *Document
	nilDoc.setImageResource(node, decoded)
	nilDoc.setBackgroundImageResource(node, decoded)

	if got := len(doc.imageResourcesSnapshot()); got != 0 {
		t.Fatalf("image resources after nil setter inputs = %d, want 0", got)
	}
	if got := len(doc.backgroundImageResourcesSnapshot()); got != 0 {
		t.Fatalf("background image resources after nil setter inputs = %d, want 0", got)
	}
}

func TestStylesheetSettersClearPreviousBaseURL(t *testing.T) {
	doc := newDocument()
	node := &xhtml.Node{Type: xhtml.ElementNode, Data: "link"}
	baseURL := &url.URL{Scheme: "https", Host: "example.test", Path: "/assets/site.css"}

	doc.setParsedStylesheet(node, []cssRule{{}}, baseURL)
	doc.setParsedStylesheet(node, []cssRule{{}}, nil)
	_, _, bases := doc.stylesheetResourcesSnapshot()
	if _, ok := bases[node]; ok {
		t.Fatal("setParsedStylesheet retained a previous base URL after receiving nil")
	}

	doc.setExternalStylesheet(node, "a { color: red }", []cssRule{{}}, baseURL)
	doc.setExternalStylesheet(node, "a { color: blue }", []cssRule{{}}, nil)
	_, _, bases = doc.stylesheetResourcesSnapshot()
	if _, ok := bases[node]; ok {
		t.Fatal("setExternalStylesheet retained a previous base URL after receiving nil")
	}
}

func TestDocumentResourceSnapshotsAreDefensiveCopies(t *testing.T) {
	doc := newDocument()
	node := &xhtml.Node{Type: xhtml.ElementNode, Data: "style"}
	imageNode := &xhtml.Node{Type: xhtml.ElementNode, Data: "img"}
	decoded := image.NewRGBA(image.Rect(0, 0, 1, 1))

	doc.setImageResource(imageNode, decoded)
	doc.setBackgroundImageResource(imageNode, decoded)
	baseURL := &url.URL{Scheme: "https", Host: "example.test", Path: "/assets/site.css"}
	doc.setParsedStylesheet(node, []cssRule{{}}, baseURL)
	doc.setExternalStylesheet(node, "a { color: red }", []cssRule{{}}, baseURL)
	baseURL.Path = "/assets/caller-mutated.css"

	sources, parsed, bases := doc.stylesheetResourcesSnapshot()
	delete(sources, node)
	parsed[node][0] = cssRule{}
	if bases[node] == nil || bases[node] == baseURL || bases[node].Path != "/assets/site.css" {
		t.Fatalf("stylesheet base URL snapshot = %#v, want independent original URL", bases[node])
	}
	bases[node].Path = "/assets/snapshot-mutated.css"
	_, _, storedBases := doc.stylesheetResourcesSnapshot()
	if got := storedBases[node].Path; got != "/assets/site.css" {
		t.Fatalf("mutating stylesheet base URL snapshot changed stored URL path: %q", got)
	}
	parsed[node] = append(parsed[node], cssRule{})
	images := doc.imageResourcesSnapshot()
	delete(images, imageNode)
	backgrounds := doc.backgroundImageResourcesSnapshot()
	backgrounds[imageNode][0] = nil
	backgrounds[imageNode] = append(backgrounds[imageNode], nil)

	nextSources, nextParsed, _ := doc.stylesheetResourcesSnapshot()
	if got := nextSources[node]; got != "a { color: red }" {
		t.Fatalf("stored external stylesheet source changed through snapshot: %q", got)
	}
	if got := len(nextParsed[node]); got != 1 {
		t.Fatalf("stored parsed stylesheet rules changed through snapshot: %d, want 1", got)
	}
	if got := len(doc.imageResourcesSnapshot()); got != 1 {
		t.Fatalf("stored image resources changed through snapshot: %d, want 1", got)
	}
	if got := doc.backgroundImageResourcesSnapshot()[imageNode]; len(got) != 1 || got[0] != decoded {
		t.Fatalf("stored background image layers changed through snapshot: %#v", got)
	}
}

func TestElementSetInnerHTMLReplacesEquivalentSerializedChildren(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body><div id="target"><strong>same</strong></div></body></html>`))
	if err != nil {
		t.Fatal(err)
	}
	target := doc.GetElementByID("target")
	oldChild := target.FirstElementChild()
	if oldChild == nil {
		t.Fatal("initial child was not found")
	}

	var changes int
	doc.onChange = func() { changes++ }
	if err := target.SetInnerHTML(`<strong>same</strong>`); err != nil {
		t.Fatalf("SetInnerHTML(equivalent markup): %v", err)
	}
	newChild := target.FirstElementChild()
	if newChild == nil {
		t.Fatal("replacement child was not found")
	}
	if newChild.node == oldChild.node {
		t.Fatal("SetInnerHTML retained the original child node for equivalent serialized markup")
	}
	if oldChild.node.Parent != nil {
		t.Fatal("original child remained connected after SetInnerHTML replacement")
	}
	if newChild.node.Parent != target.node {
		t.Fatal("replacement child is not connected to the target")
	}
	if changes != 0 {
		t.Fatalf("equivalent innerHTML mutation notifications = %d, want 0", changes)
	}
}

func TestElementMutationPathsReleaseRemovedSubtreeResources(t *testing.T) {
	mutations := []struct {
		name string
		wantRetainedContainerBackground bool
		apply func(parent, container, replacement *Element) error
	}{
		{
			name: "remove-child",
			apply: func(parent, container, _ *Element) error {
				return parent.RemoveChild(container)
			},
		},
		{
			name: "replace-child",
			apply: func(parent, container, replacement *Element) error {
				return parent.ReplaceChild(replacement, container)
			},
		},
		{
			name: "set-text-content",
			wantRetainedContainerBackground: true,
			apply: func(_, container, _ *Element) error {
				return container.SetTextContent("replacement")
			},
		},
		{
			name: "set-inner-html",
			wantRetainedContainerBackground: true,
			apply: func(_, container, _ *Element) error {
				return container.SetInnerHTML("<em>replacement</em>")
			},
		},
	}

	for _, mutation := range mutations {
		t.Run(mutation.name, func(t *testing.T) {
			doc, err := parseDocument(strings.NewReader(`<html><body><main id="parent"><section id="container"><img id="image"><style id="style">img { color: red }</style></section><aside id="replacement"></aside></main></body></html>`))
			if err != nil {
				t.Fatal(err)
			}
			parent := doc.GetElementByID("parent")
			container := doc.GetElementByID("container")
			imageElement := doc.GetElementByID("image")
			styleElement := doc.GetElementByID("style")
			replacement := doc.GetElementByID("replacement")
			if parent == nil || container == nil || imageElement == nil || styleElement == nil || replacement == nil {
				t.Fatal("mutation fixture elements were not found")
			}

			decoded := image.NewRGBA(image.Rect(0, 0, 1, 1))
			baseURL := &url.URL{Scheme: "https", Host: "example.test", Path: "/style.css"}
			doc.setImageResource(imageElement.node, decoded)
			doc.setBackgroundImageResource(container.node, decoded)
			doc.setBackgroundImageResource(imageElement.node, decoded)
			doc.setParsedStylesheet(styleElement.node, parseCSS("img { color: red }", 0), baseURL)
			doc.setExternalStylesheet(styleElement.node, "img { color: red }", parseCSS("img { color: red }", 0), baseURL)

			if err := mutation.apply(parent, container, replacement); err != nil {
				t.Fatalf("%s: %v", mutation.name, err)
			}
			if got := len(doc.imageResourcesSnapshot()); got != 0 {
				t.Fatalf("image resources after %s = %d, want 0", mutation.name, got)
			}
			backgroundResources := doc.backgroundImageResourcesSnapshot()
			wantBackgroundResources := 0
			if mutation.wantRetainedContainerBackground {
				wantBackgroundResources = 1
				if _, ok := backgroundResources[container.node]; !ok {
					t.Fatalf("background image resource for retained container was removed after %s", mutation.name)
				}
			}
			if got := len(backgroundResources); got != wantBackgroundResources {
				t.Fatalf("background image resources after %s = %d, want %d", mutation.name, got, wantBackgroundResources)
			}
			sources, parsed, baseURLs := doc.stylesheetResourcesSnapshot()
			if len(sources) != 0 || len(parsed) != 0 || len(baseURLs) != 0 {
				t.Fatalf("stylesheet resources after %s: sources=%d parsed=%d baseURLs=%d", mutation.name, len(sources), len(parsed), len(baseURLs))
			}
		})
	}
}
