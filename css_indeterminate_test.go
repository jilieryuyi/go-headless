package goheadless

import (
	"strings"
	"testing"
)

func TestCSSIndeterminateMatchesProgressWithoutValue(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body>
		<progress id="pending"></progress>
		<progress id="complete" value="0.5"></progress>
		<progress id="empty-value" value=""></progress>
		<progress id="invalid-value" value="not-a-number"></progress>
		<div id="not-progress"></div>
	</body></html>`))
	if err != nil {
		t.Fatal(err)
	}

	for _, selector := range []string{
		`#pending:indeterminate`,
		`progress:indeterminate`,
		`#complete:not(:indeterminate)`,
		`#empty-value:not(:indeterminate)`,
		`#invalid-value:not(:indeterminate)`,
	} {
		if got := findCSSMatch(doc.root, selector); got == nil {
			t.Errorf("findCSSMatch(%q) = nil, want a match", selector)
		}
	}

	for _, selector := range []string{
		`#complete:indeterminate`,
		`#empty-value:indeterminate`,
		`#invalid-value:indeterminate`,
		`#not-progress:indeterminate`,
	} {
		if got := findCSSMatch(doc.root, selector); got != nil {
			t.Errorf("findCSSMatch(%q) unexpectedly matched #%s", selector, attribute(got, "id"))
		}
	}
}

func TestCSSIndeterminatePseudoClassIsAcceptedInSelectorLists(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body>
		<progress id="pending"></progress>
		<div id="ordinary"></div>
	</body></html>`))
	if err != nil {
		t.Fatal(err)
	}

	for _, selector := range []string{
		`#pending:indeterminate, #ordinary`,
		`:is(progress:indeterminate, div#ordinary)`,
		`progress:not(:indeterminate)`,
	} {
		if got := findCSSMatch(doc.root, selector); got == nil {
			t.Errorf("findCSSMatch(%q) = nil, want at least one match", selector)
		}
	}
}


func TestCSSIndeterminateRadioGroups(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body>
		<form id="first">
			<input type="radio" name="shared" id="first-a">
			<input type="radio" name="shared" id="first-b">
			<input type="radio" name="selected" id="selected-a" checked>
			<input type="radio" name="selected" id="selected-b">
			<input type="radio" name="other" id="other-name">
			<input type="radio" id="no-name">
		</form>
		<form id="second">
			<input type="radio" name="shared" id="second-a">
			<input type="radio" name="shared" id="second-b">
		</form>
	</body></html>`))
	if err != nil { t.Fatal(err) }

	for _, selector := range []string{
		`#first-a:indeterminate`,
		`#first-b:indeterminate`,
		`#second-a:indeterminate`,
		`#second-b:indeterminate`,
		`#other-name:indeterminate`,
		`#selected-a:not(:indeterminate)`,
		`#selected-b:not(:indeterminate)`,
		`#no-name:not(:indeterminate)`,
	} {
		if got := findCSSMatch(doc.root, selector); got == nil {
			t.Errorf("findCSSMatch(%q) = nil, want a match", selector)
		}
	}
	for _, selector := range []string{
		`#selected-a:indeterminate`,
		`#selected-b:indeterminate`,
		`#no-name:indeterminate`,
	} {
		if got := findCSSMatch(doc.root, selector); got != nil {
			t.Errorf("findCSSMatch(%q) unexpectedly matched #%s", selector, attribute(got, "id"))
		}
	}
}

func TestCSSIndeterminateRadioGroupsRespectExplicitFormOwner(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body>
		<form id="owner-one"></form>
		<form id="owner-two"></form>
		<input type="radio" name="external" form="owner-one" id="one-a">
		<input type="radio" name="external" form="owner-one" id="one-b" checked>
		<input type="radio" name="external" form="owner-two" id="two-a">
		<input type="radio" name="external" form="owner-two" id="two-b">
		<input type="radio" name="external" form="missing" id="no-owner-a">
		<input type="radio" name="external" form="missing" id="no-owner-b">
	</body></html>`))
	if err != nil { t.Fatal(err) }

	for _, selector := range []string{
		`#one-a:not(:indeterminate)`,
		`#one-b:not(:indeterminate)`,
		`#two-a:indeterminate`,
		`#two-b:indeterminate`,
		`#no-owner-a:indeterminate`,
		`#no-owner-b:indeterminate`,
	} {
		if got := findCSSMatch(doc.root, selector); got == nil {
			t.Errorf("findCSSMatch(%q) = nil, want a match", selector)
		}
	}
	for _, selector := range []string{
		`#one-a:indeterminate`,
		`#one-b:indeterminate`,
		`#two-a:not(:indeterminate)`,
		`#no-owner-a:not(:indeterminate)`,
	} {
		if got := findCSSMatch(doc.root, selector); got != nil {
			t.Errorf("findCSSMatch(%q) unexpectedly matched #%s", selector, attribute(got, "id"))
		}
	}
}

func TestCSSProgressNotIndeterminateTypeSelectorDiagnostic(t *testing.T) {
 doc, err := parseDocument(strings.NewReader(`<html><body><progress id="pending"></progress><progress id="complete" value="0.5"></progress><progress id="empty-value" value=""></progress><progress id="invalid-value" value="not-a-number"></progress><div id="not-progress"></div></body></html>`))
 if err != nil { t.Fatal(err) }
 complete := findCSSMatch(doc.root, "#complete")
 if complete == nil { t.Fatal("complete progress element not found") }
 selectors := parseSelectorList("progress:not(:indeterminate)")
 if len(selectors) != 1 { t.Fatalf("parsed selectors = %#v, want one selector", selectors) }
 compound := selectors[0].parts[0]
 typeMatch := matchesCSSCompound(complete, "progress")
 notMatch := matchesCSSCompound(complete, ":not(:indeterminate)")
 combinedMatch := matchesCSSCompound(complete, compound)
 selectorMatch := selectors[0].matches(complete)
 lookupMatch := findCSSMatch(doc.root, "progress:not(:indeterminate)")
 if !combinedMatch || !selectorMatch || lookupMatch == nil {
  t.Fatalf("type-qualified :not failed: normalized=%q typeMatch=%v notMatch=%v compoundMatch=%v selectorMatch=%v lookupMatch=%v indeterminate=%v valueAttr=%v",
   compound, typeMatch, notMatch, combinedMatch, selectorMatch, lookupMatch != nil,
   matchesCSSStructuralPseudo(complete, "indeterminate"), hasCSSAttribute(complete, "value"))
 }
}
