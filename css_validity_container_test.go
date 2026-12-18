package goheadless

import (
	"strings"
	"testing"
)

func TestCSSFormAggregateValidityIncludesOwnedControls(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body>
		<form id="owner">
			<input id="required-empty" required>
		</form>
		<input id="external-empty" form="owner" required>
		<form id="other">
			<input id="other-valid" value="present">
		</form>
	</body></html>`))
	if err != nil { t.Fatal(err) }

	for _, selector := range []string{
		`#owner:invalid`,
		`#other:valid`,
		`#required-empty:invalid`,
		`#external-empty:invalid`,
	} {
		if got := findCSSMatch(doc.root, selector); got == nil {
			t.Errorf("findCSSMatch(%q) = nil, want a match", selector)
		}
	}
	for _, selector := range []string{
		`#owner:valid`,
		`#other:invalid`,
	} {
		if got := findCSSMatch(doc.root, selector); got != nil {
			t.Errorf("findCSSMatch(%q) unexpectedly matched", selector)
		}
	}
}

func TestCSSFormAggregateValidityIgnoresDisabledAndUnownedControls(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body>
		<form id="owner">
			<input id="disabled-empty" required disabled>
		</form>
		<input id="unowned-empty" required form="missing">
	</body></html>`))
	if err != nil { t.Fatal(err) }

	for _, selector := range []string{
		`#owner:valid`,
		`#disabled-empty:valid`,
		`#unowned-empty:invalid`,
	} {
		if got := findCSSMatch(doc.root, selector); got == nil {
			t.Errorf("findCSSMatch(%q) = nil, want a match", selector)
		}
	}
	for _, selector := range []string{
		`#owner:invalid`,
		`#disabled-empty:invalid`,
	} {
		if got := findCSSMatch(doc.root, selector); got != nil {
			t.Errorf("findCSSMatch(%q) unexpectedly matched", selector)
		}
	}
}

func TestCSSFieldsetAggregateValidityUsesDescendantCandidates(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body>
		<fieldset id="invalid-fieldset">
			<input id="invalid-descendant" required>
		</fieldset>
		<fieldset id="valid-fieldset">
			<input id="disabled-descendant" required disabled>
		</fieldset>
		<form id="external-owner"></form>
		<input id="external-control" required form="external-owner">
	</body></html>`))
	if err != nil { t.Fatal(err) }

	for _, selector := range []string{
		`#invalid-fieldset:invalid`,
		`#valid-fieldset:valid`,
		`#external-owner:invalid`,
	} {
		if got := findCSSMatch(doc.root, selector); got == nil {
			t.Errorf("findCSSMatch(%q) = nil, want a match", selector)
		}
	}
	for _, selector := range []string{
		`#invalid-fieldset:valid`,
		`#valid-fieldset:invalid`,
		`#external-owner:valid`,
	} {
		if got := findCSSMatch(doc.root, selector); got != nil {
			t.Errorf("findCSSMatch(%q) unexpectedly matched", selector)
		}
	}
}
