package goheadless

import (
	"strings"
	"testing"

	xhtml "github.com/jilieryuyi/go-headless/internal/html5"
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
		`#outer-option:enabled`,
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
		`#fieldset-disabled-select:disabled`,
		`#disabled-select-option:enabled`,
		`#disabled-select-optgroup:enabled`,
		`#disabled-select-group-option:enabled`,
		`#fieldset-disabled-option:enabled`,
		`#fieldset-disabled-optgroup:enabled`,
		`#fieldset-disabled-group-option:enabled`,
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
		`#fieldset-disabled-select:enabled`,
		`#disabled-select-option:disabled`,
		`#disabled-select-optgroup:disabled`,
		`#disabled-select-group-option:disabled`,
		`#fieldset-disabled-option:disabled`,
		`#fieldset-disabled-optgroup:disabled`,
		`#fieldset-disabled-group-option:disabled`,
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

func TestCSSDisabledStatePseudoClassesOptionOwnershipIsolation(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body>
		<select id="disabled-select" disabled>
			<option id="select-owned-option">one</option>
			<optgroup id="select-owned-optgroup">
				<option id="select-owned-group-option">two</option>
			</optgroup>
			<optgroup id="own-disabled-optgroup" disabled>
				<option id="own-disabled-group-option">three</option>
			</optgroup>
			<option id="own-disabled-option" disabled>four</option>
		</select>
		<fieldset disabled>
			<select id="fieldset-disabled-select">
				<option id="fieldset-owned-option">five</option>
				<optgroup id="fieldset-owned-optgroup">
					<option id="fieldset-owned-group-option">six</option>
				</optgroup>
			</select>
			<legend>
				<select id="legend-enabled-select">
					<option id="legend-enabled-option">seven</option>
				</select>
			</legend>
		</fieldset>
	</body></html>`))
	if err != nil {
		t.Fatal(err)
	}

	assertCSSMatches(t, doc.root, []string{
		`#disabled-select:disabled`,
		`#select-owned-option:enabled`,
		`#select-owned-optgroup:enabled`,
		`#select-owned-group-option:enabled`,
		`#own-disabled-optgroup:disabled`,
		`#own-disabled-group-option:disabled`,
		`#own-disabled-option:disabled`,
		`#fieldset-disabled-select:disabled`,
		`#fieldset-owned-option:enabled`,
		`#fieldset-owned-optgroup:enabled`,
		`#fieldset-owned-group-option:enabled`,
		`#legend-enabled-select:enabled`,
		`#legend-enabled-option:enabled`,
	}, true)

	assertCSSMatches(t, doc.root, []string{
		`#disabled-select:enabled`,
		`#select-owned-option:disabled`,
		`#select-owned-optgroup:disabled`,
		`#select-owned-group-option:disabled`,
		`#own-disabled-optgroup:enabled`,
		`#own-disabled-group-option:enabled`,
		`#own-disabled-option:enabled`,
		`#fieldset-disabled-select:enabled`,
		`#fieldset-owned-option:disabled`,
		`#fieldset-owned-optgroup:disabled`,
		`#fieldset-owned-group-option:disabled`,
		`#legend-enabled-select:disabled`,
		`#legend-enabled-option:disabled`,
	}, false)
}


func TestCSSDisabledStatePseudoClassesIgnoreForeignNamespaceElements(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body>
		<form id="foreign-controls-form">
		<svg>
			<input id="svg-input-disabled" disabled required></input>
			<select id="svg-select-disabled" disabled>
				<option id="svg-option-disabled" disabled>one</option>
				<optgroup id="svg-optgroup-disabled" disabled></optgroup>
			</select>
			<foreignObject>
				<input id="html-input-in-svg" disabled>
			</foreignObject>
		</svg>
		<math>
			<mrow><input id="math-input-disabled" disabled required></input></mrow>
			<annotation-xml encoding="text/html">
				<textarea id="html-textarea-in-math" disabled></textarea>
			</annotation-xml>
		</math>
		</form>
	</body></html>`))
	if err != nil {
		t.Fatal(err)
	}

	for _, selector := range []string{
		`#svg-input-disabled:enabled`,
		`#svg-input-disabled:disabled`,
		`#svg-select-disabled:enabled`,
		`#svg-select-disabled:disabled`,
		`#svg-option-disabled:enabled`,
		`#svg-option-disabled:disabled`,
		`#svg-optgroup-disabled:enabled`,
		`#svg-optgroup-disabled:disabled`,
		`#math-input-disabled:enabled`,
		`#math-input-disabled:disabled`,
		`#svg-input-disabled:required`,
		`#svg-input-disabled:optional`,
		`#svg-input-disabled:valid`,
		`#svg-input-disabled:invalid`,
		`#math-input-disabled:required`,
		`#math-input-disabled:optional`,
		`#math-input-disabled:valid`,
		`#math-input-disabled:invalid`,
	} {
		if got := findCSSMatch(doc.root, selector); got != nil {
			t.Errorf("findCSSMatch(%q) unexpectedly matched foreign-namespace element", selector)
		}
	}

	assertCSSMatches(t, doc.root, []string{
		`#foreign-controls-form:valid`,
		`#html-input-in-svg:disabled`,
		`#html-textarea-in-math:disabled`,
	}, true)
	assertCSSMatches(t, doc.root, []string{
		`#foreign-controls-form:invalid`,
		`#html-input-in-svg:enabled`,
		`#html-textarea-in-math:enabled`,
	}, false)
}


func TestCSSDisabledFieldsetInheritanceIgnoresForeignNamespaceAncestors(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body>
		<svg>
			<fieldset disabled>
				<foreignObject><input id="html-input-in-svg-fieldset"></foreignObject>
			</fieldset>
			<foreignObject>
				<fieldset id="html-fieldset-in-svg" disabled>
					<input id="html-input-in-html-fieldset">
				</fieldset>
			</foreignObject>
		</svg>
		<math>
			<mrow>
				<fieldset disabled>
					<annotation-xml encoding="text/html"><input id="html-input-in-math-fieldset"></annotation-xml>
				</fieldset>
			</mrow>
		</math>
	</body></html>`))
	if err != nil { t.Fatal(err) }

	for _, selector := range []string{
		`#html-input-in-svg-fieldset:enabled`,
		`#html-input-in-math-fieldset:enabled`,
		`#html-input-in-html-fieldset:disabled`,
	} {
		if got := findCSSMatch(doc.root, selector); got == nil {
			t.Errorf("findCSSMatch(%q) = nil, want match", selector)
		}
	}
	for _, selector := range []string{
		`#html-input-in-svg-fieldset:disabled`,
		`#html-input-in-math-fieldset:disabled`,
		`#html-input-in-html-fieldset:enabled`,
	} {
		if got := findCSSMatch(doc.root, selector); got != nil {
			t.Errorf("findCSSMatch(%q) unexpectedly matched", selector)
		}
	}
}
