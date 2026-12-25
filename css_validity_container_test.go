package goheadless

import (
	"math/big"
	"strings"
	"testing"

	xhtml "github.com/jilieryuyi/go-headless/internal/html5"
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
		`#unowned-empty:invalid`,
	} {
		if got := findCSSMatch(doc.root, selector); got == nil {
			t.Errorf("findCSSMatch(%q) = nil, want a match", selector)
		}
	}
	for _, selector := range []string{
		`#owner:invalid`,
		`#disabled-empty:valid`,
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

func TestCSSDatalistDescendantsAreBarredFromConstraintValidation(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body>
		<form id="owner">
			<datalist id="suggestions">
				<input id="datalist-required" required>
			</datalist>
			<input id="ordinary-required" required>
		</form>
	</body></html>`))
	if err != nil { t.Fatal(err) }

	for _, selector := range []string{
		`#datalist-required:not(:invalid)`,
		`#owner:invalid`,
		`#ordinary-required:invalid`,
	} {
		if got := findCSSMatch(doc.root, selector); got == nil {
			t.Errorf("findCSSMatch(%q) = nil, want a match", selector)
		}
	}
	for _, selector := range []string{
		`#datalist-required:valid`,
		`#datalist-required:invalid`,
		`#owner:valid`,
		`#readonly-text:valid`,
		`#readonly-text:invalid`,
		`#readonly-textarea:valid`,
		`#readonly-textarea:invalid`,
	} {
		if got := findCSSMatch(doc.root, selector); got != nil {
			t.Errorf("findCSSMatch(%q) unexpectedly matched", selector)
		}
	}
}

func TestCSSDatalistDescendantsDoNotInvalidateFieldset(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body>
		<fieldset id="owner">
			<datalist>
				<input id="datalist-required" required>
			</datalist>
			<input id="disabled-required" required disabled>
		</fieldset>
	</body></html>`))
	if err != nil { t.Fatal(err) }

	for _, selector := range []string{
		`#owner:valid`,
		`#datalist-required:not(:invalid)`,
	} {
		if got := findCSSMatch(doc.root, selector); got == nil {
			t.Errorf("findCSSMatch(%q) = nil, want a match", selector)
		}
	}
	for _, selector := range []string{
		`#owner:invalid`,
		`#datalist-required:valid`,
		`#datalist-required:invalid`,
	} {
		if got := findCSSMatch(doc.root, selector); got != nil {
			t.Errorf("findCSSMatch(%q) unexpectedly matched", selector)
		}
	}
}

func TestCSSNestedFieldsetValidityAggregatesDescendantControls(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body>
		<fieldset id="outer">
			<fieldset id="inner">
				<input id="invalid-control" required>
			</fieldset>
		</fieldset>
		<fieldset id="empty"></fieldset>
		<fieldset id="barred-only">
			<input id="readonly-control" type="text" readonly required>
			<input id="hidden-control" type="hidden" required>
		</fieldset>
	</body></html>`))
	if err != nil { t.Fatal(err) }

	for _, selector := range []string{
		`#outer:invalid`,
		`#inner:invalid`,
		`#empty:valid`,
		`#barred-only:valid`,
		`#invalid-control:invalid`,
	} {
		if got := findCSSMatch(doc.root, selector); got == nil {
			t.Errorf("findCSSMatch(%q) = nil, want a match", selector)
		}
	}
	for _, selector := range []string{
		`#outer:valid`,
		`#inner:valid`,
		`#empty:invalid`,
		`#barred-only:invalid`,
		`#readonly-control:valid`,
		`#readonly-control:invalid`,
		`#hidden-control:valid`,
		`#hidden-control:invalid`,
	} {
		if got := findCSSMatch(doc.root, selector); got != nil {
			t.Errorf("findCSSMatch(%q) unexpectedly matched", selector)
		}
	}
}

func TestCSSFormAggregateValidityIncludesRequiredRadioGroupState(t *testing.T) {
 doc, err := parseDocument(strings.NewReader(`<html><body>
  <form id="required-form">
   <input type="radio" name="choice" id="required-member" required>
   <input type="radio" name="choice" id="peer-member">
  </form>
  <form id="other-form">
   <input type="radio" name="choice" id="other-checked" checked>
  </form>
 </body></html>`))
 if err != nil { t.Fatal(err) }

 for _, selector := range []string{
  `#required-form:invalid`,
  `#required-member:invalid`,
  `#peer-member:invalid`,
  `#other-form:valid`,
 } {
  if got := findCSSMatch(doc.root, selector); got == nil {
   t.Errorf("findCSSMatch(%q) = nil, want a match", selector)
  }
 }
 for _, selector := range []string{
  `#required-form:valid`,
  `#other-form:invalid`,
 } {
  if got := findCSSMatch(doc.root, selector); got != nil {
   t.Errorf("findCSSMatch(%q) unexpectedly matched", selector)
  }
 }
}

func TestCSSFormAggregateValidityAcceptsCheckedRadioGroupMember(t *testing.T) {
 doc, err := parseDocument(strings.NewReader(`<html><body>
  <form id="owner">
   <input type="radio" name="choice" id="required-member" required>
   <input type="radio" name="choice" id="checked-member" checked>
   <input type="radio" name="choice" id="peer-member">
  </form>
 </body></html>`))
 if err != nil { t.Fatal(err) }

 for _, selector := range []string{
  `#owner:valid`,
  `#required-member:valid`,
  `#checked-member:valid`,
  `#peer-member:valid`,
 } {
  if got := findCSSMatch(doc.root, selector); got == nil {
   t.Errorf("findCSSMatch(%q) = nil, want a match", selector)
  }
 }
 for _, selector := range []string{
  `#owner:invalid`,
  `#required-member:invalid`,
  `#peer-member:invalid`,
 } {
  if got := findCSSMatch(doc.root, selector); got != nil {
   t.Errorf("findCSSMatch(%q) unexpectedly matched", selector)
  }
 }
}

func TestCSSFormAggregateValidityRespectsExternalRadioFormOwners(t *testing.T) {
 doc, err := parseDocument(strings.NewReader(`<html><body>
  <form id="owner"></form>
  <form id="other"></form>
  <input type="radio" name="shared" form="owner" id="owner-required" required>
  <input type="radio" name="shared" form="owner" id="owner-checked" checked>
  <input type="radio" name="shared" form="other" id="other-required" required>
 </body></html>`))
 if err != nil { t.Fatal(err) }

 for _, selector := range []string{
  `#owner:valid`,
  `#owner-required:valid`,
  `#owner-checked:valid`,
  `#other:invalid`,
  `#other-required:invalid`,
 } {
  if got := findCSSMatch(doc.root, selector); got == nil {
   t.Errorf("findCSSMatch(%q) = nil, want a match", selector)
  }
 }
 for _, selector := range []string{
  `#owner:invalid`,
  `#other:valid`,
 } {
  if got := findCSSMatch(doc.root, selector); got != nil {
   t.Errorf("findCSSMatch(%q) unexpectedly matched", selector)
  }
 }
}

func TestCSSFormAggregateValidityIncludesNumericRangeConstraints(t *testing.T) {
 doc, err := parseDocument(strings.NewReader(`<html><body>
  <form id="out-of-range">
   <input type="number" id="too-large" min="1" max="5" value="6">
  </form>
  <form id="in-range">
   <input type="number" id="within-range" min="1" max="5" value="3">
  </form>
 </body></html>`))
 if err != nil { t.Fatal(err) }

 for _, selector := range []string{
  `#out-of-range:invalid`,
  `#too-large:invalid`,
  `#in-range:valid`,
  `#within-range:valid`,
 } {
  if got := findCSSMatch(doc.root, selector); got == nil {
   t.Errorf("findCSSMatch(%q) = nil, want a match", selector)
  }
 }
 for _, selector := range []string{
  `#out-of-range:valid`,
  `#in-range:invalid`,
 } {
  if got := findCSSMatch(doc.root, selector); got != nil {
   t.Errorf("findCSSMatch(%q) unexpectedly matched", selector)
  }
 }
}

func TestCSSFormAggregateValidityIgnoresDisabledOutOfRangeControls(t *testing.T) {
 doc, err := parseDocument(strings.NewReader(`<html><body>
  <form id="owner">
   <input type="number" id="disabled-range" min="1" max="5" value="6" disabled>
  </form>
 </body></html>`))
 if err != nil { t.Fatal(err) }

 for _, selector := range []string{
  `#owner:valid`,
  `#disabled-range:disabled`,
 } {
  if got := findCSSMatch(doc.root, selector); got == nil {
   t.Errorf("findCSSMatch(%q) = nil, want a match", selector)
  }
 }
 for _, selector := range []string{
  `#owner:invalid`,
  `#disabled-range:invalid`,
 } {
  if got := findCSSMatch(doc.root, selector); got != nil {
   t.Errorf("findCSSMatch(%q) unexpectedly matched", selector)
  }
 }
}

func TestCSSNestedFieldsetAggregateValidityIncludesRangeFailures(t *testing.T) {
 doc, err := parseDocument(strings.NewReader(`<html><body>
  <fieldset id="outer">
   <fieldset id="inner">
    <input type="number" id="nested-too-large" min="1" max="5" value="6">
   </fieldset>
  </fieldset>
 </body></html>`))
 if err != nil { t.Fatal(err) }

 for _, selector := range []string{
  `#outer:invalid`,
  `#inner:invalid`,
  `#nested-too-large:invalid`,
 } {
  if got := findCSSMatch(doc.root, selector); got == nil {
   t.Errorf("findCSSMatch(%q) = nil, want a match", selector)
  }
 }
 for _, selector := range []string{
  `#outer:valid`,
  `#inner:valid`,
 } {
  if got := findCSSMatch(doc.root, selector); got != nil {
   t.Errorf("findCSSMatch(%q) unexpectedly matched", selector)
  }
 }
}

func TestCSSFieldsetAggregateValidityRespectsDisabledLegendCandidates(t *testing.T) {
 doc, err := parseDocument(strings.NewReader(`<html><body>
  <fieldset id="disabled-only" disabled>
   <input type="number" id="disabled-range" min="1" max="5" value="6">
  </fieldset>
  <fieldset id="disabled-with-legend" disabled>
   <legend>
    <input type="number" id="legend-range" min="1" max="5" value="6">
   </legend>
   <input type="number" id="also-disabled-range" min="1" max="5" value="6">
  </fieldset>
 </body></html>`))
 if err != nil { t.Fatal(err) }

 for _, selector := range []string{
  `#disabled-only:valid`,
  `#disabled-with-legend:invalid`,
  `#legend-range:invalid`,
 } {
  if got := findCSSMatch(doc.root, selector); got == nil {
   t.Errorf("findCSSMatch(%q) = nil, want a match", selector)
  }
 }
 for _, selector := range []string{
  `#disabled-only:invalid`,
  `#disabled-range:valid`,
  `#disabled-range:invalid`,
  `#disabled-with-legend:valid`,
  `#also-disabled-range:valid`,
  `#also-disabled-range:invalid`,
 } {
  if got := findCSSMatch(doc.root, selector); got != nil {
   t.Errorf("findCSSMatch(%q) unexpectedly matched", selector)
  }
 }
}

func TestCSSNumericInputStepMismatchValidity(t *testing.T) {
 doc, err := parseDocument(strings.NewReader(`<html><body>
  <input type="number" id="number-mismatch" min="0" step="2" value="3">
  <input type="number" id="number-aligned" min="0" step="2" value="4">
  <input type="number" id="min-step-base-aligned" min="1" step="2" value="3">
  <input type="number" id="min-step-base-mismatch" min="1" step="2" value="4">
  <input type="number" id="value-step-base" step="2" value="3">
  <input type="number" id="step-any" min="0" step="any" value="3">
  <input type="number" id="invalid-step-default" min="0" step="0" value="3.5">
  <input type="number" id="default-step" min="0" value="3.5">
  <input type="range" id="range-mismatch" min="0" step="2" value="3">
 </body></html>`))
 if err != nil { t.Fatal(err) }

 for _, selector := range []string{
  `#number-mismatch:invalid`,
  `#min-step-base-mismatch:invalid`,
  `#invalid-step-default:invalid`,
  `#default-step:invalid`,
 } {
  if got := findCSSMatch(doc.root, selector); got == nil {
   t.Errorf("findCSSMatch(%q) = nil, want a match", selector)
  }
 }
 for _, selector := range []string{
  `#number-aligned:valid`,
  `#min-step-base-aligned:valid`,
  `#value-step-base:valid`,
  `#step-any:valid`,
  `#range-mismatch:valid`,
 } {
  if got := findCSSMatch(doc.root, selector); got == nil {
   t.Errorf("findCSSMatch(%q) = nil, want a match", selector)
  }
 }
}

func TestCSSNumericStepMismatchContributesToAggregateValidity(t *testing.T) {
 doc, err := parseDocument(strings.NewReader(`<html><body>
  <form id="step-form">
   <input type="number" id="form-step-mismatch" min="0" step="2" value="3">
  </form>
  <fieldset id="step-fieldset">
   <input type="number" id="fieldset-step-mismatch" min="0" step="2" value="3">
  </fieldset>
  <form id="step-any-form">
   <input type="number" id="form-step-any" min="0" step="any" value="3">
  </form>
 </body></html>`))
 if err != nil { t.Fatal(err) }

 for _, selector := range []string{
  `#step-form:invalid`,
  `#form-step-mismatch:invalid`,
  `#step-fieldset:invalid`,
  `#fieldset-step-mismatch:invalid`,
  `#step-any-form:valid`,
 } {
  if got := findCSSMatch(doc.root, selector); got == nil {
   t.Errorf("findCSSMatch(%q) = nil, want a match", selector)
  }
 }
 for _, selector := range []string{
  `#step-form:valid`,
  `#step-fieldset:valid`,
  `#step-any-form:invalid`,
 } {
  if got := findCSSMatch(doc.root, selector); got != nil {
   t.Errorf("findCSSMatch(%q) unexpectedly matched", selector)
  }
 }
}

func TestCSSMultipleEmailInputValidity(t *testing.T) {
 doc, err := parseDocument(strings.NewReader(`<html><body>
  <input type="email" multiple id="valid-list" value="alice@example.com,bob@example.org">
  <input type="email" multiple id="whitespace-list" value=" alice@example.com ,  bob@example.org ">
  <input type="email" multiple id="empty-member" value="alice@example.com,">
  <input type="email" multiple id="malformed-member" value="alice@example.com,bob@@example.org">
  <input type="email" id="single-valid" value="alice@example.com">
  <input type="email" id="single-comma-list" value="alice@example.com,bob@example.org">
 </body></html>`))
 if err != nil { t.Fatal(err) }

 for _, selector := range []string{
  `#valid-list:valid`,
  `#whitespace-list:valid`,
  `#single-valid:valid`,
  `#empty-member:invalid`,
  `#malformed-member:invalid`,
  `#single-comma-list:invalid`,
 } {
  if got := findCSSMatch(doc.root, selector); got == nil {
   t.Errorf("findCSSMatch(%q) = nil, want a match", selector)
  }
 }
 for _, selector := range []string{
  `#valid-list:invalid`,
  `#whitespace-list:invalid`,
  `#single-valid:invalid`,
  `#empty-member:valid`,
  `#malformed-member:valid`,
  `#single-comma-list:valid`,
 } {
  if got := findCSSMatch(doc.root, selector); got != nil {
   t.Errorf("findCSSMatch(%q) unexpectedly matched", selector)
  }
 }
}

func TestCSSMultipleEmailValidityContributesToFormAggregate(t *testing.T) {
 doc, err := parseDocument(strings.NewReader(`<html><body>
  <form id="invalid-email-form">
   <input type="email" multiple id="invalid-email-list" value="alice@example.com,not-an-email">
  </form>
  <form id="valid-email-form">
   <input type="email" multiple id="valid-email-list" value="alice@example.com, bob@example.org">
  </form>
 </body></html>`))
 if err != nil { t.Fatal(err) }

 for _, selector := range []string{
  `#invalid-email-form:invalid`,
  `#invalid-email-list:invalid`,
  `#valid-email-form:valid`,
  `#valid-email-list:valid`,
 } {
  if got := findCSSMatch(doc.root, selector); got == nil {
   t.Errorf("findCSSMatch(%q) = nil, want a match", selector)
  }
 }
 for _, selector := range []string{
  `#invalid-email-form:valid`,
  `#valid-email-form:invalid`,
 } {
  if got := findCSSMatch(doc.root, selector); got != nil {
   t.Errorf("findCSSMatch(%q) unexpectedly matched", selector)
  }
 }
}

func TestCSSURLInputValidity(t *testing.T) {
 doc, err := parseDocument(strings.NewReader(`<html><body>
  <input type="url" id="valid-https" value="https://example.com/path">
  <input type="url" id="valid-custom" value="web+demo://example.test/path">
  <input type="url" id="valid-opaque" value="mailto:alice@example.com">
  <input type="url" id="missing-scheme" value="example.com/path">
  <input type="url" id="missing-host" value="https:///path">
  <input type="url" id="whitespace" value="https://example.com/a b">
  <input type="url" id="bad-escape" value="https://example.com/%zz">
 </body></html>`))
 if err != nil { t.Fatal(err) }
 if !isCSSValidURL("https://example.com/path") {
  t.Fatal("isCSSValidURL rejected a well-formed HTTPS URL")
 }
 validNode := findCSSMatch(doc.root, "#valid-https")
 if validNode == nil || !isCSSStaticallyValidControl(validNode) {
  t.Fatalf("static validity rejected HTTPS control: node=%v", validNode != nil)
 }

 for _, selector := range []string{
  `#valid-https:valid`,
  `#valid-custom:valid`,
  `#valid-opaque:valid`,
  `#missing-scheme:invalid`,
  `#missing-host:invalid`,
  `#whitespace:invalid`,
  `#bad-escape:invalid`,
 } {
  if got := findCSSMatch(doc.root, selector); got == nil {
   t.Errorf("findCSSMatch(%q) = nil, want a match", selector)
  }
 }
 for _, selector := range []string{
  `#valid-https:invalid`,
  `#valid-custom:invalid`,
  `#valid-opaque:invalid`,
  `#missing-scheme:valid`,
  `#missing-host:valid`,
  `#whitespace:valid`,
  `#bad-escape:valid`,
 } {
  if got := findCSSMatch(doc.root, selector); got != nil {
   t.Errorf("findCSSMatch(%q) unexpectedly matched", selector)
  }
 }
}

func TestCSSURLInputValidityContributesToFormAggregate(t *testing.T) {
 doc, err := parseDocument(strings.NewReader(`<html><body>
  <form id="invalid-url-form">
   <input type="url" id="invalid-url" value="https:///missing-host">
  </form>
  <form id="valid-url-form">
   <input type="url" id="valid-url" value="https://example.com">
  </form>
 </body></html>`))
 if err != nil { t.Fatal(err) }

 for _, selector := range []string{
  `#invalid-url-form:invalid`,
  `#invalid-url:invalid`,
  `#valid-url-form:valid`,
  `#valid-url:valid`,
 } {
  if got := findCSSMatch(doc.root, selector); got == nil {
   t.Errorf("findCSSMatch(%q) = nil, want a match", selector)
  }
 }
}

func TestCSSRequiredApplicabilityExcludesRangeAndColorInputs(t *testing.T) {
 doc, err := parseDocument(strings.NewReader(`<html><body>
  <input type="range" id="range-required" required>
  <input type="color" id="color-required" required>
  <input type="number" id="number-required" required>
  <input type="checkbox" id="checkbox-required" required>
  <input type="radio" id="radio-required" name="choice" required>
 </body></html>`))
 if err != nil { t.Fatal(err) }

 for _, selector := range []string{
  `#range-required:valid`,
  `#color-required:valid`,
  `#number-required:required`,
  `#number-required:invalid`,
  `#checkbox-required:required`,
  `#checkbox-required:invalid`,
  `#radio-required:required`,
  `#radio-required:invalid`,
 } {
  if got := findCSSMatch(doc.root, selector); got == nil {
   t.Errorf("findCSSMatch(%q) = nil, want a match", selector)
  }
 }
 for _, selector := range []string{
  `#range-required:required`,
  `#color-required:required`,
  `#range-required:optional`,
  `#color-required:optional`,
  `#range-required:invalid`,
  `#color-required:invalid`,
  `#number-required:optional`,
  `#checkbox-required:optional`,
  `#radio-required:optional`,
 } {
  if got := findCSSMatch(doc.root, selector); got != nil {
   t.Errorf("findCSSMatch(%q) unexpectedly matched", selector)
  }
 }
}

func TestCSSReadonlyDateAndNumberInputsAreBarredFromValidity(t *testing.T) {
 doc, err := parseDocument(strings.NewReader(`<html><body>
  <input id="date-readonly" type="date" readonly required>
  <input id="number-readonly" type="number" readonly required>
  <input id="date-editable" type="date" required>
  <input id="number-editable" type="number" required>
  <input id="range-readonly-attribute" type="range" readonly>
  <input id="color-readonly" type="color" readonly required>
  <input id="checkbox-readonly" type="checkbox" readonly required>
 </body></html>`))
 if err != nil { t.Fatal(err) }

 for _, id := range []string{"date-readonly", "number-readonly"} {
  node := findCSSMatch(doc.root, "#"+id)
  if node == nil { t.Fatalf("missing control %q", id) }
  if isCSSConstraintValidationCandidate(node) {
   t.Errorf("%s unexpectedly participates in constraint validation", id)
  }
 }
 for _, id := range []string{"date-editable", "number-editable", "range-readonly-attribute", "color-readonly", "checkbox-readonly"} {
  node := findCSSMatch(doc.root, "#"+id)
  if node == nil { t.Fatalf("missing control %q", id) }
  if !isCSSConstraintValidationCandidate(node) {
   t.Errorf("%s unexpectedly barred from constraint validation", id)
  }
 }
 for _, selector := range []string{
  "#range-readonly-attribute:valid",
  "#color-readonly:valid",
  "#checkbox-readonly:invalid",
 } {
  if got := findCSSMatch(doc.root, selector); got == nil {
   t.Errorf("findCSSMatch(%q) = nil, want a match", selector)
  }
 }
}

func TestCSSRangeStepMismatchUsesNearestAllowedValue(t *testing.T) {
 doc, err := parseDocument(strings.NewReader(`<html><body>
  <input id="range-midpoint-tie" type="range" min="0" max="100" step="20" value="50">
  <input id="range-small-tie" type="range" min="0" max="10" step="2" value="3">
  <input id="range-only-step" type="range" min="0" max="5" step="10" value="3">
  <input id="range-any" type="range" min="0" max="10" step="any" value="3">
  <input id="range-no-step-in-bounds" type="range" max="100" step="10000" value="-1000">
  <input id="number-mismatch" type="number" min="0" max="10" step="2" value="3">
 </body></html>`))
 if err != nil { t.Fatal(err) }

 for _, selector := range []string{
  `#range-midpoint-tie:valid`,
  `#range-small-tie:valid`,
  `#range-only-step:valid`,
  `#range-any:valid`,
  `#range-no-step-in-bounds:invalid`,
  `#number-mismatch:invalid`,
 } {
  if got := findCSSMatch(doc.root, selector); got == nil {
   t.Errorf("findCSSMatch(%q) = nil, want a match", selector)
  }
 }
 for _, selector := range []string{
  `#range-midpoint-tie:invalid`,
  `#range-small-tie:invalid`,
  `#range-only-step:invalid`,
  `#range-any:invalid`,
  `#range-no-step-in-bounds:valid`,
  `#number-mismatch:valid`,
  `#range-mismatch:not(:invalid)`,
 } {
  if got := findCSSMatch(doc.root, selector); got != nil {
   t.Errorf("findCSSMatch(%q) unexpectedly matched", selector)
  }
 }

 cases := []struct {
  name string
  value, base, step, min, max *big.Rat
  want string
 }{
  {"midpoint tie rounds upward", big.NewRat(50,1), big.NewRat(0,1), big.NewRat(20,1), big.NewRat(0,1), big.NewRat(100,1), "60"},
  {"small tie rounds upward", big.NewRat(3,1), big.NewRat(0,1), big.NewRat(2,1), big.NewRat(0,1), big.NewRat(10,1), "4"},
  {"clamps to upper step", big.NewRat(99,1), big.NewRat(0,1), big.NewRat(20,1), big.NewRat(0,1), big.NewRat(100,1), "100"},
 }
 for _, tc := range cases {
  t.Run(tc.name, func(t *testing.T) {
   got, ok := nearestCSSRangeStepValue(tc.value, tc.base, tc.step, tc.min, tc.max)
   if !ok { t.Fatal("nearestCSSRangeStepValue returned no candidate") }
   if got.RatString() != tc.want { t.Fatalf("nearest value = %s, want %s", got.RatString(), tc.want) }
  })
 }
}

func TestCSSHTMLFloatingPointParserUsesHTMLGrammar(t *testing.T) {
 valid := []string{"0", "-1", "1.25", ".5", "1.", "1e3", "-1.25E-3", " \t2.5\n"}
 for _, value := range valid {
  if _, ok := parseCSSHTMLFloatingPointRat(value); !ok {
   t.Errorf("parseCSSHTMLFloatingPointRat(%q) rejected valid HTML number", value)
  }
 }
 invalid := []string{"", "+1", "NaN", "Inf", "-Infinity", "0x1p2", "1e", "--1", ".", "1.2.3"}
 for _, value := range invalid {
  if _, ok := parseCSSHTMLFloatingPointRat(value); ok {
   t.Errorf("parseCSSHTMLFloatingPointRat(%q) accepted invalid HTML number", value)
  }
 }
 if _, ok := parseCSSHTMLFloatingPoint("1e9999"); ok {
  t.Error("parseCSSHTMLFloatingPoint accepted a value that overflows float64")
 }
}

func TestCSSNumericRangePseudoClassesRejectNonHTMLNumberTokens(t *testing.T) {
 doc, err := parseDocument(strings.NewReader(`<html><body>
  <input id="number-nan" type="number" min="0" max="10" value="NaN">
  <input id="number-inf" type="number" min="0" max="10" value="Inf">
  <input id="number-hex" type="number" min="0" max="10" value="0x1p2">
  <input id="number-leading-plus" type="number" min="0" max="10" value="+5">
  <input id="number-exponent" type="number" min="0" max="10" value="1e1">
  <input id="number-step-leading-plus" type="number" min="0" step="+2" value="3">
  <input id="number-step-hex" type="number" min="0" step="0x1p1" value="3">
  <input id="range-invalid-value" type="range" min="0" max="10" value="NaN">
  <input id="range-invalid-min" type="range" min="NaN" max="10" value="5">
 </body></html>`))
 if err != nil { t.Fatal(err) }

 for _, id := range []string{"number-nan", "number-inf", "number-hex", "number-leading-plus"} {
  for _, suffix := range []string{":in-range", ":out-of-range"} {
   selector := "#"+id+suffix
   if got := findCSSMatch(doc.root, selector); got != nil {
    t.Errorf("findCSSMatch(%q) unexpectedly matched", selector)
   }
  }
 }
 for _, selector := range []string{
  `#number-exponent:in-range`,
  `#number-step-leading-plus:valid`,
  `#number-step-hex:valid`,
  `#range-invalid-value:in-range`,
  `#range-invalid-min:in-range`,
 } {
  if got := findCSSMatch(doc.root, selector); got == nil {
   t.Errorf("findCSSMatch(%q) = nil, want a match", selector)
  }
 }
}

func TestCSSNumberRangePseudoClassesRequireValidBounds(t *testing.T) {
 doc, err := parseDocument(strings.NewReader(`<html><body>
  <input id="number-no-bounds" type="number" value="5">
  <input id="number-invalid-min" type="number" min="NaN" value="5">
  <input id="number-invalid-max" type="number" max="0x1p2" value="5">
  <input id="number-invalid-both" type="number" min="NaN" max="Inf" value="5">
  <input id="number-valid-max" type="number" min="NaN" max="10" value="5">
  <input id="number-valid-min" type="number" min="0" max="Inf" value="5">
  <input id="number-over-valid-max" type="number" min="NaN" max="4" value="5">
  <input id="range-default-bounds" type="range" value="50">
 </body></html>`))
 if err != nil { t.Fatal(err) }

 for _, id := range []string{
  "number-no-bounds", "number-invalid-min", "number-invalid-max", "number-invalid-both",
 } {
  for _, suffix := range []string{":in-range", ":out-of-range"} {
   selector := "#"+id+suffix
   if got := findCSSMatch(doc.root, selector); got != nil {
    t.Errorf("findCSSMatch(%q) unexpectedly matched", selector)
   }
  }
 }
 for _, selector := range []string{
  `#number-valid-max:in-range`,
  `#number-valid-min:in-range`,
  `#number-over-valid-max:out-of-range`,
  `#range-default-bounds:in-range`,
 } {
  if got := findCSSMatch(doc.root, selector); got == nil {
   t.Errorf("findCSSMatch(%q) = nil, want a match", selector)
  }
 }
}

func TestCSSValidityPseudoClassesExcludeAllBarredControls(t *testing.T) {
 doc, err := parseDocument(strings.NewReader(`<html><body>
  <input id="readonly-required" readonly required>
  <input id="hidden-required" type="hidden" required>
  <input id="button-required" type="button" required>
  <input id="enabled-no-constraints">
  <input id="range-readonly-attribute" type="range" readonly>
 </body></html>`))
 if err != nil { t.Fatal(err) }

 for _, selector := range []string{
  `#enabled-no-constraints:valid`,
  `#range-readonly-attribute:valid`,
 } {
  if got := findCSSMatch(doc.root, selector); got == nil {
   t.Errorf("findCSSMatch(%q) = nil, want a match", selector)
  }
 }
 for _, id := range []string{"readonly-required", "hidden-required", "button-required"} {
  for _, suffix := range []string{":valid", ":invalid"} {
   selector := "#"+id+suffix
   if got := findCSSMatch(doc.root, selector); got != nil {
    t.Errorf("findCSSMatch(%q) unexpectedly matched", selector)
   }
  }
 }
}

func TestCSSRequiredOptionalAreIndependentOfValidityCandidacy(t *testing.T) {
 doc, err := parseDocument(strings.NewReader(`<html><body>
  <input id="readonly-required" type="text" readonly required>
  <input id="disabled-required" type="email" disabled required>
  <input id="readonly-optional" type="number" readonly>
  <input id="disabled-optional" type="checkbox" disabled>
  <input id="range-required" type="range" required>
  <input id="color-required" type="color" required>
  <input id="hidden-required" type="hidden" required>
  <input id="button-required" type="button" required>
  <textarea id="textarea-required" readonly required></textarea>
  <select id="select-optional" disabled><option>one</option></select>
 </body></html>`))
 if err != nil { t.Fatal(err) }

 for _, selector := range []string{
  `#readonly-required:required`,
  `#disabled-required:required`,
  `#readonly-optional:optional`,
  `#disabled-optional:optional`,
  `#textarea-required:required`,
  `#select-optional:optional`,
 } {
  if got := findCSSMatch(doc.root, selector); got == nil {
   t.Errorf("findCSSMatch(%q) = nil, want a match", selector)
  }
 }
 for _, selector := range []string{
  `#readonly-required:optional`,
  `#disabled-required:optional`,
  `#readonly-optional:required`,
  `#disabled-optional:required`,
  `#range-required:required`,
  `#range-required:optional`,
  `#color-required:required`,
  `#color-required:optional`,
  `#hidden-required:required`,
  `#hidden-required:optional`,
  `#button-required:required`,
  `#button-required:optional`,
 } {
  if got := findCSSMatch(doc.root, selector); got != nil {
   t.Errorf("findCSSMatch(%q) unexpectedly matched", selector)
  }
 }
 for _, id := range []string{"readonly-required", "disabled-required"} {
  for _, suffix := range []string{":valid", ":invalid"} {
   selector := "#"+id+suffix
   if got := findCSSMatch(doc.root, selector); got != nil {
    t.Errorf("findCSSMatch(%q) unexpectedly matched", selector)
   }
  }
 }
}

func TestCSSDisabledOptionAndOptgroupStateIsIndependentOfSelect(t *testing.T) {
 doc, err := parseDocument(strings.NewReader(`<html><body>
  <select id="disabled-select" disabled>
   <optgroup id="group-in-disabled-select"><option id="option-in-disabled-select">one</option></optgroup>
  </select>
  <select id="enabled-select">
   <optgroup id="enabled-group"><option id="enabled-option">two</option></optgroup>
   <optgroup id="disabled-group" disabled><option id="disabled-group-option">three</option></optgroup>
   <option id="disabled-option" disabled>four</option>
  </select>
  <fieldset disabled>
   <select id="fieldset-disabled-select">
    <optgroup id="fieldset-disabled-group"><option id="fieldset-disabled-option">five</option></optgroup>
   </select>
  </fieldset>
 </body></html>`))
 if err != nil { t.Fatal(err) }

 for _, selector := range []string{
  `#disabled-select:disabled`,
  `#group-in-disabled-select:enabled`,
  `#option-in-disabled-select:enabled`,
  `#disabled-group:disabled`,
  `#disabled-group-option:disabled`,
  `#disabled-option:disabled`,
  `#fieldset-disabled-select:disabled`,
  `#fieldset-disabled-group:enabled`,
  `#fieldset-disabled-option:enabled`,
  `#enabled-select:enabled`,
  `#enabled-group:enabled`,
  `#enabled-option:enabled`,
 } {
  if got := findCSSMatch(doc.root, selector); got == nil {
   t.Errorf("findCSSMatch(%q) = nil, want a match", selector)
  }
 }
 for _, selector := range []string{
  `#disabled-select:enabled`,
  `#group-in-disabled-select:disabled`,
  `#option-in-disabled-select:disabled`,
  `#disabled-group:enabled`,
  `#disabled-group-option:enabled`,
  `#disabled-option:enabled`,
  `#fieldset-disabled-select:enabled`,
  `#fieldset-disabled-group:disabled`,
  `#fieldset-disabled-option:disabled`,
  `#enabled-select:disabled`,
  `#enabled-group:disabled`,
  `#enabled-option:disabled`,
 } {
  if got := findCSSMatch(doc.root, selector); got != nil {
   t.Errorf("findCSSMatch(%q) unexpectedly matched", selector)
  }
 }
}

func TestCSSDisabledPseudoClassApplicabilityAndFieldsetLegendBoundary(t *testing.T) {
 doc, err := parseDocument(strings.NewReader(`<html><body>
  <button id="enabled-button"></button>
  <button id="disabled-button" disabled></button>
  <input id="enabled-input">
  <input id="disabled-input" disabled>
  <textarea id="enabled-textarea"></textarea>
  <textarea id="disabled-textarea" disabled></textarea>
  <select id="enabled-select"><option>one</option></select>
  <select id="disabled-select" disabled><option>two</option></select>
  <fieldset id="enabled-fieldset"></fieldset>
  <fieldset id="disabled-fieldset" disabled>
   <legend><input id="first-legend-input"></legend>
   <input id="fieldset-descendant">
   <fieldset id="nested-enabled-fieldset"><input id="nested-fieldset-control"></fieldset>
  </fieldset>
  <div id="ordinary"></div>
  <a id="anchor"></a>
  <form id="form"></form>
 </body></html>`))
 if err != nil { t.Fatal(err) }

 for _, selector := range []string{
  "#enabled-button:enabled", "#disabled-button:disabled",
  "#enabled-input:enabled", "#disabled-input:disabled",
  "#enabled-textarea:enabled", "#disabled-textarea:disabled",
  "#enabled-select:enabled", "#disabled-select:disabled",
  "#enabled-fieldset:enabled", "#disabled-fieldset:disabled",
  "#first-legend-input:enabled", "#fieldset-descendant:disabled",
  "#nested-enabled-fieldset:enabled", "#nested-fieldset-control:disabled",
 } {
  if got := findCSSMatch(doc.root, selector); got == nil {
   t.Errorf("findCSSMatch(%q) = nil, want a match", selector)
  }
 }
 for _, selector := range []string{
  "#enabled-button:disabled", "#disabled-button:enabled",
  "#enabled-input:disabled", "#disabled-input:enabled",
  "#enabled-textarea:disabled", "#disabled-textarea:enabled",
  "#enabled-select:disabled", "#disabled-select:enabled",
  "#enabled-fieldset:disabled", "#disabled-fieldset:enabled",
  "#first-legend-input:disabled", "#fieldset-descendant:enabled",
  "#nested-enabled-fieldset:disabled", "#nested-fieldset-control:enabled",
  "#ordinary:enabled", "#ordinary:disabled",
  "#anchor:enabled", "#anchor:disabled",
  "#form:enabled", "#form:disabled",
 } {
  if got := findCSSMatch(doc.root, selector); got != nil {
   t.Errorf("findCSSMatch(%q) unexpectedly matched", selector)
  }
 }
}

func TestCSSFormAggregateValidityFollowsExplicitOwnerInsteadOfAncestor(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body>
		<form id="ancestor-form">
			<input id="reassigned-required" required form="explicit-owner">
			<input id="ancestor-valid" value="present">
		</form>
		<form id="explicit-owner"></form>
		<input id="external-required" required form="explicit-owner">
		<form id="unrelated-form">
			<input id="unrelated-valid" value="present">
		</form>
	</body></html>`))
	if err != nil {
		t.Fatal(err)
	}

	for _, selector := range []string{
		`#ancestor-form:valid`,
		`#ancestor-valid:valid`,
		`#explicit-owner:invalid`,
		`#reassigned-required:invalid`,
		`#external-required:invalid`,
		`#unrelated-form:valid`,
	} {
		if got := findCSSMatch(doc.root, selector); got == nil {
			t.Errorf("findCSSMatch(%q) = nil, want a match", selector)
		}
	}
	for _, selector := range []string{
		`#ancestor-form:invalid`,
		`#explicit-owner:valid`,
		`#unrelated-form:invalid`,
	} {
		if got := findCSSMatch(doc.root, selector); got != nil {
			t.Errorf("findCSSMatch(%q) unexpectedly matched", selector)
		}
	}
}


func TestCSSRangePseudoClassesExcludeDisabledAndReadonlyValidityBarriers(t *testing.T) {
 doc, err := parseDocument(strings.NewReader(`<html><body>
  <input id="disabled-in-range" type="number" disabled min="0" max="10" value="5">
  <input id="disabled-out-range" type="number" disabled min="0" max="10" value="11">
  <input id="readonly-in-range" type="number" readonly min="0" max="10" value="5">
  <input id="readonly-out-range" type="number" readonly min="0" max="10" value="-1">
 </body></html>`))
 if err != nil { t.Fatal(err) }

 for _, id := range []string{"disabled-in-range", "disabled-out-range", "readonly-in-range", "readonly-out-range"} {
  for _, suffix := range []string{":in-range", ":out-of-range", ":valid", ":invalid"} {
   selector := "#" + id + suffix
   if got := findCSSMatch(doc.root, selector); got != nil {
    t.Errorf("findCSSMatch(%q) unexpectedly matched", selector)
   }
  }
 }
}

func TestCSSRangePseudoClassesIncludeBoundsAndOneSidedLimits(t *testing.T) {
 doc, err := parseDocument(strings.NewReader(`<html><body>
  <input id="equal-bounds" type="number" min="5" max="5" value="5">
  <input id="min-equality" type="number" min="5" value="5">
  <input id="max-equality" type="number" max="5" value="5">
  <input id="below-min-only" type="number" min="5" value="4">
  <input id="above-max-only" type="number" max="5" value="6">
 </body></html>`))
 if err != nil { t.Fatal(err) }

 for _, selector := range []string{
  `#equal-bounds:in-range`,
  `#min-equality:in-range`,
  `#max-equality:in-range`,
  `#below-min-only:out-of-range`,
  `#above-max-only:out-of-range`,
 } {
  if got := findCSSMatch(doc.root, selector); got == nil {
   t.Errorf("findCSSMatch(%q) = nil, want a match", selector)
  }
 }
}


func TestCSSRangePseudoClassesApplyOnlyToNumberAndRangeInputs(t *testing.T) {
 doc, err := parseDocument(strings.NewReader(`<html><body>
  <input id="text" type="text" min="0" max="10" value="20">
  <input id="email" type="email" min="0" max="10" value="20">
  <input id="checkbox" type="checkbox" min="0" max="10" value="20">
  <input id="date" type="date" min="0" max="10" value="20">
  <input id="number-no-bounds" type="number" value="20">
  <input id="number-invalid-bounds" type="number" min="NaN" max="Inf" value="20">
  <input id="range-default" type="range">
 </body></html>`))
 if err != nil { t.Fatal(err) }

 for _, id := range []string{"text", "email", "checkbox", "date", "number-no-bounds", "number-invalid-bounds"} {
  for _, suffix := range []string{":in-range", ":out-of-range"} {
   selector := "#" + id + suffix
   if got := findCSSMatch(doc.root, selector); got != nil {
    t.Errorf("findCSSMatch(%q) unexpectedly matched", selector)
   }
  }
 }
 if got := findCSSMatch(doc.root, "#range-default:in-range"); got == nil {
  t.Error("findCSSMatch(\"#range-default:in-range\") = nil, want a match")
 }
}


func TestCSSRequiredSelectPlaceholderOptionBoundaries(t *testing.T) {
 doc, err := parseDocument(strings.NewReader(`<html><body>
  <form id="form">
   <select id="explicit-placeholder" required>
    <option value="" selected>Choose</option>
    <option value="ready">Ready</option>
   </select>
   <select id="implicit-placeholder" required>
    <option value="">Choose</option>
    <option value="ready">Ready</option>
   </select>
   <select id="empty-second-selected" required>
    <option value="ready">Ready</option>
    <option value="" selected>Empty later option</option>
   </select>
   <select id="placeholder-in-optgroup" required>
    <optgroup><option value="" selected>Grouped empty</option></optgroup>
    <option value="ready">Ready</option>
   </select>
   <select id="placeholder-size-two" required size="2">
    <option value="" selected>List empty option</option>
    <option value="ready">Ready</option>
   </select>
   <select id="placeholder-multiple" required multiple>
    <option value="" selected>Multiple empty option</option>
    <option value="ready">Ready</option>
   </select>
   <select id="disabled-default-placeholder" required>
    <option value="" disabled>Disabled first option</option>
    <option value="ready">Ready</option>
   </select>
  </form>
 </body></html>`))
 if err != nil { t.Fatal(err) }

 for _, selector := range []string{
  `#explicit-placeholder:invalid`,
  `#implicit-placeholder:invalid`,
  `#empty-second-selected:valid`,
  `#placeholder-in-optgroup:valid`,
  `#placeholder-size-two:valid`,
  `#placeholder-multiple:valid`,
  `#disabled-default-placeholder:valid`,
  `#form:invalid`,
 } {
  if got := findCSSMatch(doc.root, selector); got == nil {
   t.Errorf("findCSSMatch(%q) = nil, want a match", selector)
  }
 }
 for _, selector := range []string{
  `#explicit-placeholder:valid`,
  `#implicit-placeholder:valid`,
  `#empty-second-selected:invalid`,
  `#placeholder-in-optgroup:invalid`,
  `#placeholder-size-two:invalid`,
  `#placeholder-multiple:invalid`,
  `#disabled-default-placeholder:invalid`,
  `#form:valid`,
 } {
  if got := findCSSMatch(doc.root, selector); got != nil {
   t.Errorf("findCSSMatch(%q) unexpectedly matched", selector)
  }
 }
}

func TestCSSRequiredSelectExplicitSelectionAndMultipleEmptySelection(t *testing.T) {
 doc, err := parseDocument(strings.NewReader(`<html><body>
  <select id="last-selected-nonempty" required>
   <option value="" selected>First empty</option>
   <option value="ok" selected>Last nonempty</option>
  </select>
  <select id="multiple-no-selection" required multiple>
   <option value="">Empty</option>
   <option value="ok">Nonempty</option>
  </select>
  <select id="multiple-empty-selected" required multiple>
   <option value="" selected>Empty</option>
   <option value="ok">Nonempty</option>
  </select>
 </body></html>`))
 if err != nil { t.Fatal(err) }

 for _, selector := range []string{
  `#last-selected-nonempty:valid`,
  `#multiple-empty-selected:valid`,
  `#multiple-no-selection:invalid`,
 } {
  if got := findCSSMatch(doc.root, selector); got == nil {
   t.Errorf("findCSSMatch(%q) = nil, want a match", selector)
  }
 }
 for _, selector := range []string{
  `#last-selected-nonempty:invalid`,
  `#multiple-empty-selected:invalid`,
  `#multiple-no-selection:valid`,
 } {
  if got := findCSSMatch(doc.root, selector); got != nil {
   t.Errorf("findCSSMatch(%q) unexpectedly matched", selector)
  }
 }
}


func TestCSSRequiredOptionalApplicabilityAcrossInputTypeFallbacks(t *testing.T) {
 doc, err := parseDocument(strings.NewReader(`<html><body>
  <input id="missing-type-required" required>
  <input id="empty-type-required" type="" required>
  <input id="unknown-type-required" type="future-control" required>
  <input id="text-required" type="text" required>
  <input id="search-required" type="search" required>
  <input id="email-required" type="email" required>
  <input id="url-required" type="url" required>
  <input id="number-required" type="number" required>
  <input id="date-required" type="date" required>
  <input id="checkbox-required" type="checkbox" required>
  <input id="radio-required" type="radio" required>
  <input id="file-required" type="file" required>
  <input id="hidden-required" type="hidden" required>
  <input id="button-required" type="button" required>
  <input id="submit-required" type="submit" required>
  <input id="reset-required" type="reset" required>
  <input id="image-required" type="image" required>
  <input id="range-required" type="range" required>
  <input id="color-required" type="color" required>
  <input id="optional-text" type="text">
 </body></html>`))
 if err != nil { t.Fatal(err) }

 for _, id := range []string{
  "missing-type-required", "empty-type-required", "unknown-type-required",
  "text-required", "search-required", "email-required", "url-required",
  "number-required", "date-required", "checkbox-required", "radio-required",
  "file-required",
 } {
  if got := findCSSMatch(doc.root, "#"+id+":required"); got == nil {
   t.Errorf("#%s:required did not match", id)
  }
  if got := findCSSMatch(doc.root, "#"+id+":optional"); got != nil {
   t.Errorf("#%s:optional unexpectedly matched", id)
  }
 }
 for _, id := range []string{"hidden-required", "button-required", "submit-required", "reset-required", "image-required", "range-required", "color-required"} {
  if got := findCSSMatch(doc.root, "#"+id+":required"); got != nil {
   t.Errorf("#%s:required unexpectedly matched", id)
  }
  if got := findCSSMatch(doc.root, "#"+id+":optional"); got != nil {
   t.Errorf("#%s:optional unexpectedly matched", id)
  }
 }
 for _, selector := range []string{"#optional-text:optional"} {
  if got := findCSSMatch(doc.root, selector); got == nil {
   t.Errorf("%s did not match", selector)
  }
 }
}

func TestCSSRequiredOptionalTextareaSelectAndBarredValidityBoundaries(t *testing.T) {
 doc, err := parseDocument(strings.NewReader(`<html><body>
  <form id="owner">
   <textarea id="required-textarea" required></textarea>
   <textarea id="readonly-textarea" readonly required></textarea>
   <textarea id="disabled-textarea" disabled required></textarea>
   <select id="required-select" required><option value="">Choose</option></select>
   <select id="disabled-select" disabled required><option value="">Choose</option></select>
   <input id="disabled-empty" type="text" disabled required>
   <input id="readonly-empty" type="email" readonly required>
   <input id="eligible-empty" type="text" required>
  </form>
  <textarea id="optional-textarea"></textarea>
  <select id="optional-select"><option>Ready</option></select>
 </body></html>`))
 if err != nil { t.Fatal(err) }

 for _, selector := range []string{
  "#required-textarea:required", "#readonly-textarea:required",
  "#disabled-textarea:required", "#required-select:required",
  "#disabled-select:required", "#optional-textarea:optional",
  "#optional-select:optional",
 } {
  if got := findCSSMatch(doc.root, selector); got == nil {
   t.Errorf("findCSSMatch(%q) = nil, want a match", selector)
  }
 }
 for _, selector := range []string{
  "#required-textarea:optional", "#readonly-textarea:optional",
  "#disabled-textarea:optional", "#required-select:optional",
  "#disabled-select:optional", "#optional-textarea:required",
  "#optional-select:required",
 } {
  if got := findCSSMatch(doc.root, selector); got != nil {
   t.Errorf("findCSSMatch(%q) unexpectedly matched", selector)
  }
 }
 for _, selector := range []string{
  "#owner:invalid", "#required-textarea:invalid",
  "#required-select:invalid", "#eligible-empty:invalid",
 } {
  if got := findCSSMatch(doc.root, selector); got == nil {
   t.Errorf("findCSSMatch(%q) = nil, want a match", selector)
  }
 }
 for _, id := range []string{"readonly-textarea", "disabled-textarea", "disabled-select", "disabled-empty", "readonly-empty"} {
  for _, suffix := range []string{":valid", ":invalid"} {
   selector := "#"+id+suffix
   if got := findCSSMatch(doc.root, selector); got != nil {
    t.Errorf("findCSSMatch(%q) unexpectedly matched", selector)
   }
  }
 }
}


func TestCSSReadonlyTextareaIsBarredFromConstraintValidation(t *testing.T) {
 doc, err := parseDocument(strings.NewReader(`<html><body>
  <form id="owner">
   <textarea id="readonly-required" readonly required></textarea>
   <textarea id="editable-required" required></textarea>
  </form>
 </body></html>`))
 if err != nil { t.Fatal(err) }

 readonly := findCSSMatch(doc.root, "#readonly-required")
 if readonly == nil { t.Fatal("readonly textarea not found") }
 if isCSSConstraintValidationCandidate(readonly) {
  t.Fatal("readonly textarea unexpectedly participates in constraint validation")
 }
 for _, selector := range []string{
  "#readonly-required:required",
  "#editable-required:invalid",
  "#owner:invalid",
 } {
  if got := findCSSMatch(doc.root, selector); got == nil {
   t.Errorf("findCSSMatch(%q) = nil, want a match", selector)
  }
 }
 for _, selector := range []string{
  "#readonly-required:valid",
  "#readonly-required:invalid",
  "#editable-required:valid",
  "#owner:valid",
 } {
  if got := findCSSMatch(doc.root, selector); got != nil {
   t.Errorf("findCSSMatch(%q) unexpectedly matched", selector)
  }
 }
}


func TestCSSReadOnlyReadWriteInputTypeApplicability(t *testing.T) {
 doc, err := parseDocument(strings.NewReader(`<html><body>
  <input id="text" type="text">
  <input id="text-readonly" type="text" readonly>
  <input id="date" type="date">
  <input id="date-readonly" type="date" readonly>
  <input id="missing-type">
  <input id="empty-type" type="">
  <input id="unknown-type" type="future-widget">
  <input id="hidden" type="hidden">
  <input id="range" type="range">
  <input id="color" type="color">
  <input id="checkbox" type="checkbox">
  <input id="button" type="button">
  <input id="disabled" type="text" disabled>
  <textarea id="textarea"></textarea>
  <textarea id="textarea-readonly" readonly></textarea>
  <textarea id="textarea-disabled" disabled></textarea>
  <select id="select"><option>Choice</option></select>
  <div id="ordinary">Static content</div>
 </body></html>`))
 if err != nil { t.Fatal(err) }

 for _, id := range []string{"text", "date", "missing-type", "empty-type", "unknown-type", "textarea"} {
  if got := findCSSMatch(doc.root, "#"+id+":read-write"); got == nil {
   t.Errorf("#%s:read-write did not match", id)
  }
  if got := findCSSMatch(doc.root, "#"+id+":read-only"); got != nil {
   t.Errorf("#%s:read-only unexpectedly matched", id)
  }
 }
 for _, id := range []string{"text-readonly", "date-readonly", "hidden", "range", "color", "checkbox", "button", "disabled", "textarea-readonly", "textarea-disabled", "select", "ordinary"} {
  if got := findCSSMatch(doc.root, "#"+id+":read-only"); got == nil {
   t.Errorf("#%s:read-only did not match", id)
  }
  if got := findCSSMatch(doc.root, "#"+id+":read-write"); got != nil {
   t.Errorf("#%s:read-write unexpectedly matched", id)
  }
 }
}

func TestCSSReadOnlyReadWriteDisabledFieldsetLegendException(t *testing.T) {
 doc, err := parseDocument(strings.NewReader(`<html><body>
  <fieldset disabled>
   <legend><input id="first-legend-control" type="text"></legend>
   <input id="fieldset-control" type="text">
   <legend><input id="later-legend-control" type="text"></legend>
  </fieldset>
 </body></html>`))
 if err != nil { t.Fatal(err) }

 for _, selector := range []string{
  "#first-legend-control:read-write",
  "#fieldset-control:read-only",
  "#later-legend-control:read-only",
 } {
  if got := findCSSMatch(doc.root, selector); got == nil {
   t.Errorf("findCSSMatch(%q) = nil, want a match", selector)
  }
 }
 for _, selector := range []string{
  "#first-legend-control:read-only",
  "#fieldset-control:read-write",
  "#later-legend-control:read-write",
 } {
  if got := findCSSMatch(doc.root, selector); got != nil {
   t.Errorf("findCSSMatch(%q) unexpectedly matched", selector)
  }
 }
}

func TestCSSReadOnlyReadWriteContentEditableInheritance(t *testing.T) {
 doc, err := parseDocument(strings.NewReader(`<html><body>
  <div id="editable" contenteditable="true">
   <span id="editable-descendant">Text</span>
   <span id="invalid-inherits" contenteditable="invalid">Text</span>
   <span id="nested-readonly" contenteditable="false">
    <span id="readonly-descendant">Text</span>
    <span id="invalid-under-readonly" contenteditable="invalid">Text</span>
    <span id="nested-editable" contenteditable="plaintext-only">Text</span>
   </span>
  </div>
  <div id="empty-true" contenteditable=""></div>
  <div id="spaced-true" contenteditable=" TRUE "></div>
  <div id="case-insensitive-true" contenteditable="TrUe"><span id="case-insensitive-true-child"></span></div>
  <div id="case-insensitive-plaintext" contenteditable="PlAiNtExT-OnLy"><span id="case-insensitive-plaintext-child"></span></div>
  <div id="false-root" contenteditable="false">
   <span id="false-descendant"></span>
  </div>
  <div id="invalid-root" contenteditable="invalid"></div>
 </body></html>`))
 if err != nil { t.Fatal(err) }

 for _, id := range []string{
  "editable", "editable-descendant", "invalid-inherits",
  "nested-editable", "empty-true", "case-insensitive-true",
  "case-insensitive-true-child", "case-insensitive-plaintext",
  "case-insensitive-plaintext-child",
 } {
  if got := findCSSMatch(doc.root, "#"+id+":read-write"); got == nil {
   t.Errorf("#%s:read-write did not match", id)
  }
  if got := findCSSMatch(doc.root, "#"+id+":read-only"); got != nil {
   t.Errorf("#%s:read-only unexpectedly matched", id)
  }
 }
 for _, id := range []string{
  "nested-readonly", "readonly-descendant", "invalid-under-readonly",
  "false-root", "false-descendant", "invalid-root", "spaced-true",
 } {
  if got := findCSSMatch(doc.root, "#"+id+":read-only"); got == nil {
   t.Errorf("#%s:read-only did not match", id)
  }
  if got := findCSSMatch(doc.root, "#"+id+":read-write"); got != nil {
   t.Errorf("#%s:read-write unexpectedly matched", id)
  }
 }
}

func TestCSSReadonlyOnlyBarsConstraintValidationForApplicableInputTypes(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body>
		<form id="owner">
			<input id="readonly-text" type="text" required readonly>
			<input id="readonly-checkbox" type="checkbox" required readonly>
			<input id="readonly-radio" type="radio" name="choice" required readonly>
			<input id="readonly-range" type="range" required readonly>
			<input id="readonly-color" type="color" required readonly>
			<textarea id="readonly-textarea" required readonly></textarea>
		</form>
	</body></html>`))
	if err != nil { t.Fatal(err) }

	for _, selector := range []string{
		`#readonly-checkbox:invalid`,
		`#readonly-radio:invalid`,
		`#readonly-range:valid`,
		`#readonly-color:valid`,
		`#owner:invalid`,
	} {
		if got := findCSSMatch(doc.root, selector); got == nil {
			t.Errorf("findCSSMatch(%q) = nil, want a match", selector)
		}
	}
	for _, selector := range []string{
		`#readonly-checkbox:valid`,
		`#readonly-radio:valid`,
		`#owner:valid`,
	} {
		if got := findCSSMatch(doc.root, selector); got != nil {
			t.Errorf("findCSSMatch(%q) unexpectedly matched", selector)
		}
	}
}

func TestCSSFieldsetAggregateValidityUsesRadioGroupAcrossDescendantBoundary(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body>
		<form id="missing-group">
			<fieldset id="fieldset-with-optional-peer">
				<input type="radio" name="choice" id="fieldset-peer">
			</fieldset>
			<input type="radio" name="choice" id="external-required" required>
		</form>
		<form id="satisfied-group">
			<fieldset id="fieldset-with-satisfied-peer">
				<input type="radio" name="choice" id="satisfied-fieldset-peer">
			</fieldset>
			<input type="radio" name="choice" id="external-checked" required checked>
		</form>
		<form id="separate-owner">
			<fieldset id="fieldset-with-separate-owner">
				<input type="radio" name="choice" id="separate-owner-peer">
			</fieldset>
		</form>
		<input type="radio" name="choice" id="unowned-required" required>
	</body></html>`))
	if err != nil { t.Fatal(err) }

	for _, selector := range []string{
		`#fieldset-peer:invalid`,
		`#fieldset-with-optional-peer:invalid`,
		`#missing-group:invalid`,
		`#satisfied-fieldset-peer:valid`,
		`#fieldset-with-satisfied-peer:valid`,
		`#satisfied-group:valid`,
		`#separate-owner-peer:valid`,
		`#fieldset-with-separate-owner:valid`,
		`#separate-owner:valid`,
	} {
		if got := findCSSMatch(doc.root, selector); got == nil {
			t.Errorf("findCSSMatch(%q) = nil, want a match", selector)
		}
	}
	for _, selector := range []string{
		`#fieldset-peer:valid`,
		`#fieldset-with-optional-peer:valid`,
		`#missing-group:valid`,
		`#satisfied-fieldset-peer:invalid`,
		`#fieldset-with-satisfied-peer:invalid`,
		`#satisfied-group:invalid`,
		`#separate-owner-peer:invalid`,
		`#fieldset-with-separate-owner:invalid`,
	} {
		if got := findCSSMatch(doc.root, selector); got != nil {
			t.Errorf("findCSSMatch(%q) unexpectedly matched #%s", selector, attribute(got, "id"))
		}
	}
}


func TestCSSFieldsetAggregateValidityUsesExplicitRadioFormOwner(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body>
		<form id="missing-owner"></form>
		<fieldset id="explicit-owner-missing">
			<input type="radio" name="choice" form="missing-owner" id="explicit-owner-descendant">
		</fieldset>
		<input type="radio" name="choice" form="missing-owner" id="explicit-owner-required" required>
		<input type="radio" name="choice" form="other-owner" id="different-owner-checked" checked>
		<input type="radio" name="choice" id="unowned-checked" checked>

		<form id="satisfied-owner"></form>
		<fieldset id="explicit-owner-satisfied">
			<input type="radio" name="choice" form="satisfied-owner" id="satisfied-owner-descendant">
		</fieldset>
		<input type="radio" name="choice" form="satisfied-owner" id="satisfied-owner-required" required>
		<input type="radio" name="choice" form="satisfied-owner" id="satisfied-owner-checked" checked>
	</body></html>`))
	if err != nil {
		t.Fatal(err)
	}

	for _, selector := range []string{
		`#explicit-owner-descendant:invalid`,
		`#explicit-owner-missing:invalid`,
		`#explicit-owner-required:invalid`,
		`#missing-owner:invalid`,
		`#different-owner-checked:valid`,
		`#unowned-checked:valid`,
		`#satisfied-owner-descendant:valid`,
		`#explicit-owner-satisfied:valid`,
		`#satisfied-owner-required:valid`,
		`#satisfied-owner-checked:valid`,
	} {
		if got := findCSSMatch(doc.root, selector); got == nil {
			t.Errorf("findCSSMatch(%q) = nil, want a match", selector)
		}
	}
	for _, selector := range []string{
		`#explicit-owner-descendant:valid`,
		`#explicit-owner-missing:valid`,
		`#explicit-owner-required:valid`,
		`#missing-owner:valid`,
		`#satisfied-owner-descendant:invalid`,
		`#explicit-owner-satisfied:invalid`,
		`#satisfied-owner-required:invalid`,
	} {
		if got := findCSSMatch(doc.root, selector); got != nil {
			t.Errorf("findCSSMatch(%q) unexpectedly matched #%s", selector, attribute(got, "id"))
		}
	}
}


func TestCSSFieldsetAggregateValidityRespectsBarredDescendants(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body>
		<form id="owner">
			<fieldset id="legend-exception" disabled>
				<legend><input id="first-legend-required" type="text" required></legend>
				<input id="disabled-required" type="text" required>
				<legend><input id="later-legend-required" type="text" required></legend>
			</fieldset>
			<fieldset id="only-disabled-descendants" disabled>
				<input id="only-disabled-required" type="text" required>
			</fieldset>
			<fieldset id="readonly-boundaries">
				<input id="readonly-text-required" type="text" readonly required>
				<input id="readonly-checkbox-required" type="checkbox" readonly required>
			</fieldset>
		</form>
	</body></html>`))
	if err != nil {
		t.Fatal(err)
	}

	for _, selector := range []string{
		`#first-legend-required:invalid`,
		`#legend-exception:invalid`,
		`#only-disabled-descendants:valid`,
		`#readonly-text-required:required`,
		`#readonly-text-required:read-only`,
		`#readonly-checkbox-required:invalid`,
		`#readonly-boundaries:invalid`,
		`#owner:invalid`,
	} {
		if got := findCSSMatch(doc.root, selector); got == nil {
			t.Errorf("findCSSMatch(%q) = nil, want a match", selector)
		}
	}
	for _, selector := range []string{
		`#first-legend-required:valid`,
		`#legend-exception:valid`,
		`#disabled-required:valid`,
		`#disabled-required:invalid`,
		`#later-legend-required:valid`,
		`#later-legend-required:invalid`,
		`#only-disabled-required:valid`,
		`#only-disabled-required:invalid`,
		`#readonly-text-required:valid`,
		`#readonly-text-required:invalid`,
		`#readonly-checkbox-required:valid`,
		`#readonly-boundaries:valid`,
	} {
		if got := findCSSMatch(doc.root, selector); got != nil {
			t.Errorf("findCSSMatch(%q) unexpectedly matched #%s", selector, attribute(got, "id"))
		}
	}
}


func TestCSSNestedDisabledFieldsetValidityLegendExceptions(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body>
		<fieldset id="outer-disabled" disabled>
			<legend>
				<fieldset id="nested-in-first-legend" disabled>
					<legend><input id="nested-first-legend-required" required></legend>
					<input id="nested-after-first-legend-required" required>
				</fieldset>
			</legend>
			<fieldset id="nested-outside-first-legend" disabled>
				<legend><input id="nested-outer-disabled-required" required></legend>
				<input id="nested-outer-disabled-after-legend-required" required>
			</fieldset>
		</fieldset>
	</body></html>`))
	if err != nil {
		t.Fatal(err)
	}

	for _, selector := range []string{
		`#nested-first-legend-required:invalid`,
		`#nested-in-first-legend:invalid`,
		`#outer-disabled:invalid`,
		`#nested-in-first-legend:invalid`,
		`#nested-outside-first-legend:valid`,
		`#outer-disabled:invalid`,
	} {
		if got := findCSSMatch(doc.root, selector); got == nil {
			t.Errorf("findCSSMatch(%q) = nil, want a match", selector)
		}
	}
	for _, selector := range []string{
		`#nested-first-legend-required:valid`,
		`#nested-after-first-legend-required:valid`,
		`#nested-after-first-legend-required:invalid`,
		`#nested-outer-disabled-required:valid`,
		`#nested-outer-disabled-required:invalid`,
		`#nested-outer-disabled-after-legend-required:valid`,
		`#nested-outer-disabled-after-legend-required:invalid`,
		`#nested-after-first-legend-required:invalid`,
		`#nested-outside-first-legend:invalid`,
		`#nested-outer-disabled-required:invalid`,
		`#nested-outer-disabled-after-legend-required:invalid`,
	} {
		if got := findCSSMatch(doc.root, selector); got != nil {
			t.Errorf("findCSSMatch(%q) unexpectedly matched #%s", selector, attribute(got, "id"))
		}
	}
}


func TestCSSFormAndFieldsetAggregateValidityUseDistinctOwnership(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body>
		<form id="ancestor-owner"></form>
		<form id="explicit-owner"></form>
		<fieldset id="descendant-fieldset">
			<input id="reassigned-invalid" type="text" form="explicit-owner" required>
		</fieldset>

		<form id="radio-owner"></form>
		<fieldset id="radio-descendant-fieldset">
			<input id="radio-fieldset-member" type="radio" name="external-choice" form="radio-owner">
		</fieldset>
		<input id="radio-external-required" type="radio" name="external-choice" form="radio-owner" required>
	</body></html>`))
	if err != nil {
		t.Fatal(err)
	}

	for _, selector := range []string{
		`#ancestor-owner:valid`,
		`#explicit-owner:invalid`,
		`#descendant-fieldset:invalid`,
		`#reassigned-invalid:invalid`,
		`#radio-owner:invalid`,
		`#radio-descendant-fieldset:invalid`,
		`#radio-fieldset-member:invalid`,
		`#radio-external-required:invalid`,
	} {
		if got := findCSSMatch(doc.root, selector); got == nil {
			t.Errorf("findCSSMatch(%q) = nil, want a match", selector)
		}
	}
	for _, selector := range []string{
		`#ancestor-owner:invalid`,
		`#explicit-owner:valid`,
		`#descendant-fieldset:valid`,
		`#reassigned-invalid:valid`,
		`#radio-owner:valid`,
		`#radio-descendant-fieldset:valid`,
		`#radio-fieldset-member:valid`,
		`#radio-external-required:valid`,
	} {
		if got := findCSSMatch(doc.root, selector); got != nil {
			t.Errorf("findCSSMatch(%q) unexpectedly matched #%s", selector, attribute(got, "id"))
		}
	}
}


func TestCSSAggregateValidityIgnoresDatalistBarredControls(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body>
		<form id="datalist-only-form">
			<fieldset id="datalist-only-fieldset">
				<datalist id="barred-list">
					<input id="barred-required" type="text" required>
				</datalist>
			</fieldset>
		</form>
		<form id="eligible-invalid-form">
			<fieldset id="eligible-invalid-fieldset">
				<input id="eligible-required" type="text" required>
				<datalist><input id="second-barred-required" required></datalist>
			</fieldset>
		</form>
	</body></html>`))
	if err != nil {
		t.Fatal(err)
	}

	for _, selector := range []string{
		`#datalist-only-form:valid`,
		`#datalist-only-fieldset:valid`,
		`#eligible-invalid-form:invalid`,
		`#eligible-invalid-fieldset:invalid`,
		`#eligible-required:invalid`,
	} {
		if got := findCSSMatch(doc.root, selector); got == nil {
			t.Errorf("findCSSMatch(%q) = nil, want a match", selector)
		}
	}
	for _, selector := range []string{
		`#barred-required:valid`,
		`#barred-required:invalid`,
		`#second-barred-required:valid`,
		`#second-barred-required:invalid`,
		`#datalist-only-form:invalid`,
		`#datalist-only-fieldset:invalid`,
		`#eligible-invalid-form:valid`,
		`#eligible-invalid-fieldset:valid`,
	} {
		if got := findCSSMatch(doc.root, selector); got != nil {
			t.Errorf("findCSSMatch(%q) unexpectedly matched #%s", selector, attribute(got, "id"))
		}
	}
}


func TestCSSFieldsetAggregateValidityIncludesIntrinsicConstraints(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body>
		<fieldset id="intrinsically-invalid">
			<input id="step-mismatch" type="number" min="0" step="2" value="3">
			<input id="malformed-email" type="email" value="not-an-email">
			<input id="malformed-url" type="url" value="https://">
		</fieldset>
		<fieldset id="intrinsically-valid">
			<input id="step-aligned" type="number" step="2" value="4">
			<input id="valid-email" type="email" value="user@example.test">
			<input id="valid-url" type="url" value="https://example.test/path">
		</fieldset>
	</body></html>`))
	if err != nil {
		t.Fatal(err)
	}

	for _, selector := range []string{
		`#intrinsically-invalid:invalid`,
		`#step-mismatch:invalid`,
		`#malformed-email:invalid`,
		`#malformed-url:invalid`,
		`#intrinsically-valid:valid`,
		`#step-aligned:valid`,
		`#valid-email:valid`,
		`#valid-url:valid`,
	} {
		if got := findCSSMatch(doc.root, selector); got == nil {
			t.Errorf("findCSSMatch(%q) = nil, want a match", selector)
		}
	}
	for _, selector := range []string{
		`#intrinsically-invalid:valid`,
		`#step-mismatch:valid`,
		`#malformed-email:valid`,
		`#malformed-url:valid`,
		`#intrinsically-valid:invalid`,
		`#step-aligned:invalid`,
		`#valid-email:invalid`,
		`#valid-url:invalid`,
	} {
		if got := findCSSMatch(doc.root, selector); got != nil {
			t.Errorf("findCSSMatch(%q) unexpectedly matched #%s", selector, attribute(got, "id"))
		}
	}
}


func TestCSSFormAggregateValidityRespectsDisabledFieldsetAndLegendException(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body>
		<form id="disabled-only-form">
			<fieldset disabled>
				<input id="fieldset-disabled-required" required>
				<fieldset disabled>
					<legend><input id="nested-legend-still-disabled" required></legend>
				</fieldset>
			</fieldset>
		</form>
		<form id="legend-exception-form">
			<fieldset disabled>
				<legend><input id="legend-exception-required" required></legend>
				<input id="fieldset-sibling-disabled" required>
			</fieldset>
		</form>
	</body></html>`))
	if err != nil {
		t.Fatal(err)
	}

	for _, selector := range []string{
		`#disabled-only-form:valid`,
		`#fieldset-disabled-required:disabled`,
		`#nested-legend-still-disabled:disabled`,
		`#legend-exception-form:invalid`,
		`#legend-exception-required:invalid`,
		`#fieldset-sibling-disabled:disabled`,
	} {
		if got := findCSSMatch(doc.root, selector); got == nil {
			t.Errorf("findCSSMatch(%q) = nil, want a match", selector)
		}
	}
	for _, selector := range []string{
		`#disabled-only-form:invalid`,
		`#legend-exception-form:valid`,
		`#legend-exception-required:disabled`,
		`#fieldset-sibling-disabled:invalid`,
	} {
		if got := findCSSMatch(doc.root, selector); got != nil {
			t.Errorf("findCSSMatch(%q) unexpectedly matched #%s", selector, attribute(got, "id"))
		}
	}
}


func TestCSSRequiredSelectValidityContributesToAggregates(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body>
		<form id="placeholder-form">
			<fieldset id="placeholder-fieldset">
				<select id="placeholder-selected" required>
					<option value="" selected>Choose one</option>
					<option value="ready">Ready</option>
				</select>
			</fieldset>
		</form>
		<form id="explicit-form">
			<fieldset id="explicit-fieldset">
				<select id="explicit-selection" required>
					<option value="">Choose one</option>
					<option value="ready" selected>Ready</option>
				</select>
			</fieldset>
		</form>
		<form id="disabled-first-form">
			<fieldset id="disabled-first-fieldset">
				<select id="disabled-first-option" required>
					<option value="" disabled>Unavailable placeholder</option>
					<option value="ready">Ready</option>
				</select>
			</fieldset>
		</form>
		<form id="disabled-group-form">
			<fieldset id="disabled-group-fieldset">
				<select id="disabled-first-optgroup-option" required>
					<optgroup label="Unavailable" disabled>
						<option value="">Unavailable</option>
					</optgroup>
					<option value="ready">Ready</option>
				</select>
			</fieldset>
		</form>
		<form id="multiple-form">
			<fieldset id="multiple-fieldset">
				<select id="multiple-selected-empty-value" multiple required>
					<option value="" selected>Empty value, selected</option>
				</select>
			</fieldset>
		</form>
	</body></html>`))
	if err != nil {
		t.Fatal(err)
	}

	for _, selector := range []string{
		`#placeholder-selected:invalid`,
		`#placeholder-fieldset:invalid`,
		`#placeholder-form:invalid`,
		`#explicit-selection:valid`,
		`#explicit-fieldset:valid`,
		`#explicit-form:valid`,
		`#disabled-first-option:valid`,
		`#disabled-first-fieldset:valid`,
		`#disabled-first-form:valid`,
		`#disabled-first-optgroup-option:valid`,
		`#disabled-group-fieldset:valid`,
		`#disabled-group-form:valid`,
		`#multiple-selected-empty-value:valid`,
		`#multiple-fieldset:valid`,
		`#multiple-form:valid`,
	} {
		if got := findCSSMatch(doc.root, selector); got == nil {
			t.Errorf("findCSSMatch(%q) = nil, want a match", selector)
		}
	}
	for _, selector := range []string{
		`#placeholder-selected:valid`,
		`#placeholder-fieldset:valid`,
		`#placeholder-form:valid`,
		`#explicit-selection:invalid`,
		`#explicit-fieldset:invalid`,
		`#explicit-form:invalid`,
		`#disabled-first-option:invalid`,
		`#disabled-first-fieldset:invalid`,
		`#disabled-first-form:invalid`,
		`#disabled-first-optgroup-option:invalid`,
		`#disabled-group-fieldset:invalid`,
		`#disabled-group-form:invalid`,
		`#multiple-selected-empty-value:invalid`,
		`#multiple-fieldset:invalid`,
		`#multiple-form:invalid`,
	} {
		if got := findCSSMatch(doc.root, selector); got != nil {
			t.Errorf("findCSSMatch(%q) unexpectedly matched #%s", selector, attribute(got, "id"))
		}
	}
}


func TestCSSRequiredSelectPlaceholderUsesExactExplicitValue(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body>
		<form id="explicit-space-form">
			<fieldset id="explicit-space-fieldset">
				<select id="explicit-space-value" required>
					<option value=" " selected>Whitespace value</option>
					<option value="ready">Ready</option>
				</select>
			</fieldset>
		</form>
		<form id="fallback-space-form">
			<fieldset id="fallback-space-fieldset">
				<select id="fallback-space-value" required>
					<option selected>   </option>
					<option value="ready">Ready</option>
				</select>
			</fieldset>
		</form>
	</body></html>`))
	if err != nil {
		t.Fatal(err)
	}

	for _, selector := range []string{
		`#explicit-space-value:valid`,
		`#explicit-space-fieldset:valid`,
		`#explicit-space-form:valid`,
		`#fallback-space-value:invalid`,
		`#fallback-space-fieldset:invalid`,
		`#fallback-space-form:invalid`,
	} {
		if got := findCSSMatch(doc.root, selector); got == nil {
			t.Errorf("findCSSMatch(%q) = nil, want a match", selector)
		}
	}
	for _, selector := range []string{
		`#explicit-space-value:invalid`,
		`#explicit-space-fieldset:invalid`,
		`#explicit-space-form:invalid`,
		`#fallback-space-value:valid`,
		`#fallback-space-fieldset:valid`,
		`#fallback-space-form:valid`,
	} {
		if got := findCSSMatch(doc.root, selector); got != nil {
			t.Errorf("findCSSMatch(%q) unexpectedly matched #%s", selector, attribute(got, "id"))
		}
	}
}


func TestCSSRequiredSelectAggregatesFollowExplicitFormOwner(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body>
		<form id="ancestor-form"></form>
		<form id="explicit-owner"></form>
		<fieldset id="different-fieldset">
			<select id="reassigned-select" form="explicit-owner" required>
				<option value="">Choose</option>
				<option value="ready">Ready</option>
			</select>
		</fieldset>
		<select id="external-select" form="explicit-owner" required>
			<option value="">Choose</option>
			<option value="ready">Ready</option>
		</select>
	</body></html>`))
	if err != nil {
		t.Fatal(err)
	}

	for _, selector := range []string{
		`#ancestor-form:valid`,
		`#explicit-owner:invalid`,
		`#different-fieldset:invalid`,
		`#reassigned-select:invalid`,
		`#external-select:invalid`,
	} {
		if got := findCSSMatch(doc.root, selector); got == nil {
			t.Errorf("findCSSMatch(%q) = nil, want a match", selector)
		}
	}
	for _, selector := range []string{
		`#ancestor-form:invalid`,
		`#explicit-owner:valid`,
		`#different-fieldset:valid`,
		`#reassigned-select:valid`,
		`#external-select:valid`,
	} {
		if got := findCSSMatch(doc.root, selector); got != nil {
			t.Errorf("findCSSMatch(%q) unexpectedly matched #%s", selector, attribute(got, "id"))
		}
	}
}


func TestCSSDatalistBarredSelectAndTextareaDoNotInvalidateAggregates(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body>
		<form id="barred-controls-form">
			<fieldset id="barred-controls-fieldset">
				<datalist id="barred-controls">
					<select id="barred-required-select" required></select>
					<textarea id="barred-required-textarea" required></textarea>
				</datalist>
			</fieldset>
		</form>
		<form id="eligible-controls-form">
			<fieldset id="eligible-controls-fieldset">
				<select id="eligible-required-select" required></select>
				<textarea id="eligible-required-textarea" required></textarea>
			</fieldset>
		</form>
	</body></html>`))
	if err != nil {
		t.Fatal(err)
	}

	for _, selector := range []string{
		`#barred-controls-form:valid`,
		`#barred-controls-fieldset:valid`,
		`#eligible-controls-form:invalid`,
		`#eligible-controls-fieldset:invalid`,
		`#eligible-required-select:invalid`,
		`#eligible-required-textarea:invalid`,
	} {
		if got := findCSSMatch(doc.root, selector); got == nil {
			t.Errorf("findCSSMatch(%q) = nil, want a match", selector)
		}
	}
	for _, selector := range []string{
		`#barred-required-select:valid`,
		`#barred-required-select:invalid`,
		`#barred-required-textarea:valid`,
		`#barred-required-textarea:invalid`,
		`#barred-controls-form:invalid`,
		`#barred-controls-fieldset:invalid`,
		`#eligible-controls-form:valid`,
		`#eligible-controls-fieldset:valid`,
		`#eligible-required-select:valid`,
		`#eligible-required-textarea:valid`,
	} {
		if got := findCSSMatch(doc.root, selector); got != nil {
			t.Errorf("findCSSMatch(%q) unexpectedly matched #%s", selector, attribute(got, "id"))
		}
	}
}


func TestCSSRequiredSelectSelectedDisabledOptionsRemainSelectedValues(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body>
		<form id="disabled-option-form">
			<fieldset id="disabled-option-fieldset">
				<select id="selected-disabled-option" required>
					<option value="blocked" selected disabled>Blocked value</option>
					<option value="ready">Ready</option>
				</select>
			</fieldset>
		</form>
		<form id="disabled-optgroup-form">
			<fieldset id="disabled-optgroup-fieldset">
				<select id="selected-disabled-optgroup-option" required>
					<optgroup label="Blocked" disabled>
						<option value="blocked" selected>Blocked group value</option>
					</optgroup>
					<option value="ready">Ready</option>
				</select>
			</fieldset>
		</form>
		<form id="disabled-placeholder-form">
			<fieldset id="disabled-placeholder-fieldset">
				<select id="selected-disabled-placeholder" required>
					<option value="" selected disabled>Choose</option>
					<option value="ready">Ready</option>
				</select>
			</fieldset>
		</form>
	</body></html>`))
	if err != nil {
		t.Fatal(err)
	}

	for _, selector := range []string{
		`#selected-disabled-option:valid`,
		`#disabled-option-fieldset:valid`,
		`#disabled-option-form:valid`,
		`#selected-disabled-optgroup-option:valid`,
		`#disabled-optgroup-fieldset:valid`,
		`#disabled-optgroup-form:valid`,
		`#selected-disabled-placeholder:invalid`,
		`#disabled-placeholder-fieldset:invalid`,
		`#disabled-placeholder-form:invalid`,
	} {
		if got := findCSSMatch(doc.root, selector); got == nil {
			t.Errorf("findCSSMatch(%q) = nil, want a match", selector)
		}
	}
	for _, selector := range []string{
		`#selected-disabled-option:invalid`,
		`#disabled-option-fieldset:invalid`,
		`#disabled-option-form:invalid`,
		`#selected-disabled-optgroup-option:invalid`,
		`#disabled-optgroup-fieldset:invalid`,
		`#disabled-optgroup-form:invalid`,
		`#selected-disabled-placeholder:valid`,
		`#disabled-placeholder-fieldset:valid`,
		`#disabled-placeholder-form:valid`,
	} {
		if got := findCSSMatch(doc.root, selector); got != nil {
			t.Errorf("findCSSMatch(%q) unexpectedly matched #%s", selector, attribute(got, "id"))
		}
	}
}


func TestCSSRequiredSelectPlaceholderDoesNotApplyInsideOptgroup(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body>
		<form id="group-default-form">
			<fieldset id="group-default-fieldset">
				<select id="group-default-empty-value" required>
					<optgroup label="Choices">
						<option value="">Nested empty value</option>
						<option value="ready">Ready</option>
					</optgroup>
				</select>
			</fieldset>
		</form>
		<form id="after-disabled-form">
			<fieldset id="after-disabled-fieldset">
				<select id="after-disabled-group-empty-value" required>
					<option value="" disabled>Disabled direct placeholder</option>
					<optgroup label="Choices">
						<option value="">Nested empty value</option>
						<option value="ready">Ready</option>
					</optgroup>
				</select>
			</fieldset>
		</form>
		<form id="direct-placeholder-form">
			<fieldset id="direct-placeholder-fieldset">
				<select id="direct-placeholder" required>
					<option value="">Direct placeholder</option>
					<optgroup label="Choices">
						<option value="ready">Ready</option>
					</optgroup>
				</select>
			</fieldset>
		</form>
	</body></html>`))
	if err != nil {
		t.Fatal(err)
	}

	for _, selector := range []string{
		`#group-default-empty-value:valid`,
		`#group-default-fieldset:valid`,
		`#group-default-form:valid`,
		`#after-disabled-group-empty-value:valid`,
		`#after-disabled-fieldset:valid`,
		`#after-disabled-form:valid`,
		`#direct-placeholder:invalid`,
		`#direct-placeholder-fieldset:invalid`,
		`#direct-placeholder-form:invalid`,
	} {
		if got := findCSSMatch(doc.root, selector); got == nil {
			t.Errorf("findCSSMatch(%q) = nil, want a match", selector)
		}
	}
	for _, selector := range []string{
		`#group-default-empty-value:invalid`,
		`#group-default-fieldset:invalid`,
		`#group-default-form:invalid`,
		`#after-disabled-group-empty-value:invalid`,
		`#after-disabled-fieldset:invalid`,
		`#after-disabled-form:invalid`,
		`#direct-placeholder:valid`,
		`#direct-placeholder-fieldset:valid`,
		`#direct-placeholder-form:valid`,
	} {
		if got := findCSSMatch(doc.root, selector); got != nil {
			t.Errorf("findCSSMatch(%q) unexpectedly matched #%s", selector, attribute(got, "id"))
		}
	}
}


func TestCSSValidityPseudoClassesRespectInputTypeApplicability(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body>
		<form id="type-boundary-form">
			<fieldset id="type-boundary-fieldset">
				<input id="unknown-required" type="not-a-real-type" required>
				<input id="hidden-required" type="hidden" required>
				<input id="button-required" type="button" required>
				<input id="submit-required" type="submit" required>
				<input id="reset-required" type="reset" required>
				<input id="image-required" type="image" required>
				<input id="range-required" type="range" required>
				<input id="color-required" type="color" required>
				<input id="checked-required-checkbox" type="checkbox" required checked>
				<input id="unchecked-readonly-checkbox" type="checkbox" required readonly>
			</fieldset>
		</form>
	</body></html>`))
	if err != nil {
		t.Fatal(err)
	}

	for _, selector := range []string{
		`#unknown-required:invalid`,
		`#range-required:valid`,
		`#color-required:valid`,
		`#checked-required-checkbox:valid`,
		`#unchecked-readonly-checkbox:invalid`,
		`#type-boundary-fieldset:invalid`,
		`#type-boundary-form:invalid`,
	} {
		if got := findCSSMatch(doc.root, selector); got == nil {
			t.Errorf("findCSSMatch(%q) = nil, want a match", selector)
		}
	}
	for _, selector := range []string{
		`#unknown-required:valid`,
		`#hidden-required:invalid`,
		`#hidden-required:valid`,
		`#button-required:valid`,
		`#submit-required:valid`,
		`#reset-required:valid`,
		`#image-required:valid`,
		`#button-required:invalid`,
		`#submit-required:invalid`,
		`#reset-required:invalid`,
		`#image-required:invalid`,
		`#range-required:invalid`,
		`#color-required:invalid`,
		`#checked-required-checkbox:invalid`,
		`#unchecked-readonly-checkbox:valid`,
		`#type-boundary-fieldset:valid`,
		`#type-boundary-form:valid`,
	} {
		if got := findCSSMatch(doc.root, selector); got != nil {
			t.Errorf("findCSSMatch(%q) unexpectedly matched #%s", selector, attribute(got, "id"))
		}
	}
}


func TestCSSRequiredCheckboxesAreIndependentAcrossAggregateOwners(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body>
		<form id="ancestor-checkbox-form">
			<fieldset id="checkbox-fieldset">
				<input id="checked-required-no-value" type="checkbox" required checked>
				<input id="unchecked-required-with-value" type="checkbox" required value="submitted">
				<input id="reassigned-required-checkbox" type="checkbox" required form="checkbox-owner" value="external">
			</fieldset>
		</form>
		<form id="checkbox-owner"></form>
		<input id="external-required-checkbox" type="checkbox" required form="checkbox-owner" checked>
	</body></html>`))
	if err != nil {
		t.Fatal(err)
	}

	for _, selector := range []string{
		`#checked-required-no-value:valid`,
		`#unchecked-required-with-value:invalid`,
		`#reassigned-required-checkbox:invalid`,
		`#external-required-checkbox:valid`,
		`#ancestor-checkbox-form:invalid`,
		`#checkbox-owner:invalid`,
		`#checkbox-fieldset:invalid`,
	} {
		if got := findCSSMatch(doc.root, selector); got == nil {
			t.Errorf("findCSSMatch(%q) = nil, want a match", selector)
		}
	}
	for _, selector := range []string{
		`#checked-required-no-value:invalid`,
		`#unchecked-required-with-value:valid`,
		`#reassigned-required-checkbox:valid`,
		`#external-required-checkbox:invalid`,
		`#ancestor-checkbox-form:valid`,
		`#checkbox-owner:valid`,
		`#checkbox-fieldset:valid`,
	} {
		if got := findCSSMatch(doc.root, selector); got != nil {
			t.Errorf("findCSSMatch(%q) unexpectedly matched #%s", selector, attribute(got, "id"))
		}
	}
}


func TestCSSRequiredRadioGroupsAndCheckboxesUseDistinctRequiredness(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body>
		<form id="checked-radio-form">
			<fieldset id="checked-radio-fieldset">
				<input id="required-radio-member" type="radio" name="shared" required>
				<input id="checked-radio-peer" type="radio" name="shared" checked>
			</fieldset>
		</form>
		<form id="owner-radio-form"></form>
		<form id="other-radio-form">
			<fieldset id="owner-radio-fieldset">
				<input id="required-owner-radio" type="radio" name="partitioned" form="owner-radio-form" required>
				<input id="checked-other-owner-radio" type="radio" name="partitioned" checked>
			</fieldset>
		</form>
		<form id="case-radio-form">
			<fieldset id="case-radio-fieldset">
				<input id="required-case-radio" type="radio" name="CaseSensitive" required>
				<input id="checked-different-case-radio" type="radio" name="casesensitive" checked>
			</fieldset>
		</form>
		<form id="independent-checkbox-form">
			<fieldset id="independent-checkbox-fieldset">
				<input id="first-required-checkbox" type="checkbox" required checked>
				<input id="second-required-checkbox" type="checkbox" required>
			</fieldset>
		</form>
	</body></html>`))
	if err != nil {
		t.Fatal(err)
	}

	for _, selector := range []string{
		`#required-radio-member:valid`,
		`#checked-radio-peer:valid`,
		`#checked-radio-form:valid`,
		`#checked-radio-fieldset:valid`,
		`#required-owner-radio:invalid`,
		`#owner-radio-form:invalid`,
		`#owner-radio-fieldset:invalid`,
		`#required-case-radio:invalid`,
		`#case-radio-form:invalid`,
		`#first-required-checkbox:valid`,
		`#second-required-checkbox:invalid`,
		`#independent-checkbox-form:invalid`,
		`#independent-checkbox-fieldset:invalid`,
	} {
		if got := findCSSMatch(doc.root, selector); got == nil {
			t.Errorf("findCSSMatch(%q) = nil, want a match", selector)
		}
	}
	for _, selector := range []string{
		`#required-radio-member:invalid`,
		`#checked-radio-peer:invalid`,
		`#checked-radio-form:invalid`,
		`#checked-radio-fieldset:invalid`,
		`#required-owner-radio:valid`,
		`#owner-radio-form:valid`,
		`#owner-radio-fieldset:valid`,
		`#required-case-radio:valid`,
		`#case-radio-form:valid`,
		`#first-required-checkbox:invalid`,
		`#second-required-checkbox:valid`,
		`#independent-checkbox-form:valid`,
		`#independent-checkbox-fieldset:valid`,
	} {
		if got := findCSSMatch(doc.root, selector); got != nil {
			t.Errorf("findCSSMatch(%q) unexpectedly matched #%s", selector, attribute(got, "id"))
		}
	}
}


func TestCSSRequiredCheckboxValidityRespectsDisabledFieldsetLegendBoundaries(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body>
		<form id="barred-checkbox-form">
			<fieldset id="barred-checkbox-fieldset" disabled>
				<legend>Disabled controls</legend>
				<input id="barred-required-checkbox" type="checkbox" required>
				<input id="disabled-required-checkbox" type="checkbox" required>
			</fieldset>
		</form>
		<form id="legend-checkbox-form">
			<fieldset id="legend-checkbox-fieldset" disabled>
				<legend>First legend
					<input id="eligible-legend-required-checkbox" type="checkbox" required>
				</legend>
				<input id="barred-peer-checkbox" type="checkbox" required>
			</fieldset>
		</form>
		<form id="nested-disabled-checkbox-form">
			<fieldset id="outer-disabled-checkbox-fieldset" disabled>
				<legend>Outer legend</legend>
				<fieldset id="inner-disabled-checkbox-fieldset" disabled>
					<legend>Inner legend
						<input id="nested-legend-required-checkbox" type="checkbox" required>
					</legend>
				</fieldset>
			</fieldset>
		</form>
	</body></html>`))
	if err != nil {
		t.Fatal(err)
	}

	for _, selector := range []string{
		`#barred-checkbox-form:valid`,
		`#barred-checkbox-fieldset:valid`,
		`#legend-checkbox-form:invalid`,
		`#legend-checkbox-fieldset:invalid`,
		`#eligible-legend-required-checkbox:invalid`,
		`#nested-disabled-checkbox-form:valid`,
	} {
		if got := findCSSMatch(doc.root, selector); got == nil {
			t.Errorf("findCSSMatch(%q) = nil, want a match", selector)
		}
	}
	for _, selector := range []string{
		`#barred-required-checkbox:valid`,
		`#barred-required-checkbox:invalid`,
		`#disabled-required-checkbox:valid`,
		`#disabled-required-checkbox:invalid`,
		`#barred-checkbox-form:invalid`,
		`#barred-checkbox-fieldset:invalid`,
		`#eligible-legend-required-checkbox:valid`,
		`#legend-checkbox-form:valid`,
		`#legend-checkbox-fieldset:valid`,
		`#nested-legend-required-checkbox:valid`,
		`#nested-legend-required-checkbox:invalid`,
		`#nested-disabled-checkbox-form:invalid`,
	} {
		if got := findCSSMatch(doc.root, selector); got != nil {
			t.Errorf("findCSSMatch(%q) unexpectedly matched #%s", selector, attribute(got, "id"))
		}
	}
}


func TestCSSDisabledFieldsetCheckboxesRespectExplicitFormOwners(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body>
		<form id="legend-ancestor-form"></form>
		<form id="legend-explicit-owner"></form>
		<form id="legend-other-owner"></form>
		<form id="legend-container-form">
			<fieldset id="explicit-owner-checkbox-fieldset" disabled>
				<legend>First legend
					<input id="legend-explicit-required-checkbox" type="checkbox" required form="legend-explicit-owner">
				</legend>
				<input id="barred-explicit-required-checkbox" type="checkbox" required form="legend-explicit-owner">
			</fieldset>
		</form>
		<form id="outside-ancestor-form">
			<fieldset id="outside-explicit-owner-fieldset" disabled>
				<legend>First legend</legend>
				<input id="barred-other-owner-checkbox" type="checkbox" required form="legend-other-owner">
			</fieldset>
		</form>
	</body></html>`))
	if err != nil {
		t.Fatal(err)
	}

	for _, selector := range []string{
		`#legend-container-form:valid`,
		`#legend-ancestor-form:valid`,
		`#legend-explicit-owner:invalid`,
		`#explicit-owner-checkbox-fieldset:invalid`,
		`#legend-explicit-required-checkbox:invalid`,
		`#outside-ancestor-form:valid`,
		`#legend-other-owner:valid`,
	} {
		if got := findCSSMatch(doc.root, selector); got == nil {
			t.Errorf("findCSSMatch(%q) = nil, want a match", selector)
		}
	}
	for _, selector := range []string{
		`#legend-container-form:invalid`,
		`#legend-ancestor-form:invalid`,
		`#legend-explicit-owner:valid`,
		`#explicit-owner-checkbox-fieldset:valid`,
		`#legend-explicit-required-checkbox:valid`,
		`#outside-ancestor-form:invalid`,
		`#legend-other-owner:invalid`,
		`#barred-explicit-required-checkbox:valid`,
		`#barred-explicit-required-checkbox:invalid`,
		`#barred-other-owner-checkbox:valid`,
		`#barred-other-owner-checkbox:invalid`,
	} {
		if got := findCSSMatch(doc.root, selector); got != nil {
			t.Errorf("findCSSMatch(%q) unexpectedly matched #%s", selector, attribute(got, "id"))
		}
	}
}


func TestCSSRequiredOptionalPseudoClassesRespectAttributeApplicability(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body>
		<form>
			<input id="required-text" type="text" required>
			<input id="optional-text" type="text">
			<input id="required-checkbox" type="checkbox" required>
			<input id="optional-radio" type="radio" name="choice">
			<input id="barred-hidden" type="hidden" required>
			<input id="barred-button" type="button" required>
			<input id="barred-submit" type="submit" required>
			<input id="barred-reset" type="reset" required>
			<input id="barred-image" type="image" required>
			<input id="barred-range" type="range" required>
			<input id="barred-color" type="color" required>
			<input id="required-unknown-type" type="unrecognized-state" required>
			<input id="optional-empty-type" type="">
			<input id="optional-omitted-type">
			<select id="required-select" required></select>
			<select id="optional-select"></select>
			<textarea id="required-textarea" required></textarea>
			<textarea id="optional-textarea"></textarea>
			<button id="not-required-capable" required>button</button>
			<div id="not-a-control" required>content</div>
		</form>
	</body></html>`))
	if err != nil {
		t.Fatal(err)
	}

	required := []string{
		"#required-text", "#required-checkbox", "#required-unknown-type",
		"#required-select", "#required-textarea",
	}
	optional := []string{
		"#optional-text", "#optional-radio", "#optional-empty-type",
		"#optional-omitted-type", "#optional-select", "#optional-textarea",
	}
	for _, id := range required {
		if got := findCSSMatch(doc.root, id+":required"); got == nil {
			t.Errorf("%s should match :required", id)
		}
		if got := findCSSMatch(doc.root, id+":optional"); got != nil {
			t.Errorf("%s unexpectedly matched :optional", id)
		}
	}
	for _, id := range optional {
		if got := findCSSMatch(doc.root, id+":optional"); got == nil {
			t.Errorf("%s should match :optional", id)
		}
		if got := findCSSMatch(doc.root, id+":required"); got != nil {
			t.Errorf("%s unexpectedly matched :required", id)
		}
	}
	for _, id := range []string{
		"#barred-hidden", "#barred-button", "#barred-submit", "#barred-reset",
		"#barred-image", "#barred-range", "#barred-color",
		"#not-required-capable", "#not-a-control",
	} {
		for _, pseudo := range []string{":required", ":optional"} {
			if got := findCSSMatch(doc.root, id+pseudo); got != nil {
				t.Errorf("%s%s unexpectedly matched #%s", id, pseudo, attribute(got, "id"))
			}
		}
	}
}


func TestCSSReadonlyAndReadwritePseudoClassesRespectControlApplicability(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body>
		<form>
			<input id="editable-text" type="text">
			<input id="readonly-text" type="text" readonly>
			<input id="disabled-text" type="text" disabled>
			<input id="readonly-email" type="email" readonly>
			<input id="checkbox-no-readonly" type="checkbox">
			<input id="radio-no-readonly" type="radio">
			<input id="range-no-readonly" type="range">
			<input id="color-no-readonly" type="color">
			<input id="file-no-readonly" type="file">
			<input id="hidden-no-readonly" type="hidden">
			<textarea id="editable-textarea"></textarea>
			<textarea id="readonly-textarea" readonly></textarea>
			<fieldset disabled>
				<legend>Disabled controls</legend>
				<input id="fieldset-disabled-text" type="text">
				<textarea id="fieldset-disabled-textarea"></textarea>
			</fieldset>
		</form>
		<div id="plain-div">plain</div>
		<div id="editable-parent" contenteditable="true">
			<span id="inherited-editable">editable</span>
			<span id="explicit-noneditable" contenteditable="false">not editable</span>
		</div>
	</body></html>`))
	if err != nil {
		t.Fatal(err)
	}

	for _, id := range []string{
		"#editable-text", "#editable-textarea", "#inherited-editable",
	} {
		if got := findCSSMatch(doc.root, id+":read-write"); got == nil {
			t.Errorf("%s should match :read-write", id)
		}
		if got := findCSSMatch(doc.root, id+":read-only"); got != nil {
			t.Errorf("%s unexpectedly matched :read-only", id)
		}
	}
	for _, id := range []string{
		"#readonly-text", "#disabled-text", "#readonly-email",
		"#checkbox-no-readonly", "#radio-no-readonly", "#range-no-readonly",
		"#color-no-readonly", "#file-no-readonly", "#hidden-no-readonly",
		"#readonly-textarea", "#fieldset-disabled-text",
		"#fieldset-disabled-textarea", "#plain-div", "#explicit-noneditable",
	} {
		if got := findCSSMatch(doc.root, id+":read-only"); got == nil {
			t.Errorf("%s should match :read-only", id)
		}
		if got := findCSSMatch(doc.root, id+":read-write"); got != nil {
			t.Errorf("%s unexpectedly matched :read-write", id)
		}
	}
}


func TestCSSRequirednessPseudoClassesAreIndependentOfDisabledValidationBarredness(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body>
		<form id="disabled-required-form">
			<input id="disabled-required-text" type="text" required disabled>
			<input id="enabled-required-text" type="text" required>
			<input id="disabled-optional-text" type="text" disabled>
			<fieldset id="disabled-required-fieldset" disabled>
				<legend>First legend</legend>
				<input id="fieldset-barred-required-text" type="text" required>
				<input id="fieldset-barred-optional-text" type="text">
			</fieldset>
			<input id="disabled-required-range" type="range" required disabled>
		</form>
	</body></html>`))
	if err != nil {
		t.Fatal(err)
	}

	for _, selector := range []string{
		`#disabled-required-text:required`,
		`#enabled-required-text:required`,
		`#disabled-optional-text:optional`,
		`#fieldset-barred-required-text:required`,
		`#fieldset-barred-optional-text:optional`,
		`#disabled-required-form:invalid`,
	} {
		if got := findCSSMatch(doc.root, selector); got == nil {
			t.Errorf("findCSSMatch(%q) = nil, want a match", selector)
		}
	}
	for _, selector := range []string{
		`#disabled-required-text:optional`,
		`#enabled-required-text:optional`,
		`#disabled-optional-text:required`,
		`#fieldset-barred-required-text:optional`,
		`#fieldset-barred-optional-text:required`,
		`#disabled-required-text:valid`,
		`#disabled-required-text:invalid`,
		`#fieldset-barred-required-text:valid`,
		`#fieldset-barred-required-text:invalid`,
		`#disabled-required-range:required`,
		`#disabled-required-range:optional`,
		`#disabled-required-form:valid`,
	} {
		if got := findCSSMatch(doc.root, selector); got != nil {
			t.Errorf("findCSSMatch(%q) unexpectedly matched #%s", selector, attribute(got, "id"))
		}
	}
}


func TestCSSFormAndFieldsetValidityAggregateMixedControlOwners(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body>
		<form id="mixed-valid-form">
			<fieldset id="mixed-valid-fieldset">
				<input id="mixed-valid-checkbox" type="checkbox" required checked>
				<input id="mixed-valid-radio-required" type="radio" name="mixed-choice" required>
				<input id="mixed-valid-radio-checked" type="radio" name="mixed-choice" checked>
				<select id="mixed-valid-select" required>
					<option value="">Choose</option>
					<option value="ready" selected>Ready</option>
				</select>
				<textarea id="mixed-valid-textarea" required>ready</textarea>
			</fieldset>
		</form>

		<form id="mixed-invalid-owner"></form>
		<form id="mixed-unrelated-form">
			<fieldset id="mixed-explicit-owner-fieldset">
				<input id="mixed-explicit-owner-checkbox" type="checkbox" required form="mixed-invalid-owner">
				<datalist id="mixed-control-list">
					<input id="mixed-barred-datalist-checkbox" type="checkbox" required>
					<textarea id="mixed-barred-datalist-textarea" required></textarea>
				</datalist>
			</fieldset>
		</form>

		<form id="mixed-barred-form">
			<fieldset id="mixed-disabled-fieldset" disabled>
				<legend>Disabled controls</legend>
				<input id="mixed-barred-disabled-checkbox" type="checkbox" required>
			</fieldset>
		</form>
		<form id="mixed-independent-form">
			<fieldset id="mixed-independent-fieldset">
				<input id="mixed-independent-checkbox" type="checkbox" required checked>
			</fieldset>
		</form>
	</body></html>`))
	if err != nil {
		t.Fatal(err)
	}

	for _, selector := range []string{
		`#mixed-valid-form:valid`,
		`#mixed-valid-fieldset:valid`,
		`#mixed-invalid-owner:invalid`,
		`#mixed-unrelated-form:valid`,
		`#mixed-explicit-owner-fieldset:invalid`,
		`#mixed-explicit-owner-checkbox:invalid`,
		`#mixed-barred-form:valid`,
		`#mixed-disabled-fieldset:valid`,
		`#mixed-independent-form:valid`,
		`#mixed-independent-fieldset:valid`,
	} {
		if got := findCSSMatch(doc.root, selector); got == nil {
			t.Errorf("findCSSMatch(%q) = nil, want a match", selector)
		}
	}
	for _, selector := range []string{
		`#mixed-valid-form:invalid`,
		`#mixed-valid-fieldset:invalid`,
		`#mixed-invalid-owner:valid`,
		`#mixed-unrelated-form:invalid`,
		`#mixed-explicit-owner-fieldset:valid`,
		`#mixed-explicit-owner-checkbox:valid`,
		`#mixed-barred-form:invalid`,
		`#mixed-disabled-fieldset:invalid`,
		`#mixed-independent-form:invalid`,
		`#mixed-independent-fieldset:invalid`,
		`#mixed-barred-datalist-checkbox:valid`,
		`#mixed-barred-datalist-checkbox:invalid`,
		`#mixed-barred-datalist-textarea:valid`,
		`#mixed-barred-datalist-textarea:invalid`,
		`#mixed-barred-disabled-checkbox:valid`,
		`#mixed-barred-disabled-checkbox:invalid`,
	} {
		if got := findCSSMatch(doc.root, selector); got != nil {
			t.Errorf("findCSSMatch(%q) unexpectedly matched #%s", selector, attribute(got, "id"))
		}
	}
}


func TestCSSRadioGroupsRespectDisabledMembersAndFormOwnerPartitions(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body>
		<form id="disabled-peer-group-form">
			<fieldset id="disabled-peer-group-fieldset">
				<input id="enabled-required-radio" type="radio" name="shared-disabled-peer" required>
				<fieldset disabled>
					<legend>Disabled peer</legend>
					<input id="disabled-checked-radio-peer" type="radio" name="shared-disabled-peer" checked>
				</fieldset>
			</fieldset>
		</form>

		<form id="disabled-required-group-form">
			<fieldset id="disabled-required-group-fieldset" disabled>
				<legend>Disabled required member</legend>
				<input id="disabled-required-radio-member" type="radio" name="disabled-required-group" required>
			</fieldset>
			<input id="enabled-checked-radio-peer" type="radio" name="disabled-required-group" checked>
		</form>

		<form id="partitioned-required-radio-form">
			<input id="partitioned-required-radio" type="radio" name="partitioned-disabled" required>
		</form>
		<form id="partitioned-disabled-peer-form">
			<fieldset disabled>
				<legend>Other owner</legend>
				<input id="partitioned-disabled-checked-peer" type="radio" name="partitioned-disabled" checked>
			</fieldset>
		</form>
	</body></html>`))
	if err != nil {
		t.Fatal(err)
	}

	for _, selector := range []string{
		`#enabled-required-radio:valid`,
		`#disabled-peer-group-form:valid`,
		`#disabled-peer-group-fieldset:valid`,
		`#disabled-required-group-form:valid`,
		`#enabled-checked-radio-peer:valid`,
		`#partitioned-required-radio:invalid`,
		`#partitioned-required-radio-form:invalid`,
		`#partitioned-disabled-peer-form:valid`,
	} {
		if got := findCSSMatch(doc.root, selector); got == nil {
			t.Errorf("findCSSMatch(%q) = nil, want a match", selector)
		}
	}
	for _, selector := range []string{
		`#enabled-required-radio:invalid`,
		`#disabled-peer-group-form:invalid`,
		`#disabled-peer-group-fieldset:invalid`,
		`#disabled-checked-radio-peer:valid`,
		`#disabled-checked-radio-peer:invalid`,
		`#disabled-required-radio-member:valid`,
		`#disabled-required-radio-member:invalid`,
		`#disabled-required-group-form:invalid`,
		`#enabled-checked-radio-peer:invalid`,
		`#partitioned-required-radio:valid`,
		`#partitioned-required-radio-form:valid`,
		`#partitioned-disabled-checked-peer:valid`,
		`#partitioned-disabled-checked-peer:invalid`,
	} {
		if got := findCSSMatch(doc.root, selector); got != nil {
			t.Errorf("findCSSMatch(%q) unexpectedly matched #%s", selector, attribute(got, "id"))
		}
	}
}


func TestCSSRequiredCheckboxAndRadioGroupsRemainIsolated(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body>
		<form id="checkbox-radio-isolation-form">
			<fieldset id="checkbox-radio-isolation-fieldset">
				<input id="checked-checkbox-shared-name" type="checkbox" name="shared" required checked>
				<input id="required-radio-shared-name" type="radio" name="shared" required>
				<input id="checked-radio-other-name" type="radio" name="other" required checked>
				<input id="required-checkbox-other-name" type="checkbox" name="other" required>
				<input id="second-required-checkbox-shared-name" type="checkbox" name="shared" required>
			</fieldset>
		</form>
		<form id="independent-radio-form">
			<input id="required-radio-peer-a" type="radio" name="independent" required>
			<input id="checked-radio-peer-b" type="radio" name="independent" checked>
		</form>
	</body></html>`))
	if err != nil {
		t.Fatal(err)
	}

	for _, selector := range []string{
		`#checked-checkbox-shared-name:valid`,
		`#required-radio-shared-name:invalid`,
		`#checked-radio-other-name:valid`,
		`#required-checkbox-other-name:invalid`,
		`#second-required-checkbox-shared-name:invalid`,
		`#checkbox-radio-isolation-form:invalid`,
		`#checkbox-radio-isolation-fieldset:invalid`,
		`#required-radio-peer-a:valid`,
		`#checked-radio-peer-b:valid`,
		`#independent-radio-form:valid`,
	} {
		if got := findCSSMatch(doc.root, selector); got == nil {
			t.Errorf("findCSSMatch(%q) = nil, want a match", selector)
		}
	}
	for _, selector := range []string{
		`#checked-checkbox-shared-name:invalid`,
		`#required-radio-shared-name:valid`,
		`#checked-radio-other-name:invalid`,
		`#required-checkbox-other-name:valid`,
		`#second-required-checkbox-shared-name:valid`,
		`#checkbox-radio-isolation-form:valid`,
		`#checkbox-radio-isolation-fieldset:valid`,
		`#required-radio-peer-a:invalid`,
		`#checked-radio-peer-b:invalid`,
		`#independent-radio-form:invalid`,
	} {
		if got := findCSSMatch(doc.root, selector); got != nil {
			t.Errorf("findCSSMatch(%q) unexpectedly matched #%s", selector, attribute(got, "id"))
		}
	}
}


func TestCSSCompoundFormStatePseudoClassSelectors(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body>
		<form id="compound-form">
			<fieldset id="compound-fieldset">
				<input id="compound-required-invalid" type="text" required>
				<input id="compound-disabled-required" type="checkbox" required checked disabled>
				<input id="compound-optional-valid" type="text">
				<input id="compound-barred-required" type="range" required>
			</fieldset>
		</form>
	</body></html>`))
	if err != nil {
		t.Fatal(err)
	}

	for _, selector := range []string{
		`#compound-required-invalid:required:invalid`,
		`#compound-disabled-required:disabled:required`,
		`#compound-optional-valid:optional:valid`,
		`#compound-form:invalid`,
		`#compound-fieldset:invalid`,
	} {
		if got := findCSSMatch(doc.root, selector); got == nil {
			t.Errorf("findCSSMatch(%q) = nil, want a match", selector)
		}
	}
	for _, selector := range []string{
		`#compound-required-invalid:required:valid`,
		`#compound-required-invalid:optional:invalid`,
		`#compound-disabled-required:enabled:required`,
		`#compound-disabled-required:required:valid`,
		`#compound-optional-valid:required:valid`,
		`#compound-optional-valid:optional:invalid`,
		`#compound-barred-required:required`,
		`#compound-barred-required:optional`,
		`#compound-form:valid`,
		`#compound-fieldset:valid`,
	} {
		if got := findCSSMatch(doc.root, selector); got != nil {
			t.Errorf("findCSSMatch(%q) unexpectedly matched #%s", selector, attribute(got, "id"))
		}
	}
}


func TestCSSRequiredSelectPlaceholderSizeAndNestedOwnerAggregates(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body>
		<form id="select-size-one-owner"></form>
		<form id="select-size-two-owner"></form>

		<fieldset id="select-size-one-outer-fieldset">
			<fieldset id="select-size-one-inner-fieldset">
				<select id="select-size-one-placeholder" required form="select-size-one-owner">
					<option value="" selected>Choose</option>
					<option value="ready">Ready</option>
				</select>
			</fieldset>
		</fieldset>

		<fieldset id="select-size-two-outer-fieldset">
			<fieldset id="select-size-two-inner-fieldset">
				<select id="select-size-two-empty-selection" required size="2" form="select-size-two-owner">
					<option value="" selected>Choose</option>
					<option value="ready">Ready</option>
				</select>
			</fieldset>
		</fieldset>
	</body></html>`))
	if err != nil {
		t.Fatal(err)
	}

	for _, selector := range []string{
		`#select-size-one-placeholder:invalid`,
		`#select-size-one-owner:invalid`,
		`#select-size-one-inner-fieldset:invalid`,
		`#select-size-one-outer-fieldset:invalid`,
	} {
		if got := findCSSMatch(doc.root, selector); got == nil {
			t.Errorf("findCSSMatch(%q) = nil, want a match", selector)
		}
	}
	for _, selector := range []string{
		`#select-size-one-placeholder:valid`,
		`#select-size-one-owner:valid`,
		`#select-size-one-inner-fieldset:valid`,
		`#select-size-one-outer-fieldset:valid`,
		`#select-size-two-empty-selection:invalid`,
		`#select-size-two-owner:invalid`,
		`#select-size-two-inner-fieldset:invalid`,
		`#select-size-two-outer-fieldset:invalid`,
	} {
		if got := findCSSMatch(doc.root, selector); got != nil {
			t.Errorf("findCSSMatch(%q) unexpectedly matched #%s", selector, attribute(got, "id"))
		}
	}
	for _, selector := range []string{
		`#select-size-two-empty-selection:valid`,
		`#select-size-two-owner:valid`,
		`#select-size-two-inner-fieldset:valid`,
		`#select-size-two-outer-fieldset:valid`,
	} {
		if got := findCSSMatch(doc.root, selector); got == nil {
			t.Errorf("findCSSMatch(%q) = nil, want a match", selector)
		}
	}
}


func TestCSSFormStatePseudoClassSelectorListBranchesStayIndependent(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body>
		<form id="selector-list-form">
			<fieldset id="selector-list-fieldset">
				<input id="selector-list-required-invalid" type="text" required>
				<input id="selector-list-optional-valid" type="text">
				<input id="selector-list-barred-required-type" type="range" required>
				<input id="selector-list-disabled-required" type="text" required disabled>
			</fieldset>
		</form>
	</body></html>`))
	if err != nil {
		t.Fatal(err)
	}

	for _, selector := range []string{
		`#selector-list-required-invalid:required:invalid, #selector-list-optional-valid:optional:valid`,
		`#selector-list-required-invalid:required:invalid, #selector-list-optional-valid:optional:valid, #selector-list-barred-required-type:required`,
		`#selector-list-form:invalid`,
		`#selector-list-fieldset:invalid`,
	} {
		if got := findCSSMatch(doc.root, selector); got == nil {
			t.Errorf("findCSSMatch(%q) = nil, want a match", selector)
		}
	}
	for _, selector := range []string{
		`#selector-list-barred-required-type:required:invalid, #selector-list-barred-required-type:optional:valid`,
		`#selector-list-disabled-required:required:invalid, #selector-list-disabled-required:optional:valid`,
		`#selector-list-optional-valid:required:invalid`,
		`#selector-list-required-invalid:optional:valid`,
		`#selector-list-form:valid`,
		`#selector-list-fieldset:valid`,
	} {
		if got := findCSSMatch(doc.root, selector); got != nil {
			t.Errorf("findCSSMatch(%q) unexpectedly matched #%s", selector, attribute(got, "id"))
		}
	}
}


func TestCSSRequiredReadonlyDisabledAndValidityStatesRemainIndependent(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body>
		<form id="cross-family-form">
			<fieldset id="cross-family-fieldset">
				<input id="readonly-required-text" type="text" required readonly>
				<textarea id="readonly-required-textarea" required readonly></textarea>
				<input id="readonly-required-checkbox" type="checkbox" required readonly>
				<input id="disabled-required-text" type="text" required disabled>
				<input id="disabled-optional-text" type="text" disabled>
			</fieldset>
		</form>
	</body></html>`))
	if err != nil {
		t.Fatal(err)
	}

	for _, selector := range []string{
		`#readonly-required-text:required`,
		`#readonly-required-textarea:required`,
		`#readonly-required-checkbox:required`,
		`#readonly-required-checkbox:invalid`,
		`#disabled-required-text:required`,
		`#disabled-optional-text:optional`,
		`#cross-family-form:invalid`,
		`#cross-family-fieldset:invalid`,
	} {
		if got := findCSSMatch(doc.root, selector); got == nil {
			t.Errorf("findCSSMatch(%q) = nil, want a match", selector)
		}
	}
	for _, selector := range []string{
		`#readonly-required-text:optional`,
		`#readonly-required-text:valid`,
		`#readonly-required-text:invalid`,
		`#readonly-required-textarea:valid`,
		`#readonly-required-textarea:invalid`,
		`#readonly-required-checkbox:valid`,
		`#disabled-required-text:optional`,
		`#disabled-required-text:valid`,
		`#disabled-required-text:invalid`,
		`#disabled-optional-text:required`,
		`#disabled-optional-text:valid`,
		`#disabled-optional-text:invalid`,
		`#cross-family-form:valid`,
		`#cross-family-fieldset:valid`,
	} {
		if got := findCSSMatch(doc.root, selector); got != nil {
			t.Errorf("findCSSMatch(%q) unexpectedly matched #%s", selector, attribute(got, "id"))
		}
	}
}


func TestCSSAggregateValiditySeparatesMixedBarredDescendantsFromExplicitOwners(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body>
		<form id="ancestor-form">
			<fieldset id="mixed-outer-fieldset">
				<fieldset id="mixed-inner-fieldset">
					<input id="mixed-readonly-required" type="text" required readonly>
					<input id="mixed-disabled-required" type="text" required disabled>
					<datalist id="mixed-barred-list">
						<input id="mixed-datalist-required" type="text" required>
					</datalist>
					<input id="mixed-explicit-owner-invalid" type="text" required form="explicit-form">
				</fieldset>
			</fieldset>
		</form>
		<form id="explicit-form"></form>
	</body></html>`))
	if err != nil {
		t.Fatal(err)
	}

	for _, selector := range []string{
		`#ancestor-form:valid`,
		`#explicit-form:invalid`,
		`#mixed-outer-fieldset:invalid`,
		`#mixed-inner-fieldset:invalid`,
		`#mixed-readonly-required:required`,
		`#mixed-readonly-required:read-only`,
		`#mixed-disabled-required:required`,
		`#mixed-disabled-required:disabled`,
		`#mixed-explicit-owner-invalid:invalid`,
		`#mixed-datalist-required:not(:valid):not(:invalid)`,
	} {
		if got := findCSSMatch(doc.root, selector); got == nil {
			t.Errorf("findCSSMatch(%q) = nil, want a match", selector)
		}
	}
	for _, selector := range []string{
		`#ancestor-form:invalid`,
		`#explicit-form:valid`,
		`#mixed-outer-fieldset:valid`,
		`#mixed-inner-fieldset:valid`,
		`#mixed-readonly-required:valid`,
		`#mixed-readonly-required:invalid`,
		`#mixed-disabled-required:valid`,
		`#mixed-disabled-required:invalid`,
		`#mixed-datalist-required:valid`,
		`#mixed-datalist-required:invalid`,
		`#mixed-explicit-owner-invalid:valid`,
	} {
		if got := findCSSMatch(doc.root, selector); got != nil {
			t.Errorf("findCSSMatch(%q) unexpectedly matched #%s", selector, attribute(got, "id"))
		}
	}
}


func TestCSSRequiredSelectCheckboxAndRadioAggregateValidityMatrix(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body>
		<form id="mixed-required-invalid-form">
			<fieldset id="mixed-required-invalid-fieldset">
				<select id="mixed-required-invalid-select" required>
					<option value="" selected>Choose</option>
					<option value="ready">Ready</option>
				</select>
				<input id="mixed-required-invalid-checkbox" type="checkbox" required>
				<input id="mixed-required-invalid-radio-a" type="radio" name="mixed-choice" required>
				<input id="mixed-required-invalid-radio-b" type="radio" name="mixed-choice">
			</fieldset>
		</form>

		<form id="mixed-required-valid-form">
			<fieldset id="mixed-required-valid-fieldset">
				<select id="mixed-required-valid-select" required>
					<option value="">Choose</option>
					<option value="ready" selected>Ready</option>
				</select>
				<input id="mixed-required-valid-checkbox" type="checkbox" required checked>
				<input id="mixed-required-valid-radio-a" type="radio" name="valid-choice" required>
				<input id="mixed-required-valid-radio-b" type="radio" name="valid-choice" checked>
			</fieldset>
		</form>
	</body></html>`))
	if err != nil {
		t.Fatal(err)
	}

	for _, selector := range []string{
		`#mixed-required-invalid-select:invalid`,
		`#mixed-required-invalid-checkbox:invalid`,
		`#mixed-required-invalid-radio-a:invalid`,
		`#mixed-required-invalid-radio-b:invalid`,
		`#mixed-required-invalid-form:invalid`,
		`#mixed-required-invalid-fieldset:invalid`,
		`#mixed-required-valid-select:valid`,
		`#mixed-required-valid-checkbox:valid`,
		`#mixed-required-valid-radio-a:valid`,
		`#mixed-required-valid-radio-b:valid`,
		`#mixed-required-valid-form:valid`,
		`#mixed-required-valid-fieldset:valid`,
	} {
		if got := findCSSMatch(doc.root, selector); got == nil {
			t.Errorf("findCSSMatch(%q) = nil, want a match", selector)
		}
	}
	for _, selector := range []string{
		`#mixed-required-invalid-select:valid`,
		`#mixed-required-invalid-checkbox:valid`,
		`#mixed-required-invalid-radio-a:valid`,
		`#mixed-required-invalid-radio-b:valid`,
		`#mixed-required-invalid-form:valid`,
		`#mixed-required-invalid-fieldset:valid`,
		`#mixed-required-valid-select:invalid`,
		`#mixed-required-valid-checkbox:invalid`,
		`#mixed-required-valid-radio-a:invalid`,
		`#mixed-required-valid-radio-b:invalid`,
		`#mixed-required-valid-form:invalid`,
		`#mixed-required-valid-fieldset:invalid`,
	} {
		if got := findCSSMatch(doc.root, selector); got != nil {
			t.Errorf("findCSSMatch(%q) unexpectedly matched #%s", selector, attribute(got, "id"))
		}
	}
}


func TestCSSNumericStepMismatchRespectsExplicitOwnerAndAncestorFieldset(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body>
		<form id="numeric-ancestor-form">
			<fieldset id="numeric-outer-fieldset">
				<fieldset id="numeric-inner-fieldset">
					<input id="numeric-explicit-owner-mismatch" type="number" min="0" step="2" value="3" form="numeric-explicit-form">
					<input id="numeric-disabled-mismatch" type="number" min="0" step="2" value="3" disabled>
					<input id="numeric-aligned" type="number" min="0" step="2" value="4">
				</fieldset>
			</fieldset>
		</form>
		<form id="numeric-explicit-form"></form>
	</body></html>`))
	if err != nil {
		t.Fatal(err)
	}

	for _, selector := range []string{
		`#numeric-ancestor-form:valid`,
		`#numeric-explicit-form:invalid`,
		`#numeric-outer-fieldset:invalid`,
		`#numeric-inner-fieldset:invalid`,
		`#numeric-explicit-owner-mismatch:invalid`,
		`#numeric-disabled-mismatch:disabled`,
		`#numeric-aligned:valid`,
	} {
		if got := findCSSMatch(doc.root, selector); got == nil {
			t.Errorf("findCSSMatch(%q) = nil, want a match", selector)
		}
	}
	for _, selector := range []string{
		`#numeric-ancestor-form:invalid`,
		`#numeric-explicit-form:valid`,
		`#numeric-outer-fieldset:valid`,
		`#numeric-inner-fieldset:valid`,
		`#numeric-explicit-owner-mismatch:valid`,
		`#numeric-disabled-mismatch:valid`,
		`#numeric-disabled-mismatch:invalid`,
		`#numeric-aligned:invalid`,
	} {
		if got := findCSSMatch(doc.root, selector); got != nil {
			t.Errorf("findCSSMatch(%q) unexpectedly matched #%s", selector, attribute(got, "id"))
		}
	}
}


func TestCSSFormStateCrossFamilyPseudoClassMatrix(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body>
		<form id="cross-family-form">
			<fieldset id="cross-family-fieldset">
				<input id="cross-family-required-invalid" type="text" required>
				<input id="cross-family-required-checked" type="checkbox" required checked>
				<input id="cross-family-range-invalid" type="number" min="0" max="10" value="12">
				<input id="cross-family-disabled-range" type="number" min="0" max="10" value="12" disabled>
				<input id="cross-family-readonly-required" type="text" required readonly>
				<input id="cross-family-optional-valid" type="text">
			</fieldset>
		</form>
	</body></html>`))
	if err != nil {
		t.Fatal(err)
	}

	for _, selector := range []string{
		`#cross-family-required-invalid:required:invalid`,
		`#cross-family-required-checked:required:valid:checked`,
		`#cross-family-range-invalid:out-of-range:invalid`,
		`#cross-family-disabled-range:disabled`,
		`#cross-family-readonly-required:required:read-only`,
		`#cross-family-optional-valid:optional:valid`,
		`#cross-family-form:invalid`,
		`#cross-family-fieldset:invalid`,
		`#cross-family-required-invalid:required:invalid, #cross-family-range-invalid:out-of-range:invalid`,
	} {
		if got := findCSSMatch(doc.root, selector); got == nil {
			t.Errorf("findCSSMatch(%q) = nil, want a match", selector)
		}
	}
	for _, selector := range []string{
		`#cross-family-required-invalid:required:valid`,
		`#cross-family-required-checked:required:invalid`,
		`#cross-family-range-invalid:in-range`,
		`#cross-family-disabled-range:out-of-range`,
		`#cross-family-disabled-range:invalid`,
		`#cross-family-readonly-required:valid`,
		`#cross-family-readonly-required:invalid`,
		`#cross-family-optional-valid:required`,
		`#cross-family-form:valid`,
		`#cross-family-fieldset:valid`,
	} {
		if got := findCSSMatch(doc.root, selector); got != nil {
			t.Errorf("findCSSMatch(%q) unexpectedly matched #%s", selector, attribute(got, "id"))
		}
	}
}


func TestCSSNumericBoundsAndStepMismatchRemainIndependentInAggregateValidity(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body>
		<form id="in-range-step-mismatch-form">
			<fieldset id="in-range-step-mismatch-fieldset">
				<input id="in-range-step-mismatch" type="number" min="1" max="6" step="2" value="6">
			</fieldset>
		</form>
		<form id="out-of-range-step-mismatch-form">
			<fieldset id="out-of-range-step-mismatch-fieldset">
				<input id="out-of-range-step-mismatch" type="number" min="1" max="6" step="2" value="7">
			</fieldset>
		</form>
		<form id="step-any-in-range-form">
			<fieldset id="step-any-in-range-fieldset">
				<input id="step-any-in-range" type="number" min="1" max="6" step="any" value="6">
			</fieldset>
		</form>
	</body></html>`))
	if err != nil {
		t.Fatal(err)
	}

	for _, selector := range []string{
		`#in-range-step-mismatch:in-range`,
		`#in-range-step-mismatch:invalid`,
		`#in-range-step-mismatch-form:invalid`,
		`#in-range-step-mismatch-fieldset:invalid`,
		`#out-of-range-step-mismatch:out-of-range`,
		`#out-of-range-step-mismatch:invalid`,
		`#out-of-range-step-mismatch-form:invalid`,
		`#out-of-range-step-mismatch-fieldset:invalid`,
		`#step-any-in-range:in-range`,
		`#step-any-in-range:valid`,
		`#step-any-in-range-form:valid`,
		`#step-any-in-range-fieldset:valid`,
	} {
		if got := findCSSMatch(doc.root, selector); got == nil {
			t.Errorf("findCSSMatch(%q) = nil, want a match", selector)
		}
	}
	for _, selector := range []string{
		`#in-range-step-mismatch:out-of-range`,
		`#in-range-step-mismatch:valid`,
		`#out-of-range-step-mismatch:in-range`,
		`#out-of-range-step-mismatch:valid`,
		`#step-any-in-range:out-of-range`,
		`#step-any-in-range:invalid`,
		`#step-any-in-range-form:invalid`,
		`#step-any-in-range-fieldset:invalid`,
	} {
		if got := findCSSMatch(doc.root, selector); got != nil {
			t.Errorf("findCSSMatch(%q) unexpectedly matched #%s", selector, attribute(got, "id"))
		}
	}
}

func TestCSSConstraintValidationUsesCaseInsensitiveInputTypeValues(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body>
		<form id="mixed-owner">
			<fieldset id="mixed-fieldset">
				<input id="uppercase-readonly-text" type="TEXT" required readonly>
				<input id="uppercase-readonly-checkbox" type="CHECKBOX" required readonly>
				<input id="uppercase-hidden" type="HIDDEN" required>
			</fieldset>
		</form>
		<form id="hidden-only-owner">
			<input id="uppercase-hidden-only" type="HIDDEN" required>
		</form>
	</body></html>`))
	if err != nil {
		t.Fatal(err)
	}

	for _, selector := range []string{
		`#uppercase-readonly-checkbox:invalid`,
		`#mixed-fieldset:invalid`,
		`#mixed-owner:invalid`,
		`#hidden-only-owner:valid`,
	} {
		if got := findCSSMatch(doc.root, selector); got == nil {
			t.Errorf("findCSSMatch(%q) = nil, want a match", selector)
		}
	}
	for _, selector := range []string{
		`#uppercase-readonly-text:invalid`,
		`#uppercase-readonly-text:valid`,
		`#uppercase-readonly-checkbox:valid`,
		`#uppercase-hidden:valid`,
		`#uppercase-hidden:invalid`,
		`#mixed-fieldset:valid`,
		`#mixed-owner:valid`,
		`#uppercase-hidden-only:valid`,
		`#uppercase-hidden-only:invalid`,
		`#hidden-only-owner:invalid`,
	} {
		if got := findCSSMatch(doc.root, selector); got != nil {
			t.Errorf("findCSSMatch(%q) unexpectedly matched", selector)
		}
	}
}

func TestCSSRequiredRadioGroupsMatchNamesCaseSensitively(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body>
		<form id="case-distinct-radio-form">
			<input id="required-uppercase-radio" type="radio" name="Choice" required>
			<input id="checked-lowercase-radio" type="radio" name="choice" checked>
		</form>
		<form id="case-exact-radio-form">
			<input id="required-exact-radio" type="radio" name="Choice" required>
			<input id="checked-exact-radio" type="radio" name="Choice" checked>
		</form>
	</body></html>`))
	if err != nil {
		t.Fatal(err)
	}

	for _, selector := range []string{
		`#required-uppercase-radio:invalid`,
		`#checked-lowercase-radio:valid`,
		`#case-distinct-radio-form:invalid`,
		`#required-exact-radio:valid`,
		`#checked-exact-radio:valid`,
		`#case-exact-radio-form:valid`,
	} {
		if got := findCSSMatch(doc.root, selector); got == nil {
			t.Errorf("findCSSMatch(%q) = nil, want a match", selector)
		}
	}
	for _, selector := range []string{
		`#required-uppercase-radio:valid`,
		`#checked-lowercase-radio:invalid`,
		`#case-distinct-radio-form:valid`,
		`#required-exact-radio:invalid`,
		`#checked-exact-radio:invalid`,
		`#case-exact-radio-form:invalid`,
	} {
		if got := findCSSMatch(doc.root, selector); got != nil {
			t.Errorf("findCSSMatch(%q) unexpectedly matched", selector)
		}
	}
}

func TestCSSRadioGroupsRespectCaseSensitiveExplicitFormOwnerIDs(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body>
		<form id="CaseOwner">
			<input id="checked-radio-real-owner" type="radio" name="shared-choice" form="CaseOwner" checked>
		</form>
		<input id="required-radio-unresolved-owner" type="radio" name="shared-choice" form="caseowner" required>
	</body></html>`))
	if err != nil {
		t.Fatal(err)
	}

	for _, selector := range []string{
		`#checked-radio-real-owner:valid`,
		`#CaseOwner:valid`,
		`#required-radio-unresolved-owner:invalid`,
	} {
		if got := findCSSMatch(doc.root, selector); got == nil {
			t.Errorf("findCSSMatch(%q) = nil, want a match", selector)
		}
	}
	for _, selector := range []string{
		`#checked-radio-real-owner:invalid`,
		`#CaseOwner:invalid`,
		`#required-radio-unresolved-owner:valid`,
	} {
		if got := findCSSMatch(doc.root, selector); got != nil {
			t.Errorf("findCSSMatch(%q) unexpectedly matched", selector)
		}
	}
}

func TestCSSRequiredRadioGroupsIncludeUnownedPeersButNotFormOwnedPeers(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body>
		<input id="unowned-required-radio" type="radio" name="shared-unowned" required>
		<input id="unowned-checked-radio" type="radio" name="shared-unowned" checked>

		<form id="separate-form-owner"></form>
		<input id="form-owned-required-radio" type="radio" name="shared-owned" form="separate-form-owner" required>
		<input id="unowned-checked-same-name" type="radio" name="shared-owned" checked>
	</body></html>`))
	if err != nil {
		t.Fatal(err)
	}

	for _, selector := range []string{
		`#unowned-required-radio:valid`,
		`#unowned-checked-radio:valid`,
		`#form-owned-required-radio:invalid`,
		`#separate-form-owner:invalid`,
		`#unowned-checked-same-name:valid`,
	} {
		if got := findCSSMatch(doc.root, selector); got == nil {
			t.Errorf("findCSSMatch(%q) = nil, want a match", selector)
		}
	}
	for _, selector := range []string{
		`#unowned-required-radio:invalid`,
		`#unowned-checked-radio:invalid`,
		`#form-owned-required-radio:valid`,
		`#separate-form-owner:valid`,
	} {
		if got := findCSSMatch(doc.root, selector); got != nil {
			t.Errorf("findCSSMatch(%q) unexpectedly matched", selector)
		}
	}
}

func TestCSSRequiredRadioGroupsRespectNestedDisabledFieldsetLegendExceptions(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body>
		<form id="nested-legend-satisfied-owner"></form>
		<form id="nested-legend-required-owner"></form>
		<form id="nested-legend-unrelated-owner"></form>

		<fieldset id="outer-disabled-radio-fieldset" disabled>
			<legend>
				<fieldset id="nested-satisfied-radio-fieldset" disabled>
					<legend>
						<input id="nested-legend-satisfied-required" type="radio" name="shared-choice" form="nested-legend-satisfied-owner" required>
					</legend>
					<input id="nested-satisfied-disabled-peer" type="radio" name="shared-choice" form="nested-legend-satisfied-owner" checked>
				</fieldset>
				<fieldset id="nested-isolated-radio-fieldset" disabled>
					<legend>
						<input id="nested-legend-isolated-required" type="radio" name="shared-choice" form="nested-legend-required-owner" required>
					</legend>
				</fieldset>
			</legend>
		</fieldset>

		<input id="nested-satisfied-external-checked" type="radio" name="shared-choice" form="nested-legend-satisfied-owner" checked>
		<input id="nested-unrelated-external-checked" type="radio" name="shared-choice" form="nested-legend-unrelated-owner" checked>
	</body></html>`))
	if err != nil {
		t.Fatal(err)
	}

	for _, selector := range []string{
		`#nested-legend-satisfied-required:valid`,
		`#nested-satisfied-radio-fieldset:valid`,
		`#nested-legend-satisfied-owner:valid`,
		`#nested-legend-isolated-required:invalid`,
		`#nested-isolated-radio-fieldset:invalid`,
		`#nested-legend-required-owner:invalid`,
		`#outer-disabled-radio-fieldset:invalid`,
		`#nested-satisfied-external-checked:valid`,
		`#nested-unrelated-external-checked:valid`,
	} {
		if got := findCSSMatch(doc.root, selector); got == nil {
			t.Errorf("findCSSMatch(%q) = nil, want a match", selector)
		}
	}
	for _, selector := range []string{
		`#nested-legend-satisfied-required:invalid`,
		`#nested-legend-satisfied-required:disabled`,
		`#nested-satisfied-radio-fieldset:invalid`,
		`#nested-legend-isolated-required:valid`,
		`#nested-legend-isolated-required:disabled`,
		`#nested-isolated-radio-fieldset:valid`,
		`#nested-legend-required-owner:valid`,
		`#outer-disabled-radio-fieldset:valid`,
	} {
		if got := findCSSMatch(doc.root, selector); got != nil {
			t.Errorf("findCSSMatch(%q) unexpectedly matched", selector)
		}
	}
}

func TestCSSDisabledStatePseudoClassesRespectNestedFieldsetLegendAndFormOwners(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body>
		<form id="external-owner"></form>
		<form id="other-owner"></form>
		<fieldset id="outer-disabled" disabled>
			<legend>
				<fieldset id="nested-disabled-in-first-legend" disabled>
					<legend>
						<input id="legend-text-external-owner" type="text" form="external-owner">
						<input id="legend-checkbox-external-owner" type="checkbox" form="external-owner">
						<input id="legend-radio-other-owner" type="radio" form="other-owner">
						<textarea id="legend-textarea-external-owner" form="external-owner"></textarea>
						<select id="legend-select-other-owner" form="other-owner"><option>one</option></select>
					</legend>
					<input id="nested-after-legend" type="text" form="external-owner">
				</fieldset>
			</legend>
			<legend>
				<fieldset id="nested-disabled-in-later-legend" disabled>
					<legend><input id="inner-legend-but-outer-disabled" type="text" form="external-owner"></legend>
					<input id="inner-after-legend" type="checkbox" form="other-owner">
				</fieldset>
			</legend>
			<input id="outer-disabled-control" type="radio" form="external-owner">
		</fieldset>
	</body></html>`))
	if err != nil {
		t.Fatal(err)
	}

	for _, selector := range []string{
		`#legend-text-external-owner:enabled`,
		`#legend-checkbox-external-owner:enabled`,
		`#legend-radio-other-owner:enabled`,
		`#legend-textarea-external-owner:enabled`,
		`#legend-select-other-owner:enabled`,
		`#nested-disabled-in-first-legend:disabled`,
		`#nested-disabled-in-later-legend:disabled`,
		`#inner-legend-but-outer-disabled:disabled`,
		`#inner-after-legend:disabled`,
		`#nested-after-legend:disabled`,
		`#outer-disabled-control:disabled`,
		`#outer-disabled:disabled`,
	} {
		if got := findCSSMatch(doc.root, selector); got == nil {
			t.Errorf("findCSSMatch(%q) = nil, want a match", selector)
		}
	}
	for _, selector := range []string{
		`#legend-text-external-owner:disabled`,
		`#legend-checkbox-external-owner:disabled`,
		`#legend-radio-other-owner:disabled`,
		`#legend-textarea-external-owner:disabled`,
		`#legend-select-other-owner:disabled`,
		`#nested-disabled-in-first-legend:enabled`,
		`#inner-legend-but-outer-disabled:enabled`,
		`#nested-after-legend:enabled`,
		`#inner-after-legend:enabled`,
		`#outer-disabled-control:enabled`,
		`#external-owner:disabled`,
		`#other-owner:disabled`,
	} {
		if got := findCSSMatch(doc.root, selector); got != nil {
			t.Errorf("findCSSMatch(%q) unexpectedly matched", selector)
		}
	}
}

func TestCSSDisabledAndEditabilityPseudoClassesComposeAcrossNestedFieldsets(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body>
		<fieldset id="outer-disabled-editability" disabled>
			<legend>
				<fieldset id="inner-disabled-editability" disabled>
					<legend>
						<input id="inner-first-legend-editable" type="text">
						<input id="inner-first-legend-readonly" type="text" readonly>
						<input id="inner-first-legend-checkbox" type="checkbox">
					</legend>
					<input id="inner-after-first-legend" type="text">
				</fieldset>
			</legend>
			<legend>
				<fieldset id="later-outer-legend-inner-disabled" disabled>
					<legend><input id="later-outer-legend-inner-first" type="text"></legend>
				</fieldset>
			</legend>
			<input id="outer-disabled-editability-control" type="text">
		</fieldset>
	</body></html>`))
	if err != nil {
		t.Fatal(err)
	}

	for _, selector := range []string{
		`#inner-first-legend-editable:enabled`,
		`#inner-first-legend-editable:read-write`,
		`#inner-first-legend-readonly:enabled`,
		`#inner-first-legend-readonly:read-only`,
		`#inner-first-legend-checkbox:enabled`,
		`#inner-first-legend-checkbox:read-only`,
		`#inner-after-first-legend:disabled`,
		`#inner-after-first-legend:read-only`,
		`#later-outer-legend-inner-first:disabled`,
		`#later-outer-legend-inner-first:read-only`,
		`#outer-disabled-editability-control:disabled`,
		`#outer-disabled-editability-control:read-only`,
	} {
		if got := findCSSMatch(doc.root, selector); got == nil {
			t.Errorf("findCSSMatch(%q) = nil, want a match", selector)
		}
	}
	for _, selector := range []string{
		`#inner-first-legend-editable:disabled`,
		`#inner-first-legend-editable:read-only`,
		`#inner-first-legend-readonly:disabled`,
		`#inner-first-legend-readonly:read-write`,
		`#inner-first-legend-checkbox:disabled`,
		`#inner-first-legend-checkbox:read-write`,
		`#inner-after-first-legend:enabled`,
		`#inner-after-first-legend:read-write`,
		`#later-outer-legend-inner-first:enabled`,
		`#later-outer-legend-inner-first:read-write`,
		`#outer-disabled-editability-control:enabled`,
		`#outer-disabled-editability-control:read-write`,
	} {
		if got := findCSSMatch(doc.root, selector); got != nil {
			t.Errorf("findCSSMatch(%q) unexpectedly matched", selector)
		}
	}
}

func TestCSSContentEditableStateIsIndependentOfDisabledFieldset(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body>
		<fieldset id="disabled-editing-fieldset" disabled>
			<div id="editing-host" contenteditable="true">
				<span id="editable-descendant">Editable</span>
				<span id="readonly-island" contenteditable="false">
					<span id="readonly-island-descendant">Not editable</span>
					<span id="nested-editable-island" contenteditable="plaintext-only">Editable again</span>
				</span>
				<input id="form-control-in-editing-host" type="text">
			</div>
			<div id="non-editable-sibling">Not editable</div>
		</fieldset>
	</body></html>`))
	if err != nil {
		t.Fatal(err)
	}

	for _, selector := range []string{
		`#editing-host:read-write`,
		`#editable-descendant:read-write`,
		`#nested-editable-island:read-write`,
		`#readonly-island:read-only`,
		`#readonly-island-descendant:read-only`,
		`#form-control-in-editing-host:disabled`,
		`#form-control-in-editing-host:read-only`,
		`#non-editable-sibling:read-only`,
		`#disabled-editing-fieldset:disabled`,
	} {
		if got := findCSSMatch(doc.root, selector); got == nil {
			t.Errorf("findCSSMatch(%q) = nil, want a match", selector)
		}
	}
	for _, selector := range []string{
		`#editing-host:read-only`,
		`#editable-descendant:read-only`,
		`#nested-editable-island:read-only`,
		`#readonly-island:read-write`,
		`#readonly-island-descendant:read-write`,
		`#form-control-in-editing-host:enabled`,
		`#form-control-in-editing-host:read-write`,
		`#non-editable-sibling:read-write`,
	} {
		if got := findCSSMatch(doc.root, selector); got != nil {
			t.Errorf("findCSSMatch(%q) unexpectedly matched", selector)
		}
	}
}

func TestCSSContentEditableDoesNotOverrideNativeInputAndTextareaEditability(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body>
		<div contenteditable="true">
			<input id="editable-text-control" type="text" contenteditable="false">
			<input id="readonly-text-control" type="text" contenteditable="true" readonly>
			<input id="disabled-text-control" type="text" contenteditable="true" disabled>
			<input id="checkbox-control" type="checkbox" contenteditable="true">
			<textarea id="editable-textarea" contenteditable="false"></textarea>
			<textarea id="readonly-textarea" contenteditable="true" readonly></textarea>
		</div>
	</body></html>`))
	if err != nil {
		t.Fatal(err)
	}

	for _, selector := range []string{
		`#editable-text-control:read-write`,
		`#readonly-text-control:read-only`,
		`#disabled-text-control:read-only`,
		`#checkbox-control:read-only`,
		`#editable-textarea:read-write`,
		`#readonly-textarea:read-only`,
	} {
		if got := findCSSMatch(doc.root, selector); got == nil {
			t.Errorf("findCSSMatch(%q) = nil, want a match", selector)
		}
	}
	for _, selector := range []string{
		`#editable-text-control:read-only`,
		`#readonly-text-control:read-write`,
		`#disabled-text-control:read-write`,
		`#checkbox-control:read-write`,
		`#editable-textarea:read-only`,
		`#readonly-textarea:read-write`,
	} {
		if got := findCSSMatch(doc.root, selector); got != nil {
			t.Errorf("findCSSMatch(%q) unexpectedly matched", selector)
		}
	}
}



func TestCSSAggregateValidityPseudoClassesIgnoreForeignNamespaceContainers(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body>
		<svg>
			<form id="svg-form-valid"><input id="svg-form-control" required></input></form>
			<fieldset id="svg-fieldset-valid"><input id="svg-fieldset-control"></input></fieldset>
			<foreignObject>
				<form id="html-form-valid-in-svg"><input id="html-form-valid-control"></form>
				<form id="html-form-invalid-in-svg"><input id="html-form-invalid-control" required></form>
			</foreignObject>
		</svg>
		<math>
			<mrow><fieldset id="math-fieldset-invalid"><input id="math-fieldset-control" required></input></fieldset></mrow>
			<annotation-xml encoding="text/html">
				<fieldset id="html-fieldset-valid-in-math"><input id="html-fieldset-valid-control"></fieldset>
			</annotation-xml>
		</math>
	</body></html>`))
	if err != nil { t.Fatal(err) }

	for _, selector := range []string{
		`#svg-form-valid:valid`,
		`#svg-form-valid:invalid`,
		`#svg-fieldset-valid:valid`,
		`#svg-fieldset-valid:invalid`,
		`#math-fieldset-invalid:valid`,
		`#math-fieldset-invalid:invalid`,
	} {
		if got := findCSSMatch(doc.root, selector); got != nil {
			t.Errorf("findCSSMatch(%q) unexpectedly matched foreign-namespace container", selector)
		}
	}
	for _, selector := range []string{
		`#html-form-valid-in-svg:valid`,
		`#html-form-invalid-in-svg:invalid`,
		`#html-fieldset-valid-in-math:valid`,
	} {
		if got := findCSSMatch(doc.root, selector); got == nil {
			t.Errorf("findCSSMatch(%q) = nil, want HTML integration-point match", selector)
		}
	}
}


func TestCSSDatalistConstraintValidationBarringRequiresHTMLNamespace(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body>
		<svg>
			<datalist>
				<foreignObject><input id="html-input-in-svg-datalist" required></foreignObject>
			</datalist>
		</svg>
		<math>
			<mrow>
				<datalist>
					<annotation-xml encoding="text/html"><input id="html-input-in-math-datalist" required></annotation-xml>
				</datalist>
			</mrow>
		</math>
		<datalist id="html-datalist"><input id="html-input-in-html-datalist" required></datalist>
	</body></html>`))
	if err != nil { t.Fatal(err) }

	for _, selector := range []string{
		`#html-input-in-svg-datalist:invalid`,
		`#html-input-in-math-datalist:invalid`,
	} {
		if got := findCSSMatch(doc.root, selector); got == nil {
			t.Errorf("findCSSMatch(%q) = nil, want invalid HTML control", selector)
		}
	}
	for _, selector := range []string{
		`#html-input-in-svg-datalist:valid`,
		`#html-input-in-math-datalist:valid`,
		`#html-input-in-html-datalist:invalid`,
		`#html-input-in-html-datalist:valid`,
	} {
		if got := findCSSMatch(doc.root, selector); got != nil {
			t.Errorf("findCSSMatch(%q) unexpectedly matched", selector)
		}
	}
}


func TestCSSSelectOptionStateIgnoresForeignNamespaceElements(t *testing.T) {
	newSelect := func() *xhtml.Node {
		return &xhtml.Node{
			Type: xhtml.ElementNode,
			Data: "select",
			Attr: []xhtml.Attribute{{Key: "required"}},
		}
	}
	newOption := func(namespace, id, value string, selected bool) *xhtml.Node {
		option := &xhtml.Node{
			Type: xhtml.ElementNode,
			Data: "option",
			Namespace: namespace,
			Attr: []xhtml.Attribute{{Key: "id", Val: id}, {Key: "value", Val: value}},
		}
		if selected {
			option.Attr = append(option.Attr, xhtml.Attribute{Key: "selected"})
		}
		return option
	}

	t.Run("foreign SVG option cannot satisfy required select", func(t *testing.T) {
		selectNode := newSelect()
		selectNode.AppendChild(newOption("svg", "svg-option", "foreign", true))
		if isCSSStaticallyValidControl(selectNode) {
			t.Fatal("foreign SVG selected option must not satisfy required select")
		}
		if got := cssSelectOptions(selectNode); len(got) != 0 {
			t.Fatalf("cssSelectOptions() returned %d foreign options, want none", len(got))
		}
	})

	t.Run("foreign MathML option cannot satisfy required select", func(t *testing.T) {
		selectNode := newSelect()
		selectNode.AppendChild(newOption("math", "math-option", "foreign", true))
		if isCSSStaticallyValidControl(selectNode) {
			t.Fatal("foreign MathML selected option must not satisfy required select")
		}
		if got := cssSelectOptions(selectNode); len(got) != 0 {
			t.Fatalf("cssSelectOptions() returned %d foreign options, want none", len(got))
		}
	})

	t.Run("foreign optgroup does not disable HTML option", func(t *testing.T) {
		selectNode := newSelect()
		foreignGroup := &xhtml.Node{
			Type: xhtml.ElementNode,
			Data: "optgroup",
			Namespace: "svg",
			Attr: []xhtml.Attribute{{Key: "disabled"}},
		}
		option := newOption("", "html-option", "usable", false)
		foreignGroup.AppendChild(option)
		selectNode.AppendChild(foreignGroup)
		if isCSSOptionDisabled(option) {
			t.Fatal("foreign SVG optgroup must not disable HTML option")
		}
		if !isCSSStaticallyValidControl(selectNode) {
			t.Fatal("HTML option below foreign wrapper should satisfy required select")
		}
	})

	t.Run("HTML option at SVG foreignObject integration point is collected", func(t *testing.T) {
		selectNode := newSelect()
		svg := &xhtml.Node{Type: xhtml.ElementNode, Data: "svg", Namespace: "svg"}
		foreignObject := &xhtml.Node{Type: xhtml.ElementNode, Data: "foreignObject", Namespace: "svg"}
		foreignObject.AppendChild(newOption("", "svg-integration-option", "usable", true))
		svg.AppendChild(foreignObject)
		selectNode.AppendChild(svg)
		if !isCSSStaticallyValidControl(selectNode) {
			t.Fatal("HTML option at SVG integration point should satisfy required select")
		}
	})

	t.Run("HTML option at MathML annotation-xml integration point is collected", func(t *testing.T) {
		selectNode := newSelect()
		annotation := &xhtml.Node{Type: xhtml.ElementNode, Data: "annotation-xml", Namespace: "math"}
		annotation.AppendChild(newOption("", "math-integration-option", "usable", true))
		selectNode.AppendChild(annotation)
		if !isCSSStaticallyValidControl(selectNode) {
			t.Fatal("HTML option at MathML integration point should satisfy required select")
		}
	})
}

func TestCSSOptionStatePseudoClassesIgnoreForeignNamespaceElements(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body>
		<svg>
			<option id="svg-selected-option" selected></option>
			<optgroup id="svg-disabled-optgroup" disabled></optgroup>
		</svg>
		<math><mrow>
			<option id="math-selected-option" selected></option>
			<optgroup id="math-disabled-optgroup" disabled></optgroup>
		</mrow></math>
		<select id="html-select">
			<option id="html-selected-option" selected>Selected</option>
			<optgroup id="html-disabled-optgroup" disabled>
				<option id="html-disabled-option">Disabled</option>
			</optgroup>
		</select>
	</body></html>`))
	if err != nil {
		t.Fatal(err)
	}

	for _, selector := range []string{
		`#svg-selected-option:checked`,
		`#svg-selected-option:default`,
		`#svg-disabled-optgroup:disabled`,
		`#math-selected-option:checked`,
		`#math-selected-option:default`,
		`#math-disabled-optgroup:disabled`,
	} {
		if got := findCSSMatch(doc.root, selector); got != nil {
			t.Errorf("findCSSMatch(%q) unexpectedly matched foreign-namespace element", selector)
		}
	}
	for _, selector := range []string{
		`#html-selected-option:checked`,
		`#html-selected-option:default`,
		`#html-disabled-optgroup:disabled`,
		`#html-disabled-option:disabled`,
	} {
		if got := findCSSMatch(doc.root, selector); got == nil {
			t.Errorf("findCSSMatch(%q) = nil, want HTML option state", selector)
		}
	}
}
