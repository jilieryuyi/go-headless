package goheadless

import (
	"strings"
	"testing"
)

func TestCSSDefaultSubmitterIsFirstPerFormOwner(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body>
		<form id="ancestor-form">
			<button id="disabled-first" disabled>First</button>
			<input id="ancestor-later" type="submit">
		</form>
		<form id="external-form-a"></form>
		<form id="external-form-b"></form>
		<button id="external-a-first" form="external-form-a">A first</button>
		<input id="external-a-later" type="submit" form="external-form-a">
		<input id="external-b-image" type="image" form="external-form-b">
		<button id="external-b-button" form="external-form-b">B later</button>
		<button id="outside-form">No owner</button>
	</body></html>`))
	if err != nil {
		t.Fatal(err)
	}

	for _, selector := range []string{
		`#disabled-first:default`,
		`#external-a-first:default`,
		`#external-b-image:default`,
	} {
		if got := findCSSMatch(doc.root, selector); got == nil {
			t.Errorf("findCSSMatch(%q) = nil, want default submitter", selector)
		}
	}
	for _, selector := range []string{
		`#ancestor-later:default`,
		`#external-a-later:default`,
		`#external-b-button:default`,
		`#outside-form:default`,
	} {
		if got := findCSSMatch(doc.root, selector); got != nil {
			t.Errorf("findCSSMatch(%q) unexpectedly matched", selector)
		}
	}
}

func TestCSSDefaultAndCheckedApplicabilityMatrix(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body>
		<input id="checked-checkbox" type="checkbox" checked>
		<input id="unchecked-checkbox" type="checkbox">
		<input id="checked-radio" type="radio" checked>
		<input id="text-with-checked" type="text" checked>
		<input id="submit-input" type="submit">
		<input id="image-input" type="image">
		<button id="submit-button">Submit</button>
		<button id="ordinary-button" type="button" checked>
		<select>
			<option id="selected-option" selected>Selected</option>
			<option id="unselected-option">Unselected</option>
		</select>
		<div id="ordinary-checked" checked selected></div>
	</body></html>`))
	if err != nil {
		t.Fatal(err)
	}

	for _, selector := range []string{
		`#checked-checkbox:checked`,
		`#checked-checkbox:default`,
		`#checked-radio:checked`,
		`#checked-radio:default`,
		`#selected-option:checked`,
		`#selected-option:default`,
	} {
		if got := findCSSMatch(doc.root, selector); got == nil {
			t.Errorf("findCSSMatch(%q) = nil, want match", selector)
		}
	}
	for _, selector := range []string{
		`#unchecked-checkbox:checked`,
		`#unchecked-checkbox:default`,
		`#text-with-checked:checked`,
		`#text-with-checked:default`,
		`#submit-input:checked`,
		`#image-input:checked`,
		`#submit-button:checked`,
		`#ordinary-button:checked`,
		`#ordinary-button:default`,
		`#unselected-option:checked`,
		`#unselected-option:default`,
		`#ordinary-checked:checked`,
		`#ordinary-checked:default`,
	} {
		if got := findCSSMatch(doc.root, selector); got != nil {
			t.Errorf("findCSSMatch(%q) unexpectedly matched", selector)
		}
	}
}
