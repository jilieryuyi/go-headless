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
		`#optional-member:valid`,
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
