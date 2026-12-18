package goheadless

import (
	"strings"
	"testing"
)

func TestCSSContenteditableReadWriteBoundaries(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body>
		<div id="editable-root" contenteditable>
			<span id="inherited-child">text</span>
			<div id="false-boundary" contenteditable="false">
				<span id="false-child">text</span>
				<span id="nested-true" contenteditable="true">text</span>
			</div>
			<div id="invalid-inherits" contenteditable="invalid">text</div>
		</div>
		<div id="plaintext-only" contenteditable="plaintext-only"></div>
		<div id="standalone-invalid" contenteditable="invalid"></div>
		<div id="ordinary"></div>
	</body></html>`))
	if err != nil { t.Fatal(err) }

	for _, selector := range []string{
		`#editable-root:read-write`,
		`#inherited-child:read-write`,
		`#nested-true:read-write`,
		`#invalid-inherits:read-write`,
		`#plaintext-only:read-write`,
		`#false-boundary:read-only`,
		`#false-child:read-only`,
		`#standalone-invalid:read-only`,
		`#ordinary:read-only`,
		`#false-child:not(:read-write)`,
	} {
		if got := findCSSMatch(doc.root, selector); got == nil {
			t.Errorf("findCSSMatch(%q) = nil, want a match", selector)
		}
	}
	for _, selector := range []string{
		`#editable-root:read-only`,
		`#inherited-child:read-only`,
		`#false-boundary:read-write`,
		`#false-child:read-write`,
		`#standalone-invalid:read-write`,
	} {
		if got := findCSSMatch(doc.root, selector); got != nil {
			t.Errorf("findCSSMatch(%q) unexpectedly matched", selector)
		}
	}
}

func TestCSSContenteditableDoesNotOverrideFormControlEditability(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body>
		<div contenteditable>
			<input id="ordinary-input">
			<input id="readonly-input" readonly>
			<input id="disabled-input" disabled>
			<textarea id="readonly-textarea" readonly></textarea>
		</div>
	</body></html>`))
	if err != nil { t.Fatal(err) }

	for _, selector := range []string{
		`#ordinary-input:read-write`,
		`#readonly-input:read-only`,
		`#disabled-input:read-only`,
		`#readonly-textarea:read-only`,
	} {
		if got := findCSSMatch(doc.root, selector); got == nil {
			t.Errorf("findCSSMatch(%q) = nil, want a match", selector)
		}
	}
}
