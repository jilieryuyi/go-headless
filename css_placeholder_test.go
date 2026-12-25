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


func TestCSSPlaceholderShownInputTypeFallbackAndApplicability(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body>
		<input id="empty-type" type="" placeholder="hint">
		<input id="unknown-type" type="not-a-real-state" placeholder="hint">
		<input id="uppercase-text" type="TEXT" placeholder="hint">
		<input id="search" type="search" placeholder="hint">
		<input id="email" type="email" placeholder="hint">
		<input id="url" type="url" placeholder="hint">
		<input id="tel" type="tel" placeholder="hint">
		<input id="password" type="password" placeholder="hint">
		<input id="date" type="date" placeholder="hint">
		<input id="month" type="month" placeholder="hint">
		<input id="week" type="week" placeholder="hint">
		<input id="time" type="time" placeholder="hint">
		<input id="datetime-local" type="datetime-local" placeholder="hint">
		<input id="range" type="range" placeholder="hint">
		<input id="color" type="color" placeholder="hint">
		<input id="file" type="file" placeholder="hint">
		<input id="submit" type="submit" placeholder="hint">
		<input id="reset" type="reset" placeholder="hint">
		<input id="button" type="button" placeholder="hint">
		<input id="image" type="image" placeholder="hint">
		<input id="hidden" type="hidden" placeholder="hint">
	</body></html>`))
	if err != nil {
		t.Fatal(err)
	}

	for _, selector := range []string{
		`#empty-type:placeholder-shown`,
		`#unknown-type:placeholder-shown`,
		`#uppercase-text:placeholder-shown`,
		`#search:placeholder-shown`,
		`#email:placeholder-shown`,
		`#url:placeholder-shown`,
		`#tel:placeholder-shown`,
		`#password:placeholder-shown`,
	} {
		if got := findCSSMatch(doc.root, selector); got == nil {
			t.Errorf("findCSSMatch(%q) = nil, want match", selector)
		}
	}
	for _, selector := range []string{
		`#date:placeholder-shown`,
		`#month:placeholder-shown`,
		`#week:placeholder-shown`,
		`#time:placeholder-shown`,
		`#datetime-local:placeholder-shown`,
		`#range:placeholder-shown`,
		`#color:placeholder-shown`,
		`#file:placeholder-shown`,
		`#submit:placeholder-shown`,
		`#reset:placeholder-shown`,
		`#button:placeholder-shown`,
		`#image:placeholder-shown`,
		`#hidden:placeholder-shown`,
	} {
		if got := findCSSMatch(doc.root, selector); got != nil {
			t.Errorf("findCSSMatch(%q) unexpectedly matched", selector)
		}
	}
}

func TestCSSPlaceholderShownWhitespaceAndEmptyPlaceholderAttribute(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body>
		<input id="empty-placeholder" placeholder="">
		<input id="space-value" placeholder="hint" value=" ">
		<input id="tab-value" placeholder="hint" value="&#9;">
		<textarea id="empty-textarea" placeholder=""></textarea>
		<textarea id="space-textarea" placeholder="hint"> </textarea>
		<textarea id="newline-textarea" placeholder="hint"> 
</textarea>
	</body></html>`))
	if err != nil {
		t.Fatal(err)
	}

	for _, selector := range []string{
		`#empty-placeholder:placeholder-shown`,
		`#empty-textarea:placeholder-shown`,
	} {
		if got := findCSSMatch(doc.root, selector); got == nil {
			t.Errorf("findCSSMatch(%q) = nil, want match", selector)
		}
	}
	for _, selector := range []string{
		`#space-value:placeholder-shown`,
		`#tab-value:placeholder-shown`,
		`#space-textarea:placeholder-shown`,
		`#newline-textarea:placeholder-shown`,
	} {
		if got := findCSSMatch(doc.root, selector); got != nil {
			t.Errorf("findCSSMatch(%q) unexpectedly matched", selector)
		}
	}
}

func TestCSSPlaceholderShownIsIndependentOfReadonlyAndDisabled(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body>
		<input id="readonly" readonly placeholder="hint">
		<input id="disabled" disabled placeholder="hint">
		<input id="readonly-disabled" readonly disabled placeholder="hint">
		<textarea id="readonly-textarea" readonly placeholder="hint"></textarea>
		<textarea id="disabled-textarea" disabled placeholder="hint"></textarea>
	</body></html>`))
	if err != nil {
		t.Fatal(err)
	}

	for _, selector := range []string{
		`#readonly:placeholder-shown`,
		`#disabled:placeholder-shown`,
		`#readonly-disabled:placeholder-shown`,
		`#readonly-textarea:placeholder-shown`,
		`#disabled-textarea:placeholder-shown`,
	} {
		if got := findCSSMatch(doc.root, selector); got == nil {
			t.Errorf("findCSSMatch(%q) = nil, want match", selector)
		}
	}
}
