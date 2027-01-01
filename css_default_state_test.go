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

func TestCSSDefaultSubmitButtonTypeApplicability(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body>
		<form id="missing-type">
			<button id="missing-type-first">Missing</button>
			<button id="invalid-type-later" type="invalid">Later</button>
		</form>
		<form id="empty-type">
			<button id="empty-type-first" type="">Empty</button>
			<button id="empty-type-later" type="submit">Later</button>
		</form>
		<form id="explicit-non-submit">
			<button id="explicit-button" type="button">Button</button>
			<button id="explicit-reset" type="reset">Reset</button>
			<input id="unknown-input-type" type="invalid">
			<input id="empty-input-type" type="">
			<input id="actual-submit" type="submit">
		</form>
		<form id="image-first">
			<input id="image-first-submitter" type="IMAGE">
			<button id="image-later-submitter">Later</button>
		</form>
	</body></html>`))
	if err != nil {
		t.Fatal(err)
	}

	for _, selector := range []string{
		`#missing-type-first:default`,
		`#empty-type-first:default`,
		`#actual-submit:default`,
		`#image-first-submitter:default`,
	} {
		if got := findCSSMatch(doc.root, selector); got == nil {
			t.Errorf("findCSSMatch(%q) = nil, want default submitter", selector)
		}
	}
	for _, selector := range []string{
		`#invalid-type-later:default`,
		`#empty-type-later:default`,
		`#explicit-button:default`,
		`#explicit-reset:default`,
		`#unknown-input-type:default`,
		`#empty-input-type:default`,
		`#image-later-submitter:default`,
	} {
		if got := findCSSMatch(doc.root, selector); got != nil {
			t.Errorf("findCSSMatch(%q) unexpectedly matched", selector)
		}
	}
}

func TestCSSDefaultSubmitterExplicitFormOwnerStopsAtEarlierNonFormIDMatch(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body>
		<div id="target-form"></div>
		<button id="external-submit" form="target-form">External</button>
		<form id="target-form">
			<button id="form-submit">Inside</button>
		</form>
	</body></html>`))
	if err != nil {
		t.Fatal(err)
	}

	if got := findCSSMatch(doc.root, `#external-submit:default`); got != nil {
		t.Fatal("external submit button unexpectedly acquired a later form with the same ID")
	}
	if got := findCSSMatch(doc.root, `#form-submit:default`); got == nil {
		t.Fatal("form's own first submit button should match :default")
	}
}

func TestCSSDefaultSubmitterUsesFirstDuplicateFormIDAndEmptyExplicitOwner(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body>
		<button id="external-first" form="duplicate-form">External</button>
		<form id="duplicate-form">
			<button id="first-form-second">First form</button>
		</form>
		<form id="duplicate-form">
			<button id="second-form-first">Second form</button>
		</form>
		<form id="empty-owner-form">
			<button id="explicit-empty-first" form="">Explicit empty</button>
			<button id="ancestor-owned-second">Ancestor owned</button>
		</form>
	</body></html>`))
	if err != nil { t.Fatal(err) }

	for _, selector := range []string{
		`#external-first:default`,
		`#second-form-first:default`,
		`#ancestor-owned-second:default`,
	} {
		if got := findCSSMatch(doc.root, selector); got == nil {
			t.Errorf("findCSSMatch(%q) = nil, want match", selector)
		}
	}
	for _, selector := range []string{
		`#first-form-second:default`,
		`#explicit-empty-first:default`,
	} {
		if got := findCSSMatch(doc.root, selector); got != nil {
			t.Errorf("findCSSMatch(%q) unexpectedly matched", selector)
		}
	}
}

func TestCSSDefaultSubmitterUsesCaseInsensitiveButtonTypeValues(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body>
		<form id="mixed-submit">
			<button id="mixed-submit-first" type="SuBmIt">First</button>
			<button id="mixed-submit-later">Later</button>
		</form>
		<form id="mixed-button">
			<button id="mixed-button-first" type="BuTtOn">Not submit</button>
			<button id="mixed-button-submit" type="sUbMiT">Submit</button>
		</form>
		<form id="mixed-reset">
			<button id="mixed-reset-first" type="ReSeT">Not submit</button>
			<button id="mixed-reset-submit" type="SUBMIT">Submit</button>
		</form>
	</body></html>`))
	if err != nil {
		t.Fatal(err)
	}

	for _, selector := range []string{
		`#mixed-submit-first:default`,
		`#mixed-button-submit:default`,
		`#mixed-reset-submit:default`,
	} {
		if got := findCSSMatch(doc.root, selector); got == nil {
			t.Errorf("findCSSMatch(%q) = nil, want default submitter", selector)
		}
	}
	for _, selector := range []string{
		`#mixed-submit-later:default`,
		`#mixed-button-first:default`,
		`#mixed-reset-first:default`,
	} {
		if got := findCSSMatch(doc.root, selector); got != nil {
			t.Errorf("findCSSMatch(%q) unexpectedly matched", selector)
		}
	}
}

func TestCSSDefaultSubmitterMixedCaseButtonTypesRespectExplicitFormOwners(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body>
		<form id="external-owner"></form>
		<form id="ancestor-owner">
			<button id="external-mixed-submit-first" type="sUbMiT" form="external-owner">External first</button>
			<button id="ancestor-owner-submit" type="SuBmIt">Ancestor submit</button>
			<button id="external-mixed-submit-later" type="SUBMIT" form="external-owner">External later</button>
		</form>
	</body></html>`))
	if err != nil {
		t.Fatal(err)
	}

	for _, selector := range []string{
		`#external-mixed-submit-first:default`,
		`#ancestor-owner-submit:default`,
	} {
		if got := findCSSMatch(doc.root, selector); got == nil {
			t.Errorf("findCSSMatch(%q) = nil, want default submitter", selector)
		}
	}
	for _, selector := range []string{
		`#external-mixed-submit-later:default`,
	} {
		if got := findCSSMatch(doc.root, selector); got != nil {
			t.Errorf("findCSSMatch(%q) unexpectedly matched", selector)
		}
	}
}

func TestCSSCheckedAndDefaultPseudoClassesUseCaseInsensitiveInputTypes(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body>
		<form id="mixed-input-types">
			<input id="uppercase-checked-checkbox" type="CHECKBOX" checked>
			<input id="uppercase-unchecked-checkbox" type="cHeCkBoX">
			<input id="uppercase-checked-radio" type="RADIO" checked>
			<input id="uppercase-unchecked-radio" type="rAdIo">
		</form>
	</body></html>`))
	if err != nil {
		t.Fatal(err)
	}

	for _, selector := range []string{
		`#uppercase-checked-checkbox:checked`,
		`#uppercase-checked-checkbox:default`,
		`#uppercase-checked-radio:checked`,
		`#uppercase-checked-radio:default`,
	} {
		if got := findCSSMatch(doc.root, selector); got == nil {
			t.Errorf("findCSSMatch(%q) = nil, want a match", selector)
		}
	}
	for _, selector := range []string{
		`#uppercase-unchecked-checkbox:checked`,
		`#uppercase-unchecked-checkbox:default`,
		`#uppercase-unchecked-radio:checked`,
		`#uppercase-unchecked-radio:default`,
	} {
		if got := findCSSMatch(doc.root, selector); got != nil {
			t.Errorf("findCSSMatch(%q) unexpectedly matched", selector)
		}
	}
}

func TestCSSDefaultSubmitterExplicitFormOwnerIDIsCaseSensitive(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body>
		<form id="CaseSensitiveOwner"></form>
		<form id="ancestor-owner">
			<button id="case-mismatched-explicit-owner" type="submit" form="casesensitiveowner">Unresolved owner</button>
			<button id="ancestor-owned-default" type="submit">Ancestor owner</button>
		</form>
	</body></html>`))
	if err != nil {
		t.Fatal(err)
	}

	if got := findCSSMatch(doc.root, `#ancestor-owned-default:default`); got == nil {
		t.Fatal("ancestor-owned submitter should remain the ancestor Form's default")
	}
	if got := findCSSMatch(doc.root, `#case-mismatched-explicit-owner:default`); got != nil {
		t.Fatal("case-mismatched explicit Form Owner unexpectedly resolved or fell back to ancestor Form")
	}
}

func TestCSSRadioIndeterminateStateRespectsGroupMembershipAndFormOwners(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body>
		<input id="unowned-indeterminate-a" type="radio" name="unowned-empty-group">
		<input id="unowned-indeterminate-b" type="radio" name="unowned-empty-group">
		<input id="unowned-checked-a" type="radio" name="unowned-checked-group">
		<input id="unowned-checked-b" type="radio" name="unowned-checked-group" checked>

		<form id="indeterminate-owner"></form>
		<form id="checked-owner"></form>
		<input id="owner-indeterminate-radio" type="radio" name="shared-owner-name" form="indeterminate-owner">
		<input id="other-owner-checked-radio" type="radio" name="shared-owner-name" form="checked-owner" checked>

		<input id="radio-without-name" type="radio">
		<input id="radio-with-empty-name" type="radio" name="">
	</body></html>`))
	if err != nil {
		t.Fatal(err)
	}

	for _, selector := range []string{
		`#unowned-indeterminate-a:indeterminate`,
		`#unowned-indeterminate-b:indeterminate`,
		`#owner-indeterminate-radio:indeterminate`,
	} {
		if got := findCSSMatch(doc.root, selector); got == nil {
			t.Errorf("findCSSMatch(%q) = nil, want indeterminate radio", selector)
		}
	}
	for _, selector := range []string{
		`#unowned-checked-a:indeterminate`,
		`#unowned-checked-b:indeterminate`,
		`#other-owner-checked-radio:indeterminate`,
		`#radio-without-name:indeterminate`,
		`#radio-with-empty-name:indeterminate`,
	} {
		if got := findCSSMatch(doc.root, selector); got != nil {
			t.Errorf("findCSSMatch(%q) unexpectedly matched", selector)
		}
	}
}


func TestCSSCheckedDefaultAndIndeterminateIgnoreForeignNamespaceElements(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body>
		<form id="namespace-state-form">
			<svg>
				<input id="svg-checked-input" type="checkbox" checked></input>
				<option id="svg-selected-option" selected>selected</option>
				<button id="svg-default-button">foreign</button>
				<progress id="svg-indeterminate-progress"></progress>
				<foreignObject>
					<input id="html-checked-in-svg" type="checkbox" checked>
					<button id="html-default-in-svg">HTML submitter</button>
				</foreignObject>
			</svg>
			<math>
				<mrow><input id="math-indeterminate-radio" type="radio" name="foreign-radio"></input></mrow>
				<annotation-xml encoding="text/html">
					<input id="html-indeterminate-in-math" type="radio" name="html-radio">
				</annotation-xml>
			</math>
		</form>
	</body></html>`))
	if err != nil {
		t.Fatal(err)
	}

	for _, selector := range []string{
		`#svg-checked-input:checked`,
		`#svg-checked-input:default`,
		`#svg-selected-option:checked`,
		`#svg-selected-option:default`,
		`#svg-default-button:default`,
		`#svg-indeterminate-progress:indeterminate`,
		`#math-indeterminate-radio:checked`,
		`#math-indeterminate-radio:default`,
		`#math-indeterminate-radio:indeterminate`,
	} {
		if got := findCSSMatch(doc.root, selector); got != nil {
			t.Errorf("findCSSMatch(%q) unexpectedly matched foreign-namespace element", selector)
		}
	}

	for _, selector := range []string{
		`#html-checked-in-svg:checked`,
		`#html-checked-in-svg:default`,
		`#html-indeterminate-in-math:indeterminate`,
	} {
		if got := findCSSMatch(doc.root, selector); got == nil {
			t.Errorf("findCSSMatch(%q) = nil, want HTML integration-point match", selector)
		}
	}
}


func TestCSSFormOwnershipAndDefaultSubmittersIgnoreForeignNamespaceElements(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body>
		<form id="html-form-with-foreign-submitter">
			<svg><button id="foreign-svg-submitter">Foreign</button></svg>
			<foreignObject><button id="html-submitter-after-foreign">HTML</button></foreignObject>
		</form>
		<svg>
			<form id="foreign-form-owner">
				<foreignObject><button id="html-button-in-foreign-form">HTML</button></foreignObject>
			</form>
		</svg>
		<form id="real-form-owner"></form>
		<svg><form id="foreign-explicit-owner"></form></svg>
		<button id="button-with-foreign-form-attribute" form="foreign-explicit-owner">No owner</button>
		<button id="button-with-real-form-attribute" form="real-form-owner">Real owner</button>
	</body></html>`))
	if err != nil { t.Fatal(err) }

	for _, selector := range []string{
		`#html-submitter-after-foreign:default`,
		`#button-with-real-form-attribute:default`,
	} {
		if got := findCSSMatch(doc.root, selector); got == nil {
			t.Errorf("findCSSMatch(%q) = nil, want HTML default submitter", selector)
		}
	}
	for _, selector := range []string{
		`#foreign-svg-submitter:default`,
		`#html-button-in-foreign-form:default`,
		`#button-with-foreign-form-attribute:default`,
	} {
		if got := findCSSMatch(doc.root, selector); got != nil {
			t.Errorf("findCSSMatch(%q) unexpectedly matched", selector)
		}
	}
}

func TestCSSRadioGroupStateIgnoresForeignNamespacePeers(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body>
		<input id="html-unowned-radio" type="radio" name="shared-group">
		<input id="html-required-unowned-radio" type="radio" name="required-group" required>
		<svg>
			<input id="foreign-checked-radio" type="radio" name="shared-group" checked></input>
			<input id="foreign-required-peer" type="radio" name="required-group" checked required></input>
		</svg>
	</body></html>`))
	if err != nil { t.Fatal(err) }

	for _, selector := range []string{
		`#html-unowned-radio:indeterminate`,
		`#html-required-unowned-radio:invalid`,
	} {
		if got := findCSSMatch(doc.root, selector); got == nil {
			t.Errorf("findCSSMatch(%q) = nil, want HTML radio group state", selector)
		}
	}
	for _, selector := range []string{
		`#html-unowned-radio:checked`,
		`#html-required-unowned-radio:valid`,
	} {
		if got := findCSSMatch(doc.root, selector); got != nil {
			t.Errorf("findCSSMatch(%q) unexpectedly matched", selector)
		}
	}
}
