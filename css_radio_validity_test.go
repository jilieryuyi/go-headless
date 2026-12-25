package goheadless

import (
	"strings"
	"testing"
)

func TestCSSRequiredRadioGroupValidityIsSharedByMembers(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body>
		<form id="first">
			<input type="radio" name="choice" id="required-member" required>
			<input type="radio" name="choice" id="optional-member">
		</form>
		<form id="second">
			<input type="radio" name="choice" id="other-form-member">
		</form>
		<input type="radio" name="unrelated" id="unrelated-member">
	</body></html>`))
	if err != nil { t.Fatal(err) }

	for _, selector := range []string{
		`#required-member:invalid`,
		`#optional-member:invalid`,
		`#required-member:required`,
		`#other-form-member:valid`,
		`#unrelated-member:valid`,
	} {
		if got := findCSSMatch(doc.root, selector); got == nil {
			t.Errorf("findCSSMatch(%q) = nil, want a match", selector)
		}
	}
	for _, selector := range []string{
		`#optional-member:valid`,
		`#other-form-member:invalid`,
	} {
		if got := findCSSMatch(doc.root, selector); got != nil {
			t.Errorf("findCSSMatch(%q) unexpectedly matched #%s", selector, attribute(got, "id"))
		}
	}
}

func TestCSSRequiredRadioGroupBecomesValidWhenAnyMemberIsChecked(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body>
		<input type="radio" name="choice" id="required-member" required>
		<input type="radio" name="choice" id="checked-member" checked>
		<input type="radio" name="choice" id="peer-member">
	</body></html>`))
	if err != nil { t.Fatal(err) }

	for _, selector := range []string{
		`#required-member:valid`,
		`#checked-member:valid`,
		`#peer-member:valid`,
		`#required-member:not(:invalid)`,
	} {
		if got := findCSSMatch(doc.root, selector); got == nil {
			t.Errorf("findCSSMatch(%q) = nil, want a match", selector)
		}
	}
	for _, selector := range []string{
		`#required-member:invalid`,
		`#peer-member:invalid`,
	} {
		if got := findCSSMatch(doc.root, selector); got != nil {
			t.Errorf("findCSSMatch(%q) unexpectedly matched #%s", selector, attribute(got, "id"))
		}
	}
}

func TestCSSRequiredRadioGroupHonorsExplicitFormOwners(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body>
		<form id="one"></form>
		<form id="two"></form>
		<input type="radio" name="external-choice" form="one" id="one-required" required>
		<input type="radio" name="external-choice" form="one" id="one-peer">
		<input type="radio" name="external-choice" form="two" id="two-peer">
	</body></html>`))
	if err != nil { t.Fatal(err) }

	for _, selector := range []string{
		`#one-required:invalid`,
		`#one-peer:invalid`,
		`#two-peer:valid`,
	} {
		if got := findCSSMatch(doc.root, selector); got == nil {
			t.Errorf("findCSSMatch(%q) = nil, want a match", selector)
		}
	}
}

func TestCSSRequiredRadioGroupIncludesDisabledRequiredMember(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body>
		<form id="owner">
			<fieldset disabled>
				<input type="radio" name="choice" id="disabled-required" required>
			</fieldset>
			<input type="radio" name="choice" id="enabled-peer">
		</form>
	</body></html>`))
	if err != nil { t.Fatal(err) }

	for _, selector := range []string{
		`#disabled-required:disabled`,
		`#enabled-peer:invalid`,
	} {
		if got := findCSSMatch(doc.root, selector); got == nil {
			t.Errorf("findCSSMatch(%q) = nil, want a match", selector)
		}
	}
	for _, selector := range []string{
		`#disabled-required:invalid`,
		`#enabled-peer:valid`,
	} {
		if got := findCSSMatch(doc.root, selector); got != nil {
			t.Errorf("findCSSMatch(%q) unexpectedly matched #%s", selector, attribute(got, "id"))
		}
	}
}

func TestCSSRequiredRadioGroupDoesNotValidateDisabledPeerItself(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body>
		<form id="owner">
			<input type="radio" name="choice" id="required-member" required>
			<fieldset disabled>
				<input type="radio" name="choice" id="disabled-peer">
			</fieldset>
		</form>
	</body></html>`))
	if err != nil { t.Fatal(err) }

	for _, selector := range []string{
		`#required-member:invalid`,
		`#disabled-peer:disabled`,
	} {
		if got := findCSSMatch(doc.root, selector); got == nil {
			t.Errorf("findCSSMatch(%q) = nil, want a match", selector)
		}
	}
	for _, selector := range []string{
		`#disabled-peer:invalid`,
		`#required-member:valid`,
	} {
		if got := findCSSMatch(doc.root, selector); got != nil {
			t.Errorf("findCSSMatch(%q) unexpectedly matched #%s", selector, attribute(got, "id"))
		}
	}
}

func TestCSSIndeterminateCheckboxIDLStateIsNotInferredFromMarkup(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body>
		<input type="checkbox" id="unchecked">
		<input type="checkbox" id="checked" checked>
		<input type="checkbox" id="required" required>
	</body></html>`))
	if err != nil { t.Fatal(err) }

	for _, selector := range []string{
		`#unchecked:not(:indeterminate)`,
		`#checked:not(:indeterminate)`,
		`#required:not(:indeterminate)`,
	} {
		if got := findCSSMatch(doc.root, selector); got == nil {
			t.Errorf("findCSSMatch(%q) = nil, want a match", selector)
		}
	}
}

func TestCSSFormValidityUsesExplicitOwnerIDResolutionBoundaries(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body>
		<input id="external-invalid" type="text" form="duplicate-form" required value="">
		<form id="duplicate-form"></form>
		<form id="duplicate-form"></form>
		<form id="empty-owner-form">
			<input id="explicit-empty-invalid" type="text" form="" required value="">
			<input id="valid-ancestor-control" type="text" value="ok">
		</form>
	</body></html>`))
	if err != nil { t.Fatal(err) }

	for _, selector := range []string{
		`form#duplicate-form:invalid`,
		`form#duplicate-form:valid`,
		`#external-invalid:invalid`,
		`#explicit-empty-invalid:invalid`,
		`#empty-owner-form:valid`,
	} {
		if got := findCSSMatch(doc.root, selector); got == nil {
			t.Errorf("findCSSMatch(%q) = nil, want match", selector)
		}
	}
	if got := findCSSMatch(doc.root, `#empty-owner-form:invalid`); got != nil {
		t.Fatal("empty explicit form owner incorrectly contributed to ancestor form validity")
	}
}

func TestCSSRequiredRadioWithoutNonEmptyNameDoesNotJoinRadioGroups(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body>
		<form id="owner">
			<input type="radio" id="required-no-name" required>
			<input type="radio" id="optional-no-name">
			<input type="radio" name="" id="required-empty-name" required>
			<input type="radio" name="" id="optional-empty-name">
			<input type="radio" name="named" id="named-required" required>
			<input type="radio" name="named" id="named-peer">
		</form>
	</body></html>`))
	if err != nil { t.Fatal(err) }

	for _, selector := range []string{
		`#required-no-name:valid`,
		`#optional-no-name:valid`,
		`#required-empty-name:valid`,
		`#optional-empty-name:valid`,
		`#named-required:invalid`,
		`#named-peer:invalid`,
		`#owner:invalid`,
	} {
		if got := findCSSMatch(doc.root, selector); got == nil {
			t.Errorf("findCSSMatch(%q) = nil, want a match", selector)
		}
	}
	for _, selector := range []string{
		`#required-no-name:invalid`,
		`#required-empty-name:invalid`,
		`#named-peer:valid`,
		`#owner:valid`,
	} {
		if got := findCSSMatch(doc.root, selector); got != nil {
			t.Errorf("findCSSMatch(%q) unexpectedly matched #%s", selector, attribute(got, "id"))
		}
	}
}
