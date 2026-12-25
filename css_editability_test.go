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

func TestCSSReadWriteFieldsetFirstLegendException(t *testing.T) {
 doc, err := parseDocument(strings.NewReader(`<html><body>
  <fieldset id="disabled-fieldset" disabled>
   <legend id="first-legend">
    <input id="first-legend-input">
    <textarea id="first-legend-textarea"></textarea>
   </legend>
   <input id="outside-input">
   <textarea id="outside-textarea"></textarea>
   <legend id="later-legend">
    <input id="later-legend-input">
   </legend>
   <fieldset id="nested-fieldset">
    <input id="nested-outside-input">
   </fieldset>
   <fieldset id="nested-disabled-fieldset" disabled>
    <legend><input id="nested-first-legend-input"></legend>
   </fieldset>
  </fieldset>
 </body></html>`))
 if err != nil { t.Fatal(err) }

 for _, selector := range []string{
  `#first-legend-input:read-write`,
  `#first-legend-textarea:read-write`,
  `#first-legend-input:not(:read-only)`,
  `#first-legend-textarea:not(:read-only)`,
  `#outside-input:read-only`,
  `#outside-textarea:read-only`,
  `#later-legend-input:read-only`,
  `#nested-outside-input:read-only`,
  `#nested-first-legend-input:read-only`,
 } {
  if got := findCSSMatch(doc.root, selector); got == nil {
   t.Errorf("findCSSMatch(%q) = nil, want a match", selector)
  }
 }
 for _, selector := range []string{
  `#first-legend-input:read-only`,
  `#first-legend-textarea:read-only`,
  `#outside-input:read-write`,
  `#outside-textarea:read-write`,
  `#later-legend-input:read-write`,
  `#nested-outside-input:read-write`,
  `#nested-first-legend-input:read-write`,
 } {
  if got := findCSSMatch(doc.root, selector); got != nil {
   t.Errorf("findCSSMatch(%q) unexpectedly matched", selector)
  }
 }
}

func TestCSSContenteditableInsideDisabledFieldsetBoundaries(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body>
		<fieldset disabled>
			<legend>
				<div contenteditable="true">
					<input id="first-legend-editable">
					<input id="first-legend-readonly" readonly>
					<input id="first-legend-disabled" disabled>
				</div>
			</legend>
			<div id="editable-root" contenteditable="true">
				<span id="inherited-editable">text</span>
				<div id="false-boundary" contenteditable="false">
					<span id="false-descendant">text</span>
					<span id="nested-true" contenteditable="true">text</span>
				</div>
				<input id="fieldset-disabled-input">
				<textarea id="fieldset-disabled-textarea"></textarea>
			</div>
		</fieldset>
	</body></html>`))
	if err != nil {
		t.Fatal(err)
	}

	for _, selector := range []string{
		`#editable-root:read-write`,
		`#inherited-editable:read-write`,
		`#nested-true:read-write`,
		`#first-legend-editable:read-write`,
		`#false-boundary:read-only`,
		`#false-descendant:read-only`,
		`#first-legend-readonly:read-only`,
		`#first-legend-disabled:read-only`,
		`#fieldset-disabled-input:read-only`,
		`#fieldset-disabled-textarea:read-only`,
	} {
		if got := findCSSMatch(doc.root, selector); got == nil {
			t.Errorf("findCSSMatch(%q) = nil, want a match", selector)
		}
	}
	for _, selector := range []string{
		`#editable-root:read-only`,
		`#inherited-editable:read-only`,
		`#nested-true:read-only`,
		`#false-boundary:read-write`,
		`#false-descendant:read-write`,
		`#first-legend-readonly:read-write`,
		`#first-legend-disabled:read-write`,
		`#fieldset-disabled-input:read-write`,
		`#fieldset-disabled-textarea:read-write`,
	} {
		if got := findCSSMatch(doc.root, selector); got != nil {
			t.Errorf("findCSSMatch(%q) unexpectedly matched", selector)
		}
	}
}


func TestCSSContentEditableAcrossForeignContentHTMLIntegrationPoints(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body>
		<svg contenteditable="true">
			<foreignObject>
				<div id="svg-integration-inherits-foreign-state">not editable</div>
				<div id="svg-integration-editing-host" contenteditable="true">
					<span id="svg-integration-inherited">editable</span>
					<span id="svg-integration-false" contenteditable="false">
						<span id="svg-integration-false-inherited">not editable</span>
						<span id="svg-integration-nested-true" contenteditable="true">editable</span>
					</span>
				</div>
			</foreignObject>
		</svg>
		<math contenteditable="true">
			<annotation-xml encoding="text/html">
				<div id="math-integration-inherits-foreign-state">not editable</div>
				<div id="math-integration-editing-host" contenteditable="true">
					<span id="math-integration-inherited">editable</span>
				</div>
			</annotation-xml>
		</math>
		<div contenteditable="true">
			<svg>
				<foreignObject>
					<div id="html-host-inherited-through-svg">editable</div>
				</foreignObject>
			</svg>
		</div>
	</body></html>`))
	if err != nil {
		t.Fatal(err)
	}

	for _, selector := range []string{
		`#svg-integration-inherits-foreign-state:read-only`,
		`#math-integration-inherits-foreign-state:read-only`,
		`#svg-integration-editing-host:read-write`,
		`#svg-integration-inherited:read-write`,
		`#svg-integration-false:read-only`,
		`#svg-integration-false-inherited:read-only`,
		`#svg-integration-nested-true:read-write`,
		`#math-integration-editing-host:read-write`,
		`#math-integration-inherited:read-write`,
		`#html-host-inherited-through-svg:read-write`,
	} {
		if got := findCSSMatch(doc.root, selector); got == nil {
			t.Errorf("findCSSMatch(%q) = nil, want a match", selector)
		}
	}
	for _, selector := range []string{
		`#svg-integration-inherits-foreign-state:read-write`,
		`#math-integration-inherits-foreign-state:read-write`,
		`#svg-integration-editing-host:read-only`,
		`#svg-integration-inherited:read-only`,
		`#svg-integration-false:read-write`,
		`#svg-integration-false-inherited:read-write`,
		`#svg-integration-nested-true:read-only`,
		`#math-integration-editing-host:read-only`,
		`#math-integration-inherited:read-only`,
		`#html-host-inherited-through-svg:read-only`,
	} {
		if got := findCSSMatch(doc.root, selector); got != nil {
			t.Errorf("findCSSMatch(%q) unexpectedly matched", selector)
		}
	}
}

func TestCSSContentEditableAttributesAreScopedToHTMLNamespace(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body>
		<svg>
			<text id="svg-contenteditable-true" contenteditable="true">SVG text</text>
			<text id="svg-contenteditable-false" contenteditable="false">SVG text</text>
		</svg>
		<math>
			<mi id="math-contenteditable-true" contenteditable="true">x</mi>
		</math>
		<div id="html-editing-host" contenteditable="true">
			<svg>
				<text id="svg-inherited-editable" contenteditable="false">Inherited from HTML host</text>
			</svg>
			<math>
				<mi id="math-inherited-editable" contenteditable="false">Inherited from HTML host</mi>
			</math>
		</div>
	</body></html>`))
	if err != nil {
		t.Fatal(err)
	}

	for _, selector := range []string{
		`#svg-contenteditable-true:read-only`,
		`#svg-contenteditable-false:read-only`,
		`#math-contenteditable-true:read-only`,
	} {
		if got := findCSSMatch(doc.root, selector); got == nil {
			t.Errorf("findCSSMatch(%q) = nil, want a match", selector)
		}
	}
	for _, selector := range []string{
		`#svg-inherited-editable:read-write`,
		`#math-inherited-editable:read-write`,
	} {
		if got := findCSSMatch(doc.root, selector); got == nil {
			t.Errorf("findCSSMatch(%q) = nil, want a match", selector)
		}
	}
	for _, selector := range []string{
		`#svg-inherited-editable:read-only`,
		`#math-inherited-editable:read-only`,
	} {
		if got := findCSSMatch(doc.root, selector); got != nil {
			t.Errorf("findCSSMatch(%q) unexpectedly matched", selector)
		}
	}
}


func TestCSSNativeControlEditabilityAtForeignContentHTMLIntegrationPoints(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body>
		<svg>
			<foreignObject>
				<div contenteditable="true">
					<input id="svg-editable-input">
					<input id="svg-readonly-input" readonly>
					<input id="svg-disabled-input" disabled>
					<textarea id="svg-editable-textarea"></textarea>
					<textarea id="svg-readonly-textarea" readonly></textarea>
				</div>
			</foreignObject>
		</svg>
		<math>
			<annotation-xml encoding="text/html">
				<div contenteditable="true">
					<input id="math-editable-input">
					<input id="math-readonly-input" readonly>
					<textarea id="math-editable-textarea"></textarea>
					<textarea id="math-disabled-textarea" disabled></textarea>
				</div>
			</annotation-xml>
		</math>
		<div contenteditable="true">
			<svg>
				<foreignObject>
					<input id="outer-host-editable-input">
					<input id="outer-host-readonly-input" readonly>
					<textarea id="outer-host-editable-textarea"></textarea>
				</foreignObject>
			</svg>
		</div>
	</body></html>`))
	if err != nil {
		t.Fatal(err)
	}

	for _, selector := range []string{
		`#svg-editable-input:read-write`,
		`#svg-readonly-input:read-only`,
		`#svg-disabled-input:read-only`,
		`#svg-editable-textarea:read-write`,
		`#svg-readonly-textarea:read-only`,
		`#math-editable-input:read-write`,
		`#math-readonly-input:read-only`,
		`#math-editable-textarea:read-write`,
		`#math-disabled-textarea:read-only`,
		`#outer-host-editable-input:read-write`,
		`#outer-host-readonly-input:read-only`,
		`#outer-host-editable-textarea:read-write`,
	} {
		if got := findCSSMatch(doc.root, selector); got == nil {
			t.Errorf("findCSSMatch(%q) = nil, want a match", selector)
		}
	}
	for _, selector := range []string{
		`#svg-editable-input:read-only`,
		`#svg-readonly-input:read-write`,
		`#svg-disabled-input:read-write`,
		`#svg-editable-textarea:read-only`,
		`#svg-readonly-textarea:read-write`,
		`#math-editable-input:read-only`,
		`#math-readonly-input:read-write`,
		`#math-editable-textarea:read-only`,
		`#math-disabled-textarea:read-write`,
		`#outer-host-editable-input:read-only`,
		`#outer-host-readonly-input:read-write`,
		`#outer-host-editable-textarea:read-only`,
	} {
		if got := findCSSMatch(doc.root, selector); got != nil {
			t.Errorf("findCSSMatch(%q) unexpectedly matched", selector)
		}
	}
}


func TestCSSNativeEditabilityPseudoClassesIgnoreForeignNamespaceControls(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body>
		<svg>
			<input id="svg-input-editable"></input>
			<input id="svg-input-readonly" readonly></input>
			<textarea id="svg-textarea-editable"></textarea>
			<textarea id="svg-textarea-readonly" readonly></textarea>
			<foreignObject>
				<input id="html-input-editable-in-svg">
				<textarea id="html-textarea-editable-in-svg"></textarea>
			</foreignObject>
		</svg>
		<math>
			<mrow><input id="math-input-editable"></input></mrow>
			<annotation-xml encoding="text/html">
				<input id="html-input-readonly-in-math" readonly>
			</annotation-xml>
		</math>
	</body></html>`))
	if err != nil { t.Fatal(err) }

	for _, selector := range []string{
		`#svg-input-editable:read-write`,
		`#svg-input-readonly:read-write`,
		`#svg-textarea-editable:read-write`,
		`#svg-textarea-readonly:read-write`,
		`#math-input-editable:read-write`,
	} {
		if got := findCSSMatch(doc.root, selector); got != nil {
			t.Errorf("findCSSMatch(%q) unexpectedly matched foreign-namespace control", selector)
		}
	}
	for _, selector := range []string{
		`#svg-input-editable:read-only`,
		`#svg-input-readonly:read-only`,
		`#svg-textarea-editable:read-only`,
		`#svg-textarea-readonly:read-only`,
		`#math-input-editable:read-only`,
		`#html-input-readonly-in-math:read-only`,
	} {
		if got := findCSSMatch(doc.root, selector); got == nil {
			t.Errorf("findCSSMatch(%q) = nil, want non-editable element match", selector)
		}
	}
	for _, selector := range []string{
		`#html-input-editable-in-svg:read-write`,
		`#html-textarea-editable-in-svg:read-write`,
	} {
		if got := findCSSMatch(doc.root, selector); got == nil {
			t.Errorf("findCSSMatch(%q) = nil, want HTML integration-point match", selector)
		}
	}
}
