package goheadless

import (
	"strings"
	"testing"

	xhtml "golang.org/x/net/html"
)

func assertCSSMatches(t *testing.T, root *xhtml.Node, selectors []string, wantMatch bool) {
	t.Helper()
	for _, selector := range selectors {
		got := findCSSMatch(root, selector)
		if wantMatch && got == nil {
			t.Errorf("findCSSMatch(%q) = nil, want a match", selector)
		}
		if !wantMatch && got != nil {
			t.Errorf("findCSSMatch(%q) unexpectedly matched", selector)
		}
	}
}

func TestCSSDisabledStatePseudoClassesFieldsetMatrix(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body>
		<fieldset id="disabled-outer" disabled>
			<legend>
				<input id="legend-input">
				<textarea id="legend-textarea"></textarea>
				<button id="legend-button"></button>
				<select id="legend-select"><option id="legend-option">one</option></select>
				<fieldset id="nested-disabled-in-legend" disabled>
					<legend><input id="nested-first-legend-input"></legend>
					<input id="nested-disabled-input">
				</fieldset>
			</legend>
			<input id="outer-input">
			<textarea id="outer-textarea"></textarea>
			<button id="outer-button"></button>
			<select id="outer-select"><option id="outer-option">one</option></select>
			<fieldset id="nested-enabled">
				<input id="nested-enabled-input">
			</fieldset>
			<div contenteditable="true">
				<span id="editable-content">text</span>
				<input id="editable-but-fieldset-disabled">
			</div>
		</fieldset>
		<fieldset id="enabled-fieldset">
			<input id="enabled-input">
		</fieldset>
		<input id="direct-disabled" disabled>
		<button id="direct-disabled-button" disabled></button>
	</body></html>`))
	if err != nil {
		t.Fatal(err)
	}

	assertCSSMatches(t, doc.root, []string{
		`#disabled-outer:disabled`,
		`#outer-input:disabled`,
		`#outer-textarea:disabled`,
		`#outer-button:disabled`,
		`#outer-select:disabled`,
		`#outer-option:disabled`,
		`#nested-enabled-input:disabled`,
		`#nested-disabled-input:disabled`,
		`#editable-but-fieldset-disabled:disabled`,
		`#direct-disabled:disabled`,
		`#direct-disabled-button:disabled`,
	}, true)

	assertCSSMatches(t, doc.root, []string{
		`#legend-input:enabled`,
		`#legend-textarea:enabled`,
		`#legend-button:enabled`,
		`#legend-select:enabled`,
		`#legend-option:enabled`,
		`#nested-first-legend-input:enabled`,
		`#enabled-fieldset:enabled`,
		`#enabled-input:enabled`,
		`#editable-content:read-write`,
	}, true)

	assertCSSMatches(t, doc.root, []string{
		`#disabled-outer:enabled`,
		`#outer-input:enabled`,
		`#outer-textarea:enabled`,
		`#outer-button:enabled`,
		`#outer-select:enabled`,
		`#outer-option:enabled`,
		`#nested-enabled-input:enabled`,
		`#nested-disabled-input:enabled`,
		`#legend-input:disabled`,
		`#legend-textarea:disabled`,
		`#legend-button:disabled`,
		`#legend-select:disabled`,
		`#legend-option:disabled`,
		`#editable-content:disabled`,
		`#direct-disabled:enabled`,
	}, false)
}

func TestCSSDisabledStatePseudoClassesSelectOptionMatrix(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body>
		<select id="enabled-select">
			<option id="enabled-option">enabled</option>
			<optgroup id="enabled-optgroup">
				<option id="enabled-group-option">enabled</option>
				<option id="option-disabled" disabled>disabled</option>
			</optgroup>
			<optgroup id="disabled-optgroup" disabled>
				<option id="disabled-group-option">disabled</option>
			</optgroup>
		</select>
		<select id="disabled-select" disabled>
			<option id="disabled-select-option">disabled</option>
			<optgroup id="disabled-select-optgroup">
				<option id="disabled-select-group-option">disabled</option>
			</optgroup>
		</select>
		<fieldset disabled>
			<select id="fieldset-disabled-select">
				<option id="fieldset-disabled-option">disabled</option>
				<optgroup id="fieldset-disabled-optgroup">
					<option id="fieldset-disabled-group-option">disabled</option>
				</optgroup>
			</select>
		</fieldset>
		<fieldset disabled>
			<legend>
				<select id="fieldset-legend-select">
					<option id="fieldset-legend-option">enabled</option>
					<optgroup id="fieldset-legend-optgroup">
						<option id="fieldset-legend-group-option">enabled</option>
					</optgroup>
				</select>
			</legend>
		</fieldset>
	</body></html>`))
	if err != nil {
		t.Fatal(err)
	}

	assertCSSMatches(t, doc.root, []string{
		`#enabled-select:enabled`,
		`#enabled-option:enabled`,
		`#enabled-optgroup:enabled`,
		`#enabled-group-option:enabled`,
		`#fieldset-legend-select:enabled`,
		`#fieldset-legend-option:enabled`,
		`#fieldset-legend-optgroup:enabled`,
		`#fieldset-legend-group-option:enabled`,
	}, true)

	assertCSSMatches(t, doc.root, []string{
		`#option-disabled:disabled`,
		`#disabled-optgroup:disabled`,
		`#disabled-group-option:disabled`,
		`#disabled-select:disabled`,
		`#disabled-select-option:disabled`,
		`#disabled-select-optgroup:disabled`,
		`#disabled-select-group-option:disabled`,
		`#fieldset-disabled-select:disabled`,
		`#fieldset-disabled-option:disabled`,
		`#fieldset-disabled-optgroup:disabled`,
		`#fieldset-disabled-group-option:disabled`,
	}, true)

	assertCSSMatches(t, doc.root, []string{
		`#enabled-select:disabled`,
		`#enabled-option:disabled`,
		`#enabled-optgroup:disabled`,
		`#enabled-group-option:disabled`,
		`#option-disabled:enabled`,
		`#disabled-optgroup:enabled`,
		`#disabled-group-option:enabled`,
		`#disabled-select:enabled`,
		`#disabled-select-option:enabled`,
		`#disabled-select-optgroup:enabled`,
		`#disabled-select-group-option:enabled`,
		`#fieldset-disabled-select:enabled`,
		`#fieldset-disabled-option:enabled`,
		`#fieldset-disabled-optgroup:enabled`,
		`#fieldset-disabled-group-option:enabled`,
		`#fieldset-legend-select:disabled`,
		`#fieldset-legend-option:disabled`,
		`#fieldset-legend-optgroup:disabled`,
		`#fieldset-legend-group-option:disabled`,
	}, false)
}
