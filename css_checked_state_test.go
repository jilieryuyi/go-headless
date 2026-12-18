package goheadless

import (
	"strings"
	"testing"
)

func TestCSSIndeterminateProgressUsesValueAttributePresence(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body>
		<progress id="progress-without-value"></progress>
		<progress id="progress-empty-value" value=""></progress>
		<progress id="progress-with-value" value="0.5"></progress>
		<div id="ordinary" value=""></div>
	</body></html>`))
	if err != nil {
		t.Fatal(err)
	}

	for _, selector := range []string{
		`#progress-without-value:indeterminate`,
	} {
		if got := findCSSMatch(doc.root, selector); got == nil {
			t.Errorf("findCSSMatch(%q) = nil, want match", selector)
		}
	}
	for _, selector := range []string{
		`#progress-empty-value:indeterminate`,
		`#progress-with-value:indeterminate`,
		`#ordinary:indeterminate`,
		`#progress-without-value:not(:indeterminate)`,
	} {
		if got := findCSSMatch(doc.root, selector); got != nil {
			t.Errorf("findCSSMatch(%q) unexpectedly matched", selector)
		}
	}
}

func TestCSSIndeterminateRadioGroupsUseCheckedStateAndNonEmptyNames(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body>
		<form id="checked-group">
			<input id="checked-group-first" type="radio" name="choice">
			<input id="checked-group-selected" type="radio" name="choice" checked>
		</form>
		<form id="unchecked-group">
			<input id="unchecked-group-first" type="radio" name="choice">
			<input id="unchecked-group-second" type="radio" name="choice">
		</form>
		<input id="ownerless-first" type="radio" name="ownerless">
		<input id="ownerless-second" type="radio" name="ownerless" checked>
		<input id="empty-name" type="radio" name="">
		<input id="missing-name" type="radio">
		<input id="checkbox" type="checkbox" name="choice">
	</body></html>`))
	if err != nil {
		t.Fatal(err)
	}

	for _, selector := range []string{
		`#unchecked-group-first:indeterminate`,
		`#unchecked-group-second:indeterminate`,
	} {
		if got := findCSSMatch(doc.root, selector); got == nil {
			t.Errorf("findCSSMatch(%q) = nil, want match", selector)
		}
	}
	for _, selector := range []string{
		`#checked-group-first:indeterminate`,
		`#checked-group-selected:indeterminate`,
		`#ownerless-first:indeterminate`,
		`#ownerless-second:indeterminate`,
		`#empty-name:indeterminate`,
		`#missing-name:indeterminate`,
		`#checkbox:indeterminate`,
	} {
		if got := findCSSMatch(doc.root, selector); got != nil {
			t.Errorf("findCSSMatch(%q) unexpectedly matched", selector)
		}
	}
}

func TestCSSIndeterminateRadioGroupsRespectFormOwners(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body>
		<form id="form-a">
			<input id="form-a-checked" type="radio" name="shared" checked>
		</form>
		<form id="form-b">
			<input id="form-b-unchecked" type="radio" name="shared">
		</form>
		<input id="external-form-a" type="radio" name="shared" form="form-a">
		<input id="external-form-b" type="radio" name="shared" form="form-b">
		<input id="external-ownerless" type="radio" name="shared">
	</body></html>`))
	if err != nil {
		t.Fatal(err)
	}

	for _, selector := range []string{
		`#form-b-unchecked:indeterminate`,
		`#external-form-b:indeterminate`,
		`#external-ownerless:indeterminate`,
	} {
		if got := findCSSMatch(doc.root, selector); got == nil {
			t.Errorf("findCSSMatch(%q) = nil, want match", selector)
		}
	}
	for _, selector := range []string{
		`#form-a-checked:indeterminate`,
		`#external-form-a:indeterminate`,
	} {
		if got := findCSSMatch(doc.root, selector); got != nil {
			t.Errorf("findCSSMatch(%q) unexpectedly matched", selector)
		}
	}
}
