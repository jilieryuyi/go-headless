package goheadless

import (
	"strings"
	"testing"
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
