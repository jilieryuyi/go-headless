package goheadless

import (
	"strings"

	cssengine "github.com/jilieryuyi/go-headless/css"
	"testing"

	xhtml "github.com/jilieryuyi/go-headless/internal/html5"
)

func TestCSSDefaultSubmitButtonUsesFormOwnerAcrossTree(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body>
		<form id="first"></form>
		<form id="second"></form>
		<button type="submit" form="first" id="first-default"></button>
		<input type="submit" form="first" id="first-later">
		<button type="submit" form="second" id="second-default"></button>
		<button type="submit" id="unowned"></button>
	</body></html>`))
	if err != nil { t.Fatal(err) }

	for _, selector := range []string{
		`#first-default:default`,
		`#first-later:not(:default)`,
		`#second-default:default`,
		`#unowned:not(:default)`,
	} {
		if got := findCSSMatch(doc.root, selector); got == nil {
			t.Errorf("findCSSMatch(%q) = nil, want a match", selector)
		}
	}
	for _, selector := range []string{
		`#first-later:default`,
		`#unowned:default`,
	} {
		if got := findCSSMatch(doc.root, selector); got != nil {
			t.Errorf("findCSSMatch(%q) unexpectedly matched #%s", selector, attribute(got, "id"))
		}
	}
}

func TestCSSDefaultSubmitButtonUsesFirstAssociatedControlNotFirstDescendant(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body>
		<form id="owner">
			<button type="button" id="not-submit"></button>
		</form>
		<button type="submit" form="owner" id="external-first"></button>
		<form id="other">
			<button type="submit" id="other-first"></button>
		</form>
		<button type="submit" form="owner" id="external-later"></button>
	</body></html>`))
	if err != nil { t.Fatal(err) }

	for _, selector := range []string{
		`#external-first:default`,
		`#external-later:not(:default)`,
		`#other-first:default`,
		`#not-submit:not(:default)`,
	} {
		if got := findCSSMatch(doc.root, selector); got == nil {
			t.Errorf("findCSSMatch(%q) = nil, want a match", selector)
		}
	}
}

func TestCSSDefaultCheckedAndSelectedContentAttributes(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body>
		<input type="checkbox" id="checkbox-default" checked>
		<input type="radio" id="radio-default" checked>
		<input type="checkbox" id="checkbox-not-default">
		<select><option id="option-default" selected>one</option><option id="option-not-default">two</option></select>
	</body></html>`))
	if err != nil { t.Fatal(err) }

	for _, selector := range []string{
		`#checkbox-default:default`,
		`#radio-default:default`,
		`#option-default:default`,
		`#checkbox-not-default:not(:default)`,
		`#option-not-default:not(:default)`,
	} {
		if got := findCSSMatch(doc.root, selector); got == nil {
			t.Errorf("findCSSMatch(%q) = nil, want a match", selector)
		}
	}
}

func TestCSSHTMLNodeAdapterExposesDOMNeutralTree(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body><section id="target" data-kind="sample">hello<span> world</span></section></body></html>`))
	if err != nil {
		t.Fatal(err)
	}
	var target interface{ }
	walk(doc.root, func(node *xhtml.Node) {
		if node.Type == xhtml.ElementNode && node.Data == "section" {
			target = node
		}
	})
	if target == nil {
		t.Fatal("section node not found")
	}
	adapted := adaptHTMLCSSNode(target.(*xhtml.Node))
	if adapted.Kind() != cssengine.NodeElement || adapted.Name() != "section" {
		t.Fatalf("adapted element = kind %v name %q", adapted.Kind(), adapted.Name())
	}
	attributes := adapted.Attributes()
	if len(attributes) != 2 || attributes[0] != (cssengine.Attribute{Name: "id", Value: "target"}) || attributes[1] != (cssengine.Attribute{Name: "data-kind", Value: "sample"}) {
		t.Fatalf("attributes = %+v", attributes)
	}
	body := adapted.Parent()
	if body == nil || body.Name() != "body" || body.FirstChild() == nil || body.FirstChild().Name() != "section" {
		t.Fatalf("parent/child adapter relationship is incorrect: parent=%v", body)
	}
	textNode := adapted.FirstChild()
	if textNode == nil || textNode.Kind() != cssengine.NodeText || textNode.Text() != "hello" {
		t.Fatalf("text adapter = %#v", textNode)
	}
	span := textNode.NextSibling()
	if span == nil || span.Name() != "span" || span.PreviousSibling().Text() != "hello" {
		t.Fatalf("sibling adapter relationship is incorrect: %#v", span)
	}
	if adaptHTMLCSSNode(nil) != nil {
		t.Fatal("nil HTML node should adapt to nil")
	}
}

func TestCSSComputedStylePackageOwnsValuesDefensively(t *testing.T) {
	input := map[string]string{
		"color": "red",
		"--Theme": "dark",
	}
	style := cssengine.NewComputedStyle(input)
	input["color"] = "blue"
	input["--Theme"] = "light"

	if got, ok := style.Get(" COLOR "); !ok || got != "red" {
		t.Fatalf("Get(COLOR) = %q, %v; want red, true", got, ok)
	}
	if got, ok := style.Get("--Theme"); !ok || got != "dark" {
		t.Fatalf("Get(--Theme) = %q, %v; want dark, true", got, ok)
	}
	if _, ok := style.Get("--theme"); ok {
		t.Fatal("custom property lookup unexpectedly changed case")
	}

	properties := style.Properties()
	properties["color"] = "green"
	if got, ok := style.Get("color"); !ok || got != "red" {
		t.Fatalf("mutating Properties result changed style: %q, %v", got, ok)
	}
}

func TestCSSTrimWhitespaceUsesCSSWhitespaceOnly(t *testing.T) {
	for _, tc := range []struct {
		input string
		want  string
	}{
		{" \t\nvalue\r\f ", "value"},
		{"\u00a0value\u00a0", "\u00a0value\u00a0"},
		{"", ""},
		{" \t\r\n\f ", ""},
	} {
		if got := cssengine.TrimWhitespace(tc.input); got != tc.want {
			t.Errorf("TrimWhitespace(%q) = %q, want %q", tc.input, got, tc.want)
		}
	}
}

func TestCSSWhitespaceClassifierMatchesCSSSyntax(t *testing.T) {
	for value := 0; value < 256; value++ {
		ch := byte(value)
		want := ch == ' ' || ch == '\t' || ch == '\n' || ch == '\r' || ch == '\f'
		if got := cssengine.IsWhitespace(ch); got != want {
			t.Errorf("IsWhitespace(%#02x) = %v, want %v", ch, got, want)
		}
	}
}
