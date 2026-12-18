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
		`#datalist-required:not(:valid)`,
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
		`#datalist-required:not(:valid)`,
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
		`#readonly-control:valid`,
		`#hidden-control:valid`,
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
  `#disabled-range:valid`,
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
  `#disabled-range:valid`,
  `#disabled-with-legend:invalid`,
  `#legend-range:invalid`,
  `#also-disabled-range:valid`,
 } {
  if got := findCSSMatch(doc.root, selector); got == nil {
   t.Errorf("findCSSMatch(%q) = nil, want a match", selector)
  }
 }
 for _, selector := range []string{
  `#disabled-only:invalid`,
  `#disabled-range:invalid`,
  `#disabled-with-legend:valid`,
  `#legend-range:valid`,
  `#also-disabled-range:invalid`,
 } {
  if got := findCSSMatch(doc.root, selector); got != nil {
   t.Errorf("findCSSMatch(%q) unexpectedly matched", selector)
  }
 }
}
