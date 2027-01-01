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


func TestCSSIndeterminatePseudoClassInputTypeApplicability(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body>
		<input id="radio-first" type="radio" name="unselected">
		<input id="radio-second" type="radio" name="unselected">
		<input id="checked-radio" type="radio" name="selected" checked>
		<input id="unchecked-radio" type="radio" name="selected">
		<input id="checkbox" type="checkbox">
		<input id="text" type="text">
		<input id="hidden" type="hidden">
		<input id="missing-type">
		<input id="empty-type" type="">
		<input id="unknown-type" type="not-a-type">
		<progress id="indeterminate-progress"></progress>
		<progress id="determinate-progress" value="0"></progress>
		<div id="ordinary"></div>
	</body></html>`))
	if err != nil {
		t.Fatal(err)
	}

	for _, selector := range []string{
		`#radio-first:indeterminate`,
		`#radio-second:indeterminate`,
		`#indeterminate-progress:indeterminate`,
	} {
		if got := findCSSMatch(doc.root, selector); got == nil {
			t.Errorf("findCSSMatch(%q) = nil, want match", selector)
		}
	}

	for _, selector := range []string{
		`#checked-radio:indeterminate`,
		`#unchecked-radio:indeterminate`,
		`#checkbox:indeterminate`,
		`#text:indeterminate`,
		`#hidden:indeterminate`,
		`#missing-type:indeterminate`,
		`#empty-type:indeterminate`,
		`#unknown-type:indeterminate`,
		`#determinate-progress:indeterminate`,
		`#ordinary:indeterminate`,
	} {
		if got := findCSSMatch(doc.root, selector); got != nil {
			t.Errorf("findCSSMatch(%q) unexpectedly matched", selector)
		}
	}
}

func TestCSSIndeterminateRadioGroupNameAndDisabledMemberBoundaries(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body>
		<form id="case-sensitive">
			<input id="upper-name-checked" type="radio" name="Choice" checked>
			<input id="lower-name-first" type="radio" name="choice">
			<input id="lower-name-second" type="RADIO" name="choice">
		</form>
		<form id="whitespace-name">
			<input id="whitespace-name-checked" type="radio" name="   " checked disabled>
			<input id="whitespace-name-peer" type="radio" name="   ">
		</form>
		<form id="disabled-checked">
			<input id="disabled-checked-member" type="radio" name="availability" checked disabled>
			<input id="enabled-unchecked-peer" type="radio" name="availability">
		</form>
		<form id="different-name">
			<input id="different-name-checked" type="radio" name="other" checked>
			<input id="different-name-unchecked" type="radio" name="availability">
		</form>
	</body></html>`))
	if err != nil {
		t.Fatal(err)
	}

	for _, selector := range []string{
		`#lower-name-first:indeterminate`,
		`#lower-name-second:indeterminate`,
	} {
		if got := findCSSMatch(doc.root, selector); got == nil {
			t.Errorf("findCSSMatch(%q) = nil, want match", selector)
		}
	}
	for _, selector := range []string{
		`#upper-name-checked:indeterminate`,
		`#whitespace-name-checked:indeterminate`,
		`#whitespace-name-peer:indeterminate`,
		`#disabled-checked-member:indeterminate`,
		`#enabled-unchecked-peer:indeterminate`,
	} {
		if got := findCSSMatch(doc.root, selector); got != nil {
			t.Errorf("findCSSMatch(%q) unexpectedly matched", selector)
		}
	}
}

func TestCSSSelectedOptionCheckedAndDefaultIgnoreDisabledAncestors(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body>
		<select id="disabled-select" disabled>
			<option id="selected-in-disabled-select" selected>Selected</option>
			<option id="unselected-in-disabled-select">Unselected</option>
		</select>
		<select id="enabled-select">
			<optgroup id="disabled-group" disabled>
				<option id="selected-in-disabled-group" selected>Selected</option>
				<option id="unselected-in-disabled-group">Unselected</option>
			</optgroup>
		</select>
		<select id="multiple-select" multiple>
			<option id="multiple-selected-first" selected>First</option>
			<option id="multiple-selected-second" selected>Second</option>
			<option id="multiple-unselected">Third</option>
		</select>
	</body></html>`))
	if err != nil {
		t.Fatal(err)
	}

	for _, selector := range []string{
		`#selected-in-disabled-select:checked`,
		`#selected-in-disabled-select:default`,
		`#selected-in-disabled-group:checked`,
		`#selected-in-disabled-group:default`,
		`#multiple-selected-first:checked`,
		`#multiple-selected-first:default`,
		`#multiple-selected-second:checked`,
		`#multiple-selected-second:default`,
	} {
		if got := findCSSMatch(doc.root, selector); got == nil {
			t.Errorf("findCSSMatch(%q) = nil, want match", selector)
		}
	}
	for _, selector := range []string{
		`#unselected-in-disabled-select:checked`,
		`#unselected-in-disabled-select:default`,
		`#unselected-in-disabled-group:checked`,
		`#unselected-in-disabled-group:default`,
		`#multiple-unselected:checked`,
		`#multiple-unselected:default`,
	} {
		if got := findCSSMatch(doc.root, selector); got != nil {
			t.Errorf("findCSSMatch(%q) unexpectedly matched", selector)
		}
	}
}

func TestCSSIndeterminateRadioExplicitFormOwnerStopsAtEarlierNonFormIDMatch(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body>
		<div id="target-form"></div>
		<input id="external-radio" type="radio" name="shared" form="target-form">
		<form id="target-form">
			<input id="form-radio-checked" type="radio" name="shared" checked>
		</form>
	</body></html>`))
	if err != nil {
		t.Fatal(err)
	}

	if got := findCSSMatch(doc.root, `#external-radio:indeterminate`); got == nil {
		t.Fatal("external radio unexpectedly inherited the later form owner")
	}
	if got := findCSSMatch(doc.root, `#form-radio-checked:indeterminate`); got != nil {
		t.Fatal("checked form-owned radio unexpectedly matched :indeterminate")
	}
}

func TestCSSRadioGroupUsesFirstDuplicateFormIDAndEmptyExplicitOwner(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body>
		<input id="external-radio" type="radio" name="shared" form="duplicate-form">
		<form id="duplicate-form">
			<input id="first-form-checked" type="radio" name="shared" checked>
		</form>
		<form id="duplicate-form">
			<input id="second-form-unchecked" type="radio" name="shared">
		</form>
		<form id="empty-owner-form">
			<input id="explicit-empty-checked" type="radio" name="empty-group" form="" checked>
			<input id="ancestor-owned-unchecked" type="radio" name="empty-group">
		</form>
	</body></html>`))
	if err != nil { t.Fatal(err) }

	for _, selector := range []string{
		`#external-radio:indeterminate`,
		`#first-form-checked:indeterminate`,
		`#explicit-empty-checked:indeterminate`,
	} {
		if got := findCSSMatch(doc.root, selector); got != nil {
			t.Errorf("findCSSMatch(%q) unexpectedly matched", selector)
		}
	}
	for _, selector := range []string{
		`#second-form-unchecked:indeterminate`,
		`#ancestor-owned-unchecked:indeterminate`,
	} {
		if got := findCSSMatch(doc.root, selector); got == nil {
			t.Errorf("findCSSMatch(%q) = nil, want match", selector)
		}
	}
}
