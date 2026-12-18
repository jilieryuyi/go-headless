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


func TestCSSDisabledPseudoClassesInputTypeApplicabilityMatrix(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body>
		<input id="text-enabled" type="text">
		<input id="hidden-enabled" type="hidden">
		<input id="checkbox-enabled" type="checkbox">
		<input id="submit-enabled" type="submit">
		<input id="missing-type-enabled">
		<input id="empty-type-enabled" type="">
		<input id="unknown-type-enabled" type="not-a-real-type">

		<input id="text-disabled" type="text" disabled>
		<input id="hidden-disabled" type="hidden" disabled>
		<input id="checkbox-disabled" type="checkbox" disabled>
		<input id="submit-disabled" type="submit" disabled>
		<input id="missing-type-disabled" disabled>
		<input id="empty-type-disabled" type="" disabled>
		<input id="unknown-type-disabled" type="not-a-real-type" disabled>

		<fieldset disabled>
			<input id="text-fieldset-disabled" type="text">
			<input id="hidden-fieldset-disabled" type="hidden">
			<input id="checkbox-fieldset-disabled" type="checkbox">
			<input id="submit-fieldset-disabled" type="submit">
			<input id="missing-type-fieldset-disabled">
			<input id="empty-type-fieldset-disabled" type="">
			<input id="unknown-type-fieldset-disabled" type="not-a-real-type">
		</fieldset>
	</body></html>`))
	if err != nil {
		t.Fatal(err)
	}

	assertCSSMatches(t, doc.root, []string{
		`#text-enabled:enabled`,
		`#hidden-enabled:enabled`,
		`#checkbox-enabled:enabled`,
		`#submit-enabled:enabled`,
		`#missing-type-enabled:enabled`,
		`#empty-type-enabled:enabled`,
		`#unknown-type-enabled:enabled`,
	}, true)

	assertCSSMatches(t, doc.root, []string{
		`#text-disabled:disabled`,
		`#hidden-disabled:disabled`,
		`#checkbox-disabled:disabled`,
		`#submit-disabled:disabled`,
		`#missing-type-disabled:disabled`,
		`#empty-type-disabled:disabled`,
		`#unknown-type-disabled:disabled`,
		`#text-fieldset-disabled:disabled`,
		`#hidden-fieldset-disabled:disabled`,
		`#checkbox-fieldset-disabled:disabled`,
		`#submit-fieldset-disabled:disabled`,
		`#missing-type-fieldset-disabled:disabled`,
		`#empty-type-fieldset-disabled:disabled`,
		`#unknown-type-fieldset-disabled:disabled`,
	}, true)

	assertCSSMatches(t, doc.root, []string{
		`#text-enabled:disabled`,
		`#hidden-enabled:disabled`,
		`#checkbox-enabled:disabled`,
		`#submit-enabled:disabled`,
		`#missing-type-enabled:disabled`,
		`#empty-type-enabled:disabled`,
		`#unknown-type-enabled:disabled`,
		`#text-disabled:enabled`,
		`#hidden-disabled:enabled`,
		`#checkbox-disabled:enabled`,
		`#submit-disabled:enabled`,
		`#missing-type-disabled:enabled`,
		`#empty-type-disabled:enabled`,
		`#unknown-type-disabled:enabled`,
		`#text-fieldset-disabled:enabled`,
		`#hidden-fieldset-disabled:enabled`,
		`#checkbox-fieldset-disabled:enabled`,
		`#submit-fieldset-disabled:enabled`,
		`#missing-type-fieldset-disabled:enabled`,
		`#empty-type-fieldset-disabled:enabled`,
		`#unknown-type-fieldset-disabled:enabled`,
	}, false)
}

func TestCSSDisabledStatePseudoClassesSelectOwnerInheritance(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body>
		<select id="direct-disabled-select" disabled>
			<option id="direct-disabled-option">one</option>
			<optgroup id="direct-disabled-optgroup">
				<option id="direct-disabled-group-option">two</option>
			</optgroup>
		</select>
		<fieldset disabled>
			<select id="fieldset-disabled-select">
				<option id="fieldset-disabled-option">one</option>
				<optgroup id="fieldset-disabled-optgroup">
					<option id="fieldset-disabled-group-option">two</option>
				</optgroup>
			</select>
			<legend>
				<select id="legend-enabled-select">
					<option id="legend-enabled-option">one</option>
					<optgroup id="legend-enabled-optgroup">
						<option id="legend-enabled-group-option">two</option>
					</optgroup>
				</select>
			</legend>
		</fieldset>
		<select id="enabled-select">
			<option id="enabled-option">one</option>
			<optgroup id="enabled-optgroup">
				<option id="enabled-group-option">two</option>
			</optgroup>
		</select>
	</body></html>`))
	if err != nil {
		t.Fatal(err)
	}

	assertCSSMatches(t, doc.root, []string{
		`#direct-disabled-option:disabled`,
		`#direct-disabled-optgroup:disabled`,
		`#direct-disabled-group-option:disabled`,
		`#fieldset-disabled-option:disabled`,
		`#fieldset-disabled-optgroup:disabled`,
		`#fieldset-disabled-group-option:disabled`,
	}, true)

	assertCSSMatches(t, doc.root, []string{
		`#legend-enabled-select:enabled`,
		`#legend-enabled-option:enabled`,
		`#legend-enabled-optgroup:enabled`,
		`#legend-enabled-group-option:enabled`,
		`#enabled-select:enabled`,
		`#enabled-option:enabled`,
		`#enabled-optgroup:enabled`,
		`#enabled-group-option:enabled`,
	}, true)

	assertCSSMatches(t, doc.root, []string{
		`#direct-disabled-option:enabled`,
		`#direct-disabled-optgroup:enabled`,
		`#direct-disabled-group-option:enabled`,
		`#fieldset-disabled-option:enabled`,
		`#fieldset-disabled-optgroup:enabled`,
		`#fieldset-disabled-group-option:enabled`,
		`#legend-enabled-option:disabled`,
		`#legend-enabled-optgroup:disabled`,
		`#enabled-option:disabled`,
		`#enabled-optgroup:disabled`,
	}, false)
}
