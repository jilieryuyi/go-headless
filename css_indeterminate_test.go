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
