package goheadless

import (
	"strings"
	"testing"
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
