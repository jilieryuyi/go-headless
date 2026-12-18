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

func TestCSSReadonlyInputTypeApplicability(t *testing.T) {
 doc, err := parseDocument(strings.NewReader(`<html><body>
  <input id="date-editable" type="date">
  <input id="month-editable" type="month">
  <input id="week-editable" type="week">
  <input id="time-editable" type="time">
  <input id="datetime-editable" type="datetime-local">
  <input id="number-editable" type="number">
  <input id="date-readonly" type="date" readonly>
  <input id="number-readonly" type="number" readonly>
  <input id="unknown-editable" type="not-a-real-type">
  <input id="unknown-readonly" type="not-a-real-type" readonly>
  <input id="range-editable" type="range">
  <input id="checkbox-editable" type="checkbox">
  <input id="file-editable" type="file">
 </body></html>`))
 if err != nil { t.Fatal(err) }

 for _, selector := range []string{
  `#date-editable:read-write`,
  `#month-editable:read-write`,
  `#week-editable:read-write`,
  `#time-editable:read-write`,
  `#datetime-editable:read-write`,
  `#number-editable:read-write`,
  `#date-readonly:read-only`,
  `#number-readonly:read-only`,
  `#unknown-editable:read-write`,
  `#unknown-readonly:read-only`,
  `#range-editable:read-only`,
  `#checkbox-editable:read-only`,
  `#file-editable:read-only`,
 } {
  if got := findCSSMatch(doc.root, selector); got == nil {
   t.Errorf("findCSSMatch(%q) = nil, want a match", selector)
  }
 }
 for _, selector := range []string{
  `#date-editable:read-only`,
  `#number-editable:read-only`,
  `#date-readonly:read-write`,
  `#number-readonly:read-write`,
  `#range-editable:read-write`,
  `#checkbox-editable:read-write`,
  `#file-editable:read-write`,
 } {
  if got := findCSSMatch(doc.root, selector); got != nil {
   t.Errorf("findCSSMatch(%q) unexpectedly matched", selector)
  }
 }
}
