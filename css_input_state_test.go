package goheadless

import (
	"strings"
	"testing"
)

func TestCSSPlaceholderShownIgnoresForeignNamespaceControls(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body>
		<svg>
			<input id="svg-placeholder-input" placeholder="hint"></input>
			<textarea id="svg-placeholder-textarea" placeholder="hint"></textarea>
			<foreignObject>
				<input id="html-placeholder-input-in-svg" placeholder="hint">
			</foreignObject>
		</svg>
		<math>
			<mrow><input id="math-placeholder-input" placeholder="hint"></input></mrow>
			<annotation-xml encoding="text/html">
				<textarea id="html-placeholder-textarea-in-math" placeholder="hint"></textarea>
			</annotation-xml>
		</math>
	</body></html>`))
	if err != nil { t.Fatal(err) }

	for _, selector := range []string{
		`#svg-placeholder-input:placeholder-shown`,
		`#svg-placeholder-textarea:placeholder-shown`,
		`#math-placeholder-input:placeholder-shown`,
	} {
		if got := findCSSMatch(doc.root, selector); got != nil {
			t.Errorf("findCSSMatch(%q) unexpectedly matched foreign-namespace control", selector)
		}
	}
	for _, selector := range []string{
		`#html-placeholder-input-in-svg:placeholder-shown`,
		`#html-placeholder-textarea-in-math:placeholder-shown`,
	} {
		if got := findCSSMatch(doc.root, selector); got == nil {
			t.Errorf("findCSSMatch(%q) = nil, want HTML integration-point match", selector)
		}
	}
}

func TestCSSRangePseudoClassesIgnoreForeignNamespaceInputs(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body>
		<svg>
			<input id="svg-in-range" type="number" min="0" max="10" value="5"></input>
			<input id="svg-out-of-range" type="number" min="0" max="10" value="15"></input>
			<foreignObject>
				<input id="html-in-range-in-svg" type="number" min="0" max="10" value="5">
				<input id="html-out-of-range-in-svg" type="number" min="0" max="10" value="15">
			</foreignObject>
		</svg>
		<math>
			<mrow><input id="math-in-range" type="number" min="0" max="10" value="5"></input></mrow>
			<annotation-xml encoding="text/html">
				<input id="html-in-range-in-math" type="number" min="0" max="10" value="5">
			</annotation-xml>
		</math>
	</body></html>`))
	if err != nil { t.Fatal(err) }

	for _, selector := range []string{
		`#svg-in-range:in-range`,
		`#svg-in-range:out-of-range`,
		`#svg-out-of-range:in-range`,
		`#svg-out-of-range:out-of-range`,
		`#math-in-range:in-range`,
		`#math-in-range:out-of-range`,
	} {
		if got := findCSSMatch(doc.root, selector); got != nil {
			t.Errorf("findCSSMatch(%q) unexpectedly matched foreign-namespace input", selector)
		}
	}
	for _, selector := range []string{
		`#html-in-range-in-svg:in-range`,
		`#html-out-of-range-in-svg:out-of-range`,
		`#html-in-range-in-math:in-range`,
	} {
		if got := findCSSMatch(doc.root, selector); got == nil {
			t.Errorf("findCSSMatch(%q) = nil, want HTML integration-point match", selector)
		}
	}
}
