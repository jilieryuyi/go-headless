package goheadless

import (
	"strings"
	"testing"
)

func TestCSSDisabledFieldsetNestedLegendBoundaries(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body>
		<fieldset id="outer" disabled="">
			<legend>
				<input id="outer-legend-control">
				<fieldset id="inner-in-legend" disabled="">
					<legend><input id="inner-legend-control"></legend>
					<input id="inner-disabled-control">
				</fieldset>
			</legend>
			<fieldset id="inner-outside-legend" disabled="">
				<legend><input id="nested-legend-under-disabled-outer"></legend>
				<input id="nested-control-under-disabled-outer">
			</fieldset>
		</fieldset>
	</body></html>`))
	if err != nil {
		t.Fatal(err)
	}

	for _, selector := range []string{
		`#outer-legend-control:enabled`,
		`#inner-legend-control:enabled`,
	} {
		if got := findCSSMatch(doc.root, selector); got == nil {
			t.Errorf("findCSSMatch(%q) = nil, want enabled match", selector)
		}
	}

	for _, selector := range []string{
		`#inner-disabled-control:disabled`,
		`#nested-legend-under-disabled-outer:disabled`,
		`#nested-control-under-disabled-outer:disabled`,
	} {
		if got := findCSSMatch(doc.root, selector); got == nil {
			t.Errorf("findCSSMatch(%q) = nil, want disabled match", selector)
		}
	}
}
