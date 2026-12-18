package goheadless

import (
	"strings"
	"testing"
)

func TestCSSPlaceholderShownPseudoClass(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body>
		<input id="text-empty" placeholder="Enter text">
		<input id="text-empty-value" placeholder="Enter text" value="">
		<input id="text-filled" placeholder="Enter text" value="present">
		<input id="text-no-placeholder">
		<input id="number-empty" type="number" placeholder="Enter number">
		<input id="checkbox" type="checkbox" placeholder="Not supported">
		<textarea id="textarea-empty" placeholder="Enter notes"></textarea>
		<textarea id="textarea-filled" placeholder="Enter notes">present</textarea>
	</body></html>`))
	if err != nil { t.Fatal(err) }

	for _, selector := range []string{
		`#text-empty:placeholder-shown`,
		`#text-empty-value:placeholder-shown`,
		`#number-empty:not(:placeholder-shown)`,
		`#textarea-empty:placeholder-shown`,
		`#text-filled:not(:placeholder-shown)`,
		`#text-no-placeholder:not(:placeholder-shown)`,
		`#checkbox:not(:placeholder-shown)`,
		`#textarea-filled:not(:placeholder-shown)`,
	} {
		if got := findCSSMatch(doc.root, selector); got == nil {
			t.Errorf("findCSSMatch(%q) = nil, want a match", selector)
		}
	}
	for _, selector := range []string{
		`#text-filled:placeholder-shown`,
		`#text-no-placeholder:placeholder-shown`,
		`#checkbox:placeholder-shown`,
		`#number-empty:placeholder-shown`,
		`#textarea-filled:placeholder-shown`,
	} {
		if got := findCSSMatch(doc.root, selector); got != nil {
			t.Errorf("findCSSMatch(%q) unexpectedly matched", selector)
		}
	}
}
