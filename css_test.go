package goheadless

import (
	"fmt"
	"reflect"
	"strings"
	"testing"

	xhtml "golang.org/x/net/html"
)

func TestComputedStyleCascadeAndInheritance(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<!doctype html><html><head><style>
		body { color: navy; font-size: 18px; }
		.card { color: green; padding: 4px; }
		div.card { color: purple; }
		#target { margin: 2px; color: red !important; }
	</style></head><body><div class="card" id="target" style="color: orange; border: 1px solid black"><span>hello</span></div></body></html>`))
	if err != nil { t.Fatal(err) }
	style, err := doc.ComputedStyle("#target")
	if err != nil { t.Fatal(err) }
	for property, want := range map[string]string{"color":"red", "font-size":"18px", "padding":"4px", "margin":"2px", "border":"1px solid black", "display":"block"} {
		if got, ok := style.Get(property); !ok || got != want { t.Errorf("%s = %q (present %v), want %q", property, got, ok, want) }
	}
	child, err := doc.ComputedStyle("span")
	if err != nil { t.Fatal(err) }
	if got, _ := child.Get("color"); got != "red" { t.Fatalf("inherited color = %q, want red", got) }
	if got, _ := child.Get("font-size"); got != "18px" { t.Fatalf("inherited font-size = %q, want 18px", got) }
}

func TestCSSSelectorListAndDescendant(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body><main class="wrap"><p class="note">ok</p></main></body></html>`))
	if err != nil { t.Fatal(err) }
	if got := findCSSMatch(doc.root, "main.wrap p.note"); got == nil || got.Data != "p" { t.Fatal("descendant selector did not match") }
	if got := findCSSMatch(doc.root, "p, .missing"); got == nil || got.Data != "p" { t.Fatal("selector list did not match") }
}

func TestParseCSSDeclarationsHandlesFunctionsAndImportant(t *testing.T) {
	got := ParseInlineStyle("background: url('data:image/svg+xml;a;b'); color: red !important; margin: 1px 2px")
	if got["background"] != "url('data:image/svg+xml;a;b')" { t.Fatalf("background = %q", got["background"]) }
	if got["color"] != "red !important" { t.Fatalf("color = %q", got["color"]) }
	if got["margin"] != "1px 2px" { t.Fatalf("margin = %q", got["margin"]) }
}

func TestComputedStyleMissingSelector(t *testing.T) {
	doc, err := parseDocument(strings.NewReader("<p>hello</p>"))
	if err != nil { t.Fatal(err) }
	if _, err := doc.ComputedStyle(".absent"); err == nil { t.Fatal("expected no-match error") }
}


func TestParseCSSSkipsNestedAtRulesAndContinues(t *testing.T) {
	source := `
		@media screen {
			p { color: red; }
			@supports (display: grid) { div { color: blue; } }
		}
		span { color: green; }
	`
	rules := parseCSS(source, 0)
	if len(rules) != 1 {
		t.Fatalf("parseCSS returned %d rules, want only the top-level span rule", len(rules))
	}
	if got := rules[0].declarations["color"].value; got != "green" {
		t.Fatalf("retained color = %q, want green", got)
	}
}

func TestParseCSSIgnoresBracesAndCommentMarkersInStrings(t *testing.T) {
	source := `
		/* outside comment */
		p::before { content: "}; /* not a comment */ {"; color: red; }
		span { color: blue; }
	`
	rules := parseCSS(source, 0)
	if len(rules) != 1 {
		t.Fatalf("parseCSS returned %d supported rules, want 1", len(rules))
	}
	if got := rules[0].declarations["color"].value; got != "blue" {
		t.Fatalf("following rule color = %q, want blue", got)
	}
}

func TestParseCSSContinuesAfterInvalidRule(t *testing.T) {
	rules := parseCSS(`
		??? { color red; }
		.valid { color: green; }
	`, 7)
	if len(rules) != 1 {
		t.Fatalf("parseCSS returned %d rules, want 1 valid rule", len(rules))
	}
	if rules[0].order != 7 {
		t.Fatalf("rule order = %d, want 7", rules[0].order)
	}
	if got := rules[0].declarations["color"].value; got != "green" {
		t.Fatalf("color = %q, want green", got)
	}
}

func TestParseCSSUnterminatedBlockDoesNotPanic(t *testing.T) {
	if got := parseCSS(`.broken { color: red; .next { color: blue; }`, 0); len(got) != 0 {
		t.Fatalf("unterminated outer block yielded %d rules, want none", len(got))
	}
}


func TestParseCSSDeclarationsSkipsMalformedNamesAndContinues(t *testing.T) {
	got := ParseInlineStyle("1bad: ignored; color: red; --theme-color: navy; bad name: ignored; -webkit-user-select: none")
	if _, ok := got["1bad"]; ok {
		t.Fatal("numeric-leading property name should be rejected")
	}
	if _, ok := got["bad name"]; ok {
		t.Fatal("property name containing whitespace should be rejected")
	}
	for property, want := range map[string]string{
		"color": "red",
		"--theme-color": "navy",
		"-webkit-user-select": "none",
	} {
		if got[property] != want {
			t.Errorf("%s = %q, want %q", property, got[property], want)
		}
	}
}

func FuzzParseCSSNoPanic(f *testing.F) {
	seeds := []string{
		"",
		"p { color: red; }",
		"@media screen { p { color: red; } } span { color: blue; }",
		"p { content: \"}; /* text */ {\"; color: red; }",
		"p { color red; margin: 1px 2px; }",
		"p { color: 'unterminated; }",
		"/* unterminated",
		"p { --x: var(--y, red); color: green !important; }",
	}
	for _, seed := range seeds {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, source string) {
		if len(source) > 1<<20 {
			t.Skip()
		}
		first := parseCSS(source, 0)
		second := parseCSS(source, 0)
		if !reflect.DeepEqual(first, second) {
			t.Fatal("parseCSS produced different results for identical input")
		}
		firstInline := ParseInlineStyle(source)
		secondInline := ParseInlineStyle(source)
		if !reflect.DeepEqual(firstInline, secondInline) {
			t.Fatal("ParseInlineStyle produced different results for identical input")
		}
		_ = parseSelectorList(source)
	})
}


func TestCSSPropertyNameValidation(t *testing.T) {
	for _, property := range []string{"color", "-webkit-user-select", "_theme", "étiquette", "--theme-color"} {
		if !validCSSPropertyName(property) {
			t.Errorf("validCSSPropertyName(%q) = false, want true", property)
		}
	}
	for _, property := range []string{"", "-", "--", "-1bad", "1bad", "bad name", "bad/name", "bad:name", "bad\\\name"} {
		if validCSSPropertyName(property) {
			t.Errorf("validCSSPropertyName(%q) = true, want false", property)
		}
	}
}

func TestCSSPropertyNameValidationRejectsInvalidUTF8(t *testing.T) {
	if validCSSPropertyName(string([]byte{'c', 0xff, 'l', 'r'})) {
		t.Fatal("invalid UTF-8 property name was accepted")
	}
}

func TestParseCSSDeclarationsRespectsComponentValueBoundaries(t *testing.T) {
	source := "content: \"a;b:c\"; background: url(data:image/svg+xml;a:b); --payload: {a:b;c:d}; --list: [one;two]; color: red"
	got := ParseInlineStyle(source)
	for property, want := range map[string]string{
		"content": "\"a;b:c\"",
		"background": "url(data:image/svg+xml;a:b)",
		"--payload": "{a:b;c:d}",
		"--list": "[one;two]",
		"color": "red",
	} {
		if got[property] != want { t.Errorf("%s = %q, want %q", property, got[property], want) }
	}
}

func TestParseCSSDeclarationsRespectsEscapesAndComments(t *testing.T) {
	source := "--escaped: first\\;second; color: red/* ; : ignored */; width: 2px"
	got := ParseInlineStyle(source)
	for property, want := range map[string]string{
		"--escaped": "first\\;second",
		"color": "red",
		"width": "2px",
	} {
		if got[property] != want { t.Errorf("%s = %q, want %q", property, got[property], want) }
	}
}

func TestParseCSSDeclarationsRecoversAfterUnclosedFunction(t *testing.T) {
	got := ParseInlineStyle("color: rgb(1, 2, 3; width: 20px; height: 10px")
	for property, want := range map[string]string{"width": "20px", "height": "10px"} {
		if got[property] != want { t.Errorf("%s = %q, want %q", property, got[property], want) }
	}
}

func TestParseCSSDeclarationsRecoversAfterUnterminatedStringAtNewline(t *testing.T) {
	got := ParseInlineStyle("content: 'broken\ncolor: red; width: 12px")
	if got["color"] != "red" { t.Errorf("color = %q, want red", got["color"]) }
	if got["width"] != "12px" { t.Errorf("width = %q, want 12px", got["width"]) }
}


func TestParseCSSDeclarationsNormalizesComments(t *testing.T) {
	got := ParseInlineStyle("color/* property */: red/* value */; width/* before colon */: 12px")
	for property, want := range map[string]string{"color": "red", "width": "12px"} {
		if got[property] != want {
			t.Errorf("%s = %q, want %q", property, got[property], want)
		}
	}
}

func TestParseCSSDeclarationsPreservesCommentMarkersInStrings(t *testing.T) {
	got := ParseInlineStyle(`content: "/* not a comment */"; color: red`)
	if got["content"] != `"/* not a comment */"` {
		t.Errorf("content = %q, want quoted comment markers preserved", got["content"])
	}
	if got["color"] != "red" {
		t.Errorf("color = %q, want red", got["color"])
	}
}

func TestParseCSSDeclarationsStopsAtUnterminatedComment(t *testing.T) {
	got := ParseInlineStyle("color: red; /* unterminated; width: 12px")
	if got["color"] != "red" {
		t.Errorf("color = %q, want red", got["color"])
	}
	if _, ok := got["width"]; ok {
		t.Error("declaration inside an unterminated comment must be ignored")
	}
}


func TestParseCSSDeclarationsDecodesEscapedPropertyNames(t *testing.T) {
	got := ParseInlineStyle(`c\olor: red; w\69 dth: 12px; --theme\2d color: navy`)
	for property, want := range map[string]string{
		"color": "red",
		"width": "12px",
		"--theme-color": "navy",
	} {
		if got[property] != want {
			t.Errorf("%s = %q, want %q", property, got[property], want)
		}
	}
}

func TestCSSIdentifierEscapeValidation(t *testing.T) {
	for _, source := range []string{`c\olor`, `w\69 dth`, `--theme\2d color`} {
		if !validCSSPropertyName(source) {
			t.Errorf("validCSSPropertyName(%q) = false, want true", source)
		}
	}
	for _, source := range []string{`1color`, `1\62 ad`, `c\2f olor`} {
		if validCSSPropertyName(source) {
			t.Errorf("validCSSPropertyName(%q) = true, want false", source)
		}
	}
}

func TestParseCSSDeclarationsConsumesSixDigitEscapeTerminator(t *testing.T) {
	got := ParseInlineStyle(`f\00006F nt-size: 14px`)
	if got["font-size"] != "14px" {
		t.Errorf("font-size = %q, want 14px", got["font-size"])
	}
}

func TestParseCSSDeclarationsKeepsEscapedSeparatorsInsideIdentifier(t *testing.T) {
	got := ParseInlineStyle(`c\3A olor: ignored; color: green`)
	if got["color"] != "green" {
		t.Errorf("color = %q, want green", got["color"])
	}
	if _, ok := got["c:olor"]; ok {
		t.Fatal("escaped colon must not create a valid property name")
	}
}


func TestParseCSSDeclarationsPreservesEscapedStringLineContinuation(t *testing.T) {
	source := "content: \"first\\" + "\r\n" + "second; still-string\"; color: red"
	got := ParseInlineStyle(source)
	want := "\"first\\" + "\r\n" + "second; still-string\""
	if got["content"] != want {
		t.Errorf("content = %q, want escaped line continuation preserved", got["content"])
	}
	if got["color"] != "red" {
		t.Errorf("color = %q, want red", got["color"])
	}
}

func TestParseCSSDeclarationsSkipsHexEscapeTerminatorWhileScanning(t *testing.T) {
	got := ParseInlineStyle(`content: "before\00003b ; after; still string"; color: blue`)
	if got["content"] != `"before\00003b ; after; still string"` {
		t.Errorf("content = %q, want complete quoted value", got["content"])
	}
	if got["color"] != "blue" {
		t.Errorf("color = %q, want blue", got["color"])
	}
}

func TestParseCSSDeclarationsRejectsUnbalancedComponentValues(t *testing.T) {
	got := ParseInlineStyle("width: calc(100% - 2px; color: red; height: 10px")
	if _, ok := got["width"]; ok { t.Fatal("unclosed function value must be rejected") }
	if got["color"] != "red" || got["height"] != "10px" {
		t.Fatalf("following declarations were not recovered: %#v", got)
	}
	for _, source := range []string{
		"width: [1px)", "width: {1px]", "width: 1px)", "width: 1px]", "width: 1px}",
	} {
		if value, ok := ParseInlineStyle(source)["width"]; ok {
			t.Errorf("malformed declaration %q was accepted as %q", source, value)
		}
	}
}

func TestValidCSSDeclarationValueStructure(t *testing.T) {
	valid := []string{
		"calc(100% - 2px)", "url(data:image/svg+xml;utf8,<svg></svg>)",
		"[foo(bar)]", "{a: b}", "\"quoted; value\"",
		"\"line\\\r\ncontinued\"",
	}
	for _, source := range valid {
		if !validCSSDeclarationValue(source) { t.Errorf("valid value %q rejected", source) }
	}
	invalid := []string{
		"calc(1px", "1px)", "[a)", "{a]", "\"unterminated",
		"bad\\", "bad\\\nvalue", "([)]",
	}
	for _, source := range invalid {
		if validCSSDeclarationValue(source) { t.Errorf("invalid value %q accepted", source) }
	}
}

func TestCSSChildCombinator(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body><main class="wrap"><section><p class="note">nested</p></section><p class="direct">direct</p></main></body></html>`))
	if err != nil { t.Fatal(err) }
	for _, selector := range []string{"main > p", "body > main > p.direct", "html body > main > p"} {
		if got := findCSSMatch(doc.root, selector); got == nil || got.Data != "p" {
			t.Errorf("selector %q did not match direct child", selector)
		}
	}
	for _, selector := range []string{"main > p.note", "body > p", "main >> p", "> p", "main >"} {
		if got := findCSSMatch(doc.root, selector); got != nil {
			t.Errorf("invalid or non-matching selector %q unexpectedly matched <%s>", selector, got.Data)
		}
	}
	if got := findCSSMatch(doc.root, "main p.note"); got == nil || got.Data != "p" {
		t.Fatal("descendant selector regressed while adding child combinator")
	}
}

func TestCSSSiblingCombinators(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body><main><h2 id="first">one</h2>text<span class="gap">gap</span><p class="target">target</p><p class="later">later</p></main><p class="outside">outside</p></body></html>`))
	if err != nil { t.Fatal(err) }

	for _, selector := range []string{"h2 + span", ".gap + p", "h2 ~ p", ".gap ~ p", "main > h2 + span"} {
		if got := findCSSMatch(doc.root, selector); got == nil {
			t.Errorf("selector %q did not match", selector)
		}
	}
	for _, selector := range []string{"h2 + p", "p + h2", "span + .outside", "h2 ++ span", "h2 +", "+ p"} {
		if got := findCSSMatch(doc.root, selector); got != nil {
			t.Errorf("selector %q unexpectedly matched <%s>", selector, got.Data)
		}
	}
	if got := findCSSMatch(doc.root, "h2 ~ p"); got == nil || attribute(got, "class") != "target" {
		t.Fatalf("general sibling selector matched %#v, want first following p", got)
	}
}

func TestCSSSelectorEscapedFunctionalPseudoClassIdentifiers(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body><div id="first" class="item"></div><div id="target" class="item"></div></body></html>`))
	if err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		selector string
		wantID   string
	}{
		{selector: `:i\73 (#target, .missing)`, wantID: "target"},
		{selector: `div:n\6ft(.missing)`, wantID: "first"},
		{selector: `div:n\6ft(.missing)#target`, wantID: "target"},
		{selector: `div:n\74 h-child(2)`, wantID: "target"},
		{selector: `div:i\73 (:n\6ft(.missing))#target`, wantID: "target"},
	}
	for _, tt := range tests {
		got := findCSSMatch(doc.root, tt.selector)
		if got == nil || attribute(got, "id") != tt.wantID {
			t.Errorf("findCSSMatch(%q) = %#v, want element #%s", tt.selector, got, tt.wantID)
		}
	}
	for _, selector := range []string{`:n\6f(#target)`, `:i\73 (`} {
		if selectors := parseSelectorList(selector); len(selectors) != 0 {
			t.Errorf("malformed escaped functional pseudo-class %q parsed as %#v", selector, selectors)
		}
	}
}

func TestCSSSelectorEscapedPseudoClassIdentifiers(t *testing.T) {
	for _, source := range []string{`:\72 oot`, `:\72oot`, `:\72 \6f ot`} {
		selectors := parseSelectorList(source)
		if got := serializeCSSSelectorList(selectors); got != ":root" {
			t.Errorf("parseSelectorList(%q) = %q, want :root", source, got)
		}
	}
	doc, err := parseDocument(strings.NewReader(`<html id="root"><body><div id="other"></div></body></html>`))
	if err != nil {
		t.Fatal(err)
	}
	for _, source := range []string{`:\72 oot`, `:\72oot`} {
		got := findCSSMatch(doc.root, source)
		if got == nil || attribute(got, "id") != "root" {
			t.Errorf("escaped pseudo-class %q matched %#v, want #root", source, got)
		}
	}
	for _, source := range []string{`:\`, `:\72`} {
		if selectors := parseSelectorList(source); len(selectors) != 0 {
			t.Errorf("malformed escaped pseudo-class %q unexpectedly parsed as %#v", source, selectors)
		}
	}
}

func TestCSSSelectorEscapedIdentifiers(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body><main><p id="foo.bar" class="wide.item item">one</p><p id="123" class="hash#tag">two</p><p id="space name" class="space name">three</p></main></body></html>`))
	if err != nil { t.Fatal(err) }
	cases := map[string]string{
		`#foo\.bar`: "foo.bar",
		`.wide\.item`: "foo.bar",
			`#\31 23`: "123",
			`.hash\#tag`: "123",
			`#space\ name`: "space name",
		}
	for selector, wantID := range cases {
		got := findCSSMatch(doc.root, selector)
		if got == nil || attribute(got, "id") != wantID {
			t.Errorf("selector %q matched %#v, want id %q", selector, got, wantID)
		}
	}
	for _, selector := range []string{`#foo`, `#foo\.bar +`, `#\31 23 >`} {
		if got := findCSSMatch(doc.root, selector); got != nil {
			t.Errorf("malformed escaped selector %q unexpectedly matched", selector)
		}
	}
}


func TestCSSSelectorEscapedIdentifierSentinelIsReversible(t *testing.T) {
	const marker = "\uE000"
	doc, err := parseDocument(strings.NewReader("<html><body><p id=\"literal" + marker + "marker\" class=\"literal" + marker + "class\">one</p><p id=\"punctuation#dot.value\" class=\"punctuation#dot.value\">two</p></body></html>"))
	if err != nil {
		t.Fatal(err)
	}

	if got := findCSSMatch(doc.root, "#literal"+marker+"marker"); got == nil || attribute(got, "id") != "literal"+marker+"marker" {
		t.Fatalf("literal sentinel ID matched %#v", got)
	}
	if got := findCSSMatch(doc.root, ".literal"+marker+"class"); got == nil || attribute(got, "id") != "literal"+marker+"marker" {
		t.Fatalf("literal sentinel class matched %#v", got)
	}
	if got := findCSSMatch(doc.root, `#punctuation\#dot\.value`); got == nil || attribute(got, "id") != "punctuation#dot.value" {
		t.Fatalf("escaped punctuation ID matched %#v", got)
	}
	if got := findCSSMatch(doc.root, `.punctuation\#dot\.value`); got == nil || attribute(got, "id") != "punctuation#dot.value" {
		t.Fatalf("escaped punctuation class matched %#v", got)
	}
}


func TestCSSSelectorEscapedTagNamesAndSelectorListRecovery(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body><div id="target" class="valid">one</div><dív id="unicode">two</dív><p id="comma,id">three</p></body></html>`))
	if err != nil {
		t.Fatal(err)
	}

	for _, selector := range []string{`d\69 v#target`, `d\ED v#unicode`} {
		if got := findCSSMatch(doc.root, selector); got == nil {
			t.Errorf("escaped tag selector %q did not match", selector)
		}
	}

	if got := findCSSMatch(doc.root, `#comma\,id, .valid`); got == nil || attribute(got, "id") != "target" {
		t.Fatalf("selector list with escaped comma matched %#v, want #target", got)
	}
	if got := findCSSMatch(doc.root, `#broken>+, #target`); got == nil || attribute(got, "id") != "target" {
		t.Fatalf("malformed selector-list branch prevented valid match: %#v", got)
	}
	for _, selector := range []string{`d`, `#bad`} {
		if got := findCSSMatch(doc.root, selector); got != nil {
			t.Errorf("malformed escape %q unexpectedly matched", selector)
		}
	}
}

func TestCSSSelectorSpecificityForEscapedIdentifiers(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body><style>
		div { color: green; }
		.card { color: blue; }
		#target { color: red; }
		d\69 v.card { background-color: yellow; }
	</style><div id="target" class="card">content</div></body></html>`))
	if err != nil {
		t.Fatal(err)
	}

	style, err := doc.ComputedStyle("#target")
	if err != nil {
		t.Fatal(err)
	}
	if got, _ := style.Get("color"); got != "red" {
		t.Fatalf("ID selector color = %q, want red", got)
	}
	if got, _ := style.Get("background-color"); got != "yellow" {
		t.Fatalf("escaped tag compound background-color = %q, want yellow", got)
	}
}


func TestCSSUniversalSelectorInCompoundSpecificity(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body><style>
		.card { color: red; }
		*.card { color: blue; }
		*.card { outline-color: blue; }
		.card { outline-color: red; }
		div#target { background-color: green; }
		*#target { background-color: yellow; }
	</style><div id="target" class="card">content</div></body></html>`))
	if err != nil {
		t.Fatal(err)
	}

	for _, selector := range []string{`*.card`, `*#target`} {
		if got := findCSSMatch(doc.root, selector); got == nil || attribute(got, "id") != "target" {
			t.Errorf("universal compound selector %q matched %#v", selector, got)
		}
	}
	for _, selector := range []string{`*div`, `div*.card`} {
		if got := findCSSMatch(doc.root, selector); got != nil {
			t.Errorf("invalid universal/type compound %q unexpectedly matched <%s>", selector, got.Data)
		}
	}

	style, err := doc.ComputedStyle("#target")
	if err != nil {
		t.Fatal(err)
	}
	if got, _ := style.Get("color"); got != "blue" {
		t.Errorf("universal selector class cascade color = %q, want blue", got)
	}
	if got, _ := style.Get("outline-color"); got != "red" {
		t.Errorf("universal selector must have zero type specificity: outline-color = %q, want red", got)
	}
	if got, _ := style.Get("background-color"); got != "green" {
		t.Errorf("type+ID specificity should beat universal+ID: got %q, want green", got)
	}
}


func TestCSSCompoundSpecificityAndSelectorListCascade(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body><style>
		.card { color: red; }
		.card.active { color: blue; }
		.card.active.active { color: green; }
		#target, .card.active.active.active { background-color: purple; }
		.card.active.active.active { background-color: orange; }
	</style><div id="target" class="card active">content</div></body></html>`))
	if err != nil { t.Fatal(err) }
	style, err := doc.ComputedStyle("#target")
	if err != nil { t.Fatal(err) }
	if got, _ := style.Get("color"); got != "green" { t.Errorf("repeated class specificity color = %q, want green", got) }
	if got, _ := style.Get("background-color"); got != "purple" { t.Errorf("selector-list branch specificity background-color = %q, want purple", got) }
}

func TestCSSSelectorListEmptyMembersAndInvalidCombinatorsRecover(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body><p id="target" class="valid">content</p></body></html>`))
	if err != nil { t.Fatal(err) }
	for _, selector := range []string{`, #target`, `#target,`, `, #missing, .valid,`} {
		if got := findCSSMatch(doc.root, selector); got == nil || attribute(got, "id") != "target" { t.Errorf("selector list %q failed to recover to valid member: %#v", selector, got) }
	}
	for _, selector := range []string{`#target >> p`, `#target + ~ p`, `> #target`, `#target >`} {
		if got := findCSSMatch(doc.root, selector); got != nil { t.Errorf("invalid combinator sequence %q unexpectedly matched", selector) }
	}
}


func TestCSSSpecificityForEscapedPunctuationAndUnicodeIdentifiers(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body><style>
		.café { color: blue; }
		#caf\e9 { color: red; }
		#comma\,id { background-color: green; }
		#comma\2C id { outline-color: purple; }
		i.\.active { color: orange; }
	</style><div id="café" class="café">unicode</div><p id="comma,id" class="foo">comma</p><i class=".active">dot</i></body></html>`))
	if err != nil { t.Fatal(err) }
	for _, selector := range []string{`#caf\e9`, `#comma\,id`, `#comma\2C id`, `i.\.active`} {
		if got := findCSSMatch(doc.root, selector); got == nil { t.Errorf("escaped identifier selector %q did not match", selector) }
	}
	style, err := doc.ComputedStyle(`#caf\e9`)
	if err != nil { t.Fatal(err) }
	if got, _ := style.Get("color"); got != "red" { t.Errorf("escaped Unicode ID specificity color = %q, want red", got) }
	style, err = doc.ComputedStyle(`#comma\,id`)
	if err != nil { t.Fatal(err) }
	if got, _ := style.Get("background-color"); got != "green" { t.Errorf("escaped punctuation background-color = %q, want green", got) }
	style, err = doc.ComputedStyle(`i.\.active`)
	if err != nil { t.Fatal(err) }
	if got, _ := style.Get("color"); got != "orange" { t.Errorf("escaped class punctuation color = %q, want orange", got) }
}

func TestCSSHexEscapeReplacementAndMalformedRecovery(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body><p id="bad�" class="valid">replacement</p></body></html>`))
	if err != nil { t.Fatal(err) }
	for _, selector := range []string{`#bad\110000`, `#bad\0`, `#bad\110000 `} {
		if got := findCSSMatch(doc.root, selector); got == nil || attribute(got, "id") != "bad�" {
			t.Errorf("out-of-range/null hex escape %q did not decode to replacement character: %#v", selector, got)
		}
	}
	for _, selector := range []string{`#bad`, `#bad\110000000`} {
		if got := findCSSMatch(doc.root, selector); got != nil {
			t.Errorf("malformed escape %q unexpectedly matched", selector)
		}
	}
}


func TestParseCSSRecoversAfterUnterminatedHeaderString(t *testing.T) {
	rules := parseCSS("broken 'selector\ninvalid ??? { color: black; }\np { color: green; }", 0)
	if len(rules) != 1 {
		t.Fatalf("parseCSS returned %d rules after malformed header string, want 1", len(rules))
	}
	if got := rules[0].declarations["color"].value; got != "green" {
		t.Fatalf("recovered rule color = %q, want green", got)
	}
}

func TestParseCSSRecoversAfterUnterminatedStringInRuleBody(t *testing.T) {
	rules := parseCSS("p { content: 'unterminated\ncolor: red; }\nspan { color: blue; }", 0)
	if len(rules) != 2 {
		t.Fatalf("parseCSS returned %d rules after malformed body string, want 2", len(rules))
	}
	if got := rules[0].declarations["color"].value; got != "red" {
		t.Fatalf("recovered declaration color = %q, want red", got)
	}
	if got := rules[1].declarations["color"].value; got != "blue" {
		t.Fatalf("following rule color = %q, want blue", got)
	}
}


func TestParseCSSPreservesEscapedCRLFInsideStrings(t *testing.T) {
	rules := parseCSS("p { content: 'before\\\r\n}after'; color: red; }\nspan { color: blue; }", 0)
	if len(rules) != 2 {
		t.Fatalf("parseCSS returned %d rules across escaped CRLF string continuation, want 2", len(rules))
	}
	if got := rules[0].declarations["color"].value; got != "red" {
		t.Fatalf("first rule color = %q, want red", got)
	}
	if got := rules[1].declarations["color"].value; got != "blue" {
		t.Fatalf("second rule color = %q, want blue", got)
	}
}

func TestFindCSSBlockStartPreservesEscapedCRLFInHeaderString(t *testing.T) {
	source := "p \"before\\\r\n{inside\" { color: red; }"
	want := strings.LastIndex(source, "{")
	if got := findCSSBlockStart(source); got != want {
		t.Fatalf("findCSSBlockStart() = %d, want actual block brace at %d", got, want)
	}
}


func TestParseCSSDeclarationsKeepsCommentMarkersAfterEscapedQuote(t *testing.T) {
	got := ParseInlineStyle(`content: "say \"/* literal */\""; color: red`)
	if want := `"say \"/* literal */\""`; got["content"] != want {
		t.Errorf("content = %q, want %q", got["content"], want)
	}
	if got["color"] != "red" {
		t.Errorf("color = %q, want red", got["color"])
	}
}

func TestParseCSSDeclarationsKeepsEscapedCommentDelimiters(t *testing.T) {
	got := ParseInlineStyle(`--escaped: foo\/\*bar; color: blue`)
	if got["--escaped"] != `foo\/\*bar` {
		t.Errorf("--escaped = %q, want escaped delimiter sequence", got["--escaped"])
	}
	if got["color"] != "blue" {
		t.Errorf("color = %q, want blue", got["color"])
	}
}


func TestParseCSSDeclarationsRecoversAfterUnterminatedStringAtFormFeed(t *testing.T) {
	got := ParseInlineStyle("content: 'broken\f/* comment */; color: red")
	if got["color"] != "red" {
		t.Errorf("color = %q, want red after form-feed string recovery", got["color"])
	}
}

func TestParseCSSRecoversAfterUnterminatedFormFeedStrings(t *testing.T) {
	rules := parseCSS("broken 'header\f{ color: black; }\np { content: 'broken\fcolor: red; }\nspan { color: blue; }", 0)
	if len(rules) != 2 {
		t.Fatalf("parseCSS returned %d rules after form-feed string recovery, want 2", len(rules))
	}
	if got := rules[0].declarations["color"].value; got != "red" {
		t.Errorf("recovered declaration color = %q, want red", got)
	}
	if got := rules[1].declarations["color"].value; got != "blue" {
		t.Errorf("following rule color = %q, want blue", got)
	}
}

func TestCSSAttributePresenceAndExactValueSelectors(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body>
		<a id="present" data-kind="primary" title="two words">one</a>
		<a id="missing" data-kind="secondary">two</a>
		<input id="empty" data-kind="">
	</body></html>`))
	if err != nil { t.Fatal(err) }

	cases := []struct {
		selector string
		wantID string
	}{
		{selector: `[data-kind]`, wantID: "present"},
		{selector: `[data-kind=primary]`, wantID: "present"},
		{selector: `a[data-kind="primary"]`, wantID: "present"},
		{selector: `[data-kind='secondary']`, wantID: "missing"},
		{selector: `[data-kind=""]`, wantID: "empty"},
		{selector: `a[title="two words"]`, wantID: "present"},
		{selector: `a[data-kind="primary"]#present`, wantID: "present"},
	}
	for _, tc := range cases {
		got := findCSSMatch(doc.root, tc.selector)
		if got == nil || attribute(got, "id") != tc.wantID {
			t.Errorf("selector %q matched %#v, want id %q", tc.selector, got, tc.wantID)
		}
	}
	for _, selector := range []string{`[data-missing]`, `[data-kind="absent"]`} {
		if got := findCSSMatch(doc.root, selector); got != nil {
			t.Errorf("unsupported or non-matching selector %q unexpectedly matched id %q", selector, attribute(got, "id"))
		}
	}
}

func TestCSSAttributeSelectorSpecificityAndCombinators(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body><style>
		.card[data-state="active"] { color: red; }
		#target { color: blue; }
		section [data-state="active"] { background-color: green; }
	</style><section><div id="target" class="card" data-state="active">content</div></section></body></html>`))
	if err != nil { t.Fatal(err) }
	style, err := doc.ComputedStyle("#target")
	if err != nil { t.Fatal(err) }
	if got, _ := style.Get("color"); got != "blue" {
		t.Errorf("ID specificity should beat class plus attribute: color = %q, want blue", got)
	}
	if got, _ := style.Get("background-color"); got != "green" {
		t.Errorf("descendant attribute selector background-color = %q, want green", got)
	}
}




func TestCSSAttributeSelectorNameCaseDependsOnNamespace(t *testing.T) {
	root := &xhtml.Node{Type: xhtml.DocumentNode}
	html := &xhtml.Node{
		Type: xhtml.ElementNode,
		Data: "div",
		Attr: []xhtml.Attribute{{Key: "id", Val: "html"}, {Key: "DATA-STATE", Val: "active"}},
	}
	svg := &xhtml.Node{
		Type: xhtml.ElementNode,
		Data: "svg",
		Namespace: "svg",
		Attr: []xhtml.Attribute{{Key: "id", Val: "svg"}, {Key: "viewBox", Val: "0 0 10 10"}},
	}
	math := &xhtml.Node{
		Type: xhtml.ElementNode,
		Data: "mi",
		Namespace: "math",
		Attr: []xhtml.Attribute{{Key: "id", Val: "math"}, {Key: "definitionURL", Val: "urn:example"}},
	}
	root.AppendChild(html)
	root.AppendChild(svg)
	root.AppendChild(math)

	for _, tc := range []struct {
		selector string
		wantID string
	}{
		{selector: `#html[data-state="active"]`, wantID: "html"},
		{selector: `#html[Data-State="active"]`, wantID: "html"},
		{selector: `#svg[viewBox]`, wantID: "svg"},
		{selector: `#math[definitionURL]`, wantID: "math"},
	} {
		got := findCSSMatch(root, tc.selector)
		if got == nil || attribute(got, "id") != tc.wantID {
			t.Errorf("selector %q matched %#v, want id %q", tc.selector, got, tc.wantID)
		}
	}

	for _, selector := range []string{
		`#svg[viewbox]`,
		`#math[definitionurl]`,
		`#math[DefinitionURL]`,
	} {
		if got := findCSSMatch(root, selector); got != nil {
			t.Errorf("selector %q unexpectedly matched id %q", selector, attribute(got, "id"))
		}
	}
}

func TestCSSAttributeSelectorMatchingOperators(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body>
		<div id="tokens" data-tags="alpha beta gamma" data-lang="en-US" data-prefix="prefix-value" data-suffix="value-suffix" data-substring="a-middle-z" data-case="MiXeD"></div>
		<div id="empty" data-empty=""></div>
	</body></html>`))
	if err != nil { t.Fatal(err) }
	cases := []struct { selector, wantID string }{
		{`[data-tags~="beta"]`, "tokens"},
		{`[data-lang|="en"]`, "tokens"},
		{`[data-prefix^="prefix"]`, "tokens"},
		{`[data-suffix$="suffix"]`, "tokens"},
		{`[data-substring*="middle"]`, "tokens"},
		{`[data-case="mixed" i]`, "tokens"},
		{`[data-case="MiXeD" s]`, "tokens"},
	}
	for _, tc := range cases {
		got := findCSSMatch(doc.root, tc.selector)
		if got == nil || attribute(got, "id") != tc.wantID { t.Errorf("selector %q matched %#v, want id %q", tc.selector, got, tc.wantID) }
	}
	for _, selector := range []string{
		`[data-tags~="delta"]`, `[data-lang|="us"]`, `[data-prefix^="fix"]`,
		`[data-suffix$="value"]`, `[data-substring*=""]`, `[data-case="mixed" s]`,
		`[data-empty^=""]`, `[data-empty$=""]`, `[data-empty*=""]`,
		`[data-tags~="beta" x]`, `[data-tags^=beta]`,
	} {
		if got := findCSSMatch(doc.root, selector); got != nil { t.Errorf("selector %q unexpectedly matched id %q", selector, attribute(got, "id")) }
	}
}

func TestCSSStructuralPseudoClasses(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html id="root"><body><style>
		:root { color: red; }
		section:empty { background-color: red; }
		section:first-child { font-weight: bold; }
		section:last-child { text-decoration: underline; }
		section:only-child { border-style: solid; }
		p:first-of-type { font-style: italic; }
		p:last-of-type { text-align: right; }
	</style>
	<div id="root"><section id="empty"></section><section id="space"> </section></div>
	<div id="single"><section id="only"><p id="first-p"></p><span></span><p id="last-p"></p></section></div>
	</body></html>`))
	if err != nil { t.Fatal(err) }
	cases := []struct { selector, wantID string }{
		{":root", "root"},
		{"section:empty", "empty"},
		{"section:first-child", "empty"},
		{"section:last-child", "space"},
		{"section:only-child", "only"},
		{"p:first-of-type", "first-p"},
		{"p:last-of-type", "last-p"},
	}
	for _, tc := range cases {
		got := findCSSMatch(doc.root, tc.selector)
		if got == nil || attribute(got, "id") != tc.wantID {
			t.Errorf("selector %q matched %#v, want id %q", tc.selector, got, tc.wantID)
		}
	}
	for _, selector := range []string{"p:only-child", "section:unknown"} {
		if got := findCSSMatch(doc.root, selector); got != nil && selector != "section:unknown" {
			t.Errorf("selector %q unexpectedly matched id %q", selector, attribute(got, "id"))
		}
	}
	style, err := doc.ComputedStyle("#root")
	if err != nil { t.Fatal(err) }
	if got, _ := style.Get("color"); got != "red" { t.Errorf(":root style color = %q, want red", got) }
	style, err = doc.ComputedStyle("#empty")
	if err != nil { t.Fatal(err) }
	if got, _ := style.Get("font-weight"); got != "bold" { t.Errorf(":first-child style font-weight = %q, want bold", got) }
}

func TestCSSNthChildPseudoClasses(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body><style>
		li:nth-child(odd) { color: red; }
		li:nth-child(even) { font-weight: bold; }
		li:nth-child(2n + 1) { text-decoration: underline; }
		li:nth-last-child(2) { font-style: italic; }
		li:nth-child(-n+3) { text-align: right; }
	</style>
	<ul><li id="one"></li><li id="two"></li><li id="three"></li><li id="four"></li><li id="five"></li></ul>
	</body></html>`))
	if err != nil { t.Fatal(err) }
	cases := []struct { selector, wantID string }{
		{"li:nth-child(odd)", "one"},
		{"li:nth-child(even)", "two"},
		{"li:nth-child(2n+1)", "one"},
		{"li:nth-child(-n+3)", "one"},
		{"li:nth-child(4)", "four"},
		{"li:nth-last-child(2)", "four"},
	}
	for _, tc := range cases {
		got := findCSSMatch(doc.root, tc.selector)
		if got == nil || attribute(got, "id") != tc.wantID {
			t.Errorf("selector %q matched %#v, want id %q", tc.selector, got, tc.wantID)
		}
	}
	for _, selector := range []string{"li:nth-child()", "li:nth-child(2n+)", "li:nth-last-child(2x)"} {
		if got := findCSSMatch(doc.root, selector); got != nil {
			t.Errorf("invalid selector %q unexpectedly matched id %q", selector, attribute(got, "id"))
		}
	}
	style, err := doc.ComputedStyle("#three")
	if err != nil { t.Fatal(err) }
	for property, want := range map[string]string{
		"color": "red", "text-decoration": "underline", "text-align": "right",
	} {
		if got, _ := style.Get(property); got != want { t.Errorf("%s = %q, want %q", property, got, want) }
	}
}

func TestCSSNthOfTypePseudoClasses(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body><style>
		p:nth-of-type(odd) { color: red; }
		p:nth-of-type(2) { font-weight: bold; }
		p:nth-last-of-type(1) { font-style: italic; }
		p:nth-last-of-type(2n+1) { text-decoration: underline; }
	</style>
	<section><p id="first"></p><span></span><p id="second"></p><div></div><p id="third"></p><p id="fourth"></p></section>
	</body></html>`))
	if err != nil { t.Fatal(err) }
	cases := []struct { selector, wantID string }{
		{"p:nth-of-type(odd)", "first"},
		{"p:nth-of-type(2)", "second"},
		{"p:nth-last-of-type(1)", "fourth"},
		{"p:nth-last-of-type(2n+1)", "second"},
	}
	for _, tc := range cases {
		got := findCSSMatch(doc.root, tc.selector)
		if got == nil || attribute(got, "id") != tc.wantID {
			t.Errorf("selector %q matched %#v, want id %q", tc.selector, got, tc.wantID)
		}
	}
	style, err := doc.ComputedStyle("#second")
	if err != nil { t.Fatal(err) }
	for property, want := range map[string]string{
		"font-weight": "bold", "text-decoration": "underline",
	} {
		if got, _ := style.Get(property); got != want { t.Errorf("%s = %q, want %q", property, got, want) }
	}
	if got, err := doc.ComputedStyle("#first"); err != nil {
		t.Fatal(err)
	} else if value, _ := got.Get("color"); value != "red" {
		t.Errorf("first paragraph color = %q, want red", value)
	}
}

func TestCSSNotPseudoClass(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body><style>
		.target { color: red; }
		:not(#excluded).target { color: blue; }
		div:not(.muted) { font-weight: bold; }
		p:not([hidden]) { text-decoration: underline; }
		span:not(:first-child) { font-style: italic; }
	</style>
	<div id="target" class="target"><p id="visible"></p><p id="hidden" hidden></p><span id="later"></span></div>
	<div id="excluded" class="target"></div>
	</body></html>`))
	if err != nil { t.Fatal(err) }
	for _, tc := range []struct { selector, wantID string }{
		{":not(#excluded).target", "target"},
		{"div:not(.muted)", "target"},
		{"p:not([hidden])", "visible"},
		{"span:not(:first-child)", "later"},
	} {
		got := findCSSMatch(doc.root, tc.selector)
		if got == nil || attribute(got, "id") != tc.wantID {
			t.Errorf("selector %q matched %#v, want id %q", tc.selector, got, tc.wantID)
		}
	}
	for _, selector := range []string{":not()", ":not(.valid, :unknown)", ":not(.valid,)"} {
		if got := findCSSMatch(doc.root, selector); got != nil {
			t.Errorf("invalid :not selector %q unexpectedly matched id %q", selector, attribute(got, "id"))
		}
	}
	style, err := doc.ComputedStyle("#target")
	if err != nil { t.Fatal(err) }
	if got, _ := style.Get("color"); got != "blue" {
		t.Errorf(":not() specificity color = %q, want blue", got)
	}
	if got, _ := style.Get("font-weight"); got != "bold" {
		t.Errorf(":not() compound selector font-weight = %q, want bold", got)
	}
}

func TestCSSSelectorListQuotedAndEscapedCommas(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body><style>
		[data-value="a,b"] { color: red; }
		[data-value="a\,b"] { background-color: blue; }
		.missing, [data-value="a,b"] { font-weight: bold; }
		[data-value="a,b"], :unsupported { text-decoration: underline; }
	</style>
	<div id="target" data-value="a,b"></div>
	</body></html>`))
	if err != nil { t.Fatal(err) }
	style, err := doc.ComputedStyle("#target")
	if err != nil { t.Fatal(err) }
	for property, want := range map[string]string{
		"color": "red",
		"background-color": "blue",
		"font-weight": "bold",
		"text-decoration": "underline",
	} {
		if got, _ := style.Get(property); got != want {
			t.Errorf("%s = %q, want %q", property, got, want)
		}
	}
}

func TestCSSAttributeSelectorBracketAndEscapeBoundaries(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body>
		<div id="single" data-value="a]b"></div>
		<div id="nested" data-value="a[b]c"></div>
		<div id="escaped" data-value="left]right"></div>
	</body></html>`))
	if err != nil { t.Fatal(err) }
	cases := []struct { selector, wantID string }{
		{`[data-value="a]b"]`, "single"},
		{`[data-value="a[b]c"]`, "nested"},
		{`[data-value="left\]right"]`, "escaped"},
	}
	for _, tc := range cases {
		got := findCSSMatch(doc.root, tc.selector)
		if got == nil || attribute(got, "id") != tc.wantID {
			t.Errorf("selector %q matched %#v, want id %q", tc.selector, got, tc.wantID)
		}
	}
	for _, selector := range []string{`[data-value="a]b]`, `[data-value="a[b]c"]tail]`} {
		if got := findCSSMatch(doc.root, selector); got != nil {
			t.Errorf("malformed selector %q unexpectedly matched id %q", selector, attribute(got, "id"))
		}
	}
}

func TestCSSAttributeSelectorUnquotedValues(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body>
		<input id="plain" type="text" data-kind="primary">
		<input id="upper" type="TEXT" data-kind="Primary">
	</body></html>`))
	if err != nil { t.Fatal(err) }
	cases := []struct { selector, wantID string }{
		{`[type=text]`, "plain"},
		{`[type=TEXT i]`, "plain"},
		{`[type=TEXT s]`, "upper"},
		{`[data-kind=pri\6d ary]`, "plain"},
		{`[data-kind=pri\6d ary i]`, "plain"},
		{`input#upper[type=TEXT i]`, "upper"},
	}
	for _, tc := range cases {
		got := findCSSMatch(doc.root, tc.selector)
		if got == nil || attribute(got, "id") != tc.wantID {
			t.Errorf("selector %q matched %#v, want id %q", tc.selector, got, tc.wantID)
		}
	}
	for _, selector := range []string{
		`[type=]`, `[type=two words]`, `[type="text" invalid]`,
		`[type=te"xt]`, `[type=te\
st]`,
	} {
		if got := findCSSMatch(doc.root, selector); got != nil {
			t.Errorf("invalid selector %q unexpectedly matched id %q", selector, attribute(got, "id"))
		}
	}
}

func TestCSSAttributeSelectorEscapedStringValues(t *testing.T) {
	doc, err := parseDocument(strings.NewReader("<html><body><div id=\"space\" data-value=\"two words\"></div><div id=\"unicode\" data-value=\"café\"></div><div id=\"quote\" data-value=\"say &quot;hi&quot;\"></div><div id=\"continued\" data-value=\"joined\"></div></body></html>"))
	if err != nil { t.Fatal(err) }
	cases := []struct { selector, wantID string }{
		{"[data-value=\"two\\ words\"]", "space"},
		{"[data-value=\"caf\\e9 \"]", "unicode"},
		{"[data-value=\"say \\\"hi\\\"\"]", "quote"},
		{"[data-value=\"join\\\ned\"]", "continued"},
	}
	for _, tc := range cases {
		got := findCSSMatch(doc.root, tc.selector)
		if got == nil || attribute(got, "id") != tc.wantID {
			t.Errorf("selector %q matched %#v, want id %q", tc.selector, got, tc.wantID)
		}
	}
	if got := findCSSMatch(doc.root, `[data-value="caf\11000000"]`); got != nil {
		t.Errorf("out-of-range escaped value unexpectedly matched id %q", attribute(got, "id"))
	}
	if got := findCSSMatch(doc.root, "[data-value=\"two\\\"]"); got != nil {
		t.Errorf("malformed escaped value unexpectedly matched id %q", attribute(got, "id"))
	}
}
func TestCSSAttributeSelectorOperatorSpecificity(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body><style>
		.card[data-tags~="active"] { color: red; }
		#target { color: blue; }
	</style><div id="target" class="card" data-tags="active selected"></div></body></html>`))
	if err != nil { t.Fatal(err) }
	style, err := doc.ComputedStyle("#target")
	if err != nil { t.Fatal(err) }
	if got, _ := style.Get("color"); got != "blue" { t.Errorf("ID specificity should beat class plus attribute operator: color = %q, want blue", got) }
}


func TestCSSIsAndWhereFunctionalPseudoClasses(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body><style>
		.target { color: red; font-style: italic; }
		:is(.missing, #target) { color: blue; }
		:where(#target) { color: green; font-style: normal; font-weight: bold; }
		section :is(.container > #target, .missing) { text-decoration: underline; }
	</style>
	<section class="container"><div id="target" class="target"><p id="child" class="child"></p></div></section>
	</body></html>`))
	if err != nil { t.Fatal(err) }

	for _, selector := range []string{
		":is(.missing, #target)",
		":where(.missing, #target)",
		"section :is(.container > #target, .missing)",
	} {
		got := findCSSMatch(doc.root, selector)
		if got == nil || attribute(got, "id") != "target" {
			t.Errorf("selector %q matched %#v, want #target", selector, got)
		}
	}
	for _, selector := range []string{
		":is(:unsupported, :unknown)",
		":where(:unsupported, :unknown)",
		":is()",
		":where()",
	} {
		if got := findCSSMatch(doc.root, selector); got != nil {
			t.Errorf("invalid selector %q unexpectedly matched id %q", selector, attribute(got, "id"))
		}
	}

	style, err := doc.ComputedStyle("#target")
	if err != nil { t.Fatal(err) }
	if got, _ := style.Get("color"); got != "blue" {
		t.Errorf(":is() should use the maximum argument specificity: color = %q, want blue", got)
	}
	if got, _ := style.Get("font-style"); got != "italic" {
		t.Errorf(":where() should contribute zero specificity: font-style = %q, want italic", got)
	}
	if got, _ := style.Get("font-weight"); got != "bold" {
		t.Errorf(":where() should still match its argument: font-weight = %q, want bold", got)
	}
	if got, _ := style.Get("text-decoration"); got != "underline" {
		t.Errorf(":is() should support complex selector-list branches: text-decoration = %q, want underline", got)
	}
}


func TestCSSHasRelationalPseudoClass(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body><style>
		.card { color: red; }
		.card:has(.wrap > #deep) { color: blue; }
		:has(.never) { text-decoration: line-through; }
	</style>
	<div id="card" class="card">
		<span class="wrap"><b id="deep"></b></span>
		<i class="direct"></i>
	</div>
	<div id="sibling" class="card"></div><p class="next"></p><aside class="later"></aside>
	</body></html>`))
	if err != nil { t.Fatal(err) }

	cases := []struct { selector, wantID string }{
		{".card:has(.deep)", ""},
		{".card:has(#deep)", "card"},
		{".card:has(.wrap > #deep)", "card"},
		{".card:has(> .direct)", "card"},
		{".card:has(> #deep)", ""},
		{".card:has(+ .next)", "sibling"},
		{".card:has(~ .later)", "card"},
	}
	for _, tc := range cases {
		got := findCSSMatch(doc.root, tc.selector)
		if tc.wantID == "" {
			if got != nil { t.Errorf("selector %q unexpectedly matched id %q", tc.selector, attribute(got, "id")) }
			continue
		}
		if got == nil || attribute(got, "id") != tc.wantID {
			t.Errorf("selector %q matched %#v, want id %q", tc.selector, got, tc.wantID)
		}
	}
	for _, selector := range []string{".card:has()", ".card:has(.valid, :unknown)", ".card:has(> )"} {
		if got := findCSSMatch(doc.root, selector); got != nil {
			t.Errorf("invalid :has() selector %q unexpectedly matched id %q", selector, attribute(got, "id"))
		}
	}

	style, err := doc.ComputedStyle("#card")
	if err != nil { t.Fatal(err) }
	if got, _ := style.Get("color"); got != "blue" {
		t.Errorf(":has() should include its most specific argument in specificity: color = %q, want blue", got)
	}
}


func TestCSSNotFunctionalPseudoClassSelectorLists(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body><style>
		.card { color: red; }
		.card:not(.missing, .disabled) { color: blue; }
		div:not(section > #target) { background-color: green; }
		div:not(section > #target, .card) { border-color: red; }
	</style>
	<section><div id="target" class="card"></div></section>
	<div id="other" class="card"></div>
	<div id="disabled" class="card disabled"></div>
	</body></html>`))
	if err != nil { t.Fatal(err) }

	for selector, wantID := range map[string]string{
		".card:not(.missing, .disabled)": "target",
		"div:not(section > #target)": "other",
	} {
		got := findCSSMatch(doc.root, selector)
		if got == nil || attribute(got, "id") != wantID {
			t.Errorf("selector %q matched %#v, want #%s", selector, got, wantID)
		}
	}
	for _, selector := range []string{
		"div:not(section > #target, .card)",
		".card:not(.disabled, .card)",
		".card:not()",
	} {
		if got := findCSSMatch(doc.root, selector); got != nil {
			t.Errorf("selector %q unexpectedly matched id %q", selector, attribute(got, "id"))
		}
	}

	style, err := doc.ComputedStyle("#other")
	if err != nil { t.Fatal(err) }
	if got, _ := style.Get("color"); got != "blue" {
		t.Errorf(":not() should use maximum argument specificity: color = %q, want blue", got)
	}
	if got, _ := style.Get("background-color"); got != "green" {
		t.Errorf(":not() should support complex selector arguments: background-color = %q, want green", got)
	}
}


func TestCSSNestedFunctionalPseudoClassComposition(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body><style>
		.item { color: red; }
		.item.featured { color: orange; }
		.item:not(:is(.disabled, #never)) { color: blue; }
		.item:not(:where(.disabled, .hidden)) { background-color: green; }
		.item:is(:not(.disabled), .featured) { border-color: purple; }
		.item:where(:not(.disabled), .featured) { text-decoration: underline; }
	</style>
	<div id="target" class="item featured"></div>
	<div id="disabled" class="item disabled"></div>
	<div id="featured-disabled" class="item featured disabled"></div>
	</body></html>`))
	if err != nil { t.Fatal(err) }

	for selector, wantID := range map[string]string{
		".item:not(:is(.disabled, #never))": "target",
		".item:not(:where(.disabled, .hidden))": "target",
		".item:is(:not(.disabled), .featured)": "target",
		".item:where(:not(.disabled), .featured)": "target",
	} {
		got := findCSSMatch(doc.root, selector)
		if got == nil || attribute(got, "id") != wantID {
			t.Errorf("selector %q matched %#v, want #%s", selector, got, wantID)
		}
	}
	if got := findCSSMatch(doc.root, ".item:not(:is(.disabled, #never))"); got == nil || attribute(got, "id") == "disabled" {
		t.Fatal(":not(:is()) unexpectedly matched a disabled item")
	}
	style, err := doc.ComputedStyle("#target")
	if err != nil { t.Fatal(err) }
	for property, want := range map[string]string{
		"color": "blue",
		"background-color": "green",
		"border-color": "purple",
		"text-decoration": "underline",
	} {
		if got, _ := style.Get(property); got != want {
			t.Errorf("%s = %q, want %q", property, got, want)
		}
	}
	featured, err := doc.ComputedStyle("#featured-disabled")
	if err != nil { t.Fatal(err) }
	if got, _ := featured.Get("border-color"); got != "purple" {
		t.Errorf("nested :is() alternative should match .featured: border-color = %q", got)
	}
}


func TestCSSForgivingFunctionalPseudoClassSelectorLists(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body><style>
		.target { color: red; font-style: italic; }
		:is(.missing, :unsupported, #target, .also-missing >) { color: blue; }
		:where(.missing, :unknown, #target, .broken >) { font-weight: bold; }
		:is(.missing, #target,) { text-decoration: underline; }
		:where(.missing, #target,) { border-color: green; }
		.target { background-color: yellow; }
	</style>
	<div id="target" class="target"></div>
	</body></html>`))
	if err != nil { t.Fatal(err) }

	for _, selector := range []string{
		":is(.missing, :unsupported, #target, .also-missing >)",
		":where(.missing, :unknown, #target, .broken >)",
		":is(.missing, #target,)",
		":where(.missing, #target,)",
	} {
		got := findCSSMatch(doc.root, selector)
		if got == nil || attribute(got, "id") != "target" {
			t.Errorf("forgiving selector %q matched %#v, want #target", selector, got)
		}
	}
	for _, selector := range []string{":is(:unsupported, :unknown)", ":where(:unsupported, :unknown)", ":is(,)", ":where(,)"} {
		if got := findCSSMatch(doc.root, selector); got != nil {
			t.Errorf("selector with no valid branches %q unexpectedly matched #%s", selector, attribute(got, "id"))
		}
	}

	style, err := doc.ComputedStyle("#target")
	if err != nil { t.Fatal(err) }
	for property, want := range map[string]string{
		"color": "blue",
		"font-style": "italic",
		"font-weight": "bold",
		"text-decoration": "underline",
		"border-color": "green",
	} {
		if got, _ := style.Get(property); got != want {
			t.Errorf("%s = %q, want %q", property, got, want)
		}
	}
}


func TestCSSTokenizeSelectorMalformedInput(t *testing.T) {
	invalid := []string{
		`a]`,
		`a)`,
		`a[title="unterminated]`,
		`a[title='unterminated]`,
		`a:not(.item`,
		"a\\",
	}
	for _, source := range invalid {
		t.Run(source, func(t *testing.T) {
			if tokens, ok := tokenizeCSSSelector(source); ok {
				t.Errorf("tokenizeCSSSelector(%q) = %#v, true; want rejection", source, tokens)
			}
		})
	}

	valid := []struct {
		source string
		want   []string
	}{
		{`section > .item`, []string{"section", ">", ".item"}},
		{`[title="a > b"]`, []string{`[title="a > b"]`}},
		{`[data-value='a,b']`, []string{`[data-value='a,b']`}},
		{`a\>b`, []string{`a\>b`}},
		{`a\2c b`, []string{`a\2c b`}},
		{`:is(.a, :not(.b))`, []string{`:is(.a, :not(.b))`}},
		{`[data-x="(a)"] > :is(.b, .c)`, []string{`[data-x="(a)"]`, ">", `:is(.b, .c)`}},
	}
	for _, tc := range valid {
		t.Run(tc.source, func(t *testing.T) {
			got, ok := tokenizeCSSSelector(tc.source)
			if !ok {
				t.Fatalf("tokenizeCSSSelector(%q) rejected valid input", tc.source)
			}
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("tokenizeCSSSelector(%q) = %#v, want %#v", tc.source, got, tc.want)
			}
		})
	}
}

func TestCSSSelectorListMalformedBranchRecovery(t *testing.T) {
	selectors := parseSelectorList(`a], #valid, :is(.broken`)
	if len(selectors) != 1 {
		t.Fatalf("parseSelectorList returned %d selectors, want only the valid branch", len(selectors))
	}
	if got := serializeCSSSelectorList(selectors); got != "#valid" {
		t.Errorf("serialized recovered selector list = %q, want #valid", got)
	}
}


func FuzzCSSSelectorParserDeterminism(f *testing.F) {
	for _, seed := range []string{
		`div > .item`,
		`[data-label="a,b > c"]`,
		`[data\\=key=value]`,
		`[data\\~]`,
		`[data\\20 name]`,
		`[data\\22 key]`,
		`:is(.active, :not(.disabled))`,
		`:i\\73 (#target, .missing)`,
		`div:n\\6ft(.missing)`,
		`div:n\\74 h-child(2)`,
		`div:i\\73 (:n\\6ft(.missing))`,
		`a\\2c b`,
			`a]`,
			`a:not(.broken`,
			`[title='unterminated]`,
			`a\`,
			`#one, :unknown, .three`,
			`((((((((`,
			`\x00\xff\xfe`,
	} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, source string) {
		firstTokens, firstOK := tokenizeCSSSelector(source)
		secondTokens, secondOK := tokenizeCSSSelector(source)
		if firstOK != secondOK || !reflect.DeepEqual(firstTokens, secondTokens) {
			t.Fatalf("tokenizer is not deterministic for %q: (%#v, %t) != (%#v, %t)", source, firstTokens, firstOK, secondTokens, secondOK)
		}

		firstSelectors := parseSelectorList(source)
		secondSelectors := parseSelectorList(source)
		firstSerialized := serializeCSSSelectorList(firstSelectors)
		secondSerialized := serializeCSSSelectorList(secondSelectors)
		if firstSerialized != secondSerialized {
			t.Fatalf("selector-list parser is not deterministic for %q: %q != %q", source, firstSerialized, secondSerialized)
		}
	})
}


// FuzzCSSSelectorMatchingDeterminism exercises the selector parser and matcher
// together against a fixed DOM. Repeated matching must return the same node;
// Go's fuzzing engine also reports any panic as a failure.
func FuzzCSSSelectorMatchingDeterminism(f *testing.F) {
	doc, err := parseDocument(strings.NewReader(`<html><body>
		<main id="main" class="container">
			<section class="group"><p id="first" class="item active" data-kind="primary"></p><p id="second" class="item"></p></section>
			<aside id="aside"><span class="badge"></span></aside>
		</main>
		<footer id="footer"></footer>
	</body></html>`))
	if err != nil {
		f.Fatalf("parse fuzz fixture: %v", err)
	}

	for _, seed := range []string{
		"main > section .item",
		".item:nth-child(2)",
		"main:has(> section > #first)",
		".item:not(.disabled, [hidden])",
		":is(#first, .missing)",
		"[data-kind=primary i]",
		"section + aside",
		"a]",
		":has(.broken",
		"[title='unterminated]",
		"\\",
		"",
	} {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, source string) {
		if len(source) > 1<<16 {
			t.Skip()
		}
		first := findCSSMatch(doc.root, source)
		second := findCSSMatch(doc.root, source)
		if first != second {
			t.Fatalf("selector %q matched different nodes on repeated evaluation: %p != %p", source, first, second)
		}
	})
}


func TestCSSEmptyPseudoClassIgnoresCommentsButNotText(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body>
		<section id="comment-only"><!-- comments do not make an element non-empty --></section>
		<section id="whitespace"> </section>
		<section id="text">content</section>
		<section id="child"><span></span></section>
	</body></html>`))
	if err != nil {
		t.Fatal(err)
	}

	for _, selector := range []string{"#comment-only:empty"} {
		if got := findCSSMatch(doc.root, selector); got == nil {
			t.Errorf("selector %q should match an element containing only comments", selector)
		}
	}
	for _, selector := range []string{"#whitespace:empty", "#text:empty", "#child:empty"} {
		if got := findCSSMatch(doc.root, selector); got != nil {
			t.Errorf("selector %q unexpectedly matched non-empty element", selector)
		}
	}
}


func TestCSSSpecificityUsesLexicographicComponents(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html id="target" class="a b c d e f g h i j"><body>
		<style>
			#target { color: blue; }
			.a.b.c.d.e.f.g.h.i.j { color: red; }
		</style>
	</body></html>`))
	if err != nil { t.Fatal(err) }
	style, err := doc.ComputedStyle("#target")
	if err != nil { t.Fatal(err) }
	if got, _ := style.Get("color"); got != "blue" {
		t.Errorf("one ID must outrank ten classes; color = %q, want blue", got)
	}
}

func TestCSSInlineSpecificityOutranksLongCompoundSelector(t *testing.T) {
	pseudoChain := strings.Repeat(":root", 101)
	doc, err := parseDocument(strings.NewReader(`<html id="target" style="color: red"><body>
		<style>`+pseudoChain+` { color: blue; }</style>
	</body></html>`))
	if err != nil { t.Fatal(err) }
	style, err := doc.ComputedStyle("#target")
	if err != nil { t.Fatal(err) }
	if got, _ := style.Get("color"); got != "red" {
		t.Errorf("inline style must outrank arbitrarily long selector specificity; color = %q, want red", got)
	}
}


func TestCSSImportantCascadePrecedence(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body>
		<p id="sheet-important" style="color: red"></p>
		<p id="inline-important" style="color: red !important"></p>
		<p id="later-normal"></p>
		<p id="important-order"></p>
		<style>
			#sheet-important { color: blue !important; }
			p { color: green !important; }
			#inline-important { color: blue !important; }
			#later-normal { color: blue !important; }
			#later-normal { color: green; }
			#important-order { color: blue !important; }
			#important-order { color: orange !important; }
		</style>
	</body></html>`))
	if err != nil { t.Fatal(err) }

	cases := []struct { selector, want string }{
		{"#sheet-important", "blue"},
		{"#inline-important", "red"},
		{"#later-normal", "blue"},
		{"#important-order", "orange"},
	}
	for _, tc := range cases {
		style, err := doc.ComputedStyle(tc.selector)
		if err != nil { t.Fatalf("ComputedStyle(%q): %v", tc.selector, err) }
		if got, _ := style.Get("color"); got != tc.want {
			t.Errorf("ComputedStyle(%q).color = %q, want %q", tc.selector, got, tc.want)
		}
	}
}


func TestCSSCascadePreservesOrderAcrossStyleElements(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><head>
		<style>#target { color: red; }</style>
		<style>??? { color: black; } #target { color: blue; }</style>
		<style>#target { color: green; }</style>
	</head><body><p id="target"></p></body></html>`))
	if err != nil { t.Fatal(err) }

	style, err := doc.ComputedStyle("#target")
	if err != nil { t.Fatal(err) }
	if got, _ := style.Get("color"); got != "green" {
		t.Errorf("last style element must win equal-specificity cascade; color = %q, want green", got)
	}
}

func TestCSSLaterStyleElementDoesNotOverrideHigherSpecificity(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><head>
		<style>#target { color: red; }</style>
		<style>p { color: blue; }</style>
	</head><body><p id="target"></p></body></html>`))
	if err != nil { t.Fatal(err) }

	style, err := doc.ComputedStyle("#target")
	if err != nil { t.Fatal(err) }
	if got, _ := style.Get("color"); got != "red" {
		t.Errorf("later style element must not beat higher specificity; color = %q, want red", got)
	}
}


func TestCSSIntegratedSelectorSpecificityAndCascade(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><head>
		<style>
			#target, .target.extra.extra.extra { color: blue; }
			.target { color: red; }
			:is(.missing, #target) { background-color: blue; }
			.target.extra.extra { background-color: red; }
			:where(#target) { font-weight: normal; }
			.target { font-weight: bold; }
			#target { border-color: blue !important; }
			.target { border-color: red !important; }
		</style>
		<style>
			#target { color: green; }
			#target { border-color: orange !important; }
		</style>
	</head><body>
		<p id="target" class="target extra" style="text-decoration: underline !important"></p>
	</body></html>`))
	if err != nil { t.Fatal(err) }

	style, err := doc.ComputedStyle("#target")
	if err != nil { t.Fatal(err) }
	cases := []struct { property, want string }{
		{"color", "green"}, // selector-list ID branch and later equal-specificity source order
		{"background-color", "blue"}, // :is() takes the maximum argument specificity
		{"font-weight", "bold"}, // :where() contributes zero specificity
		{"border-color", "orange"}, // important still compares specificity, then source order
		{"text-decoration", "underline"}, // inline important wins stylesheet important
	}
	for _, tc := range cases {
		if got, _ := style.Get(tc.property); got != tc.want {
			t.Errorf("ComputedStyle(#target).%s = %q, want %q", tc.property, got, tc.want)
		}
	}
}


func TestCSSWideKeywordsInitialAndUnset(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><head><style>
		body { color: navy; display: block; font-weight: bold; }
		#target { color: initial; display: unset; font-weight: unset; }
		#initial { color: initial; display: initial; margin: initial; }
		#inherit { display: inherit; }
	</style></head><body>
		<div id="target"><span id="child"></span></div>
		<div id="initial"></div>
		<div id="inherit"></div>
	</body></html>`))
	if err != nil { t.Fatal(err) }

	cases := []struct { selector, property, want string }{
		{"#target", "color", "black"}, // initial overrides inherited parent color
		{"#target", "display", "inline"}, // unset on non-inherited property resolves to initial
		{"#target", "font-weight", "bold"}, // unset on inherited property resolves to parent
		{"#child", "color", "black"}, // child inherits the parent's computed initial value
		{"#initial", "display", "inline"},
		{"#initial", "margin", "0"},
		{"#inherit", "display", "block"},
	}
	for _, tc := range cases {
		style, err := doc.ComputedStyle(tc.selector)
		if err != nil { t.Fatalf("ComputedStyle(%q): %v", tc.selector, err) }
		if got, ok := style.Get(tc.property); !ok || got != tc.want {
			t.Errorf("ComputedStyle(%q).%s = %q (present=%v), want %q", tc.selector, tc.property, got, ok, tc.want)
		}
	}
}


func TestCSSWideInheritUsesParentComputedInitialValues(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><head><style>
		#parent { margin: 5px; }
		#child { margin: inherit; padding: inherit; opacity: inherit; position: inherit; overflow: inherit; }
	</style></head><body>
		<div id="parent"><span id="child"></span></div>
		<div id="defaults" style="margin: inherit; padding: inherit; opacity: inherit; position: inherit; overflow: inherit"></div>
	</body></html>`))
	if err != nil { t.Fatal(err) }

	cases := []struct { selector, property, want string }{
		{"#child", "margin", "5px"}, // explicit parent computed value
		{"#child", "padding", "0"},
		{"#child", "opacity", "1"},
		{"#child", "position", "static"},
		{"#child", "overflow", "visible"},
		{"#defaults", "margin", "0"}, // parent has only the modeled initial value
		{"#defaults", "padding", "0"},
		{"#defaults", "opacity", "1"},
		{"#defaults", "position", "static"},
		{"#defaults", "overflow", "visible"},
	}
	for _, tc := range cases {
		style, err := doc.ComputedStyle(tc.selector)
		if err != nil { t.Fatalf("ComputedStyle(%q): %v", tc.selector, err) }
		if got, ok := style.Get(tc.property); !ok || got != tc.want {
			t.Errorf("ComputedStyle(%q).%s = %q (present=%v), want %q", tc.selector, tc.property, got, ok, tc.want)
		}
	}
}

func TestCSSWideInheritUsesInitialValuesForExpandedProperties(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><head><style>
		#parent { margin: 8px; padding: 4px 6px; overflow: hidden auto; }
		#child { margin-top: inherit; margin-left: inherit; padding-right: inherit; padding-bottom: inherit; overflow-x: inherit; overflow-y: inherit; }
		#defaults { margin-top: inherit; margin-left: inherit; padding-right: inherit; padding-bottom: inherit; overflow-x: inherit; overflow-y: inherit; }
	</style></head><body>
		<div id="parent"><span id="child"></span></div>
		<div id="defaults"></div>
	</body></html>`))
	if err != nil { t.Fatal(err) }

	cases := []struct { selector, property, want string }{
		{"#child", "margin-top", "8px"},
		{"#child", "margin-left", "8px"},
		{"#child", "padding-right", "6px"},
		{"#child", "padding-bottom", "4px"},
		{"#child", "overflow-x", "hidden"},
		{"#child", "overflow-y", "auto"},
		{"#defaults", "margin-top", "0"},
		{"#defaults", "margin-left", "0"},
		{"#defaults", "padding-right", "0"},
		{"#defaults", "padding-bottom", "0"},
		{"#defaults", "overflow-x", "visible"},
		{"#defaults", "overflow-y", "visible"},
	}
	for _, tc := range cases {
		style, err := doc.ComputedStyle(tc.selector)
		if err != nil { t.Fatalf("ComputedStyle(%q): %v", tc.selector, err) }
		if got, ok := style.Get(tc.property); !ok || got != tc.want {
			t.Errorf("ComputedStyle(%q).%s = %q (present=%v), want %q", tc.selector, tc.property, got, ok, tc.want)
		}
	}
}

func TestCSSCustomPropertiesInheritByDefault(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><head><style>
		#parent { --theme-color: teal; --spacing: 12px; }
		#child { --theme-color: inherit; --spacing: unset; --missing: inherit; }
		#override { --theme-color: orange; }
		#initial { --theme-color: initial; }
		#unset { --theme-color: unset; }
	</style></head><body>
		<div id="parent">
			<span id="child"></span>
			<span id="override"></span>
			<span id="initial"></span>
			<span id="unset"></span>
		</div>
	</body></html>`))
	if err != nil { t.Fatal(err) }

	cases := []struct { selector, property, want string; present bool }{
		{"#child", "--theme-color", "teal", true},
		{"#child", "--spacing", "12px", true},
		{"#child", "--missing", "", false},
		{"#override", "--theme-color", "orange", true},
		{"#initial", "--theme-color", "", false},
		{"#unset", "--theme-color", "teal", true},
	}
	for _, tc := range cases {
		style, err := doc.ComputedStyle(tc.selector)
		if err != nil { t.Fatalf("ComputedStyle(%q): %v", tc.selector, err) }
		got, ok := style.Get(tc.property)
		if ok != tc.present || ok && got != tc.want {
			t.Errorf("ComputedStyle(%q).%s = %q (present=%v), want %q (present=%v)", tc.selector, tc.property, got, ok, tc.want, tc.present)
		}
	}
}

func TestCSSVarSubstitutionAndFallback(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><head><style>
		#parent { --accent: teal; --gap: 8px; color: var(--accent); }
		#child { color: var(--missing, red); margin: var(--gap); padding: var(--missing, var(--gap, 3px)); }
		#nested { --alias: var(--accent); color: var(--alias); }
		#override { --accent: purple; color: var(--accent); }
		#bad { color: var(--missing); }
	</style></head><body>
		<div id="parent"><span id="child"></span><span id="nested"></span><span id="override"></span><span id="bad"></span></div>
	</body></html>`))
	if err != nil { t.Fatal(err) }
	cases := []struct { selector, property, want string }{
		{"#parent", "color", "teal"},
		{"#child", "color", "red"},
		{"#child", "margin", "8px"},
		{"#child", "padding", "8px"},
		{"#nested", "color", "teal"},
		{"#override", "color", "purple"},
		{"#bad", "color", "teal"},
	}
	for _, tc := range cases {
		style, err := doc.ComputedStyle(tc.selector)
		if err != nil { t.Fatalf("ComputedStyle(%q): %v", tc.selector, err) }
		if got, ok := style.Get(tc.property); !ok || got != tc.want {
			t.Errorf("ComputedStyle(%q).%s = %q (present=%v), want %q", tc.selector, tc.property, got, ok, tc.want)
		}
	}
}

func TestCSSVarSubstitutionRespectsStringsAndFunctionBoundaries(t *testing.T) {
	custom := map[string]string{"--x": "blue"}
	cases := []struct {
		name, input, want string
		valid bool
	}{
		{name: "quoted single", input: "'var(--missing)'", want: "'var(--missing)'", valid: true},
		{name: "quoted double", input: "\"var(--missing)\"", want: "\"var(--missing)\"", valid: true},
		{name: "function name boundary", input: "myvar(--x)", want: "myvar(--x)", valid: true},
		{name: "nested function", input: "calc(1px + var(--x))", want: "calc(1px + blue)", valid: true},
		{name: "quoted fallback comma", input: "var(--missing, 'a,b')", want: "'a,b'", valid: true},
		{name: "escaped quote", input: "\"literal \\\" var(--missing)\"", want: "\"literal \\\" var(--missing)\"", valid: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := resolveCSSVariables(tc.input, custom, nil)
			if ok != tc.valid || got != tc.want {
				t.Errorf("resolveCSSVariables(%q) = (%q, %v), want (%q, %v)", tc.input, got, ok, tc.want, tc.valid)
			}
		})
	}
}

// FuzzCSSVarResolverMalformedInput checks that malformed and deeply nested
// var() token streams never panic and produce deterministic results.
func TestCSSVarRejectsMalformedCustomPropertyNames(t *testing.T) {
	custom := map[string]string{"--valid": "teal"}
	for _, input := range []string{
		"var(--, red)",
		"var(--1invalid, red)",
		"var(--bad name, red)",
		"var(--bad!, red)",
		"var(--bad/name, red)",
	} {
		if got, ok := resolveCSSVariables(input, custom, nil); ok {
			t.Errorf("resolveCSSVariables(%q) = %q, true; want invalid", input, got)
		}
	}
	invalidUTF8Name := "--" + string([]byte{0xff})
	if isValidCSSCustomPropertyName(invalidUTF8Name) {
		t.Errorf("isValidCSSCustomPropertyName(%q) = true; want false", invalidUTF8Name)
	}
	if _, ok := resolveCSSVariables("var("+invalidUTF8Name+")", custom, nil); ok {
		t.Error("var() accepted a custom-property name containing invalid UTF-8")
	}
	for _, input := range []string{
		"var(--valid)",
		"var(--valid-name, red)",
		"var(--valid_name, red)",
		"var(--valid2, red)",
		"var(--éclair, red)",
	} {
		_, _ = resolveCSSVariables(input, custom, nil)
	}
}

func FuzzCSSVarResolverMalformedInput(f *testing.F) {
	seeds := []string{
		"var(--missing)",
		"var(--missing, red)",
		"var(--x, calc(1px + var(--y, 2px)))",
		"var(--x",
		"var(--x,)",
		"var(--x,, red)",
		"var(--x, \"a,b\")",
		"myvar(--x)",
		"\"var(--x)\"",
		"var(--a, var(--b, var(--c, green)))",
		"var(--x, calc((1px + 2px)))",
	}
	for _, seed := range seeds { f.Add(seed) }
	f.Fuzz(func(t *testing.T, input string) {
		if len(input) > 512 { t.Skip() }
		custom := map[string]string{
			"--x": input,
			"--a": "var(--b, red)",
			"--b": "var(--a, blue)",
		}
		first, firstOK := resolveCSSVariables(input, custom, nil)
		second, secondOK := resolveCSSVariables(input, custom, nil)
		if firstOK != secondOK || first != second {
			t.Fatalf("nondeterministic result: first=(%q,%v), second=(%q,%v)", first, firstOK, second, secondOK)
		}
		// Also exercise the recursive custom-property path with fuzzed tokens.
		_, _ = resolveCSSCustomProperty("--x", custom, nil)
	})
}

func TestCSSVarCyclesUseFallbackOrBecomeInvalid(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><head><style>
		#node { --a: var(--b); --b: var(--a); color: var(--a, blue); background: var(--a); }
		#nested { color: var(--missing, var(--also-missing, green)); }
	</style></head><body><div id="node"></div><div id="nested"></div></body></html>`))
	if err != nil { t.Fatal(err) }
	node, err := doc.ComputedStyle("#node")
	if err != nil { t.Fatal(err) }
	if got, _ := node.Get("color"); got != "blue" { t.Errorf("cyclic var fallback color = %q, want blue", got) }
	if _, ok := node.Get("--a"); ok { t.Error("cyclic custom property --a should be invalid and absent") }
	if _, ok := node.Get("--b"); ok { t.Error("cyclic custom property --b should be invalid and absent") }
	if _, ok := node.Get("background"); ok { t.Error("unresolved var() must not create an unsupported background value") }
	nested, err := doc.ComputedStyle("#nested")
	if err != nil { t.Fatal(err) }
	if got, _ := nested.Get("color"); got != "green" { t.Errorf("nested fallback = %q, want green", got) }
}

func TestCSSParsingIsStableAcrossLineEndingsAndWhitespace(t *testing.T) {
	sources := []string{
		"#target {\n\tcolor: red;\n\tfont-weight: bold;\n}",
		"#target {\r\n\tcolor: red;\r\n\tfont-weight: bold;\r\n}",
		"#target {/* leading */ color: red; /* middle */ font-weight: bold;}",
	}
	for _, source := range sources {
		rules := parseCSS(source, 0)
		if len(rules) != 1 {
			t.Fatalf("parseCSS(%q) produced %d rules, want 1", source, len(rules))
		}
		for property, want := range map[string]string{"color": "red", "font-weight": "bold"} {
			if got := rules[0].declarations[property].value; got != want {
				t.Errorf("parseCSS(%q): %s = %q, want %q", source, property, got, want)
			}
		}
	}
}

func TestCSSInheritanceAcrossDeepDOMTree(t *testing.T) {
	var html strings.Builder
	html.WriteString("<html><head><style>body { color: teal; font-family: monospace; }</style></head><body>")
	for i := 0; i < 96; i++ { html.WriteString("<div>") }
	html.WriteString("<span id=\"deep-target\"></span>")
	for i := 0; i < 96; i++ { html.WriteString("</div>") }
	html.WriteString("</body></html>")

	doc, err := parseDocument(strings.NewReader(html.String()))
	if err != nil { t.Fatal(err) }
	style, err := doc.ComputedStyle("#deep-target")
	if err != nil { t.Fatal(err) }
	for property, want := range map[string]string{"color": "teal", "font-family": "monospace"} {
		if got, ok := style.Get(property); !ok || got != want {
			t.Errorf("deep inherited %s = %q (present=%v), want %q", property, got, ok, want)
		}
	}
}


func TestCSSComputedStyleCacheDoesNotLeakAcrossQueries(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><head><style>
		body { color: navy; font-weight: bold; }
		#first { color: red; }
		#second { color: green; }
	</style></head><body><div id="first"></div><div id="second"></div></body></html>`))
	if err != nil { t.Fatal(err) }

	first, err := doc.ComputedStyle("#first")
	if err != nil { t.Fatal(err) }
	first.values["color"] = "mutated"
	first.values["font-weight"] = "normal"

	second, err := doc.ComputedStyle("#second")
	if err != nil { t.Fatal(err) }
	if got, _ := second.Get("color"); got != "green" {
		t.Errorf("second query color = %q, want green", got)
	}
	if got, _ := second.Get("font-weight"); got != "bold" {
		t.Errorf("second query inherited font-weight = %q, want bold", got)
	}
}

func BenchmarkCSSComputedStyleDeepTree(b *testing.B) {
	var html strings.Builder
	html.WriteString("<html><head><style>body { color: teal; font-weight: bold; }</style></head><body>")
	for i := 0; i < 128; i++ { html.WriteString("<div>") }
	html.WriteString("<span id=\"benchmark-target\"></span>")
	for i := 0; i < 128; i++ { html.WriteString("</div>") }
	html.WriteString("</body></html>")
	doc, err := parseDocument(strings.NewReader(html.String()))
	if err != nil { b.Fatal(err) }
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := doc.ComputedStyle("#benchmark-target"); err != nil { b.Fatal(err) }
	}
}


func TestCSSComputedStyleCacheReusesAncestorsWithoutMutation(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><head><style>
		body { color: navy; font-weight: bold; }
		#parent { font-style: italic; }
		#child { color: red; }
	</style></head><body><div id="parent"><span id="child"></span></div></body></html>`))
	if err != nil { t.Fatal(err) }
	rules := collectCSSRules(doc.root)
	parent := findCSSMatch(doc.root, "#parent")
	child := findCSSMatch(doc.root, "#child")
	if parent == nil || child == nil { t.Fatal("fixture elements were not found") }

	cache := make(map[*xhtml.Node]map[string]string)
	parentStyle := computeNodeStyleCached(parent, rules, cache)
	if got := parentStyle["color"]; got != "navy" {
		t.Fatalf("parent color = %q, want navy", got)
	}
	if got := parentStyle["font-style"]; got != "italic" {
		t.Fatalf("parent font-style = %q, want italic", got)
	}
	cachedParent := computeNodeStyleCached(parent, rules, cache)
	cachedParent["cache-probe"] = "shared"
	if parentStyle["cache-probe"] != "shared" {
		t.Fatal("repeated lookup did not return the cached parent map")
	}
	delete(cachedParent, "cache-probe")

	childStyle := computeNodeStyleCached(child, rules, cache)
	if got := childStyle["color"]; got != "red" {
		t.Errorf("child color = %q, want red", got)
	}
	if got := childStyle["font-weight"]; got != "bold" {
		t.Errorf("child inherited font-weight = %q, want bold", got)
	}
	if got := childStyle["font-style"]; got != "italic" {
		t.Errorf("child inherited font-style = %q, want italic", got)
	}
	if got := parentStyle["color"]; got != "navy" {
		t.Errorf("child computation mutated parent color to %q", got)
	}
	if got := parentStyle["font-style"]; got != "italic" {
		t.Errorf("child computation mutated parent font-style to %q", got)
	}
	if len(cache) < 4 {
		t.Errorf("cache contains %d computed nodes, want ancestor chain and target", len(cache))
	}
}


func TestCSSVarFunctionNamesAreASCIICaseInsensitive(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><head><style>
		#target { --accent: rebeccapurple; color: VAR(--accent); background: Var(--missing, teal); border-color: vAr(--absent); }
	</style></head><body><div id="target"></div></body></html>`))
	if err != nil { t.Fatal(err) }

	style, err := doc.ComputedStyle("#target")
	if err != nil { t.Fatal(err) }
	for property, want := range map[string]string{
		"--accent": "rebeccapurple",
		"color": "rebeccapurple",
		"background": "teal",
	} {
		if got, ok := style.Get(property); !ok || got != want {
			t.Errorf("%s = %q (present=%v), want %q", property, got, ok, want)
		}
	}
	if _, ok := style.Get("border-color"); ok {
		t.Error("unresolved mixed-case var() should invalidate the declaration")
	}
}



func TestCSSCustomPropertyReferenceScannerIgnoresQuotedAndEscapedText(t *testing.T) {
	for _, value := range []string{
		`"var(--ignored)"`,
		`\\var(--escaped)`,
		`content(var(--visible, var(--nested)))`,
	} {
		got := cssCustomPropertyReferences(value)
		if value == `content(var(--visible, var(--nested)))` {
			if len(got) != 2 || got[0] != "--visible" || got[1] != "--nested" {
				t.Errorf("cssCustomPropertyReferences(%q) = %#v, want visible and nested", value, got)
			}
		} else if len(got) != 0 {
			t.Errorf("cssCustomPropertyReferences(%q) = %#v, want no references", value, got)
		}
	}
}


func TestCSSCustomPropertyCyclesCannotBeBrokenByFallbacks(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><head><style>
		#node {
			--a: var(--b, red);
			--b: var(--a, blue);
			--self: var(--self, orange);
			--dependent: var(--a, purple);
			--independent: var(--missing, teal);
			color: var(--a, green);
			background: var(--dependent, black);
			border-color: var(--self, pink);
		}
	</style></head><body><div id="node"></div></body></html>`))
	if err != nil { t.Fatal(err) }
	style, err := doc.ComputedStyle("#node")
	if err != nil { t.Fatal(err) }

	for _, property := range []string{"--a", "--b", "--self"} {
		if _, ok := style.Get(property); ok {
			t.Errorf("cyclic custom property %s should be invalid", property)
		}
	}
	for property, want := range map[string]string{
		"--dependent": "purple",
		"--independent": "teal",
		"color": "green",
		"background": "purple",
		"border-color": "pink",
	} {
		if got, ok := style.Get(property); !ok || got != want {
			t.Errorf("%s = %q (present=%v), want %q", property, got, ok, want)
		}
	}
}

func TestCSSCustomPropertyCycleDetectionIncludesNestedFallbackReferences(t *testing.T) {
	custom := map[string]string{
		"--a": "var(--missing, var(--b, red))",
		"--b": "var(--a)",
		"--safe": "var(--missing, var(--also-missing, teal))",
	}
	cycles := findCSSCustomPropertyCycles(custom)
	for _, name := range []string{"--a", "--b"} {
		if !cycles[name] { t.Errorf("cycle set does not contain %s", name) }
	}
	if cycles["--safe"] { t.Error("non-cyclic fallback chain was marked cyclic") }
}


func FuzzCSSCustomPropertyCycleGraph(f *testing.F) {
	for _, seed := range []string{"", "a", "abcdef", "aaaaaaaa", "0123456789", "cycle-cycle"} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, input string) {
		if len(input) > 512 { t.Skip() }
		count := len(input)
		if count == 0 { count = 1 }
		custom := make(map[string]string, count)
		for i := 0; i < count; i++ {
			target := 0
			if len(input) > 0 { target = int(input[i]) % count }
			custom[fmt.Sprintf("--p%d", i)] = fmt.Sprintf("var(--p%d, var(--missing, value))", target)
		}
		first := findCSSCustomPropertyCycles(custom)
		second := findCSSCustomPropertyCycles(custom)
		if len(first) != len(second) {
			t.Fatalf("cycle graph result is nondeterministic: %d entries then %d", len(first), len(second))
		}
		for name := range first {
			if !second[name] { t.Fatalf("cycle graph result changed for %s", name) }
		}
		for name := range second {
			if !first[name] { t.Fatalf("cycle graph result changed for %s", name) }
		}
		for name := range first {
			if _, exists := custom[name]; !exists {
				t.Fatalf("cycle result contains unknown property %q", name)
			}
		}
	})
}

func TestCSSCustomPropertyCycleGraphHandlesLongDependencyChains(t *testing.T) {
	const count = 12000
	custom := make(map[string]string, count)
	for i := 0; i < count-1; i++ {
		custom[fmt.Sprintf("--p%d", i)] = fmt.Sprintf("var(--p%d)", i+1)
	}
	custom[fmt.Sprintf("--p%d", count-1)] = "var(--missing, safe)"
	if cycles := findCSSCustomPropertyCycles(custom); len(cycles) != 0 {
		t.Fatalf("acyclic dependency chain produced %d cycle members", len(cycles))
	}
	custom[fmt.Sprintf("--p%d", count-1)] = "var(--p0)"
	if cycles := findCSSCustomPropertyCycles(custom); len(cycles) != count {
		t.Fatalf("closed dependency chain produced %d cycle members, want %d", len(cycles), count)
	}
}

func BenchmarkCSSCustomPropertyCycleGraph(b *testing.B) {
	const count = 512
	custom := make(map[string]string, count)
	for i := 0; i < count-1; i++ {
		custom[fmt.Sprintf("--p%d", i)] = fmt.Sprintf("var(--p%d)", i+1)
	}
	custom[fmt.Sprintf("--p%d", count-1)] = "var(--p0)"
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = findCSSCustomPropertyCycles(custom)
	}
}


func TestCSSCustomPropertyCycleGraphDeduplicatesRepeatedAndMissingEdges(t *testing.T) {
	var repeated strings.Builder
	for i := 0; i < 128; i++ {
		repeated.WriteString("var(--leaf) var(--missing) ")
	}
	custom := map[string]string{
		"--root": repeated.String(),
		"--leaf": "var(--missing) var(--missing)",
	}
	if cycles := findCSSCustomPropertyCycles(custom); len(cycles) != 0 {
		t.Fatalf("repeated missing references produced %d false cycle members", len(cycles))
	}

	custom["--leaf"] = "var(--root) var(--root) var(--root)"
	if cycles := findCSSCustomPropertyCycles(custom); len(cycles) != 2 || !cycles["--root"] || !cycles["--leaf"] {
		t.Fatalf("repeated edges failed to preserve the real cycle: %#v", cycles)
	}
}

func BenchmarkCSSCustomPropertyCycleGraphRepeatedEdges(b *testing.B) {
	const count, repetitions = 512, 32
	custom := make(map[string]string, count)
	for i := 0; i < count; i++ {
		var value strings.Builder
		target := (i + 1) % count
		for j := 0; j < repetitions; j++ {
			fmt.Fprintf(&value, "var(--p%d) var(--missing) ", target)
		}
		custom[fmt.Sprintf("--p%d", i)] = value.String()
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = findCSSCustomPropertyCycles(custom)
	}
}


func TestCSSCustomPropertyCycleGraphSkipsPropertiesWithoutDeclaredEdges(t *testing.T) {
	if cycles := findCSSCustomPropertyCycles(nil); len(cycles) != 0 {
		t.Fatalf("empty graph produced cycles: %#v", cycles)
	}
	if cycles := findCSSCustomPropertyCycles(map[string]string{
		"--plain": "red",
		"--also-plain": "var(--missing, blue)",
	}); len(cycles) != 0 {
		t.Fatalf("graph without declared dependency edges produced cycles: %#v", cycles)
	}
	if cycles := findCSSCustomPropertyCycles(map[string]string{
		"--a": "var(--b)",
		"--b": "green",
		"--c": "var(--missing)",
	}); len(cycles) != 0 {
		t.Fatalf("acyclic sparse graph produced cycles: %#v", cycles)
	}
	cycles := findCSSCustomPropertyCycles(map[string]string{
		"--a": "var(--b)",
		"--b": "blue",
		"--c": "var(--d)",
		"--d": "var(--c)",
		"--plain": "white",
	})
	if len(cycles) != 2 || !cycles["--c"] || !cycles["--d"] {
		t.Fatalf("sparse graph cycles = %#v, want only --c and --d", cycles)
	}
}

func BenchmarkCSSCustomPropertyCycleGraphNoReferences(b *testing.B) {
	const count = 2048
	custom := make(map[string]string, count)
	for i := 0; i < count; i++ {
		custom[fmt.Sprintf("--p%d", i)] = "rgb(1, 2, 3)"
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = findCSSCustomPropertyCycles(custom)
	}
}

func BenchmarkCSSCustomPropertyCycleGraphSparseReferences(b *testing.B) {
	const count = 2048
	custom := make(map[string]string, count)
	for i := 0; i < count; i++ {
		custom[fmt.Sprintf("--p%d", i)] = "rgb(1, 2, 3)"
	}
	custom["--p0"] = "var(--p1)"
	custom["--p1"] = "var(--p2)"
	custom["--p2"] = "var(--p0)"
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = findCSSCustomPropertyCycles(custom)
	}
}


func TestCSSCustomPropertyInvalidLocalValueFallsBackToInheritedValue(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><head><style>
		#root { --tone: teal; --accent: orange; }
		#self-cycle { --tone: var(--tone); color: var(--tone); }
		#mutual-cycle { --tone: var(--accent); --accent: var(--tone); color: var(--tone); }
		#missing-reference { --tone: var(--missing); color: var(--tone); }
		#middle-cycle { --tone: var(--tone, red); }
	</style></head><body>
		<div id="root">
			<div id="self-cycle"></div>
			<div id="mutual-cycle"></div>
			<div id="missing-reference"></div>
			<div id="middle-cycle"><span id="descendant"></span></div>
		</div>
	</body></html>`))
	if err != nil { t.Fatal(err) }

	for selector, want := range map[string]string{
		"#self-cycle": "teal",
		"#mutual-cycle": "teal",
		"#missing-reference": "teal",
		"#descendant": "teal",
	} {
		style, err := doc.ComputedStyle(selector)
		if err != nil { t.Fatalf("ComputedStyle(%q): %v", selector, err) }
		if got, ok := style.Get("--tone"); !ok || got != want {
			t.Errorf("%s --tone = %q (present=%v), want inherited %q", selector, got, ok, want)
		}
		if selector != "#descendant" {
			if got, ok := style.Get("color"); !ok || got != want {
				t.Errorf("%s color = %q (present=%v), want %q", selector, got, ok, want)
			}
		} else if got, ok := style.Get("--accent"); !ok || got != "orange" {
			t.Errorf("%s inherited --accent = %q (present=%v), want orange", selector, got, ok)
		}
	}
}

func TestCSSCustomPropertyInvalidLocalValueWithoutInheritedValueRemainsUnset(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><head><style>
		#target { --tone: var(--tone); color: var(--tone); }
	</style></head><body><div id="target"></div></body></html>`))
	if err != nil { t.Fatal(err) }
	style, err := doc.ComputedStyle("#target")
	if err != nil { t.Fatal(err) }
	if _, ok := style.Get("--tone"); ok {
		t.Fatal("cyclic custom property without inherited value should remain unset")
	}
	if got, ok := style.Get("color"); !ok || got != "black" {
		t.Fatalf("unresolved ordinary declaration color = %q (present=%v), want modeled initial black", got, ok)
	}
}


func TestCSSWideKeywordsAreCaseInsensitive(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><head><style>
		#root { --tone: teal; color: navy; }
		#inherit { --tone: InHeRiT; color: INHERIT; }
		#unset { --tone: UnSeT; color: uNsEt; }
		#initial { --tone: INITIAL; color: InItIaL; }
		#case-value { --tone: TeAl; color: var(--tone); }
	</style></head><body><div id="root">
		<div id="inherit"></div><div id="unset"></div>
		<div id="initial"></div><div id="case-value"></div>
	</div></body></html>`))
	if err != nil { t.Fatal(err) }

	for selector, want := range map[string]string{
		"#inherit": "teal",
		"#unset": "teal",
		"#case-value": "TeAl",
	} {
		style, err := doc.ComputedStyle(selector)
		if err != nil { t.Fatalf("ComputedStyle(%q): %v", selector, err) }
		if got, ok := style.Get("--tone"); !ok || got != want {
			t.Errorf("%s --tone = %q (present=%v), want %q", selector, got, ok, want)
		}
	}
	for selector, want := range map[string]string{
		"#inherit": "navy",
		"#unset": "navy",
		"#initial": "black",
		"#case-value": "TeAl",
	} {
		style, err := doc.ComputedStyle(selector)
		if err != nil { t.Fatalf("ComputedStyle(%q): %v", selector, err) }
		if got, ok := style.Get("color"); !ok || got != want {
			t.Errorf("%s color = %q (present=%v), want %q", selector, got, ok, want)
		}
	}
	if style, err := doc.ComputedStyle("#initial"); err != nil {
		t.Fatal(err)
	} else if _, ok := style.Get("--tone"); ok {
		t.Error("initial custom property should have its guaranteed-invalid initial value")
	}
}


func TestCSSWideKeywordsFromVarSubstitutionAreNotReinterpreted(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><head><style>
		#root { color: navy; }
		#fallback-inherit { color: var(--missing, inherit); }
		#fallback-initial { color: var(--missing, initial); }
		#fallback-unset { color: var(--missing, unset); }
		#custom-keyword { --keyword: var(--missing, initial); color: var(--keyword); }
		#direct-inherit { color: inherit; }
		#direct-initial { color: initial; }
	</style></head><body><div id="root">
		<div id="fallback-inherit"></div>
		<div id="fallback-initial"></div>
		<div id="fallback-unset"></div>
		<div id="custom-keyword"></div>
		<div id="direct-inherit"></div>
		<div id="direct-initial"></div>
	</div></body></html>`))
	if err != nil { t.Fatal(err) }

	for selector, want := range map[string]string{
		"#fallback-inherit": "navy",
		"#fallback-initial": "navy",
		"#fallback-unset": "navy",
		"#custom-keyword": "navy",
		"#direct-inherit": "navy",
		"#direct-initial": "black",
	} {
		style, err := doc.ComputedStyle(selector)
		if err != nil { t.Fatalf("ComputedStyle(%q): %v", selector, err) }
		if got, ok := style.Get("color"); !ok || got != want {
			t.Errorf("%s color = %q (present=%v), want %q", selector, got, ok, want)
		}
	}
	if style, err := doc.ComputedStyle("#custom-keyword"); err != nil {
		t.Fatal(err)
	} else if got, ok := style.Get("--keyword"); !ok || got != "initial" {
		t.Errorf("custom property --keyword = %q (present=%v), want token value initial", got, ok)
	}
}


func TestUnsupportedCSSCascadeRollbackKeywordsAreNotExposed(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><head><style>
		#root { color: navy; --tone: teal; }
		#revert { color: black; color: revert; --tone: revert; }
		#revert-layer { color: green; color: revert-layer; --tone: revert-layer; }
		#lower { color: maroon; }
		#lower-revert { color: maroon; }
	</style></head><body>
		<div id="root">
			<div id="revert"></div>
			<div id="revert-layer"></div>
		</div>
		<div id="lower"></div>
		<div id="lower-revert" style="color: revert"></div>
	</body></html>`))
	if err != nil { t.Fatal(err) }

	for selector, want := range map[string]string{
		"#revert": "black",
		"#revert-layer": "green",
		"#lower": "maroon",
		"#lower-revert": "maroon",
	} {
		style, err := doc.ComputedStyle(selector)
		if err != nil { t.Fatalf("ComputedStyle(%q): %v", selector, err) }
		if got, ok := style.Get("color"); !ok || got != want {
			t.Errorf("%s color = %q (present=%v), want lower supported declaration %q", selector, got, ok, want)
		}
	}
	for _, selector := range []string{"#revert", "#revert-layer"} {
		style, err := doc.ComputedStyle(selector)
		if err != nil { t.Fatalf("ComputedStyle(%q): %v", selector, err) }
		if got, ok := style.Get("--tone"); !ok || got != "teal" {
			t.Errorf("%s --tone = %q (present=%v), want inherited teal", selector, got, ok)
		}
	}
	for _, declaration := range []string{"color: revert", "color: ReVeRt", "color: revert-layer", "--tone: revert", "--tone: revert-layer"} {
		if parsed := ParseInlineStyle(declaration); len(parsed) != 0 {
			t.Errorf("ParseInlineStyle(%q) = %#v, want unsupported rollback declaration omitted", declaration, parsed)
		}
	}
}


func TestCSSNthFormulaWhitespaceNormalization(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body><ul>
		<li id="first"></li><li id="second"></li><li id="third"></li><li id="fourth"></li>
	</ul></body></html>`))
	if err != nil { t.Fatal(err) }
	for _, selector := range []string{
		"li:nth-child(2n + 1)",
		"li:nth-child(2n\t+\t1)",
		"li:nth-child(2n\n+\n1)",
		"li:nth-child(2n\r+\r1)",
		"li:nth-child(2n\f+\f1)",
	} {
		if _, err := doc.ComputedStyle(selector); err != nil {
			t.Errorf("ComputedStyle(%q): valid CSS An+B whitespace rejected: %v", selector, err)
		}
	}
	for _, selector := range []string{
		"li:nth-child(2 n + 1)",
		"li:nth-child(2n 1)",
		"li:nth-child(2n +)",
	} {
		if _, err := doc.ComputedStyle(selector); err == nil {
			t.Errorf("ComputedStyle(%q) unexpectedly accepted invalid An+B formula", selector)
		}
	}
}


func TestCSSNthChildOfSelectorListFiltering(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<ul>
		<li id="first" class="active">one</li>
		<li id="plain">two</li>
		<li id="second" class="active featured">three</li>
		<li id="last" class="active">four</li>
	</ul>`))
	if err != nil { t.Fatal(err) }
	for selector, want := range map[string]string{
		"li:nth-child(1 of .active)": "first",
		"li:nth-child(2 of .active)": "second",
		"li:nth-child(3 of .active)": "last",
		"li:nth-last-child(1 of .active)": "last",
		"li:nth-last-child(2 of .active)": "second",
		"li:nth-child(2 of .active, .featured)": "second",
		"li:nth-child(2 of ul > li.active)": "second",
	} {
		got := findCSSMatch(doc.root, selector)
		if got == nil || attribute(got, "id") != want {
			t.Errorf("%s matched %v, want id=%s", selector, got, want)
		}
	}
	if got := findCSSMatch(doc.root, "li:nth-child(2 of .missing)"); got != nil {
		t.Fatalf("selector with no filtered siblings matched id=%s", attribute(got, "id"))
	}
}

func TestCSSNthChildOfSelectorListSpecificity(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><head><style>
		.active.featured { color: red; }
		li:nth-child(2 of .active) { color: blue; }
	</style></head><body><ul>
		<li class="active">one</li><li id="target" class="active featured">two</li>
	</ul></body></html>`))
	if err != nil { t.Fatal(err) }
	style, err := doc.ComputedStyle("#target")
	if err != nil { t.Fatal(err) }
	if got, _ := style.Get("color"); got != "blue" {
		t.Fatalf("filtered nth-child specificity produced color %q, want blue", got)
	}
}

func TestCSSNthChildOfSelectorListRejectsInvalidArguments(t *testing.T) {
	for _, selector := range []string{
		"li:nth-child(2n of )",
		"li:nth-child(2n of .active,)",
		"li:nth-child(2n of .active, :unknown)",
		"li:nth-of-type(2n of .active)",
		"li:nth-last-of-type(2n of .active)",
		"li:nth-child(2nof .active)",
	} {
		if got := parseSelectorList(selector); len(got) != 0 {
			t.Errorf("invalid selector %q parsed as %#v", selector, got)
		}
	}
}

func TestCSSNthChildOfClauseIgnoresNestedOfText(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<ul>
		<li data-kind="of">one</li><li data-kind="other">two</li><li data-kind="of">three</li>
	</ul>`))
	if err != nil { t.Fatal(err) }
	got := findCSSMatch(doc.root, `li:nth-child(2 of [data-kind="of"])`)
	if got == nil || attribute(got, "data-kind") != "of" {
		t.Fatalf("nested attribute value containing 'of' was not parsed correctly: %v", got)
	}
}


func TestCSSNthChildOfClauseHandlesNestedFunctionalSelectors(t *testing.T) {
	doc, err := parseDocument(strings.NewReader("<ul>"+
		"<li id=\"first\" data-kind=\"of\"></li>"+
		"<li id=\"plain\"></li>"+
		"<li id=\"second\" class=\"active\" data-kind=\"other\"></li>"+
		"<li id=\"third\" data-kind=\"of\"></li>"+
		"</ul>"))
	if err != nil { t.Fatal(err) }

	for selector, want := range map[string]string{
		"li:nth-child(2 of :is([data-kind=\"of\"], .active))": "second",
		"li:nth-child(2 of :not(.disabled, [data-kind=\"other\"]))": "plain",
		"li:nth-child(1 of :is(:not(.disabled), [data-kind=\"of\"]))": "first",
	} {
		got := findCSSMatch(doc.root, selector)
		if got == nil || attribute(got, "id") != want {
			t.Errorf("%s matched %v, want id=%s", selector, got, want)
		}
	}
}

func FuzzCSSNthChildOfArgumentDeterminism(f *testing.F) {
	for _, seed := range []string{
		"2n of .active",
		"odd of :is(.active, [data-kind=\"of\"])",
		"3 of :not(.disabled, .hidden)",
		"2n + 1",
		"2n of ul > li.active",
		"2n of [title=\"a,b of c\"]",
		"2n of :is(:not(.x), .y)",
		"2n of ",
		"2n of .active,",
		"2nof .active",
		"2n of [broken",
		"2n of .escaped\\,comma",
	} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, source string) {
		if len(source) > 2048 { t.Skip() }

		firstFormula, firstSelectors, firstHasOf, firstOK := splitCSSNthOfArgument(source)
		secondFormula, secondSelectors, secondHasOf, secondOK := splitCSSNthOfArgument(source)
		if firstFormula != secondFormula || firstSelectors != secondSelectors ||
			firstHasOf != secondHasOf || firstOK != secondOK {
			t.Fatalf("split is nondeterministic for %q", source)
		}

		firstNormalized, firstValid := normalizeCSSNthArgument(source)
		secondNormalized, secondValid := normalizeCSSNthArgument(source)
		if firstNormalized != secondNormalized || firstValid != secondValid {
			t.Fatalf("normalization is nondeterministic for %q", source)
		}

		selector := "li:nth-child(" + source + ")"
		firstParsed := parseSelectorList(selector)
		secondParsed := parseSelectorList(selector)
		if !reflect.DeepEqual(firstParsed, secondParsed) {
			t.Fatalf("selector parsing is nondeterministic for %q", selector)
		}
	})
}


func TestCSSNthChildOfSpecificityUsesMaximumNestedFilterBranch(t *testing.T) {
	doc, err := parseDocument(strings.NewReader("<html><head><style>"+
		".active.featured { color: red; }"+
		"li:nth-child(2 of .active, #never) { color: blue; }"+
		"</style></head><body><ul>"+
		"<li class=\"active\"></li>"+
		"<li id=\"target\" class=\"active featured\"></li>"+
		"</ul></body></html>"))
	if err != nil { t.Fatal(err) }

	style, err := doc.ComputedStyle("#target")
	if err != nil { t.Fatal(err) }
	if got, _ := style.Get("color"); got != "blue" {
		t.Fatalf("nth-child filter-list maximum specificity produced color %q, want blue", got)
	}
}

func TestCSSNthChildOfSpecificityIncludesNestedIsMaximum(t *testing.T) {
	doc, err := parseDocument(strings.NewReader("<html><head><style>"+
		".active.featured { color: red; }"+
		"li:nth-child(2 of :is(.active, #never)) { color: blue; }"+
		"</style></head><body><ul>"+
		"<li class=\"active\"></li>"+
		"<li id=\"target\" class=\"active featured\"></li>"+
		"</ul></body></html>"))
	if err != nil { t.Fatal(err) }

	style, err := doc.ComputedStyle("#target")
	if err != nil { t.Fatal(err) }
	if got, _ := style.Get("color"); got != "blue" {
		t.Fatalf("nested :is() filter specificity produced color %q, want blue", got)
	}
}


func TestCSSNthChildOfFilterCanContainNestedStructuralPseudo(t *testing.T) {
	doc, err := parseDocument(strings.NewReader("<ul>"+
		"<li id=\"one\" class=\"item\"></li>"+
		"<li id=\"two\" class=\"item\"></li>"+
		"<li id=\"three\" class=\"item\"></li>"+
		"<li id=\"four\" class=\"item\"></li>"+
		"<li id=\"five\" class=\"item\"></li>"+
		"</ul>"))
	if err != nil { t.Fatal(err) }

	for selector, want := range map[string]string{
		"li:nth-child(2 of li:nth-child(odd))": "three",
		"li:nth-child(2 of li:nth-last-child(odd))": "three",
		"li:nth-child(2 of ul > li.item:nth-child(odd))": "three",
		"li:nth-last-child(1 of li:nth-child(odd))": "five",
	} {
		got := findCSSMatch(doc.root, selector)
		if got == nil || attribute(got, "id") != want {
			t.Errorf("%s matched %v, want id=%s", selector, got, want)
		}
	}
}

func TestCSSNthChildOfFilterNestedStructuralPseudoWithNonMatchingSiblings(t *testing.T) {
	doc, err := parseDocument(strings.NewReader("<ul>"+
		"<li id=\"one\" class=\"eligible\"></li>"+
		"<li id=\"two\"></li>"+
		"<li id=\"three\" class=\"eligible\"></li>"+
		"<li id=\"four\" class=\"eligible\"></li>"+
		"<li id=\"five\"></li>"+
		"</ul>"))
	if err != nil { t.Fatal(err) }

	got := findCSSMatch(doc.root, "li:nth-child(2 of li.eligible:nth-child(odd))")
	if got == nil || attribute(got, "id") != "three" {
		t.Fatalf("nested structural filter matched %v, want id=three", got)
	}
}


func TestCSSHasSpecificityUsesMaximumRelativeSelectorBranch(t *testing.T) {
	doc, err := parseDocument(strings.NewReader("<html><head><style>"+
		"#card.featured { color: red; }"+
		".card:has(> .direct, > #never) { color: blue; }"+
		"</style></head><body>"+
		"<div id=\"card\" class=\"card featured\"><span class=\"direct\"></span></div>"+
		"</body></html>"))
	if err != nil { t.Fatal(err) }

	style, err := doc.ComputedStyle("#card")
	if err != nil { t.Fatal(err) }
	if got, _ := style.Get("color"); got != "blue" {
		t.Fatalf(":has() should use maximum relative selector-list specificity even for a non-matching branch: got %q, want blue", got)
	}
}

func TestCSSHasSpecificityIncludesNestedIsAndExcludesWhere(t *testing.T) {
	doc, err := parseDocument(strings.NewReader("<html><head><style>"+
		"#card.featured { color: red; }"+
		".card:has(> :is(.direct, #never)) { color: blue; }"+
		".card:has(> :where(#never, .direct)) { background-color: green; }"+
		"</style></head><body>"+
		"<div id=\"card\" class=\"card featured\"><span class=\"direct\"></span></div>"+
		"</body></html>"))
	if err != nil { t.Fatal(err) }

	style, err := doc.ComputedStyle("#card")
	if err != nil { t.Fatal(err) }
	if got, _ := style.Get("color"); got != "blue" {
		t.Fatalf("nested :is() maximum specificity in :has() = %q, want blue", got)
	}
	if got, _ := style.Get("background-color"); got != "green" {
		t.Fatalf("zero-specificity :where() argument should not prevent matching: got %q, want green", got)
	}
}


func TestCSSHasDescendantCombinatorBacktracksAcrossNestedCompounds(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><head><style>
		.card:has(.outer > .middle .target) { color: blue; }
		.card { color: red; }
	</style></head><body>
		<div class="card">
			<div class="outer">
				<div class="middle">
					<div class="middle"><span class="target"></span></div>
				</div>
			</div>
		</div>
	</body></html>`))
	if err != nil {
		t.Fatal(err)
	}

	style, err := doc.ComputedStyle(".card")
	if err != nil {
		t.Fatal(err)
	}
	if got, _ := style.Get("color"); got != "blue" {
		t.Fatalf(":has() should backtrack from the nearest nested .middle to the ancestor satisfying .outer > .middle: got %q, want blue", got)
	}
}

func TestCSSHasSpecificityAccumulatesAcrossRelativeSelectorCompounds(t *testing.T) {
	doc, err := parseDocument(strings.NewReader("<html><head><style>"+
		".card:has(> .wrap > .deep#deep) { color: blue; }"+
		"#card.featured.deep { color: red; }"+
		"</style></head><body>"+
		"<div id=\"card\" class=\"card featured deep\"><span class=\"wrap\"><b id=\"deep\" class=\"deep\"></b></span></div>"+
		"</body></html>"))
	if err != nil { t.Fatal(err) }

	style, err := doc.ComputedStyle("#card")
	if err != nil { t.Fatal(err) }
	if got, _ := style.Get("color"); got != "blue" {
		t.Fatalf(":has() should accumulate specificity from intermediate and trailing relative selector compounds: got %q, want blue", got)
	}
}


func TestCSSHasGeneralSiblingBacktracksAcrossRelativeCompounds(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><head><style>
		.card:has(> .outer + .middle ~ .target) { color: blue; }
		.card { color: red; }
	</style></head><body>
		<div class="card">
			<div class="outer"></div>
			<div class="middle"></div>
			<div class="middle"></div>
			<span class="target"></span>
		</div>
	</body></html>`))
	if err != nil {
		t.Fatal(err)
	}

	style, err := doc.ComputedStyle(".card")
	if err != nil {
		t.Fatal(err)
	}
	if got, _ := style.Get("color"); got != "blue" {
		t.Fatalf(":has() should backtrack past the nearest .middle and find the earlier sibling immediately following .outer: got %q, want blue", got)
	}
}


func TestCSSHasDescendantCombinatorDoesNotEscapeAnchor(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><head><style>
		.card:has(.outer .target) { color: blue; }
		.card { color: red; }
	</style></head><body>
		<div class="outer">
			<section class="card"><span class="target"></span></section>
		</div>
	</body></html>`))
	if err != nil {
		t.Fatal(err)
	}

	style, err := doc.ComputedStyle(".card")
	if err != nil {
		t.Fatal(err)
	}
	if got, _ := style.Get("color"); got != "red" {
		t.Fatalf(":has() descendant matching must not use an ancestor outside its anchor: got %q, want red", got)
	}
}


func TestCSSHasNestedFunctionalPseudoClassesInRelativeCompound(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><head><style>
		.panel { color: red; }
		.panel:has(> .item:is(.active, .featured):not(.disabled):where(.visible)) { color: blue; }
	</style></head><body>
		<section id="match" class="panel">
			<div class="item active visible"></div>
		</section>
		<section id="disabled" class="panel">
			<div class="item active visible disabled"></div>
		</section>
		<section id="hidden" class="panel">
			<div class="item featured hidden"></div>
		</section>
		<section id="nested" class="panel">
			<div class="wrapper"><div class="item active visible"></div></div>
		</section>
	</body></html>`))
	if err != nil {
		t.Fatal(err)
	}

	for _, tc := range []struct {
		id   string
		want string
	}{
		{"match", "blue"},
		{"disabled", "red"},
		{"hidden", "red"},
		{"nested", "red"},
	} {
		style, err := doc.ComputedStyle("#" + tc.id)
		if err != nil {
			t.Fatalf("ComputedStyle(#%s): %v", tc.id, err)
		}
		if got, _ := style.Get("color"); got != tc.want {
			t.Errorf("#%s color = %q, want %q", tc.id, got, tc.want)
		}
	}
}


func TestCSSHasRejectsNestedAndMalformedRelativeSelectors(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><head><style>
		.card { color: red; }
		.card:has(.valid) { color: blue; }
	</style></head><body>
		<section id="card" class="card"><span class="valid"></span><span class="inner"></span></section>
	</body></html>`))
	if err != nil {
		t.Fatal(err)
	}

	for _, selector := range []string{
		".card:has()",
		".card:has(.valid,)",
		".card:has(,.valid)",
		".card:has(.valid,,.inner)",
		".card:has(> .valid +)",
		".card:has(> .valid >> .inner)",
		".card:has(:has(.inner))",
		".card:has(:is(.valid, :has(.inner)))",
	} {
		if got := findCSSMatch(doc.root, selector); got != nil {
			t.Errorf("invalid :has() selector %q unexpectedly matched id %q", selector, attribute(got, "id"))
		}
	}
}


func TestCSSHasSearchesOnlyRelativeCandidateRegions(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body>
		<div class="outside"><span class="target" id="outside"></span></div>
		<section id="anchor" class="card"></section>
		<div class="next"><span class="target" id="next-target"></span></div>
		<div class="later"><span class="target" id="later-target"></span></div>
	</body></html>`))
	if err != nil { t.Fatal(err) }
	anchor := findCSSMatch(doc.root, "#anchor")
	if anchor == nil { t.Fatal("anchor not found") }

	for _, tc := range []struct {
		selector string
		want bool
	}{
		{"+ .next .target", true},
		{"~ .later .target", true},
		{"> .target", false},
		{".outside .target", false},
		{"+ .missing .target", false},
	} {
		selectors, ok := parseCSSRelativeSelectorList(tc.selector)
		if !ok { t.Fatalf("parse relative selector %q", tc.selector) }
		if got := matchesCSSHas(anchor, selectors); got != tc.want {
			t.Errorf("matchesCSSHas(%q) = %v, want %v", tc.selector, got, tc.want)
		}
	}
}


func TestCSSHasSelectorListSharesCandidateTraversal(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body>
		<section id="anchor" class="card">
			<div class="branch"><span class="deep"></span></div>
		</section>
		<div class="next"><span class="next-deep"></span></div>
		<div class="later"><span class="later-deep"></span></div>
	</body></html>`))
	if err != nil { t.Fatal(err) }
	anchor := findCSSMatch(doc.root, "#anchor")
	if anchor == nil { t.Fatal("anchor not found") }

	for _, tc := range []struct {
		selector string
		want bool
	}{
		{"> .missing, > .branch .deep", true},
		{"+ .missing, + .next .next-deep", true},
		{"+ .missing, ~ .later .later-deep", true},
		{"> .missing, + .missing, ~ .later .later-deep", true},
		{"> .missing, + .missing, ~ .absent", false},
	} {
		selectors, ok := parseCSSRelativeSelectorList(tc.selector)
		if !ok { t.Fatalf("parse relative selector list %q", tc.selector) }
		if got := matchesCSSHas(anchor, selectors); got != tc.want {
			t.Errorf("matchesCSSHas(%q) = %v, want %v", tc.selector, got, tc.want)
		}
	}
}



func TestCSSHasRelativeDescendantMatcherHandlesLongSelectorChains(t *testing.T) {
	const depth = 2048
	var html strings.Builder
	var selector strings.Builder
	html.WriteString(`<html><body><section id="anchor">`)
	for i := 0; i < depth; i++ {
		html.WriteString(`<div class="node">`)
		if i > 0 {
			selector.WriteByte(' ')
		}
		selector.WriteString(".node")
	}
	html.WriteString(`<span class="target"></span>`)
	selector.WriteString(" .target")
	for i := 0; i < depth; i++ {
		html.WriteString(`</div>`)
	}
	html.WriteString(`</section></body></html>`)

	doc, err := parseDocument(strings.NewReader(html.String()))
	if err != nil {
		t.Fatal(err)
	}
	selectors, ok := parseCSSRelativeSelectorList(selector.String())
	if !ok {
		t.Fatal("parse long descendant relative selector")
	}
	anchor := findCSSMatch(doc.root, "#anchor")
	if anchor == nil {
		t.Fatal("anchor not found")
	}
	if !matchesCSSHas(anchor, selectors) {
		t.Fatal(":has() failed to match a long descendant selector chain")
	}
}


func TestCSSHasRelativeDescendantMatcherRejectsInsufficientLongChains(t *testing.T) {
	const depth = 96
	var html strings.Builder
	var selector strings.Builder
	html.WriteString(`<html><body><section id="anchor">`)
	for i := 0; i < depth; i++ {
		html.WriteString(`<div class="node">`)
		if i == 0 {
			selector.WriteString(".missing")
		} else {
			selector.WriteString(" .node")
		}
	}
	html.WriteString(`<span class="node"></span>`)
	for i := 0; i < depth; i++ {
		html.WriteString(`</div>`)
	}
	html.WriteString(`</section></body></html>`)

	doc, err := parseDocument(strings.NewReader(html.String()))
	if err != nil {
		t.Fatal(err)
	}
	selectors, ok := parseCSSRelativeSelectorList(selector.String())
	if !ok {
		t.Fatal("parse long negative descendant relative selector")
	}
	anchor := findCSSMatch(doc.root, "#anchor")
	if anchor == nil {
		t.Fatal("anchor not found")
	}
	if matchesCSSHas(anchor, selectors) {
		t.Fatal(":has() unexpectedly matched a chain whose first compound is absent")
	}
}


func TestCSSHasRejectsLongMalformedRelativeSelectorChains(t *testing.T) {
	const compounds = 1024
	var validPrefix strings.Builder
	for i := 0; i < compounds; i++ {
		if i > 0 {
			validPrefix.WriteByte(' ')
		}
		validPrefix.WriteString(".node")
	}

	for _, source := range []string{
		validPrefix.String() + " >",
		validPrefix.String() + " > + .target",
	} {
		if selectors, ok := parseCSSRelativeSelectorList(source); ok {
			t.Errorf("parseCSSRelativeSelectorList accepted malformed long chain with %d compounds: %#v", compounds, selectors)
		}
	}
}

func TestCSSHasIterativeTraversalHandlesDeepElementTrees(t *testing.T) {
	anchor := &xhtml.Node{Type: xhtml.ElementNode, Data: "section"}
	current := anchor
	for i := 0; i < 12000; i++ {
		// Non-element nodes between elements must not disrupt traversal.
		current.AppendChild(&xhtml.Node{Type: xhtml.CommentNode, Data: "separator"})
		current.AppendChild(&xhtml.Node{Type: xhtml.TextNode, Data: " "})
		child := &xhtml.Node{Type: xhtml.ElementNode, Data: "div"}
		current.AppendChild(child)
		current = child
	}
	current.Attr = []xhtml.Attribute{{Key: "class", Val: "target"}}

	selectors, ok := parseCSSRelativeSelectorList(".target")
	if !ok { t.Fatal("parse relative selector") }
	if !matchesCSSHas(anchor, selectors) {
		t.Fatal(":has() failed to find a deeply nested element")
	}
}


func TestCSSHasMemoCachePromotesAfterInlineCapacity(t *testing.T) {
	var html strings.Builder
	html.WriteString(`<html><body><section class="card" id="matched">`)
	for i := 0; i < 12; i++ {
		html.WriteString(`<div class="group"></div>`)
	}
	for i := 0; i < 12; i++ {
		html.WriteString(`<div class="item"><div class="middle"><span class="target"></span></div></div>`)
	}
	html.WriteString(`</section><section class="card" id="unmatched">`)
	for i := 0; i < 12; i++ {
		html.WriteString(`<div class="item"><div class="middle"><span class="target"></span></div></div>`)
	}
	html.WriteString(`</section></body></html>`)

	doc, err := parseDocument(strings.NewReader(html.String()))
	if err != nil {
		t.Fatal(err)
	}
	selectors := parseCSSHasSelectorsForTest(t, `.card:has(> .group ~ .item .middle > .target)`)
	for _, tc := range []struct {
		id   string
		want bool
	}{
		{id: "matched", want: true},
		{id: "unmatched", want: false},
	} {
		anchor := findCSSMatch(doc.root, "#"+tc.id)
		if anchor == nil {
			t.Fatalf("anchor %q not found", tc.id)
		}
		if got := matchesCSSHas(anchor, selectors); got != tc.want {
			t.Errorf("matchesCSSHas(%q) = %v, want %v", tc.id, got, tc.want)
		}
	}
}

func TestCSSHasMemoizedBacktrackingAcrossMixedCombinators(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><head><style>
		.card:has(> .group ~ .item .middle > .target) { color: blue; }
		.card { color: red; }
	</style></head><body>
		<section class="card" id="matched">
			<div class="group"><span class="noise"></span></div>
			<div class="group"><span class="noise"></span></div>
			<div class="item"><div class="middle"><span class="target"></span></div></div>
			<div class="item"><div class="middle"><span class="target"></span></div></div>
		</section>
		<section class="card" id="unmatched">
			<div class="not-group"><span class="noise"></span></div>
			<div class="item"><div class="middle"><span class="target"></span></div></div>
		</section>
	</body></html>`))
	if err != nil { t.Fatal(err) }

	for _, tc := range []struct {
		id string
		want string
	}{
		{"matched", "blue"},
		{"unmatched", "red"},
	} {
		style, err := doc.ComputedStyle("#"+tc.id)
		if err != nil { t.Fatalf("ComputedStyle(%q): %v", tc.id, err) }
		if got, _ := style.Get("color"); got != tc.want {
			t.Errorf("#%s color = %q, want %q", tc.id, got, tc.want)
		}
	}
}


func TestCSSHasLinearCombinatorsUseDeterministicMatching(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><head><style>
		.card:has(> .outer > .middle + .target) { color: blue; }
		.card { color: red; }
	</style></head><body>
		<section class="card" id="matched">
			<div class="outer"><span class="middle"></span><span class="target"></span></div>
		</section>
		<section class="card" id="unmatched">
			<div class="outer"><span class="middle"></span><span class="gap"></span><span class="target"></span></div>
		</section>
	</body></html>`))
	if err != nil { t.Fatal(err) }

	for _, tc := range []struct {
		id string
		want string
	}{
		{"matched", "blue"},
		{"unmatched", "red"},
	} {
		style, err := doc.ComputedStyle("#"+tc.id)
		if err != nil { t.Fatalf("ComputedStyle(%q): %v", tc.id, err) }
		if got, _ := style.Get("color"); got != tc.want {
			t.Errorf("#%s color = %q, want %q", tc.id, got, tc.want)
		}
	}
}


func TestCSSHasLeadingSiblingCombinatorsStayWithinRelativeRegion(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><head><style>
		.card:has(+ .next > .target) { color: blue; }
		.card:has(+ .next .target) { border-color: blue; }
		.card:has(~ .later .target) { background-color: green; }
		.card { color: red; background-color: red; border-color: red; }
	</style></head><body>
		<section class="card" id="adjacent">
			<span class="target"></span>
		</section>
		<div class="next"><span class="target"></span></div>
		<section class="card" id="general">
			<span class="target"></span>
		</section>
		<div class="gap"></div>
		<div class="later"><span class="target"></span></div>
		<section class="card" id="negative">
			<span class="target"></span>
		</section>
		<div class="gap"></div>
		<div class="not-later"><span class="target"></span></div>
	</body></html>`))
	if err != nil { t.Fatal(err) }

	for _, tc := range []struct {
		selector string
		property string
		want string
	}{
		{"#adjacent", "color", "blue"},
		{"#general", "background-color", "green"},
		{"#negative", "background-color", "red"},
		{"#negative", "border-color", "red"},
	} {
		style, err := doc.ComputedStyle(tc.selector)
		if err != nil { t.Fatalf("ComputedStyle(%q): %v", tc.selector, err) }
		if got, _ := style.Get(tc.property); got != tc.want {
			t.Errorf("%s %s = %q, want %q", tc.selector, tc.property, got, tc.want)
		}
	}
}

func parseCSSHasSelectorsForTest(t *testing.T, selector string) []cssSelector {
	t.Helper()
	start := strings.Index(selector, ":has(")
	if start < 0 { t.Fatalf("selector %q has no :has()", selector) }
	end := findCSSFunctionEnd(selector, start+4)
	if end < 0 { t.Fatalf("selector %q has unterminated :has()", selector) }
	selectors, ok := parseCSSRelativeSelectorList(selector[start+5:end])
	if !ok { t.Fatalf("could not parse :has() argument in %q", selector) }
	return selectors
}


func TestCSSHasMixedAdjacentAndGeneralSiblingBranches(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<!doctype html><html><body>
		<section class="card" id="adjacent"></section>
		<div class="next"><span class="target"></span></div>
		<section class="card" id="general"></section>
		<div class="gap"></div>
		<div class="later"><span class="target"></span></div>
		<section class="card" id="negative"></section>
		<div class="gap"></div>
		<div class="unrelated"><span class="other"></span></div>
	</body></html>`))
	if err != nil { t.Fatal(err) }

	selector := `.card:has(+ .next > .target, ~ .later > .target)`
	for _, tc := range []struct {
		id string
		want bool
	}{
		{id: "adjacent", want: true},
		{id: "general", want: true},
		{id: "negative", want: false},
	} {
		node := findCSSMatch(doc.root, "#"+tc.id)
		if node == nil { t.Fatalf("fixture node %q not found", tc.id) }
		got := matchesCSSHas(node, parseCSSHasSelectorsForTest(t, selector))
		if got != tc.want {
			t.Errorf(":has() for %q = %v, want %v", tc.id, got, tc.want)
		}
	}
}


func TestCSSHasPreclassifiedDescendantAndSiblingRegions(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<!doctype html><html><body>
		<section class="card" id="descendant"><div class="inside"><span class="target"></span></div></section>
		<section class="card" id="adjacent"></section>
		<div class="next"><span class="target"></span></div>
		<section class="card" id="general"></section>
		<div class="gap"></div>
		<div class="later"><span class="target"></span></div>
		<section class="card" id="negative"></section>
		<div class="gap"></div>
		<div class="unrelated"><span class="other"></span></div>
	</body></html>`))
	if err != nil {
		t.Fatal(err)
	}

	selectors := parseCSSHasSelectorsForTest(t, `.card:has(> .inside .target, + .next > .target, ~ .later > .target)`)
	for _, tc := range []struct {
		id   string
		want bool
	}{
		{id: "descendant", want: true},
		{id: "adjacent", want: true},
		{id: "general", want: true},
		{id: "negative", want: false},
	} {
		anchor := findCSSMatch(doc.root, "#"+tc.id)
		if anchor == nil {
			t.Fatalf("anchor %q not found", tc.id)
		}
		if got := matchesCSSHas(anchor, selectors); got != tc.want {
			t.Errorf("matchesCSSHas for %q = %v, want %v", tc.id, got, tc.want)
		}
	}
}


func TestCSSHasSkipsIrrelevantCandidateRegions(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<!doctype html><html><body>
		<section class="card" id="descendant"><div class="inside"><span class="target"></span></div></section>
		<section class="card" id="sibling"></section>
		<div class="next"><span class="target"></span></div>
	</body></html>`))
	if err != nil {
		t.Fatal(err)
	}

	cases := []struct {
		id       string
		selector string
		want     bool
	}{
		{id: "descendant", selector: `.card:has(> .inside .target)`, want: true},
		{id: "descendant", selector: `.card:has(+ .next .target)`, want: false},
		{id: "sibling", selector: `.card:has(+ .next .target)`, want: true},
		{id: "sibling", selector: `.card:has(> .inside .target)`, want: false},
	}

	for _, tc := range cases {
		t.Run(tc.id+"/"+tc.selector, func(t *testing.T) {
			anchor := findCSSMatch(doc.root, "#"+tc.id)
			if anchor == nil {
				t.Fatalf("anchor %q not found", tc.id)
			}
			selectors := parseCSSHasSelectorsForTest(t, tc.selector)
			if got := matchesCSSHas(anchor, selectors); got != tc.want {
				t.Errorf("matchesCSSHas(%q) = %v, want %v", tc.selector, got, tc.want)
			}
		})
	}
}


func BenchmarkCSSHasCandidateTraversalAllocations(b *testing.B) {
	var html strings.Builder
	html.WriteString("<html><body><section class=\"card\" id=\"anchor\">")
	for i := 0; i < 32; i++ {
		html.WriteString("<div><span class=\"other\"></span></div>")
	}
	html.WriteString("</section></body></html>")

	doc, err := parseDocument(strings.NewReader(html.String()))
	if err != nil {
		b.Fatal(err)
	}
	anchor := findCSSMatch(doc.root, "#anchor")
	if anchor == nil {
		b.Fatal("benchmark anchor was not found")
	}

	for _, tc := range []struct {
		name     string
		selector string
	}{
		{name: "one-branch", selector: ".card:has(.missing)"},
		{name: "eight-branches", selector: ".card:has(.missing-a, .missing-b, .missing-c, .missing-d, .missing-e, .missing-f, .missing-g, .missing-h)"},
	} {
		b.Run(tc.name, func(b *testing.B) {
			start := strings.Index(tc.selector, ":has(")
			end := findCSSFunctionEnd(tc.selector, start+4)
			selectors, ok := parseCSSRelativeSelectorList(tc.selector[start+5 : end])
			if !ok {
				b.Fatalf("could not parse benchmark selector %q", tc.selector)
			}
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				if matchesCSSHas(anchor, selectors) {
					b.Fatal("unexpected :has() match")
				}
			}
		})
	}
}


func BenchmarkCSSHasRelativeMemoCacheAllocations(b *testing.B) {
	for _, groupPresent := range []bool{true, false} {
		outcome := "negative"
		if groupPresent {
			outcome = "positive"
		}
		for _, fillerCount := range []int{4, 6, 7, 8, 9, 16, 32, 64} {
			b.Run(fmt.Sprintf("%s/preceding-siblings-%02d", outcome, fillerCount), func(b *testing.B) {
				var html strings.Builder
				html.WriteString(`<html><body><section class="card">`)
				if groupPresent {
					html.WriteString(`<div class="group"></div>`)
				}
				for i := 0; i < fillerCount; i++ {
					html.WriteString(`<div class="item"></div>`)
				}
				html.WriteString(`<div class="item"><div class="middle"><span class="target"></span></div></div>`)
				html.WriteString(`</section></body></html>`)

				doc, err := parseDocument(strings.NewReader(html.String()))
				if err != nil {
					b.Fatal(err)
				}
				anchor := findCSSMatch(doc.root, ".card")
				if anchor == nil {
					b.Fatal("benchmark anchor was not found")
				}
				selectors, ok := parseCSSRelativeSelectorList(`> .group ~ .item .middle > .target`)
				if !ok {
					b.Fatal("could not parse benchmark relative selector")
				}
				if got := matchesCSSHas(anchor, selectors); got != groupPresent {
					b.Fatalf("benchmark selector match = %v, want %v", got, groupPresent)
				}
				b.ReportAllocs()
				b.ResetTimer()
				for i := 0; i < b.N; i++ {
					if got := matchesCSSHas(anchor, selectors); got != groupPresent {
						b.Fatalf("expected match result %v, got %v", groupPresent, got)
					}
				}
			})
		}
	}
}

func BenchmarkCSSHasRelativeMemoCacheOnly(b *testing.B) {
	for _, groupPresent := range []bool{true, false} {
		outcome := "negative"
		if groupPresent {
			outcome = "positive"
		}
		for _, fillerCount := range []int{4, 6, 7, 8, 9, 16, 32, 64} {
			b.Run(fmt.Sprintf("%s/preceding-siblings-%02d", outcome, fillerCount), func(b *testing.B) {
				var html strings.Builder
				html.WriteString(`<html><body><section class="card">`)
				if groupPresent {
					html.WriteString(`<div class="group"></div>`)
				}
				for i := 0; i < fillerCount; i++ {
					html.WriteString(`<div class="item"></div>`)
				}
				html.WriteString(`<div class="item"><div class="middle"><span class="target"></span></div></div>`)
				html.WriteString(`</section></body></html>`)

				doc, err := parseDocument(strings.NewReader(html.String()))
				if err != nil {
					b.Fatal(err)
				}
				anchor := findCSSMatch(doc.root, ".card")
				candidate := findCSSMatch(doc.root, ".target")
				if anchor == nil || candidate == nil {
					b.Fatal("benchmark anchor or candidate was not found")
				}
				selectors, ok := parseCSSRelativeSelectorList(`> .group ~ .item .middle > .target`)
				if !ok || len(selectors) != 1 {
					b.Fatal("could not parse exactly one benchmark relative selector")
				}
				if got := matchesCSSRelativeSelector(anchor, candidate, selectors[0]); got != groupPresent {
					b.Fatalf("relative selector match = %v, want %v", got, groupPresent)
				}
				b.ReportAllocs()
				b.ResetTimer()
				for i := 0; i < b.N; i++ {
					if got := matchesCSSRelativeSelector(anchor, candidate, selectors[0]); got != groupPresent {
						b.Fatalf("expected relative selector result %v, got %v", groupPresent, got)
					}
				}
			})
		}
	}
}

func TestCSSHasMemoCacheInlineCapacityBoundaries(t *testing.T) {
	for _, fillerCount := range []int{0, 4, 6, 7, 8, 9, 16} {
		t.Run(fmt.Sprintf("preceding-siblings-%d", fillerCount), func(t *testing.T) {
			var html strings.Builder
			html.WriteString(`<html><body><section class="card" id="matched">`)
			html.WriteString(`<div class="group"></div>`)
			for i := 0; i < fillerCount; i++ {
				html.WriteString(`<div class="item"></div>`)
			}
			html.WriteString(`<div class="item"><div class="middle"><span class="target"></span></div></div>`)
			html.WriteString(`</section><section class="card" id="unmatched">`)
			for i := 0; i < fillerCount+1; i++ {
				html.WriteString(`<div class="item"></div>`)
			}
			html.WriteString(`<div class="item"><div class="middle"><span class="target"></span></div></div>`)
			html.WriteString(`</section></body></html>`)

			doc, err := parseDocument(strings.NewReader(html.String()))
			if err != nil {
				t.Fatal(err)
			}
			selectors := parseCSSHasSelectorsForTest(t, `.card:has(> .group ~ .item .middle > .target)`)
			for _, tc := range []struct {
				id   string
				want bool
			}{
				{id: "matched", want: true},
				{id: "unmatched", want: false},
			} {
				anchor := findCSSMatch(doc.root, "#"+tc.id)
				if anchor == nil {
					t.Fatalf("anchor %q not found", tc.id)
				}
				if got := matchesCSSHas(anchor, selectors); got != tc.want {
					t.Errorf("matchesCSSHas(%q) = %v, want %v", tc.id, got, tc.want)
				}
			}
		})
	}
}

func TestCSSHasReusesTraversalStackAcrossGeneralSiblingRegions(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<!doctype html><html><body>
		<section class="card" id="match"></section>
		<div class="first"><div class="nested"><span class="other"></span></div></div>
		<div class="second"><div class="nested"><span class="target"></span></div></div>
		<section class="card" id="miss"></section>
		<div class="first"><div class="nested"><span class="other"></span></div></div>
		<div class="second"><div class="nested"><span class="other"></span></div></div>
	</body></html>`))
	if err != nil {
		t.Fatal(err)
	}

	selectors := parseCSSHasSelectorsForTest(t, `.card:has(~ .second .target)`)
	for _, tc := range []struct {
		id   string
		want bool
	}{
		{id: "match", want: true},
		{id: "miss", want: false},
	} {
		anchor := findCSSMatch(doc.root, "#"+tc.id)
		if anchor == nil {
			t.Fatalf("anchor %q not found", tc.id)
		}
		if got := matchesCSSHas(anchor, selectors); got != tc.want {
			t.Errorf("matchesCSSHas(%q) = %v, want %v", tc.id, got, tc.want)
		}
	}
}



func TestCSSHasRelativeNestedIsFunctionalSelector(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body>
		<section id="anchor"><span class="target"></span></section>
		<section id="other"><span class="miss"></span></section>
	</body></html>`))
	if err != nil {
		t.Fatal(err)
	}

	selectors, ok := parseCSSRelativeSelectorList(":is(:is(.target))")
	if !ok {
		t.Fatal("nested :is() relative selector should be accepted")
	}
	for _, tc := range []struct {
		id   string
		want bool
	}{
		{id: "anchor", want: true},
		{id: "other", want: false},
	} {
		anchor := findCSSMatch(doc.root, "#"+tc.id)
		if anchor == nil {
			t.Fatalf("anchor %q not found", tc.id)
		}
		if got := matchesCSSHas(anchor, selectors); got != tc.want {
			t.Errorf("matchesCSSHas(%q) = %v, want %v", tc.id, got, tc.want)
		}
	}
}

func FuzzCSSHasRelativeSelectorNoPanic(f *testing.F) {
	for _, seed := range []string{
			"> .child",
			".descendant .target",
			"+ .next > .target",
			"~ .later .target",
			"> .group ~ .item .middle > .target",
			"> .group, + .next, ~ .later",
			"",
			",",
			">",
			"~ > .broken",
			":has(.nested)",
			":is(:is(.target))",
			":is(:where(.a, .b), :not(.c, .d))",
			":not()",
			":not(.valid,)",
			":is(:not(.a, .b), :where(.c, .d))",
			"[data-label=\"a,b\"] :is(.escaped\\,name, [data-value='x,y'])",
			`:is(.escaped\\29 name, [data-value="a)b"]), :where(.escaped\\28 name, [data-value="c(d"])`,
			`:is([data-label="a\\\"b,]"], [data-value='x\\'y,(z)']), :where([data-note="m\\29 n"])`,
			`:is([data\5d name="x,y"], [data\5b name='a]b']), :where([data-hex="\000029,\000028"])`,
			`:is([data-note="/*,]*/"], [data-value='//,(x)']), :where([data-text="a/*b*/c"])`,
			`:is([data-label="alpha\
beta,]"]), :where([data-note='left\
right,(x)'])`,
			":is(.valid,)",
			":is(.valid, :where([data-x=\"unterminated]), .fallback)",
			":where(, .valid)",
			":not(.valid,)",
			":is([data-x=value i trailing], .valid)",
			":where(:is([data-x=value]], .valid))",

			"> .a > .b > .c > .d",
		} {
		f.Add(seed)
	}

	doc, err := parseDocument(strings.NewReader(`<html><body>
		<section class="anchor" id="anchor">
			<div class="group"></div>
			<div class="item"><div class="middle"><span class="target"></span></div></div>
			<div class="child"><span class="target"></span></div>
		</section>
		<div class="next"><span class="target"></span></div>
		<div class="later"><div><span class="target"></span></div></div>
	</body></html>`))
	if err != nil {
		f.Fatal(err)
	}
	anchor := findCSSMatch(doc.root, "#anchor")
	if anchor == nil {
		f.Fatal("fuzz anchor was not found")
	}

	f.Fuzz(func(t *testing.T, source string) {
		if len(source) > 1<<16 {
			t.Skip()
		}
		selectors, ok := parseCSSRelativeSelectorList(source)
		if !ok {
			return
		}
		first := matchesCSSHas(anchor, selectors)
		second := matchesCSSHas(anchor, selectors)
		if first != second {
			t.Fatalf("matchesCSSHas is nondeterministic for %q: first=%v second=%v", source, first, second)
		}
	})
}


// TestCSSHasAcceptsLongValidRelativeSelectorChains guards the parser's
// successful path at the same scale as the malformed-chain regression.
func TestCSSHasAcceptsLongValidRelativeSelectorChains(t *testing.T) {
	const compounds = 1024
	var source strings.Builder
	for i := 0; i < compounds; i++ {
		if i > 0 {
			source.WriteByte(' ')
		}
		source.WriteString(".node")
	}

	selectors, ok := parseCSSRelativeSelectorList(source.String())
	if !ok {
		t.Fatalf("parseCSSRelativeSelectorList rejected a valid %d-compound descendant chain", compounds)
	}
	if len(selectors) != 1 {
		t.Fatalf("parsed %d relative selectors, want 1", len(selectors))
	}
}


// TestCSSHasLongRelativeSelectorWithNestedFunctionalSelector checks that
// nested functional-selector commas remain scoped while a long chain is split.
func TestCSSHasLongRelativeSelectorWithNestedFunctionalSelector(t *testing.T) {
	const compounds = 1024
	var source strings.Builder
	for i := 0; i < compounds-1; i++ {
		if i > 0 {
			source.WriteByte(' ')
		}
		source.WriteString(".node")
	}
	source.WriteString(" :is(:is(.target, .alternate), .fallback)")

	selectors, ok := parseCSSRelativeSelectorList(source.String())
	if !ok {
		t.Fatalf("parseCSSRelativeSelectorList rejected a %d-compound chain with nested :is()", compounds)
	}
	if len(selectors) != 1 {
		t.Fatalf("parsed %d relative selectors, want 1", len(selectors))
	}
	selector := selectors[0]
	if got, want := len(selector.parts), compounds+1; got != want {
		t.Fatalf("parsed %d selector parts, want %d including the implicit anchor", got, want)
	}
	last := selector.parts[len(selector.parts)-1]
	if !strings.Contains(last, ":is(:is(") || !strings.Contains(last, ".alternate") || !strings.Contains(last, ".fallback") {
		t.Fatalf("nested functional selector was not preserved in final compound: %q", last)
	}

	serialized := serializeCSSRelativeSelectorList(selectors)
	roundTrip, ok := parseCSSRelativeSelectorList(serialized)
	if !ok || len(roundTrip) != 1 {
		t.Fatalf("round-trip parse failed for serialized long selector: ok=%v selectors=%d", ok, len(roundTrip))
	}
	if got := roundTrip[0].parts[len(roundTrip[0].parts)-1]; got != last {
		t.Fatalf("round-trip final compound = %q, want %q", got, last)
	}
}


// TestCSSHasDeeplyNestedFunctionalSelectorBoundaries checks balanced and
// truncated nested functional selectors inside a relative-selector compound.
func TestCSSHasDeeplyNestedFunctionalSelectorBoundaries(t *testing.T) {
	const depth = 64
	var source strings.Builder
	for i := 0; i < depth; i++ {
		if i%2 == 0 {
			source.WriteString(":is(")
		} else {
			source.WriteString(":where(")
		}
	}
	source.WriteString(".target")
	for i := 0; i < depth; i++ {
		source.WriteByte(')')
	}

	selectors, ok := parseCSSRelativeSelectorList(source.String())
	if !ok {
		t.Fatalf("parseCSSRelativeSelectorList rejected balanced %d-level functional selector nesting", depth)
	}
	if len(selectors) != 1 || len(selectors[0].parts) != 2 {
		t.Fatalf("parsed selector shape = (%d selectors, %d parts), want (1, 2)",
			len(selectors), func() int {
				if len(selectors) == 0 { return 0 }
				return len(selectors[0].parts)
			}())
	}

	serialized := serializeCSSRelativeSelectorList(selectors)
	roundTrip, ok := parseCSSRelativeSelectorList(serialized)
	if !ok || len(roundTrip) != 1 {
		t.Fatalf("balanced nested selector round-trip failed: ok=%v selectors=%d", ok, len(roundTrip))
	}

	if _, ok := parseCSSRelativeSelectorList(source.String()[:source.Len()-1]); ok {
		t.Fatal("parseCSSRelativeSelectorList accepted a functional selector with a missing closing parenthesis")
	}
}


// TestCSSHasMixedFunctionalSelectorNestingAndNotBoundaries verifies that
// nested :is(), :where(), and :not() lists retain their own comma scopes.
func TestCSSHasMixedFunctionalSelectorNestingAndNotBoundaries(t *testing.T) {
	const valid = ":is(:where(.a, .b), :not(.c, .d))"
	selectors, ok := parseCSSRelativeSelectorList(valid)
	if !ok {
		t.Fatalf("parseCSSRelativeSelectorList rejected mixed functional selector nesting %q", valid)
	}
	if len(selectors) != 1 || len(selectors[0].parts) != 2 {
		t.Fatalf("parsed mixed selector shape = (%d selectors, %d parts), want (1, 2)",
			len(selectors), func() int {
				if len(selectors) == 0 { return 0 }
				return len(selectors[0].parts)
			}())
	}

	serialized := serializeCSSRelativeSelectorList(selectors)
	roundTrip, ok := parseCSSRelativeSelectorList(serialized)
	if !ok || len(roundTrip) != 1 {
		t.Fatalf("mixed functional selector round-trip failed: ok=%v selectors=%d", ok, len(roundTrip))
	}

	// :is() uses a forgiving selector list, so an invalid nested :not()
	// alternative is discarded when another valid alternative remains.
	if _, ok := parseCSSRelativeSelectorList(":is(:where(.valid), :not(.other,))"); !ok {
		t.Fatal("parseCSSRelativeSelectorList rejected :is() with one valid alternative and one invalid alternative")
	}

	// Commas inside functional selectors must not consume top-level branches.
	multi := ":is(:where(.a, .b), :not(.c, .d)), > :not(.e, .f)"
	multiSelectors, ok := parseCSSRelativeSelectorList(multi)
	if !ok || len(multiSelectors) != 2 {
		t.Fatalf("parseCSSRelativeSelectorList(%q) returned (%d selectors, %v), want (2, true)", multi, len(multiSelectors), ok)
	}

	for _, malformed := range []string{
		":not()",
		":not(.valid,)",
		":not(, .valid)",
		":not(.valid",
		":is(:not(.other,))",
	} {
		if _, ok := parseCSSRelativeSelectorList(malformed); ok {
			t.Errorf("parseCSSRelativeSelectorList accepted malformed functional selector %q", malformed)
		}
	}
}


// TestCSSHasEscapedIdentifiersAndAttributeCommas verifies that escaped
// identifier delimiters and commas inside attribute values do not alter
// functional-selector or top-level relative-selector boundaries.
func TestCSSHasEscapedIdentifiersAndAttributeCommas(t *testing.T) {
	const source = "[data-label=\"a,b\"] :is(.escaped\\,name, [data-value='x,y'])"
	selectors, ok := parseCSSRelativeSelectorList(source)
	if !ok {
		t.Fatalf("parseCSSRelativeSelectorList rejected escaped/attribute selector %q", source)
	}
	if len(selectors) != 1 {
		t.Fatalf("parsed %d relative selectors, want 1", len(selectors))
	}

	serialized := serializeCSSRelativeSelectorList(selectors)
	roundTrip, ok := parseCSSRelativeSelectorList(serialized)
	if !ok || len(roundTrip) != 1 {
		t.Fatalf("escaped/attribute selector round-trip failed: ok=%v selectors=%d", ok, len(roundTrip))
	}

	for _, malformed := range []string{
		"[data-label=\"a,b\" :is(.target, .fallback)",
		":is([data-value='x,y'], .fallback",
	} {
		if _, ok := parseCSSRelativeSelectorList(malformed); ok {
			t.Errorf("parseCSSRelativeSelectorList accepted malformed bracket/function boundary %q", malformed)
		}
	}
}

// TestCSSHasEscapedParenthesesAndQuotedDelimiters verifies that escaped
// parentheses in identifiers and literal parentheses in attribute strings
// do not terminate surrounding functional selectors.
func TestCSSHasEscapedParenthesesAndQuotedDelimiters(t *testing.T) {
	const source = `:is(.escaped\29 name, [data-value="a)b"]), :where(.escaped\28 name, [data-value="c(d"])`
	selectors, ok := parseCSSRelativeSelectorList(source)
	if !ok {
		t.Fatalf("parseCSSRelativeSelectorList rejected escaped-parenthesis selector %q", source)
	}
	if len(selectors) != 2 {
		t.Fatalf("parsed %d relative selectors, want 2", len(selectors))
	}

	for i, want := range []string{`escaped\)name`, `escaped\(name`} {
		part := selectors[i].parts[len(selectors[i].parts)-1]
		if !strings.Contains(serializeCSSSelectorPart(part), want) {
			t.Errorf("selector branch %d did not retain re-parseable escaped identifier %q: %q", i, want, part)
		}
	}
	serialized := serializeCSSRelativeSelectorList(selectors)
	roundTrip, ok := parseCSSRelativeSelectorList(serialized)
	if !ok || len(roundTrip) != len(selectors) {
		t.Fatalf("escaped-parenthesis relative selector round-trip failed: ok=%v selectors=%d serialized=%q", ok, len(roundTrip), serialized)
	}

	for _, malformed := range []string{
		`:is(.escaped\29 name, [data-value="a)b"]`,
		`:where(.escaped\28 name, [data-value="c(d"]`,
	} {
		if _, ok := parseCSSRelativeSelectorList(malformed); ok {
			t.Errorf("parseCSSRelativeSelectorList accepted malformed functional selector %q", malformed)
		}
	}
}

// TestCSSHasEscapedQuotesAndAttributeDelimiterContents verifies escaped
// quote characters and structural-looking bytes inside quoted attribute
// values remain scoped to their strings across nested functional selectors.
func TestCSSHasEscapedQuotesAndAttributeDelimiterContents(t *testing.T) {
	const source = `:is([data-label="a\"b,]"], [data-value='x\'y,(z)']), :where([data-note="m\29 n"])`
	selectors, ok := parseCSSRelativeSelectorList(source)
	if !ok {
		t.Fatalf("parseCSSRelativeSelectorList rejected escaped quoted attributes %q", source)
	}
	if len(selectors) != 2 {
		t.Fatalf("parsed %d relative selectors, want 2", len(selectors))
	}

	serialized := serializeCSSRelativeSelectorList(selectors)
	roundTrip, ok := parseCSSRelativeSelectorList(serialized)
	if !ok || len(roundTrip) != 2 {
		t.Fatalf("escaped quoted attribute round-trip failed: ok=%v selectors=%d serialized=%q", ok, len(roundTrip), serialized)
	}

	for _, malformed := range []string{
		`:is([data-label="a\"b,]", .fallback)`,
		`:where([data-note="unterminated])`,
	} {
		if _, ok := parseCSSRelativeSelectorList(malformed); ok {
			t.Errorf("parseCSSRelativeSelectorList accepted malformed quoted attribute %q", malformed)
		}
	}
}

// TestCSSHasHexEscapesInAttributeNamesAndValues verifies hexadecimal
// escapes that represent structural delimiters remain part of attribute
// names and values, including optional escape terminator whitespace.
func TestCSSHasHexEscapesInAttributeNamesAndValues(t *testing.T) {
	const source = `:is([data\5d name="x,y"], [data\5b name='a]b']), :where([data-hex="\000029,\000028"])`
	selectors, ok := parseCSSRelativeSelectorList(source)
	if !ok {
		t.Fatalf("parseCSSRelativeSelectorList rejected hexadecimal attribute escapes %q", source)
	}
	if len(selectors) != 2 {
		t.Fatalf("parsed %d relative selectors, want 2", len(selectors))
	}

	for _, malformed := range []string{
		`:is([data\5d name="unterminated], .fallback)`,
		`:where([data-hex="trailing\])`,
	} {
		if _, ok := parseCSSRelativeSelectorList(malformed); ok {
			t.Errorf("parseCSSRelativeSelectorList accepted malformed hexadecimal attribute escape %q", malformed)
		}
	}
}

// TestCSSHasEscapedStringLineContinuations verifies escaped LF and CRLF
// continuations inside quoted attribute values do not terminate strings or
// expose delimiters to the surrounding functional-selector parser.
func TestCSSHasEscapedStringLineContinuations(t *testing.T) {
	source := `:is([data-label="alpha\` + "\n" + `beta,]"]), :where([data-note='left\` + "\r\n" + `right,(x)'])`
	selectors, ok := parseCSSRelativeSelectorList(source)
	if !ok {
		t.Fatalf("parseCSSRelativeSelectorList rejected escaped string line continuations %q", source)
	}
	if len(selectors) != 2 {
		t.Fatalf("parsed %d relative selectors, want 2", len(selectors))
	}

	for _, malformed := range []string{
		"[data-label=\"alpha\nbeta\"]",
		"[data-note='left\r\nright']",
	} {
		if _, ok := parseCSSRelativeSelectorList(malformed); ok {
			t.Errorf("parseCSSRelativeSelectorList accepted unescaped newline in quoted attribute %q", malformed)
		}
	}
}

// TestCSSHasCommentDelimitersInsideAttributeStrings verifies comment-like
// text remains ordinary quoted attribute content during selector splitting.
func TestCSSHasCommentDelimitersInsideAttributeStrings(t *testing.T) {
	source := `:is([data-note="/*,]*/"], [data-value='//,(x)']), :where([data-text="a/*b*/c"])`
	selectors, ok := parseCSSRelativeSelectorList(source)
	if !ok {
		t.Fatalf("parseCSSRelativeSelectorList rejected comment-like attribute contents %q", source)
	}
	if len(selectors) != 2 {
		t.Fatalf("parsed %d relative selectors, want 2", len(selectors))
	}
}


// TestCSSAttributeSelectorOperatorsAndEmptyValues covers the supported
// attribute operators, including the deliberately non-matching empty-value
// cases for substring operators.
func TestCSSAttributeSelectorOperatorsAndEmptyValues(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body>
		<div id="target" data-word="alpha beta" data-lang="en-US" data-prefix="alphabet"
			data-suffix="betalpha" data-substring="xalphay" data-empty="" data-case="MiXeD"></div>
		<div id="missing"></div>
	</body></html>`))
	if err != nil {
		t.Fatal(err)
	}
	target := findCSSMatch(doc.root, "#target")
	missing := findCSSMatch(doc.root, "#missing")
	if target == nil || missing == nil {
		t.Fatal("attribute-selector fixtures were not found")
	}

	tests := []struct {
		selector string
		node     *xhtml.Node
		want     bool
	}{
		{"[data-word]", target, true},
		{"[data-absent]", target, false},
		{"[data-empty='']", target, true},
		{"[data-word~=beta]", target, true},
		{"[data-word~=alphabet]", target, false},
		{"[data-lang|=en]", target, true},
		{"[data-lang|=en-US]", target, true},
		{"[data-lang|=e]", target, false},
		{"[data-prefix^=alpha]", target, true},
		{"[data-prefix^='']", target, false},
		{"[data-suffix$=alpha]", target, true},
		{"[data-suffix$='']", target, false},
		{"[data-substring*=pha]", target, true},
		{"[data-substring*='']", target, false},
		{"[data-word=alpha]", missing, false},
	}
	for _, tc := range tests {
		t.Run(tc.selector, func(t *testing.T) {
			selectors := parseCSSAttributeSelectorsForTest(t, tc.selector)
			if got := selectors[0].matches(tc.node); got != tc.want {
				t.Errorf("selector match = %v, want %v", got, tc.want)
			}
		})
	}
}

// TestCSSAttributeSelectorCaseFlagsAndMalformedInputs documents supported
// ASCII-insensitive and explicit-sensitive flags, and rejects malformed
// suffixes without panicking.
func TestCSSAttributeSelectorCaseFlagsAndMalformedInputs(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body><div id="target" data-case="MiXeD"></div></body></html>`))
	if err != nil {
		t.Fatal(err)
	}
	target := findCSSMatch(doc.root, "#target")
	if target == nil {
		t.Fatal("attribute-selector fixture was not found")
	}

	for _, tc := range []struct {
		selector string
		want     bool
	}{
		{"[data-case=mixed]", false},
		{"[data-case=mixed i]", true},
		{"[data-case=MiXeD s]", true},
		{"[data-case=mixed s]", false},
		{"[DATA-CASE=MiXeD]", true},
	} {
		t.Run(tc.selector, func(t *testing.T) {
			selectors := parseCSSAttributeSelectorsForTest(t, tc.selector)
			if got := selectors[0].matches(target); got != tc.want {
				t.Errorf("selector match = %v, want %v", got, tc.want)
			}
		})
	}

	for _, malformed := range []string{
		"[data-case=]",
		"[data-empty=]",
		"[data-word=alpha beta]",
		"[data-case=value i s]",
		"[data-case=value x]",
		"[data-case=value i trailing]",
		"[data-case=value",
		"[data-case value]",
		"[data-case!=value]",
		"[data-case~value]",
		"[data-case==value]",
		"[data-case='unterminated]",
		"[data-case=value]]",
	} {
		t.Run("invalid_"+malformed, func(t *testing.T) {
			if selectors := parseSelectorList(malformed); len(selectors) != 0 {
				t.Errorf("parseSelectorList accepted malformed attribute selector %q", malformed)
			}
			if matchesCSSCompound(target, malformed) {
				t.Errorf("matchesCSSCompound matched malformed attribute selector %q", malformed)
			}
		})
	}
}

// TestCSSAttributeSelectorEscapedBoundaries checks escaped closing brackets,
// escaped quotes, and delimiter-looking content inside quoted values.
func TestCSSAttributeSelectorEscapedNamesPreserveParserDelimiters(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body><div id="target"></div></body></html>`))
	if err != nil {
		t.Fatal(err)
	}
	target := findCSSMatch(doc.root, "#target")
	if target == nil {
		t.Fatal("attribute-name fixture was not found")
	}
	for _, name := range []string{"data=key", "data~", "data|", "data^", "data$", "data*", "data name", "data\"key", "data'key", "data]key"} {
		target.Attr = append(target.Attr, xhtml.Attribute{Key: name, Val: "present"})
		// Escape punctuation that has meaning to the attribute-selector scanner.
		selector := "[" + strings.NewReplacer("=", "\\=", "~", "\\~", "|", "\\|", "^", "\\^", "$", "\\$", "*", "\\*", " ", "\\ ", "\"", "\\\"", "'", "\\'", "]", "\\]").Replace(name) + "]"
		got := findCSSMatch(doc.root, selector)
		if got == nil || got != target {
			t.Errorf("selector %q did not match attribute name %q", selector, name)
		}
	}
}

func TestCSSAttributeSelectorEscapedBoundaries(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body>
		<div id="target" data]name="bracket" data-label="a&quot;b,]" data-note="left/*x*/right"></div>
	</body></html>`))
	if err != nil {
		t.Fatal(err)
	}
	target := findCSSMatch(doc.root, "#target")
	if target == nil {
		t.Fatal("attribute-selector fixture was not found")
	}

	for _, selector := range []string{
		`[data\5d name=bracket]`,
		`[data-label="a\"b,]"]`,
		`[data-note="left/*x*/right"]`,
	} {
		selectors := parseCSSAttributeSelectorsForTest(t, selector)
		if !selectors[0].matches(target) {
			t.Errorf("selector %q did not match its fixture", selector)
		}
	}
}


func parseCSSAttributeSelectorsForTest(t *testing.T, source string) []cssSelector {
	t.Helper()
	selectors := parseSelectorList(source)
	if len(selectors) != 1 {
		t.Fatalf("parseSelectorList(%q) returned %d selectors, want 1", source, len(selectors))
	}
	return selectors
}


// TestCSSSelectorConsistencyAcrossOrdinaryAndRelativeLists checks that the
// ordinary and :has() relative-selector entry points agree on compound
// validity while retaining the supported forgiving-list semantics.
func TestCSSSelectorConsistencyAcrossOrdinaryAndRelativeLists(t *testing.T) {
	for _, tc := range []struct { name, selector string; valid bool }{
		{"plain-attribute", "[data-label=\"a,b\"]", true},
		{"escaped-attribute-name", "[data\\5d name=\"x,y\"]", true},
		{"forgiving-is-trailing-invalid-branch", ":is(.valid,)", true},
		{"forgiving-where-leading-invalid-branch", ":where(, .valid)", true},
		{"strict-not-trailing-invalid-branch", ":not(.valid,)", false},
		{"strict-not-empty", ":not()", false},
		{"malformed-attribute-in-is", ":is([data-label=\"unterminated], .valid)", false},
		{"forgiving-where-invalid-branch", ":where([data-label=value i trailing], .valid)", true},
		{"malformed-attribute-in-not", ":not([data-label=value]])", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ordinary := parseSelectorList(tc.selector)
			relative, relativeOK := parseCSSRelativeSelectorList("> " + tc.selector)
			if got := len(ordinary) == 1; got != tc.valid { t.Errorf("ordinary validity = %v, want %v", got, tc.valid) }
			if relativeOK != tc.valid { t.Errorf("relative validity = %v, want %v", relativeOK, tc.valid) }
			if tc.valid {
				if len(relative) != 1 { t.Fatalf("relative parser returned %d branches, want 1", len(relative)) }
				serialized := serializeCSSRelativeSelectorList(relative)
				roundTrip, ok := parseCSSRelativeSelectorList(serialized)
				if !ok || len(roundTrip) != 1 { t.Errorf("round-trip failed: ok=%v branches=%d serialized=%q", ok, len(roundTrip), serialized) }
			}
		})
	}
}

// TestCSSSelectorNestedFunctionalMalformedBoundaries covers malformed
// attribute delimiters and escape endings through nested functional lists.
func TestCSSSelectorNestedFunctionalMalformedBoundaries(t *testing.T) {
	for _, malformed := range []string{
		":is(:where([data-x=\"unterminated]), .valid)",
		":where(:is([data-x=value i trailing],))",
		":not(:is([data-x=value]], .valid))",
		":is(.valid, :where([data-x=\\5d))",
		":where(.valid, :not([data-x=\"a\\\"]))",
	} {
		t.Run(malformed, func(t *testing.T) {
			if got := parseSelectorList(malformed); len(got) != 0 { t.Errorf("ordinary parser accepted malformed selector %q", malformed) }
			if got, ok := parseCSSRelativeSelectorList("> " + malformed); ok || len(got) != 0 { t.Errorf("relative parser accepted malformed selector %q", malformed) }
		})
	}
}


func TestCSSSpecificityFunctionalPseudoClassBoundaries(t *testing.T) {
	for _, tc := range []struct {
		selector string
		want     cssSpecificity
	}{
		{
			selector: `div#own.base[data-kind="x"]:is(.candidate, #winner):where(#zero):not(.excluded):has(> span#descendant)`,
			want:     cssSpecificity{ids: 3, classes: 3, types: 2},
		},
		{
			selector: `li:nth-child(2n of .eligible, #preferred)`,
			want:     cssSpecificity{ids: 1, classes: 1, types: 1},
		},
		{
			selector: `li:nth-last-child(odd of :is(.eligible, #preferred):where(#zero))`,
			want:     cssSpecificity{ids: 1, classes: 1, types: 1},
		},
	} {
		t.Run(tc.selector, func(t *testing.T) {
			selectors := parseSelectorList(tc.selector)
			if len(selectors) != 1 {
				t.Fatalf("parseSelectorList(%q) returned %d selectors, want 1", tc.selector, len(selectors))
			}
			if got := selectorSpecificity(selectors[0]); got != tc.want {
				t.Errorf("specificity(%q) = %+v, want %+v", tc.selector, got, tc.want)
			}
		})
	}
}

func TestCSSSpecificityFunctionalPseudoClassCascadeAndSourceOrder(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><head><style>
		.item.featured { color: red; }
		.item:is(.featured, #not-present):where(.featured) { color: blue; }
		.item:not(.missing, #not-present) { background-color: red; }
		.item:not(.missing) { background-color: blue; }
		.item:nth-child(1 of .item, #not-present) { border-color: red; }
		.item:nth-child(1 of .item, #not-present) { border-color: blue; }
	</style></head><body><div class="item featured" id="target"></div></body></html>`))
	if err != nil {
		t.Fatal(err)
	}
	style, err := doc.ComputedStyle("#target")
	if err != nil {
		t.Fatal(err)
	}
	for property, want := range map[string]string{
		"color": "blue",          // :is() maximum branch wins; :where() adds zero.
		"background-color": "red", // the non-matching ID branch still contributes :not() specificity.
		"border-color": "blue",    // equal specificity resolves by later source order.
	} {
		if got, _ := style.Get(property); got != want {
			t.Errorf("ComputedStyle(#target).%s = %q, want %q", property, got, want)
		}
	}
}


func TestCSSSpecificityEscapedIdentifierPunctuation(t *testing.T) {
	for _, tc := range []struct {
		selector string
		want     cssSpecificity
	}{
		{selector: `.class\:pseudo`, want: cssSpecificity{classes: 1}},
		{selector: `#id\.suffix`, want: cssSpecificity{ids: 1}},
		{selector: `custom\:element`, want: cssSpecificity{types: 1}},
		{selector: `.class\#fragment\[part\]`, want: cssSpecificity{classes: 1}},
		{selector: `#identifier\:with\.punctuation`, want: cssSpecificity{ids: 1}},
	} {
		t.Run(tc.selector, func(t *testing.T) {
			selectors := parseSelectorList(tc.selector)
			if len(selectors) != 1 {
				t.Fatalf("parseSelectorList(%q) returned %d selectors, want 1", tc.selector, len(selectors))
			}
			if got := selectorSpecificity(selectors[0]); got != tc.want {
				t.Errorf("specificity(%q) = %+v, want %+v", tc.selector, got, tc.want)
			}
		})
	}
}


func TestCSSSelectorEscapedStructuralPunctuationMatching(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body>
		<div id="id.suffix" class="class:pseudo class[part]"></div>
	</body></html>`))
	if err != nil {
		t.Fatal(err)
	}
	target := findCSSMatch(doc.root, "div")
	if target == nil {
		t.Fatal("escaped-identifier fixture was not found")
	}
	for _, selector := range []string{
		`.class\:pseudo`,
		`#id\.suffix`,
		`.class\[part\]`,
	} {
		selectors := parseSelectorList(selector)
		if len(selectors) != 1 {
			t.Fatalf("parseSelectorList(%q) returned %d selectors, want 1", selector, len(selectors))
		}
		if !selectors[0].matches(target) {
			t.Errorf("selector %q did not match escaped structural punctuation in DOM identifier", selector)
		}
	}
}


func TestCSSNthChildAnBCoefficientAndOffsetBoundaries(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<ul>
		<li id="item1"></li><li id="item2"></li><li id="item3"></li>
		<li id="item4"></li><li id="item5"></li>
	</ul>`))
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		formula string
		matches []int
	}{
		{formula: "0n+3", matches: []int{3}},
		{formula: "-n+3", matches: []int{1, 2, 3}},
		{formula: "+2n+1", matches: []int{1, 3, 5}},
		{formula: "2n-1", matches: []int{1, 3, 5}},
		{formula: "-2n+5", matches: []int{1, 3, 5}},
		{formula: "n-2", matches: []int{1, 2, 3, 4, 5}},
		{formula: "3n-1", matches: []int{2, 5}},
	}
	for _, tc := range cases {
		t.Run(tc.formula, func(t *testing.T) {
			want := make(map[int]bool, len(tc.matches))
			for _, index := range tc.matches {
				want[index] = true
			}
			for index := 1; index <= 5; index++ {
				selector := fmt.Sprintf("li#item%d:nth-child(%s)", index, tc.formula)
				got := findCSSMatch(doc.root, selector)
				if matched := got != nil; matched != want[index] {
					t.Errorf("%s matched=%v, want %v", selector, matched, want[index])
				}
			}
		})
	}
}

func TestCSSNthLastChildAnBCoefficientAndOffsetBoundaries(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<ul>
		<li id="item1"></li><li id="item2"></li><li id="item3"></li>
		<li id="item4"></li><li id="item5"></li>
	</ul>`))
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		formula string
		matches []int
	}{
		{formula: "0n+2", matches: []int{4}},
		{formula: "-n+2", matches: []int{4, 5}},
		{formula: "+2n+1", matches: []int{1, 3, 5}},
		{formula: "2n-1", matches: []int{1, 3, 5}},
		{formula: "-2n+5", matches: []int{1, 3, 5}},
		{formula: "n-2", matches: []int{1, 2, 3, 4, 5}},
		{formula: "3n-1", matches: []int{1, 4}},
	}
	for _, tc := range cases {
		t.Run(tc.formula, func(t *testing.T) {
			want := make(map[int]bool, len(tc.matches))
			for _, index := range tc.matches {
				want[index] = true
			}
			for index := 1; index <= 5; index++ {
				selector := fmt.Sprintf("li#item%d:nth-last-child(%s)", index, tc.formula)
				got := findCSSMatch(doc.root, selector)
				if matched := got != nil; matched != want[index] {
					t.Errorf("%s matched=%v, want %v", selector, matched, want[index])
				}
			}
		})
	}
}


func TestCSSStructuralPseudoClassesIgnoreNonElementSiblings(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body>
		<div id="mixed">
			<p id="first-p"></p><!-- comments and text are not element siblings -->
			text<span id="middle"></span>
			<p id="last-p"></p>
		</div>
		<div id="single">
			<!-- only one element child -->
			<p id="only-p"></p>
			text
		</div>
	</body></html>`))
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		selector string
		wantID   string
	}{
		{"#first-p:first-child", "first-p"},
		{"#last-p:last-child", "last-p"},
		{"#first-p:first-of-type", "first-p"},
		{"#last-p:last-of-type", "last-p"},
		{"#only-p:only-child", "only-p"},
		{"#only-p:only-of-type", "only-p"},
	} {
		got := findCSSMatch(doc.root, tc.selector)
		if got == nil || attribute(got, "id") != tc.wantID {
			t.Errorf("%s matched %v, want id=%s", tc.selector, got, tc.wantID)
		}
	}
	for _, selector := range []string{
		"#first-p:last-child",
		"#last-p:first-child",
		"#first-p:only-child",
		"#first-p:only-of-type",
		"#last-p:only-of-type",
		"#middle:first-child",
		"#middle:only-child",
	} {
		if got := findCSSMatch(doc.root, selector); got != nil {
			t.Errorf("%s unexpectedly matched id=%s", selector, attribute(got, "id"))
		}
	}
}


func TestCSSNthFormulaExplicitSignsAndZeroOffset(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<ul>
		<li id="item1"></li><li id="item2"></li><li id="item3"></li>
		<li id="item4"></li><li id="item5"></li>
	</ul>`))
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		formula string
		wantID  string
	}{
		{"+n", "item1"},
		{"-n+5", "item1"},
		{"n+0", "item1"},
		{"0n+4", "item4"},
		{"-0n+3", "item3"},
		{"2n+0", "item2"},
		{"-2n+5", "item1"},
	} {
		selector := "li:nth-child(" + tc.formula + ")"
		got := findCSSMatch(doc.root, selector)
		if got == nil || attribute(got, "id") != tc.wantID {
			t.Errorf("%s matched %v, want id=%s", selector, got, tc.wantID)
		}
	}
}

func TestCSSNthOfClauseForgivingNestedIsList(t *testing.T) {
	selector := "li:nth-child(2n of .active, :is(.featured,))"
	if got := parseSelectorList(selector); len(got) != 1 {
		t.Fatalf("forgiving nested :is() list should discard its empty member: %q parsed as %#v", selector, got)
	}
}

func TestCSSNthOfClauseKeywordInsideQuotedAttribute(t *testing.T) {
	selector := "li:nth-child(2n of [data-label='of value'])"
	if got := parseSelectorList(selector); len(got) != 1 {
		t.Fatalf("valid quoted 'of' attribute value was not preserved: %q parsed as %#v", selector, got)
	}
}

func TestCSSNthOfClauseMalformedNestingBoundaries(t *testing.T) {
	for _, selector := range []string{
		"li:nth-child(2n of :is(.active, .featured)",
		"li:nth-child(2n of [data-state='active')",
		"li:nth-child(2n of .active])",
		"li:nth-child(2n of .active,)",
		"li:nth-child(2n of )",
		"li:nth-child(2n of .active, :not(.disabled)",
		"li:nth-child(2n of .active, :not(.featured,))",
	} {
		if got := parseSelectorList(selector); len(got) != 0 {
			t.Errorf("malformed or invalid selector %q parsed as %#v", selector, got)
		}
	}
}

func TestCSSNthOfClauseNestedSelectorListForwardAndReverse(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<ul>
		<li id="one" class="active"></li>
		<li id="two" class="featured"></li>
		<li id="three" class="inactive"></li>
		<li id="four" class="active featured"></li>
		<li id="five" class="featured"></li>
	</ul>`))
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		selector string
		wantID   string
	}{
		{"li:nth-child(2 of :is(.active, .featured))", "two"},
		{"li:nth-child(3 of :is(.active, .featured))", "four"},
		{"li:nth-last-child(2 of :is(.active, .featured))", "four"},
		{"li:nth-last-child(3 of :is(.active, .featured))", "two"},
		{"li:nth-child(2 of :not(.inactive, .disabled))", "two"},
	}
	for _, tc := range cases {
		got := findCSSMatch(doc.root, tc.selector)
		if got == nil || attribute(got, "id") != tc.wantID {
			t.Errorf("%s matched %v, want id=%s", tc.selector, got, tc.wantID)
		}
	}
}


func TestCSSStructuralPseudoClassesDetachedAndDocumentRootBoundaries(t *testing.T) {
	detached := &xhtml.Node{Type: xhtml.ElementNode, Data: "div"}
	for _, pseudo := range []string{"first-child", "last-child", "only-child", "first-of-type", "last-of-type", "only-of-type"} {
		if matchesCSSStructuralPseudo(detached, pseudo) {
			t.Errorf("detached node unexpectedly matched :%s", pseudo)
		}
	}
	for _, pseudo := range []string{"nth-child", "nth-last-child", "nth-of-type", "nth-last-of-type"} {
		if matchesCSSNthPseudo(detached, pseudo, "1", nil, nil) {
			t.Errorf("detached node unexpectedly matched :%s(1)", pseudo)
		}
	}
	if matchesCSSStructuralPseudo(detached, "root") {
		t.Fatal("detached node unexpectedly matched :root")
	}
	if matchesCSSStructuralPseudo(detached, "empty") != true {
		t.Fatal("detached empty element should match :empty")
	}

	document := &xhtml.Node{Type: xhtml.DocumentNode}
	root := &xhtml.Node{Type: xhtml.ElementNode, Data: "html", Parent: document}
	document.FirstChild, document.LastChild = root, root
	if !matchesCSSStructuralPseudo(root, "root") {
		t.Fatal("document element did not match :root")
	}
	if !matchesCSSStructuralPseudo(root, "first-child") {
		t.Fatal("document element should be the first element child of the document node")
	}
	if !matchesCSSNthPseudo(root, "nth-child", "1", nil, nil) {
		t.Fatal("document element should match :nth-child(1)")
	}
}

func TestCSSNthFormulaMinimumIntegerOffsetDoesNotOverflow(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<ul><li id="first"></li><li id="second"></li></ul>`))
	if err != nil {
		t.Fatal(err)
	}
	minInt := -int(^uint(0)>>1) - 1
	for _, tc := range []struct {
		formula string
		wantID  string
	}{
		{"n" + fmt.Sprintf("%d", minInt), "first"},
		{"-n" + fmt.Sprintf("%d", minInt+1), ""},
	} {
		selector := "li:nth-child(" + tc.formula + ")"
		got := findCSSMatch(doc.root, selector)
		if tc.wantID == "" {
			if got != nil {
				t.Errorf("%s unexpectedly matched %q", selector, attribute(got, "id"))
			}
			continue
		}
		if got == nil || attribute(got, "id") != tc.wantID {
			t.Errorf("%s matched %v, want %s (the An+B solution requires a quotient beyond int range)", selector, got, tc.wantID)
		}
	}
}


func TestCSSCombinatorEscapedIdentifierPunctuation(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<main id="node>edge">
		<div id="first" class="a+b tilde~mark"></div><!-- sibling comment -->
		<span class="target"></span>text
		<p class="target"></p>
		<section id="space id"><b class="child"></b></section>
	</main>`))
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		selector string
		wantTag  string
		wantID   string
	}{
		{`#node\>edge > .a\+b`, "div", "first"},
		{`.a\+b + .target`, "span", ""},
		{`.a\+b ~ p.target`, "p", ""},
		{`.tilde\~mark + span.target`, "span", ""},
		{`#space\ id > b.child`, "b", ""},
	}
	for _, tc := range cases {
		got := findCSSMatch(doc.root, tc.selector)
		if got == nil || got.Data != tc.wantTag || tc.wantID != "" && attribute(got, "id") != tc.wantID {
			t.Errorf("%q matched %#v, want <%s> id=%q", tc.selector, got, tc.wantTag, tc.wantID)
		}
	}
}

func TestCSSCombinatorWhitespaceAndMixedChains(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<main><section><div class="anchor"></div><!-- comment --><span class="middle"></span>text<p class="target"></p></section></main>`))
	if err != nil {
		t.Fatal(err)
	}
	for _, selector := range []string{
		"main>section",
		"main > section",
		"main   >   section",
		"main>section > div.anchor",
		"main > section>div.anchor",
		"main > section > div.anchor + span.middle",
		"main>section>div.anchor+span.middle",
		"main > section > div.anchor ~ p.target",
		"main   > section   > div.anchor   ~   p.target",
	} {
		if got := findCSSMatch(doc.root, selector); got == nil {
			t.Errorf("valid combinator chain %q did not match", selector)
		}
	}
}

func TestCSSCombinatorInvalidSequencesRecoverSelectorListBranches(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<main><p id="valid"></p></main>`))
	if err != nil {
		t.Fatal(err)
	}
	for _, selector := range []string{
		"> #missing, #valid",
		"#missing >, #valid",
		"#missing + ~ p, #valid",
		"#missing ~ > p, #valid",
		"#missing || p, #valid",
		"#missing >> p, #valid",
	} {
		got := findCSSMatch(doc.root, selector)
		if got == nil || attribute(got, "id") != "valid" {
			t.Errorf("selector list %q did not recover to #valid: %#v", selector, got)
		}
	}
	for _, selector := range []string{
		"> #valid",
		"#valid >",
		"#valid + ~ p",
		"#valid ~ > p",
		"#valid || p",
		"#valid >> p",
	} {
		if got := findCSSMatch(doc.root, selector); got != nil {
			t.Errorf("invalid combinator sequence %q unexpectedly matched %#v", selector, got)
		}
	}
}


func TestCSSCombinatorsInsideFunctionalSelectorLists(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<main>
		<section class="container"><div class="child"></div></section>
		<p id="target"></p>
	</main>`))
	if err != nil {
		t.Fatal(err)
	}
	for _, selector := range []string{
		"main > section:is(.container > .child, .container) + p#target",
		"main > section:where(.missing, .container > .child, .container) + p#target",
		"main > section:not(.container > .child) + p#target",
	} {
		got := findCSSMatch(doc.root, selector)
		if got == nil || attribute(got, "id") != "target" {
			t.Errorf("nested functional combinator selector %q matched %#v, want #target", selector, got)
		}
	}
}


func TestCSSDescendantMatchingBacktracksAcrossAncestorCandidates(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<main>
		<div id="required-parent">
			<section class="candidate" id="outer-candidate">
				<article class="candidate" id="inner-candidate">
					<span id="target"></span>
				</article>
			</section>
		</div>
	</main>`))
	if err != nil {
		t.Fatal(err)
	}

	got := findCSSMatch(doc.root, "div#required-parent > .candidate span#target")
	if got == nil || attribute(got, "id") != "target" {
		t.Fatalf("descendant selector failed to backtrack to the outer candidate: got %#v", got)
	}
}


func TestCSSGeneralSiblingMatchingBacktracksAcrossCandidates(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<main>
		<i class="anchor" id="anchor"></i><!-- separator -->
		<b class="candidate" id="first"></b>
		<i id="intervening"></i>
		<b class="candidate" id="nearest"></b>text
		<p id="target"></p>
	</main>`))
	if err != nil {
		t.Fatal(err)
	}

	got := findCSSMatch(doc.root, "i.anchor + b.candidate ~ p#target")
	if got == nil || attribute(got, "id") != "target" {
		t.Fatalf("general-sibling selector did not backtrack to an earlier candidate: got %#v", got)
	}
}

func TestCSSCombinatorTokensInsideAttributeValues(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<main>
		<section data-value="left > middle + next ~ end, with space">
			<span id="target"></span>
		</section>
	</main>`))
	if err != nil {
		t.Fatal(err)
	}

	selector := `section[data-value="left > middle + next ~ end, with space"] > span#target`
	got := findCSSMatch(doc.root, selector)
	if got == nil || attribute(got, "id") != "target" {
		t.Fatalf("combinator-like punctuation inside quoted attribute value split the selector: got %#v", got)
	}
}


func TestCSSUniversalSelectorStandaloneAndCombinatorMatching(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<main id="root">
		<section id="section"><span id="target"></span></section>
		<aside id="aside"></aside>
	</main>`))
	if err != nil {
		t.Fatal(err)
	}

	if got := findCSSMatch(doc.root, "*"); got == nil {
		t.Fatal("standalone universal selector did not match an element")
	}
	for _, tc := range []struct {
		selector string
		wantID   string
	}{
		{"main > *", "section"},
		{"main *", "section"},
		{"* > span#target", "target"},
		{"main > * > span#target", "target"},
		{"section#section + *", "aside"},
		{"main > * + *", "aside"},
	} {
		got := findCSSMatch(doc.root, tc.selector)
		if got == nil || attribute(got, "id") != tc.wantID {
			t.Errorf("%q matched %#v, want id=%q", tc.selector, got, tc.wantID)
		}
	}
}

func TestCSSTypeSelectorUsesASCIICaseFoldingOnly(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<main>
		<div id="ascii"></div>
		<k id="latin-k"></k>
		<div id="CaseID" class="CaseClass"></div>
	</main>`))
	if err != nil {
		t.Fatal(err)
	}

	for _, tc := range []struct {
		selector string
		wantID   string
	}{
		{"DIV#ascii", "ascii"},
		{"K#latin-k", "latin-k"},
		{"DIV#CaseID.CaseClass", "CaseID"},
	} {
		got := findCSSMatch(doc.root, tc.selector)
		if got == nil || attribute(got, "id") != tc.wantID {
			t.Errorf("type selector %q matched %#v, want id=%q", tc.selector, got, tc.wantID)
		}
	}
	for _, selector := range []string{
		"div#caseid",
		".caseclass",
	} {
		if got := findCSSMatch(doc.root, selector); got != nil {
			t.Errorf("case-sensitive selector %q unexpectedly matched id=%q", selector, attribute(got, "id"))
		}
	}

	// Construct nodes directly because the HTML tokenizer normalizes tag names.
	// This isolates selector matching from tokenizer behavior for non-ASCII names.
	parent := &xhtml.Node{Type: xhtml.ElementNode, Data: "main"}
	latin := &xhtml.Node{
		Type: xhtml.ElementNode, Data: "k", Parent: parent,
		Attr: []xhtml.Attribute{{Key: "id", Val: "latin-k"}},
	}
	kelvin := &xhtml.Node{
		Type: xhtml.ElementNode, Data: "K", Parent: parent, PrevSibling: latin,
		Attr: []xhtml.Attribute{{Key: "id", Val: "kelvin"}},
	}
	latin.NextSibling = kelvin
	parent.FirstChild, parent.LastChild = latin, kelvin

	if !matchesCSSCompound(latin, "K#latin-k") {
		t.Error("ASCII case variant did not match HTML type name")
	}
	if matchesCSSCompound(latin, "K#latin-k") {
		t.Error("non-ASCII Kelvin sign incorrectly matched ASCII k")
	}
	if !matchesCSSCompound(kelvin, "K#kelvin") {
		t.Error("exact non-ASCII type name did not match")
	}
	if matchesCSSCompound(kelvin, "k#kelvin") {
		t.Error("ASCII k incorrectly matched non-ASCII Kelvin sign")
	}
	for _, node := range []*xhtml.Node{latin, kelvin} {
		if !matchesCSSStructuralPseudo(node, "first-of-type") {
			t.Errorf("distinct non-ASCII and ASCII type names were folded together: %q", node.Data)
		}
		if !matchesCSSNthPseudo(node, "nth-of-type", "1", nil, nil) {
			t.Errorf("nth-of-type folded distinct ASCII/non-ASCII names together: %q", node.Data)
		}
	}
}


func TestCSSPseudoClassNamesAreASCIICaseInsensitive(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<main>
		<p id="first"></p>
		<p id="second" class="featured"></p>
		<p id="third"></p>
		<div id="empty"></div>
	</main>`))
	if err != nil {
		t.Fatal(err)
	}

	for _, tc := range []struct {
		selector string
		wantID   string
	}{
		{"p:FIRST-CHILD", "first"},
		{"p:LAST-OF-TYPE", "third"},
		{"p:nth-child(2N)", "second"},
		{"p:nth-child(ODD)", "first"},
		{"p:IS(.featured)", "second"},
		{"p:WHERE(.featured)", "second"},
		{"p:NOT(.missing)", "first"},
		{"div:EMPTY", "empty"},
	} {
		got := findCSSMatch(doc.root, tc.selector)
		if got == nil || attribute(got, "id") != tc.wantID {
			t.Errorf("mixed-case pseudo-class %q matched %#v, want id=%q", tc.selector, got, tc.wantID)
		}
	}
}

func TestCSSUnsupportedPseudoClassesAndPseudoElementsAreRejected(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<main><p id="target" class="featured"></p></main>`))
	if err != nil {
		t.Fatal(err)
	}

	for _, selector := range []string{
		"p::before",
		"p::after",
		"p::first-line",
		"p:hover",
		"p:focus",
		"p:visited",
		"p:before",
		"p:",
		"p:::before",
		"p:first-child()",
		"p:root()",
		"p:nth-child",
		"p:nth-child(2n))",
		"p:nth-child(2n garbage)",
		"p:is()",
		"p:not()",
		"p:has()",
		"p:is(.featured)tail",
		"p:has(> )",
	} {
		if got := findCSSMatch(doc.root, selector); got != nil {
			t.Errorf("unsupported or malformed pseudo selector %q matched id=%q", selector, attribute(got, "id"))
		}
	}
}


func TestCSSSelectorCommentsAreRemovedWithoutCreatingWhitespace(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<main class="root">
		<section class="featured"><span id="target" data-value="a/*literal*/b"></span></section>
		<aside id="aside"></aside>
	</main>`))
	if err != nil {
		t.Fatal(err)
	}

	for _, selector := range []string{
		"main/*comment*/.root > section/*comment*/.featured span#target",
		"main/*comment*/>section span#target",
		"main >/*comment*/section span#target",
		"main/*comment*/ section span#target",
		"main /*comment*/section span#target",
		"main > section:is(.featured/* ) , ] */ , .missing) span#target",
		"main > section:not(.missing/* ) , ] */) span#target",
		`main > section span[data-value="a/*literal*/b"]#target`,
	} {
		got := findCSSMatch(doc.root, selector)
		if got == nil || attribute(got, "id") != "target" {
			t.Errorf("selector comment handling failed for %q: got %#v", selector, got)
		}
	}

	if got := findCSSMatch(doc.root, "main/*comment*/section"); got != nil {
		t.Errorf("comment without surrounding whitespace incorrectly created a descendant combinator: %#v", got)
	}
	if got := findCSSMatch(doc.root, "main/*unterminated > section"); got == nil || got.Data != "main" {
		t.Errorf("unterminated trailing comment should consume to EOF after the valid prefix, got %#v", got)
	}
}


func TestCSSCustomPropertyCycleGraphMarksOnlyCycleMembers(t *testing.T) {
	custom := map[string]string{
		"--self":        "var(--self)",
		"--entry":       "var(--middle)",
		"--middle":      "var(--cycle-a)",
		"--cycle-a":     "var(--cycle-b)",
		"--cycle-b":     "var(--cycle-a)",
		"--consumer":    "var(--cycle-b)",
		"--other-a":     "var(--other-b)",
		"--other-b":     "var(--other-a)",
		"--independent": "var(--missing, teal)",
	}

	cycles := findCSSCustomPropertyCycles(custom)
	want := map[string]bool{
		"--self":    true,
		"--cycle-a": true,
		"--cycle-b": true,
		"--other-a": true,
		"--other-b": true,
	}
	if len(cycles) != len(want) {
		t.Fatalf("cycle graph marked %d properties, want exactly %d: %#v", len(cycles), len(want), cycles)
	}
	for name := range want {
		if !cycles[name] {
			t.Errorf("cycle graph omitted cycle member %s: %#v", name, cycles)
		}
	}
	for _, name := range []string{"--entry", "--middle", "--consumer", "--independent"} {
		if cycles[name] {
			t.Errorf("acyclic property %s was incorrectly marked as a cycle member", name)
		}
	}
}


func FuzzCSSCommentRemovalDeterminism(f *testing.F) {
	seeds := []string{
		"main/*comment*/.root",
		"main /*comment*/ .root",
		"main/*comment*/>section",
		":is(.a/*x*/, .b/*y*/)",
		"[data-value=\"a/*literal*/b\"]",
		"/*leading*/main/*middle*/.root/*trailing*/",
		"main/* unterminated",
		"\"/* inside string */\"",
		"\\/*escaped slash opener*/",
		"main/**//**/.root",
		"//**/*",
		"\"unterminated\n/*comment*/main",
	}
	for _, seed := range seeds { f.Add(seed) }
	f.Fuzz(func(t *testing.T, input string) {
		if len(input) > 4096 { t.Skip() }
		first := stripCSSComments(input)
		second := stripCSSComments(input)
		if first != second {
			t.Fatalf("comment stripping is nondeterministic: first=%q second=%q", first, second)
		}
		if len(first) > len(input) {
			t.Fatalf("comment stripping expanded input: input=%d output=%d", len(input), len(first))
		}
	})
}


func TestCSSStylesheetCommentsAreRemovedOnlyOnce(t *testing.T) {
	const source = `#target { --joined: //**/*; }`
	rules := parseCSS(source, 0)
	if len(rules) != 1 {
		t.Fatalf("parsed %d rules, want 1", len(rules))
	}
	declaration, ok := rules[0].declarations["--joined"]
	if !ok {
		t.Fatal("custom property was lost after comment removal")
	}
	if declaration.value != "/*;" {
		t.Fatalf("custom property after one comment pass = %q, want %q", declaration.value, "/*;")
	}

	inline := ParseInlineStyle(`--joined: //**/*;`)
	if got := inline["--joined"]; got != "/*;" {
		t.Fatalf("inline custom property = %q, want %q", got, "/*;")
	}
}


func FuzzCSSDeclarationScannerDeterminism(f *testing.F) {
	seeds := []string{
		"color: red; width: 12px; height: 8px",
		"content: \"a;b:c\"; background: url(data:image/svg+xml;a:b)",
		"--payload: {a:b;c:d}; --list: [one;two]",
		"width: calc(100% - 2px); color: blue",
		"width: calc(100% - 2px; color: red; height: 10px",
		"content: 'broken\ncolor: red; width: 12px",
		"color: red; /* unterminated; width: 12px",
		"color: red\\;blue; width: 10px",
		"color: var(--x, rgb(1, 2, 3)); margin: 0",
		"color: fn(broken; background: red",
		"color]: red; background: blue",
		"color: fn([broken}): red; background: blue",
		"color: red\\",
		"background: url(image\\",
		"color: [broken; background: red",
		"color: fn([broken); background: red",
		"color: fn({label: one; next: two}; background: red",
		"content: fn({label: one; next: two}); background: red",
		"color: fn(broken; /* note: colon is not a property separator */ background: red",
		"color: fn(broken; back/**/ground: red",
		"color: fn(broken; background /* note: colon is ignored */ : red",
		"color: fn(broken; /* unterminated comment: background: red",
		"\\63 olor: green; width: 1px",
		string([]byte{0xff, 0xfe, ':', ' ', 'x', ';', 'c', 'o', 'l', 'o', 'r', ':', ' ', 'r', 'e', 'd'}),
	}
	for _, seed := range seeds { f.Add(seed) }
	f.Fuzz(func(t *testing.T, input string) {
		if len(input) > 8192 { t.Skip() }
		first := ParseInlineStyle(input)
		second := ParseInlineStyle(input)
		if !reflect.DeepEqual(first, second) {
			t.Fatalf("inline declaration parsing is nondeterministic: first=%#v second=%#v", first, second)
		}
	})
}


func TestCSSShorthandExpansionPreservesCascadeBoundaries(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><head><style>
		#ordered { margin: 1px 2px; margin-left: 3px; padding-left: 6px; padding: 5px !important; overflow: hidden auto; overflow-x: scroll; }
		#reverse { margin-left: 3px; margin: 1px 2px; padding: 4px; padding-left: 9px !important; }
		#specificity { margin: 8px; }
		#specificity.special { margin-left: 7px; }
		#source-order { margin: 2px; }
		#source-order { margin-left: 11px; }
	</style></head><body>
		<div id="ordered"></div>
		<div id="reverse"></div>
		<div id="specificity" class="special"></div>
		<div id="source-order"></div>
	</body></html>`))
	if err != nil { t.Fatal(err) }

	cases := []struct { selector, property, want string }{
		{"#ordered", "margin-top", "1px"},
		{"#ordered", "margin-left", "3px"},
		{"#ordered", "padding-top", "5px"},
		{"#ordered", "padding-left", "5px"},
		{"#ordered", "overflow-x", "scroll"},
		{"#ordered", "overflow-y", "auto"},
		{"#reverse", "margin-left", "2px"},
		{"#reverse", "padding-left", "9px"},
		{"#specificity", "margin-top", "8px"},
		{"#specificity", "margin-left", "7px"},
		{"#source-order", "margin-top", "2px"},
		{"#source-order", "margin-left", "11px"},
	}
	for _, tc := range cases {
		style, err := doc.ComputedStyle(tc.selector)
		if err != nil { t.Fatalf("ComputedStyle(%q): %v", tc.selector, err) }
		if got, ok := style.Get(tc.property); !ok || got != tc.want {
			t.Errorf("ComputedStyle(%q).%s = %q (present=%v), want %q", tc.selector, tc.property, got, ok, tc.want)
		}
	}
}


func TestCSSFunctionalPseudoClassSpecificityUsesMaximumArgument(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><head><style>
		.where-target { color: red; }
		:where(#where-target) { color: blue; }
		.is-target { color: red; }
		:is(.missing, #is-target) { color: blue; }
		.not-target { color: red; }
		.not-target:not(.missing, #never) { color: blue; }
		#has-target { color: red; }
		.has-target:has(> #child) { color: blue; }
		.nth-target { color: red; }
		.nth-target:nth-child(1 of .item, #nth-target) { color: blue; }
		#nth-last-target { color: red; }
		.nth-last-target:nth-last-child(1 of .item, #nth-last-target) { color: blue; }
	</style></head><body>
		<div id="where-target" class="where-target"></div>
		<div id="is-target" class="is-target"></div>
		<div id="not-target" class="not-target"></div>
		<div id="has-target" class="has-target"><span id="child" class="child"></span></div>
		<div id="nth-target" class="nth-target item"></div>
		<div id="nth-last-target" class="nth-last-target item"></div>
	</body></html>`))
	if err != nil { t.Fatal(err) }
	cases := []struct { selector, want string }{
		{"#where-target", "red"},
		{"#is-target", "blue"},
		{"#not-target", "blue"},
		{"#has-target", "blue"},
		{"#nth-target", "blue"},
		{"#nth-last-target", "blue"},
	}
	for _, tc := range cases {
		style, err := doc.ComputedStyle(tc.selector)
		if err != nil { t.Fatalf("ComputedStyle(%q): %v", tc.selector, err) }
		if got, ok := style.Get("color"); !ok || got != tc.want {
			t.Errorf("ComputedStyle(%q).color = %q (present=%v), want %q", tc.selector, got, ok, tc.want)
		}
	}
}


func TestCSSSelectorSpecificityVectorBoundaries(t *testing.T) {
	tests := []struct {
		selector string
		want     cssSpecificity
	}{
		{"article#target.notice[data-kind]", cssSpecificity{ids: 1, classes: 2, types: 1}},
		{":where(#target .notice)", cssSpecificity{}},
		{":is(.notice, #target)", cssSpecificity{ids: 1}},
		{":not(:where(#ignored), .notice)", cssSpecificity{classes: 1}},
		{":not(:is(.notice, #target), section)", cssSpecificity{ids: 1}},
		{":nth-child(2n of .item, #target)", cssSpecificity{ids: 1, classes: 1}},
		{":nth-last-child(odd of .item, #target)", cssSpecificity{ids: 1, classes: 1}},
		{":nth-child(2n of :is(.item, #target))", cssSpecificity{ids: 1, classes: 1}},
		{"div:is(.notice, span#target)", cssSpecificity{ids: 1, types: 2}},
		{":has(> section#target .item)", cssSpecificity{ids: 1, classes: 1, types: 1}},
		{":has(> .item, + #target)", cssSpecificity{ids: 1}},
		{"#target:has(> #child)", cssSpecificity{ids: 2}},
	}

	for _, tc := range tests {
		t.Run(tc.selector, func(t *testing.T) {
			selectors := parseSelectorList(tc.selector)
			if len(selectors) != 1 {
				t.Fatalf("parseSelectorList(%q) returned %d selectors, want 1", tc.selector, len(selectors))
			}
			if got := selectorSpecificity(selectors[0]); got != tc.want {
				t.Errorf("selectorSpecificity(%q) = %#v, want %#v", tc.selector, got, tc.want)
			}
		})
	}
}


func TestCSSAttributeNamesUseASCIICaseInsensitiveMatching(t *testing.T) {
	node := &xhtml.Node{
		Type: xhtml.ElementNode,
		Data: "div",
		Attr: []xhtml.Attribute{
			{Key: "DATA-ID", Val: "Alpha"},
			{Key: "Key", Val: "value"},
		},
	}
	for _, tc := range []struct {
		selector string
		want     bool
	}{
		{"[data-id]", true},
		{"[DATA-ID]", true},
		{"[key]", false},
		{"[KEY]", false},
		{"[Key]", true},
	} {
		if got := matchesCSSAttributeSelector(node, tc.selector[1:len(tc.selector)-1]); got != tc.want {
			t.Errorf("matchesCSSAttributeSelector(%q) = %v, want %v", tc.selector, got, tc.want)
		}
	}
}


func TestCSSShorthandExpansionPreservesWhitespaceInsideFunctions(t *testing.T) {
	tests := []struct {
		property string
		value    string
		want     map[string]string
	}{
		{
			property: "margin",
			value:    "calc(100% - 2px) 1em",
			want: map[string]string{
				"margin-top": "calc(100% - 2px)", "margin-right": "1em",
				"margin-bottom": "calc(100% - 2px)", "margin-left": "1em",
			},
		},
		{
			property: "padding",
			value:    "var(--space, calc(2px + 1vw)) 4px",
			want: map[string]string{
				"padding-top": "var(--space, calc(2px + 1vw))", "padding-right": "4px",
				"padding-bottom": "var(--space, calc(2px + 1vw))", "padding-left": "4px",
			},
		},
		{
			property: "border-width",
			value:    "calc(1px + 1vw) 2px",
			want: map[string]string{
				"border-top-width": "calc(1px + 1vw)", "border-right-width": "2px",
				"border-bottom-width": "calc(1px + 1vw)", "border-left-width": "2px",
			},
		},
	}
	for _, tc := range tests {
		t.Run(tc.property, func(t *testing.T) {
			got := expandCSSDeclaration(tc.property, tc.value)
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("expandCSSDeclaration(%q, %q) = %#v, want %#v", tc.property, tc.value, got, tc.want)
			}
		})
	}
}


func TestCSSCustomPropertyNamesRemainCaseSensitive(t *testing.T) {
	const declarations = "--ThemeColor: red; --themecolor: blue; --Key: green; --key: yellow"
	parsed := ParseInlineStyle(declarations)
	for name, want := range map[string]string{
		"--ThemeColor": "red",
		"--themecolor": "blue",
		"--Key":        "green",
		"--key":        "yellow",
	} {
		if got, ok := parsed[name]; !ok || got != want {
			t.Errorf("ParseInlineStyle custom property %q = %q (present=%v), want %q", name, got, ok, want)
		}
	}

	doc, err := parseDocument(strings.NewReader(`<div id="target" style="--ThemeColor: red; --themecolor: blue; --Key: green; --key: yellow"></div>`))
	if err != nil {
		t.Fatal(err)
	}
	style, err := doc.ComputedStyle("#target")
	if err != nil {
		t.Fatal(err)
	}
	for name, want := range map[string]string{
		"--ThemeColor": "red",
		"--themecolor": "blue",
		"--Key":        "green",
		"--key":        "yellow",
	} {
		if got, ok := style.Get(name); !ok || got != want {
			t.Errorf("ComputedStyle.Get(%q) = %q (present=%v), want %q", name, got, ok, want)
		}
	}
	if _, ok := style.Get("--THEMECOLOR"); ok {
		t.Error("ComputedStyle.Get matched a differently cased custom property name")
	}
}


func TestCSSImportantKeywordUsesASCIICaseInsensitiveMatching(t *testing.T) {
	tests := []struct {
		value string
		want  int
	}{
		{"red !important", 4},
		{"red !IMPORTANT", 4},
		{"red !ImPoRtAnT", 4},
		{"red ! Important", 4},
		{"red !ıMPORTANT", -1},
		{"red !İMPORTANT", -1},
		{"red !imporKant", -1},
		{"red !important trailing", -1},
	}
	for _, tc := range tests {
		if got := findCSSImportantSuffix(tc.value); got != tc.want {
			t.Errorf("findCSSImportantSuffix(%q) = %d, want %d", tc.value, got, tc.want)
		}
	}

	ascii := parseCSSDeclarations("color: red !IMPORTANT")
	if got := ascii["color"]; got.value != "red" || !got.important {
		t.Errorf("ASCII !IMPORTANT declaration = %#v, want value red and important", got)
	}
	unicodeLookalike := parseCSSDeclarations("color: red !ıMPORTANT")
	if got := unicodeLookalike["color"]; got.value != "red !ıMPORTANT" || got.important {
		t.Errorf("Unicode lookalike declaration = %#v, want literal value and not important", got)
	}
}


func TestCSSGrammarKeywordsUseASCIICaseInsensitiveMatching(t *testing.T) {
	if !isUnsupportedCSSWideKeyword("REVERT") || !isUnsupportedCSSWideKeyword("ReVeRt-LaYeR") {
		t.Error("CSS-wide rollback keywords should match ASCII case-insensitively")
	}
	if !validCSSPropertyValue("overflow", "HIDDEN AUTO") {
		t.Error("overflow keywords should match ASCII case-insensitively")
	}
	if got, ok := normalizeCSSCompound(":ROOT"); !ok || got != ":root" {
		t.Errorf("normalizeCSSCompound(:ROOT) = %q, %v; want :root, true", got, ok)
	}
	if got, ok := normalizeCSSNthFormula("EVEN"); !ok || got != "even" {
		t.Errorf("normalizeCSSNthFormula(EVEN) = %q, %v; want even, true", got, ok)
	}

	name, operator, value, flag, ok := parseCSSAttributeSelector(`data-kind="Value" I`)
	if !ok || name != "data-kind" || operator != "=" || value != `"Value"` || flag != "i" {
		t.Errorf("parseCSSAttributeSelector uppercase flag = (%q, %q, %q, %q, %v)", name, operator, value, flag, ok)
	}
	if _, _, _, _, ok := parseCSSAttributeSelector(`data-kind="Value" İ`); ok {
		t.Error("attribute selector accepted a non-ASCII case flag")
	}

	resolved, ok := resolveCSSVariables("VAR(--theme)", map[string]string{"--theme": "blue"}, nil)
	if !ok || resolved != "blue" {
		t.Errorf("resolveCSSVariables uppercase VAR() = %q, %v; want blue, true", resolved, ok)
	}
	unicodeLookalike := "vаr(--theme)" // Cyrillic small a, not ASCII 'a'.
	resolved, ok = resolveCSSVariables(unicodeLookalike, map[string]string{"--theme": "blue"}, nil)
	if !ok || resolved != unicodeLookalike {
		t.Errorf("resolveCSSVariables(%q) = %q, %v; want unchanged input, true", unicodeLookalike, resolved, ok)
	}
}


func TestCSSWhitespaceTokenizationDoesNotSplitUnicodeWhitespace(t *testing.T) {
	node := &xhtml.Node{
		Type: xhtml.ElementNode,
		Data: "div",
		Attr: []xhtml.Attribute{
			{Key: "class", Val: "alpha\u00a0beta"},
			{Key: "data-token", Val: "alpha\u00a0beta"},
		},
	}
	if matchesCSSCompound(node, ".alpha") {
		t.Error("class matching treated NBSP as a CSS class-token separator")
	}
	if matchesCSSAttributeSelector(node, "data-token~=alpha") {
		t.Error("attribute ~= matching treated NBSP as a CSS whitespace separator")
	}
	if validCSSPropertyValue("overflow", "hidden\u00a0auto") {
		t.Error("overflow validation treated NBSP as CSS whitespace")
	}
	if _, _, _, _, ok := parseCSSAttributeSelector("data-kind=\"Value\"\u00a0i"); ok {
		t.Error("attribute selector accepted NBSP as whitespace before an i flag")
	}

	node.Attr[0].Val = "alpha\tbeta"
	node.Attr[1].Val = "alpha\tbeta"
	if !matchesCSSCompound(node, ".alpha") {
		t.Error("class matching failed to split on CSS tab whitespace")
	}
	if !matchesCSSAttributeSelector(node, "data-token~=alpha") {
		t.Error("attribute ~= matching failed to split on CSS tab whitespace")
	}
	if !validCSSPropertyValue("overflow", "hidden\t auto") {
		t.Error("overflow validation rejected CSS tab whitespace")
	}
	if _, _, _, flag, ok := parseCSSAttributeSelector("data-kind=\"Value\"\ti"); !ok || flag != "i" {
		t.Errorf("attribute selector failed to accept CSS tab whitespace before i flag: flag=%q ok=%v", flag, ok)
	}
}


func TestCSSWhitespaceTrimmingPreservesUnicodeWhitespace(t *testing.T) {
	ascii := parseCSSDeclarations(" \tcolor\r\n: \tred \n")
	if got, ok := ascii["color"]; !ok || got.value != "red" {
		t.Errorf("ASCII CSS whitespace declaration = %#v, present=%v; want red", got, ok)
	}
	if _, ok := parseCSSDeclarations("color\u00a0: red")["color"]; ok {
		t.Error("NBSP was trimmed from a CSS property name")
	}
	if got, ok := parseCSSDeclarations("color: red\u00a0")["color"]; !ok || got.value != "red\u00a0" {
		t.Errorf("NBSP in declaration value was lost: %#v, present=%v", got, ok)
	}
	if got := findCSSImportantSuffix("red !important\u00a0"); got != -1 {
		t.Errorf("findCSSImportantSuffix accepted NBSP after important: %d", got)
	}
	if got, ok := parseCSSDeclarations("color: red !important\u00a0")["color"]; !ok || got.important || got.value != "red !important\u00a0" {
		t.Errorf("NBSP-terminated important annotation was normalized: %#v, present=%v", got, ok)
	}
	if got, ok := parseCSSDeclarations("color: red !important \t")["color"]; !ok || !got.important || got.value != "red" {
		t.Errorf("ASCII-whitespace-terminated important annotation = %#v, present=%v", got, ok)
	}
}


func TestCSSVarFunctionBoundaryIncludesNonASCIINameBytes(t *testing.T) {
	custom := map[string]string{"--theme": "blue"}
	attached := "évar(--theme)"
	if got, ok := resolveCSSVariables(attached, custom, nil); !ok || got != attached {
		t.Errorf("resolveCSSVariables(%q) = %q, %v; want unchanged identifier, true", attached, got, ok)
	}
	if refs := cssCustomPropertyReferences(attached); len(refs) != 0 {
		t.Errorf("cssCustomPropertyReferences(%q) = %#v; want no function references", attached, refs)
	}

	separated := "é var(--theme)"
	if got, ok := resolveCSSVariables(separated, custom, nil); !ok || got != "é blue" {
		t.Errorf("resolveCSSVariables(%q) = %q, %v; want %q, true", separated, got, ok, "é blue")
	}
	if refs := cssCustomPropertyReferences(separated); len(refs) != 1 || refs[0] != "--theme" {
		t.Errorf("cssCustomPropertyReferences(%q) = %#v; want [--theme]", separated, refs)
	}
}


func TestCSSVarResolvesEscapedCustomPropertyNames(t *testing.T) {
	custom := map[string]string{
		"--theme":   "teal",
		"--éclair": "purple",
	}
	cases := []struct {
		name, input, want string
	}{
		{name: "hex escape with terminator", input: `var(--\74 heme)`, want: "teal"},
		{name: "hex escape without terminator", input: `var(--\74heme)`, want: "teal"},
		{name: "simple escape", input: `var(--th\65 me)`, want: "teal"},
		{name: "unicode code point", input: `var(--\e9 clair)`, want: "purple"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := resolveCSSVariables(tc.input, custom, nil)
			if !ok || got != tc.want {
				t.Errorf("resolveCSSVariables(%q) = (%q, %v), want (%q, true)", tc.input, got, ok, tc.want)
			}
			refs := cssCustomPropertyReferences(tc.input)
			decoded := "--theme"
			if tc.want == "purple" { decoded = "--éclair" }
			if len(refs) != 1 || refs[0] != decoded {
				t.Errorf("cssCustomPropertyReferences(%q) = %#v, want [%q]", tc.input, refs, decoded)
			}
		})
	}
}

func TestCSSDeclarationsAndVarShareEscapedCustomPropertyNames(t *testing.T) {
	decls := parseCSSDeclarations(`--\74 heme: teal; color: var(--\74 heme)`)
	custom, ok := decls["--theme"]
	if !ok || custom.value != "teal" {
		t.Fatalf("escaped custom property declaration = %#v, present=%v; want --theme: teal", custom, ok)
	}
	got, valid := resolveCSSVariables(decls["color"].value, map[string]string{"--theme": custom.value}, nil)
	if !valid || got != "teal" {
		t.Errorf("escaped var() reference resolved to (%q, %v), want (teal, true)", got, valid)
	}
}


func TestCSSVarBoundaryRecognizesEscapedIdentifierBytes(t *testing.T) {
	custom := map[string]string{"--theme": "blue"}
	cases := []struct {
		name, input, want string
		referenceCount int
	}{
		{name: "escaped punctuation prefix", input: `\?var(--theme)`, want: `\?var(--theme)`, referenceCount: 0},
		{name: "whitespace after escaped punctuation", input: `\? var(--theme)`, want: `\? blue`, referenceCount: 1},
		{name: "even backslash parity", input: `\\?var(--theme)`, want: `\\?blue`, referenceCount: 1},
		{name: "odd backslash parity", input: `\\\?var(--theme)`, want: `\\\?var(--theme)`, referenceCount: 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := resolveCSSVariables(tc.input, custom, nil)
			if !ok || got != tc.want {
				t.Errorf("resolveCSSVariables(%q) = (%q, %v), want (%q, true)", tc.input, got, ok, tc.want)
			}
			refs := cssCustomPropertyReferences(tc.input)
			if len(refs) != tc.referenceCount {
				t.Errorf("cssCustomPropertyReferences(%q) = %#v, want %d references", tc.input, refs, tc.referenceCount)
			}
		})
	}
}


func TestCSSVarRecognizesEscapedFunctionNames(t *testing.T) {
	custom := map[string]string{"--theme": "blue"}
	cases := []struct {
		name, input, want string
		referenceCount int
	}{
		{name: "hex escape inside name", input: `v\61r(--theme)`, want: "blue", referenceCount: 1},
		{name: "escaped first character with terminator", input: `\76 ar(--theme)`, want: "blue", referenceCount: 1},
		{name: "mixed case with escape", input: `V\41R(--theme)`, want: "blue", referenceCount: 1},
		{name: "quoted escaped function", input: `"v\61r(--theme)"`, want: `"v\61r(--theme)"`, referenceCount: 0},
		{name: "escaped identifier prefix", input: `\?v\61r(--theme)`, want: `\?v\61r(--theme)`, referenceCount: 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := resolveCSSVariables(tc.input, custom, nil)
			if !ok || got != tc.want {
				t.Errorf("resolveCSSVariables(%q) = (%q, %v), want (%q, true)", tc.input, got, ok, tc.want)
			}
			refs := cssCustomPropertyReferences(tc.input)
			if len(refs) != tc.referenceCount {
				t.Errorf("cssCustomPropertyReferences(%q) = %#v, want %d references", tc.input, refs, tc.referenceCount)
			}
		})
	}
}


func TestCSSVarFallbackSplitsOnlyTopLevelComma(t *testing.T) {
	cases := []struct {
		name, input, want string
	}{
		{name: "square block comma", input: `var(--missing, [a,b])`, want: `[a,b]`},
		{name: "curly block comma", input: `var(--missing, {a,b})`, want: `{a,b}`},
		{name: "nested function comma", input: `var(--missing, rgb(1, 2, 3))`, want: `rgb(1, 2, 3)`},
		{name: "quoted comma", input: `var(--missing, "a,b")`, want: `"a,b"`},
		{name: "escaped comma", input: `var(--missing, a\,b)`, want: `a\,b`},
		{name: "nested blocks and function", input: `var(--missing, {items: [a,b], color: rgb(1,2,3)})`, want: `{items: [a,b], color: rgb(1,2,3)}`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := resolveCSSVariables(tc.input, nil, nil)
			if !ok || got != tc.want {
				t.Errorf("resolveCSSVariables(%q) = (%q, %v), want (%q, true)", tc.input, got, ok, tc.want)
			}
		})
	}
}

func TestCSSVarFallbackDependencyScannerFindsNestedReferences(t *testing.T) {
	input := `var(--missing, {items: [var(--nested, blue), green]})`
	refs := cssCustomPropertyReferences(input)
	want := []string{"--missing", "--nested"}
	if !reflect.DeepEqual(refs, want) {
		t.Errorf("cssCustomPropertyReferences(%q) = %#v, want %#v", input, refs, want)
	}
}


func TestCSSCustomPropertyCyclesInvalidateInternalFallbacks(t *testing.T) {
	cases := []struct {
		name string
		custom map[string]string
		input string
		want string
		wantOK bool
	}{
		{
			name: "two node cycle uses external fallback",
			custom: map[string]string{
				"--a": "var(--b, blue)",
				"--b": "var(--a, green)",
			},
			input: "var(--a, red)", want: "red", wantOK: true,
		},
		{
			name: "three node cycle uses external fallback",
			custom: map[string]string{
				"--a": "var(--b, blue)",
				"--b": "var(--c, green)",
				"--c": "var(--a, yellow)",
			},
			input: "var(--a, black)", want: "black", wantOK: true,
		},
		{
			name: "cycle without external fallback is invalid",
			custom: map[string]string{
				"--a": "var(--b, blue)",
				"--b": "var(--a, green)",
			},
			input: "var(--a)", want: "", wantOK: false,
		},
		{
			name: "ordinary missing reference still uses fallback",
			custom: map[string]string{"--a": "var(--missing, blue)"},
			input: "var(--a, red)", want: "blue", wantOK: true,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := resolveCSSVariables(tc.input, tc.custom, nil)
			if got != tc.want || ok != tc.wantOK {
				t.Errorf("resolveCSSVariables(%q) = (%q, %v), want (%q, %v)", tc.input, got, ok, tc.want, tc.wantOK)
			}
		})
	}
}


func TestCSSVarFunctionBoundariesRespectSimpleBlocks(t *testing.T) {
	custom := map[string]string{"--theme": "blue"}
	cases := []struct {
		name string
		input string
		want string
	}{
		{name: "right parenthesis in square block", input: "var(--missing, [token )])", want: "[token )]"},
		{name: "right parenthesis in curly block", input: "var(--missing, {token )})", want: "{token )}"},
		{name: "nested square and curly blocks", input: "var(--missing, [{token )}])", want: "[{token )}]"},
		{name: "nested function inside square block", input: "var(--missing, [calc(1 + 2)])", want: "[calc(1 + 2)]"},
		{name: "quoted right parenthesis in block", input: "var(--missing, [\"token )\"])", want: "[\"token )\"]"},
		{name: "escaped right parenthesis in block", input: "var(--missing, [token \\)])", want: "[token \\)]"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := resolveCSSVariables(tc.input, custom, nil)
			if !ok || got != tc.want {
				t.Errorf("resolveCSSVariables(%q) = (%q, %v), want (%q, true)", tc.input, got, ok, tc.want)
			}
		})
	}
}

func TestCSSCustomPropertyReferencesRespectSimpleBlockBoundaries(t *testing.T) {
	input := "var(--missing, [token ) var(--theme)])"
	got := cssCustomPropertyReferences(input)
	want := []string{"--missing", "--theme"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("cssCustomPropertyReferences(%q) = %#v, want %#v", input, got, want)
	}
}


func TestCSSFunctionEndRequiresMatchingDelimiterTypes(t *testing.T) {
	cases := []struct {
		name string
		source string
		want int
	}{
		{name: "valid mixed nesting", source: `([{}])tail`, want: 5},
		{name: "right parenthesis inside square block", source: `([)] )`, want: 5},
		{name: "mismatched square closer does not close curly block", source: `([{]})`, want: -1},
		{name: "right parenthesis inside square block before matching close", source: `([)])`, want: 4},
		{name: "quoted delimiters", source: `("(])")`, want: 6},
		{name: "escaped delimiters", source: `(\])`, want: 3},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := findCSSFunctionEnd(tc.source, 0)
			if got != tc.want {
				t.Errorf("findCSSFunctionEnd(%q, 0) = %d, want %d", tc.source, got, tc.want)
			}
		})
	}
}

func TestCSSVarPreservesRightParenthesisInsideSquareBlock(t *testing.T) {
	input := "var(--missing, [token )])"
	got, ok := resolveCSSVariables(input, map[string]string{}, nil)
	if !ok || got != "[token )]" {
		t.Errorf("resolveCSSVariables(%q) = (%q, %v), want (%q, true)", input, got, ok, "[token )]")
	}
}


func TestCSSFunctionEndRejectsUnescapedStringNewlines(t *testing.T) {
	for _, newline := range []string{"\n", "\r", "\f"} {
		t.Run(fmt.Sprintf("newline_%02x", newline[0]), func(t *testing.T) {
			input := "var(\"before" + newline + "after\")"
			if got := findCSSFunctionEnd(input, 3); got != -1 {
				t.Errorf("findCSSFunctionEnd(%q, 3) = %d; want -1 for an unescaped newline in a string", input, got)
			}
		})
	}
}

func TestCSSFunctionEndAcceptsEscapedStringLineContinuations(t *testing.T) {
	for _, newline := range []string{"\n", "\r\n"} {
		t.Run(fmt.Sprintf("continuation_%d", len(newline)), func(t *testing.T) {
			input := "var(\"before\\" + newline + "after\")"
			want := len(input) - 1
			if got := findCSSFunctionEnd(input, 3); got != want {
				t.Errorf("findCSSFunctionEnd(%q, 3) = %d; want %d", input, got, want)
			}
		})
	}
}


func TestCSSVarFallbackSplittingRequiresMatchingNestedDelimiters(t *testing.T) {
	input := `([a)],b), green`
	name, fallback, ok := splitCSSVarArguments(input)
	if !ok || name != `([a)],b)` || fallback != "green" {
		t.Errorf("splitCSSVarArguments(%q) = (%q, %q, %v), want (%q, %q, true)", input, name, fallback, ok, `([a)],b)`, "green")
	}
}

func TestCSSVarFallbackSplittingIgnoresMismatchedClosers(t *testing.T) {
	input := `([a),b]), green`
	name, fallback, ok := splitCSSVarArguments(input)
	if !ok || name != `([a),b])` || fallback != "green" {
		t.Errorf("splitCSSVarArguments(%q) = (%q, %q, %v), want (%q, %q, true)", input, name, fallback, ok, `([a),b])`, "green")
	}
}


func TestCSSWhitespaceSplittingRequiresMatchingNestedDelimiters(t *testing.T) {
	input := `alpha ([a)] beta) gamma`
	got := splitCSSWhitespace(input)
	want := []string{`alpha`, `([a)] beta)`, `gamma`}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("splitCSSWhitespace(%q) = %#v, want %#v", input, got, want)
	}
}

func TestCSSWhitespaceSplittingKeepsWhitespaceInMixedBlocks(t *testing.T) {
	input := `alpha {items: [one two], color: rgb(1 2 3)} omega`
	got := splitCSSWhitespace(input)
	want := []string{`alpha`, `{items: [one two], color: rgb(1 2 3)}`, `omega`}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("splitCSSWhitespace(%q) = %#v, want %#v", input, got, want)
	}
}


func TestCSSImportantSuffixRequiresMatchingNestedDelimiters(t *testing.T) {
	input := `red ([x)] !important`
	if got := findCSSImportantSuffix(input); got != -1 {
		t.Errorf("findCSSImportantSuffix(%q) = %d; want -1 while an outer block remains open", input, got)
	}
}

func TestCSSDeclarationColonRequiresMatchingNestedDelimiters(t *testing.T) {
	input := `value ([x)]: nested`
	if got := findCSSDeclarationColon(input); got != -1 {
		t.Errorf("findCSSDeclarationColon(%q) = %d; want -1 while an outer block remains open", input, got)
	}
}

func TestCSSDeclarationColonSkipsCommentsAndQuotedColons(t *testing.T) {
	input := `color /* : ignored */: "https://example.test:8443"`
	want := strings.Index(input, "*/") + 2
	if got := findCSSDeclarationColon(input); got != want {
		t.Errorf("findCSSDeclarationColon(%q) = %d, want %d", input, got, want)
	}
}


func TestCSSSplitKeepsDelimiterNestedUntilMatchingCloser(t *testing.T) {
	input := `one ([a)],two),three`
	got := splitCSS(input, ',')
	want := []string{`one ([a)],two)`, "three"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("splitCSS(%q, ',') = %#v, want %#v", input, got, want)
	}
}

func TestCSSSplitRecoversAfterUnclosedComponentWithCrossedClosers(t *testing.T) {
	input := `bad: ([x)]; color: [a)]]; next: yes`
	got := splitCSS(input, ';')
	want := []string{`bad: ([x)]`, `color: [a)]]`, `next: yes`}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("splitCSS(%q, ';') = %#v, want %#v", input, got, want)
	}
}


func TestCSSelectorTokenizerRequiresMatchingNestedDelimiters(t *testing.T) {
	valid := `:not([data-kind="a b"]) > span`
	got, ok := tokenizeCSSSelector(valid)
	want := []string{`:not([data-kind="a b"])`, ">", "span"}
	if !ok || !reflect.DeepEqual(got, want) {
		t.Errorf("tokenizeCSSSelector(%q) = (%#v, %v), want (%#v, true)", valid, got, ok, want)
	}

	for _, malformed := range []string{
		`:not([data-x)] )`,
			`:not([data-x) ])`,
			`div[data-x) > span`,
	} {
		if tokens, valid := tokenizeCSSSelector(malformed); valid {
			t.Errorf("tokenizeCSSSelector(%q) = %#v, true; want malformed delimiter rejection", malformed, tokens)
		}
	}
}

func TestCSSelectorTokenizerPreservesEscapedAndQuotedDelimiters(t *testing.T) {
	input := `:not([data-kind="a ) b"]) > .item\+label`
	got, ok := tokenizeCSSSelector(input)
	want := []string{`:not([data-kind="a ) b"])`, ">", `.item\+label`}
	if !ok || !reflect.DeepEqual(got, want) {
		t.Errorf("tokenizeCSSSelector(%q) = (%#v, %v), want (%#v, true)", input, got, ok, want)
	}
}


func TestCSSNthOfArgumentRequiresMatchingNestedDelimiters(t *testing.T) {
	valid := `2n of :is([data-kind=")"], .active)`
	formula, selectors, hasOf, ok := splitCSSNthOfArgument(valid)
	if !ok || !hasOf || formula != "2n" || selectors != `:is([data-kind=")"], .active)` {
		t.Errorf("splitCSSNthOfArgument(%q) = (%q, %q, %v, %v)", valid, formula, selectors, hasOf, ok)
	}

	for _, malformed := range []string{
		`2n :is([data-x)] of .active`,
			`2n :is(.active] of .active`,
			`2n [data-x="unterminated of .active`,
		} {
			if formula, selectors, hasOf, ok := splitCSSNthOfArgument(malformed); ok {
				t.Errorf("splitCSSNthOfArgument(%q) = (%q, %q, %v, true); want malformed formula-prefix nesting rejection", malformed, formula, selectors, hasOf)
			}
		}
}


func TestContainsCSSHasPseudoIgnoresCommentsAndEscapedColons(t *testing.T) {
	for _, source := range []string{
		"/* :has(.hidden) */ .card",
		".card /* :has(.hidden) */ > .item",
		".card\\:has(.escaped)",
		"[data-note=\":has(.quoted)\"]",
	} {
		if containsCSSHasPseudo(source) {
			t.Errorf("containsCSSHasPseudo(%q) = true, want false", source)
		}
	}
}

func TestContainsCSSHasPseudoFindsNestedPseudoOutsideAttributes(t *testing.T) {
	for _, source := range []string{
			`:is(:has(.nested))`,
				`:not([data-note=") :has(.quoted)"], :has(.nested))`,
	} {
		if !containsCSSHasPseudo(source) {
			t.Errorf("containsCSSHasPseudo(%q) = false, want true", source)
		}
	}
}


func TestCSSAttributeSelectorEndRejectsUnescapedStringNewlines(t *testing.T) {
	for _, newline := range []string{"\n", "\r", "\f"} {
		source := "[data-x=\"bad" + newline + "still\"]"
		if end := findCSSAttributeSelectorEnd(source, 0); end != -1 {
			t.Errorf("findCSSAttributeSelectorEnd(%q) = %d, want -1", source, end)
		}
	}
}

func TestCSSAttributeSelectorEndAllowsEscapedStringNewline(t *testing.T) {
	source := "[data-x=\"good\\" + "\n" + "continued\"]"
	if end := findCSSAttributeSelectorEnd(source, 0); end != len(source)-1 {
		t.Errorf("findCSSAttributeSelectorEnd(%q) = %d, want %d", source, end, len(source)-1)
	}
}


// Stage 184 regressions exercise both delimiter ownership and legacy recovery.
func TestFindCSSBlockEndRequiresMatchingNestedDelimiters(t *testing.T) {
	source := `p { content: fn([x}]); color: red } span { color: blue }`
	open := strings.IndexByte(source, '{')
	want := strings.Index(source, "} span") 
	if got := findCSSBlockEnd(source, open); got != want {
		t.Fatalf("findCSSBlockEnd() = %d, want matching outer brace at %d", got, want)
	}
}

func TestParseCSSBlockScannerRecoversAfterMismatchedNestedCloser(t *testing.T) {
	rules := parseCSS(`p { content: fn([x}]); color: red } span { color: blue }`, 0)
	if len(rules) != 2 {
		t.Fatalf("parseCSS returned %d rules, want 2", len(rules))
	}
	if got := rules[0].declarations["color"].value; got != "red" {
		t.Errorf("first rule color = %q, want red", got)
	}
	if got := rules[1].declarations["color"].value; got != "blue" {
		t.Errorf("second rule color = %q, want blue", got)
	}
}

func TestFindCSSBlockEndKeepsNestedBracesInsideFunctions(t *testing.T) {
	source := `p { content: fn({ nested: "}" }); color: red }`
	open := strings.IndexByte(source, '{')
	want := strings.LastIndexByte(source, '}')
	if got := findCSSBlockEnd(source, open); got != want {
		t.Fatalf("findCSSBlockEnd() = %d, want outer closing brace at %d", got, want)
	}
}


func TestFindCSSBlockEndRecoversAtUnclosedFunctionDeclarationBoundary(t *testing.T) {
	source := `p { color: fn(broken; overflow: hidden; } span { color: blue }`
	open := strings.IndexByte(source, '{')
	want := strings.Index(source, "} span")
	if got := findCSSBlockEnd(source, open); got != want {
		t.Fatalf("findCSSBlockEnd() = %d, want recovered outer brace at %d", got, want)
	}
}

func TestParseCSSBlockEndPreservesMalformedFunctionRecovery(t *testing.T) {
	rules := parseCSS(`p { color: fn(broken; overflow: hidden; } span { color: blue }`, 0)
	if len(rules) != 2 {
		t.Fatalf("parseCSS returned %d rules, want 2", len(rules))
	}
	if got := rules[0].declarations["overflow"].value; got != "hidden" {
		t.Errorf("recovered overflow = %q, want hidden", got)
	}
	if got := rules[1].declarations["color"].value; got != "blue" {
		t.Errorf("following rule color = %q, want blue", got)
	}
}


func TestLooksLikeCSSDeclarationStopsAtRuleBoundaries(t *testing.T) {
	if !looksLikeCSSDeclaration(" overflow: hidden; }") {
		t.Fatal("valid declaration prefix should be recognized")
	}
	for _, source := range []string{
		"} .parent { margin-top: 10px;",
		"{ color: red;",
		"; color: red;",
	} {
		if looksLikeCSSDeclaration(source) {
			t.Errorf("looksLikeCSSDeclaration(%q) = true, want false", source)
		}
	}
}


func TestParseCSSRecoversOuterRuleAfterUnclosedFunctionWithoutDeclaration(t *testing.T) {
	source := `p { color: fn(broken; } span { color: blue }`
	rules := parseCSS(source, 0)
	if len(rules) != 1 {
		t.Fatalf("parseCSS returned %d rules, want only the following valid rule", len(rules))
	}
	if got := strings.Join(rules[0].selectors[0].parts, " "); got != "span" {
		t.Fatalf("following selector = %q, want span", got)
	}
	if got := rules[0].declarations["color"].value; got != "blue" {
		t.Fatalf("following rule color = %q, want blue", got)
	}
}

func TestFindCSSBlockEndKeepsLaterMatchingNestedClosers(t *testing.T) {
	source := `p { content: fn([x}]); color: red } span { color: blue }`
	open := strings.IndexByte(source, '{')
	want := strings.Index(source, "} span")
	if got := findCSSBlockEnd(source, open); got != want {
		t.Fatalf("findCSSBlockEnd() = %d, want outer brace at %d", got, want)
	}
}


func TestFindCSSBlockStartSkipsBracesInsideNestedComponents(t *testing.T) {
	for _, source := range []string{
		`:is(.card{ignored}) { color: red }`,
		`[data-x={ignored}] { color: red }`,
		`:is([data-x="{ignored}"]) { color: red }`,
	} {
		want := strings.Index(source, "{ color")
		if got := findCSSBlockStart(source); got != want {
			t.Errorf("findCSSBlockStart(%q) = %d, want %d", source, got, want)
		}
	}
}

func TestFindCSSBlockStartRequiresMatchingNestedClosers(t *testing.T) {
	source := `:is([data-x={ignored})] { color: red }`
	if got := findCSSBlockStart(source); got != -1 {
		t.Fatalf("findCSSBlockStart() = %d, want -1 for crossed nested delimiters", got)
	}
}


func TestParseCSSSkipsMalformedNestedAtRuleAndRecoversFollowingRule(t *testing.T) {
	source := `@media screen { p { color: fn([broken } span { color: blue; }`
	rules := parseCSS(source, 0)
	if len(rules) != 1 {
		t.Fatalf("parseCSS returned %d rules, want the following top-level rule only", len(rules))
	}
	if got := strings.Join(rules[0].selectors[0].parts, " "); got != "span" {
		t.Fatalf("following selector = %q, want span", got)
	}
	if got := rules[0].declarations["color"].value; got != "blue" {
		t.Fatalf("following rule color = %q, want blue", got)
	}
}

func TestParseCSSSkipsNestedAtRuleWithCommentedDelimiters(t *testing.T) {
	source := `@supports (display: grid) { /* } ] ) { */ p { color: red; } } span { color: blue; }`
	rules := parseCSS(source, 0)
	if len(rules) != 1 {
		t.Fatalf("parseCSS returned %d rules, want only the top-level span rule", len(rules))
	}
	if got := strings.Join(rules[0].selectors[0].parts, " "); got != "span" {
		t.Fatalf("retained selector = %q, want span", got)
	}
}


func TestParseCSSDoesNotUseFollowingRuleCloserForMalformedFunctionRecovery(t *testing.T) {
	source := `p { color: fn(broken; } span { transform: rotate(1deg); color: blue; }`
	rules := parseCSS(source, 0)
	if len(rules) != 1 {
		t.Fatalf("parseCSS returned %d rules, want only the following valid rule", len(rules))
	}
	if got := strings.Join(rules[0].selectors[0].parts, " "); got != "span" {
		t.Fatalf("following selector = %q, want span", got)
	}
	if got := rules[0].declarations["color"].value; got != "blue" {
		t.Fatalf("following rule color = %q, want blue", got)
	}
}


func TestSplitCSSRecoversAfterUnclosedComponentsOutsideCurlyBlocks(t *testing.T) {
	tests := []struct {
		name  string
		input string
		first string
	}{
		{
			name:  "unclosed-parenthesis",
			input: "color: fn(broken; background: red",
			first: "color: fn(broken",
		},
		{
			name:  "unclosed-bracket",
			input: "color: [broken; background: red",
			first: "color: [broken",
		},
		{
			name:  "crossed-nested-delimiters",
			input: "color: fn([broken); background: red",
			first: "color: fn([broken)",
		},
		{
			name:  "recover-after-nested-curly-block",
			input: "color: fn({label: one; next: two}; background: red",
			first: "color: fn({label: one; next: two}",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			parts := splitCSS(tt.input, ';')
			if len(parts) != 2 {
				t.Fatalf("splitCSS() returned %d parts, want 2: %#v", len(parts), parts)
			}
			if parts[0] != tt.first {
				t.Errorf("first part = %q, want %q", parts[0], tt.first)
			}
			if parts[1] != "background: red" {
				t.Errorf("second part = %q, want %q", parts[1], "background: red")
			}
		})
	}
}

func TestSplitCSSPreservesSemicolonsInsideBalancedCurlyComponentValues(t *testing.T) {
	input := "content: fn({label: one; next: two}); background: red"
	parts := splitCSS(input, ';')
	if len(parts) != 2 {
		t.Fatalf("splitCSS() returned %d parts, want 2: %#v", len(parts), parts)
	}
	if parts[0] != "content: fn({label: one; next: two})" {
		t.Errorf("first part = %q, want complete curly component value", parts[0])
	}
	if parts[1] != "background: red" {
		t.Errorf("second part = %q, want %q", parts[1], "background: red")
	}
}


func TestLooksLikeCSSDeclarationSkipsLeadingComments(t *testing.T) {
	for _, source := range []string{
		" /* note: not a declaration */ background: red",
		"/* first: comment */ /* second: comment */ color: blue",
	} {
		if !looksLikeCSSDeclaration(source) {
			t.Errorf("looksLikeCSSDeclaration(%q) = false, want true", source)
		}
	}
	for _, source := range []string{
		"/* unterminated: comment",
		"/* comment */ }",
		"/* comment */ ; color: red",
	} {
		if looksLikeCSSDeclaration(source) {
			t.Errorf("looksLikeCSSDeclaration(%q) = true, want false", source)
		}
	}
}

func TestSplitCSSRecoversAfterUnclosedComponentWithLeadingComment(t *testing.T) {
	input := "color: fn(broken; /* note: this colon is ignored */ background: red"
	parts := splitCSS(input, ';')
	if len(parts) != 2 {
		t.Fatalf("splitCSS() returned %d parts, want 2: %#v", len(parts), parts)
	}
	if parts[0] != "color: fn(broken" {
		t.Errorf("first part = %q, want malformed declaration prefix", parts[0])
	}
	if parts[1] != "/* note: this colon is ignored */ background: red" {
		t.Errorf("second part = %q, want comment-prefixed declaration", parts[1])
	}
}


func TestLooksLikeCSSDeclarationSkipsInlineComments(t *testing.T) {
	tests := []struct {
		source string
		want   bool
	}{
		{"back/**/ground: red", true},
		{"background /* note: colon is ignored */ : red", true},
		{" /* leading: comment */ color: blue", true},
		{"background /* unterminated: comment", false},
		{"/* unterminated comment: background: red", false},
		{"} /* comment */ color: red", false},
	}
	for _, tt := range tests {
		if got := looksLikeCSSDeclaration(tt.source); got != tt.want {
			t.Errorf("looksLikeCSSDeclaration(%q) = %v, want %v", tt.source, got, tt.want)
		}
	}
}

func TestSplitCSSRecoversAfterUnclosedComponentWithInlinePropertyComment(t *testing.T) {
	for _, declaration := range []string{
		"back/**/ground: red",
		"background /* note: ignored colon */ : red",
	} {
		input := "color: fn(broken; " + declaration
		parts := splitCSS(input, ';')
		if len(parts) != 2 {
			t.Fatalf("splitCSS(%q) returned %d parts, want 2: %#v", input, len(parts), parts)
		}
		if parts[1] != declaration {
			t.Errorf("recovered declaration = %q, want %q", parts[1], declaration)
		}
	}
}


func TestFindCSSDeclarationColonRespectsLexicalBoundaries(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  int
	}{
		{"comment-colon", "color /* note: ignored */: red", strings.Index("color /* note: ignored */: red", ": red")},
		{"string-colon", `color: fn("a:b")`, strings.Index(`color: fn("a:b")`, ": fn")},
		{"nested-colon", "color: fn(data:value)", strings.Index("color: fn(data:value)", ": fn")},
		{"escaped-colon", `foo\:bar: red`, strings.LastIndex(`foo\:bar: red`, ": red")},
		{"balanced-curly", "--payload: {a:b;c:d}", strings.Index("--payload: {a:b;c:d}", ": ")},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := findCSSDeclarationColon(tt.input); got != tt.want {
				t.Errorf("findCSSDeclarationColon(%q) = %d, want %d", tt.input, got, tt.want)
			}
		})
	}
}

func TestFindCSSDeclarationColonRejectsMalformedClosingDelimiters(t *testing.T) {
	for _, input := range []string{
		"color]: red",
		"color): red",
		"color}: red",
		"color([broken}: red",
		"color({broken]: red",
	} {
		if got := findCSSDeclarationColon(input); got != -1 {
			t.Errorf("findCSSDeclarationColon(%q) = %d, want -1", input, got)
		}
	}
}

func TestParseCSSDeclarationsSkipsMalformedPropertyPrefix(t *testing.T) {
	got := parseCSSDeclarations("color]: red; background: blue")
	if _, ok := got["color"]; ok {
		t.Fatal("malformed property prefix unexpectedly produced color declaration")
	}
}

func TestValidCSSDeclarationValueRejectsDanglingEscapes(t *testing.T) {
	for _, value := range []string{
		`red\`,
		`url(image\`,
		`var(--token, value)\`,
	} {
		if validCSSDeclarationValue(value) {
			t.Errorf("validCSSDeclarationValue(%q) = true, want false", value)
		}
	}
	for _, value := range []string{
		`red`,
		`url(image)`,
		`content: "quoted: value"`,
		`name\31 value`,
	} {
		if !validCSSDeclarationValue(value) {
			t.Errorf("validCSSDeclarationValue(%q) = false, want true", value)
		}
	}
}

func TestParseCSSDeclarationsRejectsDanglingValueEscapes(t *testing.T) {
	got := parseCSSDeclarations("color: red\\")
	if _, ok := got["color"]; ok {
		t.Fatal("declaration with dangling escape unexpectedly survived")
	}
}


func TestParseCSSDeclarationsRejectsStructurallyMalformedValues(t *testing.T) {
	for _, input := range []string{
		"color: fn([broken});",
		"color: fn(broken;",
		"color: url(image\\",
		"color: red\\",
		"color: [one};",
		"color: (one];",
	} {
		if got := parseCSSDeclarations(input); len(got) != 0 {
			t.Errorf("parseCSSDeclarations(%q) = %#v, want no declarations", input, got)
		}
	}
	for _, input := range []string{
		"color: fn([one]);",
		"--payload: url(image);",
		"color: red; background: blue",
		"content: \"a;b:c\";",
	} {
		if got := parseCSSDeclarations(input); len(got) == 0 {
			t.Errorf("parseCSSDeclarations(%q) returned no declarations", input)
		}
	}
}

func FuzzCSSDeclarationStructuralInvariants(f *testing.F) {
	for _, seed := range []string{
		"color: red; width: calc(100% - 2px)",
		"color: fn([broken}); background: blue",
		"color: fn(broken; background: blue",
		"color: url(image\\",
		"color: red\\",
		"color: [one}; background: blue",
		"color: (one]; background: blue",
		"content: \"a;b:c\"; display: block",
		"/* unterminated comment: color: red",
		"back/**/ground: red; color: blue",
		string([]byte{0xff, 0xfe, ':', ' ', 'x', ';', 'c', 'o', 'l', 'o', 'r', ':', ' ', 'r', 'e', 'd'}),
	} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, source string) {
		if len(source) > 8192 {
			t.Skip()
		}
		first := parseCSSDeclarations(source)
		second := parseCSSDeclarations(source)
		if !reflect.DeepEqual(first, second) {
			t.Fatalf("declaration parser is nondeterministic: first=%#v second=%#v", first, second)
		}
		for property, declaration := range first {
			if !validCSSPropertyName(property) {
				t.Errorf("parser emitted invalid property %q from %q", property, source)
			}
			if declaration.value == "" {
				t.Errorf("parser emitted empty value for %q from %q", property, source)
			}
			if !validCSSDeclarationValue(declaration.value) {
				t.Errorf("parser emitted structurally invalid value %q for %q from %q", declaration.value, property, source)
			}
		}
	})
}


func TestStripCSSCommentsPreservesEscapeAndStringBoundaries(t *testing.T) {
	tests := []struct {
		name, input, want string
	}{
		{"escaped slash is not a comment opener", `\/*literal*/`, `\/*literal*/`},
		{"comment-like text after escaped quote remains in string", `"value\"/*literal*/"; color: red`, `"value\"/*literal*/"; color: red`},
		{"comment inside quoted string", `content: "a/*literal*/b"`, `content: "a/*literal*/b"`},
		{"comment joins identifier bytes", `back/**/ground: red`, `background: red`},
		{"comment can synthesize delimiter", `//**/*`, `/*`},
		{"unterminated comment consumes suffix", `color: red; /* unterminated`, `color: red; `},
		{"malformed string newline resumes comment scan", "content: 'broken\n/*removed*/ color: red", "content: 'broken\n color: red"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := stripCSSComments(tt.input); got != tt.want {
				t.Errorf("stripCSSComments(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}

func TestCSSCommentRemovalSinglePassMatchesInlineAndStylesheetDeclarations(t *testing.T) {
	const value = `--joined: //**/*;`
	inline := ParseInlineStyle(value)
	if got := inline["--joined"]; got != `/*;` {
		t.Fatalf("inline custom property = %q, want %q", got, `/*;`)
	}
	rules := parseCSS("#target { "+value+" }", 0)
	if len(rules) != 1 {
		t.Fatalf("parseCSS returned %d rules, want 1", len(rules))
	}
	if got := rules[0].declarations["--joined"].value; got != `/*;` {
		t.Errorf("stylesheet custom property = %q, want %q", got, `/*;`)
	}
}

func FuzzCSSCommentRemovalLexicalBoundaries(f *testing.F) {
	for _, seed := range []string{
		`a/*comment*/b`,
		`"/* quoted comment */"`,
		`"escaped quote: \\" /* comment */; color: red`,
		`\/* escaped slash opener */`,
		`//**/*`,
		`back/**/ground: red`,
		`color: red; /* unterminated`,
		"content: 'broken\n/*comment*/ color: red",
		"content: \"broken\r/*comment*/ color: red",
		`url(foo\/*not-comment*/bar)`,
	} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, input string) {
		if len(input) > 4096 {
			t.Skip()
		}
		first := stripCSSComments(input)
		second := stripCSSComments(input)
		if first != second {
			t.Fatalf("comment removal is nondeterministic: %q != %q", first, second)
		}
		if len(first) > len(input) {
			t.Fatalf("comment removal expanded input: %d > %d", len(first), len(input))
		}
		// A second pass is intentionally not required to be idempotent:
		// deleting comments can synthesize a new comment opener.
	})
}


func TestParseCSSRuleScannerRecoversIndependentRulesAfterMalformedBlocks(t *testing.T) {
	tests := []struct {
		name, source, wantSelector string
	}{
		{
			name: "malformed nested function",
			source: `p { color: fn([broken } span { color: blue; }`,
			wantSelector: "span",
		},
		{
			name: "malformed nested at-rule before following rule",
			source: `@media screen { p { color: fn([broken } span { color: blue; }`,
			wantSelector: "span",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rules := parseCSS(tt.source, 0)
			if len(rules) != 1 {
				t.Fatalf("parseCSS returned %d rules, want one independent following rule: %#v", len(rules), rules)
			}
			if len(rules[0].selectors) == 0 || len(rules[0].selectors[0].parts) == 0 {
				t.Fatalf("recovered rule has no selector: %#v", rules[0])
			}
			if got := strings.Join(rules[0].selectors[0].parts, " "); got != tt.wantSelector {
				t.Errorf("recovered selector = %q, want %q", got, tt.wantSelector)
			}
			if got := rules[0].declarations["color"].value; got != "blue" {
				t.Errorf("recovered color = %q, want blue", got)
			}
		})
	}
}

func FuzzCSSRuleBlockScannerInvariants(f *testing.F) {
	for _, seed := range []string{
		`p { color: red; } span { color: blue; }`,
		`@media screen { p { color: red; } } span { color: blue; }`,
		`p { color: fn([broken } span { color: blue; }`,
		`@media screen { p { color: fn([broken } span { color: blue; }`,
		"p { content: 'unterminated\ncolor: red; } span { color: blue; }",
		`:is([data-x={ignored})] { color: red; }`,
		`p { content: fn({ nested: "}" }); color: red; }`,
		`p { color: fn(broken; overflow: hidden; } span { color: blue; }`,
		`p { --custom: //**/*; } span { color: blue; }`,
		`p { color: url(image\\; } span { color: blue; }`,
	} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, source string) {
		if len(source) > 8192 {
			t.Skip()
		}
		first := parseCSS(source, 0)
		second := parseCSS(source, 0)
		if !reflect.DeepEqual(first, second) {
			t.Fatalf("stylesheet parsing is nondeterministic: first=%#v second=%#v", first, second)
		}
		for ruleIndex, rule := range first {
			if len(rule.selectors) == 0 {
				t.Errorf("rule %d has no selectors from %q", ruleIndex, source)
			}
			for selectorIndex, selector := range rule.selectors {
				if len(selector.parts) == 0 {
					t.Errorf("rule %d selector %d is empty from %q", ruleIndex, selectorIndex, source)
				}
			}
			for property, declaration := range rule.declarations {
				if !validCSSPropertyName(property) {
					t.Errorf("rule %d emitted invalid property %q from %q", ruleIndex, property, source)
				}
				if declaration.value == "" || !validCSSDeclarationValue(declaration.value) {
					t.Errorf("rule %d emitted invalid value %q for %q from %q", ruleIndex, declaration.value, property, source)
				}
			}
		}
	})
}


// FuzzCSSSelectorParserRoundTrip checks that selector normalization reaches a
// stable representation after one parse/serialize cycle. This complements the
// determinism target: identical output alone does not prove that reparsing the
// normalized output preserves the same selector structure.
func TestCSSSelectorEscapedCommaRoundTrip(t *testing.T) {
	cases := []struct {
		name string
		source string
		want string
	}{
		{name: "type", source: `a\2C b, [data-value=primary i]`, want: `a\,b`},
		{name: "class", source: `.a\2C b, .other`, want: `.a\,b`},
		{name: "id", source: `#a\2C b, #other`, want: `#a\,b`},
		{name: "has relative selector", source: `:has(> a\2C b), .other`, want: `a\,b`},
		{name: "is functional selector", source: `:is(a\2C b, .other), .outside`, want: `a\,b`},
		{name: "where functional selector", source: `:where(a\2C b, .other), .outside`, want: `a\,b`},
		{name: "not functional selector", source: `:not(a\2C b, .other), .outside`, want: `a\,b`},
		{name: "nested has functional selector", source: `:is(:has(> a\2C b), .other), .outside`, want: `a\,b`},
		{name: "escaped child combinator in type", source: `a\3E b, .other`, want: `a\>`},
		{name: "escaped adjacent combinator in class", source: `.a\2B b, .other`, want: `a\+`},
		{name: "escaped general sibling in ID", source: `#a\7E b, #other`, want: `a\~`},
		{name: "escaped parentheses in class", source: `.a\28 b\29 c, .other`, want: `a\(`},
		{name: "escaped comment opener in ID", source: `#a\2F \2A b, #other`, want: `a\/`},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			selectors := parseSelectorList(tt.source)
			if len(selectors) != 2 {
				t.Fatalf("parseSelectorList returned %d selectors, want 2", len(selectors))
			}
			first := serializeCSSSelectorList(selectors)
			if !strings.Contains(first, tt.want) {
				t.Fatalf("serialized selector %q lost escaped identifier boundary %q", first, tt.want)
			}
			second := serializeCSSSelectorList(parseSelectorList(first))
			if second != first {
				t.Fatalf("selector round trip = %q, want stable %q", second, first)
			}
		})
	}
}
func TestCSSSelectorEscapedStructuralIdentifiersMatchDOM(t *testing.T) {
	doc, err := parseDocument(strings.NewReader("<html><body><p id=\"a&gt;b\" class=\"child&gt;item\">child</p><p id=\"a+b\" class=\"adjacent+item\">adjacent</p><p id=\"a~b\" class=\"general~item\">general</p><p id=\"a(b)c\" class=\"paren(item)\">parentheses</p><p id=\"a/*b\" class=\"comment/*item\">comment</p><p id=\"a*b\" class=\"star*item\">star</p></body></html>"))
	if err != nil { t.Fatal(err) }
	cases := []struct { selector string; wantID string }{
		{selector: "#a\\3E b", wantID: "a>b"},
		{selector: ".child\\3E item", wantID: "a>b"},
		{selector: "#a\\2B b", wantID: "a+b"},
		{selector: ".adjacent\\2B item", wantID: "a+b"},
		{selector: "#a\\7E b", wantID: "a~b"},
		{selector: ".general\\7E item", wantID: "a~b"},
		{selector: "#a\\28 b\\29 c", wantID: "a(b)c"},
		{selector: ".paren\\28 item\\29", wantID: "a(b)c"},
		{selector: "#a\\2F \\2A b", wantID: "a/*b"},
		{selector: ".comment\\2F \\2A item", wantID: "a/*b"},
		{selector: "#a\\2A b", wantID: "a*b"},
		{selector: ".star\\2A item", wantID: "a*b"},
	}
	for _, tc := range cases {
		t.Run(tc.selector, func(t *testing.T) {
			selectors := parseSelectorList(tc.selector)
			if len(selectors) != 1 { t.Fatalf("parseSelectorList returned %d selectors, want 1", len(selectors)) }
			normalized := serializeCSSSelectorList(selectors)
			for _, query := range []string{tc.selector, normalized} {
				got := findCSSMatch(doc.root, query)
				if got == nil || attribute(got, "id") != tc.wantID {
					t.Errorf("findCSSMatch(%q) = %#v, want id %q (normalized %q)", query, got, tc.wantID, normalized)
				}
			}
		})
	}
}

func TestCSSSelectorEscapedStructuralIdentifierSpecificity(t *testing.T) {
	doc, err := parseDocument(strings.NewReader("<html><body><style>.child\\3E item { color: blue; } #a\\3E b { color: red; } #a\\3E b { outline-color: green; } .child\\3E item { outline-color: orange; }</style><p id=\"a&gt;b\" class=\"child&gt;item\">target</p></body></html>"))
	if err != nil { t.Fatal(err) }
	style, err := doc.ComputedStyle("#a\\3E b")
	if err != nil { t.Fatal(err) }
	if got, _ := style.Get("color"); got != "red" { t.Errorf("escaped ID specificity color = %q, want red", got) }
	if got, _ := style.Get("outline-color"); got != "green" { t.Errorf("escaped ID specificity outline-color = %q, want green", got) }
}
func TestCSSSelectorEscapedIdentifierSpecificityInsideIs(t *testing.T) {
	doc, err := parseDocument(strings.NewReader("<html><body><style>:is(#a\\3E b, .missing) { color: red; } .target { color: blue; }</style><p id=\"a&gt;b\" class=\"target\">target</p></body></html>"))
	if err != nil { t.Fatal(err) }
	style, err := doc.ComputedStyle("#a\\3E b")
	if err != nil { t.Fatal(err) }
	if got, _ := style.Get("color"); got != "red" { t.Errorf("escaped ID specificity inside :is() color = %q, want red", got) }
}
func FuzzCSSSelectorParserRoundTrip(f *testing.F) {
	f.Add(`div:has(> .child\2B item + #a\3E b)`)
	for _, seed := range []string{
		`[data\3D key=value]`,
		`[data\7E key~=value]`,
		`[data\20 name="quoted value" i]`,
		`[data\22 key='quoted']`,
		`[data\5D key=value]`,
		`:i\73 (#target, .missing)`,
		`div:n\6Ft(.missing)`,
		`div:i\73 (:n\6Ft(.missing))`,
		`:is(.a, :where(.b, [data\3D key=value]))`,
		`[title="a,b > c"] > :is(.active, .featured)`,
		`a\2C b, [data-value=primary i]`,
		`a], #valid, :is(.broken`,
		`[title='unterminated]`,
	} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, source string) {
		if len(source) > 1<<16 {
			t.Skip()
		}
		first := serializeCSSSelectorList(parseSelectorList(source))
		second := serializeCSSSelectorList(parseSelectorList(first))
		if first != second {
			t.Fatalf("selector normalization did not reach a fixed point for %q: first=%q second=%q", source, first, second)
		}
	})
}


func TestCSSSelectorEscapedIdentifierSpecificityInNotWhereAndHas(t *testing.T) {
	t.Run(":not() uses escaped ID argument specificity", func(t *testing.T) {
		doc, err := parseDocument(strings.NewReader("<html><body><style>:not(#a\\3E b) { color: red; } .target { color: blue; }</style><p id=\"other\" class=\"target\">target</p></body></html>"))
		if err != nil { t.Fatal(err) }
		style, err := doc.ComputedStyle("#other")
		if err != nil { t.Fatal(err) }
		if got, _ := style.Get("color"); got != "red" { t.Errorf(":not() escaped ID specificity color = %q, want red", got) }
	})

	t.Run(":where() arguments contribute zero specificity", func(t *testing.T) {
		doc, err := parseDocument(strings.NewReader("<html><body><style>:where(#a\\3E b) { color: red; } .target { color: blue; }</style><p id=\"a&gt;b\" class=\"target\">target</p></body></html>"))
		if err != nil { t.Fatal(err) }
		style, err := doc.ComputedStyle("#a\\3E b")
		if err != nil { t.Fatal(err) }
		if got, _ := style.Get("color"); got != "blue" { t.Errorf(":where() escaped ID specificity color = %q, want blue", got) }
	})

	t.Run(":has() uses maximum escaped relative-branch specificity", func(t *testing.T) {
		doc, err := parseDocument(strings.NewReader("<html><body><style>.container:has(> #a\\3E b) { color: red; } .target { color: blue; }</style><div id=\"parent\" class=\"container target\"><p id=\"a&gt;b\"></p></div></body></html>"))
		if err != nil { t.Fatal(err) }
		style, err := doc.ComputedStyle("#parent")
		if err != nil { t.Fatal(err) }
		if got, _ := style.Get("color"); got != "red" { t.Errorf(":has() escaped relative ID specificity color = %q, want red", got) }
	})
}


func TestCSSNthChildOfEscapedIdentifierSpecificity(t *testing.T) {
	doc, err := parseDocument(strings.NewReader("<html><body><style>:nth-child(1 of #a\\3E b) { color: red; } .target { color: blue; }</style><p id=\"a&gt;b\" class=\"target\">target</p><p id=\"other\"></p></body></html>"))
	if err != nil {
		t.Fatal(err)
	}
	style, err := doc.ComputedStyle("#a\\3E b")
	if err != nil {
		t.Fatal(err)
	}
	if got, _ := style.Get("color"); got != "red" {
		t.Errorf(":nth-child(1 of #escaped-id) specificity/matching color = %q, want red", got)
	}
}


func TestCSSNthChildOfNestedIsEscapedIdentifierSpecificity(t *testing.T) {
	doc, err := parseDocument(strings.NewReader("<html><head><style>"+
		".active.featured { color: red; }"+
		"li:nth-child(2 of :is(.active, #a\\3E b)) { color: blue; }"+
		"</style></head><body><ul>"+
		"<li class=\"active\"></li>"+
		"<li id=\"a&gt;b\" class=\"active featured\"></li>"+
		"</ul></body></html>"))
	if err != nil {
		t.Fatal(err)
	}
	style, err := doc.ComputedStyle("#a\\3E b")
	if err != nil {
		t.Fatal(err)
	}
	if got, _ := style.Get("color"); got != "blue" {
		t.Errorf("nested :is() escaped-ID filter specificity color = %q, want blue", got)
	}
}


func TestCSSNthChildOfNestedWhereKeepsZeroArgumentSpecificity(t *testing.T) {
	doc, err := parseDocument(strings.NewReader("<html><head><style>"+
		".active.featured { color: red; }"+
		"li:nth-child(2 of :where(#a\\3E b)) { color: blue; }"+
		"</style></head><body><ul>"+
		"<li class=\"active\"></li>"+
		"<li id=\"a&gt;b\" class=\"active featured\"></li>"+
		"</ul></body></html>"))
	if err != nil {
		t.Fatal(err)
	}
	style, err := doc.ComputedStyle("#a\\3E b")
	if err != nil {
		t.Fatal(err)
	}
	if got, _ := style.Get("color"); got != "red" {
		t.Errorf(":where() argument incorrectly contributed to :nth-child() specificity: color = %q, want red", got)
	}
}


func TestCSSHasEscapedRelativeSelectorMatchingAcrossSiblingCombinators(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body>
		<div id="parent">
			<span class="child+item"></span>
			<p id="a&gt;b"></p>
			<p id="later"></p>
		</div>
	</body></html>`))
	if err != nil {
		t.Fatal(err)
	}

	cases := []struct {
		name     string
		selector string
	}{
		{name: "adjacent sibling", selector: `div:has(> .child\2B item + #a\3E b)`},
		{name: "general sibling", selector: `div:has(> .child\2B item ~ #a\3E b)`},
		{name: "child and adjacent sibling chain", selector: `body:has(> div > .child\2B item + #a\3E b)`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			selectors := parseSelectorList(tc.selector)
			if len(selectors) != 1 {
				t.Fatalf("parseSelectorList(%q) returned %d selectors, want 1", tc.selector, len(selectors))
			}
			normalized := serializeCSSSelectorList(selectors)
			for _, query := range []string{tc.selector, normalized} {
				got := findCSSMatch(doc.root, query)
				wantID := "parent"
				if strings.HasPrefix(tc.name, "child and") {
					wantID = ""
				}
				if got == nil {
					t.Fatalf("findCSSMatch(%q) = nil, want a match (normalized %q)", query, normalized)
				}
				if wantID != "" && attribute(got, "id") != wantID {
					t.Errorf("findCSSMatch(%q) id = %q, want %q (normalized %q)", query, attribute(got, "id"), wantID, normalized)
				}
				if wantID == "" && got.Data != "body" {
					t.Errorf("findCSSMatch(%q) tag = %q, want body (normalized %q)", query, got.Data, normalized)
				}
			}
		})
	}
}


func TestCSSHasEscapedRelativeSelectorSpecificityAcrossSiblingCombinators(t *testing.T) {
	selector := ".target:has(> .child\\2B item + #a\\3E b)"
	selectors := parseSelectorList(selector)
	if len(selectors) != 1 {
		t.Fatalf("parseSelectorList(%q) returned %d selectors, want 1", selector, len(selectors))
	}
	got := selectorSpecificity(selectors[0])
	if got.ids != 1 || got.classes != 2 {
		t.Errorf("escaped :has() relative selector specificity = (%d IDs, %d classes), want (1 ID, 2 classes)", got.ids, got.classes)
	}
}


func TestCSSHasRelativeSelectorListSpecificityUsesMaximumBranch(t *testing.T) {
	cases := []struct {
		name     string
		selector string
	}{
		{
			name:     "escaped ID branch wins over a more-class-heavy branch",
			selector: `.target:has(> .child\\2B item + #a\\3E b, + .other.featured)`,
		},
		{
			name:     "reversing relative branch order preserves maximum specificity",
			selector: `.target:has(+ .other.featured, > .child\\2B item + #a\\3E b)`,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			selectors := parseSelectorList(tc.selector)
			if len(selectors) != 1 {
				t.Fatalf("parseSelectorList(%q) returned %d selectors, want 1", tc.selector, len(selectors))
			}
			got := selectorSpecificity(selectors[0])
			if got.ids != 1 || got.classes != 2 || got.types != 0 {
				t.Errorf("relative selector-list specificity = (IDs=%d, classes=%d, types=%d), want (1, 2, 0)",
					got.ids, got.classes, got.types)
			}
		})
	}
}


func TestCSSHasRelativeSelectorListNestedPseudoSpecificity(t *testing.T) {
	cases := []struct {
		name     string
		selector string
		ids      int
		classes  int
		types    int
	}{
		{
			name:     ":is() contributes its maximum branch specificity",
			selector: `.target:has(> :where(#ignored), + :is(.choice, #winner))`,
			ids:      1,
			classes:  1,
		},
		{
			name:     ":where() contributes zero and class branch wins",
			selector: `.target:has(> :where(#ignored), + .fallback)`,
			classes:  2,
		},
		{
			name:     "reversing nested pseudo branches preserves maximum",
			selector: `.target:has(+ :is(#winner, .choice), > :where(#ignored))`,
			ids:      1,
			classes:  1,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			selectors := parseSelectorList(tc.selector)
			if len(selectors) != 1 {
				t.Fatalf("parseSelectorList(%q) returned %d selectors, want 1", tc.selector, len(selectors))
			}
			got := selectorSpecificity(selectors[0])
			if got.ids != tc.ids || got.classes != tc.classes || got.types != tc.types {
				t.Errorf("specificity = (IDs=%d, classes=%d, types=%d), want (%d, %d, %d)",
					got.ids, got.classes, got.types, tc.ids, tc.classes, tc.types)
			}
		})
	}
}


func TestCSSHasNestedFunctionalPseudoMatching(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body>
		<div id="box" class="box">
			<span id="child" class="child"></span>
			<span id="blocked" class="blocked"></span>
		</div>
		<div id="other" class="other">
			<span id="other-child" class="child"></span>
		</div>
	</body></html>`))
	if err != nil {
		t.Fatal(err)
	}

	cases := []struct {
		name    string
		query   string
		matches bool
	}{
		{
			name:    ":is() matches one relative descendant branch",
			query:   `div.box:has(> span:is(.missing, .child))`,
			matches: true,
		},
		{
			name:    ":not() excludes a blocked descendant but accepts another",
			query:   `div.box:has(> span:not(.blocked))`,
			matches: true,
		},
		{
			name:    ":where() matches a relative descendant",
			query:   `div.box:has(> span:where(.child))`,
			matches: true,
		},
		{
			name:    ":is() can match a later selector-list branch",
			query:   `div.box:has(> span:is(#missing, .blocked))`,
			matches: true,
		},
		{
			name:    ":not() rejects when every descendant is excluded",
			query:   `div.box:has(> span:not(.child, .blocked))`,
			matches: false,
		},
		{
			name:    ":is() does not match unrelated branches",
			query:   `div.box:has(> span:is(#missing, .other))`,
			matches: false,
		},
		{
			name:    ":where() does not match an unrelated descendant",
			query:   `div.box:has(> span:where(.other))`,
			matches: false,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			selectors := parseSelectorList(tc.query)
			if len(selectors) != 1 {
				t.Fatalf("parseSelectorList(%q) returned %d selectors, want 1", tc.query, len(selectors))
			}
			normalized := serializeCSSSelectorList(selectors)
			for _, query := range []string{tc.query, normalized} {
				got := findCSSMatch(doc.root, query)
				if !tc.matches {
					if got != nil {
						t.Errorf("findCSSMatch(%q) = %s#%s, want no match", query, got.Data, attribute(got, "id"))
					}
					continue
				}
				if got == nil {
					t.Errorf("findCSSMatch(%q) = nil, want #box (normalized %q)", query, normalized)
					continue
				}
				if id := attribute(got, "id"); id != "box" {
					t.Errorf("findCSSMatch(%q) id = %q, want box (normalized %q)", query, id, normalized)
				}
			}
		})
	}
}


func TestCSSHasNestedFunctionalPseudoSiblingMatching(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body>
		<div id="container" class="container">
			<span id="lead" class="lead"></span>
			<span id="adjacent" class="adjacent"></span>
			<span id="later" class="later"></span>
		</div>
	</body></html>`))
	if err != nil {
		t.Fatal(err)
	}

	cases := []struct {
		name    string
		query   string
		matches bool
	}{
		{
			name:    ":is() matches an adjacent sibling",
			query:   `div.container:has(> span.lead + span:is(.adjacent))`,
			matches: true,
		},
		{
			name:    ":not() matches an allowed general sibling",
			query:   `div.container:has(> span.lead ~ span:not(.missing))`,
			matches: true,
		},
		{
			name:    ":where() does not let adjacent sibling reach a later sibling",
			query:   `div.container:has(> span.lead + span:where(.later))`,
			matches: false,
		},
		{
			name:    ":where() matches a later general sibling",
			query:   `div.container:has(> span.lead ~ span:where(.later))`,
			matches: true,
		},
		{
			name:    ":not() rejects every general sibling candidate",
			query:   `div.container:has(> span.lead ~ span:not(.adjacent, .later))`,
			matches: false,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			selectors := parseSelectorList(tc.query)
			if len(selectors) != 1 {
				t.Fatalf("parseSelectorList(%q) returned %d selectors, want 1", tc.query, len(selectors))
			}
			normalized := serializeCSSSelectorList(selectors)
			for _, query := range []string{tc.query, normalized} {
				got := findCSSMatch(doc.root, query)
				if !tc.matches {
					if got != nil {
						t.Errorf("findCSSMatch(%q) = %s#%s, want no match", query, got.Data, attribute(got, "id"))
					}
					continue
				}
				if got == nil {
					t.Errorf("findCSSMatch(%q) = nil, want #container (normalized %q)", query, normalized)
					continue
				}
				if id := attribute(got, "id"); id != "container" {
					t.Errorf("findCSSMatch(%q) id = %q, want container (normalized %q)", query, id, normalized)
				}
			}
		})
	}
}


func TestCSSNotUsesUnforgivingSelectorLists(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body>
		<div id="target" class="target child"></div>
		<div id="blocked" class="target blocked"></div>
	</body></html>`))
	if err != nil {
		t.Fatal(err)
	}

	cases := []struct {
		name    string
		query   string
		wantID  string
	}{
		{
			name:   ":not() rejects the entire argument when one branch is invalid",
			query:  `.target:not(.blocked, >)`,
			wantID: "",
		},
		{
			name:   ":not() rejects an invalid trailing empty branch",
			query:  `.target:not(.blocked,)`,
			wantID: "",
		},
		{
			name:   ":not() rejects an unsupported pseudo-class branch",
			query:  `.target:not(.blocked, :unsupported)`,
			wantID: "",
		},
		{
			name:   ":is() ignores an invalid branch and matches a valid one",
			query:  `.target:is(.child, >)`,
			wantID: "target",
		},
		{
			name:   ":where() ignores an invalid branch and matches a valid one",
			query:  `.target:where(.child, >)`,
			wantID: "target",
		},
		{
			name:   ":not() retains ordinary exclusion for a valid list",
			query:  `.target:not(.blocked, .missing)`,
			wantID: "target",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := findCSSMatch(doc.root, tc.query)
			if tc.wantID == "" {
				if got != nil {
					t.Errorf("findCSSMatch(%q) = #%s, want no match", tc.query, attribute(got, "id"))
				}
				return
			}
			if got == nil || attribute(got, "id") != tc.wantID {
				t.Errorf("findCSSMatch(%q) = %#v, want #%s", tc.query, got, tc.wantID)
			}
		})
	}
}


func TestCSSHasUnforgivingRelativeSelectorLists(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body>
		<div id="box" class="box">
			<span id="child" class="child"></span>
		</div>
	</body></html>`))
	if err != nil {
		t.Fatal(err)
	}

	cases := []struct {
		name    string
		query   string
		wantID  string
	}{
		{
			name:   ":has() rejects a valid branch followed by an invalid branch",
			query:  `.box:has(> span.child, >)`,
			wantID: "",
		},
		{
			name:   ":has() rejects an invalid branch before a valid branch",
			query:  `.box:has(>, > span.child)`,
			wantID: "",
		},
		{
			name:   ":has() keeps nested :is() forgiving",
			query:  `.box:has(> span:is(.child, >))`,
			wantID: "box",
		},
		{
			name:   ":has() keeps nested :where() forgiving",
			query:  `.box:has(> span:where(.child, >))`,
			wantID: "box",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := findCSSMatch(doc.root, tc.query)
			if tc.wantID == "" {
				if got != nil {
					t.Errorf("findCSSMatch(%q) = #%s, want no match", tc.query, attribute(got, "id"))
				}
				return
			}
			if got == nil || attribute(got, "id") != tc.wantID {
				t.Errorf("findCSSMatch(%q) = %#v, want #%s", tc.query, got, tc.wantID)
			}
		})
	}
}


func TestCSSHasRejectsEscapedNestedPseudoClassNames(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body>
		<div id="outer" class="outer">
			<span id="has-class" class="has" data-note=":has(.child)"></span>
			<span id="child" class="child"></span>
		</div>
	</body></html>`))
	if err != nil {
		t.Fatal(err)
	}

	invalid := []string{
		`div.outer:has(:\68 as(.child))`,
		`div.outer:has(:\48 AS(.child))`,
		`div.outer:has(:\68\61\73(.child))`,
		`div.outer:has(:\000068 as(.child))`,
	}
	for _, selector := range invalid {
		t.Run(selector, func(t *testing.T) {
			if parsed := parseSelectorList(selector); len(parsed) != 0 {
				t.Errorf("parseSelectorList(%q) accepted nested escaped :has(): %#v", selector, parsed)
			}
			if got := findCSSMatch(doc.root, selector); got != nil {
				t.Errorf("findCSSMatch(%q) = #%s, want no match", selector, attribute(got, "id"))
			}
		})
	}

	valid := []struct {
		selector string
		wantID   string
	}{
		{selector: `div.outer:has(.\68 as)`, wantID: "outer"},
		{selector: `div.outer:has([data-note=":has(.child)"])`, wantID: "outer"},
	}
	for _, tc := range valid {
		t.Run(tc.selector, func(t *testing.T) {
			got := findCSSMatch(doc.root, tc.selector)
			if got == nil || attribute(got, "id") != tc.wantID {
				t.Errorf("findCSSMatch(%q) = %#v, want #%s", tc.selector, got, tc.wantID)
			}
		})
	}
}


func TestParseCSSRecoversValidTopLevelSelectorBranches(t *testing.T) {
	cases := []struct {
		name         string
		header       string
		wantBranches int
	}{
		{name: "invalid middle branch", header: ".valid, :unsupported, .also-valid", wantBranches: 2},
		{name: "empty trailing branch", header: ".valid,", wantBranches: 1},
		{name: "empty middle branch", header: ".valid,,.also-valid", wantBranches: 2},
		{name: "invalid combinator branch", header: ".valid, >", wantBranches: 1},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rules := parseCSS(tc.header+" { color: red; }", 0)
			if len(rules) != 1 || len(rules[0].selectors) != tc.wantBranches {
				t.Fatalf("parseCSS(%q) returned %#v, want one rule with %d valid selector branches", tc.header, rules, tc.wantBranches)
			}
		})
	}
}

func TestFindCSSMatchRecoversValidTopLevelSelectorBranches(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body><p id="valid" class="valid"></p><p id="also-valid" class="also-valid"></p></body></html>`))
	if err != nil {
		t.Fatal(err)
	}
	for _, selector := range []string{
		".valid, :unsupported",
		".valid,",
		".valid,,.also-valid",
		".valid, >",
	} {
		if got := findCSSMatch(doc.root, selector); got == nil || attribute(got, "id") != "valid" {
			t.Errorf("findCSSMatch(%q) = %#v, want recovered #valid branch", selector, got)
		}
	}
}

func TestCSSIsAndWhereKeepForgivingSelectorLists(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body><p id="target" class="target valid"></p></body></html>`))
	if err != nil {
		t.Fatal(err)
	}
	for _, selector := range []string{
		".target:is(.valid, :unsupported)",
		".target:where(.valid, :unsupported)",
	} {
		if got := findCSSMatch(doc.root, selector); got == nil || attribute(got, "id") != "target" {
			t.Errorf("findCSSMatch(%q) = %#v, want #target; functional selector list should remain forgiving", selector, got)
		}
	}
}


func TestCSSLangMatchesInheritedLanguageRanges(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body>
		<section id="english" lang="en-US">
			<p id="inherited"></p>
			<p id="empty" lang=""></p>
			<p id="french" lang="fr-CA"></p>
		</section>
		<p id="german" lang="de"></p>
		<p id="xml" xml:lang="es"></p>
		<p id="english-short" lang="eng"></p>
	</body></html>`))
	if err != nil {
		t.Fatal(err)
	}
	inherited := doc.GetElementByID("inherited")
	if !matchesCSSLanguage(inherited.node, []string{"en"}) {
		t.Fatalf("matchesCSSLanguage did not find inherited lang metadata: %#v", inherited.node.Attr)
	}
	parsed := parseSelectorList(`p:lang(en)`)
	if len(parsed) != 1 || !matchesCSSCompound(inherited.node, parsed[0].parts[0]) {
		t.Fatalf("normalized :lang selector did not match: %#v", parsed)
	}
	cases := []struct {
		selector string
		wantID   string
	}{
		{selector: `p:lang(en)`, wantID: "inherited"},
		{selector: `p:lang(EN-us)`, wantID: "inherited"},
		{selector: `p:lang(fr, de)`, wantID: "french"},
		{selector: `p:lang(*)`, wantID: "inherited"},
		{selector: `#xml:lang("ES")`, wantID: "xml"},
	}
	for _, tc := range cases {
		got := findCSSMatch(doc.root, tc.selector)
		if got == nil || attribute(got, "id") != tc.wantID {
			t.Errorf("findCSSMatch(%q) = %#v, want #%s", tc.selector, got, tc.wantID)
		}
	}
	if got := findCSSMatch(doc.root, `#empty:lang(en)`); got != nil {
		t.Fatalf("explicit empty lang inherited an ancestor language: #%s", attribute(got, "id"))
	}
	if got := findCSSMatch(doc.root, `#english-short:lang(en)`); got != nil {
		t.Fatal("language range en incorrectly matched eng")
	}
}

func TestCSSLangRejectsInvalidLanguageRanges(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body><p id="target" lang="en"></p></body></html>`))
	if err != nil {
		t.Fatal(err)
	}
	for _, selector := range []string{
		`p:lang()`,
		`p:lang(en,)`,
		`p:lang(en,,fr)`,
		`p:lang(en US)`,
		`p:lang(-en)`,
		`p:lang(en-)`,
		`p:lang(en_uk)`,
	} {
		if got := findCSSMatch(doc.root, selector); got != nil {
			t.Errorf("findCSSMatch(%q) = #%s, want no match for invalid language range", selector, attribute(got, "id"))
		}
	}
}


func TestCSSCheckedMatchesInputsAndSelectedOptions(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body>
		<input id="checked-input" type="checkbox" checked="">
		<input id="unchecked-input" type="checkbox">
		<div id="not-a-control" checked=""></div>
		<select>
			<option id="selected-option" selected="">one</option>
			<option id="unselected-option">two</option>
		</select>
	</body></html>`))
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		selector string
		wantID   string
	}{
		{selector: `input:checked`, wantID: "checked-input"},
		{selector: `option:checked`, wantID: "selected-option"},
		{selector: `:checked`, wantID: "checked-input"},
	}
	for _, tc := range cases {
		got := findCSSMatch(doc.root, tc.selector)
		if got == nil || attribute(got, "id") != tc.wantID {
			t.Errorf("findCSSMatch(%q) = %#v, want #%s", tc.selector, got, tc.wantID)
		}
	}
	for _, selector := range []string{
		`#unchecked-input:checked`,
		`#not-a-control:checked`,
		`#unselected-option:checked`,
	} {
		if got := findCSSMatch(doc.root, selector); got != nil {
			t.Errorf("findCSSMatch(%q) = #%s, want no match", selector, attribute(got, "id"))
		}
	}
}

func TestCSSCheckedUsesAttributePresence(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body><input id="empty-checked" type="checkbox" checked=""></body></html>`))
	if err != nil {
		t.Fatal(err)
	}
	if got := findCSSMatch(doc.root, `#empty-checked:checked`); got == nil {
		t.Fatal(":checked did not match a present empty boolean attribute")
	}
}


func TestCSSRequiredAndOptionalMatchFormControls(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body>
		<input id="required-input" required="">
		<input id="optional-input">
		<select id="required-select" required=""><option>one</option></select>
		<textarea id="optional-textarea"></textarea>
		<div id="not-a-control" required=""></div>
	</body></html>`))
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		selector string
		wantID   string
	}{
		{selector: `input:required`, wantID: "required-input"},
		{selector: `select:required`, wantID: "required-select"},
		{selector: `input:optional`, wantID: "optional-input"},
		{selector: `textarea:optional`, wantID: "optional-textarea"},
		{selector: `:optional`, wantID: "optional-input"},
	}
	for _, tc := range cases {
		got := findCSSMatch(doc.root, tc.selector)
		if got == nil || attribute(got, "id") != tc.wantID {
			t.Errorf("findCSSMatch(%q) = %#v, want #%s", tc.selector, got, tc.wantID)
		}
	}
	for _, selector := range []string{
		`#optional-input:required`,
		`#required-input:optional`,
		`#not-a-control:required`,
		`#not-a-control:optional`,
	} {
		if got := findCSSMatch(doc.root, selector); got != nil {
			t.Errorf("findCSSMatch(%q) = #%s, want no match", selector, attribute(got, "id"))
		}
	}
}


func TestCSSEnabledAndDisabledMatchFormControls(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body>
		<input id="enabled-input">
		<input id="disabled-input" disabled="">
		<button id="enabled-button"></button>
		<button id="disabled-button" disabled=""></button>
		<select id="enabled-select"></select>
		<textarea id="disabled-textarea" disabled=""></textarea>
		<option id="enabled-option"></option>
		<optgroup id="disabled-optgroup" disabled=""></optgroup>
		<fieldset id="enabled-fieldset"></fieldset>
		<fieldset id="disabled-fieldset" disabled=""></fieldset>
		<div id="not-a-control" disabled=""></div>
	</body></html>`))
	if err != nil {
		t.Fatal(err)
	}

	cases := []struct {
		selector string
		wantID   string
	}{
		{selector: `input:enabled`, wantID: "enabled-input"},
		{selector: `input:disabled`, wantID: "disabled-input"},
		{selector: `button:enabled`, wantID: "enabled-button"},
		{selector: `button:disabled`, wantID: "disabled-button"},
		{selector: `select:enabled`, wantID: "enabled-select"},
		{selector: `textarea:disabled`, wantID: "disabled-textarea"},
		{selector: `option:enabled`, wantID: "enabled-option"},
		{selector: `optgroup:disabled`, wantID: "disabled-optgroup"},
		{selector: `fieldset:enabled`, wantID: "enabled-fieldset"},
		{selector: `fieldset:disabled`, wantID: "disabled-fieldset"},
	}
	for _, tc := range cases {
		t.Run(tc.selector, func(t *testing.T) {
			got := findCSSMatch(doc.root, tc.selector)
			if got == nil || attribute(got, "id") != tc.wantID {
				t.Errorf("findCSSMatch(%q) = %#v, want #%s", tc.selector, got, tc.wantID)
			}
		})
	}

	for _, selector := range []string{
		`#enabled-input:disabled`,
		`#disabled-input:enabled`,
		`#not-a-control:disabled`,
		`#not-a-control:enabled`,
	} {
		if got := findCSSMatch(doc.root, selector); got != nil {
			t.Errorf("findCSSMatch(%q) = #%s, want no match", selector, attribute(got, "id"))
		}
	}
}

func TestCSSEnabledAndDisabledUseAttributePresence(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body><input id="disabled" disabled=""></body></html>`))
	if err != nil {
		t.Fatal(err)
	}
	if got := findCSSMatch(doc.root, `#disabled:disabled`); got == nil {
		t.Fatal(":disabled did not match a present empty boolean attribute")
	}
	if got := findCSSMatch(doc.root, `#disabled:enabled`); got != nil {
		t.Fatal(":enabled matched a control with a present disabled attribute")
	}
}


func TestCSSDisabledFieldsetPropagatesExceptFirstLegend(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body>
		<fieldset id="disabled-fieldset" disabled="">
			<legend id="first-legend">
				<input id="first-legend-input">
				<span><button id="nested-first-legend-button"></button></span>
			</legend>
			<legend id="second-legend"><input id="second-legend-input"></legend>
			<input id="fieldset-input">
			<button id="fieldset-button"></button>
			<select id="fieldset-select"></select>
			<textarea id="fieldset-textarea"></textarea>
			<fieldset id="nested-fieldset"><input id="nested-fieldset-input"></fieldset>
		</fieldset>
		<fieldset id="enabled-fieldset"><input id="outside-input"></fieldset>
	</body></html>`))
	if err != nil { t.Fatal(err) }

	for _, selector := range []string{
		`#first-legend-input:enabled`,
		`#nested-first-legend-button:enabled`,
		`#outside-input:enabled`,
	} {
		if got := findCSSMatch(doc.root, selector); got == nil {
			t.Errorf("findCSSMatch(%q) = nil, want enabled match", selector)
		}
	}
	for _, selector := range []string{
		`#second-legend-input:disabled`,
		`#fieldset-input:disabled`,
		`#fieldset-button:disabled`,
		`#fieldset-select:disabled`,
		`#fieldset-textarea:disabled`,
		`#nested-fieldset-input:disabled`,
	} {
		if got := findCSSMatch(doc.root, selector); got == nil {
			t.Errorf("findCSSMatch(%q) = nil, want disabled match", selector)
		}
	}
	for _, selector := range []string{
		`#first-legend-input:disabled`,
		`#nested-first-legend-button:disabled`,
		`#fieldset-input:enabled`,
		`#fieldset-button:enabled`,
		`#fieldset-select:enabled`,
		`#fieldset-textarea:enabled`,
	} {
		if got := findCSSMatch(doc.root, selector); got != nil {
			t.Errorf("findCSSMatch(%q) unexpectedly matched #%s", selector, attribute(got, "id"))
		}
	}
}

func TestCSSDisabledFieldsetFirstLegendMustBeFirstElementLegend(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body>
		<fieldset disabled="">
			<div>content</div>
			<legend><input id="first-legend-control"></legend>
			<legend><input id="second-legend-control"></legend>
		</fieldset>
	</body></html>`))
	if err != nil { t.Fatal(err) }
	if got := findCSSMatch(doc.root, `#first-legend-control:enabled`); got == nil {
		t.Fatal("first legend descendant should be exempt from disabled fieldset")
	}
	if got := findCSSMatch(doc.root, `#second-legend-control:disabled`); got == nil {
		t.Fatal("second legend descendant should inherit disabled fieldset state")
	}
}


func TestCSSDisabledOptgroupPropagatesToOptions(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body>
		<select>
			<optgroup id="disabled-group" disabled="">
				<option id="inherited-disabled-option">one</option>
				<option id="disabled-value-option" disabled="false">two</option>
			</optgroup>
			<optgroup id="enabled-group">
				<option id="enabled-option">three</option>
				<option id="explicit-disabled-option" disabled="">four</option>
			</optgroup>
			<option id="select-level-option">five</option>
		</select>
	</body></html>`))
	if err != nil { t.Fatal(err) }

	for _, selector := range []string{
		`#disabled-group:disabled`,
		`#inherited-disabled-option:disabled`,
		`#disabled-value-option:disabled`,
		`#explicit-disabled-option:disabled`,
		`#enabled-option:enabled`,
		`#select-level-option:enabled`,
	} {
		if got := findCSSMatch(doc.root, selector); got == nil {
			t.Errorf("findCSSMatch(%q) = nil, want a match", selector)
		}
	}
	for _, selector := range []string{
		`#inherited-disabled-option:enabled`,
		`#enabled-option:disabled`,
		`#select-level-option:disabled`,
	} {
		if got := findCSSMatch(doc.root, selector); got != nil {
			t.Errorf("findCSSMatch(%q) unexpectedly matched #%s", selector, attribute(got, "id"))
		}
	}
}


func TestCSSFormStatePseudoClassesComposeAcrossInheritedStates(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body>
		<fieldset disabled="">
			<legend><input id="legend-enabled"></legend>
			<input id="fieldset-disabled">
		</fieldset>
		<select>
			<optgroup disabled=""><option id="optgroup-disabled"></option></optgroup>
			<option id="ordinary-enabled"></option>
		</select>
		<input id="required-enabled" required="">
	</body></html>`))
	if err != nil { t.Fatal(err) }

	cases := []struct {
		selector string
		wantID   string
	}{
		{selector: `#legend-enabled:enabled:not(:disabled)`, wantID: "legend-enabled"},
		{selector: `#fieldset-disabled:disabled:not(:enabled)`, wantID: "fieldset-disabled"},
		{selector: `#optgroup-disabled:disabled:not(:enabled)`, wantID: "optgroup-disabled"},
		{selector: `#ordinary-enabled:enabled:not(:disabled)`, wantID: "ordinary-enabled"},
		{selector: `#required-enabled:required:enabled`, wantID: "required-enabled"},
	}
	for _, tc := range cases {
		t.Run(tc.selector, func(t *testing.T) {
			got := findCSSMatch(doc.root, tc.selector)
			if got == nil || attribute(got, "id") != tc.wantID {
				t.Errorf("findCSSMatch(%q) = %#v, want #%s", tc.selector, got, tc.wantID)
			}
		})
	}
}


func TestCSSPlaceholderShownMatchesEmptyPlaceholderControls(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body>
		<input id="default-text" placeholder="name">
		<input id="empty-type" type="" placeholder="name">
		<input id="unknown-type" type="made-up" placeholder="name">
		<input id="hidden-type" type="hidden" placeholder="ignored">
		<input id="search" type="search" placeholder="query">
		<input id="email" type="email" placeholder="email" value="">
		<input id="filled" placeholder="name" value="Ada">
		<input id="without-placeholder">
		<input id="checkbox" type="checkbox" placeholder="ignored">
		<input id="number" type="number" placeholder="ignored">
		<textarea id="empty-textarea" placeholder="message"></textarea>
		<textarea id="filled-textarea" placeholder="message">hello</textarea>
		<textarea id="without-textarea-placeholder"></textarea>
		<div id="not-control" placeholder="ignored"></div>
	</body></html>`))
	if err != nil { t.Fatal(err) }

	for _, selector := range []string{
		`#default-text:placeholder-shown`,
		`#empty-type:placeholder-shown`,
		`#unknown-type:placeholder-shown`,
		`#search:placeholder-shown`,
		`#email:placeholder-shown`,
		`#empty-textarea:placeholder-shown`,
	} {
		if got := findCSSMatch(doc.root, selector); got == nil {
			t.Errorf("findCSSMatch(%q) = nil, want placeholder-shown match", selector)
		}
	}
	for _, selector := range []string{
		`#filled:placeholder-shown`,
		`#without-placeholder:placeholder-shown`,
		`#checkbox:placeholder-shown`,
		`#number:placeholder-shown`,
		`#hidden-type:placeholder-shown`,
		`#filled-textarea:placeholder-shown`,
		`#without-textarea-placeholder:placeholder-shown`,
		`#not-control:placeholder-shown`,
	} {
		if got := findCSSMatch(doc.root, selector); got != nil {
			t.Errorf("findCSSMatch(%q) unexpectedly matched #%s", selector, attribute(got, "id"))
		}
	}
}

func TestCSSPlaceholderShownComposesWithFormStateSelectors(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body>
		<input id="required-empty" required="" placeholder="name">
		<input id="disabled-empty" disabled="" placeholder="name">
		<input id="filled-required" required="" placeholder="name" value="Ada">
	</body></html>`))
	if err != nil { t.Fatal(err) }
	for _, selector := range []string{
		`#required-empty:required:placeholder-shown`,
		`#disabled-empty:disabled:placeholder-shown`,
		`#filled-required:required:not(:placeholder-shown)`,
	} {
		if got := findCSSMatch(doc.root, selector); got == nil {
			t.Errorf("findCSSMatch(%q) = nil, want a match", selector)
		}
	}
}


func TestCSSReadOnlyAndReadWriteFormControls(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body>
		<input id="editable-text">
		<input id="editable-empty-type" type="">
		<input id="editable-unknown-type" type="made-up">
		<input id="editable-email" type="email">
		<textarea id="editable-textarea"></textarea>
		<input id="readonly-input" readonly="">
		<textarea id="readonly-textarea" readonly=""></textarea>
		<input id="disabled-input" disabled="">
		<input id="checkbox" type="checkbox">
		<input id="number" type="number">
		<button id="button"></button>
		<div id="ordinary"></div>
		<fieldset disabled=""><input id="fieldset-disabled"></fieldset>
	</body></html>`))
	if err != nil { t.Fatal(err) }

	for _, selector := range []string{
		`#editable-text:read-write`,
		`#editable-empty-type:read-write`,
		`#editable-unknown-type:read-write`,
		`#editable-email:read-write`,
		`#number:read-write`,
		`#editable-textarea:read-write`,
	} {
		if got := findCSSMatch(doc.root, selector); got == nil {
			t.Errorf("findCSSMatch(%q) = nil, want read-write match", selector)
		}
	}
	for _, selector := range []string{
		`#readonly-input:read-only`,
		`#readonly-textarea:read-only`,
		`#disabled-input:read-only`,
		`#checkbox:read-only`,
		`#button:read-only`,
		`#ordinary:read-only`,
		`#fieldset-disabled:read-only`,
	} {
		if got := findCSSMatch(doc.root, selector); got == nil {
			t.Errorf("findCSSMatch(%q) = nil, want read-only match", selector)
		}
	}
	for _, selector := range []string{
		`#readonly-input:read-write`,
		`#readonly-textarea:read-write`,
		`#disabled-input:read-write`,
		`#checkbox:read-write`,
		`#fieldset-disabled:read-write`,
	} {
		if got := findCSSMatch(doc.root, selector); got != nil {
			t.Errorf("findCSSMatch(%q) unexpectedly matched #%s", selector, attribute(got, "id"))
		}
	}
}

func TestCSSReadOnlyAndReadWriteComposeWithOtherPseudoClasses(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body>
		<input id="required-editable" required="" placeholder="name">
		<input id="required-readonly" required="" readonly="">
		<textarea id="disabled-textarea" disabled=""></textarea>
	</body></html>`))
	if err != nil { t.Fatal(err) }
	for _, selector := range []string{
		`#required-editable:required:read-write`,
		`#required-readonly:required:read-only`,
		`#disabled-textarea:disabled:read-only`,
		`#required-editable:read-write:not(:read-only)`,
	} {
		if got := findCSSMatch(doc.root, selector); got == nil {
			t.Errorf("findCSSMatch(%q) = nil, want a match", selector)
		}
	}
}


func TestCSSDefaultPseudoClass(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body>
		<form id="form">
			<input id="default-checkbox" type="checkbox" checked="">
			<input id="default-radio" type="radio" checked="">
			<input id="not-default-checkbox" type="checkbox">
			<button id="first-submit">Save</button>
			<input id="later-submit" type="submit">
			<button id="not-submit" type="button">Cancel</button>
		</form>
		<form id="second-form"><input id="second-default" type="submit"></form>
		<select><option id="default-option" selected="">One</option><option id="other-option">Two</option></select>
		<div id="ordinary"></div>
		<button id="outside-form">Outside</button>
	</body></html>`))
	if err != nil { t.Fatal(err) }

	for _, selector := range []string{
		`#default-checkbox:default`,
		`#default-radio:default`,
		`#first-submit:default`,
		`#second-default:default`,
		`#default-option:default`,
	} {
		if got := findCSSMatch(doc.root, selector); got == nil {
			t.Errorf("findCSSMatch(%q) = nil, want default match", selector)
		}
	}
	for _, selector := range []string{
		`#not-default-checkbox:default`,
		`#later-submit:default`,
		`#not-submit:default`,
		`#other-option:default`,
		`#ordinary:default`,
		`#outside-form:default`,
	} {
		if got := findCSSMatch(doc.root, selector); got != nil {
			t.Errorf("findCSSMatch(%q) unexpectedly matched #%s", selector, attribute(got, "id"))
		}
	}
}

func TestCSSDefaultPseudoClassComposesWithFormStates(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><body>
		<form>
			<input id="default-required" type="checkbox" checked="" required="">
			<button id="default-enabled">Go</button>
			<button id="later-disabled" disabled="">No</button>
		</form>
		<select><option id="default-selected" selected="">A</option></select>
	</body></html>`))
	if err != nil { t.Fatal(err) }
	for _, selector := range []string{
		`#default-required:default:required`,
		`#default-enabled:default:enabled`,
		`#later-disabled:disabled:not(:default)`,
		`#default-selected:default`,
	} {
		if got := findCSSMatch(doc.root, selector); got == nil {
			t.Errorf("findCSSMatch(%q) = nil, want a match", selector)
		}
	}
}


func TestCSSValidAndInvalidPseudoClasses(t *testing.T) {
 doc, err := parseDocument(strings.NewReader(`<html><body>
  <input id="valid-text" value="hello">
  <input id="invalid-required" required="">
  <input id="valid-required" required="" value="present">
  <input id="invalid-email" type="email" value="not-an-email">
  <input id="valid-email" type="email" value="a@example.com">
  <input id="invalid-url" type="url" value="example.com">
  <input id="valid-url" type="url" value="https://example.com">
  <textarea id="invalid-textarea" required=""></textarea>
  <textarea id="valid-textarea" required="">hello</textarea>
  <select id="invalid-select" required=""><option value="" selected="">Choose</option></select>
  <select id="valid-select" required=""><option selected="">Chosen</option></select>
  <select id="valid-select-disabled-group" required=""><optgroup disabled=""><option selected="">Unavailable</option></optgroup></select>
  <select id="valid-select-disabled-option" required=""><option disabled="" selected="">Unavailable</option></select>
  <select id="valid-select-enabled-group" required=""><optgroup><option selected="">Available</option></optgroup></select>
  <select id="invalid-select-placeholder" required=""><option value="" selected="">Choose</option><option value="a">A</option></select>
  <select id="valid-select-later-empty" required=""><option value="a">A</option><option value="" selected="">Empty</option></select>
  <select id="valid-select-multiple" multiple="" required=""><option value="" selected="">Empty</option></select>
  <select id="valid-select-size-two" size="2" required=""><option value="" selected="">Empty</option></select>
  <select id="valid-select-implicit" required=""><option value="a">A</option><option value="b">B</option></select>
  <select id="invalid-select-implicit-placeholder" required=""><option value="">Choose</option><option value="a">A</option></select>
  <select id="valid-select-implicit-after-disabled" required=""><option disabled="">Unavailable</option><option value="a">A</option></select>
  <select id="valid-select-disabled-empty-default" required=""><option value="" disabled="">Choose</option><option value="a">A</option></select>
  <select id="invalid-select-no-default-multiple" multiple="" required=""><option value="a">A</option></select>
  <select id="invalid-select-no-default-size-two" size="2" required=""><option value="a">A</option></select>
  <input id="disabled" disabled="" required="">
  <input id="ordinary">
 </body></html>`))
 if err != nil { t.Fatal(err) }
 for _, selector := range []string{
  `#valid-text:valid`, `#valid-required:valid`, `#valid-email:valid`,
  `#valid-url:valid`, `#valid-textarea:valid`, `#valid-select:valid`,
  `#valid-select-enabled-group:valid`,
  `#valid-select-later-empty:valid`,
  `#valid-select-multiple:valid`,
  `#valid-select-size-two:valid`,
  `#valid-select-implicit:valid`,
  `#valid-select-disabled-group:valid`,
  `#valid-select-disabled-option:valid`,
  `#valid-select-implicit-after-disabled:valid`,
  `#valid-select-disabled-empty-default:valid`,
  `#disabled:not(:invalid)`, `#ordinary:valid`,
 } {
  if got := findCSSMatch(doc.root, selector); got == nil { t.Errorf("findCSSMatch(%q) = nil, want match", selector) }
 }
 for _, selector := range []string{
  `#invalid-required:invalid`, `#invalid-email:invalid`, `#invalid-url:invalid`,
  `#invalid-textarea:invalid`, `#invalid-select:invalid`,
  `#invalid-select-placeholder:invalid`,
  `#invalid-select-implicit-placeholder:invalid`,
  `#invalid-select-no-default-multiple:invalid`,
  `#invalid-select-no-default-size-two:invalid`,
 } {
  if got := findCSSMatch(doc.root, selector); got == nil { t.Errorf("findCSSMatch(%q) = nil, want invalid match", selector) }
 }
 for _, selector := range []string{
  `#invalid-required:valid`, `#valid-required:invalid`, `#valid-email:invalid`,
  `#valid-url:invalid`, `#disabled:invalid`,
 } {
  if got := findCSSMatch(doc.root, selector); got != nil { t.Errorf("findCSSMatch(%q) unexpectedly matched", selector) }
 }
}

func TestCSSValidityPseudoClassesComposeWithFormStates(t *testing.T) {
 doc, err := parseDocument(strings.NewReader(`<html><body>
  <input id="required-invalid" required="">
  <input id="disabled-invalid" disabled="" required="">
  <input id="email-invalid" type="email" value="bad">
 </body></html>`))
 if err != nil { t.Fatal(err) }
 for _, selector := range []string{
  `#required-invalid:invalid:required`,
  `#disabled-invalid:disabled:not(:invalid)`,
  `#email-invalid:invalid:not(:valid)`,
 } {
  if got := findCSSMatch(doc.root, selector); got == nil { t.Errorf("findCSSMatch(%q) = nil, want match", selector) }
 }
}


func TestCSSInRangeAndOutOfRangePseudoClasses(t *testing.T) {
 doc, err := parseDocument(strings.NewReader(`<html><body>
  <input id="number-inside" type="number" min="1" max="10" value="5">
  <input id="number-at-min" type="number" min="1" max="10" value="1">
  <input id="number-at-max" type="number" min="1" max="10" value="10">
  <input id="number-below" type="number" min="1" max="10" value="0">
  <input id="number-above" type="number" min="1" max="10" value="11">
  <input id="number-no-bounds" type="number" value="5">
  <input id="number-bad" type="number" min="1" max="10" value="abc">
  <input id="range-default-low" type="range" value="-1">
  <input id="range-default-high" type="range" value="101">
  <input id="range-custom" type="range" min="10" max="20" value="15">
  <input id="range-custom-out" type="range" min="10" max="20" value="21">
  <input id="text-with-bounds" type="text" min="1" max="10" value="5">
  <input id="disabled-number" type="number" min="1" max="10" value="0" disabled="">
 </body></html>`))
 if err != nil { t.Fatal(err) }
 for _, selector := range []string{
  `#number-inside:in-range`, `#number-at-min:in-range`,
  `#number-at-max:in-range`, `#range-custom:in-range`,
  `#number-below:out-of-range`, `#number-above:out-of-range`,
  `#range-default-low:in-range`, `#range-default-high:in-range`,
  `#range-custom-out:in-range`,
 } {
  if got := findCSSMatch(doc.root, selector); got == nil { t.Errorf("findCSSMatch(%q) = nil, want match", selector) }
 }
 for _, selector := range []string{
  `#number-below:in-range`, `#number-above:in-range`,
  `#number-inside:out-of-range`, `#number-no-bounds:in-range`,
  `#range-default-low:out-of-range`, `#range-default-high:out-of-range`,
  `#range-custom-out:out-of-range`,
  `#number-bad:out-of-range`, `#text-with-bounds:in-range`,
  `#disabled-number:out-of-range`,
 } {
  if got := findCSSMatch(doc.root, selector); got != nil { t.Errorf("findCSSMatch(%q) unexpectedly matched", selector) }
 }
}

func TestCSSRangePseudoClassesComposeWithValidityAndDisabled(t *testing.T) {
 doc, err := parseDocument(strings.NewReader(`<html><body>
  <input id="number-in" type="number" min="0" max="10" value="5">
  <input id="number-out" type="number" min="0" max="10" value="11">
  <input id="number-disabled" type="number" min="0" max="10" value="11" disabled="">
 </body></html>`))
 if err != nil { t.Fatal(err) }
 for _, selector := range []string{
  `#number-in:in-range:valid`,
  `#number-out:out-of-range:invalid`,
  `#number-disabled:disabled:not(:out-of-range)`,
 } {
  if got := findCSSMatch(doc.root, selector); got == nil { t.Errorf("findCSSMatch(%q) = nil, want match", selector) }
 }
}


func TestCSSRequiredSelectPlaceholderUsesParsedDisplaySize(t *testing.T) {
 doc, err := parseDocument(strings.NewReader(`<html><body>
  <select id="size-absent" required=""><option value="" selected="">Choose</option><option value="a">A</option></select>
  <select id="size-one" size="1" required=""><option value="" selected="">Choose</option><option value="a">A</option></select>
  <select id="size-one-whitespace" size="&#9;1&#10;" required=""><option value="" selected="">Choose</option><option value="a">A</option></select>
  <select id="size-trailing-letter" size="1t" required=""><option value="" selected="">Choose</option><option value="a">A</option></select>
  <select id="size-zero" size="0" required=""><option value="" selected="">Choose</option><option value="a">A</option></select>
  <select id="size-invalid" size="invalid" required=""><option value="" selected="">Choose</option><option value="a">A</option></select>
  <select id="size-signed" size="+1" required=""><option value="" selected="">Choose</option><option value="a">A</option></select>
  <select id="size-two" size="2" required=""><option value="" selected="">Choose</option><option value="a">A</option></select>
 </body></html>`))
 if err != nil { t.Fatal(err) }
 for _, selector := range []string{
  `#size-absent:invalid`,
  `#size-one:invalid`,
  `#size-one-whitespace:invalid`,
  `#size-trailing-letter:valid`,
  `#size-zero:valid`,
  `#size-invalid:valid`,
  `#size-signed:valid`,
  `#size-two:valid`,
 } {
  if got := findCSSMatch(doc.root, selector); got == nil {
   t.Errorf("findCSSMatch(%q) = nil, want match", selector)
  }
 }
}

func TestCSSRequiredSelectPlaceholderTrimsFallbackOptionText(t *testing.T) {
 doc, err := parseDocument(strings.NewReader(`<html><body>
  <select id="whitespace-text" required=""><option selected> &#9;&#10; </option><option value="a">A</option></select>
  <select id="nonempty-text" required=""><option selected> Choose </option><option value="a">A</option></select>
 </body></html>`))
 if err != nil { t.Fatal(err) }
 if got := findCSSMatch(doc.root, `#whitespace-text:invalid`); got == nil {
  t.Error("whitespace-only fallback option text should be an empty placeholder value")
 }
 if got := findCSSMatch(doc.root, `#nonempty-text:valid`); got == nil {
  t.Error("non-empty fallback option text should satisfy required select")
 }
}

func TestCSSValidityPseudoClassesTreatBarredControlsAsValid(t *testing.T) {
 doc, err := parseDocument(strings.NewReader(`<html><body>
  <input id="disabled-required" disabled="" required="">
  <input id="readonly-required" readonly="" required="">
  <input id="readonly-empty-type" type="" readonly="" required="">
  <input id="readonly-unknown-type" type="made-up" readonly="" required="">
  <input id="fieldset-disabled" required="">
  <fieldset disabled=""><input id="inherited-disabled" required=""></fieldset>
  <input id="enabled-required-empty" required="">
  <button id="not-a-validity-control">Button</button>
 </body></html>`))
 if err != nil { t.Fatal(err) }
 for _, selector := range []string{
  `#enabled-required-empty:invalid`,
 } {
  if got := findCSSMatch(doc.root, selector); got == nil { t.Errorf("findCSSMatch(%q) = nil, want match", selector) }
 }
 for _, selector := range []string{
  `#disabled-required:invalid`,
  `#readonly-required:invalid`,
  `#readonly-empty-type:invalid`,
  `#readonly-unknown-type:invalid`,
  `#inherited-disabled:invalid`,
  `#not-a-validity-control:valid`,
 } {
  if got := findCSSMatch(doc.root, selector); got != nil { t.Errorf("findCSSMatch(%q) unexpectedly matched", selector) }
 }
}


func TestCSSFormStatePseudoClassesRespectApplicableInputTypes(t *testing.T) {
 doc, err := parseDocument(strings.NewReader(`<html><body>
  <input id="checkbox" type="checkbox" checked="">
  <input id="radio" type="radio" CHECKED="">
  <input id="text-checked" type="text" checked="">
  <input id="hidden-required" type="hidden" required="">
  <input id="button-required" type="button" required="">
  <input id="submit-required" type="submit" required="">
  <input id="unknown-required" type="unknown" required="">
  <select id="select-required" required=""><option selected="">One</option></select>
  <textarea id="textarea-optional"></textarea>
  <button id="ordinary-button" type="button">Button</button>
 </body></html>`))
 if err != nil { t.Fatal(err) }
 for _, selector := range []string{
  `#checkbox:checked:default`,
  `#radio:checked:default`,
  `#unknown-required:required`,
  `#select-required:required`,
  `#textarea-optional:optional`,
  `#ordinary-button:not(:default)`,
 } {
  if got := findCSSMatch(doc.root, selector); got == nil { t.Errorf("findCSSMatch(%q) = nil, want match", selector) }
 }
 for _, selector := range []string{
  `#text-checked:checked`,
  `#hidden-required:required`,
  `#hidden-required:optional`,
  `#button-required:required`,
  `#submit-required:required`,
  `#ordinary-button:default`,
 } {
  if got := findCSSMatch(doc.root, selector); got != nil { t.Errorf("findCSSMatch(%q) unexpectedly matched", selector) }
 }
}


func TestCSSDefaultPseudoClassButtonTypeAndNestedFormBoundaries(t *testing.T) {
 doc, err := parseDocument(strings.NewReader(`<html><body>
  <form id="outer">
   <div>
    <form id="inner">
     <button id="inner-default">Inner</button>
    </form>
   </div>
   <button id="outer-default" type="invalid">Outer</button>
   <button id="outer-later">Later</button>
  </form>
  <form id="empty-type"><button id="empty-type-default" type="">Go</button></form>
  <form id="button-type"><button id="not-submit" type="button">No</button><button id="after-button">Go</button></form>
  <form id="reset-type"><button id="not-submit-reset" type="reset">Reset</button><button id="after-reset">Go</button></form>
  <form id="input-submit"><input id="input-default" type="image"><input id="input-later" type="submit"></form>
 </body></html>`))
 if err != nil { t.Fatal(err) }
 for _, selector := range []string{
  `#inner-default:default`,
  `#empty-type-default:default`,
  `#after-button:default`,
  `#after-reset:default`,
  `#input-default:default`,
 } {
  if got := findCSSMatch(doc.root, selector); got == nil { t.Errorf("findCSSMatch(%q) = nil, want match", selector) }
 }
 for _, selector := range []string{
  `#outer-default:default`,
  `#outer-later:default`,
  `#not-submit:default`,
  `#not-submit-reset:default`,
  `#input-later:default`,
 } {
  if got := findCSSMatch(doc.root, selector); got != nil { t.Errorf("findCSSMatch(%q) unexpectedly matched", selector) }
 }
}

func TestCSSRequiredSelectDoesNotCountNestedSelectOptions(t *testing.T) {
 newNestedSelect := func() *xhtml.Node {
  nested := &xhtml.Node{
   Type: xhtml.ElementNode,
   Data: "select",
   Attr: []xhtml.Attribute{{Key: "required"}},
  }
  wrapper := &xhtml.Node{Type: xhtml.ElementNode, Data: "div"}
  inner := &xhtml.Node{
   Type: xhtml.ElementNode,
   Data: "select",
  }
  inner.AppendChild(&xhtml.Node{
   Type: xhtml.ElementNode,
   Data: "option",
   Attr: []xhtml.Attribute{{Key: "value", Val: "inner"}, {Key: "selected"}},
  })
  wrapper.AppendChild(inner)
  nested.AppendChild(wrapper)
  return nested
 }

 t.Run("nested selected option cannot satisfy outer select", func(t *testing.T) {
  outer := newNestedSelect()
  if isCSSStaticallyValidControl(outer) {
   t.Fatal("nested select option must not satisfy outer required select")
  }
 })

 t.Run("nested selected option cannot override outer placeholder", func(t *testing.T) {
  outer := newNestedSelect()
  outer.InsertBefore(&xhtml.Node{
   Type: xhtml.ElementNode,
   Data: "option",
   Attr: []xhtml.Attribute{{Key: "value", Val: ""}, {Key: "selected"}},
  }, outer.FirstChild)
  if isCSSStaticallyValidControl(outer) {
   t.Fatal("nested selected option must not override outer empty placeholder")
  }
 })
}

func TestCSSRequiredSelectDoesNotCountDatalistOptions(t *testing.T) {
 newSelectWithDatalist := func() *xhtml.Node {
  selectNode := &xhtml.Node{
   Type: xhtml.ElementNode,
   Data: "select",
   Attr: []xhtml.Attribute{{Key: "required"}},
  }
  datalist := &xhtml.Node{Type: xhtml.ElementNode, Data: "datalist"}
  datalist.AppendChild(&xhtml.Node{
   Type: xhtml.ElementNode,
   Data: "option",
   Attr: []xhtml.Attribute{{Key: "value", Val: "outside"}, {Key: "selected"}},
  })
  selectNode.AppendChild(datalist)
  return selectNode
 }

 t.Run("datalist option cannot satisfy outer select", func(t *testing.T) {
  selectNode := newSelectWithDatalist()
  if isCSSStaticallyValidControl(selectNode) {
   t.Fatal("datalist option must not satisfy required select")
  }
 })

 t.Run("datalist option cannot override outer placeholder", func(t *testing.T) {
  selectNode := newSelectWithDatalist()
  selectNode.InsertBefore(&xhtml.Node{
   Type: xhtml.ElementNode,
   Data: "option",
   Attr: []xhtml.Attribute{{Key: "value", Val: ""}, {Key: "selected"}},
  }, selectNode.FirstChild)
  if isCSSStaticallyValidControl(selectNode) {
   t.Fatal("datalist option must not override empty placeholder")
  }
 })
}

func TestCSSRequiredSelectImplicitSelectionInOptgroups(t *testing.T) {
 doc, err := parseDocument(strings.NewReader(`<html><body>
  <select id="optgroup-empty-first" required=""><optgroup><option value="">Empty</option><option value="a">A</option></optgroup></select>
  <select id="optgroup-disabled-first" required=""><optgroup disabled=""><option value="a">Unavailable</option><option value="b">Also unavailable</option></optgroup></select>
  <select id="optgroup-disabled-then-enabled" required=""><optgroup disabled=""><option value="a">Unavailable</option></optgroup><option value="b">Available</option></select>
  <select id="optgroup-before-direct-placeholder" required=""><optgroup><option value="a">A</option></optgroup><option value="" selected="">Choose</option><option value="b">B</option></select>
 </body></html>`))
 if err != nil {
  t.Fatal(err)
 }
 for _, selector := range []string{
  `#optgroup-empty-first:valid`,
  `#optgroup-disabled-first:invalid`,
  `#optgroup-disabled-then-enabled:valid`,
  `#optgroup-before-direct-placeholder:invalid`,
 } {
  if got := findCSSMatch(doc.root, selector); got == nil {
   t.Errorf("findCSSMatch(%q) = nil, want match", selector)
  }
 }
}

func TestCSSRequiredSelectEffectiveExplicitSelection(t *testing.T) {
 doc, err := parseDocument(strings.NewReader(`<html><body>
  <select id="last-selected-non-placeholder" required=""><option value="" selected="">Choose</option><option value="a" selected="">A</option></select>
  <select id="last-selected-placeholder" required=""><optgroup><option value="a" selected="">A</option></optgroup><option value="" selected="">Choose</option></select>
  <select id="multiple-selected-options" multiple="" required=""><option value="" selected="">Empty</option><option value="a" selected="">A</option></select>
 </body></html>`))
 if err != nil {
  t.Fatal(err)
 }
 for _, selector := range []string{
  `#last-selected-non-placeholder:valid`,
  `#last-selected-placeholder:invalid`,
  `#multiple-selected-options:valid`,
 } {
  if got := findCSSMatch(doc.root, selector); got == nil {
   t.Errorf("findCSSMatch(%q) = nil, want match", selector)
  }
 }
}

func TestCSSRequiredSelectDoesNotCountNestedOptgroupOptions(t *testing.T) {
 newSelect := func(withPlaceholder bool) *xhtml.Node {
  selectNode := &xhtml.Node{
   Type: xhtml.ElementNode,
   Data: "select",
   Attr: []xhtml.Attribute{{Key: "required"}},
  }
  if withPlaceholder {
   selectNode.AppendChild(&xhtml.Node{
    Type: xhtml.ElementNode,
    Data: "option",
    Attr: []xhtml.Attribute{{Key: "value", Val: ""}, {Key: "selected"}},
   })
  }
  outerGroup := &xhtml.Node{Type: xhtml.ElementNode, Data: "optgroup"}
  wrapper := &xhtml.Node{Type: xhtml.ElementNode, Data: "div"}
  nestedGroup := &xhtml.Node{Type: xhtml.ElementNode, Data: "optgroup"}
  nestedGroup.AppendChild(&xhtml.Node{
   Type: xhtml.ElementNode,
   Data: "option",
   Attr: []xhtml.Attribute{{Key: "value", Val: "nested"}, {Key: "selected"}},
  })
  wrapper.AppendChild(nestedGroup)
  outerGroup.AppendChild(wrapper)
  selectNode.AppendChild(outerGroup)
  return selectNode
 }

 t.Run("nested optgroup option cannot satisfy required select", func(t *testing.T) {
  if isCSSStaticallyValidControl(newSelect(false)) {
   t.Fatal("nested optgroup option must not satisfy required select")
  }
 })

 t.Run("nested optgroup selected option cannot override placeholder", func(t *testing.T) {
  if isCSSStaticallyValidControl(newSelect(true)) {
   t.Fatal("nested optgroup option must not override empty placeholder")
  }
 })
}

func TestCSSRangePseudoClassesUseSanitizedDefaultAndClampedValues(t *testing.T) {
 doc, err := parseDocument(strings.NewReader(`<html><body>
  <input id="range-no-value" type="range">
  <input id="range-empty-value" type="range" value="">
  <input id="range-invalid-value" type="range" value="not-a-number">
  <input id="range-custom-default" type="range" min="10" max="20">
  <input id="range-clamp-low" type="range" min="10" max="20" value="-5">
  <input id="range-clamp-high" type="range" min="10" max="20" value="30">
  <input id="range-reversed-bounds" type="range" min="20" max="10">
  <input id="number-no-value" type="number" min="0" max="100">
 </body></html>`))
 if err != nil { t.Fatal(err) }

 for _, selector := range []string{
  `#range-no-value:in-range:valid`,
  `#range-empty-value:in-range:valid`,
  `#range-invalid-value:in-range:valid`,
  `#range-custom-default:in-range:valid`,
  `#range-clamp-low:in-range:valid`,
  `#range-clamp-high:in-range:valid`,
  `#range-reversed-bounds:in-range:valid`,
  `#number-no-value:not(:in-range):valid`,
 } {
  if got := findCSSMatch(doc.root, selector); got == nil {
   t.Errorf("findCSSMatch(%q) = nil, want a match", selector)
  }
 }
 for _, selector := range []string{
  `#range-no-value:out-of-range`,
  `#range-empty-value:out-of-range`,
  `#range-invalid-value:out-of-range`,
  `#range-custom-default:out-of-range`,
  `#range-clamp-low:out-of-range`,
  `#range-clamp-high:out-of-range`,
  `#range-reversed-bounds:out-of-range`,
 } {
  if got := findCSSMatch(doc.root, selector); got != nil {
   t.Errorf("findCSSMatch(%q) unexpectedly matched", selector)
  }
 }
}


func TestCSSStructuralOfTypePseudoClassesCountNamespacesSeparately(t *testing.T) {
	root := &xhtml.Node{Type: xhtml.DocumentNode}
	parent := &xhtml.Node{Type: xhtml.ElementNode, Data: "section"}
	root.AppendChild(parent)
	parent.AppendChild(&xhtml.Node{Type: xhtml.ElementNode, Data: "div", Namespace: "svg", Attr: []xhtml.Attribute{{Key: "id", Val: "svg-first"}}})
	parent.AppendChild(&xhtml.Node{Type: xhtml.ElementNode, Data: "div", Attr: []xhtml.Attribute{{Key: "id", Val: "html-first"}}})
	parent.AppendChild(&xhtml.Node{Type: xhtml.ElementNode, Data: "div", Namespace: "math", Attr: []xhtml.Attribute{{Key: "id", Val: "math-only"}}})
	parent.AppendChild(&xhtml.Node{Type: xhtml.ElementNode, Data: "div", Attr: []xhtml.Attribute{{Key: "id", Val: "html-last"}}})
	parent.AppendChild(&xhtml.Node{Type: xhtml.ElementNode, Data: "span", Attr: []xhtml.Attribute{{Key: "id", Val: "html-span"}}})

	for _, tc := range []struct {
		selector string
		wantID   string
	}{
		{"#svg-first:first-of-type", "svg-first"},
		{"#html-first:first-of-type", "html-first"},
		{"#math-only:only-of-type", "math-only"},
		{"#html-last:last-of-type", "html-last"},
		{"#html-span:only-of-type", "html-span"},
	} {
		got := findCSSMatch(root, tc.selector)
		if got == nil || attribute(got, "id") != tc.wantID {
			t.Errorf("%s matched %v, want id=%s", tc.selector, got, tc.wantID)
		}
	}

	for _, selector := range []string{
		"#html-first:last-of-type",
		"#html-first:only-of-type",
		"#html-last:first-of-type",
		"#html-last:only-of-type",
	} {
		if got := findCSSMatch(root, selector); got != nil {
			t.Errorf("%s unexpectedly matched id=%s", selector, attribute(got, "id"))
		}
	}
}


func TestCSSNamespaceDeclarationsAreScopedPerStylesheetRule(t *testing.T) {
	rules := parseCSS("@namespace svg \"urn:svg\";\n@namespace math url(\"urn:math\");\n@namespace \"urn:default\";\nsvg|rect { color: red; }\n@namespace svg \"urn:svg-v2\";\nsvg|circle { color: blue; }", 0)
	if len(rules) != 2 {
		t.Fatalf("parseCSS returned %d rules, want 2", len(rules))
	}
	if got := rules[0].namespaces["svg"]; got != "urn:svg" {
		t.Errorf("first rule svg namespace = %q, want urn:svg", got)
	}
	if got := rules[0].namespaces["math"]; got != "urn:math" {
		t.Errorf("first rule math namespace = %q, want urn:math", got)
	}
	if rules[0].defaultNamespace == nil || *rules[0].defaultNamespace != "urn:default" {
		t.Errorf("first rule default namespace = %v, want urn:default", rules[0].defaultNamespace)
	}
	if got := rules[1].namespaces["svg"]; got != "urn:svg" {
		t.Errorf("late namespace declaration changed second rule svg namespace to %q, want urn:svg", got)
	}
	if got := rules[0].namespaces["svg"]; got != "urn:svg" {
		t.Errorf("later namespace declaration mutated earlier rule: got %q", got)
	}
	if rules[1].defaultNamespace == nil || *rules[1].defaultNamespace != "urn:default" {
		t.Errorf("second rule default namespace = %v, want urn:default", rules[1].defaultNamespace)
	}
}

func TestParseCSSNamespaceAtRuleForms(t *testing.T) {
	for _, tc := range []struct {
		statement string
		prefix string
		uri string
		isDefault bool
		ok bool
	}{
		{"@namespace svg \"urn:svg\"", "svg", "urn:svg", false, true},
		{"@namespace math url(urn:math)", "math", "urn:math", false, true},
		{"@namespace \"urn:default\"", "", "urn:default", true, true},
		{"@namespace x \"urn:x\"", "x", "urn:x", false, true},
		{"@namespace 1bad \"urn:bad\"", "", "", false, false},
		{"@namespace svg", "", "", false, false},
	} {
		prefix, uri, isDefault, ok := parseCSSNamespaceAtRule(tc.statement)
		if prefix != tc.prefix || uri != tc.uri || isDefault != tc.isDefault || ok != tc.ok {
			t.Errorf("parseCSSNamespaceAtRule(%q) = (%q, %q, %v, %v), want (%q, %q, %v, %v)",
				tc.statement, prefix, uri, isDefault, ok, tc.prefix, tc.uri, tc.isDefault, tc.ok)
		}
	}
}


func TestCSSNamespaceQualifiedTypeSelectors(t *testing.T) {
	root := &xhtml.Node{Type: xhtml.DocumentNode}
	svgRect := &xhtml.Node{Type: xhtml.ElementNode, Data: "rect", Namespace: "urn:svg", Attr: []xhtml.Attribute{{Key: "id", Val: "svg-rect"}}}
	mathRect := &xhtml.Node{Type: xhtml.ElementNode, Data: "rect", Namespace: "urn:math", Attr: []xhtml.Attribute{{Key: "id", Val: "math-rect"}}}
	htmlRect := &xhtml.Node{Type: xhtml.ElementNode, Data: "rect", Attr: []xhtml.Attribute{{Key: "id", Val: "html-rect"}}}
	svgCircle := &xhtml.Node{Type: xhtml.ElementNode, Data: "circle", Namespace: "urn:svg", Attr: []xhtml.Attribute{{Key: "id", Val: "svg-circle"}}}
	root.AppendChild(svgRect)
	root.AppendChild(mathRect)
	root.AppendChild(htmlRect)
	root.AppendChild(svgCircle)

	rules := parseCSS("@namespace svg \"urn:svg\"; @namespace math \"urn:math\"; @namespace \"\";"+
		"svg|rect { color: red; } *|rect { color: green; } |rect { color: blue; }"+
		"svg|* { color: purple; } rect { color: black; }", 0)
	if len(rules) != 5 {
		t.Fatalf("parseCSS returned %d rules, want 5", len(rules))
	}
	for _, tc := range []struct {
		rule int
		node *xhtml.Node
		want bool
	}{
		{0, svgRect, true}, {0, mathRect, false}, {0, htmlRect, false},
		{1, svgRect, true}, {1, mathRect, true}, {1, htmlRect, true},
		{2, svgRect, false}, {2, mathRect, false}, {2, htmlRect, true},
		{3, svgRect, true}, {3, mathRect, false}, {3, htmlRect, false}, {3, svgCircle, true},
		{4, svgRect, false}, {4, mathRect, false}, {4, htmlRect, true},
	} {
		got := rules[tc.rule].selectors[0].matches(tc.node)
		if got != tc.want {
			t.Errorf("rule %d selector %q matches #%s = %v, want %v",
				tc.rule, rules[tc.rule].selectors[0].parts, attribute(tc.node, "id"), got, tc.want)
		}
	}
}

func TestCSSNamespaceContextPropagatesIntoFunctionalPseudoClasses(t *testing.T) {
	svgRect := &xhtml.Node{Type: xhtml.ElementNode, Data: "rect", Namespace: "urn:svg"}
	mathRect := &xhtml.Node{Type: xhtml.ElementNode, Data: "rect", Namespace: "urn:math"}
	rules := parseCSS("@namespace svg \"urn:svg\"; @namespace math \"urn:math\";"+
		"*|rect:is(svg|rect) { color: red; } *|rect:not(math|rect) { color: blue; }", 0)
	if len(rules) != 2 {
		t.Fatalf("parseCSS returned %d rules, want 2", len(rules))
	}
	if !rules[0].selectors[0].matches(svgRect) || rules[0].selectors[0].matches(mathRect) {
		t.Error(":is() did not inherit the stylesheet namespace bindings")
	}
	if rules[1].selectors[0].matches(mathRect) || !rules[1].selectors[0].matches(svgRect) {
		t.Error(":not() did not inherit the stylesheet namespace bindings")
	}
}


func TestCSSNamespaceQualifiedAttributeSelectors(t *testing.T) {
	svg := &xhtml.Node{Type: xhtml.ElementNode, Data: "use", Namespace: "urn:svg", Attr: []xhtml.Attribute{
		{Namespace: "xlink", Key: "href", Val: "#shape"},
		{Namespace: "urn:custom", Key: "data", Val: "yes"},
		{Key: "id", Val: "svg-use"},
	}}
	math := &xhtml.Node{Type: xhtml.ElementNode, Data: "mi", Namespace: "urn:math", Attr: []xhtml.Attribute{
		{Namespace: "urn:custom", Key: "data", Val: "no"},
		{Key: "href", Val: "#plain"},
		{Key: "id", Val: "math-mi"},
	}}
	rules := parseCSS("@namespace xlink \"http://www.w3.org/1999/xlink\";"+
		"@namespace custom \"urn:custom\";"+
		"[xlink|href] { color: red; } [custom|data] { color: blue; }"+
		"[*|href] { color: green; } [|href] { color: black; }"+
		"[href] { color: purple; } [custom|data=\"yes\"] { color: orange; }", 0)
	if len(rules) != 6 {
		t.Fatalf("parseCSS returned %d rules, want 6", len(rules))
	}
	for _, tc := range []struct {
		rule int
		node *xhtml.Node
		want bool
	}{
		{0, svg, true}, {0, math, false},
		{1, svg, true}, {1, math, true},
		{2, svg, true}, {2, math, true},
		{3, svg, false}, {3, math, true},
		{4, svg, false}, {4, math, true},
		{5, svg, true}, {5, math, false},
	} {
		got := rules[tc.rule].selectors[0].matches(tc.node)
		if got != tc.want {
			t.Errorf("attribute selector %q on %s = %v, want %v",
				rules[tc.rule].selectors[0].parts, tc.node.Data, got, tc.want)
		}
	}
}

func TestCSSNamespaceQualifiedAttributeSelectorsPreserveDashMatchAndEscapedPipes(t *testing.T) {
	node := &xhtml.Node{Type: xhtml.ElementNode, Data: "div", Attr: []xhtml.Attribute{
		{Key: "data-lang", Val: "en-US"},
		{Key: "data|token", Val: "present"},
	}}
	for _, selector := range []string{"[data-lang|=en]", "[data\\|token]"} {
		if !matchesCSSCompound(node, selector) {
			t.Errorf("matchesCSSCompound(%q) = false, want true", selector)
		}
	}
}


func TestCSSAttributeNamespaceContextPropagatesIntoFunctionalPseudoClasses(t *testing.T) {
	withXLink := &xhtml.Node{Type: xhtml.ElementNode, Data: "use", Namespace: "urn:svg", Attr: []xhtml.Attribute{
		{Namespace: "xlink", Key: "href", Val: "#shape"},
	}}
	withoutXLink := &xhtml.Node{Type: xhtml.ElementNode, Data: "use", Namespace: "urn:svg", Attr: []xhtml.Attribute{
	}}
	rules := parseCSS("@namespace xlink \"http://www.w3.org/1999/xlink\";"+
		"*|use:is([xlink|href]) { color: red; }"+
		"*|use:not([xlink|href]) { color: blue; }", 0)
	if len(rules) != 2 {
		t.Fatalf("parseCSS returned %d rules, want 2", len(rules))
	}
	if !rules[0].selectors[0].matches(withXLink) || rules[0].selectors[0].matches(withoutXLink) {
		t.Error(":is() did not inherit attribute namespace bindings")
	}
	if rules[1].selectors[0].matches(withXLink) || !rules[1].selectors[0].matches(withoutXLink) {
		t.Error(":not() did not inherit attribute namespace bindings")
	}
}


func TestCSSNamespaceQualifiedUniversalSelectorSpecificity(t *testing.T) {
	for _, tc := range []struct {
		selector string
		types int
		classes int
	}{
		{"svg|rect", 1, 0},
		{"*|rect", 1, 0},
		{"|rect", 1, 0},
		{"svg|*", 0, 0},
		{"*|*", 0, 0},
		{"svg|*.active", 0, 1},
	} {
		selectors := parseSelectorList(tc.selector)
		if len(selectors) != 1 {
			t.Fatalf("parseSelectorList(%q) returned %d selectors", tc.selector, len(selectors))
		}
		got := selectorSpecificity(selectors[0])
		if got.types != tc.types || got.classes != tc.classes {
			t.Errorf("selectorSpecificity(%q) = types:%d classes:%d, want types:%d classes:%d",
				tc.selector, got.types, got.classes, tc.types, tc.classes)
		}
	}
}


func TestCSSNamespaceDeclarationsFollowStylesheetPreludeOrdering(t *testing.T) {
	rules := parseCSS("@import \"base.css\"; @namespace svg \"urn:svg\";"+
		"svg|rect { color: red; } @namespace svg \"urn:late\"; svg|circle { color: blue; }", 0)
	if len(rules) != 2 {
		t.Fatalf("parseCSS returned %d rules, want 2", len(rules))
	}
	for index, rule := range rules {
		if got := rule.namespaces["svg"]; got != "urn:svg" {
			t.Errorf("rule %d svg namespace = %q, want urn:svg", index, got)
		}
	}

	root := &xhtml.Node{Type: xhtml.DocumentNode}
	for _, stylesheet := range []string{
		"@namespace p \"urn:first\"; p|item { color: red; }",
		"@namespace p \"urn:second\"; p|item { color: blue; }",
	} {
		style := &xhtml.Node{Type: xhtml.ElementNode, Data: "style"}
		style.AppendChild(&xhtml.Node{Type: xhtml.TextNode, Data: stylesheet})
		root.AppendChild(style)
	}
	collected := collectCSSRules(root)
	if len(collected) != 2 {
		t.Fatalf("collectCSSRules returned %d rules, want 2", len(collected))
	}
	if collected[0].namespaces["p"] != "urn:first" || collected[1].namespaces["p"] != "urn:second" {
		t.Errorf("style elements leaked namespace bindings: first=%v second=%v",
			collected[0].namespaces, collected[1].namespaces)
	}
}


func TestCSSNamespacePreludeImportOrdering(t *testing.T) {
	for _, tc := range []struct {
		name   string
		source string
		want   map[string]string
	}{
		{
			name:   "charset then imports then namespaces",
			source: `@charset "utf-8"; @import url("theme.css"); @namespace svg "urn:svg"; @namespace math "urn:math"; svg|rect { color: red; }`,
			want:   map[string]string{"svg": "urn:svg", "math": "urn:math"},
		},
		{
			name:   "imports before namespaces",
			source: `@import url("theme.css"); @namespace svg "urn:svg"; svg|rect { color: red; }`,
			want:   map[string]string{"svg": "urn:svg"},
		},
		{
			name:   "late import closes namespace prelude",
			source: `@namespace svg "urn:svg"; @import url("late.css"); @namespace svg "urn:late"; svg|rect { color: red; }`,
			want:   map[string]string{"svg": "urn:svg"},
		},
		{
			name:   "charset after import is invalid",
			source: `@import url("theme.css"); @charset "utf-8"; @namespace svg "urn:svg"; svg|rect { color: red; }`,
			want:   map[string]string{},
		},
		{
			name:   "duplicate charset closes prelude",
			source: `@charset "utf-8"; @charset "utf-16"; @namespace svg "urn:svg"; svg|rect { color: red; }`,
			want:   map[string]string{},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rules := parseCSS(tc.source, 0)
			if len(rules) != 1 {
				t.Fatalf("parseCSS returned %d rules, want 1", len(rules))
			}
			if len(rules[0].namespaces) != len(tc.want) {
				t.Fatalf("namespace bindings = %#v, want %#v", rules[0].namespaces, tc.want)
			}
			for prefix, want := range tc.want {
				if got := rules[0].namespaces[prefix]; got != want {
					t.Errorf("namespace %q = %q, want %q", prefix, got, want)
				}
			}
		})
	}
}


func TestCSSNthChildSelectorFiltersInheritNamespaceContext(t *testing.T) {
	parent := &xhtml.Node{Type: xhtml.ElementNode, Data: "section"}
	htmlRect := &xhtml.Node{Type: xhtml.ElementNode, Data: "rect", Attr: []xhtml.Attribute{{Key: "id", Val: "html"}}}
	svgFirst := &xhtml.Node{Type: xhtml.ElementNode, Data: "rect", Namespace: "urn:svg", Attr: []xhtml.Attribute{{Key: "id", Val: "svg-first"}}}
	svgLast := &xhtml.Node{Type: xhtml.ElementNode, Data: "rect", Namespace: "urn:svg", Attr: []xhtml.Attribute{{Key: "id", Val: "svg-last"}}}
	parent.AppendChild(htmlRect)
	parent.AppendChild(svgFirst)
	parent.AppendChild(svgLast)

	namespaces := map[string]string{"svg": "urn:svg"}
	for _, tc := range []struct {
		node     *xhtml.Node
		selector string
		want     bool
	}{
		{svgFirst, ":nth-child(1 of svg|rect)", true},
		{svgLast, ":nth-child(2 of svg|rect)", true},
		{svgLast, ":nth-last-child(1 of svg|rect)", true},
		{htmlRect, ":nth-child(1 of svg|rect)", false},
	} {
		if got := matchesCSSCompoundWithNamespaces(tc.node, tc.selector, namespaces, nil); got != tc.want {
			t.Errorf("matchesCSSCompoundWithNamespaces(%s, %q) = %v, want %v", attribute(tc.node, "id"), tc.selector, got, tc.want)
		}
	}
}

func TestCSSNthChildSelectorFiltersInheritDefaultNamespace(t *testing.T) {
	parent := &xhtml.Node{Type: xhtml.ElementNode, Data: "section"}
	htmlRect := &xhtml.Node{Type: xhtml.ElementNode, Data: "rect", Attr: []xhtml.Attribute{{Key: "id", Val: "html"}}}
	svgRect := &xhtml.Node{Type: xhtml.ElementNode, Data: "rect", Namespace: "urn:svg", Attr: []xhtml.Attribute{{Key: "id", Val: "svg"}}}
	parent.AppendChild(htmlRect)
	parent.AppendChild(svgRect)

	defaultNamespace := "urn:svg"
	if !matchesCSSCompoundWithNamespaces(svgRect, ":nth-child(1 of rect)", nil, &defaultNamespace) {
		t.Fatal("default namespace was not applied to the nth-child selector filter")
	}
	if matchesCSSCompoundWithNamespaces(htmlRect, ":nth-child(1 of rect)", nil, &defaultNamespace) {
		t.Fatal("HTML sibling unexpectedly matched a default-namespaced nth-child filter")
	}
}


func TestCSSNthOfTypeCountsNamespacesSeparately(t *testing.T) {
	parent := &xhtml.Node{Type: xhtml.ElementNode, Data: "section"}
	htmlFirst := &xhtml.Node{Type: xhtml.ElementNode, Data: "rect", Attr: []xhtml.Attribute{{Key: "id", Val: "html-first"}}}
	svgFirst := &xhtml.Node{Type: xhtml.ElementNode, Data: "rect", Namespace: "urn:svg", Attr: []xhtml.Attribute{{Key: "id", Val: "svg-first"}}}
	mathOnly := &xhtml.Node{Type: xhtml.ElementNode, Data: "rect", Namespace: "urn:math", Attr: []xhtml.Attribute{{Key: "id", Val: "math-only"}}}
	svgLast := &xhtml.Node{Type: xhtml.ElementNode, Data: "rect", Namespace: "urn:svg", Attr: []xhtml.Attribute{{Key: "id", Val: "svg-last"}}}
	htmlLast := &xhtml.Node{Type: xhtml.ElementNode, Data: "rect", Attr: []xhtml.Attribute{{Key: "id", Val: "html-last"}}}
	for _, child := range []*xhtml.Node{htmlFirst, svgFirst, mathOnly, svgLast, htmlLast} {
		parent.AppendChild(child)
	}

	for _, tc := range []struct {
		node     *xhtml.Node
		selector string
		want     bool
	}{
		{htmlFirst, ":nth-of-type(1)", true},
		{htmlLast, ":nth-of-type(2)", true},
		{svgFirst, ":nth-of-type(1)", true},
		{svgLast, ":nth-of-type(2)", true},
		{svgLast, ":nth-last-of-type(1)", true},
		{mathOnly, ":nth-of-type(1)", true},
		{mathOnly, ":nth-last-of-type(1)", true},
		{svgFirst, ":nth-of-type(2)", false},
		{htmlFirst, ":nth-last-of-type(1)", false},
	} {
		if got := matchesCSSCompoundWithNamespaces(tc.node, tc.selector, nil, nil); got != tc.want {
			t.Errorf("matchesCSSCompoundWithNamespaces(%s, %q) = %v, want %v", attribute(tc.node, "id"), tc.selector, got, tc.want)
		}
	}
}


func TestCSSAtRuleKeywordsAreASCIIcaseInsensitive(t *testing.T) {
	rules := parseCSS(`@CHARSET "utf-8"; @IMPORT url("theme.css"); @NAMESPACE svg "urn:svg"; svg|rect { color: red; }`, 0)
	if len(rules) != 1 {
		t.Fatalf("parseCSS returned %d rules, want 1", len(rules))
	}
	if got := rules[0].namespaces["svg"]; got != "urn:svg" {
		t.Errorf("uppercase @NAMESPACE binding = %q, want urn:svg", got)
	}
	if prefix, uri, isDefault, ok := parseCSSNamespaceAtRule(`@NaMeSpAcE svg "urn:mixed"`); !ok || prefix != "svg" || uri != "urn:mixed" || isDefault {
		t.Errorf("mixed-case @namespace parsed as (%q, %q, %v, %v)", prefix, uri, isDefault, ok)
	}
}

func TestCSSAtRuleKeywordRequiresExactBoundary(t *testing.T) {
	for _, statement := range []string{
		`@namespacex svg "urn:fake"`,
		`@namespace-extra svg "urn:fake"`,
		`@namespacex "urn:fake"`,
	} {
		if _, _, _, ok := parseCSSNamespaceAtRule(statement); ok {
			t.Errorf("parseCSSNamespaceAtRule accepted keyword lookalike %q", statement)
		}
	}
	rules := parseCSS(`@namespacex svg "urn:fake"; @namespace svg "urn:real"; svg|rect { color: red; }`, 0)
	if len(rules) != 1 {
		t.Fatalf("parseCSS returned %d rules, want 1", len(rules))
	}
	if _, exists := rules[0].namespaces["svg"]; exists {
		t.Errorf("keyword lookalike incorrectly kept the namespace prelude open: %#v", rules[0].namespaces)
	}
}


func TestCSSNamespaceAtRuleURLFunctionIsASCIIcaseInsensitive(t *testing.T) {
	for _, tc := range []struct {
		statement string
		wantURI   string
	}{
		{`@namespace svg URL(urn:svg)`, "urn:svg"},
		{`@namespace svg Url("urn:svg:quoted")`, "urn:svg:quoted"},
		{`@namespace svg uRl(urn:svg:mixed)`, "urn:svg:mixed"},
	} {
		prefix, uri, isDefault, ok := parseCSSNamespaceAtRule(tc.statement)
		if !ok || prefix != "svg" || uri != tc.wantURI || isDefault {
			t.Errorf("parseCSSNamespaceAtRule(%q) = (%q, %q, %v, %v), want (svg, %q, false, true)", tc.statement, prefix, uri, isDefault, ok, tc.wantURI)
		}
	}
}

func TestCSSNamespaceAtRuleRejectsMalformedURLFunction(t *testing.T) {
	for _, statement := range []string{
		`@namespace svg URL(urn:svg`,
		`@namespace svg URL`,
		`@namespace svg url()`,
	} {
		if _, _, _, ok := parseCSSNamespaceAtRule(statement); ok {
			t.Errorf("parseCSSNamespaceAtRule(%q) = ok, want false", statement)
		}
	}
}


func TestCSSNamespaceAtRuleDecodesEscapedUnquotedURLValues(t *testing.T) {
	for _, tc := range []struct {
		statement string
		wantURI   string
	}{
		{`@namespace svg url(urn:svg\:v1)`, "urn:svg:v1"},
		{`@namespace svg url(urn\3a svg)`, "urn:svg"},
		{`@namespace svg URL(urn:svg\2f v2)`, "urn:svg/v2"},
	} {
		prefix, uri, isDefault, ok := parseCSSNamespaceAtRule(tc.statement)
		if !ok || prefix != "svg" || uri != tc.wantURI || isDefault {
			t.Errorf("parseCSSNamespaceAtRule(%q) = (%q, %q, %v, %v), want (svg, %q, false, true)", tc.statement, prefix, uri, isDefault, ok, tc.wantURI)
		}
	}
}

func TestCSSNamespaceAtRuleRejectsMalformedUnquotedURLEscapes(t *testing.T) {
	for _, statement := range []string{
		`@namespace svg url(urn:svg\)`,
	} {
		if _, _, _, ok := parseCSSNamespaceAtRule(statement); ok {
			t.Errorf("parseCSSNamespaceAtRule(%q) = ok, want false", statement)
		}
	}
}


func TestCSSAtRuleKeywordsDecodeEscapedIdentifiers(t *testing.T) {
	for _, tc := range []struct {
		statement string
		wantName  string
	}{
		{`@\6e amespace svg "urn:hex"`, "namespace"},
		{`@n\61 mespace svg "urn:simple"`, "namespace"},
		{`@\69mport url("theme.css")`, "import"},
		{`@\63 harset "utf-8"`, "charset"},
	} {
		if got := cssAtRuleName(tc.statement); got != tc.wantName {
			t.Errorf("cssAtRuleName(%q) = %q, want %q", tc.statement, got, tc.wantName)
		}
	}
}

func TestCSSNamespaceAtRuleUsesDecodedKeywordBoundary(t *testing.T) {
	for _, statement := range []string{
		`@\6e amespace svg "urn:hex";`,
		`@n\61 mespace svg "urn:simple";`,
	} {
		prefix, uri, isDefault, ok := parseCSSNamespaceAtRule(statement)
		if !ok || prefix != "svg" || uri == "" || isDefault {
			t.Errorf("parseCSSNamespaceAtRule(%q) = (%q, %q, %v, %v), want decoded namespace declaration", statement, prefix, uri, isDefault, ok)
		}
	}
	rules := parseCSS(`@\6e amespace svg "urn:escaped"; svg|rect { color: red; }`, 0)
	if len(rules) != 1 || rules[0].namespaces["svg"] != "urn:escaped" {
		t.Fatalf("escaped @namespace did not bind stylesheet prefix: %#v", rules)
	}
}

func TestCSSAtRuleNameRejectsMalformedTrailingEscape(t *testing.T) {
	if got := cssAtRuleName("@namespace\\"); got != "" {
		t.Fatalf("cssAtRuleName with trailing escape = %q, want empty", got)
	}
}


func TestCSSNamespaceAtRuleAcceptsEscapedURLTokenCharacters(t *testing.T) {
	for _, tc := range []struct {
		statement string
		wantURI   string
	}{
		{`@namespace svg url(urn:svg\20 v1)`, "urn:svg v1"},
		{`@namespace svg url(urn:svg\28 v1\29)`, "urn:svg(v1)"},
		{`@namespace svg url(urn:svg\22 v1)`, "urn:svg\"v1"},
	} {
		prefix, uri, isDefault, ok := parseCSSNamespaceAtRule(tc.statement)
		if !ok || prefix != "svg" || uri != tc.wantURI || isDefault {
			t.Errorf("parseCSSNamespaceAtRule(%q) = (%q, %q, %v, %v), want (svg, %q, false, true)", tc.statement, prefix, uri, isDefault, ok, tc.wantURI)
		}
	}
}

func TestCSSNamespaceAtRuleRejectsForbiddenRawURLTokenCharacters(t *testing.T) {
	for _, statement := range []string{
		`@namespace svg url(urn:svg value)`,
		`@namespace svg url(urn:svg"value)`,
		`@namespace svg url(urn:svg'value)`,
		`@namespace svg url(urn:svg(value))`,
		`@namespace svg url(urn:svg)value)`,
	} {
		if _, _, _, ok := parseCSSNamespaceAtRule(statement); ok {
			t.Errorf("parseCSSNamespaceAtRule(%q) = ok, want false", statement)
		}
	}
}


func TestCSSNamespaceAtRuleTokenizesEscapedPrefixes(t *testing.T) {
	for _, statement := range []string{
		`@namespace s\76 g "urn:svg"`,
		`@namespace \73 vg "urn:svg"`,
		`@namespace s\vg "urn:svg"`,
	} {
		prefix, uri, isDefault, ok := parseCSSNamespaceAtRule(statement)
		if !ok || prefix != "svg" || uri != "urn:svg" || isDefault {
			t.Errorf("parseCSSNamespaceAtRule(%q) = (%q, %q, %v, %v), want (svg, urn:svg, false, true)", statement, prefix, uri, isDefault, ok)
		}
	}
}

func TestCSSEscapedNamespacePrefixMatchesStylesheetSelector(t *testing.T) {
	rules := parseCSS(`@namespace s\76 g "urn:svg"; s\76 g|rect { color: red; }`, 0)
	if len(rules) != 1 {
		t.Fatalf("parseCSS returned %d rules, want 1", len(rules))
	}
	if got := rules[0].namespaces["svg"]; got != "urn:svg" {
		t.Fatalf("escaped namespace prefix binding = %q, want urn:svg", got)
	}
	node := &xhtml.Node{Type: xhtml.ElementNode, Data: "rect", Namespace: "urn:svg"}
	if !rules[0].selectors[0].matches(node) {
		t.Fatal("selector using escaped namespace prefix did not match the SVG element")
	}
}


func TestCSSNamespaceQuotedURIRejectsRawNewlines(t *testing.T) {
	for _, statement := range []string{
		`@namespace "urn:raw` + "\n" + `newline";`,
		`@namespace "urn:raw` + "\r" + `newline";`,
		`@namespace "urn:raw` + "\f" + `newline";`,
		`@namespace url("urn:raw` + "\n" + `newline");`,
		`@namespace url("urn:raw` + "\r" + `newline");`,
		`@namespace url("urn:raw` + "\f" + `newline");`,
	} {
		if _, _, _, ok := parseCSSNamespaceAtRule(statement); ok {
			t.Errorf("parseCSSNamespaceAtRule(%q) = ok, want false", statement)
		}
	}
}

func TestCSSNamespaceQuotedURIAllowsEscapedLineContinuations(t *testing.T) {
	for _, statement := range []string{
		`@namespace "urn:line\
continuation";`,
		`@namespace url("urn:line\
continuation");`,
	} {
		_, uri, isDefault, ok := parseCSSNamespaceAtRule(statement)
		if !ok || !isDefault || uri != "urn:linecontinuation" {
			t.Errorf("parseCSSNamespaceAtRule(%q) = (%q, %v, %v), want (urn:linecontinuation, true, true)", statement, uri, isDefault, ok)
		}
	}
}


func TestCSSNamespaceQuotedURIRejectsUnescapedMatchingQuotes(t *testing.T) {
	for _, statement := range []string{
		`@namespace "urn:raw"quote";`,
		`@namespace 'urn:raw'quote';`,
		`@namespace url("urn:raw"quote");`,
		`@namespace url('urn:raw'quote');`,
	} {
		if _, _, _, ok := parseCSSNamespaceAtRule(statement); ok {
			t.Errorf("parseCSSNamespaceAtRule(%q) = ok, want false", statement)
		}
	}
}

func TestCSSNamespaceQuotedURIAcceptsEscapedAndOppositeQuotes(t *testing.T) {
	for _, tc := range []struct {
		statement string
		wantURI   string
	}{
		{`@namespace "urn:escaped\"quote";`, `urn:escaped"quote`},
		{`@namespace 'urn:escaped\'quote';`, `urn:escaped'quote`},
		{`@namespace "urn:opposite'quote";`, `urn:opposite'quote`},
		{`@namespace url("urn:escaped\22 quote");`, `urn:escaped"quote`},
	} {
		_, uri, isDefault, ok := parseCSSNamespaceAtRule(tc.statement)
		if !ok || !isDefault || uri != tc.wantURI {
			t.Errorf("parseCSSNamespaceAtRule(%q) = (%q, %v, %v), want (%q, true, true)", tc.statement, uri, isDefault, ok, tc.wantURI)
		}
	}
}


func TestCSSNamespaceAtRuleValidatesLeadingHyphenPrefixes(t *testing.T) {
	for _, statement := range []string{
		`@namespace - "urn:invalid";`,
		`@namespace -1 "urn:invalid";`,
	} {
		if _, _, _, ok := parseCSSNamespaceAtRule(statement); ok {
			t.Errorf("parseCSSNamespaceAtRule(%q) = ok, want false", statement)
		}
	}
	for _, statement := range []string{
		`@namespace -- "urn:double-hyphen";`,
		`@namespace -svg "urn:hyphen-name";`,
		`@namespace -\31 "urn:escaped-digit";`,
	} {
		prefix, uri, isDefault, ok := parseCSSNamespaceAtRule(statement)
		if !ok || isDefault || uri == "" || prefix == "" {
			t.Errorf("parseCSSNamespaceAtRule(%q) = (%q, %q, %v, %v), want valid prefixed namespace", statement, prefix, uri, isDefault, ok)
		}
	}
}


func TestCSSNamespaceAtRuleRecognizesEscapedURLFunctionNames(t *testing.T) {
	for _, statement := range []string{
		`@namespace u\72l(urn:svg)`,
		`@namespace U\72L(urn:svg)`,
		`@namespace u\72 l(urn:svg)`,
		`@namespace u\rl(urn:svg)`,
	} {
		prefix, uri, isDefault, ok := parseCSSNamespaceAtRule(statement)
		if !ok || !isDefault || prefix != "" || uri != "urn:svg" {
			t.Errorf("parseCSSNamespaceAtRule(%q) = (%q, %q, %v, %v), want default urn:svg namespace", statement, prefix, uri, isDefault, ok)
		}
	}
}

func TestCSSNamespaceAtRuleRejectsEscapedURLFunctionLookalikes(t *testing.T) {
	for _, statement := range []string{
		`@namespace u\72x(urn:svg)`,
		`@namespace u\72l (urn:svg)`,
		`@namespace u\72l(urn:svg) trailing`,
	} {
		if _, _, _, ok := parseCSSNamespaceAtRule(statement); ok {
			t.Errorf("parseCSSNamespaceAtRule(%q) = ok, want false", statement)
		}
	}
}

func TestCSSNamespaceURLFunctionAcceptsEscapedFunctionNames(t *testing.T) {
	for _, statement := range []string{
		`@namespace url("urn:literal");`,
			`@namespace u\72l("urn:escaped-hex-middle");`,
			`@namespace \75rl("urn:escaped-hex-leading");`,
			`@namespace U\72L("urn:escaped-mixed-case");`,
			`@namespace p u\72l("urn:prefixed-escaped");`,
	} {
		prefix, uri, isDefault, ok := parseCSSNamespaceAtRule(statement)
		if !ok || uri == "" {
			t.Errorf("parseCSSNamespaceAtRule(%q) = (%q, %q, %v, %v), want valid URL function", statement, prefix, uri, isDefault, ok)
		}
	}
}

func TestCSSNamespaceURLFunctionRejectsEscapedLookalikes(t *testing.T) {
	for _, statement := range []string{
			`@namespace urlx("urn:lookalike");`,
				`@namespace u\72lx("urn:lookalike");`,
				`@namespace xurl("urn:lookalike");`,
				`@namespace u\72l ("urn:not-a-function");`,
				`@namespace u\72l("urn:missing-close";`,
	} {
		if _, _, _, ok := parseCSSNamespaceAtRule(statement); ok {
			t.Errorf("parseCSSNamespaceAtRule(%q) = ok, want false", statement)
		}
	}
}

func FuzzCSSNamespaceAtRuleDeterminism(f *testing.F) {
	for _, seed := range []string{
			`@namespace url("urn:literal");`,
				`@namespace u\72l("urn:escaped-hex");`,
				`@namespace \75rl("urn:escaped-leading");`,
				`@namespace U\72L(urn:unquoted);`,
				`@namespace p u\72l("urn:prefixed");`,
				`@namespace urlx("urn:lookalike");`,
				`@namespace u\72lx("urn:lookalike");`,
				`@namespace u\\ "urn:broken-escape";`,
				`@namespace url("urn:unterminated);`,
				`@namespace url(urn:raw space);`,
				`@namespace "urn:direct";`,
				`@namespace - "urn:invalid-prefix";`,
				`@namespace url("urn:escaped\\22 quote");`,
	} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, source string) {
		if len(source) > 1<<16 {
			t.Skip()
		}
		prefix1, uri1, default1, ok1 := parseCSSNamespaceAtRule(source)
		prefix2, uri2, default2, ok2 := parseCSSNamespaceAtRule(source)
		if prefix1 != prefix2 || uri1 != uri2 || default1 != default2 || ok1 != ok2 {
			t.Fatalf("namespace parsing is not deterministic for %q: first=(%q, %q, %v, %v), second=(%q, %q, %v, %v)", source, prefix1, uri1, default1, ok1, prefix2, uri2, default2, ok2)
		}
	})
}

func TestCSSNamespaceAtRuleURLFunctionTokenBoundaries(t *testing.T) {
	for _, tc := range []struct {
		statement string
		prefix    string
		wantURI   string
		isDefault bool
	}{
		{statement: `@namespace url(urn:svg);`, wantURI: "urn:svg", isDefault: true},
		{statement: `@namespace u\72l(urn:svg);`, wantURI: "urn:svg", isDefault: true},
		{statement: `@namespace svg url(urn:svg);`, prefix: "svg", wantURI: "urn:svg"},
		{statement: `@namespace svg "urn:svg";`, prefix: "svg", wantURI: "urn:svg"},
	} {
		prefix, uri, isDefault, ok := parseCSSNamespaceAtRule(tc.statement)
		if !ok || prefix != tc.prefix || uri != tc.wantURI || isDefault != tc.isDefault {
			t.Errorf("parseCSSNamespaceAtRule(%q) = (%q, %q, %v, %v), want (%q, %q, %v, true)",
				tc.statement, prefix, uri, isDefault, ok, tc.prefix, tc.wantURI, tc.isDefault)
		}
	}
	for _, statement := range []string{
		`@namespace urlx("urn:svg");`,
		`@namespace u\72lx("urn:svg");`,
		`@namespace u\72l ("urn:svg");`,
		`@namespace svg urlx(urn:svg);`,
	} {
		if _, _, _, ok := parseCSSNamespaceAtRule(statement); ok {
			t.Errorf("parseCSSNamespaceAtRule(%q) = ok, want false", statement)
		}
	}
}



func TestCSSNamespaceURLTokenEscapedCharacters(t *testing.T) {
	tests := []struct {
		statement string
		wantURI   string
	}{
		{statement: `@namespace url(urn:svg\20 icon);`, wantURI: "urn:svg icon"},
		{statement: `@namespace url(urn:svg\28 shape);`, wantURI: "urn:svg(shape"},
		{statement: `@namespace url(urn:svg\29);`, wantURI: "urn:svg)"},
	}

	for _, tc := range tests {
		_, uri, isDefault, ok := parseCSSNamespaceAtRule(tc.statement)
		if !ok || !isDefault || uri != tc.wantURI {
			t.Errorf("parseCSSNamespaceAtRule(%q) = (%q, %v, %v), want (%q, true, true)",
				tc.statement, uri, isDefault, ok, tc.wantURI)
		}
	}
}

func TestCSSNamespaceURLTokenRejectsRawForbiddenCharacters(t *testing.T) {
	statements := []string{
		`@namespace url(urn:svg icon);`,
		"@namespace url(urn:svg\ticon);",
		"@namespace url(urn:svg\nicon);",
		`@namespace url(urn:svg"icon);`,
		`@namespace url(urn:svg'icon);`,
		`@namespace url(urn:svg(icon);`,
		`@namespace url(urn:svg)icon);`,
		"@namespace url(urn:svg\x01icon);",
	}

	for _, statement := range statements {
		if _, _, _, ok := parseCSSNamespaceAtRule(statement); ok {
			t.Errorf("parseCSSNamespaceAtRule(%q) = ok, want false", statement)
		}
	}
}


func TestCSSNamespaceDeclarationsApplyLastPrefixAndDefaultBindings(t *testing.T) {
	rules := parseCSS(`@namespace svg "urn:old"; @namespace svg "urn:new"; @namespace "urn:default"; svg|rect, rect { color: red; }`, 0)
	if len(rules) != 1 {
		t.Fatalf("parseCSS returned %d rules, want 1", len(rules))
	}
	if got := rules[0].namespaces["svg"]; got != "urn:new" {
		t.Fatalf("svg namespace binding = %q, want urn:new", got)
	}
	if rules[0].defaultNamespace == nil || *rules[0].defaultNamespace != "urn:default" {
		t.Fatalf("default namespace binding = %v, want urn:default", rules[0].defaultNamespace)
	}
	if len(rules[0].selectors) != 2 {
		t.Fatalf("parsed %d selectors, want 2", len(rules[0].selectors))
	}

	newSVGRect := &xhtml.Node{Type: xhtml.ElementNode, Data: "rect", Namespace: "urn:new"}
	oldSVGRect := &xhtml.Node{Type: xhtml.ElementNode, Data: "rect", Namespace: "urn:old"}
	defaultRect := &xhtml.Node{Type: xhtml.ElementNode, Data: "rect", Namespace: "urn:default"}
	if !rules[0].selectors[0].matches(newSVGRect) || rules[0].selectors[0].matches(oldSVGRect) {
		t.Fatal("explicit svg|rect selector did not use the last prefix binding")
	}
	if !rules[0].selectors[1].matches(defaultRect) || rules[0].selectors[1].matches(newSVGRect) {
		t.Fatal("unprefixed rect selector did not use the default namespace binding")
	}
}

func TestCSSNamespaceDeclarationsAfterQualifiedRuleAreIgnored(t *testing.T) {
	rules := parseCSS(`@namespace svg "urn:svg"; svg|rect { color: red; } @namespace late "urn:late"; late|circle { color: blue; }`, 0)
	if len(rules) != 2 {
		t.Fatalf("parseCSS returned %d rules, want 2", len(rules))
	}
	if got := rules[0].namespaces["svg"]; got != "urn:svg" {
		t.Fatalf("first rule svg namespace binding = %q, want urn:svg", got)
	}
	if _, exists := rules[1].namespaces["late"]; exists {
		t.Fatal("namespace declaration after a qualified rule unexpectedly changed the namespace environment")
	}
	if _, exists := rules[1].namespaces["svg"]; !exists {
		t.Fatal("later rule lost the namespace binding declared in the prelude")
	}
	if rules[1].selectors[0].matches(&xhtml.Node{Type: xhtml.ElementNode, Data: "circle", Namespace: "urn:late"}) {
		t.Fatal("selector matched using a namespace declared after the stylesheet prelude")
	}
}


func TestCSSNamespaceWildcardAndEmptyTypeSelectors(t *testing.T) {
	tests := []struct {
		selector string
		nodeNS   string
		want     bool
	}{
		{selector: "*|rect", nodeNS: "urn:svg", want: true},
		{selector: "*|rect", nodeNS: "", want: true},
		{selector: "|rect", nodeNS: "", want: true},
		{selector: "|rect", nodeNS: "urn:svg", want: false},
		{selector: "svg|rect", nodeNS: "urn:svg", want: true},
		{selector: "svg|rect", nodeNS: "urn:other", want: false},
		{selector: "missing|rect", nodeNS: "urn:svg", want: false},
	}
	namespaces := map[string]string{"svg": "urn:svg"}
	for _, test := range tests {
		t.Run(test.selector+"/"+test.nodeNS, func(t *testing.T) {
			selectors := parseSelectorList(test.selector)
			if len(selectors) != 1 {
				t.Fatalf("parseSelectorList(%q) returned %d selectors, want 1", test.selector, len(selectors))
			}
			selectors[0].namespaces = namespaces
			node := &xhtml.Node{Type: xhtml.ElementNode, Data: "rect", Namespace: test.nodeNS}
			if got := selectors[0].matches(node); got != test.want {
				t.Errorf("selector %q against namespace %q = %v, want %v", test.selector, test.nodeNS, got, test.want)
			}
		})
	}
}

func TestCSSNamespaceWildcardAttributeSelectorMatrix(t *testing.T) {
	node := &xhtml.Node{
		Type:      xhtml.ElementNode,
		Data:      "use",
		Namespace: "urn:svg",
		Attr: []xhtml.Attribute{
			{Namespace: "", Key: "href", Val: "#plain"},
			{Namespace: "http://www.w3.org/1999/xlink", Key: "href", Val: "#linked"},
			{Namespace: "urn:other", Key: "href", Val: "#other"},
		},
	}
	namespaces := map[string]string{"svg": "urn:svg", "xlink": "http://www.w3.org/1999/xlink"}
	tests := []struct {
		selector string
		want     bool
	}{
		{selector: "[href]", want: true},
		{selector: "[|href]", want: true},
		{selector: "[svg|href]", want: false},
		{selector: "[xlink|href]", want: true},
		{selector: "[*|href]", want: true},
		{selector: "[missing|href]", want: false},
		{selector: "[svg|missing]", want: false},
	}
	defaultNamespace := "urn:svg"
	for _, test := range tests {
		t.Run(test.selector, func(t *testing.T) {
			selectors := parseSelectorList(test.selector)
			if len(selectors) != 1 {
				t.Fatalf("parseSelectorList(%q) returned %d selectors, want 1", test.selector, len(selectors))
			}
			selectors[0].namespaces = namespaces
			selectors[0].defaultNamespace = &defaultNamespace
			if got := selectors[0].matches(node); got != test.want {
				t.Errorf("selector %q = %v, want %v", test.selector, got, test.want)
			}
		})
	}
}


func TestCSSNamespaceBindingsPropagateThroughFunctionalSelectors(t *testing.T) {
	svgRect := &xhtml.Node{Type: xhtml.ElementNode, Data: "rect", Namespace: "urn:svg"}
	mathRect := &xhtml.Node{Type: xhtml.ElementNode, Data: "rect", Namespace: "urn:math"}
	parent := &xhtml.Node{Type: xhtml.ElementNode, Data: "g", Namespace: "urn:svg"}
	parent.AppendChild(svgRect)
	parent.AppendChild(mathRect)

	rules := parseCSS(`@namespace svg "urn:svg"; @namespace math "urn:math";
		*|rect:where(svg|rect) { color: red; }
		*|rect:is(math|rect) { color: blue; }
		*|rect:nth-child(1 of svg|rect) { color: green; }
		*|rect:nth-child(1 of math|rect) { color: black; }
		*|g:has(> svg|rect) { color: purple; }
		*|g:has(> math|rect) { color: orange; }`, 0)
	if len(rules) != 6 {
		t.Fatalf("parseCSS returned %d rules, want 6", len(rules))
	}
	assertMatch := func(rule int, node *xhtml.Node, want bool) {
		t.Helper()
		if got := rules[rule].selectors[0].matches(node); got != want {
			t.Errorf("rule %d selector %q on <%s> namespace %q = %v, want %v",
				rule, rules[rule].selectors[0].parts, node.Data, node.Namespace, got, want)
		}
	}
	assertMatch(0, svgRect, true)
	assertMatch(0, mathRect, false)
	assertMatch(1, mathRect, true)
	assertMatch(1, svgRect, false)
	assertMatch(2, svgRect, true)
	assertMatch(2, mathRect, false)
	assertMatch(3, mathRect, true)
	assertMatch(3, svgRect, false)
	assertMatch(4, parent, true)
	assertMatch(5, parent, true)
}



// TestCSSNamespaceAttributeContextPropagatesThroughFunctionalSelectors verifies
// that namespace bindings reach nested attribute selectors, while a default
// element namespace does not change the namespace of unprefixed attributes.
func TestCSSNamespaceAttributeContextPropagatesThroughFunctionalSelectors(t *testing.T) {
	parent := &xhtml.Node{Type: xhtml.ElementNode, Data: "g", Namespace: "urn:svg"}
	xlinkUse := &xhtml.Node{
		Type: xhtml.ElementNode, Data: "use", Namespace: "urn:svg",
		Attr: []xhtml.Attribute{{Namespace: "urn:xlink", Key: "href", Val: "#linked"}},
	}
	plainUse := &xhtml.Node{
		Type: xhtml.ElementNode, Data: "use", Namespace: "urn:svg",
		Attr: []xhtml.Attribute{{Namespace: "", Key: "href", Val: "#plain"}},
	}
	parent.AppendChild(xlinkUse)
	parent.AppendChild(plainUse)

	rules := parseCSS(`@namespace svg "urn:svg";
		@namespace xlink "urn:xlink";
		@namespace "urn:svg";
		svg|use:is([xlink|href]) { color: red; }
		svg|use:where([xlink|href]) { background-color: red; }
		svg|use:not([xlink|href]) { border-color: blue; }
		svg|use:nth-child(1 of :is([xlink|href])) { outline-color: green; }
		use:is([href]) { text-decoration: underline; }`, 0)
	if len(rules) != 5 {
		t.Fatalf("parseCSS returned %d rules, want 5", len(rules))
	}

	cases := []struct {
		rule int
		node *xhtml.Node
		want bool
	}{
		{0, xlinkUse, true}, {0, plainUse, false},
		{1, xlinkUse, true}, {1, plainUse, false},
		{2, xlinkUse, false}, {2, plainUse, true},
		{3, xlinkUse, true}, {3, plainUse, false},
		{4, xlinkUse, false}, {4, plainUse, true},
	}
	for _, tc := range cases {
		if got := rules[tc.rule].selectors[0].matches(tc.node); got != tc.want {
			t.Errorf("rule %d selector %q on attribute namespace %q = %v, want %v",
				tc.rule, rules[tc.rule].selectors[0].parts, tc.node.Attr[0].Namespace, got, tc.want)
		}
	}
}

func TestCSSNamespaceCombinatorsMatchAcrossElementRelationships(t *testing.T) {
	parent := &xhtml.Node{Type: xhtml.ElementNode, Data: "g", Namespace: "urn:svg"}
	first := &xhtml.Node{Type: xhtml.ElementNode, Data: "circle", Namespace: "urn:svg"}
	target := &xhtml.Node{Type: xhtml.ElementNode, Data: "rect", Namespace: "urn:svg"}
	other := &xhtml.Node{Type: xhtml.ElementNode, Data: "rect", Namespace: "urn:math"}
	parent.AppendChild(first)
	parent.AppendChild(&xhtml.Node{Type: xhtml.TextNode, Data: " "})
	parent.AppendChild(target)
	parent.AppendChild(other)

	rules := parseCSS(`@namespace svg "urn:svg"; @namespace math "urn:math";
		svg|g svg|rect { color: red; }
		svg|g > svg|rect { color: blue; }
		svg|circle + svg|rect { color: green; }
		svg|circle ~ svg|rect { color: purple; }
		svg|circle + math|rect { color: orange; }`, 0)
	if len(rules) != 5 {
		t.Fatalf("parseCSS returned %d rules, want 5", len(rules))
	}
	for index, want := range []bool{true, true, true, true, false} {
		if got := rules[index].selectors[0].matches(target); got != want {
			t.Errorf("selector %q matches target = %v, want %v",
				rules[index].selectors[0].parts, got, want)
		}
	}
}

func TestCSSNamespaceSelectorSpecificityAndCascade(t *testing.T) {
	tests := []struct {
		selector string
		want     cssSpecificity
	}{
		{"svg|rect", cssSpecificity{types: 1}},
		{"*|rect", cssSpecificity{types: 1}},
		{"|rect", cssSpecificity{types: 1}},
		{"svg|*", cssSpecificity{}},
		{"svg|rect.active", cssSpecificity{classes: 1, types: 1}},
		{":not(svg|rect)", cssSpecificity{types: 1}},
		{":is(svg|rect, #chosen)", cssSpecificity{ids: 1}},
		{":where(#chosen, svg|rect)", cssSpecificity{}},
		{":has(> svg|rect)", cssSpecificity{types: 1}},
		{":nth-child(2n of svg|rect)", cssSpecificity{classes: 1, types: 1}},
	}
	for _, test := range tests {
		selectors := parseSelectorList(test.selector)
		if len(selectors) != 1 {
			t.Fatalf("parseSelectorList(%q) returned %d selectors, want 1", test.selector, len(selectors))
		}
		if got := selectorSpecificity(selectors[0]); got != test.want {
			t.Errorf("selectorSpecificity(%q) = %+v, want %+v", test.selector, got, test.want)
		}
	}

	node := &xhtml.Node{Type: xhtml.ElementNode, Data: "rect", Namespace: "urn:svg",
		Attr: []xhtml.Attribute{{Key: "class", Val: "active"}}}
	rules := parseCSS(`@namespace svg "urn:svg";
		*|rect { color: red; }
		svg|rect.active { color: blue; }
		svg|rect { color: green; }`, 0)
	if got := computeNodeStyle(node, rules)["color"]; got != "blue" {
		t.Errorf("namespace selector cascade color = %q, want blue (class specificity wins over later type rule)", got)
	}
}


func TestCSSNamespaceNestedFunctionalSelectorLists(t *testing.T) {
	svgRect := &xhtml.Node{Type: xhtml.ElementNode, Data: "rect", Namespace: "urn:svg"}
	mathRect := &xhtml.Node{Type: xhtml.ElementNode, Data: "rect", Namespace: "urn:math"}
	otherRect := &xhtml.Node{Type: xhtml.ElementNode, Data: "rect", Namespace: "urn:other"}
	svgParent := &xhtml.Node{Type: xhtml.ElementNode, Data: "g", Namespace: "urn:svg"}
	mathParent := &xhtml.Node{Type: xhtml.ElementNode, Data: "g", Namespace: "urn:math"}
	svgParent.AppendChild(svgRect)
	mathParent.AppendChild(mathRect)

	rules := parseCSS(`@namespace svg "urn:svg"; @namespace math "urn:math";
		:is(:where(svg|rect), :where(math|rect)) { color: red; }
		:not(:is(svg|rect, math|rect)) { color: blue; }
		:not(:where(svg|rect)) { color: green; }
		:is(svg|rect, math|rect) { color: purple; }
		:has(> :is(svg|rect)) { color: orange; }
		:has(> :where(math|rect)) { color: black; }`, 0)
	if len(rules) != 6 {
		t.Fatalf("parseCSS returned %d rules, want 6", len(rules))
	}
	match := func(rule int, node *xhtml.Node, want bool) {
		t.Helper()
		if got := rules[rule].selectors[0].matches(node); got != want {
			t.Errorf("rule %d selector %q on <%s> namespace %q = %v, want %v",
				rule, rules[rule].selectors[0].parts, node.Data, node.Namespace, got, want)
		}
	}
	match(0, svgRect, true)
	match(0, mathRect, true)
	match(0, otherRect, false)
	match(1, svgRect, false)
	match(1, mathRect, false)
	match(1, otherRect, true)
	match(2, svgRect, false)
	match(2, mathRect, true)
	match(3, svgRect, true)
	match(3, mathRect, true)
	match(3, otherRect, false)
	match(4, svgParent, true)
	match(4, mathParent, false)
	match(5, svgParent, false)
	match(5, mathParent, true)
}

func TestCSSNamespaceNestedFunctionalSpecificity(t *testing.T) {
	tests := []struct {
		selector string
		want     cssSpecificity
	}{
		{":not(:is(svg|rect, #chosen))", cssSpecificity{ids: 1}},
		{":is(:where(#chosen), svg|rect)", cssSpecificity{types: 1}},
		{":not(:where(#chosen, svg|rect))", cssSpecificity{}},
		{":has(> :is(svg|rect, #chosen))", cssSpecificity{ids: 1}},
		{":nth-child(1 of :is(svg|rect, #chosen))", cssSpecificity{ids: 1, classes: 1}},
		{":is(:not(svg|rect), :where(#chosen))", cssSpecificity{types: 1}},
	}
	for _, test := range tests {
		selectors := parseSelectorList(test.selector)
		if len(selectors) != 1 {
			t.Fatalf("parseSelectorList(%q) returned %d selectors, want 1", test.selector, len(selectors))
		}
		if got := selectorSpecificity(selectors[0]); got != test.want {
			t.Errorf("selectorSpecificity(%q) = %+v, want %+v", test.selector, got, test.want)
		}
	}
}

func TestCSSNamespaceFunctionalSelectorListErrorHandling(t *testing.T) {
	node := &xhtml.Node{Type: xhtml.ElementNode, Data: "rect", Namespace: "urn:svg"}
	namespaces := map[string]string{"svg": "urn:svg"}
	for _, test := range []struct {
		selector string
		valid    bool
		want     bool
	}{
		{":is(svg|rect, >)", true, true},
		{":where(>, svg|rect)", true, true},
		{":not(svg|circle, >)", false, false},
		{":not(svg|rect, >)", false, false},
	} {
		selectors := parseSelectorList(test.selector)
		if !test.valid {
			if len(selectors) != 0 {
				t.Errorf("parseSelectorList(%q) returned %d selectors, want invalid unforgiving :not() list", test.selector, len(selectors))
			}
			continue
		}
		if len(selectors) != 1 {
			t.Fatalf("parseSelectorList(%q) returned %d selectors, want 1", test.selector, len(selectors))
		}
		selectors[0].namespaces = namespaces
		if got := selectors[0].matches(node); got != test.want {
			t.Errorf("selector %q matches = %v, want %v", test.selector, got, test.want)
		}
	}
}


func TestCSSNamespaceDefaultExplicitEmptyAndWildcardElementSelectors(t *testing.T) {
	svg := &xhtml.Node{Type: xhtml.ElementNode, Data: "rect", Namespace: "urn:svg"}
	math := &xhtml.Node{Type: xhtml.ElementNode, Data: "rect", Namespace: "urn:math"}
	plain := &xhtml.Node{Type: xhtml.ElementNode, Data: "rect"}
	svgGroup := &xhtml.Node{Type: xhtml.ElementNode, Data: "g", Namespace: "urn:svg"}

	rules := parseCSS(`@namespace "urn:svg"; @namespace svg "urn:svg"; @namespace m "urn:math";
		rect { color: red; }
		* { color: red; }
		*|rect { color: red; }
		|rect { color: red; }
		m|rect { color: red; }
		|* { color: red; }
		svg|* { color: red; }`, 0)
	if len(rules) != 7 {
		t.Fatalf("parseCSS returned %d rules, want 7", len(rules))
	}
	cases := []struct {
		rule int
		node *xhtml.Node
		want bool
	}{
		{0, svg, true}, {0, math, false}, {0, plain, false},
		{1, svg, true}, {1, math, false}, {1, plain, false},
		{2, svg, true}, {2, math, true}, {2, plain, true},
		{3, svg, false}, {3, math, false}, {3, plain, true},
		{4, svg, false}, {4, math, true}, {4, plain, false},
		{5, plain, true}, {5, svg, false}, {5, svgGroup, false},
		{6, svg, true}, {6, svgGroup, true}, {6, math, false},
	}
	for _, test := range cases {
		if got := rules[test.rule].selectors[0].matches(test.node); got != test.want {
			t.Errorf("rule %d selector %q on <%s> namespace %q = %v, want %v",
				test.rule, rules[test.rule].selectors[0].parts, test.node.Data, test.node.Namespace, got, test.want)
		}
	}
}

func TestCSSNamespaceAttributeSelectorsIgnoreDefaultElementNamespace(t *testing.T) {
	node := &xhtml.Node{Type: xhtml.ElementNode, Data: "rect", Namespace: "urn:svg", Attr: []xhtml.Attribute{
		{Key: "plain", Val: "yes"},
		{Namespace: "http://www.w3.org/1999/xlink", Key: "href", Val: "icon.svg"},
		{Namespace: "urn:math", Key: "label", Val: "math"},
		{Namespace: "urn:other", Key: "code", Val: "other"},
	}}
	namespaces := map[string]string{
		"xlink": "http://www.w3.org/1999/xlink",
		"m": "urn:math",
	}
	defaultNamespace := "urn:svg"
	cases := []struct {
		selector string
		want bool
	}{
		{"[plain]", true},
		{"[*|plain]", true},
		{"[|plain]", true},
		{"[m|plain]", false},
		{"[href]", false},
		{"[*|href]", true},
		{"[|href]", false},
		{"[xlink|href]", true},
		{"[m|href]", false},
		{"[label]", false},
		{"[*|label]", true},
		{"[m|label]", true},
		{"[|label]", false},
		{"[*|code]", true},
		{"[m|code]", false},
	}
	for _, test := range cases {
		selectors := parseSelectorList(test.selector)
		if len(selectors) != 1 {
			t.Fatalf("parseSelectorList(%q) returned %d selectors, want 1", test.selector, len(selectors))
		}
		selectors[0].namespaces = namespaces
		selectors[0].defaultNamespace = &defaultNamespace
		if got := selectors[0].matches(node); got != test.want {
			t.Errorf("selector %q matches = %v, want %v", test.selector, got, test.want)
		}
	}
}

func TestCSSNamespaceRedeclarationsAndLateDeclarationBoundaries(t *testing.T) {
	svg := &xhtml.Node{Type: xhtml.ElementNode, Data: "rect", Namespace: "urn:svg"}
	math := &xhtml.Node{Type: xhtml.ElementNode, Data: "rect", Namespace: "urn:math"}
	old := &xhtml.Node{Type: xhtml.ElementNode, Data: "rect", Namespace: "urn:old"}

	redeclared := parseCSS(`@namespace p "urn:old";
		@namespace p "urn:math";
		@namespace "urn:old";
		@namespace "urn:svg";
		p|rect { color: red; }
		rect { color: blue; }`, 0)
	if len(redeclared) != 2 {
		t.Fatalf("redeclared stylesheet returned %d rules, want 2", len(redeclared))
	}
	if got := redeclared[0].selectors[0].matches(math); !got {
		t.Errorf("redeclared prefix selector did not match latest namespace")
	}
	if got := redeclared[0].selectors[0].matches(old); got {
		t.Errorf("redeclared prefix selector unexpectedly matched old namespace")
	}
	if got := redeclared[1].selectors[0].matches(svg); !got {
		t.Errorf("default namespace selector did not match latest default namespace")
	}
	if got := redeclared[1].selectors[0].matches(old); got {
		t.Errorf("default namespace selector unexpectedly matched prior default namespace")
	}

	late := parseCSS(`p|rect { color: red; }
		@namespace p "urn:math";
		p|rect { color: blue; }`, 0)
	if len(late) != 2 {
		t.Fatalf("late-declaration stylesheet returned %d rules, want 2", len(late))
	}
	for index, rule := range late {
		if got := rule.selectors[0].matches(math); got {
			t.Errorf("rule %d unexpectedly accepted namespace declaration after first style rule", index)
		}
		if len(rule.namespaces) != 0 {
			t.Errorf("rule %d captured late namespace bindings: %#v", index, rule.namespaces)
		}
	}
}


func TestCSSNamespaceImportPreludeOrdering(t *testing.T) {
	math := &xhtml.Node{Type: xhtml.ElementNode, Data: "rect", Namespace: "urn:math"}
	svg := &xhtml.Node{Type: xhtml.ElementNode, Data: "rect", Namespace: "urn:svg"}

	valid := parseCSS(`@charset "UTF-8";
		@import url("base.css") screen;
		@import "theme.css";
		@namespace m "urn:math";
		m|rect { color: red; }`, 0)
	if len(valid) != 1 {
		t.Fatalf("valid prelude returned %d rules, want 1", len(valid))
	}
	if got := valid[0].selectors[0].matches(math); !got {
		t.Error("namespace after valid imports did not match imported-prelude rule")
	}
	if got := valid[0].selectors[0].matches(svg); got {
		t.Error("namespace after valid imports matched unrelated namespace")
	}

	late := parseCSS(`@namespace m "urn:math";
		@import url("late.css");
		@namespace s "urn:svg";
		m|rect { color: red; }
		s|rect { color: blue; }`, 0)
	if len(late) != 2 {
		t.Fatalf("late import stylesheet returned %d rules, want 2", len(late))
	}
	if got := late[0].selectors[0].matches(math); !got {
		t.Error("late import discarded a namespace binding declared before it")
	}
	if len(late[0].namespaces) != 1 {
		t.Errorf("first late-import rule captured namespaces %#v, want only m", late[0].namespaces)
	}
	if len(late[1].namespaces) != 1 {
		t.Errorf("second late-import rule captured namespaces %#v, want only m", late[1].namespaces)
	}
	if got := late[1].selectors[0].matches(svg); got {
		t.Error("namespace declared after late import became active")
	}
}

func TestCSSNamespaceBlockAtRulesCloseNamespacePrelude(t *testing.T) {
	math := &xhtml.Node{Type: xhtml.ElementNode, Data: "rect", Namespace: "urn:math"}
	for _, atRule := range []string{"@media screen", "@supports (display: grid)", "@layer components"} {
		t.Run(atRule, func(t *testing.T) {
			source := atRule + ` {
				m|rect { color: red; }
			}
			@namespace m "urn:math";
			m|rect { color: blue; }`
			rules := parseCSS(source, 0)
			if len(rules) != 1 {
				t.Fatalf("parseCSS returned %d top-level rules, want 1", len(rules))
			}
			if len(rules[0].namespaces) != 0 {
				t.Errorf("namespace declared after %s became active: %#v", atRule, rules[0].namespaces)
			}
			if got := rules[0].selectors[0].matches(math); got {
				t.Errorf("selector after %s unexpectedly matched namespace-qualified element", atRule)
			}
		})
	}
}

func TestCSSNamespaceBindingsAreSnapshottedPerRule(t *testing.T) {
	math := &xhtml.Node{Type: xhtml.ElementNode, Data: "rect", Namespace: "urn:math"}
	svg := &xhtml.Node{Type: xhtml.ElementNode, Data: "rect", Namespace: "urn:svg"}
	rules := parseCSS(`@namespace p "urn:math";
		p|rect { color: red; }
		@namespace p "urn:svg";
		p|rect { color: blue; }`, 0)
	if len(rules) != 2 {
		t.Fatalf("parseCSS returned %d rules, want 2", len(rules))
	}
	for index, rule := range rules {
		if len(rule.namespaces) != 1 || rule.namespaces["p"] != "urn:math" {
			t.Errorf("rule %d namespace snapshot = %#v, want p=urn:math", index, rule.namespaces)
		}
	}
	if got := rules[0].selectors[0].matches(math); !got {
		t.Error("first rule did not retain its namespace snapshot")
	}
	if got := rules[1].selectors[0].matches(math); !got {
		t.Error("second rule did not retain the namespace snapshot active before the late declaration")
	}
	if got := rules[1].selectors[0].matches(svg); got {
		t.Error("late namespace declaration retroactively changed an existing stylesheet binding")
	}
}


func TestCSSNamespaceElementURIMapsToHTMLParserTokens(t *testing.T) {
	const svgURI = "http://www.w3.org/2000/svg"
	const mathURI = "http://www.w3.org/1998/Math/MathML"
	for _, tc := range []struct {
		nodeNamespace, uri string
		want bool
	}{
		{"svg", svgURI, true},
		{"math", mathURI, true},
		{svgURI, svgURI, true},
		{mathURI, mathURI, true},
		{"math", svgURI, false},
		{"svg", mathURI, false},
		{"", svgURI, false},
		{"", mathURI, false},
	} {
		if got := cssElementNamespaceMatches(tc.nodeNamespace, tc.uri); got != tc.want {
			t.Errorf("cssElementNamespaceMatches(%q, %q) = %v, want %v",
				tc.nodeNamespace, tc.uri, got, tc.want)
		}
	}
}

func TestCSSNamespacePrefixIsolationAcrossEmbeddedStylesheets(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<!doctype html>
		<html><head>
			<style>
				@namespace p "http://www.w3.org/2000/svg";
				p|rect { color: red; }
			</style>
			<style>
				@namespace p "http://www.w3.org/1998/Math/MathML";
				p|rect { background-color: blue; }
				p|mi { color: purple; }
			</style>
		</head><body>
			<svg><rect id="svg-target"></rect></svg>
			<math><mi id="math-target"></mi></math>
		</body></html>`))
	if err != nil {
		t.Fatal(err)
	}

	svgStyle, err := doc.ComputedStyle("#svg-target")
	if err != nil {
		t.Fatal(err)
	}
	if got, ok := svgStyle.Get("color"); !ok || got != "red" {
		t.Errorf("SVG stylesheet color = %q (present=%v), want red", got, ok)
	}
	if got, ok := svgStyle.Get("background-color"); !ok || got != "transparent" {
		t.Errorf("MathML stylesheet namespace leaked into SVG rule matching: background-color = %q (present=%v), want initial transparent", got, ok)
	}

	mathStyle, err := doc.ComputedStyle("#math-target")
	if err != nil {
		t.Fatal(err)
	}
	if got, ok := mathStyle.Get("color"); !ok || got != "purple" {
		t.Errorf("MathML stylesheet color = %q (present=%v), want purple", got, ok)
	}
	if got, ok := mathStyle.Get("background-color"); !ok || got != "transparent" {
		t.Errorf("SVG stylesheet namespace leaked into MathML rule matching: background-color = %q (present=%v), want initial transparent", got, ok)
	}
}

func TestCSSNamespaceDefaultBindingsAreIsolatedAcrossStylesheets(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<!doctype html>
		<html><head>
			<style>
				@namespace "http://www.w3.org/2000/svg";
				rect { color: red; }
			</style>
			<style>
				@namespace "http://www.w3.org/1998/Math/MathML";
				mi { color: blue; }
			</style>
		</head><body>
			<svg><rect id="svg-default"></rect></svg>
			<math><mi id="math-default"></mi></math>
		</body></html>`))
	if err != nil {
		t.Fatal(err)
	}

	for _, tc := range []struct {
		id   string
		want string
	}{
		{"svg-default", "red"},
		{"math-default", "blue"},
	} {
		style, err := doc.ComputedStyle("#" + tc.id)
		if err != nil {
			t.Fatal(err)
		}
		if got, ok := style.Get("color"); !ok || got != tc.want {
			t.Errorf("#%s color = %q (present=%v), want %q", tc.id, got, ok, tc.want)
		}
	}
}

func TestCSSCascadeOrderContinuesAcrossNamespaceIsolatedStylesheets(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<!doctype html>
		<html><head>
			<style>
				@namespace svg "http://www.w3.org/2000/svg";
				svg|rect { color: red; }
			</style>
			<style>
				@namespace svg "http://www.w3.org/2000/svg";
				svg|rect { color: blue; }
			</style>
		</head><body><svg><rect id="cascade-target"></rect></svg></body></html>`))
	if err != nil {
		t.Fatal(err)
	}
	style, err := doc.ComputedStyle("#cascade-target")
	if err != nil {
		t.Fatal(err)
	}
	if got, ok := style.Get("color"); !ok || got != "blue" {
		t.Errorf("later stylesheet color = %q (present=%v), want blue", got, ok)
	}
}

func TestCSSMalformedAndEmptyStylesheetsDoNotContaminateFollowingStylesheets(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<!doctype html>
		<html><head>
			<style></style>
			<style>/* comment-only stylesheet */</style>
			<style>
				@namespace p "urn:unfinished";
				p|rect { color: red;
			</style>
			<style>
				@namespace p "http://www.w3.org/2000/svg";
				p|rect { color: green; }
			</style>
		</head><body><svg><rect id="recovery-target"></rect></svg></body></html>`))
	if err != nil {
		t.Fatal(err)
	}
	style, err := doc.ComputedStyle("#recovery-target")
	if err != nil {
		t.Fatal(err)
	}
	if got, ok := style.Get("color"); !ok || got != "green" {
		t.Errorf("stylesheet after malformed/empty predecessors color = %q (present=%v), want green", got, ok)
	}
}


func TestCSSStyleElementsOutsideHeadFollowDocumentOrder(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<!doctype html>
		<html><head></head><body>
			<p id="body-style-target"></p>
			<style>#body-style-target { color: red; }</style>
			<div><style>#body-style-target { color: blue; }</style></div>
		</body></html>`))
	if err != nil {
		t.Fatal(err)
	}
	style, err := doc.ComputedStyle("#body-style-target")
	if err != nil {
		t.Fatal(err)
	}
	if got, ok := style.Get("color"); !ok || got != "blue" {
		t.Errorf("last document-order style element color = %q (present=%v), want blue", got, ok)
	}
}

func TestCSSInlineDeclarationsParticipateInImportanceCascade(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<!doctype html>
		<html><head><style>
			#inline-normal { color: red; }
			#stylesheet-important { color: green !important; }
			#inline-important { color: red !important; }
			.target { background-color: red !important; }
			#specificity-important { background-color: blue !important; }
		</style></head><body>
			<p id="inline-normal" style="color: blue"></p>
			<p id="stylesheet-important" style="color: blue"></p>
			<p id="inline-important" style="color: blue !important"></p>
			<p id="specificity-important" class="target" style="background-color: yellow"></p>
		</body></html>`))
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		id, property, want string
	}{
		{"inline-normal", "color", "blue"},
		{"stylesheet-important", "color", "green"},
		{"inline-important", "color", "blue"},
		{"specificity-important", "background-color", "blue"},
	} {
		style, err := doc.ComputedStyle("#" + tc.id)
		if err != nil {
			t.Fatal(err)
		}
		if got, ok := style.Get(tc.property); !ok || got != tc.want {
			t.Errorf("#%s %s = %q (present=%v), want %q", tc.id, tc.property, got, ok, tc.want)
		}
	}
}

func TestCSSMixedSVGAndMathMLNamespaceSelectorsDoNotCrossMatch(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<!doctype html>
		<html><head><style>
			@namespace svg "http://www.w3.org/2000/svg";
			@namespace math "http://www.w3.org/1998/Math/MathML";
			svg|rect { color: red; }
			math|mi { color: blue; }
			svg|mi { background-color: yellow; }
			math|rect { background-color: purple; }
		</style></head><body>
			<svg><rect id="mixed-svg-rect"></rect></svg>
			<math><mi id="mixed-math-mi"></mi></math>
		</body></html>`))
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		id, wantColor string
	}{
		{"mixed-svg-rect", "red"},
		{"mixed-math-mi", "blue"},
	} {
		style, err := doc.ComputedStyle("#" + tc.id)
		if err != nil {
			t.Fatal(err)
		}
		if got, ok := style.Get("color"); !ok || got != tc.wantColor {
			t.Errorf("#%s color = %q (present=%v), want %q", tc.id, got, ok, tc.wantColor)
		}
		if got, ok := style.Get("background-color"); !ok || got != "transparent" {
			t.Errorf("#%s matched a selector from the other namespace: background-color = %q (present=%v), want initial transparent", tc.id, got, ok)
		}
	}
}


func TestCSSShorthandLonghandCascadeAcrossInlineAndStylesheetDeclarations(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<!doctype html>
		<html><head><style>
			#inline-normal { margin-left: 3px; margin-top: 4px; }
			#stylesheet-important { margin-left: 5px !important; }
			#inline-important { margin-left: 6px !important; }
			.target { margin-left: 7px !important; }
			#specificity-important { margin-left: 8px !important; }
			#same-order { margin: 1px 2px; margin-left: 9px; }
			#reverse-order { margin-left: 9px; margin: 1px 2px; }
			#earlier-important { margin: 3px !important; margin-left: 10px; }
		</style></head><body>
			<p id="inline-normal" style="margin: 1px 2px"></p>
			<p id="stylesheet-important" style="margin: 1px 2px"></p>
			<p id="inline-important" style="margin: 1px 2px !important"></p>
			<p id="specificity-important" class="target" style="margin: 1px 2px"></p>
			<p id="same-order"></p>
			<p id="reverse-order"></p>
			<p id="earlier-important"></p>
		</body></html>`))
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		id, property, want string
	}{
		{"inline-normal", "margin-left", "2px"},
		{"inline-normal", "margin-top", "1px"},
		{"stylesheet-important", "margin-left", "5px"},
		{"inline-important", "margin-left", "2px"},
		{"specificity-important", "margin-left", "8px"},
		{"same-order", "margin-left", "9px"},
		{"reverse-order", "margin-left", "2px"},
		{"earlier-important", "margin-left", "3px"},
	} {
		style, err := doc.ComputedStyle("#" + tc.id)
		if err != nil {
			t.Fatal(err)
		}
		if got, ok := style.Get(tc.property); !ok || got != tc.want {
			t.Errorf("#%s %s = %q (present=%v), want %q", tc.id, tc.property, got, ok, tc.want)
		}
	}
}

func TestCSSNamespaceFunctionalSelectorsParticipateInIntegratedCascade(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<!doctype html>
		<html><head><style>
			@namespace svg "http://www.w3.org/2000/svg";
			@namespace math "http://www.w3.org/1998/Math/MathML";
			:is(svg|rect, math|mi) { color: red; }
			:where(svg|rect, math|mi) { background-color: red; }
			:not(svg|circle, math|mn) { outline-color: green; }
			.override { color: blue; background-color: blue; }
			#specific { color: purple; }
		</style></head><body>
			<svg><rect id="svg-functional" class="override"></rect><circle id="svg-circle"></circle></svg>
			<math><mi id="math-functional" class="override"></mi><mn id="math-number"></mn></math>
		</body></html>`))
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		id, wantColor, wantBackground string
	}{
		{"svg-functional", "blue", "blue"},
		{"math-functional", "blue", "blue"},
	} {
		style, err := doc.ComputedStyle("#" + tc.id)
		if err != nil {
			t.Fatal(err)
		}
		if got, ok := style.Get("color"); !ok || got != tc.wantColor {
			t.Errorf("#%s color = %q (present=%v), want %q", tc.id, got, ok, tc.wantColor)
		}
		if got, ok := style.Get("background-color"); !ok || got != tc.wantBackground {
			t.Errorf("#%s background-color = %q (present=%v), want %q", tc.id, got, ok, tc.wantBackground)
		}
		if got, ok := style.Get("outline-color"); !ok || got != "green" {
			t.Errorf("#%s :not() namespace context outline-color = %q (present=%v), want green", tc.id, got, ok)
		}
	}
	for _, id := range []string{"svg-circle", "math-number"} {
		style, err := doc.ComputedStyle("#" + id)
		if err != nil {
			t.Fatal(err)
		}
		if got, ok := style.Get("color"); !ok || got != "black" {
			t.Errorf("#%s unexpectedly matched namespace-qualified :is() selector: color = %q (present=%v), want initial black", id, got, ok)
		}
		if got, ok := style.Get("background-color"); !ok || got != "transparent" {
			t.Errorf("#%s unexpectedly matched namespace-qualified :where() selector: background-color = %q (present=%v), want initial transparent", id, got, ok)
		}
		if _, ok := style.Get("outline-color"); ok {
			t.Errorf("#%s unexpectedly matched namespace-qualified :not() selector", id)
		}
	}
}


func TestCSSVarBackedMarginShorthandExpandsAfterSubstitution(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<!doctype html>
		<html><head><style>
			#one { --spacing: 1px; margin: var(--spacing); }
			#two { --spacing: 1px 2px; margin: var(--spacing); }
			#three { --spacing: 1px 2px 3px; margin: var(--spacing); }
			#four { --spacing: 1px 2px 3px 4px; margin: var(--spacing); }
			#fallback { margin: var(--missing, 5px 6px); }
			#escaped { --spacing: 19px 20px; margin: \76 ar(--spacing); }
			#invalid { margin: var(--missing); }
		</style></head><body>
			<p id="one"></p><p id="two"></p><p id="three"></p><p id="four"></p>
			<p id="fallback"></p><p id="escaped"></p><p id="invalid"></p>
		</body></html>`))
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		id string
		want [4]string
	}{
		{"one", [4]string{"1px", "1px", "1px", "1px"}},
		{"two", [4]string{"1px", "2px", "1px", "2px"}},
		{"three", [4]string{"1px", "2px", "3px", "2px"}},
		{"four", [4]string{"1px", "2px", "3px", "4px"}},
		{"fallback", [4]string{"5px", "6px", "5px", "6px"}},
		{"escaped", [4]string{"19px", "20px", "19px", "20px"}},
		{"invalid", [4]string{"0", "0", "0", "0"}},
	} {
		style, err := doc.ComputedStyle("#" + tc.id)
		if err != nil {
			t.Fatal(err)
		}
		for i, property := range []string{"margin-top", "margin-right", "margin-bottom", "margin-left"} {
			if got, ok := style.Get(property); !ok || got != tc.want[i] {
				t.Errorf("#%s %s = %q (present=%v), want %q", tc.id, property, got, ok, tc.want[i])
			}
		}
	}
}

func TestCSSVarBackedShorthandPreservesCascadeMetadata(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<!doctype html>
		<html><head><style>
			#later { --spacing: 1px 2px; margin: var(--spacing); }
			#later { margin-left: 9px; }
			#earlier { margin-left: 9px; }
			#earlier { --spacing: 3px 4px; margin: var(--spacing); }
			#important { --spacing: 5px 6px; margin: var(--spacing) !important; }
			#important { margin-left: 11px; }
			#same-rule-before { --spacing: 9px 10px; margin: var(--spacing); margin-left: 12px; }
			#same-rule-after { --spacing: 13px 14px; margin-left: 15px; margin: var(--spacing); }
			#same-rule-important { --spacing: 16px 17px; margin: var(--spacing) !important; margin-left: 18px !important; }
			#inline { --spacing: 7px 8px; margin: var(--spacing); }
		</style></head><body>
			<p id="later"></p><p id="earlier"></p><p id="important"></p>
			<p id="inline" style="margin: var(--spacing)"></p>
			<p id="same-rule-before"></p><p id="same-rule-after"></p><p id="same-rule-important"></p>
		</body></html>`))
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		id, wantLeft string
	}{
		{"later", "9px"},
		{"earlier", "4px"},
		{"important", "6px"},
		{"same-rule-before", "12px"},
		{"same-rule-after", "14px"},
		{"same-rule-important", "18px"},
		{"inline", "8px"},
	} {
		style, err := doc.ComputedStyle("#" + tc.id)
		if err != nil {
			t.Fatal(err)
		}
		if got, ok := style.Get("margin-left"); !ok || got != tc.wantLeft {
			t.Errorf("#%s margin-left = %q (present=%v), want %q", tc.id, got, ok, tc.wantLeft)
		}
	}
}

func TestCSSVarSubstitutionDoesNotReinterpretWideKeywordInsideShorthand(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<!doctype html>
		<html><head><style>
			#parent { margin: 12px; --wide: inherit; }
			#child { margin: var(--wide); }
		</style></head><body>
			<div id="parent"><p id="child"></p></div>
		</body></html>`))
	if err != nil {
		t.Fatal(err)
	}
	style, err := doc.ComputedStyle("#child")
	if err != nil {
		t.Fatal(err)
	}
	for _, property := range []string{"margin-top", "margin-right", "margin-bottom", "margin-left"} {
		if got, ok := style.Get(property); !ok || got != "0" {
			t.Errorf("#child %s = %q (present=%v), want initial 0 (substituted inherit must not be reinterpreted)", property, got, ok)
		}
	}
}


func TestCSSVarBackedShorthandCycleRecoveryAndInheritance(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<!doctype html>
		<html><head><style>
			#outer-fallback {
				--cycle-a: var(--cycle-b);
				--cycle-b: var(--cycle-a);
				margin: var(--cycle-a, 21px 22px);
			}
			#inner-fallback {
				--cycle-a: var(--cycle-b, 31px 32px);
				--cycle-b: var(--cycle-a);
				margin: var(--cycle-a);
			}
			#parent {
				--inherited-spacing: var(--missing-spacing, 41px 42px);
				--independent-spacing: 51px 52px;
				--unrelated-a: var(--unrelated-b);
				--unrelated-b: var(--unrelated-a);
			}
			#child { margin: var(--inherited-spacing); padding: var(--independent-spacing); }
		</style></head><body>
			<p id="outer-fallback"></p>
			<p id="inner-fallback"></p>
			<div id="parent"><p id="child"></p></div>
		</body></html>`))
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		id string
		want [4]string
	}{
		{"outer-fallback", [4]string{"21px", "22px", "21px", "22px"}},
		{"inner-fallback", [4]string{"0", "0", "0", "0"}},
		{"child", [4]string{"41px", "42px", "41px", "42px"}},
	} {
		style, err := doc.ComputedStyle("#" + tc.id)
		if err != nil {
			t.Fatal(err)
		}
		for i, property := range []string{"margin-top", "margin-right", "margin-bottom", "margin-left"} {
			if got, ok := style.Get(property); !ok || got != tc.want[i] {
				t.Errorf("#%s %s = %q (present=%v), want %q", tc.id, property, got, ok, tc.want[i])
			}
		}
	}
	child, err := doc.ComputedStyle("#child")
	if err != nil {
		t.Fatal(err)
	}
	for i, property := range []string{"padding-top", "padding-right", "padding-bottom", "padding-left"} {
		want := []string{"51px", "52px", "51px", "52px"}[i]
		if got, ok := child.Get(property); !ok || got != want {
			t.Errorf("#child %s = %q (present=%v), want %q", property, got, ok, want)
		}
	}
}


func TestCSSCustomPropertyCycleGraphIncludesFallbackOnlyEdges(t *testing.T) {
	custom := map[string]string{
		"--fallback-a": "var(--missing, var(--fallback-b))",
		"--fallback-b": "var(--fallback-a)",
		"--block-a":    "var(--missing, [var(--block-b)])",
		"--block-b":    "var(--block-a)",
		"--acyclic":    "var(--missing, var(--leaf))",
		"--leaf":       "teal",
		"--plain":      "white",
	}

	cycles := findCSSCustomPropertyCycles(custom)
	want := []string{"--fallback-a", "--fallback-b", "--block-a", "--block-b"}
	if len(cycles) != len(want) {
		t.Fatalf("cycle graph marked %d properties, want %d: %#v", len(cycles), len(want), cycles)
	}
	for _, name := range want {
		if !cycles[name] {
			t.Errorf("cycle graph omitted fallback-only cycle member %s: %#v", name, cycles)
		}
	}
	for _, name := range []string{"--missing", "--acyclic", "--leaf", "--plain"} {
		if cycles[name] {
			t.Errorf("cycle graph incorrectly marked non-cycle property %s: %#v", name, cycles)
		}
	}
}

func TestCSSFallbackOnlyCustomPropertyCycleAllowsOuterUseSiteRecovery(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<!doctype html>
		<html><head><style>
			#target {
				--cycle-a: var(--missing, var(--cycle-b));
				--cycle-b: var(--cycle-a);
				--safe: var(--missing, var(--fallback, 31px 32px));
				margin: var(--cycle-a, 21px 22px);
				padding: var(--safe);
			}
		</style></head><body><p id="target"></p></body></html>`))
	if err != nil {
		t.Fatal(err)
	}

	style, err := doc.ComputedStyle("#target")
	if err != nil {
		t.Fatal(err)
	}
	for property, want := range map[string]string{
		"margin-top": "21px",
		"margin-right": "22px",
		"margin-bottom": "21px",
		"margin-left": "22px",
		"padding-top": "31px",
		"padding-right": "32px",
		"padding-bottom": "31px",
		"padding-left": "32px",
	} {
		if got, ok := style.Get(property); !ok || got != want {
			t.Errorf("%s = %q (present %v), want %q", property, got, ok, want)
		}
	}
}


func TestCSSInvalidWinningCustomPropertyUsesInheritedValue(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<!doctype html>
		<html><head><style>
			#root { --tone: teal; --accent: orange; }
			#specificity { --tone: navy; }
			.scope #specificity { --tone: var(--missing-specificity); }
			#source-order { --tone: navy; }
			#source-order { --tone: var(--missing-order); }
			#important { --tone: navy; }
			#important { --tone: var(--missing-important) !important; }
			#explicit-inherit { --tone: inherit; }
			#specificity, #source-order, #important, #explicit-inherit {
				color: var(--tone);
			}
		</style></head><body>
			<div id="root" class="scope">
				<p id="specificity"></p>
				<p id="source-order"></p>
				<p id="important"></p>
				<p id="explicit-inherit"></p>
			</div>
		</body></html>`))
	if err != nil {
		t.Fatal(err)
	}

	for _, selector := range []string{"#specificity", "#source-order", "#important", "#explicit-inherit"} {
		style, err := doc.ComputedStyle(selector)
		if err != nil {
			t.Fatalf("ComputedStyle(%q): %v", selector, err)
		}
		for property, want := range map[string]string{"--tone": "teal", "color": "teal", "--accent": "orange"} {
			if got, ok := style.Get(property); !ok || got != want {
				t.Errorf("%s %s = %q (present %v), want inherited/retained %q", selector, property, got, ok, want)
			}
		}
	}
}


func TestCSSCustomPropertyInvalidOverridesRecoverAcrossMultipleInheritanceLevels(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<!doctype html>
		<html><head>
			<style>
				#root { --tone: teal; --spacing: 7px 8px; --accent: orange; }
				#middle, #inherit-node, #unset-node, .sheet-order { color: var(--tone); }
				.sheet-order { --tone: navy; }
				#initial-node { --tone: initial; }
				#inherit-node { --tone: inherit; }
			</style>
			<style>
				#middle { --tone: var(--missing-middle); }
				.sheet-order { --tone: var(--missing-later-sheet); }
				#unset-node { --tone: unset; }
			</style>
		</head><body>
			<div id="root">
				<section id="middle">
					<div id="inherit-node">
						<p id="unset-node"></p>
					</div>
					<div id="initial-node">
						<p id="initial-consumer" style="color: var(--tone, purple)"></p>
					</div>
					<div id="sheet-order"><span id="sheet-order-consumer"></span></div>
				</section>
			</div>
		</body></html>`))
	if err != nil {
		t.Fatal(err)
	}

	for _, selector := range []string{"#middle", "#inherit-node", "#unset-node"} {
		style, err := doc.ComputedStyle(selector)
		if err != nil {
			t.Fatalf("ComputedStyle(%q): %v", selector, err)
		}
		for property, want := range map[string]string{
			"--tone": "teal",
			"--spacing": "7px 8px",
			"--accent": "orange",
			"color": "teal",
		} {
			if got, ok := style.Get(property); !ok || got != want {
				t.Errorf("%s %s = %q (present %v), want inherited %q", selector, property, got, ok, want)
			}
		}
	}

	initial, err := doc.ComputedStyle("#initial-node")
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := initial.Get("--tone"); ok {
		t.Fatal("#initial-node --tone should be absent after the initial keyword")
	}
	consumer, err := doc.ComputedStyle("#initial-consumer")
	if err != nil {
		t.Fatal(err)
	}
	if got, ok := consumer.Get("color"); !ok || got != "purple" {
		t.Errorf("#initial-consumer color = %q (present %v), want purple from var() fallback", got, ok)
	}

	for _, selector := range []string{"#sheet-order", "#sheet-order-consumer"} {
		style, err := doc.ComputedStyle(selector)
		if err != nil {
			t.Fatalf("ComputedStyle(%q): %v", selector, err)
		}
		if got, ok := style.Get("--tone"); !ok || got != "teal" {
			t.Errorf("%s --tone = %q (present %v), want inherited teal after later stylesheet winner becomes invalid", selector, got, ok)
		}
		if got, ok := style.Get("color"); !ok || got != "teal" {
			t.Errorf("%s color = %q (present %v), want teal from inherited custom property", selector, got, ok)
		}
	}
}


func TestCSSVarEmptyFallbackAndPresentEmptyCustomProperty(t *testing.T) {
	for _, tc := range []struct {
		name string
		input string
		custom map[string]string
		want string
	}{
		{name: "explicit empty fallback", input: "var(--missing,)", custom: map[string]string{}, want: ""},
		{name: "nested empty fallback", input: "var(--missing, var(--also-missing,))", custom: map[string]string{}, want: ""},
		{name: "present empty property suppresses fallback", input: "var(--empty, red)", custom: map[string]string{"--empty": ""}, want: ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := resolveCSSVariables(tc.input, tc.custom, nil)
			if !ok || got != tc.want {
				t.Errorf("resolveCSSVariables(%q) = (%q, %v), want (%q, true)", tc.input, got, ok, tc.want)
			}
		})
	}

	doc, err := parseDocument(strings.NewReader(`<!doctype html>
		<html><head><style>
			#target {
				--empty: ;
				--from-empty-fallback: var(--missing,);
				color: var(--empty, red);
				background-color: var(--from-empty-fallback, blue);
			}
		</style></head><body><p id="target"></p></body></html>`))
	if err != nil {
		t.Fatal(err)
	}
	style, err := doc.ComputedStyle("#target")
	if err != nil {
		t.Fatal(err)
	}
	for _, property := range []string{"--empty", "--from-empty-fallback"} {
		if got, ok := style.Get(property); !ok || got != "" {
			t.Errorf("%s = %q (present %v), want present empty custom-property value", property, got, ok)
		}
	}
	if got, ok := style.Get("color"); !ok || got != "black" {
		t.Errorf("color = %q (present %v), want modeled initial black after empty substitution", got, ok)
	}
	if got, ok := style.Get("background-color"); !ok || got != "transparent" {
		t.Errorf("background-color = %q (present %v), want modeled initial transparent after empty substitution", got, ok)
	}
}


func TestCSSVarEmptySubstitutionDoesNotExpandShorthandsOrOverrideLonghands(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<!doctype html>
		<html><head><style>
			#present-empty {
				--empty: ;
				margin: var(--empty, 5px 6px);
				margin-left: 9px;
				padding: var(--missing,);
			}
			#missing-empty-fallback {
				margin: var(--missing,);
				padding: var(--also-missing,);
				padding-right: 11px;
			}
		</style></head><body>
			<p id="present-empty"></p>
			<p id="missing-empty-fallback"></p>
		</body></html>`))
	if err != nil {
		t.Fatal(err)
	}

	for _, tc := range []struct {
		id string
		marginLeft string
		paddingRight string
	}{
		{id: "present-empty", marginLeft: "9px", paddingRight: "0"},
		{id: "missing-empty-fallback", marginLeft: "0", paddingRight: "11px"},
	} {
		style, err := doc.ComputedStyle("#" + tc.id)
		if err != nil {
			t.Fatalf("ComputedStyle(#%s): %v", tc.id, err)
		}
		for _, property := range []string{"margin-top", "margin-right", "margin-bottom"} {
			if got, ok := style.Get(property); !ok || got != "0" {
				t.Errorf("#%s %s = %q (present %v), want initial 0", tc.id, property, got, ok)
			}
		}
		if got, ok := style.Get("margin-left"); !ok || got != tc.marginLeft {
			t.Errorf("#%s margin-left = %q (present %v), want %q", tc.id, got, ok, tc.marginLeft)
		}
		for _, property := range []string{"padding-top", "padding-bottom", "padding-left"} {
			if got, ok := style.Get(property); !ok || got != "0" {
				t.Errorf("#%s %s = %q (present %v), want initial 0", tc.id, property, got, ok)
			}
		}
		if got, ok := style.Get("padding-right"); !ok || got != tc.paddingRight {
			t.Errorf("#%s padding-right = %q (present %v), want %q", tc.id, got, ok, tc.paddingRight)
		}
	}
}


func TestCSSVarCommentsDoNotBreakFunctionTokensOrDependencyScanning(t *testing.T) {
	custom := map[string]string{"--theme": "teal"}
	cases := []struct {
		name, input, want string
	}{
		{name: "comment between function name and opener", input: "var/**/(--theme)", want: "teal"},
		{name: "comment after function", input: "var(--theme)/* trailing comment */", want: "teal"},
		{name: "comment before function", input: "/* leading comment */var(--theme)", want: "teal"},
		{name: "nested fallback comment", input: "var(--missing, /* fallback note */ var(--theme))", want: "teal"},
		{name: "comma and closer inside fallback comment", input: "var(--missing, /* , ) ignored */ var(--theme))", want: "teal"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := resolveCSSVariables(tc.input, custom, nil)
			if !ok || got != tc.want {
				t.Errorf("resolveCSSVariables(%q) = (%q, %v), want (%q, true)", tc.input, got, ok, tc.want)
			}
			refs := cssCustomPropertyReferences(tc.input)
			if len(refs) == 0 || refs[len(refs)-1] != "--theme" {
				t.Errorf("cssCustomPropertyReferences(%q) = %#v, want final --theme reference", tc.input, refs)
			}
		})
	}
}

func TestCSSVarCommentsInsideQuotedStringsRemainLiteral(t *testing.T) {
	input := `"/* var(--ignored) */"`
	got, ok := resolveCSSVariables(input, map[string]string{}, nil)
	if !ok || got != input {
		t.Errorf("resolveCSSVariables(%q) = (%q, %v), want unchanged quoted text", input, got, ok)
	}
	if refs := cssCustomPropertyReferences(input); len(refs) != 0 {
		t.Errorf("cssCustomPropertyReferences(%q) = %#v, want no references", input, refs)
	}
}


func TestCSSCustomPropertyCycleGraphDecodesEscapedReferenceNames(t *testing.T) {
	custom := map[string]string{
		"--theme": `var(--\62 rand)`,
		"--brand": `var(--\74 heme)`,
		"--accent": `var(--missing, var(--\74 heme))`,
		"--independent": "orange",
	}
	cycles := findCSSCustomPropertyCycles(custom)
	for _, name := range []string{"--theme", "--brand"} {
		if !cycles[name] {
			t.Errorf("escaped dependency cycle omitted %s: %#v", name, cycles)
		}
	}
	if cycles["--accent"] {
		t.Errorf("acyclic dependent property incorrectly marked as a cycle member: %#v", cycles)
	}
	if cycles["--independent"] {
		t.Errorf("independent custom property incorrectly marked cyclic: %#v", cycles)
	}

	acyclic := map[string]string{
		"--theme": "teal",
		"--accent": `var(--missing, var(--\74 heme))`,
	}
	if got := findCSSCustomPropertyCycles(acyclic); len(got) != 0 {
		t.Errorf("acyclic escaped fallback references produced cycles: %#v", got)
	}
	if got, ok := resolveCSSCustomProperty("--accent", acyclic, nil); !ok || got != "teal" {
		t.Errorf("escaped fallback reference resolved to (%q, %v), want (teal, true)", got, ok)
	}
}

func TestCSSComputedStyleResolvesEscapedCustomPropertyCycleNames(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<!doctype html>
		<html><head><style>
			#target {
				--\74 heme: var(--br\61 nd);
				--brand: var(--th\65 me);
				--safe: var(--missing, var(--th\65 me));
				color: var(--theme, purple);
				background-color: var(--safe, orange);
			}
		</style></head><body><p id="target"></p></body></html>`))
	if err != nil {
		t.Fatal(err)
	}
	style, err := doc.ComputedStyle("#target")
	if err != nil {
		t.Fatal(err)
	}
	for _, property := range []string{"--theme", "--brand"} {
		if _, ok := style.Get(property); ok {
			t.Errorf("%s should be invalidated as part of escaped-name cycle", property)
		}
	}
	if got, ok := style.Get("color"); !ok || got != "purple" {
		t.Errorf("color = %q (present %v), want outer fallback purple", got, ok)
	}
	if got, ok := style.Get("background-color"); !ok || got != "orange" {
		t.Errorf("background-color = %q (present %v), want fallback orange after cyclic dependency", got, ok)
	}
}


func TestCSSVarCommentsInsideArgumentNamesAreIgnored(t *testing.T) {
	custom := map[string]string{"--theme": "teal"}
	cases := []struct {
		name, input, want string
	}{
		{name: "leading name comment", input: "var(/* leading */ --theme)", want: "teal"},
		{name: "trailing name comment", input: "var(--theme /* trailing */, red)", want: "teal"},
		{name: "comment between escaped name fragments", input: `var(--th/* join */\65 me)`, want: "teal"},
		{name: "missing name with comment before comma", input: "var(--missing /* note */, blue)", want: "blue"},
		{name: "comment at fallback start", input: "var(--missing, /* fallback */ var(--theme))", want: "teal"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := resolveCSSVariables(tc.input, custom, nil)
			if !ok || got != tc.want {
				t.Errorf("resolveCSSVariables(%q) = (%q, %v), want (%q, true)", tc.input, got, ok, tc.want)
			}
			if tc.name == "comment between escaped name fragments" {
				refs := cssCustomPropertyReferences(tc.input)
				if len(refs) != 1 || refs[0] != "--theme" {
					t.Errorf("cssCustomPropertyReferences(%q) = %#v, want [--theme]", tc.input, refs)
				}
			}
		})
	}
}


func TestCSSVarCommentRemovalPreservesStringsAndEscapedCommentMarkers(t *testing.T) {
	input := `var(--missing, "/* var(--ignored) */")`
	got, ok := resolveCSSVariables(input, map[string]string{}, nil)
	want := `"/* var(--ignored) */"`
	if !ok || got != want {
		t.Errorf("resolveCSSVariables(%q) = (%q, %v), want (%q, true)", input, got, ok, want)
	}
	refs := cssCustomPropertyReferences(input)
	if len(refs) != 1 || refs[0] != "--missing" {
		t.Errorf("cssCustomPropertyReferences(%q) = %#v, want only --missing", input, refs)
	}

	escaped := `\/* escaped opener *\/`
	if got := removeCSSComments(escaped); got != escaped {
		t.Errorf("removeCSSComments(%q) = %q, want escaped comment markers preserved", escaped, got)
	}
}


func TestCSSVarBackedShorthandExpansionRespectsValidityAndCascadeOrder(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<!doctype html>
		<html><head><style>
			#invalid {
				--bad: 1px 2px 3px 4px 5px;
				margin: var(--bad);
				margin-left: 9px;
			}
			#valid-later {
				--good: 1px 2px;
				margin-left: 9px;
				margin: var(--good);
			}
			#valid-earlier {
				--good: 1px 2px;
				margin: var(--good);
				margin-left: 9px;
			}
		</style></head><body>
			<p id="invalid"></p>
			<p id="valid-later"></p>
			<p id="valid-earlier"></p>
		</body></html>`))
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		id, left string
	}{
		{id: "invalid", left: "9px"},
		{id: "valid-later", left: "2px"},
		{id: "valid-earlier", left: "9px"},
	} {
		style, err := doc.ComputedStyle("#" + tc.id)
		if err != nil {
			t.Fatalf("ComputedStyle(#%s): %v", tc.id, err)
		}
		if got, ok := style.Get("margin-left"); !ok || got != tc.left {
			t.Errorf("#%s margin-left = %q (present %v), want %q", tc.id, got, ok, tc.left)
		}
	}
}


func TestCSSVarConcatenatedWideKeywordDoesNotGainKeywordSemantics(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<!doctype html>
		<html><head><style>
			#parent { margin-left: 30px; }
			#parent > #longhand {
				--prefix: in;
				--suffix: herit;
				margin-left: var(--prefix)var(--suffix);
			}
			#parent > #shorthand {
				--prefix: in;
				--suffix: herit;
				margin: var(--prefix)var(--suffix);
			}
		</style></head><body>
			<div id="parent">
				<p id="longhand"></p>
				<p id="shorthand"></p>
			</div>
		</body></html>`))
	if err != nil {
		t.Fatal(err)
	}
	for _, selector := range []string{"#longhand", "#shorthand"} {
		style, err := doc.ComputedStyle(selector)
		if err != nil {
			t.Fatalf("ComputedStyle(%q): %v", selector, err)
		}
		if got, ok := style.Get("margin-left"); !ok || got != "0" {
			t.Errorf("%s margin-left = %q (present=%v), want initial 0; substituted inherit must not be reinterpreted", selector, got, ok)
		}
	}
}


func TestCSSVarBackedShorthandPreservesImportantPriority(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<!doctype html>
		<html><head><style>
			#normal-shorthand {
				--box: 1px 2px;
				margin-left: 9px !important;
				margin: var(--box);
			}
			#important-shorthand {
				--box: 3px 4px;
				margin-left: 9px;
				margin: var(--box) !important;
			}
			#important-tie {
				--box: 5px 6px;
				margin: var(--box) !important;
				margin-left: 9px !important;
			}
		</style></head><body>
			<p id="normal-shorthand"></p>
			<p id="important-shorthand" class="important-shorthand"></p>
			<p id="important-tie"></p>
		</body></html>`))
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		id string
		top, right, bottom, left string
	}{
		{id: "normal-shorthand", top: "1px", right: "2px", bottom: "1px", left: "9px"},
		{id: "important-shorthand", top: "3px", right: "4px", bottom: "3px", left: "4px"},
		{id: "important-tie", top: "5px", right: "6px", bottom: "5px", left: "9px"},
	} {
		style, err := doc.ComputedStyle("#" + tc.id)
		if err != nil {
			t.Fatalf("ComputedStyle(#%s): %v", tc.id, err)
		}
		for property, want := range map[string]string{
			"margin-top": tc.top,
			"margin-right": tc.right,
			"margin-bottom": tc.bottom,
			"margin-left": tc.left,
		} {
			if got, ok := style.Get(property); !ok || got != want {
				t.Errorf("#%s %s = %q (present=%v), want %q", tc.id, property, got, ok, want)
			}
		}
	}
}


func TestCSSVarBackedShorthandResolvesMultiHopAndInheritedCustomPropertyChains(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<!doctype html>
		<html><head><style>
			#parent {
				--spacing: var(--base-spacing);
				--base-spacing: 10px 20px;
			}
			#inherited {
				margin: var(--spacing);
				margin-left: 30px;
			}
			#local-chain {
				--local-spacing: var(--local-base);
				--local-base: 3px 4px;
				padding: var(--local-spacing);
				padding-right: 12px;
			}
			#invalid-chain {
				--local-spacing: var(--missing-spacing);
				margin: var(--local-spacing, 7px 8px);
			}
		</style></head><body>
			<div id="parent">
				<p id="inherited"></p>
			</div>
			<p id="local-chain"></p>
			<p id="invalid-chain"></p>
		</body></html>`))
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		id string
		properties map[string]string
	}{
		{id: "inherited", properties: map[string]string{
			"margin-top": "10px", "margin-right": "20px",
			"margin-bottom": "10px", "margin-left": "30px",
		}},
		{id: "local-chain", properties: map[string]string{
			"padding-top": "3px", "padding-right": "12px",
			"padding-bottom": "3px", "padding-left": "4px",
		}},
		{id: "invalid-chain", properties: map[string]string{
			"margin-top": "7px", "margin-right": "8px",
			"margin-bottom": "7px", "margin-left": "8px",
		}},
	} {
		style, err := doc.ComputedStyle("#" + tc.id)
		if err != nil {
			t.Fatalf("ComputedStyle(#%s): %v", tc.id, err)
		}
		for property, want := range tc.properties {
			if got, ok := style.Get(property); !ok || got != want {
				t.Errorf("#%s %s = %q (present=%v), want %q", tc.id, property, got, ok, want)
			}
		}
	}
}


func TestCSSVarBackedOverflowShorthandValidatesAfterSubstitution(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<!doctype html>
		<html><head><style>
			#valid {
				--axes: hidden scroll;
				overflow-x: clip;
				overflow: var(--axes);
				overflow-y: auto;
			}
			#invalid {
				--axes: hidden scroll auto;
				overflow-x: clip;
				overflow: var(--axes);
			}
			#important {
				--axes: hidden scroll;
				overflow: var(--axes) !important;
				overflow-x: clip;
			}
		</style></head><body>
			<p id="valid"></p>
			<p id="invalid"></p>
			<p id="important"></p>
		</body></html>`))
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		id, x, y, shorthand string
	}{
		{id: "valid", x: "hidden", y: "auto", shorthand: "hidden scroll"},
		{id: "invalid", x: "visible", y: "visible", shorthand: "visible"},
		{id: "important", x: "hidden", y: "scroll", shorthand: "hidden scroll"},
	} {
		style, err := doc.ComputedStyle("#" + tc.id)
		if err != nil {
			t.Fatalf("ComputedStyle(#%s): %v", tc.id, err)
		}
		if got, ok := style.Get("overflow"); !ok || got != tc.shorthand {
			t.Errorf("#%s overflow = %q (present=%v), want %q", tc.id, got, ok, tc.shorthand)
		}
		for property, want := range map[string]string{"overflow-x": tc.x, "overflow-y": tc.y} {
			if got, ok := style.Get(property); !ok || got != want {
				t.Errorf("#%s %s = %q (present=%v), want %q", tc.id, property, got, ok, want)
			}
		}
	}
}


func TestCSSVarBackedOverflowLonghandsValidateAfterSubstitution(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<!doctype html>
		<html><head><style>
			#invalid-x {
				--bad: hidden scroll;
				overflow-x: hidden;
				overflow-x: var(--bad) !important;
				overflow-y: auto;
			}
			#invalid-y {
				--bad: hidden scroll;
				overflow-y: var(--bad);
				overflow-x: clip;
			}
			#valid-x {
				--good: scroll;
				overflow-x: var(--good);
				overflow-y: hidden;
			}
		</style></head><body>
			<p id="invalid-x"></p>
			<p id="invalid-y"></p>
			<p id="valid-x"></p>
		</body></html>`))
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		id, x, y string
	}{
		{id: "invalid-x", x: "visible", y: "auto"},
		{id: "invalid-y", x: "clip", y: "visible"},
		{id: "valid-x", x: "scroll", y: "hidden"},
	} {
		style, err := doc.ComputedStyle("#" + tc.id)
		if err != nil {
			t.Fatalf("ComputedStyle(#%s): %v", tc.id, err)
		}
		for property, want := range map[string]string{"overflow-x": tc.x, "overflow-y": tc.y} {
			if got, ok := style.Get(property); !ok || got != want {
				t.Errorf("#%s %s = %q (present=%v), want %q", tc.id, property, got, ok, want)
			}
		}
	}
}


func TestCSSVarOverflowFallbacksValidateAfterNestedSubstitution(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<!doctype html>
		<html><head><style>
			#valid {
				overflow: var(--missing, hidden scroll);
			}
			#nested {
				overflow: var(--missing, var(--also-missing, clip auto));
			}
			#invalid {
				overflow-x: clip;
				overflow-x: var(--missing, hidden scroll) !important;
				overflow-y: var(--missing, hidden scroll auto);
			}
		</style></head><body>
			<p id="valid"></p>
			<p id="nested"></p>
			<p id="invalid"></p>
		</body></html>`))
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		id, x, y string
	}{
		{id: "valid", x: "hidden", y: "scroll"},
		{id: "nested", x: "clip", y: "auto"},
		{id: "invalid", x: "visible", y: "visible"},
	} {
		style, err := doc.ComputedStyle("#" + tc.id)
		if err != nil {
			t.Fatalf("ComputedStyle(#%s): %v", tc.id, err)
		}
		for property, want := range map[string]string{"overflow-x": tc.x, "overflow-y": tc.y} {
			if got, ok := style.Get(property); !ok || got != want {
				t.Errorf("#%s %s = %q (present=%v), want %q", tc.id, property, got, ok, want)
			}
		}
	}
}


func TestCSSVarBoxModelShorthandsValidateComponentCountAfterSubstitution(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<!doctype html>
		<html><head><style>
			#invalid-margin {
				--too-many: 1px 2px 3px 4px 5px;
				margin-left: 9px;
				margin: var(--too-many);
			}
			#invalid-padding {
				--too-many: 1px 2px 3px 4px 5px;
				padding: var(--too-many);
			}
			#invalid-border-width {
				--too-many: 1px 2px 3px 4px 5px;
				border-width: var(--too-many);
			}
			#valid {
				--four: 1px 2px 3px 4px;
				margin: var(--four);
				padding: var(--four);
				border-width: var(--four);
			}
		</style></head><body>
			<p id="invalid-margin"></p>
			<p id="invalid-padding"></p>
			<p id="invalid-border-width"></p>
			<p id="valid"></p>
		</body></html>`))
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ id, property string }{
		{id: "invalid-margin", property: "margin"},
		{id: "invalid-padding", property: "padding"},
		{id: "invalid-border-width", property: "border-width"},
	} {
		style, err := doc.ComputedStyle("#" + tc.id)
		if err != nil {
			t.Fatalf("ComputedStyle(#%s): %v", tc.id, err)
		}
		if _, ok := style.Get(tc.property); ok {
			t.Errorf("#%s unexpectedly retained invalid %s shorthand", tc.id, tc.property)
		}
		if tc.id == "invalid-margin" {
			if got, ok := style.Get("margin-left"); !ok || got != "0" {
				t.Errorf("#invalid-margin margin-left = %q (present=%v), want unset/initial 0", got, ok)
			}
		}
	}
	style, err := doc.ComputedStyle("#valid")
	if err != nil {
		t.Fatal(err)
	}
	for property, want := range map[string]string{
		"margin-top": "1px", "margin-right": "2px", "margin-bottom": "3px", "margin-left": "4px",
		"padding-top": "1px", "padding-right": "2px", "padding-bottom": "3px", "padding-left": "4px",
		"border-top-width": "1px", "border-right-width": "2px", "border-bottom-width": "3px", "border-left-width": "4px",
	} {
		if got, ok := style.Get(property); !ok || got != want {
			t.Errorf("valid %s = %q (present=%v), want %q", property, got, ok, want)
		}
	}
}


func TestCSSVarBoxModelShorthandRejectsMixedCSSWideKeywordsBeforeExpansion(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<!doctype html>
		<html><head><style>
			#inherit {
				--mixed: inherit 1px;
				margin: var(--mixed);
			}
			#initial {
				--mixed: 1px initial;
				padding: var(--mixed);
			}
			#unset {
				--mixed: 1px 2px unset;
				border-width: var(--mixed);
			}
			#valid {
				--valid: 1px 2px;
				margin: var(--valid);
			}
		</style></head><body>
			<p id="inherit"></p>
			<p id="initial"></p>
			<p id="unset"></p>
			<p id="valid"></p>
		</body></html>`))
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		id string
		properties []string
	}{
		{id: "inherit", properties: []string{"margin-top", "margin-right", "margin-bottom", "margin-left"}},
		{id: "initial", properties: []string{"padding-top", "padding-right", "padding-bottom", "padding-left"}},
		{id: "unset", properties: []string{"border-top-width", "border-right-width", "border-bottom-width", "border-left-width"}},
	} {
		style, err := doc.ComputedStyle("#" + tc.id)
		if err != nil {
			t.Fatalf("ComputedStyle(#%s): %v", tc.id, err)
		}
		for _, property := range tc.properties {
			if tc.id == "unset" {
				if _, ok := style.Get(property); ok {
					t.Errorf("#unset unexpectedly exposed unmodeled initial value for %s", property)
				}
				continue
			}
			if got, ok := style.Get(property); !ok || got != "0" {
				t.Errorf("#%s %s = %q (present=%v), want unset/initial 0", tc.id, property, got, ok)
			}
		}
	}
	style, err := doc.ComputedStyle("#valid")
	if err != nil {
		t.Fatal(err)
	}
	for property, want := range map[string]string{
		"margin-top": "1px", "margin-right": "2px",
		"margin-bottom": "1px", "margin-left": "2px",
	} {
		if got, ok := style.Get(property); !ok || got != want {
			t.Errorf("valid %s = %q (present=%v), want %q", property, got, ok, want)
		}
	}
}


func TestCSSVarBoxModelShorthandPreservesCascadeMetadata(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<!doctype html>
		<html><head><style>
			#margin-later {
				--four: 1px 2px 3px 4px;
				margin-left: 9px;
				margin: var(--four);
			}
			#padding-longhand {
				--four: 1px 2px 3px 4px;
				padding: var(--four);
				padding-right: 12px;
			}
			#border-important {
				--four: 1px 2px 3px 4px;
				border-width: var(--four) !important;
				border-left-width: 9px;
			}
			#margin-longhand-important {
				--four: 1px 2px 3px 4px;
				margin: var(--four);
				margin-left: 9px !important;
			}
		</style></head><body>
			<p id="margin-later"></p>
			<p id="padding-longhand"></p>
			<p id="border-important"></p>
			<p id="margin-longhand-important"></p>
		</body></html>`))
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		id, property, want string
	}{
		{id: "margin-later", property: "margin-left", want: "4px"},
		{id: "padding-longhand", property: "padding-right", want: "12px"},
		{id: "border-important", property: "border-left-width", want: "4px"},
		{id: "margin-longhand-important", property: "margin-left", want: "9px"},
	} {
		style, err := doc.ComputedStyle("#" + tc.id)
		if err != nil {
			t.Fatalf("ComputedStyle(#%s): %v", tc.id, err)
		}
		if got, ok := style.Get(tc.property); !ok || got != tc.want {
			t.Errorf("#%s %s = %q (present=%v), want %q", tc.id, tc.property, got, ok, tc.want)
		}
	}
	// Recompute with fresh ancestor caches to catch map-order-dependent
	// shorthand candidate arbitration.
	for iteration := 0; iteration < 128; iteration++ {
		for _, tc := range []struct {
			id, property, want string
		}{
			{id: "margin-later", property: "margin-left", want: "4px"},
			{id: "border-important", property: "border-left-width", want: "4px"},
		} {
			style, err := doc.ComputedStyle("#" + tc.id)
			if err != nil {
				t.Fatalf("iteration %d ComputedStyle(#%s): %v", iteration, tc.id, err)
			}
			if got, ok := style.Get(tc.property); !ok || got != tc.want {
				t.Fatalf("iteration %d #%s %s = %q (present=%v), want %q",
					iteration, tc.id, tc.property, got, ok, tc.want)
			}
		}
	}

}


func TestCSSVarBorderShorthandExpandsOnlyUnambiguousWidth(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<!doctype html>
		<html><head><style>
			#valid {
				--border: solid 2px red;
				border: var(--border);
			}
			#no-width {
				--border: solid red;
				border: var(--border);
			}
			#multiple-widths {
				--border: 1px 2px solid;
				border: var(--border);
			}
		</style></head><body>
			<p id="valid"></p>
			<p id="no-width"></p>
			<p id="multiple-widths"></p>
		</body></html>`))
	if err != nil {
		t.Fatal(err)
	}
	style, err := doc.ComputedStyle("#valid")
	if err != nil {
		t.Fatal(err)
	}
	for _, property := range []string{"border-top-width", "border-right-width", "border-bottom-width", "border-left-width"} {
		if got, ok := style.Get(property); !ok || got != "2px" {
			t.Errorf("#valid %s = %q (present=%v), want 2px", property, got, ok)
		}
	}
	for _, id := range []string{"no-width", "multiple-widths"} {
		style, err := doc.ComputedStyle("#" + id)
		if err != nil {
			t.Fatalf("ComputedStyle(#%s): %v", id, err)
		}
		for _, property := range []string{"border-top-width", "border-right-width", "border-bottom-width", "border-left-width"} {
			if _, ok := style.Get(property); ok {
				t.Errorf("#%s unexpectedly expanded %s", id, property)
			}
		}
	}
}


func TestCSSVarBorderShorthandPreservesWidthCascadeMetadata(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<!doctype html>
		<html><head><style>
			#shorthand-later {
				--border: solid 2px red;
				border-left-width: 9px;
				border: var(--border);
			}
			#longhand-later {
				--border: solid 2px red;
				border: var(--border);
				border-left-width: 9px;
			}
			#important-shorthand {
				--border: solid 2px red;
				border: var(--border) !important;
				border-left-width: 9px;
			}
			#important-longhand {
				--border: solid 2px red;
				border: var(--border);
				border-left-width: 9px !important;
			}
		</style></head><body>
			<p id="shorthand-later"></p>
			<p id="longhand-later"></p>
			<p id="important-shorthand"></p>
			<p id="important-longhand"></p>
		</body></html>`))
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		id, want string
	}{
		{id: "shorthand-later", want: "2px"},
		{id: "longhand-later", want: "9px"},
		{id: "important-shorthand", want: "2px"},
		{id: "important-longhand", want: "9px"},
	} {
		style, err := doc.ComputedStyle("#" + tc.id)
		if err != nil {
			t.Fatalf("ComputedStyle(#%s): %v", tc.id, err)
		}
		if got, ok := style.Get("border-left-width"); !ok || got != tc.want {
			t.Errorf("#%s border-left-width = %q (present=%v), want %q", tc.id, got, ok, tc.want)
		}
	}
}


func TestCSSVarBorderShorthandRecognizesNamedWidthTokens(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<!doctype html>
		<html><head><style>
			#thin { --border: solid thin red; border: var(--border); }
			#medium { --border: medium dashed blue; border: var(--border); }
			#thick { --border: green dotted thick; border: var(--border); }
			#pixel { --border: solid 3px red; border: var(--border); }
			#negative { --border: solid -2px red; border: var(--border); }
		</style></head><body>
			<p id="thin"></p><p id="medium"></p><p id="thick"></p>
			<p id="pixel"></p><p id="negative"></p>
		</body></html>`))
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ id, want string }{
		{id: "thin", want: "thin"},
		{id: "medium", want: "medium"},
		{id: "thick", want: "thick"},
		{id: "pixel", want: "3px"},
	} {
		style, err := doc.ComputedStyle("#" + tc.id)
		if err != nil { t.Fatalf("ComputedStyle(#%s): %v", tc.id, err) }
		for _, property := range []string{"border-top-width", "border-right-width", "border-bottom-width", "border-left-width"} {
			if got, ok := style.Get(property); !ok || got != tc.want {
				t.Errorf("#%s %s = %q (present=%v), want %q", tc.id, property, got, ok, tc.want)
			}
		}
	}
	style, err := doc.ComputedStyle("#negative")
	if err != nil { t.Fatal(err) }
	for _, property := range []string{"border-top-width", "border-right-width", "border-bottom-width", "border-left-width"} {
		if _, ok := style.Get(property); ok {
			t.Errorf("#negative unexpectedly expanded %s", property)
		}
	}
}


func TestCSSVarBorderShorthandZeroAndCaseInsensitiveNamedWidths(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<!doctype html>
		<html><head><style>
			#zero { --border: dashed 0 red; border: var(--border); }
			#mixed-case { --border: THiN solid blue; border: var(--border); }
			#style-color-only { --border: solid red; border: var(--border); }
		</style></head><body>
			<p id="zero"></p><p id="mixed-case"></p><p id="style-color-only"></p>
		</body></html>`))
	if err != nil { t.Fatal(err) }
	for _, tc := range []struct{ id, want string }{
		{id: "zero", want: "0"},
		{id: "mixed-case", want: "THiN"},
	} {
		style, err := doc.ComputedStyle("#" + tc.id)
		if err != nil { t.Fatalf("ComputedStyle(#%s): %v", tc.id, err) }
		for _, property := range []string{"border-top-width", "border-right-width", "border-bottom-width", "border-left-width"} {
			if got, ok := style.Get(property); !ok || got != tc.want {
				t.Errorf("#%s %s = %q (present=%v), want %q", tc.id, property, got, ok, tc.want)
			}
		}
	}
	style, err := doc.ComputedStyle("#style-color-only")
	if err != nil { t.Fatal(err) }
	for _, property := range []string{"border-top-width", "border-right-width", "border-bottom-width", "border-left-width"} {
		if _, ok := style.Get(property); ok {
			t.Errorf("#style-color-only unexpectedly expanded %s", property)
		}
	}
}


func TestCSSVarBorderShorthandWidthExtractionIgnoresStyleAndColorOrder(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<!doctype html>
		<html><head><style>
			#width-first { --border: 2px solid red; border: var(--border); }
			#width-last { --border: #123456 dashed 4px; border: var(--border); }
			#hex-before { --border: #abcdef 5px dotted; border: var(--border); }
			#style-color-only { --border: dashed #123456; border: var(--border); }
		</style></head><body>
			<p id="width-first"></p><p id="width-last"></p>
			<p id="hex-before"></p><p id="style-color-only"></p>
		</body></html>`))
	if err != nil { t.Fatal(err) }
	for _, tc := range []struct{ id, want string }{
		{id: "width-first", want: "2px"},
		{id: "width-last", want: "4px"},
		{id: "hex-before", want: "5px"},
	} {
		style, err := doc.ComputedStyle("#" + tc.id)
		if err != nil { t.Fatalf("ComputedStyle(#%s): %v", tc.id, err) }
		for _, property := range []string{"border-top-width", "border-right-width", "border-bottom-width", "border-left-width"} {
			if got, ok := style.Get(property); !ok || got != tc.want {
				t.Errorf("#%s %s = %q (present=%v), want %q", tc.id, property, got, ok, tc.want)
			}
		}
	}
	style, err := doc.ComputedStyle("#style-color-only")
	if err != nil { t.Fatal(err) }
	for _, property := range []string{"border-top-width", "border-right-width", "border-bottom-width", "border-left-width"} {
		if _, ok := style.Get(property); ok {
			t.Errorf("#style-color-only unexpectedly expanded %s", property)
		}
	}
}


func TestCSSVarBorderShorthandRejectsMultipleWidthCandidates(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<!doctype html>
		<html><head><style>
			#named-and-length { --border: thin 2px solid red; border: var(--border); }
			#zero-and-named { --border: 0 medium dashed blue; border: var(--border); }
			#duplicate-named { --border: thin thick solid green; border: var(--border); }
			#zero-and-length { --border: 0 3px dotted black; border: var(--border); }
			#single-width { --border: solid thick red; border: var(--border); }
		</style></head><body>
			<p id="named-and-length"></p><p id="zero-and-named"></p>
			<p id="duplicate-named"></p><p id="zero-and-length"></p>
			<p id="single-width"></p>
		</body></html>`))
	if err != nil { t.Fatal(err) }

	for _, id := range []string{"named-and-length", "zero-and-named", "duplicate-named", "zero-and-length"} {
		style, err := doc.ComputedStyle("#" + id)
		if err != nil { t.Fatalf("ComputedStyle(#%s): %v", id, err) }
		for _, property := range []string{"border-top-width", "border-right-width", "border-bottom-width", "border-left-width"} {
			if _, ok := style.Get(property); ok {
				t.Errorf("#%s unexpectedly expanded ambiguous border shorthand into %s", id, property)
			}
		}
	}
	style, err := doc.ComputedStyle("#single-width")
	if err != nil { t.Fatal(err) }
	for _, property := range []string{"border-top-width", "border-right-width", "border-bottom-width", "border-left-width"} {
		if got, ok := style.Get(property); !ok || got != "thick" {
			t.Errorf("#single-width %s = %q (present=%v), want thick", property, got, ok)
		}
	}
}


func TestCSSVarBorderShorthandNonWidthTokensDoNotCountAsWidths(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<!doctype html>
		<html><head><style>
			#repeated-style { --border: 2px solid dashed red; border: var(--border); }
			#color-like-tokens { --border: blue #123456 3px dotted; border: var(--border); }
			#repeated-style-no-width { --border: solid dashed red; border: var(--border); }
		</style></head><body>
			<p id="repeated-style"></p><p id="color-like-tokens"></p>
			<p id="repeated-style-no-width"></p>
		</body></html>`))
	if err != nil { t.Fatal(err) }
	for _, tc := range []struct{ id, want string }{
		{id: "repeated-style", want: "2px"},
		{id: "color-like-tokens", want: "3px"},
	} {
		style, err := doc.ComputedStyle("#" + tc.id)
		if err != nil { t.Fatalf("ComputedStyle(#%s): %v", tc.id, err) }
		for _, property := range []string{"border-top-width", "border-right-width", "border-bottom-width", "border-left-width"} {
			if got, ok := style.Get(property); !ok || got != tc.want {
				t.Errorf("#%s %s = %q (present=%v), want %q", tc.id, property, got, ok, tc.want)
			}
		}
	}
	style, err := doc.ComputedStyle("#repeated-style-no-width")
	if err != nil { t.Fatal(err) }
	for _, property := range []string{"border-top-width", "border-right-width", "border-bottom-width", "border-left-width"} {
		if _, ok := style.Get(property); ok {
			t.Errorf("#repeated-style-no-width unexpectedly expanded %s", property)
		}
	}
}


func TestCSSVarBorderAmbiguousShorthandPreservesWidthCascade(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<!doctype html>
		<html><head><style>
			#before-ambiguous {
				border-left-width: 7px;
				--ambiguous: thin 2px solid red;
				border: var(--ambiguous);
			}
			#after-ambiguous {
				--ambiguous: 0 medium dashed blue;
				border: var(--ambiguous);
				border-left-width: 9px;
			}
			#important-longhand {
				border-left-width: 11px !important;
				--ambiguous: thin thick solid green;
				border: var(--ambiguous);
			}
			#important-shorthand {
				border-left-width: 13px;
				--ambiguous: 1px 2px dotted black;
				border: var(--ambiguous) !important;
			}
		</style></head><body>
			<p id="before-ambiguous"></p><p id="after-ambiguous"></p>
			<p id="important-longhand"></p><p id="important-shorthand"></p>
		</body></html>`))
	if err != nil { t.Fatal(err) }
	for _, tc := range []struct{ id, want string }{
		{id: "before-ambiguous", want: "7px"},
		{id: "after-ambiguous", want: "9px"},
		{id: "important-longhand", want: "11px"},
		{id: "important-shorthand", want: "13px"},
	} {
		style, err := doc.ComputedStyle("#" + tc.id)
		if err != nil { t.Fatalf("ComputedStyle(#%s): %v", tc.id, err) }
		if got, ok := style.Get("border-left-width"); !ok || got != tc.want {
			t.Errorf("#%s border-left-width = %q (present=%v), want %q", tc.id, got, ok, tc.want)
		}
	}
}


func TestCSSVarBorderShorthandFallbackExpansionBoundaries(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<!doctype html>
		<html><head><style>
			#unresolved {
				border-left-width: 7px;
				border: var(--missing);
			}
			#valid-fallback {
				border: var(--missing, solid 3px red);
			}
			#ambiguous-fallback {
				border: var(--missing, thin 2px solid blue);
			}
			#nested-valid-fallback {
				border: var(--outer, var(--inner, dashed thick green));
			}
		</style></head><body>
			<p id="unresolved"></p><p id="valid-fallback"></p>
			<p id="ambiguous-fallback"></p><p id="nested-valid-fallback"></p>
		</body></html>`))
	if err != nil { t.Fatal(err) }

	style, err := doc.ComputedStyle("#unresolved")
	if err != nil { t.Fatal(err) }
	if got, ok := style.Get("border-left-width"); ok {
		t.Errorf("invalid unresolved border shorthand exposed earlier border-left-width %q", got)
	}
	for _, tc := range []struct{ id, want string }{
		{id: "valid-fallback", want: "3px"},
		{id: "nested-valid-fallback", want: "thick"},
	} {
		style, err := doc.ComputedStyle("#" + tc.id)
		if err != nil { t.Fatalf("ComputedStyle(#%s): %v", tc.id, err) }
		for _, property := range []string{"border-top-width", "border-right-width", "border-bottom-width", "border-left-width"} {
			if got, ok := style.Get(property); !ok || got != tc.want {
				t.Errorf("#%s %s = %q (present=%v), want %q", tc.id, property, got, ok, tc.want)
			}
		}
	}
	style, err = doc.ComputedStyle("#ambiguous-fallback")
	if err != nil { t.Fatal(err) }
	for _, property := range []string{"border-top-width", "border-right-width", "border-bottom-width", "border-left-width"} {
		if _, ok := style.Get(property); ok {
			t.Errorf("#ambiguous-fallback unexpectedly expanded %s", property)
		}
	}
}


func TestCSSVarBorderShorthandRejectsMixedCSSWideKeywords(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<!doctype html>
		<html><head><style>
			#inherit { --value: inherit 2px solid red; border: var(--value); }
			#initial { --value: dashed initial blue; border: var(--value); }
			#unset { --value: green 3px unset; border: var(--value); }
			#nested { --inner: 4px unset; --outer: solid var(--inner); border: var(--outer); }
			#valid { --value: solid 5px red; border: var(--value); }
		</style></head><body>
			<p id="inherit"></p><p id="initial"></p><p id="unset"></p>
			<p id="nested"></p><p id="valid"></p>
		</body></html>`))
	if err != nil { t.Fatal(err) }
	for _, id := range []string{"inherit", "initial", "unset", "nested"} {
		style, err := doc.ComputedStyle("#" + id)
		if err != nil { t.Fatalf("ComputedStyle(#%s): %v", id, err) }
		for _, property := range []string{"border-top-width", "border-right-width", "border-bottom-width", "border-left-width"} {
			if _, ok := style.Get(property); ok {
				t.Errorf("#%s unexpectedly expanded mixed CSS-wide keyword into %s", id, property)
			}
		}
	}
	style, err := doc.ComputedStyle("#valid")
	if err != nil { t.Fatal(err) }
	for _, property := range []string{"border-top-width", "border-right-width", "border-bottom-width", "border-left-width"} {
		if got, ok := style.Get(property); !ok || got != "5px" {
			t.Errorf("#valid %s = %q (present=%v), want 5px", property, got, ok)
		}
	}
}


func TestCSSVarBorderShorthandWideKeywordComponentsAreCaseInsensitive(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<!doctype html>
		<html><head><style>
			#inherit { --value: INHERIT 2px solid red; border: var(--value); }
			#initial { --value: dashed InItIaL blue; border: var(--value); }
			#unset { --value: green 3px UnSeT; border: var(--value); }
			#revert { --value: ReVeRt solid 4px; border: var(--value); }
			#revert-layer { --value: 5px ReVeRt-LaYeR dotted; border: var(--value); }
			#nested { --inner: 6px uNsEt; --outer: solid var(--inner); border: var(--outer); }
			#valid { --value: THICK solid red; border: var(--value); }
		</style></head><body>
			<p id="inherit"></p><p id="initial"></p><p id="unset"></p>
			<p id="revert"></p><p id="revert-layer"></p><p id="nested"></p><p id="valid"></p>
		</body></html>`))
	if err != nil { t.Fatal(err) }
	for _, id := range []string{"inherit", "initial", "unset", "revert", "revert-layer", "nested"} {
		style, err := doc.ComputedStyle("#" + id)
		if err != nil { t.Fatalf("ComputedStyle(#%s): %v", id, err) }
		for _, property := range []string{"border-top-width", "border-right-width", "border-bottom-width", "border-left-width"} {
			if _, ok := style.Get(property); ok {
				t.Errorf("#%s unexpectedly expanded CSS-wide keyword into %s", id, property)
			}
		}
	}
	style, err := doc.ComputedStyle("#valid")
	if err != nil { t.Fatal(err) }
	for _, property := range []string{"border-top-width", "border-right-width", "border-bottom-width", "border-left-width"} {
		if got, ok := style.Get(property); !ok || got != "THICK" {
			t.Errorf("#valid %s = %q (present=%v), want THICK", property, got, ok)
		}
	}
}


func TestCSSVarBorderShorthandWhitespaceAndFallbackRegressionMatrix(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<!doctype html>
		<html><head><style>
			#whitespace { --border: solid	2px
red; border: var(--border); }
			#fallback-whitespace { --border: var(--missing, dashed	0.5px
blue); border: var(--border); }
			#fallback-multiple-widths { --border: var(--missing, thin	2px solid red); border: var(--border); }
			#fallback-wide-keyword { --border: var(--missing, inherit	2px solid red); border: var(--border); }
		</style></head><body>
			<p id="whitespace"></p><p id="fallback-whitespace"></p>
			<p id="fallback-multiple-widths"></p><p id="fallback-wide-keyword"></p>
		</body></html>`))
	if err != nil {
		t.Fatal(err)
	}

	for _, tc := range []struct {
		id, want string
		valid    bool
	}{
		{id: "whitespace", want: "2px", valid: true},
		{id: "fallback-whitespace", want: "0.5px", valid: true},
		{id: "fallback-multiple-widths"},
		{id: "fallback-wide-keyword"},
	} {
		style, err := doc.ComputedStyle("#" + tc.id)
		if err != nil {
			t.Fatalf("ComputedStyle(#%s): %v", tc.id, err)
		}
		for _, property := range []string{"border-top-width", "border-right-width", "border-bottom-width", "border-left-width"} {
			got, ok := style.Get(property)
			if tc.valid {
				if !ok || got != tc.want {
					t.Errorf("#%s %s = %q (present=%v), want %q", tc.id, property, got, ok, tc.want)
				}
			} else if ok {
				t.Errorf("#%s unexpectedly expanded invalid fallback into %s = %q", tc.id, property, got)
			}
		}
	}
}


func TestCSSVarBorderShorthandCommentRemovalPreservesTokenBoundaries(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<!doctype html>
		<html><head><style>
			#joined { --border: solid/**/2px red; border: var(--border); }
			#separated { --border: solid/**/ 3px/**/ red; border: var(--border); }
			#fallback-joined { --border: var(--missing, solid/**/4px red); border: var(--border); }
			#fallback-separated { --inner: var(--missing, solid/**/ 5px/**/ red); --border: var(--inner); border: var(--border); }
		</style></head><body>
			<p id="joined"></p><p id="separated"></p>
			<p id="fallback-joined"></p><p id="fallback-separated"></p>
		</body></html>`))
	if err != nil {
		t.Fatal(err)
	}

	for _, id := range []string{"joined", "fallback-joined"} {
		style, err := doc.ComputedStyle("#" + id)
		if err != nil {
			t.Fatalf("ComputedStyle(#%s): %v", id, err)
		}
		for _, property := range []string{"border-top-width", "border-right-width", "border-bottom-width", "border-left-width"} {
			if got, ok := style.Get(property); ok {
				t.Errorf("#%s comment-joined token unexpectedly expanded %s = %q", id, property, got)
			}
		}
	}

	for _, tc := range []struct {
		id, want string
	}{
		{id: "separated", want: "3px"},
		{id: "fallback-separated", want: "5px"},
	} {
		style, err := doc.ComputedStyle("#" + tc.id)
		if err != nil {
			t.Fatalf("ComputedStyle(#%s): %v", tc.id, err)
		}
		for _, property := range []string{"border-top-width", "border-right-width", "border-bottom-width", "border-left-width"} {
			if got, ok := style.Get(property); !ok || got != tc.want {
				t.Errorf("#%s %s = %q (present=%v), want %q", tc.id, property, got, ok, tc.want)
			}
		}
	}
}


func TestCSSVarBorderShorthandRecognizesEscapedWidthTokens(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<!doctype html>
		<html><head><style>
			#direct-keyword { border: t\68 in solid red; }
			#direct-dimension { border: 2p\78  solid blue; }
			#variable-keyword { --width: t\68 in; border: var(--width) solid green; }
			#fallback-dimension { border: var(--missing, 3p\78) solid black; }
			#escaped-whitespace { border: th\ in solid red; }
			#multiple-widths { border: t\68 in 2px solid red; }
		</style></head><body>
			<p id="direct-keyword"></p><p id="direct-dimension"></p>
			<p id="variable-keyword"></p><p id="fallback-dimension"></p>
			<p id="escaped-whitespace"></p><p id="multiple-widths"></p>
		</body></html>`))
	if err != nil {
		t.Fatal(err)
	}

	for _, tc := range []struct {
		id, want string
	}{
		{id: "direct-keyword", want: `t\68 in`},
		{id: "direct-dimension", want: `2p\78`},
		{id: "variable-keyword", want: `t\68 in`},
		{id: "fallback-dimension", want: `3p\78`},
	} {
		style, err := doc.ComputedStyle("#" + tc.id)
		if err != nil {
			t.Fatalf("ComputedStyle(#%s): %v", tc.id, err)
		}
		for _, property := range []string{"border-top-width", "border-right-width", "border-bottom-width", "border-left-width"} {
			if got, ok := style.Get(property); !ok || got != tc.want {
				t.Errorf("#%s %s = %q (present=%v), want original escaped token %q", tc.id, property, got, ok, tc.want)
			}
		}
	}

	for _, id := range []string{"escaped-whitespace", "multiple-widths"} {
		style, err := doc.ComputedStyle("#" + id)
		if err != nil {
			t.Fatalf("ComputedStyle(#%s): %v", id, err)
		}
		for _, property := range []string{"border-top-width", "border-right-width", "border-bottom-width", "border-left-width"} {
			if got, ok := style.Get(property); ok {
				t.Errorf("#%s unexpectedly expanded %s = %q", id, property, got)
			}
		}
	}
}


func TestCSSVarBorderShorthandRejectsEscapedCSSWideKeywordComponents(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<!doctype html>
		<html><head><style>
			#inherit { border: in\68 erit 2px solid red; }
			#initial { border: ini\74 ial 2px solid red; }
			#unset { --keyword: un\73 et; border: var(--keyword) 2px solid red; }
			#revert { border: var(--missing, re\76 ert) 2px solid red; }
			#revert-layer { --keyword: revert-\6c ayer; border: var(--missing, var(--keyword)) 2px solid red; }
		</style></head><body>
			<p id="inherit"></p><p id="initial"></p><p id="unset"></p>
			<p id="revert"></p><p id="revert-layer"></p>
		</body></html>`))
	if err != nil {
		t.Fatal(err)
	}

	for _, id := range []string{"inherit", "initial", "unset", "revert", "revert-layer"} {
		style, err := doc.ComputedStyle("#" + id)
		if err != nil {
			t.Fatalf("ComputedStyle(#%s): %v", id, err)
		}
		for _, property := range []string{"border-top-width", "border-right-width", "border-bottom-width", "border-left-width"} {
			if got, ok := style.Get(property); ok {
				t.Errorf("#%s unexpectedly expanded escaped CSS-wide component into %s = %q", id, property, got)
			}
		}
	}
}


func TestCSSBorderShorthandClassifiersRejectMalformedEscapedTokens(t *testing.T) {
	invalidUTF8 := string([]byte{0x74, 0x68, 0x5c, 0xff})
	cases := []struct {
		name, value string
	}{
		{name: "trailing escape", value: string([]byte{'t', 'h', '\\'})},
		{name: "escaped LF", value: "th\\\nin"},
		{name: "escaped CR", value: "th\\\rin"},
		{name: "escaped form feed", value: "th\\\fin"},
		{name: "invalid UTF-8 after escape", value: invalidUTF8},
		{name: "escaped punctuation", value: `th\/in`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if isCSSBorderWidthComponent(tc.value) {
				t.Errorf("isCSSBorderWidthComponent(%q) = true, want false", tc.value)
			}
			if isCSSWideKeywordComponent(tc.value) {
				t.Errorf("isCSSWideKeywordComponent(%q) = true, want false", tc.value)
			}
		})
	}
	for _, tc := range []struct {
		value string
		want  bool
	}{
		{value: `t\68 in`, want: true},
		{value: `2p\78`, want: true},
		{value: `in\68 erit`, want: false},
	} {
		if got := isCSSBorderWidthComponent(tc.value); got != tc.want {
			t.Errorf("isCSSBorderWidthComponent(%q) = %v, want %v", tc.value, got, tc.want)
		}
	}
	if !isCSSWideKeywordComponent(`in\68 erit`) {
		t.Error("escaped inherit should remain a CSS-wide keyword")
	}
}

func TestCSSVarBorderShorthandMalformedEscapesDoNotExpandWidth(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<!doctype html>
		<html><head><style>
			#direct { border: th\/in solid red; }
			#fallback { border: var(--missing, th\/in) solid blue; }
			#valid { border: var(--missing, t\68 in) solid green; }
		</style></head><body>
			<p id="direct"></p><p id="fallback"></p><p id="valid"></p>
		</body></html>`))
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"direct", "fallback"} {
		style, err := doc.ComputedStyle("#" + id)
		if err != nil {
			t.Fatalf("ComputedStyle(#%s): %v", id, err)
		}
		for _, property := range []string{"border-top-width", "border-right-width", "border-bottom-width", "border-left-width"} {
			if got, ok := style.Get(property); ok {
				t.Errorf("#%s malformed escaped token unexpectedly expanded %s = %q", id, property, got)
			}
		}
	}
	style, err := doc.ComputedStyle("#valid")
	if err != nil {
		t.Fatal(err)
	}
	for _, property := range []string{"border-top-width", "border-right-width", "border-bottom-width", "border-left-width"} {
		if got, ok := style.Get(property); !ok || got != `t\68 in` {
			t.Errorf("#valid %s = %q (present=%v), want original escaped width token", property, got, ok)
		}
	}
}


func TestCSSBorderShorthandHexEscapeTokenBoundaries(t *testing.T) {
	for _, tc := range []struct {
		name, value string
		want bool
	}{
		{name: "one digit plus terminator", value: `t\68 in`, want: true},
		{name: "six digits plus terminator", value: `t\000068 ick`, want: true},
		{name: "six digits dimension", value: `2p\000078`, want: true},
		{name: "seventh digit changes code point", value: `2p\0000780`, want: false},
		{name: "hex terminator tab", value: "t\\68\tick", want: true},
		{name: "hex terminator CRLF", value: "t\\68\r\nick", want: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := isCSSBorderWidthComponent(tc.value); got != tc.want {
				t.Errorf("isCSSBorderWidthComponent(%q) = %v, want %v", tc.value, got, tc.want)
			}
		})
	}
}

func TestCSSVarBorderShorthandHexEscapeTokenBoundaries(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<!doctype html>
		<html><head><style>
			#direct-keyword { border: t\000068 ick solid red; }
			#direct-dimension { border: 2p\000078  solid blue; }
			#variable-keyword { --width: t\000068 ick; border: var(--width) solid green; }
			#fallback-dimension { border: var(--missing, 3p\000078) solid black; }
			#seventh-digit { border: var(--missing, 2p\0000780) solid red; }
		</style></head><body>
			<p id="direct-keyword"></p><p id="direct-dimension"></p>
			<p id="variable-keyword"></p><p id="fallback-dimension"></p>
			<p id="seventh-digit"></p>
		</body></html>`))
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		id, want string
	}{
		{id: "direct-keyword", want: `t\000068 ick`},
		{id: "direct-dimension", want: `2p\000078`},
		{id: "variable-keyword", want: `t\000068 ick`},
		{id: "fallback-dimension", want: `3p\000078`},
	} {
		style, err := doc.ComputedStyle("#" + tc.id)
		if err != nil {
			t.Fatalf("ComputedStyle(#%s): %v", tc.id, err)
		}
		for _, property := range []string{"border-top-width", "border-right-width", "border-bottom-width", "border-left-width"} {
			if got, ok := style.Get(property); !ok || got != tc.want {
				t.Errorf("#%s %s = %q (present=%v), want original escaped token %q", tc.id, property, got, ok, tc.want)
			}
		}
	}
	style, err := doc.ComputedStyle("#seventh-digit")
	if err != nil {
		t.Fatal(err)
	}
	for _, property := range []string{"border-top-width", "border-right-width", "border-bottom-width", "border-left-width"} {
		if got, ok := style.Get(property); ok {
			t.Errorf("#seventh-digit unexpectedly expanded %s = %q", property, got)
		}
	}
}


func TestCSSVarBorderShorthandEscapedStyleAndColorComponents(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<!doctype html>
		<html><head><style>
			#style-before { border: s\6flid 2px r\65 d; }
			#color-before { border: r\65 d d\6ftted 3px; }
			#style-color-only { border: s\6flid r\65 d; }
			#custom-components {
				--style: s\6flid;
				--color: r\65 d;
				--width: 4px;
				border: var(--style) var(--width) var(--color);
			}
			#fallback-components { border: var(--missing, d\61 shed 5px b\6cue); }
			#nested-fallback { border: var(--outer, var(--inner, s\6flid 6px r\65 d)); }
			#fallback-style-color-only { border: var(--missing, s\6flid r\65 d); }
		</style></head><body>
			<p id="style-before"></p><p id="color-before"></p>
			<p id="style-color-only"></p><p id="custom-components"></p>
			<p id="fallback-components"></p><p id="nested-fallback"></p>
			<p id="fallback-style-color-only"></p>
		</body></html>`))
	if err != nil {
		t.Fatal(err)
	}

	for _, tc := range []struct {
		id, want string
	}{
		{id: "style-before", want: "2px"},
		{id: "color-before", want: "3px"},
		{id: "custom-components", want: "4px"},
		{id: "fallback-components", want: "5px"},
		{id: "nested-fallback", want: "6px"},
	} {
		style, err := doc.ComputedStyle("#" + tc.id)
		if err != nil {
			t.Fatalf("ComputedStyle(#%s): %v", tc.id, err)
		}
		for _, property := range []string{"border-top-width", "border-right-width", "border-bottom-width", "border-left-width"} {
			if got, ok := style.Get(property); !ok || got != tc.want {
				t.Errorf("#%s %s = %q (present=%v), want %q", tc.id, property, got, ok, tc.want)
			}
		}
	}

	for _, id := range []string{"style-color-only", "fallback-style-color-only"} {
		style, err := doc.ComputedStyle("#" + id)
		if err != nil {
			t.Fatalf("ComputedStyle(#%s): %v", id, err)
		}
		for _, property := range []string{"border-top-width", "border-right-width", "border-bottom-width", "border-left-width"} {
			if got, ok := style.Get(property); ok {
				t.Errorf("#%s style/color-only components unexpectedly expanded %s = %q", id, property, got)
			}
		}
	}
}


func TestCSSVarBackedShorthandCascadeSpecificityAndStylesheetOrder(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<!doctype html>
		<html><head>
		<style>
			.low-specificity {
				--box: 1px 2px;
				margin: var(--box);
			}
			#specificity-longhand { margin-left: 9px; }
			#specificity-shorthand {
				--box: 3px 4px;
				margin: var(--box);
			}
			.low-longhand { margin-left: 11px; }
			#block-order-forward {
				--box: 5px 6px;
				margin: var(--box);
			}
		</style>
		<style>
			#block-order-forward { margin-left: 13px; }
			#block-order-reverse { margin-left: 15px; }
			#block-order-reverse {
				--box: 7px 8px;
				margin: var(--box);
			}
			#important-longhand.important-longhand { margin-left: 17px !important; }
			.important-shorthand { margin-left: 18px; }
			#important-shorthand {
				--box: 9px 10px;
				margin: var(--box) !important;
			}
			#important-longhand {
				--box: 11px 12px;
				margin: var(--box) !important;
			}
		</style>
		</head><body>
			<p id="specificity-longhand" class="low-specificity"></p>
			<p id="specificity-shorthand" class="low-longhand"></p>
			<p id="block-order-forward"></p>
			<p id="block-order-reverse"></p>
			<p id="important-longhand" class="important-longhand"></p>
			<p id="important-shorthand"></p>
		</body></html>`))
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		id, want string
	}{
		{id: "specificity-longhand", want: "9px"},
		{id: "specificity-shorthand", want: "4px"},
		{id: "block-order-forward", want: "13px"},
		{id: "block-order-reverse", want: "8px"},
		{id: "important-longhand", want: "17px"},
		{id: "important-shorthand", want: "10px"},
	} {
		style, err := doc.ComputedStyle("#" + tc.id)
		if err != nil {
			t.Fatalf("ComputedStyle(#%s): %v", tc.id, err)
		}
		if got, ok := style.Get("margin-left"); !ok || got != tc.want {
			t.Errorf("#%s margin-left = %q (present=%v), want %q", tc.id, got, ok, tc.want)
		}
	}
}


func TestCSSVarBackedShorthandInvalidAtComputedValueRetainsCascadePosition(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<!doctype html>
		<html><head><style>
			#unresolved-later {
				margin-left: 9px;
				margin: var(--missing);
			}
			#invalid-fallback-later {
				padding-left: 8px;
				padding: var(--missing, 1px 2px 3px 4px 5px);
			}
			#important-invalid {
				margin-left: 7px;
				margin: var(--missing) !important;
			}
			#later-important-longhand {
				margin: var(--missing) !important;
				margin-left: 12px !important;
			}
			#border-invalid-later {
				border-left-width: 13px;
				border: var(--missing);
			}
		</style></head><body>
			<p id="unresolved-later"></p>
			<p id="invalid-fallback-later"></p>
			<p id="important-invalid"></p>
			<p id="later-important-longhand"></p>
			<p id="border-invalid-later"></p>
		</body></html>`))
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		id, property, want string
	}{
		{id: "unresolved-later", property: "margin-left", want: "0"},
		{id: "invalid-fallback-later", property: "padding-left", want: "0"},
		{id: "important-invalid", property: "margin-left", want: "0"},
		{id: "later-important-longhand", property: "margin-left", want: "12px"},
	} {
		style, err := doc.ComputedStyle("#" + tc.id)
		if err != nil {
			t.Fatalf("ComputedStyle(#%s): %v", tc.id, err)
		}
		if got, ok := style.Get(tc.property); !ok || got != tc.want {
			t.Errorf("#%s %s = %q (present=%v), want %q", tc.id, tc.property, got, ok, tc.want)
		}
	}
}


func TestCSSVarBackedBorderInvalidAtComputedValueDoesNotRevealEarlierWidth(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<!doctype html>
		<html><head><style>
			#invalid-border {
				border-left-width: 13px;
				border: var(--missing);
			}
		</style></head><body><p id="invalid-border"></p></body></html>`))
	if err != nil {
		t.Fatal(err)
	}
	style, err := doc.ComputedStyle("#invalid-border")
	if err != nil {
		t.Fatal(err)
	}
	if got, ok := style.Get("border-left-width"); ok {
		t.Errorf("invalid variable-backed border shorthand revealed earlier border-left-width %q", got)
	}
}


func TestCSSVarSubstitutedRollbackKeywordsInvalidateShorthands(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<!doctype html>
		<html><head><style>
			#escaped-custom-property {
				--rollback: r\65 vert;
				margin-left: 6px;
				margin: var(--rollback);
			}
			#escaped-fallback {
				padding-left: 5px;
				padding: var(--missing, r\65 vert-layer);
			}
			#margin-revert {
				margin-left: 9px;
				margin: var(--missing, revert);
			}
			#padding-revert-layer {
				padding-left: 8px;
				padding: var(--missing, revert-layer);
			}
			#border-width-revert {
				border-left-width: 7px;
				border-width: var(--missing, revert);
			}
			#overflow-revert-layer {
				overflow-x: hidden;
				overflow: var(--missing, revert-layer);
			}
		</style></head><body>
			<p id="escaped-custom-property"></p>
			<p id="escaped-fallback"></p>
			<p id="margin-revert"></p>
			<p id="padding-revert-layer"></p>
			<p id="border-width-revert"></p>
			<p id="overflow-revert-layer"></p>
		</body></html>`))
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		id, property, want string
	}{
		{id: "escaped-custom-property", property: "margin-left", want: "0"},
		{id: "escaped-fallback", property: "padding-left", want: "0"},
		{id: "margin-revert", property: "margin-left", want: "0"},
		{id: "padding-revert-layer", property: "padding-left", want: "0"},
		{id: "overflow-revert-layer", property: "overflow-x", want: "visible"},
	} {
		style, err := doc.ComputedStyle("#" + tc.id)
		if err != nil {
			t.Fatalf("ComputedStyle(#%s): %v", tc.id, err)
		}
		if got, ok := style.Get(tc.property); !ok || got != tc.want {
			t.Errorf("#%s %s = %q (present=%v), want %q", tc.id, tc.property, got, ok, tc.want)
		}
	}
	style, err := doc.ComputedStyle("#border-width-revert")
	if err != nil {
		t.Fatal(err)
	}
	if got, ok := style.Get("border-left-width"); ok {
		t.Errorf("substituted revert exposed border-left-width %q instead of unset behavior", got)
	}
}


func TestCSSVarBackedShorthandRestoresInheritedCustomPropertyAfterLocalInvalidation(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<!doctype html>
		<html><head><style>
			#fallback-parent {
				--base-spacing: 4px 5px;
				--spacing: var(--missing-spacing, var(--base-spacing));
			}
			#fallback-child {
				--spacing: var(--missing-local-spacing);
				margin: var(--spacing);
				margin-left: 12px;
			}
			#cycle-parent {
				--spacing: 8px 9px;
			}
			#cycle-child {
				--spacing: var(--cycle-a);
				--cycle-a: var(--cycle-b);
				--cycle-b: var(--cycle-a);
				padding: var(--spacing);
				padding-right: 16px;
			}
			#multi-hop-parent {
				--base: 18px 19px;
				--middle: var(--base);
				--spacing: var(--middle);
			}
			#multi-hop-child {
				--spacing: var(--missing, var(--also-missing));
				margin: var(--spacing);
			}
		</style></head><body>
			<div id="fallback-parent"><p id="fallback-child"></p></div>
			<div id="cycle-parent"><p id="cycle-child"></p></div>
			<div id="multi-hop-parent"><p id="multi-hop-child"></p></div>
		</body></html>`))
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		id string
		properties map[string]string
	}{
		{id: "fallback-child", properties: map[string]string{
			"margin-top": "4px", "margin-right": "5px",
			"margin-bottom": "4px", "margin-left": "12px",
		}},
		{id: "cycle-child", properties: map[string]string{
			"padding-top": "8px", "padding-right": "16px",
			"padding-bottom": "8px", "padding-left": "9px",
		}},
		{id: "multi-hop-child", properties: map[string]string{
			"margin-top": "18px", "margin-right": "19px",
			"margin-bottom": "18px", "margin-left": "19px",
		}},
	} {
		style, err := doc.ComputedStyle("#" + tc.id)
		if err != nil {
			t.Fatalf("ComputedStyle(#%s): %v", tc.id, err)
		}
		for property, want := range tc.properties {
			if got, ok := style.Get(property); !ok || got != want {
				t.Errorf("#%s %s = %q (present=%v), want inherited recovery value %q", tc.id, property, got, ok, want)
			}
		}
	}
}


func TestCSSVarBackedShorthandFallbackCommentsAndEmptyPayloads(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<!doctype html>
		<html><head><style>
			#nested-comment-fallback {
				--spacing: var(--missing, /* outer */ var(--also-missing, /* inner */ 6px/**/ 7px));
				margin: var(--spacing);
			}
			#empty-comment-fallback {
				margin: var(--missing, /* intentionally empty */);
				margin-left: 13px;
				padding: var(--also-missing, /* empty nested */ var(--still-missing,));
			}
		</style></head><body>
			<p id="nested-comment-fallback"></p>
			<p id="empty-comment-fallback"></p>
		</body></html>`))
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		id string
		want map[string]string
	}{
		{id: "nested-comment-fallback", want: map[string]string{
			"margin-top": "6px", "margin-right": "7px",
			"margin-bottom": "6px", "margin-left": "7px",
		}},
		{id: "empty-comment-fallback", want: map[string]string{
			"margin-top": "0", "margin-right": "0",
			"margin-bottom": "0", "margin-left": "13px",
			"padding-top": "0", "padding-right": "0",
			"padding-bottom": "0", "padding-left": "0",
		}},
	} {
		style, err := doc.ComputedStyle("#" + tc.id)
		if err != nil {
			t.Fatalf("ComputedStyle(#%s): %v", tc.id, err)
		}
		for property, want := range tc.want {
			if got, ok := style.Get(property); !ok || got != want {
				t.Errorf("#%s %s = %q (present=%v), want %q", tc.id, property, got, ok, want)
			}
		}
	}
}

func TestCSSVarBackedShorthandCascadeAcrossStyleBlocks(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<!doctype html>
		<html><head>
		<style>
			#later-shorthand {
				--spacing: 2px 3px;
				margin: var(--spacing);
				margin-left: 8px;
			}
			#important-shorthand {
				--spacing: 4px 5px;
				margin-left: 11px;
				margin: var(--spacing) !important;
			}
			#invalid-later {
				--spacing: 6px 7px;
				padding: var(--spacing);
				padding-left: 12px;
			}
		</style>
		<style>
			#later-shorthand {
				--spacing: 4px 5px;
				margin: var(--spacing);
				margin-right: 9px;
			}
			#important-shorthand {
				--spacing: 8px 9px;
				margin-left: 15px;
			}
			#invalid-later {
				--spacing: var(--missing,);
				padding: var(--spacing);
				padding-right: 14px;
			}
		</style>
		</head><body>
			<p id="later-shorthand"></p>
			<p id="important-shorthand"></p>
			<p id="invalid-later"></p>
		</body></html>`))
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		id string
		want map[string]string
	}{
		{id: "later-shorthand", want: map[string]string{
			"margin-top": "4px", "margin-right": "9px",
			"margin-bottom": "4px", "margin-left": "5px",
		}},
		{id: "important-shorthand", want: map[string]string{
			// The later custom-property declaration wins independently of
			// the important shorthand that consumes its computed value.
			"margin-top": "8px", "margin-right": "9px",
			"margin-bottom": "8px", "margin-left": "9px",
		}},
		{id: "invalid-later", want: map[string]string{
			"padding-top": "0", "padding-right": "14px",
			"padding-bottom": "0", "padding-left": "0",
		}},
	} {
		style, err := doc.ComputedStyle("#" + tc.id)
		if err != nil {
			t.Fatalf("ComputedStyle(#%s): %v", tc.id, err)
		}
		for property, want := range tc.want {
			if got, ok := style.Get(property); !ok || got != want {
				t.Errorf("#%s %s = %q (present=%v), want %q", tc.id, property, got, ok, want)
			}
		}
	}
}


func TestCSSCustomPropertyWideKeywordsAcrossInheritanceLevels(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<!doctype html>
		<html><head><style>
			#root { --tone: teal; --spacing: 3px 4px; color: red; }
			#middle { --tone: navy; --spacing: 8px 9px; }
			#initial-node { --tone: initial; }
			#inherit-node { --tone: inherit; }
			#unset-node { --tone: unset; }
			#initial-node, #inherit-node, #unset-node {
				color: var(--tone, purple);
				margin: var(--spacing);
			}
		</style></head><body>
			<div id="root">
				<section id="middle">
					<p id="initial-node"></p>
					<p id="inherit-node"></p>
					<p id="unset-node"></p>
				</section>
			</div>
		</body></html>`))
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		id string
		wantTone string
		wantColor string
		wantMargin [4]string
	}{
		{id: "initial-node", wantTone: "", wantColor: "purple", wantMargin: [4]string{"8px", "9px", "8px", "9px"}},
		{id: "inherit-node", wantTone: "navy", wantColor: "navy", wantMargin: [4]string{"8px", "9px", "8px", "9px"}},
		{id: "unset-node", wantTone: "navy", wantColor: "navy", wantMargin: [4]string{"8px", "9px", "8px", "9px"}},
	} {
		style, err := doc.ComputedStyle("#" + tc.id)
		if err != nil {
			t.Fatalf("ComputedStyle(#%s): %v", tc.id, err)
		}
		if got, ok := style.Get("--tone"); tc.wantTone == "" {
			if ok { t.Errorf("#%s --tone = %q, want absent initial custom property", tc.id, got) }
		} else if !ok || got != tc.wantTone {
			t.Errorf("#%s --tone = %q (present=%v), want %q", tc.id, got, ok, tc.wantTone)
		}
		if got, ok := style.Get("color"); !ok || got != tc.wantColor {
			t.Errorf("#%s color = %q (present=%v), want %q", tc.id, got, ok, tc.wantColor)
		}
		for i, property := range []string{"margin-top", "margin-right", "margin-bottom", "margin-left"} {
			if got, ok := style.Get(property); !ok || got != tc.wantMargin[i] {
				t.Errorf("#%s %s = %q (present=%v), want %q", tc.id, property, got, ok, tc.wantMargin[i])
			}
		}
	}
}

func TestCSSVarSubstitutedWideKeywordsDoNotGainAuthoredSemantics(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<!doctype html>
		<html><head><style>
			#parent { color: red; }
			#substituted-inherit { --keyword: var(--missing, inherit); color: var(--keyword); }
			#substituted-initial { --keyword: var(--missing, initial); color: var(--keyword); }
			#substituted-unset { --keyword: var(--missing, unset); color: var(--keyword); }
		</style></head><body>
			<div id="parent">
				<p id="substituted-inherit"></p>
				<p id="substituted-initial"></p>
				<p id="substituted-unset"></p>
			</div>
		</body></html>`))
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"substituted-inherit", "substituted-initial", "substituted-unset"} {
		style, err := doc.ComputedStyle("#" + id)
		if err != nil {
			t.Fatalf("ComputedStyle(#%s): %v", id, err)
		}
		if got, ok := style.Get("color"); !ok || got != "red" {
			t.Errorf("#%s color = %q (present=%v), want inherited red because substituted keyword is not authored CSS-wide syntax", id, got, ok)
		}
	}
}

func TestCSSVarSubstitutedWideKeywordShorthandRespectsCascade(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<!doctype html>
		<html><head><style>
			#normal { --keyword: var(--missing, initial); margin-left: 17px; margin: var(--keyword); }
			#important { --keyword: var(--missing, inherit); margin-left: 19px !important; margin: var(--keyword) !important; }
			#later-longhand { --keyword: var(--missing, unset); margin: var(--keyword) !important; margin-left: 23px !important; }
		</style></head><body>
			<p id="normal"></p><p id="important"></p><p id="later-longhand"></p>
		</body></html>`))
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		id string
		wantLeft string
	}{
		{id: "normal", wantLeft: "0"},
		{id: "important", wantLeft: "0"},
		{id: "later-longhand", wantLeft: "23px"},
	} {
		style, err := doc.ComputedStyle("#" + tc.id)
		if err != nil {
			t.Fatalf("ComputedStyle(#%s): %v", tc.id, err)
		}
		for _, property := range []string{"margin-top", "margin-right", "margin-bottom"} {
			if got, ok := style.Get(property); !ok || got != "0" {
				t.Errorf("#%s %s = %q (present=%v), want unset initial 0", tc.id, property, got, ok)
			}
		}
		if got, ok := style.Get("margin-left"); !ok || got != tc.wantLeft {
			t.Errorf("#%s margin-left = %q (present=%v), want %q", tc.id, got, ok, tc.wantLeft)
		}
	}
}


func TestCSSCustomPropertyCyclesThroughFallbackDependencies(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<!doctype html>
		<html><head><style>
			#cycle-parent {
				--self: 31px;
				--mutual-a: 41px;
				--mutual-b: 42px;
				--stable: 50px;
			}
			#cycle-child {
				--self: var(--missing-self, var(--self));
				--mutual-a: var(--missing-a, var(--mutual-b));
				--mutual-b: var(--missing-b, var(--mutual-a));
				--stable: var(--missing-stable, 51px);
			}
			#unseeded-cycle {
				--loop: var(--missing-loop, var(--loop));
				color: var(--loop, purple);
				--unrelated: var(--missing-unrelated, orange);
			}
		</style></head><body>
			<div id="cycle-parent">
				<p id="cycle-child"></p>
			</div>
			<p id="unseeded-cycle"></p>
		</body></html>`))
	if err != nil {
		t.Fatal(err)
	}

	inherited, err := doc.ComputedStyle("#cycle-child")
	if err != nil {
		t.Fatal(err)
	}
	for property, want := range map[string]string{
		"--self": "31px",
		"--mutual-a": "41px",
		"--mutual-b": "42px",
		"--stable": "51px",
	} {
		if got, ok := inherited.Get(property); !ok || got != want {
			t.Errorf("cycle-child %s = %q (present=%v), want %q", property, got, ok, want)
		}
	}

	unseeded, err := doc.ComputedStyle("#unseeded-cycle")
	if err != nil {
		t.Fatal(err)
	}
	if got, ok := unseeded.Get("--loop"); ok {
		t.Errorf("unseeded cyclic --loop = %q (present=%v), want invalid custom property", got, ok)
	}
	if got, ok := unseeded.Get("color"); !ok || got != "purple" {
		t.Errorf("unseeded cycle color = %q (present=%v), want consumer fallback purple", got, ok)
	}
	if got, ok := unseeded.Get("--unrelated"); !ok || got != "orange" {
		t.Errorf("unrelated custom property = %q (present=%v), want orange", got, ok)
	}
}


func TestCSSVarEscapedIdentifiersAndTokenBoundaries(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<!doctype html>
		<html><head><style>
			:root { --tone: teal; }
			#escaped {
				--tone: teal;
				--resolved: v\61r(--t\6f ne);
				--lookalike: notvar(--missing);
				--quoted: "var(--missing)";
			}
			#consumer { color: v\61r(--t\6f ne); }
		</style></head><body>
			<p id="escaped"></p>
			<p id="consumer"></p>
		</body></html>`))
	if err != nil {
		t.Fatal(err)
	}

	escaped, err := doc.ComputedStyle("#escaped")
	if err != nil {
		t.Fatal(err)
	}
	for property, want := range map[string]string{
		"--tone": "teal",
		"--resolved": "teal",
		"--lookalike": "notvar(--missing)",
		"--quoted": `"var(--missing)"`,
	} {
		if got, ok := escaped.Get(property); !ok || got != want {
			t.Errorf("#escaped %s = %q (present=%v), want literal/resolved value %q", property, got, ok, want)
		}
	}

	consumer, err := doc.ComputedStyle("#consumer")
	if err != nil {
		t.Fatal(err)
	}
	if got, ok := consumer.Get("color"); !ok || got != "teal" {
		t.Errorf("#consumer color = %q (present=%v), want teal from escaped var() identifier and property name", got, ok)
	}
}


func TestCSSVarSubstitutionInsideNestedFunctionsPreservesCommas(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<!doctype html>
		<html><head><style>
			#nested {
				--function-fallback: outer(var(--missing, inner(1, 2)), 3);
				--nested-variable: outer(var(--missing, inner(var(--also-missing, 5), 6)), 7);
				--bracket-fallback: outer(var(--missing, inner([1, 2], {x: 3})), 4);
			}
		</style></head><body><p id="nested"></p></body></html>`))
	if err != nil {
		t.Fatal(err)
	}
	style, err := doc.ComputedStyle("#nested")
	if err != nil {
		t.Fatal(err)
	}
	for property, want := range map[string]string{
		"--function-fallback": "outer(inner(1, 2), 3)",
		"--nested-variable": "outer(inner(5, 6), 7)",
		"--bracket-fallback": "outer(inner([1, 2], {x: 3}), 4)",
	} {
		if got, ok := style.Get(property); !ok || got != want {
			t.Errorf("%s = %q (present=%v), want %q", property, got, ok, want)
		}
	}
}


func TestCSSVarCommentsAndEmptyFallback(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<!doctype html>
		<html><head><style>
			#comments {
				--tone: teal;
				--between-function: var/**/(--tone);
				--inside-name: var(--/* name comment */tone);
				--around-comma: var(/**/--tone/**/,/**/fallback);
				--empty-fallback: var(--missing,);
				--quoted-comment: "/* var(--missing) */";
			}
		</style></head><body><p id="comments"></p></body></html>`))
	if err != nil {
		t.Fatal(err)
	}
	style, err := doc.ComputedStyle("#comments")
	if err != nil {
		t.Fatal(err)
	}
	for property, want := range map[string]string{
		"--tone": "teal",
		"--between-function": "teal",
		"--inside-name": "teal",
		"--around-comma": "teal",
		"--empty-fallback": "",
		"--quoted-comment": `"/* var(--missing) */"`,
	} {
		if got, ok := style.Get(property); !ok || got != want {
			t.Errorf("%s = %q (present=%v), want %q", property, got, ok, want)
		}
	}
}


func TestCSSVarFallbackUsesFirstTopLevelComma(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<!doctype html>
		<html><head><style>
			#fallback {
				--present: ready;
				--multiple-commas: var(--missing, first, second, third);
				--nested-commas: var(--missing, outer(inner(1, 2), 3), tail);
				--present-ignores-fallback: var(--present, ignored, fallback);
				--invalid-name: var(--not a custom property, fallback);
			}
		</style></head><body><p id="fallback"></p></body></html>`))
	if err != nil {
		t.Fatal(err)
	}
	style, err := doc.ComputedStyle("#fallback")
	if err != nil {
		t.Fatal(err)
	}
	for property, want := range map[string]string{
		"--multiple-commas": "first, second, third",
		"--nested-commas": "outer(inner(1, 2), 3), tail",
		"--present-ignores-fallback": "ready",
	} {
		if got, ok := style.Get(property); !ok || got != want {
			t.Errorf("%s = %q (present=%v), want %q", property, got, ok, want)
		}
	}
	if got, ok := style.Get("--invalid-name"); ok {
		t.Errorf("invalid var() name produced %q (present=%v), want invalid custom property", got, ok)
	}
}


func TestCSSCustomPropertyNamesAreCaseSensitive(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<!doctype html>
		<html><head><style>
			#case-sensitive {
				--Tone: teal;
				--tone: crimson;
				--escaped-Tone: var(--T\6f ne);
				--mismatch: var(--TONE, fallback);
				color: var(--Tone);
				background-color: var(--tone);
			}
		</style></head><body><p id="case-sensitive"></p></body></html>`))
	if err != nil {
		t.Fatal(err)
	}
	style, err := doc.ComputedStyle("#case-sensitive")
	if err != nil {
		t.Fatal(err)
	}
	for property, want := range map[string]string{
		"--Tone": "teal",
		"--tone": "crimson",
		"--escaped-Tone": "teal",
		"--mismatch": "fallback",
		"color": "teal",
		"background-color": "crimson",
	} {
		if got, ok := style.Get(property); !ok || got != want {
			t.Errorf("%s = %q (present=%v), want %q", property, got, ok, want)
		}
	}
}


func TestCSSCustomPropertyInheritanceAfterComputedValueInvalidation(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<!doctype html>
		<html><head><style>
			#parent { --tone: blue; }
			#invalid-child { --tone: var(--missing); color: var(--tone, red); }
			#valid-child { --tone: var(--missing, green); color: var(--tone); }
			#inherit-child { --tone: inherit; color: var(--tone); }
			#unset-child { --tone: unset; color: var(--tone); }
			#initial-child { --tone: initial; color: var(--tone, red); }
			#invalid-parent { --tone: var(--missing); }
			#invalid-grandchild { color: var(--tone, red); }
			#invalid-parent-grandchild { color: var(--tone, purple); }
		</style></head><body>
			<div id="parent">
				<div id="invalid-child"><span id="invalid-grandchild"></span></div>
				<div id="valid-child"></div>
				<div id="inherit-child"></div>
				<div id="unset-child"></div>
				<div id="initial-child"></div>
			</div>
			<div id="invalid-parent"><span id="invalid-parent-grandchild"></span></div>
		</body></html>`))
	if err != nil {
		t.Fatal(err)
	}

	for _, tc := range []struct {
		id string
		want string
	}{
		{id: "invalid-child", want: "blue"},
		{id: "valid-child", want: "green"},
		{id: "inherit-child", want: "blue"},
		{id: "unset-child", want: "blue"},
		{id: "initial-child", want: "red"},
	} {
		style, err := doc.ComputedStyle("#" + tc.id)
		if err != nil {
			t.Fatalf("ComputedStyle(#%s): %v", tc.id, err)
		}
		if got, ok := style.Get("color"); !ok || got != tc.want {
			t.Errorf("#%s color = %q (present=%v), want %q", tc.id, got, ok, tc.want)
		}
		if tc.id == "initial-child" {
			if got, ok := style.Get("--tone"); ok {
				t.Errorf("#initial-child --tone = %q (present=%v), want guaranteed-invalid initial value", got, ok)
			}
		} else {
			if got, ok := style.Get("--tone"); !ok || (tc.id == "valid-child" && got != "green") || (tc.id != "valid-child" && got != "blue") {
				t.Errorf("#%s --tone = %q (present=%v), want inherited/computed value", tc.id, got, ok)
			}
		}
	}

	grandchild, err := doc.ComputedStyle("#invalid-grandchild")
	if err != nil {
		t.Fatal(err)
	}
	if got, ok := grandchild.Get("color"); !ok || got != "blue" {
		t.Errorf("#invalid-grandchild color = %q (present=%v), want blue", got, ok)
	}


	invalidParentChild, err := doc.ComputedStyle("#invalid-parent-grandchild")
	if err != nil {
		t.Fatal(err)
	}
	if got, ok := invalidParentChild.Get("color"); !ok || got != "purple" {
		t.Errorf("#invalid-parent-grandchild color = %q (present=%v), want purple because invalid parent value is not inherited", got, ok)
	}
}



func TestCSSInvalidVarConsumerUsesUnsetBehavior(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<!doctype html>
		<html><head><style>
			#consumer-parent { color: blue; margin-left: 31px; }
			#invalid-inherited { color: var(--missing); }
			#invalid-noninherited { margin-left: var(--missing); }
			#valid-fallback { color: var(--missing, green); margin-left: var(--missing, 7px); }
			.fallback-color { color: red; }
			#cascade-invalid { color: var(--missing); }
		</style></head><body>
			<div id="consumer-parent">
				<p id="invalid-inherited"></p>
				<p id="invalid-noninherited"></p>
				<p id="valid-fallback"></p>
				<p id="cascade-invalid" class="fallback-color"></p>
			</div>
		</body></html>`))
	if err != nil {
		t.Fatal(err)
	}

	for _, tc := range []struct {
		id string
		property string
		want string
	}{
		{id: "invalid-inherited", property: "color", want: "blue"},
		{id: "invalid-noninherited", property: "margin-left", want: "0"},
		{id: "valid-fallback", property: "color", want: "green"},
		{id: "valid-fallback", property: "margin-left", want: "7px"},
		{id: "cascade-invalid", property: "color", want: "blue"},
	} {
		style, err := doc.ComputedStyle("#" + tc.id)
		if err != nil {
			t.Fatalf("ComputedStyle(#%s): %v", tc.id, err)
		}
		if got, ok := style.Get(tc.property); !ok || got != tc.want {
			t.Errorf("#%s %s = %q (present=%v), want %q", tc.id, tc.property, got, ok, tc.want)
		}
	}
}


func TestCSSCustomPropertyCascadePrecedesComputedValueInvalidation(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<!doctype html>
		<html><head><style>
			#cascade-parent { --tone: blue; }
			.lower-specificity { --tone: green; }
			#specificity-invalid { --tone: var(--missing); color: var(--tone); }
			.important-invalid { --tone: var(--missing) !important; }
			#importance-invalid { --tone: green; color: var(--tone); }
			.valid-lower { --tone: green; }
			#valid-winner { --tone: orange; color: var(--tone); }
		</style></head><body>
			<div id="cascade-parent">
				<p id="specificity-invalid" class="lower-specificity"></p>
				<p id="importance-invalid" class="important-invalid"></p>
				<p id="valid-winner" class="valid-lower"></p>
			</div>
		</body></html>`))
	if err != nil {
		t.Fatal(err)
	}

	for _, tc := range []struct {
		id string
		want string
	}{
		{id: "specificity-invalid", want: "blue"},
		{id: "importance-invalid", want: "blue"},
		{id: "valid-winner", want: "orange"},
	} {
		style, err := doc.ComputedStyle("#" + tc.id)
		if err != nil {
			t.Fatalf("ComputedStyle(#%s): %v", tc.id, err)
		}
		if got, ok := style.Get("--tone"); !ok || got != tc.want {
			t.Errorf("#%s --tone = %q (present=%v), want %q", tc.id, got, ok, tc.want)
		}
		if got, ok := style.Get("color"); !ok || got != tc.want {
			t.Errorf("#%s color = %q (present=%v), want %q", tc.id, got, ok, tc.want)
		}
	}
}


func TestCSSNestedVarFallbackInvalidityAndRecovery(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<!doctype html>
		<html><head><style>
			#fallback-parent { --tone: blue; --ready: teal; }
			#nested-invalid { --tone: var(--missing, var(--also-missing)); color: var(--tone, red); }
			#nested-recovery { --tone: var(--missing, var(--also-missing, green)); color: var(--tone); }
			#unused-invalid { --tone: var(--ready, var(--missing)); color: var(--tone); }
		</style></head><body>
			<div id="fallback-parent">
				<p id="nested-invalid"></p>
				<p id="nested-recovery"></p>
				<p id="unused-invalid"></p>
			</div>
		</body></html>`))
	if err != nil {
		t.Fatal(err)
	}

	for _, tc := range []struct {
		id string
		want string
	}{
		{id: "nested-invalid", want: "blue"},
		{id: "nested-recovery", want: "green"},
		{id: "unused-invalid", want: "teal"},
	} {
		style, err := doc.ComputedStyle("#" + tc.id)
		if err != nil {
			t.Fatalf("ComputedStyle(#%s): %v", tc.id, err)
		}
		if got, ok := style.Get("--tone"); !ok || got != tc.want {
			t.Errorf("#%s --tone = %q (present=%v), want %q", tc.id, got, ok, tc.want)
		}
		if got, ok := style.Get("color"); !ok || got != tc.want {
			t.Errorf("#%s color = %q (present=%v), want %q", tc.id, got, ok, tc.want)
		}
	}
}


func TestCSSCustomPropertyCyclesAreScopedToInheritanceBoundary(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<!doctype html>
		<html><head><style>
			#cycle-parent {
				--tone: var(--accent, orange);
				--accent: teal;
			}
			#cross-boundary-child {
				--accent: var(--tone);
				color: var(--accent);
			}
			#local-cycle-child {
				--tone: var(--accent);
				--accent: var(--tone);
				color: var(--tone);
			}
			#untouched-sibling { color: var(--tone); }
		</style></head><body>
			<div id="cycle-parent">
				<p id="cross-boundary-child"></p>
				<p id="local-cycle-child"></p>
				<p id="untouched-sibling"></p>
			</div>
		</body></html>`))
	if err != nil {
		t.Fatal(err)
	}

	for _, tc := range []struct {
		id string
		property string
		want string
	}{
		{id: "cycle-parent", property: "--tone", want: "teal"},
		{id: "cross-boundary-child", property: "--tone", want: "teal"},
		{id: "cross-boundary-child", property: "--accent", want: "teal"},
		{id: "cross-boundary-child", property: "color", want: "teal"},
		{id: "local-cycle-child", property: "--tone", want: "teal"},
		{id: "local-cycle-child", property: "--accent", want: "teal"},
		{id: "local-cycle-child", property: "color", want: "teal"},
		{id: "untouched-sibling", property: "--tone", want: "teal"},
		{id: "untouched-sibling", property: "color", want: "teal"},
	} {
		style, err := doc.ComputedStyle("#" + tc.id)
		if err != nil {
			t.Fatalf("ComputedStyle(#%s): %v", tc.id, err)
		}
		if got, ok := style.Get(tc.property); !ok || got != tc.want {
			t.Errorf("#%s %s = %q (present=%v), want %q", tc.id, tc.property, got, ok, tc.want)
		}
	}
}


func TestCSSCustomPropertyCycleMembersAndDependentFallbacks(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<!doctype html>
		<html><head><style>
			#cycle-members-parent {
				--a: amber;
				--b: cyan;
				--dependent: gray;
				--dependent-no-fallback: white;
				--source: green;
				--independent: black;
			}
			#cycle-members-child {
				--a: var(--b);
				--b: var(--a);
				--dependent: var(--a, lime);
				--dependent-no-fallback: var(--a);
				--independent: var(--source);
				color: var(--dependent);
			}
		</style></head><body>
			<div id="cycle-members-parent">
				<p id="cycle-members-child"></p>
			</div>
		</body></html>`))
	if err != nil {
		t.Fatal(err)
	}

	style, err := doc.ComputedStyle("#cycle-members-child")
	if err != nil {
		t.Fatal(err)
	}
	for property, want := range map[string]string{
		"--a": "amber",
		"--b": "cyan",
		"--dependent": "lime",
		"--dependent-no-fallback": "white",
		"--independent": "green",
		"color": "lime",
	} {
		if got, ok := style.Get(property); !ok || got != want {
			t.Errorf("%s = %q (present=%v), want %q", property, got, ok, want)
		}
	}
}


func TestCSSDeepCustomPropertyDependencyChains(t *testing.T) {
	const chainLength = 256
	var stylesheet strings.Builder
	stylesheet.WriteString("<!doctype html><html><head><style>#deep-chain {")
	for i := 0; i < chainLength-1; i++ {
		stylesheet.WriteString(fmt.Sprintf("--chain-%03d: var(--chain-%03d);", i, i+1))
		stylesheet.WriteString(fmt.Sprintf("--fallback-%03d: var(--fallback-%03d);", i, i+1))
	}
	stylesheet.WriteString(fmt.Sprintf("--chain-%03d: green;", chainLength-1))
	stylesheet.WriteString(fmt.Sprintf("--fallback-%03d: var(--missing-terminal, teal);", chainLength-1))
	stylesheet.WriteString("color: var(--chain-000); background-color: var(--fallback-000);")
	stylesheet.WriteString("}</style></head><body><div id=\"deep-chain\"></div></body></html>")

	doc, err := parseDocument(strings.NewReader(stylesheet.String()))
	if err != nil {
		t.Fatal(err)
	}
	style, err := doc.ComputedStyle("#deep-chain")
	if err != nil {
		t.Fatal(err)
	}
	for property, want := range map[string]string{
		"--chain-000": "green",
		"--chain-127": "green",
		"--chain-255": "green",
		"--fallback-000": "teal",
		"--fallback-127": "teal",
		"--fallback-255": "teal",
		"color": "green",
		"background-color": "teal",
	} {
		if got, ok := style.Get(property); !ok || got != want {
			t.Errorf("%s = %q (present=%v), want %q", property, got, ok, want)
		}
	}
}


func TestCSSCustomPropertyCyclesRecognizeEscapedIdentifiers(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<!doctype html>
		<html><head><style>
			#escaped-cycle-parent {
				--tone: blue;
				--accent: teal;
				--mode: green;
				--flag: purple;
				--source: orange;
			}
			#escaped-cycle-child {
				--tone: var(--accent);
				--accent: var(--t\6f ne);
				--mode: var(--flag);
				--flag: v\61r(--mode);
				--resolved: v\61r(--source);
				color: var(--resolved);
			}
		</style></head><body>
			<div id="escaped-cycle-parent"><p id="escaped-cycle-child"></p></div>
		</body></html>`))
	if err != nil {
		t.Fatal(err)
	}
	style, err := doc.ComputedStyle("#escaped-cycle-child")
	if err != nil {
		t.Fatal(err)
	}
	for property, want := range map[string]string{
		"--tone": "blue",
		"--accent": "teal",
		"--mode": "green",
		"--flag": "purple",
		"--resolved": "orange",
		"color": "orange",
	} {
		if got, ok := style.Get(property); !ok || got != want {
			t.Errorf("%s = %q (present=%v), want %q", property, got, ok, want)
		}
	}
}


func TestCSSMultipleCustomPropertyCycleComponentsAreIsolated(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<!doctype html>
		<html><head><style>
			#multi-cycle-parent {
				--a: amber;
				--b: blue;
				--c: coral;
				--d: darkgreen;
				--source: orange;
			}
			#multi-cycle-child {
				--a: var(--b) var(--c);
				--b: var(--a);
				--c: var(--d);
				--d: var(--c);
				--from-first-cycle: var(--a, lime);
				--from-second-cycle: var(--c, teal);
				--independent: var(--source);
				color: var(--from-first-cycle);
				background-color: var(--from-second-cycle);
			}
		</style></head><body>
			<div id="multi-cycle-parent"><p id="multi-cycle-child"></p></div>
		</body></html>`))
	if err != nil {
		t.Fatal(err)
	}
	style, err := doc.ComputedStyle("#multi-cycle-child")
	if err != nil {
		t.Fatal(err)
	}
	for property, want := range map[string]string{
		"--a": "amber",
		"--b": "blue",
		"--c": "coral",
		"--d": "darkgreen",
		"--from-first-cycle": "lime",
		"--from-second-cycle": "teal",
		"--independent": "orange",
		"color": "lime",
		"background-color": "teal",
	} {
		if got, ok := style.Get(property); !ok || got != want {
			t.Errorf("%s = %q (present=%v), want %q", property, got, ok, want)
		}
	}
}


func TestCSSCustomPropertyCyclesIncludeUnusedNestedFallbackReferences(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<!doctype html>
		<html><head><style>
			#fallback-cycle-parent {
				--a: amber;
				--b: blue;
				--x: coral;
				--y: darkgreen;
				--source: orange;
				--independent: purple;
			}
			#fallback-cycle-child {
				--source: green;
				--a: var(--source, var(--b));
				--b: var(--a);
				--x: var(--missing, var(--missing-again, var(--y)));
				--y: var(--x);
				--safe: var(--source, var(--independent));
				color: var(--safe);
			}
		</style></head><body>
			<div id="fallback-cycle-parent"><p id="fallback-cycle-child"></p></div>
		</body></html>`))
	if err != nil {
		t.Fatal(err)
	}
	style, err := doc.ComputedStyle("#fallback-cycle-child")
	if err != nil {
		t.Fatal(err)
	}
	for property, want := range map[string]string{
		"--a": "amber",
		"--b": "blue",
		"--x": "coral",
		"--y": "darkgreen",
		"--source": "green",
		"--safe": "green",
		"color": "green",
	} {
		if got, ok := style.Get(property); !ok || got != want {
			t.Errorf("%s = %q (present=%v), want %q", property, got, ok, want)
		}
	}
}


func TestCSSCustomPropertyCycleGraphIgnoresStringsAndComments(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<!doctype html>
		<html><head><style>
			#literal-graph {
				--quoted: "literal var(--quoted-cycle)";
				--quoted-cycle: var(--quoted);
				--commented: green /* var(--comment-cycle) */;
				--comment-cycle: var(--commented);
				--source: orange;
				--real-reference: var(--source);
			}
		</style></head><body><div id="literal-graph"></div></body></html>`))
	if err != nil {
		t.Fatal(err)
	}
	style, err := doc.ComputedStyle("#literal-graph")
	if err != nil {
		t.Fatal(err)
	}
	for property, want := range map[string]string{
		"--quoted": `"literal var(--quoted-cycle)"`,
		"--quoted-cycle": `"literal var(--quoted-cycle)"`,
		"--commented": "green",
		"--comment-cycle": "green",
		"--source": "orange",
		"--real-reference": "orange",
	} {
		if got, ok := style.Get(property); !ok || got != want {
			t.Errorf("%s = %q (present=%v), want %q", property, got, ok, want)
		}
	}
}


func TestCSSCustomPropertyCyclesInsideNestedFunctions(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<!doctype html>
		<html><head><style>
			#nested-function-parent {
				--a: 10px;
				--b: 20px;
				--independent: 3px;
			}
			#nested-function-child {
				--a: calc(1px + var(--b));
				--b: min(2px, var(--a));
				--safe: calc(1px + var(--missing, var(--independent)));
				margin-left: var(--a);
				padding-left: var(--safe);
			}
		</style></head><body>
			<div id="nested-function-parent"><p id="nested-function-child"></p></div>
		</body></html>`))
	if err != nil {
		t.Fatal(err)
	}
	style, err := doc.ComputedStyle("#nested-function-child")
	if err != nil {
		t.Fatal(err)
	}
	for property, want := range map[string]string{
		"--a": "10px",
		"--b": "20px",
		"--safe": "calc(1px + 3px)",
		"margin-left": "10px",
		"padding-left": "calc(1px + 3px)",
	} {
		if got, ok := style.Get(property); !ok || got != want {
			t.Errorf("%s = %q (present=%v), want %q", property, got, ok, want)
		}
	}
}


func TestCSSCycleRecoveredCustomPropertiesPropagateToDescendants(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<!doctype html>
		<html><head><style>
			#cycle-recovery-root {
				--tone: teal;
				--accent: orange;
				--spacing: 3px 4px;
				--gap: 7px 8px;
			}
			#cycle-recovery-middle {
				--tone: var(--accent);
				--accent: var(--tone);
				--spacing: var(--gap);
				--gap: var(--spacing);
			}
			#cycle-recovery-leaf {
				color: var(--tone);
				margin: var(--spacing);
			}
			#cycle-recovery-override {
				--tone: purple;
				--spacing: 9px 10px;
				color: var(--tone);
				margin: var(--spacing);
			}
		</style></head><body>
			<div id="cycle-recovery-root">
				<section id="cycle-recovery-middle">
					<p id="cycle-recovery-leaf"></p>
					<p id="cycle-recovery-override"></p>
				</section>
			</div>
		</body></html>`))
	if err != nil {
		t.Fatal(err)
	}

	for _, tc := range []struct {
		id string
		properties map[string]string
	}{
		{id: "cycle-recovery-middle", properties: map[string]string{
			"--tone": "teal", "--accent": "orange",
			"--spacing": "3px 4px", "--gap": "7px 8px",
		}},
		{id: "cycle-recovery-leaf", properties: map[string]string{
			"--tone": "teal", "--accent": "orange",
			"--spacing": "3px 4px", "--gap": "7px 8px",
			"color": "teal", "margin-top": "3px", "margin-right": "4px",
			"margin-bottom": "3px", "margin-left": "4px",
		}},
		{id: "cycle-recovery-override", properties: map[string]string{
			"--tone": "purple", "--accent": "orange",
			"--spacing": "9px 10px", "--gap": "7px 8px",
			"color": "purple", "margin-top": "9px", "margin-right": "10px",
			"margin-bottom": "9px", "margin-left": "10px",
		}},
	} {
		style, err := doc.ComputedStyle("#" + tc.id)
		if err != nil {
			t.Fatalf("ComputedStyle(#%s): %v", tc.id, err)
		}
		for property, want := range tc.properties {
			if got, ok := style.Get(property); !ok || got != want {
				t.Errorf("#%s %s = %q (present=%v), want %q", tc.id, property, got, ok, want)
			}
		}
	}
}


func TestCSSCommentSeparatedVarFunctionTokens(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<!doctype html>
		<html><head><style>
			#comment-var-parent {
				--tone: teal;
				--accent: orange;
				--source: green;
			}
			#comment-var-child {
				--tone: var/**/(--accent);
				--accent: var/**/( --tone );
				--resolved: var/**/(--missing, var/**/( --source ));
				color: var/**/( --resolved);
			}
		</style></head><body>
			<div id="comment-var-parent"><p id="comment-var-child"></p></div>
		</body></html>`))
	if err != nil {
		t.Fatal(err)
	}
	style, err := doc.ComputedStyle("#comment-var-child")
	if err != nil {
		t.Fatal(err)
	}
	for property, want := range map[string]string{
		"--tone": "teal",
		"--accent": "orange",
		"--source": "green",
		"--resolved": "green",
		"color": "green",
	} {
		if got, ok := style.Get(property); !ok || got != want {
			t.Errorf("%s = %q (present=%v), want %q", property, got, ok, want)
		}
	}
}


func TestCSSMalformedVarTokensDoNotCreateDependencyCycles(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<!doctype html>
		<html><head><style>
			#malformed-var-parent {
				--broken: teal;
				--dependent: navy;
				--source: orange;
			}
			#malformed-var-child {
				--broken: var(--missing;
				--dependent: var(--broken, lime);
				--safe: var(--source);
				--literal: "var(--broken";
				color: var(--dependent);
				background-color: var(--safe);
			}
		</style></head><body>
			<div id="malformed-var-parent"><p id="malformed-var-child"></p></div>
		</body></html>`))
	if err != nil {
		t.Fatal(err)
	}
	style, err := doc.ComputedStyle("#malformed-var-child")
	if err != nil {
		t.Fatal(err)
	}
	for property, want := range map[string]string{
		"--broken": "teal",
		"--dependent": "teal",
		"--source": "orange",
		"--safe": "orange",
		"--literal": `"var(--broken"`,
		"color": "teal",
		"background-color": "orange",
	} {
		if got, ok := style.Get(property); !ok || got != want {
			t.Errorf("%s = %q (present=%v), want %q", property, got, ok, want)
		}
	}
}


func TestCSSFunctionEndIgnoresCommentedDelimiters(t *testing.T) {
	input := `var(--missing, fn(/* ) ] } , " */ [a, b], {x: (y, z)}))`
	open := strings.IndexByte(input, '(')
	got := findCSSFunctionEnd(input, open)
	want := len(input) - 1
	if got != want {
		t.Fatalf("findCSSFunctionEnd() = %d (%q), want %d (%q)", got, input[got:got+1], want, input[want:want+1])
	}
	name, fallback, ok := splitCSSVarArguments(input[open+1 : got])
	if !ok || name != "--missing" || fallback != `fn(/* ) ] } , " */ [a, b], {x: (y, z)})` {
		t.Errorf("splitCSSVarArguments() = (%q, %q, %v), want (--missing, complete fallback, true)", name, fallback, ok)
	}
}

func TestCSSVarFallbackPreservesNestedFunctionAcrossCommentedDelimiters(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<!doctype html>
		<html><head><style>
			#commented-function-end {
				--fallback: var(--missing, rgb(/* ) ] } , " */ 1, 2, 3));
				--resolved: var(--fallback);
			}
		</style></head><body><p id="commented-function-end"></p></body></html>`))
	if err != nil {
		t.Fatal(err)
	}
	style, err := doc.ComputedStyle("#commented-function-end")
	if err != nil {
		t.Fatal(err)
	}
	for property, want := range map[string]string{
		"--fallback": "rgb( 1, 2, 3)",
		"--resolved": "rgb( 1, 2, 3)",
	} {
		if got, ok := style.Get(property); !ok || got != want {
			t.Errorf("%s = %q (present=%v), want %q", property, got, ok, want)
		}
	}
}


func TestCSSUnterminatedCommentsDoNotCloseVarFunctionsOrCreateEdges(t *testing.T) {
	input := `var(--broken, fn(1, 2) /* unterminated ) ] } , --looks-like-a-reference */`
	open := strings.IndexByte(input, '(')
	if got := findCSSFunctionEnd(input, open); got != -1 {
		t.Errorf("findCSSFunctionEnd() = %d, want -1 for unterminated comment", got)
	}
	if refs := cssCustomPropertyReferences(input); len(refs) != 0 {
		t.Errorf("cssCustomPropertyReferences() = %#v, want no references from unterminated function", refs)
	}

	custom := map[string]string{
		"--broken": "var(--missing /* unterminated ) ] }",
		"--dependent": "var(--broken, lime)",
		"--safe": "teal",
		"--quoted": `"/* unterminated-looking comment ) */"`,
	}
	for _, tc := range []struct {
		input string
		want string
	}{
		{input: "var(--broken, red)", want: "red"},
		{input: "var(--dependent)", want: "lime"},
		{input: "var(--safe)", want: "teal"},
		{input: "var(--quoted)", want: `"/* unterminated-looking comment ) */"`},
	} {
		got, ok := resolveCSSVariables(tc.input, custom, nil)
		if !ok || got != tc.want {
			t.Errorf("resolveCSSVariables(%q) = (%q, %v), want (%q, true)", tc.input, got, ok, tc.want)
		}
	}
}


func TestCSSFunctionEndPreservesCommentMarkersInsideStrings(t *testing.T) {
	input := `var(--missing, fn("/* unterminated )", 2))`
	open := strings.IndexByte(input, '(')
	got := findCSSFunctionEnd(input, open)
	want := len(input) - 1
	if got != want {
		t.Errorf("findCSSFunctionEnd() = %d, want %d", got, want)
	}
}

func TestCSSVarFallbackPreservesUnterminatedCommentLookingString(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<!doctype html>
		<html><head><style>
			#quoted-comment-marker {
				--fallback: var(--missing, fn("/* unterminated )", 2));
				--resolved: var(--fallback);
			}
		</style></head><body><p id="quoted-comment-marker"></p></body></html>`))
	if err != nil {
		t.Fatal(err)
	}
	style, err := doc.ComputedStyle("#quoted-comment-marker")
	if err != nil {
		t.Fatal(err)
	}
	for property, want := range map[string]string{
		"--fallback": `fn("/* unterminated )", 2)`,
		"--resolved": `fn("/* unterminated )", 2)`,
	} {
		if got, ok := style.Get(property); !ok || got != want {
			t.Errorf("%s = %q (present=%v), want %q", property, got, ok, want)
		}
	}
}


func TestCSSFunctionEndSkipsEscapedClosingDelimiters(t *testing.T) {
	for _, input := range []string{
		`var(--missing, token\)part)`,
		`var(--missing, token\29 part)`,
	} {
		open := strings.IndexByte(input, '(')
		got := findCSSFunctionEnd(input, open)
		want := len(input) - 1
		if got != want {
			t.Errorf("findCSSFunctionEnd(%q) = %d, want %d", input, got, want)
		}
	}
}

func TestCSSVarFallbackPreservesEscapedClosingDelimiters(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<!doctype html>
		<html><head><style>
			#escaped-fallback-delimiters {
				--escaped-paren: var(--missing, token\)part);
				--escaped-hex: var(--missing, token\29 part);
				--resolved-paren: var(--escaped-paren);
				--resolved-hex: var(--escaped-hex);
			}
		</style></head><body><p id="escaped-fallback-delimiters"></p></body></html>`))
	if err != nil {
		t.Fatal(err)
	}
	style, err := doc.ComputedStyle("#escaped-fallback-delimiters")
	if err != nil {
		t.Fatal(err)
	}
	for property, want := range map[string]string{
		"--escaped-paren": `token\)part`,
		"--escaped-hex": `token\29 part`,
		"--resolved-paren": `token\)part`,
		"--resolved-hex": `token\29 part`,
	} {
		if got, ok := style.Get(property); !ok || got != want {
			t.Errorf("%s = %q (present=%v), want %q", property, got, ok, want)
		}
	}
}


func TestCSSVarScannerAndArgumentSplitterAgreeOnCrossedDelimiters(t *testing.T) {
	input := `var(--missing, fn([a), b], var(--nested, lime)))`
	open := strings.IndexByte(input, '(')
	end := findCSSFunctionEnd(input, open)
	if end != len(input)-1 {
		t.Fatalf("findCSSFunctionEnd() = %d, want outer close at %d", end, len(input)-1)
	}
	name, fallback, hasFallback := splitCSSVarArguments(input[open+1 : end])
	wantFallback := `fn([a), b], var(--nested, lime))`
	if name != "--missing" || !hasFallback || fallback != wantFallback {
		t.Fatalf("splitCSSVarArguments() = (%q, %q, %v), want (--missing, %q, true)", name, fallback, hasFallback, wantFallback)
	}
	refs := cssCustomPropertyReferences(input)
	if len(refs) != 2 || refs[0] != "--missing" || refs[1] != "--nested" {
		t.Errorf("cssCustomPropertyReferences() = %#v, want [--missing --nested]", refs)
	}
}

func TestCSSVarFallbackWithCrossedDelimitersResolvesNestedReference(t *testing.T) {
	custom := map[string]string{
		"--nested": "teal",
	}
	input := `var(--missing, fn([a), b], var(--nested, lime)))`
	got, ok := resolveCSSVariables(input, custom, nil)
	want := `fn([a), b], teal)`
	if !ok || got != want {
		t.Errorf("resolveCSSVariables() = (%q, %v), want (%q, true)", got, ok, want)
	}
}

func TestCSSCustomPropertyCycleGraphFindsNestedReferenceAcrossCrossedDelimiters(t *testing.T) {
	custom := map[string]string{
		"--a": `var(--missing, fn([a), b], var(--b, teal)))`,
		"--b": "var(--a)",
	}
	for name := range custom {
		if _, ok := resolveCSSCustomProperty(name, custom, make(map[string]bool)); ok {
			t.Errorf("resolveCSSCustomProperty(%q) unexpectedly succeeded despite dependency cycle", name)
		}
	}
}


func TestCSSVarScannersIgnoreEscapedQuotesAndHexEscapesInsideStrings(t *testing.T) {
	value := `"quoted \" var(--ghost) and \22 var(--ghost)" v\61r(--real)`
	refs := cssCustomPropertyReferences(value)
	if len(refs) != 1 || refs[0] != "--real" {
		t.Fatalf("cssCustomPropertyReferences() = %#v, want [--real]", refs)
	}
	if !containsCSSVarFunction(value) {
		t.Fatal("containsCSSVarFunction() = false, want true for escaped var() identifier")
	}
	custom := map[string]string{"--real": "green", "--ghost": "red"}
	got, ok := resolveCSSVariables(value, custom, nil)
	want := `"quoted \" var(--ghost) and \22 var(--ghost)" green`
	if !ok || got != want {
		t.Errorf("resolveCSSVariables() = (%q, %v), want (%q, true)", got, ok, want)
	}
}

func TestCSSVarEscapedIdentifierAdjacentToCommentsHasConsistentDependencies(t *testing.T) {
	value := `"var(--string-only)" /* var(--comment-only) */ v\61r/**/(--actual)`
	refs := cssCustomPropertyReferences(value)
	if len(refs) != 1 || refs[0] != "--actual" {
		t.Fatalf("cssCustomPropertyReferences() = %#v, want [--actual]", refs)
	}
	if !containsCSSVarFunction(value) {
		t.Fatal("containsCSSVarFunction() = false, want true")
	}
	custom := map[string]string{"--actual": "navy"}
	got, ok := resolveCSSVariables(value, custom, nil)
	want := `"var(--string-only)"  navy`
	if !ok || got != want {
		t.Errorf("resolveCSSVariables() = (%q, %v), want (%q, true)", got, ok, want)
	}
}

func TestCSSVarHexEscapesDoNotExposeStringContentsAsDependencies(t *testing.T) {
	value := `"prefix \5c 22 var(--hidden) suffix" var(--visible)`
	refs := cssCustomPropertyReferences(value)
	if len(refs) != 1 || refs[0] != "--visible" {
		t.Fatalf("cssCustomPropertyReferences() = %#v, want [--visible]", refs)
	}
	custom := map[string]string{"--hidden": "red", "--visible": "blue"}
	got, ok := resolveCSSVariables(value, custom, nil)
	want := `"prefix \5c 22 var(--hidden) suffix" blue`
	if !ok || got != want {
		t.Errorf("resolveCSSVariables() = (%q, %v), want (%q, true)", got, ok, want)
	}
}


func TestCSSVarScannersResumeAfterBadStringNewlines(t *testing.T) {
	for _, newline := range []string{"\n", "\r", "\f"} {
		value := "\"broken" + newline + "var(--visible)"
		refs := cssCustomPropertyReferences(value)
		if len(refs) != 1 || refs[0] != "--visible" {
			t.Errorf("newline %q: cssCustomPropertyReferences() = %#v, want [--visible]", newline, refs)
		}
		if !containsCSSVarFunction(value) {
			t.Errorf("newline %q: containsCSSVarFunction() = false, want true", newline)
		}
		got, ok := resolveCSSVariables(value, map[string]string{"--visible": "blue"}, nil)
		want := "\"broken" + newline + "blue"
		if !ok || got != want {
			t.Errorf("newline %q: resolveCSSVariables() = (%q, %v), want (%q, true)", newline, got, ok, want)
		}
	}
}

func TestCSSVarScannersKeepEscapedNewlineInsideString(t *testing.T) {
	value := "\"continued\\\nvar(--hidden)\" var(--visible)"
	refs := cssCustomPropertyReferences(value)
	if len(refs) != 1 || refs[0] != "--visible" {
		t.Fatalf("cssCustomPropertyReferences() = %#v, want [--visible]", refs)
	}
	if !containsCSSVarFunction(value) {
		t.Fatal("containsCSSVarFunction() = false, want true for trailing var()")
	}
	custom := map[string]string{"--hidden": "red", "--visible": "green"}
	got, ok := resolveCSSVariables(value, custom, nil)
	want := "\"continued\\\nvar(--hidden)\" green"
	if !ok || got != want {
		t.Errorf("resolveCSSVariables() = (%q, %v), want (%q, true)", got, ok, want)
	}
}


func TestCSSBadStringCustomPropertyComputedValueIsInheritedWithoutReresolution(t *testing.T) {
	doc, err := parseDocument(strings.NewReader("<!doctype html><html><head><style>"+
		"#bad-string-parent { --tone: teal; --label: \"broken\nvar(--tone); }"+
		"#bad-string-child { --tone: red; --local-label: var(--tone); }"+
		"#bad-string-grandchild { --tone: purple; }"+
		"#bad-string-override { --tone: orange; --label: var(--tone); }"+
		"</style></head><body>"+
		"<div id=\"bad-string-parent\"><section id=\"bad-string-child\"><p id=\"bad-string-grandchild\"></p></section><p id=\"bad-string-override\"></p></div>"+
		"</body></html>"))
	if err != nil { t.Fatal(err) }

	wantInherited := "\"broken\nteal"
	for _, id := range []string{"bad-string-parent", "bad-string-child", "bad-string-grandchild"} {
		style, err := doc.ComputedStyle("#" + id)
		if err != nil { t.Fatalf("ComputedStyle(#%s): %v", id, err) }
		if got, ok := style.Get("--label"); !ok || got != wantInherited {
			t.Errorf("#%s --label = %q (present=%v), want inherited computed value %q", id, got, ok, wantInherited)
		}
	}
	child, err := doc.ComputedStyle("#bad-string-child")
	if err != nil { t.Fatal(err) }
	if got, ok := child.Get("--tone"); !ok || got != "red" {
		t.Errorf("#bad-string-child --tone = %q (present=%v), want red", got, ok)
	}
	if got, ok := child.Get("--local-label"); !ok || got != "red" {
		t.Errorf("#bad-string-child --local-label = %q (present=%v), want red", got, ok)
	}
	override, err := doc.ComputedStyle("#bad-string-override")
	if err != nil { t.Fatal(err) }
	if got, ok := override.Get("--label"); !ok || got != "orange" {
		t.Errorf("#bad-string-override --label = %q (present=%v), want orange", got, ok)
	}
}


func TestCSSBadStringCustomPropertyComputedValueInheritanceAcrossCRAndFormFeed(t *testing.T) {
	for _, newline := range []struct {
		name  string
		value string
	}{
		{name: "CR", value: "\r"},
		{name: "form feed", value: "\f"},
	} {
		t.Run(newline.name, func(t *testing.T) {
			style := `<style>` +
				`#bad-string-parent { --tone: teal; --label: "` + "broken" + newline.value + `var(--tone); }` +
				`#bad-string-child { --tone: red; --local-label: var(--tone); }` +
				`#bad-string-grandchild { --tone: purple; }` +
				`#bad-string-override { --tone: orange; --label: var(--tone); }` +
				`</style>`
			html := `<!doctype html><html><head>` + style + `</head><body>` +
				`<div id="bad-string-parent"><section id="bad-string-child"><p id="bad-string-grandchild"></p></section><p id="bad-string-override"></p></div>` +
				`</body></html>`
			doc, err := parseDocument(strings.NewReader(html))
			if err != nil {
				t.Fatal(err)
			}

			expectedNewline := newline.value
			// HTML input preprocessing normalizes CR to LF before CSS parsing.
			if expectedNewline == "\r" {
				expectedNewline = "\n"
			}
			wantInherited := `"broken` + expectedNewline + `teal`
			for _, id := range []string{"bad-string-parent", "bad-string-child", "bad-string-grandchild"} {
				computed, err := doc.ComputedStyle("#" + id)
				if err != nil {
					t.Fatalf("ComputedStyle(#%s): %v", id, err)
				}
				if got, ok := computed.Get("--label"); !ok || got != wantInherited {
					t.Errorf("#%s --label = %q (present=%v), want inherited computed value %q", id, got, ok, wantInherited)
				}
			}

			child, err := doc.ComputedStyle("#bad-string-child")
			if err != nil {
				t.Fatal(err)
			}
			if got, ok := child.Get("--tone"); !ok || got != "red" {
				t.Errorf("child --tone = %q (present=%v), want red", got, ok)
			}
			if got, ok := child.Get("--local-label"); !ok || got != "red" {
				t.Errorf("child --local-label = %q (present=%v), want red", got, ok)
			}

			override, err := doc.ComputedStyle("#bad-string-override")
			if err != nil {
				t.Fatal(err)
			}
			if got, ok := override.Get("--label"); !ok || got != "orange" {
				t.Errorf("local --label = %q (present=%v), want orange", got, ok)
			}
		})
	}
}


func TestCSSVarFallbackScannersResumeAfterBadStringNewlines(t *testing.T) {
	for _, newline := range []struct {
		name  string
		value string
	}{
		{name: "LF", value: "\n"},
		{name: "CR", value: "\r"},
		{name: "form feed", value: "\f"},
	} {
		t.Run(newline.name, func(t *testing.T) {
			input := `var(--missing, "broken` + newline.value + `var(--tone))`
			open := strings.IndexByte(input, '(')
			end := findCSSFunctionEnd(input, open)
			if end != len(input)-1 {
				t.Fatalf("findCSSFunctionEnd() = %d, want outer close at %d", end, len(input)-1)
			}

			name, fallback, hasFallback := splitCSSVarArguments(input[open+1 : end])
			wantFallback := `"broken` + newline.value + `var(--tone)`
			if name != "--missing" || !hasFallback || fallback != wantFallback {
				t.Fatalf("splitCSSVarArguments() = (%q, %q, %v), want (--missing, %q, true)", name, fallback, hasFallback, wantFallback)
			}

			refs := cssCustomPropertyReferences(input)
			if len(refs) != 2 || refs[0] != "--missing" || refs[1] != "--tone" {
				t.Errorf("cssCustomPropertyReferences() = %#v, want [--missing --tone]", refs)
			}

			got, ok := resolveCSSVariables(input, map[string]string{"--tone": "blue"}, nil)
			want := `"broken` + newline.value + "blue"
			if !ok || got != want {
				t.Errorf("resolveCSSVariables() = (%q, %v), want (%q, true)", got, ok, want)
			}
		})
	}
}


func TestCSSSplitWhitespaceResumesAfterBadStringNewlines(t *testing.T) {
	for _, newline := range []struct {
		name  string
		value string
	}{
		{name: "LF", value: "\n"},
		{name: "CR", value: "\r"},
		{name: "form feed", value: "\f"},
	} {
		t.Run(newline.name, func(t *testing.T) {
			source := `"broken` + newline.value + `calc(1px + 2px) 3px`
			want := []string{`"broken`, "calc(1px + 2px)", "3px"}
			if got := splitCSSWhitespace(source); !reflect.DeepEqual(got, want) {
				t.Errorf("splitCSSWhitespace() = %#v, want %#v", got, want)
			}

			expanded := expandCSSDeclaration("margin", source)
			if got, wantValue := expanded["margin-right"], "calc(1px + 2px)"; got != wantValue {
				t.Errorf("expanded margin-right = %q, want %q (expanded=%#v)", got, wantValue, expanded)
			}
			// Three-value margin syntax maps the third component to the bottom side.
			if got, wantValue := expanded["margin-bottom"], "3px"; got != wantValue {
				t.Errorf("expanded margin-bottom = %q, want %q (expanded=%#v)", got, wantValue, expanded)
			}
		})
	}

	t.Run("escaped newline remains in string", func(t *testing.T) {
		source := string([]byte{'\\', '\n'})
		source = `"kept` + source + `together" 2px`
		// The escaped newline stays in the string, so its closing quote is part of the token.
		want := []string{source[:len(source)-4], "2px"}
		if got := splitCSSWhitespace(source); !reflect.DeepEqual(got, want) {
			t.Errorf("splitCSSWhitespace() = %#v, want %#v", got, want)
		}
	})

	t.Run("ordinary quoted whitespace remains grouped", func(t *testing.T) {
		source := `"two words" 3px`
		want := []string{`"two words"`, "3px"}
		if got := splitCSSWhitespace(source); !reflect.DeepEqual(got, want) {
			t.Errorf("splitCSSWhitespace() = %#v, want %#v", got, want)
		}
	})
}


func TestCSSVarArgumentSplitterIgnoresCommentMarkersInsideQuotedFallbackStrings(t *testing.T) {
	for _, tc := range []struct {
		name     string
		input    string
		fallback string
	}{
		{
			name:     "unterminated comment marker inside string",
			input:    `var(--missing, "literal /*", var(--tone))`,
			fallback: `"literal /*", var(--tone)`,
		},
		{
			name:     "balanced comment markers with delimiters inside string",
			input:    `var(--missing, "literal /*, ) */", var(--tone))`,
			fallback: `"literal /*, ) */", var(--tone)`,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			open := strings.IndexByte(tc.input, '(')
			end := findCSSFunctionEnd(tc.input, open)
			if end != len(tc.input)-1 {
				t.Fatalf("findCSSFunctionEnd() = %d, want %d", end, len(tc.input)-1)
			}
			name, fallback, hasFallback := splitCSSVarArguments(tc.input[open+1 : end])
			if name != "--missing" || !hasFallback || fallback != tc.fallback {
				t.Fatalf("splitCSSVarArguments() = (%q, %q, %v), want (--missing, %q, true)", name, fallback, hasFallback, tc.fallback)
			}
			got, ok := resolveCSSVariables(tc.input, map[string]string{"--tone": "blue"}, nil)
			want := strings.Replace(tc.fallback, "var(--tone)", "blue", 1)
			if !ok || got != want {
				t.Errorf("resolveCSSVariables() = (%q, %v), want (%q, true)", got, ok, want)
			}
		})
	}
}


func TestCSSVarFunctionIdentifiersIgnoreEmbeddedComments(t *testing.T) {
	for _, input := range []string{
		`v/**/ar(--tone)`,
		`va/**/r(--tone)`,
		`va/**/r/**/(--tone)`,
	} {
		t.Run(input, func(t *testing.T) {
			open := strings.IndexByte(input, '(')
			if got, ok := findCSSVarFunctionOpen(input, 0); !ok || got != open {
				t.Fatalf("findCSSVarFunctionOpen() = (%d, %v), want (%d, true)", got, ok, open)
			}
			if !containsCSSVarFunction(input) {
				t.Fatal("containsCSSVarFunction() = false, want true")
			}
			if got, want := cssCustomPropertyReferences(input), []string{"--tone"}; !reflect.DeepEqual(got, want) {
				t.Fatalf("cssCustomPropertyReferences() = %#v, want %#v", got, want)
			}
			if got, ok := resolveCSSVariables(input, map[string]string{"--tone": "blue"}, nil); !ok || got != "blue" {
				t.Errorf("resolveCSSVariables() = (%q, %v), want (blue, true)", got, ok)
			}
		})
	}
}


func TestCSSVarFunctionIdentifiersPreserveEscapesAcrossComments(t *testing.T) {
	tests := []struct {
		name  string
		input string
		custom map[string]string
		want  string
	}{
		{
			name: "hex escape before embedded comment",
			input: `v\61/**/r(--tone)`,
			custom: map[string]string{"--tone": "blue"},
			want: "blue",
		},
		{
			name: "hex escape after embedded comment",
			input: `v/**/\61r(--tone)`,
			custom: map[string]string{"--tone": "green"},
			want: "green",
		},
		{
			name: "escaped custom property name",
			input: `v/**/ar(--t\6f ne)`,
			custom: map[string]string{"--tone": "purple"},
			want: "purple",
		},
		{
			name: "hex escape whitespace terminator",
			input: `\76 ar(--tone)`,
			custom: map[string]string{"--tone": "orange"},
			want: "orange",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			open, ok := findCSSVarFunctionOpen(tc.input, 0)
			if !ok || open != strings.IndexByte(tc.input, '(') {
				t.Fatalf("findCSSVarFunctionOpen() = (%d, %v)", open, ok)
			}
			if !containsCSSVarFunction(tc.input) {
				t.Fatal("containsCSSVarFunction() = false, want true")
			}
			if got, want := cssCustomPropertyReferences(tc.input), []string{"--tone"}; !reflect.DeepEqual(got, want) {
				t.Fatalf("cssCustomPropertyReferences() = %#v, want %#v", got, want)
			}
			if got, ok := resolveCSSVariables(tc.input, tc.custom, nil); !ok || got != tc.want {
				t.Errorf("resolveCSSVariables() = (%q, %v), want (%q, true)", got, ok, tc.want)
			}
		})
	}
}

func TestCSSVarFunctionIdentifierRejectsEscapedNewline(t *testing.T) {
	input := "v\\\nar(--tone)"
	if _, ok := findCSSVarFunctionOpen(input, 0); ok {
		t.Fatal("findCSSVarFunctionOpen() accepted an escaped newline in an identifier")
	}
	if containsCSSVarFunction(input) {
		t.Fatal("containsCSSVarFunction() accepted an escaped newline in an identifier")
	}
}


func TestCSSComputedStyleResolvesCommentedAndEscapedVarFunctionIdentifiers(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<!doctype html>
		<html><head><style>
			#target {
				--tone: teal;
				color: v/**/ar(--tone);
				background-color: v\61/**/r(--tone);
				border-color: v/**/\61r(--tone);
				outline-color: var(--missing, v/**/ar(--tone));
			}
		</style></head><body><div id="target"></div></body></html>`))
	if err != nil {
		t.Fatal(err)
	}
	style, err := doc.ComputedStyle("#target")
	if err != nil {
		t.Fatal(err)
	}
	for property, want := range map[string]string{
		"color": "teal",
		"background-color": "teal",
		"border-color": "teal",
		"outline-color": "teal",
	} {
		if got, ok := style.Get(property); !ok || got != want {
			t.Errorf("ComputedStyle(#target).%s = %q (present=%v), want %q", property, got, ok, want)
		}
	}
}

func TestCSSCustomPropertyCycleGraphFindsCommentedEscapedNestedVarIdentifiers(t *testing.T) {
	custom := map[string]string{
		"--first": `var(--missing, v/**/ar(--second))`,
		"--second": `v\61/**/r(--first)`,
	}
	refs := cssCustomPropertyReferences(custom["--first"])
	if want := []string{"--missing", "--second"}; !reflect.DeepEqual(refs, want) {
		t.Fatalf("cssCustomPropertyReferences() = %#v, want %#v", refs, want)
	}
	cycles := findCSSCustomPropertyCycles(custom)
	for _, name := range []string{"--first", "--second"} {
		if !cycles[name] {
			t.Errorf("commented/escaped nested dependency cycle omitted %s: %#v", name, cycles)
		}
	}
}


func TestCSSFallbackOnlyCyclesRecoverAcrossInheritanceAndOverrides(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<!doctype html>
		<html><head><style>
			#fallback-cycle-root {
				--tone: teal;
				--accent: orange;
				--source: green;
			}
			#fallback-cycle-middle {
				--tone: var(--missing, var(--accent));
				--accent: v\61/**/r(--tone);
			}
			#fallback-cycle-override {
				--tone: purple;
				--accent: var(--tone);
				color: var(--accent);
			}
			#fallback-cycle-leaf { color: var(--tone); background-color: var(--accent); }
			#fallback-cycle-sibling { color: var(--tone); background-color: var(--accent); }
		</style></head><body>
			<div id="fallback-cycle-root">
				<section id="fallback-cycle-middle">
					<p id="fallback-cycle-leaf"></p>
					<p id="fallback-cycle-override"></p>
				</section>
				<p id="fallback-cycle-sibling"></p>
			</div>
		</body></html>`))
	if err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		id string
		properties map[string]string
	}{
		{id: "fallback-cycle-root", properties: map[string]string{
			"--tone": "teal", "--accent": "orange",
		}},
		{id: "fallback-cycle-middle", properties: map[string]string{
			"--tone": "teal", "--accent": "orange",
		}},
		{id: "fallback-cycle-leaf", properties: map[string]string{
			"--tone": "teal", "--accent": "orange",
			"color": "teal", "background-color": "orange",
		}},
		{id: "fallback-cycle-override", properties: map[string]string{
			"--tone": "purple", "--accent": "purple", "color": "purple",
		}},
		{id: "fallback-cycle-sibling", properties: map[string]string{
			"--tone": "teal", "--accent": "orange",
			"color": "teal", "background-color": "orange",
		}},
	}
	for _, tc := range tests {
		style, err := doc.ComputedStyle("#" + tc.id)
		if err != nil {
			t.Fatalf("ComputedStyle(#%s): %v", tc.id, err)
		}
		for property, want := range tc.properties {
			if got, ok := style.Get(property); !ok || got != want {
				t.Errorf("#%s %s = %q (present=%v), want %q", tc.id, property, got, ok, want)
			}
		}
	}
}


func TestCSSCustomPropertyCycleGraphHandlesLongPrefixAndLargeCycle(t *testing.T) {
	const (
		nodeCount = 2048
		cycleStart = 128
	)
	custom := make(map[string]string, nodeCount+1)
	for i := 0; i < nodeCount-1; i++ {
		custom[fmt.Sprintf("--node-%04d", i)] = fmt.Sprintf("var(--node-%04d)", i+1)
	}
	// Close a large cycle after a long acyclic prefix. Duplicate and missing
	// references must not change the set of cycle members.
	custom[fmt.Sprintf("--node-%04d", nodeCount-1)] = fmt.Sprintf(
		"var(--node-%04d) var(--node-%04d) var(--missing)",
		cycleStart, cycleStart,
	)
	custom["--isolated"] = "var(--not-present)"

	cycles := findCSSCustomPropertyCycles(custom)
	for i := 0; i < nodeCount; i++ {
		name := fmt.Sprintf("--node-%04d", i)
		_, got := cycles[name]
		want := i >= cycleStart
		if got != want {
			t.Errorf("cycle membership for %s = %v, want %v", name, got, want)
		}
	}
	if cycles["--isolated"] {
		t.Fatal("isolated missing-reference component was marked cyclic")
	}
}


func TestCSSCustomPropertyCycleGraphMatchesExhaustiveReachabilityOracle(t *testing.T) {
	const nodeCount = 3
	names := []string{"--graph-a", "--graph-b", "--graph-c"}
	edgeCount := nodeCount * nodeCount

	for mask := 0; mask < 1<<edgeCount; mask++ {
		adjacency := make([][]int, nodeCount)
		custom := make(map[string]string, nodeCount)
		for from := 0; from < nodeCount; from++ {
			var references []string
			for to := 0; to < nodeCount; to++ {
				bit := from*nodeCount + to
				if mask&(1<<bit) == 0 {
					continue
				}
				adjacency[from] = append(adjacency[from], to)
				references = append(references, fmt.Sprintf("var(%s)", names[to]))
			}
			custom[names[from]] = strings.Join(references, " ")
		}

		got := findCSSCustomPropertyCycles(custom)
		for node := 0; node < nodeCount; node++ {
			want := false
			// A node belongs to a directed cycle iff at least one of its
			// outgoing neighbors can reach the node again.
			for _, first := range adjacency[node] {
				visited := make([]bool, nodeCount)
				queue := []int{first}
				for len(queue) > 0 {
					current := queue[0]
					queue = queue[1:]
					if current == node {
						want = true
						break
					}
					if visited[current] {
						continue
					}
					visited[current] = true
					queue = append(queue, adjacency[current]...)
				}
				if want {
					break
				}
			}
			if cycle := got[names[node]]; cycle != want {
				t.Errorf("graph mask %#x: cycle membership for %s = %v, want %v; edges=%v",
					mask, names[node], cycle, want, adjacency)
			}
		}
	}
}

func TestCSSNestedFallbackCycleGraphMatchesExhaustiveReachabilityOracle(t *testing.T) {
	const nodeCount = 3
	names := []string{"--nested-a", "--nested-b", "--nested-c"}
	edgeCount := nodeCount * nodeCount

	for mask := 0; mask < 1<<edgeCount; mask++ {
		adjacency := make([][]int, nodeCount)
		custom := make(map[string]string, nodeCount)
		for from := 0; from < nodeCount; from++ {
			var references []string
			for to := 0; to < nodeCount; to++ {
				bit := from*nodeCount + to
				if mask&(1<<bit) == 0 {
					continue
				}
				adjacency[from] = append(adjacency[from], to)
				function := "v/**/ar"
				if bit%2 == 1 {
					function = "v\\61/**/r"
				}
				references = append(references, fmt.Sprintf("var(--missing-%d, %s(%s))", bit, function, names[to]))
			}
			custom[names[from]] = strings.Join(references, " ")
		}

		got := findCSSCustomPropertyCycles(custom)
		for node := 0; node < nodeCount; node++ {
			want := false
			for _, first := range adjacency[node] {
				visited := make([]bool, nodeCount)
				queue := []int{first}
				for len(queue) > 0 {
					current := queue[0]
					queue = queue[1:]
					if current == node {
						want = true
						break
					}
					if visited[current] {
						continue
					}
					visited[current] = true
					queue = append(queue, adjacency[current]...)
				}
				if want {
					break
				}
			}
			if cycle := got[names[node]]; cycle != want {
				t.Errorf("nested fallback graph mask %#x: cycle membership for %s = %v, want %v; edges=%v",
					mask, names[node], cycle, want, adjacency)
			}
		}
	}
}


func TestCSSFourNodeCycleGraphMatchesOracleWithDuplicateAndMissingEdges(t *testing.T) {
	const nodeCount = 4
	names := []string{"--four-a", "--four-b", "--four-c", "--four-d"}
	edgeCount := nodeCount * nodeCount

	for mask := 0; mask < 1<<edgeCount; mask++ {
		adjacency := make([][]int, nodeCount)
		custom := make(map[string]string, nodeCount)
		for from := 0; from < nodeCount; from++ {
			var references []string
			for to := 0; to < nodeCount; to++ {
				bit := from*nodeCount + to
				if mask&(1<<bit) == 0 {
					continue
				}
				adjacency[from] = append(adjacency[from], to)
				// Repeating an edge must not affect cycle membership.
				references = append(references,
					fmt.Sprintf("var(%s) var(%s)", names[to], names[to]))
			}
			// Missing targets are deliberately present in every graph node.
			references = append(references, fmt.Sprintf("var(--missing-%d)", from))
			custom[names[from]] = strings.Join(references, " ")
		}

		got := findCSSCustomPropertyCycles(custom)
		for node := 0; node < nodeCount; node++ {
			want := false
			for _, first := range adjacency[node] {
				visited := make([]bool, nodeCount)
				queue := []int{first}
				for len(queue) > 0 {
					current := queue[0]
					queue = queue[1:]
					if current == node {
						want = true
						break
					}
					if visited[current] {
						continue
					}
					visited[current] = true
					queue = append(queue, adjacency[current]...)
				}
				if want {
					break
				}
			}
			if cycle := got[names[node]]; cycle != want {
				t.Errorf("four-node graph mask %#x: cycle membership for %s = %v, want %v; edges=%v",
					mask, names[node], cycle, want, adjacency)
			}
		}
	}
}


func TestCSSConnectedCycleComponentsRecoverAndPropagateThroughInheritance(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<!doctype html>
		<html><head><style>
			#connected-cycle-root {
				--a: amber;
				--b: blue;
				--c: coral;
				--d: darkgreen;
				--base: orange;
			}
			#connected-cycle-middle {
				--a: var(--b) var(--c);
				--b: var(--a);
				--c: var(--d);
				--d: var(--c);
				--from-a: var(--a, lime);
				--from-c: var(--c, teal);
				--chain: var(--from-a);
				--source: var(--base);
			}
			#connected-cycle-override {
				--from-a: purple;
				color: var(--chain, black);
				background-color: var(--from-c);
				border-top-color: var(--from-a);
			}
			#connected-cycle-leaf {
				color: var(--chain);
				background-color: var(--from-c);
				border-top-color: var(--source);
			}
		</style></head><body>
			<div id="connected-cycle-root">
				<section id="connected-cycle-middle">
					<p id="connected-cycle-leaf"></p>
					<p id="connected-cycle-override"></p>
				</section>
			</div>
		</body></html>`))
	if err != nil {
		t.Fatal(err)
	}

	cases := []struct {
		id string
		want map[string]string
	}{
		{
			id: "connected-cycle-middle",
			want: map[string]string{
				"--a": "amber", "--b": "blue", "--c": "coral", "--d": "darkgreen",
				"--from-a": "lime", "--from-c": "teal", "--chain": "lime", "--source": "orange",
			},
		},
		{
			id: "connected-cycle-leaf",
			want: map[string]string{
				"--a": "amber", "--b": "blue", "--c": "coral", "--d": "darkgreen",
				"--from-a": "lime", "--from-c": "teal", "--chain": "lime", "--source": "orange",
				"color": "lime", "background-color": "teal", "border-top-color": "orange",
			},
		},
		{
			id: "connected-cycle-override",
			want: map[string]string{
				"--a": "amber", "--b": "blue", "--c": "coral", "--d": "darkgreen",
				"--from-a": "purple", "--from-c": "teal", "--chain": "lime", "--source": "orange",
				"color": "lime", "background-color": "teal", "border-top-color": "purple",
			},
		},
	}

	for _, tc := range cases {
		style, err := doc.ComputedStyle("#" + tc.id)
		if err != nil {
			t.Fatalf("ComputedStyle(%q): %v", tc.id, err)
		}
		for property, want := range tc.want {
			if got, ok := style.Get(property); !ok || got != want {
				t.Errorf("%s %s = %q (present=%v), want %q", tc.id, property, got, ok, want)
			}
		}
	}
}


func TestCSSCustomPropertyCycleGraphOrderInvariantAcrossInsertionAndEdgeOrders(t *testing.T) {
	// Two strongly connected components are joined by a one-way edge. The
	// prefix must remain acyclic even though it reaches both components.
	names := []string{"--prefix", "--cycle-a", "--cycle-b", "--cycle-c", "--cycle-d"}
	adjacency := map[string][]string{
		"--prefix":  {"--cycle-a"},
		"--cycle-a": {"--cycle-b"},
		"--cycle-b": {"--cycle-a", "--cycle-c"},
		"--cycle-c": {"--cycle-d"},
		"--cycle-d": {"--cycle-c"},
	}
	want := map[string]bool{
		"--prefix": false,
		"--cycle-a": true,
		"--cycle-b": true,
		"--cycle-c": true,
		"--cycle-d": true,
	}

	// Enumerate all 5! property insertion orders. Also reverse the only
	// multi-edge dependency list to vary graph construction order.
	permutations := 0
	var visit func(int)
	order := append([]string(nil), names...)
	visit = func(start int) {
		if start == len(order) {
			permutations++
			for reverseEdges := 0; reverseEdges < 2; reverseEdges++ {
				custom := make(map[string]string, len(order))
				for _, name := range order {
					references := append([]string(nil), adjacency[name]...)
					if reverseEdges == 1 {
						for left, right := 0, len(references)-1; left < right; left, right = left+1, right-1 {
							references[left], references[right] = references[right], references[left]
						}
					}
					var value strings.Builder
					for _, reference := range references {
						if value.Len() > 0 {
							value.WriteByte(' ')
						}
						value.WriteString("var(")
						value.WriteString(reference)
						value.WriteByte(')')
					}
					custom[name] = value.String()
				}

				got := findCSSCustomPropertyCycles(custom)
				for _, name := range names {
					// Independent reachability oracle: a node is cyclic iff
					// one of its outgoing neighbors can reach it again.
					cyclic := false
					queue := append([]string(nil), adjacency[name]...)
					visited := make(map[string]bool, len(names))
					for len(queue) > 0 {
						current := queue[0]
						queue = queue[1:]
						if current == name {
							cyclic = true
							break
						}
						if visited[current] {
							continue
						}
						visited[current] = true
						queue = append(queue, adjacency[current]...)
					}
					if cyclic != want[name] {
						t.Fatalf("broken test oracle for %s: got %v, want %v", name, cyclic, want[name])
					}
					if got[name] != cyclic {
						t.Errorf("permutation %d reverseEdges=%d: cycle membership for %s = %v, want %v; graph=%v",
							permutations, reverseEdges, name, got[name], cyclic, custom)
					}
				}
			}
			return
		}
		for i := start; i < len(order); i++ {
			order[start], order[i] = order[i], order[start]
			visit(start + 1)
			order[start], order[i] = order[i], order[start]
		}
	}
	visit(0)
	if permutations != 120 {
		t.Fatalf("visited %d insertion permutations, want 120", permutations)
	}
}


func TestCSSCustomPropertyCycleGraphFindsLongChainOfConnectedComponents(t *testing.T) {
	const componentCount = 256
	custom := make(map[string]string, componentCount*2+2)
	custom["--component-prefix"] = "var(--component-000-a)"
	custom["--component-suffix"] = "blue"

	for i := 0; i < componentCount; i++ {
		a := fmt.Sprintf("--component-%03d-a", i)
		b := fmt.Sprintf("--component-%03d-b", i)
		custom[a] = "var(" + b + ")"

		// Each pair forms its own two-node cycle. The second node also
		// points one-way to the next component, forming a long SCC chain.
		value := "var(" + a + ")"
		if i+1 < componentCount {
			next := fmt.Sprintf("--component-%03d-a", i+1)
			value += " var(" + next + ")"
		} else {
			value += " var(--component-suffix)"
		}
		custom[b] = value
	}

	cycles := findCSSCustomPropertyCycles(custom)
	if len(cycles) != componentCount*2 {
		t.Fatalf("findCSSCustomPropertyCycles() found %d cyclic properties, want %d; prefix=%v suffix=%v",
			len(cycles), componentCount*2, cycles["--component-prefix"], cycles["--component-suffix"])
	}
	if cycles["--component-prefix"] {
		t.Fatal("acyclic prefix was classified as cyclic")
	}
	if cycles["--component-suffix"] {
		t.Fatal("acyclic suffix was classified as cyclic")
	}
	for i := 0; i < componentCount; i++ {
		for _, suffix := range []string{"a", "b"} {
			name := fmt.Sprintf("--component-%03d-%s", i, suffix)
			if !cycles[name] {
				t.Errorf("cyclic component member %s was not classified as cyclic", name)
			}
		}
	}
}


func TestCSSCustomPropertyCycleGraphIncludesCrossEdgeReachableMembers(t *testing.T) {
	custom := map[string]string{
		"--prefix": "var(--cross-a)",
		"--cross-a": "var(--cross-b) var(--cross-c)",
		"--cross-b": "var(--cross-a)",
		"--cross-c": "var(--cross-b)",
	}
	// Re-evaluate to exercise different map iteration roots. The A→B edge
	// closes one cycle before A→C reaches B; C is still in the same SCC.
	for attempt := 0; attempt < 128; attempt++ {
		cycles := findCSSCustomPropertyCycles(custom)
		for _, name := range []string{"--cross-a", "--cross-b", "--cross-c"} {
			if !cycles[name] {
				t.Errorf("attempt %d: strongly connected member %s was not classified as cyclic", attempt, name)
			}
		}
		if cycles["--prefix"] {
			t.Errorf("attempt %d: incoming acyclic predecessor was classified as cyclic", attempt)
		}
	}
}


func TestTrimCSSWhitespaceAndBoundaryComments(t *testing.T) {
	for _, test := range []struct {
		name string
		input string
		want string
	}{
		{name: "leading and trailing comments", input: " /* leading */ red /* trailing */ ", want: "red"},
		{name: "multiple boundary comments", input: "/* one *//* two */ red /* three *//* four */", want: "red"},
		{name: "interior comments preserved", input: "red /* interior */ blue", want: "red /* interior */ blue"},
		{name: "nested function comment preserved", input: "fn(/* interior */ red, blue)", want: "fn(/* interior */ red, blue)"},
		{name: "quoted comment markers preserved", input: `"/* not a comment */"`, want: `"/* not a comment */"`},
		{name: "comment marker inside trailing string", input: `red "/* not trailing */"`, want: `red "/* not trailing */"`},
		{name: "empty after boundary comments", input: " /* one */ \t/* two */ ", want: ""},
	} {
		t.Run(test.name, func(t *testing.T) {
			if got := trimCSSWhitespaceAndBoundaryComments(test.input); got != test.want {
				t.Errorf("trimCSSWhitespaceAndBoundaryComments(%q) = %q, want %q", test.input, got, test.want)
			}
		})
	}
}

func TestSplitCSSVarArgumentsPreservesInteriorFallbackComments(t *testing.T) {
	input := `--missing, fn(/* ) ] } , " */ [a, b], {x: (y, z)}) /* trailing */`
	name, fallback, ok := splitCSSVarArguments(input)
	want := `fn(/* ) ] } , " */ [a, b], {x: (y, z)})`
	if !ok || name != "--missing" || fallback != want {
		t.Fatalf("splitCSSVarArguments() = (%q, %q, %v), want (--missing, %q, true)", name, fallback, ok, want)
	}
}


func TestCSSDeclarationScannerPreservesBadStringNewlinesInCustomProperties(t *testing.T) {
	for _, tc := range []struct {
		name string
		newline string
	}{
		{name: "LF", newline: "\n"},
		{name: "CR", newline: "\r"},
		{name: "form feed", newline: "\f"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			source := "--label: \"broken" + tc.newline + "var(--tone); color: red; --next: blue;"
			declarations := parseCSSDeclarations(source)
			if got, ok := declarations["--label"]; !ok || got.value != "\"broken"+tc.newline+"var(--tone)" {
				t.Errorf("--label = (%q, %v), want preserved bad-string component value", got.value, ok)
			}
			if got, ok := declarations["color"]; !ok || got.value != "red" {
				t.Errorf("color = (%q, %v), want red after bad-string newline", got.value, ok)
			}
			if got, ok := declarations["--next"]; !ok || got.value != "blue" {
				t.Errorf("--next = (%q, %v), want blue after bad-string declaration", got.value, ok)
			}
		})
	}
}

func TestCSSDeclarationScannerStillRecoversOrdinaryBadStrings(t *testing.T) {
	declarations := parseCSSDeclarations("color: \"broken\nred; --next: blue;")
	if _, ok := declarations["color"]; ok {
		t.Fatal("ordinary declaration with a bad-string token unexpectedly survived")
	}
	if got, ok := declarations["--next"]; !ok || got.value != "blue" {
		t.Errorf("--next = (%q, %v), want blue after ordinary bad-string recovery", got.value, ok)
	}
}


func TestCSSWhitespaceSeparatesVarFunctionNameFromBlock(t *testing.T) {
	for _, tc := range []struct {
		input string
		want string
	}{
		{input: "var ( --source )", want: "var ( --source )"},
		{input: "var /* comment */ ( --source )", want: "var  ( --source )"},
		{input: "var/**/ ( --source )", want: "var ( --source )"},
	} {
		if containsCSSVarFunction(tc.input) {
			t.Errorf("containsCSSVarFunction(%q) = true, want false", tc.input)
		}
		if refs := cssCustomPropertyReferences(tc.input); len(refs) != 0 {
			t.Errorf("cssCustomPropertyReferences(%q) = %#v, want no references", tc.input, refs)
		}
		got, ok := resolveCSSVariables(tc.input, map[string]string{"--source": "green"}, nil)
		if !ok || got != tc.want {
			t.Errorf("resolveCSSVariables(%q) = (%q, %v), want (%q, true)", tc.input, got, ok, tc.want)
		}
	}
	if !containsCSSVarFunction("var/**/(--source)") {
		t.Fatal("comment-adjacent var/**/( was not recognized as a function token")
	}
}


func TestCSSStylesheetParserKeepsBadStringCustomPropertyAndFollowingRules(t *testing.T) {
	source := "#bad-string-parent { --tone: teal; --label: \"broken\nvar(--tone); } " +
		"#bad-string-child { --tone: red; color: blue; }"
	rules := parseCSS(source, 0)
	if len(rules) != 2 {
		t.Fatalf("parseCSS() returned %d rules, want 2", len(rules))
	}
	if got, ok := rules[0].declarations["--label"]; !ok || got.value != "\"broken\nvar(--tone)" {
		t.Errorf("parent --label = (%q, %v), want preserved bad-string value", got.value, ok)
	}
	if got, ok := rules[0].declarations["--tone"]; !ok || got.value != "teal" {
		t.Errorf("parent --tone = (%q, %v), want teal", got.value, ok)
	}
	if got, ok := rules[1].declarations["--tone"]; !ok || got.value != "red" {
		t.Errorf("child --tone = (%q, %v), want red", got.value, ok)
	}
	if got, ok := rules[1].declarations["color"]; !ok || got.value != "blue" {
		t.Errorf("child color = (%q, %v), want blue", got.value, ok)
	}
}


func TestCSSStyleElementExtractionKeepsBadStringCustomProperty(t *testing.T) {
	html := "<!doctype html><html><head><style>" +
		"#bad-string-parent { --tone: teal; --label: \"broken\nvar(--tone); }" +
		"#bad-string-child { --tone: red; --local-label: var(--tone); color: blue; }" +
		"#bad-string-grandchild { --tone: purple; }" +
		"#bad-string-override { --tone: orange; --label: var(--tone); }" +
		"</style></head><body><div id=\"bad-string-parent\"><section id=\"bad-string-child\"><p id=\"bad-string-grandchild\"></p></section><p id=\"bad-string-override\"></p></div></body></html>"
	doc, err := parseDocument(strings.NewReader(html))
	if err != nil {
		t.Fatal(err)
	}
	rules := collectCSSRules(doc.root)
	if len(rules) != 4 {
		t.Fatalf("collectCSSRules() returned %d rules, want 4", len(rules))
	}
	if got, ok := rules[0].declarations["--label"]; !ok || got.value != "\"broken\nvar(--tone)" {
		t.Errorf("extracted --label = (%q, %v), want preserved bad-string value", got.value, ok)
	}
	if got, ok := rules[1].declarations["--tone"]; !ok || got.value != "red" {
		t.Errorf("extracted child --tone = (%q, %v), want red", got.value, ok)
	}
	parent := findCSSMatch(doc.root, "#bad-string-parent")
	child := findCSSMatch(doc.root, "#bad-string-child")
	if parent == nil || len(rules[0].selectors) == 0 || !rules[0].selectors[0].matches(parent) {
		t.Fatal("parent stylesheet selector did not match its element")
	}
	if child == nil || len(rules[1].selectors) == 0 || !rules[1].selectors[0].matches(child) {
		t.Fatal("child stylesheet selector did not match its element")
	}
	parentValues := computeNodeStyle(parent, rules)
	if got, ok := parentValues["--tone"]; !ok || got != "teal" {
		t.Errorf("computed parent --tone = (%q, %v), want teal", got, ok)
	}
	if got, ok := parentValues["--label"]; !ok || got != "\"broken\nteal" {
		t.Errorf("computed parent --label = (%q, %v), want bad-string value resolved against teal", got, ok)
	}
	childValues := computeNodeStyle(child, rules)
	if got, ok := childValues["--tone"]; !ok || got != "red" {
		t.Errorf("computed child --tone = (%q, %v), want red", got, ok)
	}
	if got, ok := childValues["--label"]; !ok || got != "\"broken\nteal" {
		t.Errorf("computed inherited child --label = (%q, %v), want parent's computed value", got, ok)
	}
	if got, ok := childValues["--local-label"]; !ok || got != "red" {
		t.Errorf("computed child --local-label = (%q, %v), want red", got, ok)
	}
	if got, ok := childValues["color"]; !ok || got != "blue" {
		t.Errorf("computed child color = (%q, %v), want blue", got, ok)
	}
	grandchild := findCSSMatch(doc.root, "#bad-string-grandchild")
	grandchildValues := computeNodeStyle(grandchild, rules)
	if got, ok := grandchildValues["--label"]; !ok || got != "\"broken\nteal" {
		t.Errorf("computed grandchild inherited --label = (%q, %v), want parent's computed value", got, ok)
	}
	override := findCSSMatch(doc.root, "#bad-string-override")
	overrideValues := computeNodeStyle(override, rules)
	if got, ok := overrideValues["--label"]; !ok || got != "orange" {
		t.Errorf("computed override --label = (%q, %v), want orange", got, ok)
	}
	// Exercise the public API separately: it rebuilds the stylesheet rule set
	// and computes each requested selector with a fresh ancestor cache.
	for _, tc := range []struct {
		id, property, want string
	}{
		{"bad-string-parent", "--label", "\"broken\nteal"},
		{"bad-string-child", "--label", "\"broken\nteal"},
		{"bad-string-child", "--tone", "red"},
		{"bad-string-child", "--local-label", "red"},
		{"bad-string-grandchild", "--label", "\"broken\nteal"},
		{"bad-string-override", "--label", "orange"},
	} {
		style, err := doc.ComputedStyle("#" + tc.id)
		if err != nil {
			t.Fatalf("ComputedStyle(#%s): %v", tc.id, err)
		}
		if got, ok := style.Get(tc.property); !ok || got != tc.want {
			t.Errorf("ComputedStyle(#%s).Get(%s) = (%q, %v), want %q", tc.id, tc.property, got, ok, tc.want)
		}
	}
}


func TestCSSBlockEndPreservesCommentMarkersInsideStrings(t *testing.T) {
	source := `p { --fallback: fn("/* unterminated )", 2); color: red; } span { color: blue; }`
	open := strings.IndexByte(source, '{')
	got := findCSSBlockEnd(source, open)
	want := strings.Index(source, `} span`)
	if got != want {
		t.Fatalf("findCSSBlockEnd() = %d, want outer block close at %d", got, want)
	}
}


func TestParseCSSDeclarationsPreservesEmptyCustomProperties(t *testing.T) {
	got := ParseInlineStyle("--empty: ; --spaces: \t ; color: ;")
	for _, property := range []string{"--empty", "--spaces"} {
		if value, ok := got[property]; !ok || value != "" {
			t.Errorf("%s = %q (present=%v), want a present empty custom-property value", property, value, ok)
		}
	}
	if _, ok := got["color"]; ok {
		t.Fatal("empty ordinary property declaration must be discarded")
	}
}


func TestCSSWhitespaceSplitKeepsEscapedIdentifiersAndEndsNumericDimensions(t *testing.T) {
	for _, tc := range []struct {
		name, value string
		want []string
	}{
		{name: "escaped identifier continuation", value: `t\68 in solid red`, want: []string{`t\68 in`, "solid", "red"}},
		{name: "escaped dimension terminator", value: `2p\78 solid red`, want: []string{`2p\78`, "solid", "red"}},
		{name: "escaped dimension fallback", value: `3p\000078 black`, want: []string{`3p\000078`, "black"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := splitCSSWhitespace(tc.value)
			if len(got) != len(tc.want) {
				t.Fatalf("splitCSSWhitespace(%q) = %#v, want %#v", tc.value, got, tc.want)
			}
			for i := range tc.want {
				if got[i] != tc.want[i] {
					t.Errorf("token %d = %q, want %q", i, got[i], tc.want[i])
				}
			}
		})
	}
}


func TestCSSVarBackedDeclarationsDeferPropertyGrammarValidation(t *testing.T) {
	declarations := parseCSSDeclarations(`overflow: var(--axes); overflow-x: var(--axis); margin: var(--box); padding: var(--box); border-width: var(--widths);`)
	for _, property := range []string{"overflow", "overflow-x", "margin", "padding", "border-width"} {
		if declaration, ok := declarations[property]; !ok || !containsCSSVarFunction(declaration.value) {
			t.Errorf("%s declaration = %#v (present=%v), want retained var()-backed declaration", property, declaration, ok)
		}
	}

	invalid := parseCSSDeclarations("overflow: visible sideways; margin: 1px 2px 3px 4px 5px;")
	if _, ok := invalid["overflow"]; ok {
		t.Error("invalid non-var overflow declaration must still be rejected during parsing")
	}
	if _, ok := invalid["margin"]; ok {
		t.Error("invalid non-var margin declaration must still be rejected during parsing")
	}
}


// TestCSSNamespaceAttributeContextPropagatesThroughHasRelativeSelectors verifies
// namespace bindings inside :has() relative selectors, including nested :is(),
// without applying the default element namespace to unprefixed attributes.
func TestCSSNamespaceAttributeContextPropagatesThroughHasRelativeSelectors(t *testing.T) {
	xlinkParent := &xhtml.Node{Type: xhtml.ElementNode, Data: "g", Namespace: "urn:svg"}
	xlinkChild := &xhtml.Node{
		Type: xhtml.ElementNode, Data: "use", Namespace: "urn:svg",
		Attr: []xhtml.Attribute{{Namespace: "urn:xlink", Key: "href", Val: "#linked"}},
	}
	xlinkParent.AppendChild(xlinkChild)

	plainParent := &xhtml.Node{Type: xhtml.ElementNode, Data: "g", Namespace: "urn:svg"}
	plainChild := &xhtml.Node{
		Type: xhtml.ElementNode, Data: "use", Namespace: "urn:svg",
		Attr: []xhtml.Attribute{{Namespace: "", Key: "href", Val: "#plain"}},
	}
	plainParent.AppendChild(plainChild)

	rules := parseCSS(`@namespace svg "urn:svg";
		@namespace xlink "urn:xlink";
		@namespace "urn:svg";
		svg|g:has(> svg|use[xlink|href]) { color: red; }
		svg|g:has(> svg|use:is([xlink|href])) { background-color: blue; }
		svg|g:has(> use[href]) { outline-color: green; }
		svg|g:has(> use[xlink|href][href]) { border-color: purple; }`, 0)
	if len(rules) != 4 {
		t.Fatalf("parseCSS returned %d rules, want 4", len(rules))
	}

	for index, tc := range []struct {
		node *xhtml.Node
		want [4]bool
	}{
		{xlinkParent, [4]bool{true, true, false, false}},
		{plainParent, [4]bool{false, false, true, false}},
	} {
		for ruleIndex, want := range tc.want {
			if got := rules[ruleIndex].selectors[0].matches(tc.node); got != want {
				t.Errorf("parent %d rule %d selector %q = %v, want %v",
					index, ruleIndex, rules[ruleIndex].selectors[0].parts, got, want)
			}
		}
	}
}




// TestCSSNamespaceContextPropagatesThroughHasSiblingRelativeSelectors verifies
// namespace-qualified adjacent/general sibling selectors and nested :is()
// selector lists inside :has().
func TestCSSNamespaceContextPropagatesThroughHasSiblingRelativeSelectors(t *testing.T) {
	parent := &xhtml.Node{Type: xhtml.ElementNode, Data: "svg", Namespace: "urn:svg"}
	subject := &xhtml.Node{Type: xhtml.ElementNode, Data: "g", Namespace: "urn:svg"}
	mathSibling := &xhtml.Node{Type: xhtml.ElementNode, Data: "rect", Namespace: "urn:math"}
	svgSibling := &xhtml.Node{Type: xhtml.ElementNode, Data: "circle", Namespace: "urn:svg"}
	parent.AppendChild(subject)
	parent.AppendChild(mathSibling)
	parent.AppendChild(svgSibling)

	wrongNamespaceParent := &xhtml.Node{Type: xhtml.ElementNode, Data: "svg", Namespace: "urn:svg"}
	wrongNamespaceSubject := &xhtml.Node{Type: xhtml.ElementNode, Data: "g", Namespace: "urn:svg"}
	wrongNamespaceSibling := &xhtml.Node{Type: xhtml.ElementNode, Data: "rect", Namespace: "urn:svg"}
	wrongNamespaceParent.AppendChild(wrongNamespaceSubject)
	wrongNamespaceParent.AppendChild(wrongNamespaceSibling)

	rules := parseCSS(`@namespace svg "urn:svg";
		@namespace math "urn:math";
		svg|g:has(+ math|rect) { color: red; }
		svg|g:has(~ svg|circle) { background-color: blue; }
		svg|g:has(~ :is(math|rect, svg|circle)) { outline-color: green; }`, 0)
	if len(rules) != 3 {
		t.Fatalf("parseCSS returned %d rules, want 3", len(rules))
	}
	for index, want := range []bool{true, true, true} {
		if got := rules[index].selectors[0].matches(subject); got != want {
			t.Errorf("selector %q matches subject = %v, want %v",
				rules[index].selectors[0].parts, got, want)
		}
	}
	for index, want := range []bool{false, false, false} {
		if got := rules[index].selectors[0].matches(wrongNamespaceSubject); got != want {
			t.Errorf("selector %q matches wrong-namespace subject = %v, want %v",
				rules[index].selectors[0].parts, got, want)
		}
	}
}


// TestCSSNamespaceHasNestedFunctionalSelectorsAndCascade verifies namespace
// bindings through nested :is(), :where(), and :not() arguments to :has(),
// including the specificity and cascade rules of those functional selectors.
func TestCSSNamespaceHasNestedFunctionalSelectorsAndCascade(t *testing.T) {
	parent := &xhtml.Node{Type: xhtml.ElementNode, Data: "g", Namespace: "urn:svg"}
	mathRect := &xhtml.Node{Type: xhtml.ElementNode, Data: "rect", Namespace: "urn:math"}
	chosen := &xhtml.Node{Type: xhtml.ElementNode, Data: "rect", Namespace: "urn:svg",
		Attr: []xhtml.Attribute{{Key: "id", Val: "chosen"}}}
	parent.AppendChild(mathRect)
	parent.AppendChild(chosen)

	rules := parseCSS(`@namespace svg "urn:svg";
		@namespace math "urn:math";
		svg|g:has(> :is(math|rect, svg|circle)) { color: blue; }
		svg|g:has(> :where(math|rect, #chosen)) { background-color: green; }
		svg|g:has(> :not(svg|circle)) { outline-color: purple; }`, 0)
	if len(rules) != 3 {
		t.Fatalf("parseCSS returned %d rules, want 3", len(rules))
	}
	for index, want := range []bool{true, true, true} {
		if got := rules[index].selectors[0].matches(parent); got != want {
			t.Errorf("selector %q matches parent = %v, want %v",
				rules[index].selectors[0].parts, got, want)
		}
	}

	for _, tc := range []struct {
		selector string
		want     cssSpecificity
	}{
		{"svg|g:has(> :is(math|rect, #chosen))", cssSpecificity{ids: 1, types: 1}},
		{"svg|g:has(> :where(math|rect, #chosen))", cssSpecificity{types: 1}},
		{"svg|g:has(> :not(math|rect, #chosen))", cssSpecificity{ids: 1, types: 1}},
	} {
		selectors := parseSelectorList(tc.selector)
		if len(selectors) != 1 {
			t.Fatalf("parseSelectorList(%q) returned %d selectors, want 1", tc.selector, len(selectors))
		}
		if got := selectorSpecificity(selectors[0]); got != tc.want {
			t.Errorf("selectorSpecificity(%q) = %+v, want %+v", tc.selector, got, tc.want)
		}
	}

	cascadeRules := parseCSS(`@namespace svg "urn:svg";
		@namespace math "urn:math";
		svg|g { color: red; background-color: red; }
		svg|g:has(> :is(math|rect, #chosen)) { color: blue; }
		svg|g:has(> :where(math|rect, #chosen)) { background-color: green; }`, 0)
	style := computeNodeStyle(parent, cascadeRules)
	if got := style["color"]; got != "blue" {
		t.Errorf(":has(:is()) cascade color = %q, want blue", got)
	}
	if got := style["background-color"]; got != "green" {
		t.Errorf(":has(:where()) source-order cascade background-color = %q, want green", got)
	}
}


// TestCSSNamespaceNthChildOfFiltersPreserveNestedFunctionalContext verifies
// namespace-aware sibling filtering through nested functional selector lists
// in forward and reverse structural pseudo-classes.
func TestCSSNamespaceNthChildOfFiltersPreserveNestedFunctionalContext(t *testing.T) {
	parent := &xhtml.Node{Type: xhtml.ElementNode, Data: "g", Namespace: "urn:svg"}
	mathRect := &xhtml.Node{Type: xhtml.ElementNode, Data: "rect", Namespace: "urn:math"}
	wrongNamespaceRect := &xhtml.Node{Type: xhtml.ElementNode, Data: "rect", Namespace: "urn:svg"}
	mathCircle := &xhtml.Node{Type: xhtml.ElementNode, Data: "circle", Namespace: "urn:math"}
	target := &xhtml.Node{Type: xhtml.ElementNode, Data: "circle", Namespace: "urn:svg"}
	parent.AppendChild(mathRect)
	parent.AppendChild(wrongNamespaceRect)
	parent.AppendChild(mathCircle)
	parent.AppendChild(target)

	namespaces := map[string]string{"svg": "urn:svg", "math": "urn:math"}
	for _, tc := range []struct {
		selector string
		node     *xhtml.Node
		want     bool
	}{
		{":nth-child(2 of :is(math|rect, svg|circle))", target, true},
		{":nth-last-child(1 of :where(math|rect, svg|circle))", target, true},
		{":nth-child(3 of :not(svg|rect))", target, true},
		{":nth-child(2 of :is(:not(svg|rect), math|rect))", target, false},
		{":nth-child(2 of math|rect)", wrongNamespaceRect, false},
		{":nth-last-child(1 of math|circle)", target, false},
	} {
		if got := matchesCSSCompoundWithNamespaces(tc.node, tc.selector, namespaces, nil); got != tc.want {
			t.Errorf("matchesCSSCompoundWithNamespaces(%q) on namespace %q = %v, want %v",
				tc.selector, tc.node.Namespace, got, tc.want)
		}
	}
}


// TestCSSNamespaceHasComposesWithNthOfFilters verifies that namespace context
// survives :has() relative matching when its candidates use structural
// pseudo-classes with nested namespace-qualified of-clause selector lists.
func TestCSSNamespaceHasComposesWithNthOfFilters(t *testing.T) {
	parent := &xhtml.Node{Type: xhtml.ElementNode, Data: "g", Namespace: "urn:svg"}
	mathRect := &xhtml.Node{Type: xhtml.ElementNode, Data: "rect", Namespace: "urn:math"}
	svgRect := &xhtml.Node{Type: xhtml.ElementNode, Data: "rect", Namespace: "urn:svg"}
	mathCircle := &xhtml.Node{Type: xhtml.ElementNode, Data: "circle", Namespace: "urn:math"}
	svgCircle := &xhtml.Node{Type: xhtml.ElementNode, Data: "circle", Namespace: "urn:svg"}
	parent.AppendChild(mathRect)
	parent.AppendChild(svgRect)
	parent.AppendChild(mathCircle)
	parent.AppendChild(svgCircle)

	rules := parseCSS(`@namespace svg "urn:svg";
		@namespace math "urn:math";
		svg|g:has(> svg|circle:nth-child(2 of :is(math|rect, svg|circle))) { color: red; }
		svg|g:has(> svg|circle:nth-last-child(1 of :where(math|circle, svg|circle))) { background-color: blue; }
		svg|g:has(> math|circle:nth-child(2 of :not(svg|rect))) { outline-color: green; }
		svg|g:has(> svg|rect:nth-child(1 of math|rect)) { border-color: purple; }`, 0)
	if len(rules) != 4 {
		t.Fatalf("parseCSS returned %d rules, want 4", len(rules))
	}
	for index, want := range []bool{true, true, true, false} {
		if got := rules[index].selectors[0].matches(parent); got != want {
			t.Errorf("selector %q matches parent = %v, want %v",
				rules[index].selectors[0].parts, got, want)
		}
	}

	for _, tc := range []struct {
		selector string
		want     cssSpecificity
	}{
		{"svg|g:has(> svg|circle:nth-child(2 of :is(math|rect, #chosen)))", cssSpecificity{ids: 1, classes: 1, types: 2}},
		{"svg|g:has(> svg|circle:nth-child(2 of :where(math|rect, #chosen)))", cssSpecificity{classes: 1, types: 2}},
	} {
		selectors := parseSelectorList(tc.selector)
		if len(selectors) != 1 {
			t.Fatalf("parseSelectorList(%q) returned %d selectors, want 1", tc.selector, len(selectors))
		}
		if got := selectorSpecificity(selectors[0]); got != tc.want {
			t.Errorf("selectorSpecificity(%q) = %+v, want %+v", tc.selector, got, tc.want)
		}
	}
}


// TestCSSNamespaceHasNthOfFiltersPreserveAttributeNamespaces verifies that
// attribute namespace bindings survive nested structural filters evaluated
// while :has() walks relative selector candidates.
func TestCSSNamespaceHasNthOfFiltersPreserveAttributeNamespaces(t *testing.T) {
	parent := &xhtml.Node{Type: xhtml.ElementNode, Data: "g", Namespace: "urn:svg"}
	xlinkRect := &xhtml.Node{Type: xhtml.ElementNode, Data: "rect", Namespace: "urn:math",
		Attr: []xhtml.Attribute{{Namespace: "http://www.w3.org/1999/xlink", Key: "href", Val: "#xlink"}}}
	otherNamespaceRect := &xhtml.Node{Type: xhtml.ElementNode, Data: "rect", Namespace: "urn:math",
		Attr: []xhtml.Attribute{{Namespace: "urn:other", Key: "href", Val: "#other"}}}
	plainRect := &xhtml.Node{Type: xhtml.ElementNode, Data: "rect", Namespace: "urn:math",
		Attr: []xhtml.Attribute{{Key: "href", Val: "#plain"}}}
	parent.AppendChild(xlinkRect)
	parent.AppendChild(otherNamespaceRect)
	parent.AppendChild(plainRect)

	rules := parseCSS(`@namespace svg "urn:svg";
		@namespace math "urn:math";
		@namespace xlink "http://www.w3.org/1999/xlink";
		svg|g:has(> math|rect:nth-child(1 of [xlink|href])) { color: red; }
		svg|g:has(> math|rect:nth-child(2 of [xlink|href])) { background-color: red; }
		svg|g:has(> math|rect:nth-child(2 of :is([xlink|href], [|href]))) { outline-color: blue; }
		svg|g:has(> math|rect:nth-child(1 of :not([xlink|href]))) { border-color: green; }`, 0)
	if len(rules) != 4 {
		t.Fatalf("parseCSS returned %d rules, want 4", len(rules))
	}
	for index, want := range []bool{true, false, true, true} {
		if got := rules[index].selectors[0].matches(parent); got != want {
			t.Errorf("selector %q matches parent = %v, want %v",
				rules[index].selectors[0].parts, got, want)
		}
	}

	selectors := parseSelectorList("svg|g:has(> math|rect:nth-child(1 of [xlink|href]))")
	if len(selectors) != 1 {
		t.Fatalf("parseSelectorList returned %d selectors, want 1", len(selectors))
	}
	wantSpecificity := cssSpecificity{classes: 2, types: 2}
	if got := selectorSpecificity(selectors[0]); got != wantSpecificity {
		t.Errorf("selectorSpecificity() = %+v, want %+v", got, wantSpecificity)
	}
}


// TestCSSHasParserRejectsNestedHasWithoutLiteralFalsePositives verifies that
// nested relational pseudo-classes are rejected through functional selectors,
// while :has-like text in attribute strings and escaped identifiers is safe.
func TestCSSHasParserRejectsNestedHasWithoutLiteralFalsePositives(t *testing.T) {
	for _, selector := range []string{
		`:has(> :is(:has(.nested)))`,
		`:has(> :where(:has(.nested)))`,
		`:has(> :not(:has(.nested)))`,
	} {
		if normalized, ok := normalizeCSSCompound(selector); ok {
			t.Errorf("normalizeCSSCompound(%q) = %q, true; want nested :has() rejection", selector, normalized)
		}
	}

	for _, selector := range []string{
		`:has(> [data-note=":has(.literal)"])`,
		`:has(> .card\:has)`,
	} {
		if normalized, ok := normalizeCSSCompound(selector); !ok {
			t.Errorf("normalizeCSSCompound(%q) = %q, false; want valid literal selector", selector, normalized)
		}
	}
}


// TestCSSSelectorTokenizerRejectsUnterminatedComments ensures malformed
// comments cannot make a valid selector prefix appear successfully tokenized.
func TestCSSSelectorTokenizerConsumesUnterminatedCommentsToEOF(t *testing.T) {
	for _, tc := range []struct {
		selector string
		want     []string
	}{
		{`.child /* unterminated`, []string{".child"}},
		{`> .child /* unterminated`, []string{">", ".child"}},
	} {
		tokens, ok := tokenizeCSSSelector(tc.selector)
		if !ok || !reflect.DeepEqual(tokens, tc.want) {
			t.Errorf("tokenizeCSSSelector(%q) = %#v, %v; want %#v, true", tc.selector, tokens, ok, tc.want)
		}
	}
	if _, ok := tokenizeCSSSelector(`:is(.child /* unterminated)`); ok {
		t.Error("tokenizeCSSSelector accepted an unclosed functional block")
	}
	for _, selector := range []string{
		`/* leading */ > .child`,
		`> /* between */ .child`,
		`.child/* trailing */`,
		`.parent/* adjacent */.child`,
	} {
		if _, ok := tokenizeCSSSelector(selector); !ok {
			t.Errorf("tokenizeCSSSelector(%q) = nil, false; want valid comment handling", selector)
		}
	}
	if _, ok := parseCSSRelativeSelectorList(`> .child /* unterminated`); !ok {
		t.Error("parseCSSRelativeSelectorList rejected a trailing comment consumed to EOF")
	}
}


// TestCSSSelectorTokenizerPreservesCommentLikeStringAndEscapeContent verifies
// that comment delimiters inside quoted values and escaped identifiers remain
// data, while actual comments are consumed inside nested selector blocks.
func TestCSSSelectorTokenizerPreservesCommentLikeStringAndEscapeContent(t *testing.T) {
	for _, tc := range []struct {
		selector string
		want     []string
	}{
		{`[data-note="/* literal */"]`, []string{`[data-note="/* literal */"]`}},
		{`[data-note="a*/b/*c"]`, []string{`[data-note="a*/b/*c"]`}},
		{`.` + `\2f\2a`, []string{`.` + `\2f\2a`}},
		{`:is(.a/**/,.b)`, []string{`:is(.a,.b)`}},
		{`.a/**/.b`, []string{`.a.b`}},
		{`:where([data-note="/*x*/"], .fallback)`, []string{`:where([data-note="/*x*/"], .fallback)`}},
	} {
		tokens, ok := tokenizeCSSSelector(tc.selector)
		if !ok || !reflect.DeepEqual(tokens, tc.want) {
			t.Errorf("tokenizeCSSSelector(%q) = %#v, %v; want %#v, true", tc.selector, tokens, ok, tc.want)
		}
	}
}


// TestCSSSelectorListPreservesEscapedStringCommasAndCommentBoundaries verifies
// that selector-list splitting respects escaped quotes and real comment
// boundaries, then recovers valid branches according to list strictness.
func TestCSSSelectorListPreservesEscapedStringCommasAndCommentBoundaries(t *testing.T) {
	source := `#one, [data-note="a\",b"], .three`
	branches := splitCSS(source, ',')
	if len(branches) != 3 {
		t.Fatalf("splitCSS(%q) returned %d branches, want 3: %#v", source, len(branches), branches)
	}
	if branches[1] != `[data-note="a\",b"]` {
		t.Errorf("quoted branch = %q, want escaped-quote comma preserved", branches[1])
	}

	selectors := parseSelectorList(`#one/**/,/* separator comment */#two`)
	if len(selectors) != 2 {
		t.Fatalf("parseSelectorList with comments returned %d selectors, want 2", len(selectors))
	}
	if got := serializeCSSSelectorList(selectors); got != "#one, #two" {
		t.Errorf("serialized comment-separated list = %q, want %q", got, "#one, #two")
	}

	forgiving := parseSelectorList(`#broken], #valid, :is(.unfinished`)
	if len(forgiving) != 1 || serializeCSSSelectorList(forgiving) != "#valid" {
		t.Errorf("forgiving selector-list recovery = %q (%d selectors), want only #valid", serializeCSSSelectorList(forgiving), len(forgiving))
	}
	if _, ok := parseCSSUnforgivingSelectorList(`#valid,`); ok {
		t.Error("unforgiving selector-list parser accepted a trailing empty branch")
	}
	if _, ok := parseCSSUnforgivingSelectorList(`#broken], #valid`); ok {
		t.Error("unforgiving selector-list parser accepted a malformed branch")
	}
}


// TestCSSSelectorListKeepsEscapedAndNestedCommasWithinTheirComponents verifies
// that escaped identifier commas, quoted-value commas, and nested functional
// selector commas do not split the surrounding top-level selector list.
func TestCSSSelectorListKeepsEscapedAndNestedCommasWithinTheirComponents(t *testing.T) {
	for _, tc := range []struct {
		name   string
		source string
		want   []string
	}{
		{
			name:   "escaped identifier comma",
			source: `#foo\,bar, #tail`,
			want:   []string{`#foo\,bar`, "#tail"},
		},
		{
			name:   "nested forgiving selector list",
			source: `:is(.first, .second), #tail`,
			want:   []string{`:is(.first, .second)`, "#tail"},
		},
		{
			name:   "nested unforgiving selector list",
			source: `:not(.first, .second), #tail`,
			want:   []string{`:not(.first, .second)`, "#tail"},
		},
		{
			name:   "escaped quote and comma in nested attribute",
			source: `:is([data-note="a\",b"], .fallback), #tail`,
			want:   []string{`:is([data-note="a\",b"], .fallback)`, "#tail"},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := splitCSS(tc.source, ',')
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("splitCSS(%q) = %#v, want %#v", tc.source, got, tc.want)
			}
			selectors := parseSelectorList(tc.source)
			if len(selectors) != 2 {
				t.Errorf("parseSelectorList(%q) returned %d selectors, want 2", tc.source, len(selectors))
			}
		})
	}
}


// TestCSSSelectorEscapedStructuralDelimitersStayWithinIdentifiers verifies
// that escaped structural punctuation cannot terminate a selector component
// or split the surrounding selector list.
func TestCSSSelectorEscapedStructuralDelimitersStayWithinIdentifiers(t *testing.T) {
	for _, escaped := range []string{",", "(", ")", "[", "]", "{", "}", ">", "+", "~"} {
		t.Run(escaped, func(t *testing.T) {
			source := "#before" + "\\" + escaped + "after, #tail"
			got := splitCSS(source, ',')
			if len(got) != 2 || got[0] != "#before"+"\\"+escaped+"after" || got[1] != "#tail" {
				t.Fatalf("splitCSS(%q) = %#v, want escaped identifier and #tail", source, got)
			}
		})
	}
}

// TestCSSSelectorTokenizerRejectsCrossedNestedDelimiters verifies that a
// mismatched closer cannot be mistaken for a valid end to a nested selector.
func TestCSSSelectorTokenizerRejectsCrossedNestedDelimiters(t *testing.T) {
	for _, source := range []string{
		":is(.first], .second)",
		":is([data-note=\"value\"), .second)",
		":not(.first), .second]",
	} {
		t.Run(source, func(t *testing.T) {
			if tokens, ok := tokenizeCSSSelector(source); ok {
				t.Fatalf("tokenizeCSSSelector(%q) = %#v, want malformed selector rejection", source, tokens)
			}
		})
	}
}

// TestCSSSelectorTokenizerPreservesEscapedCombinators verifies escaped
// combinator characters remain in an identifier while a real combinator
// still separates adjacent compounds.
func TestCSSSelectorTokenizerPreservesEscapedCombinators(t *testing.T) {
	source := "#foo\\>bar > .child"
	got, ok := tokenizeCSSSelector(source)
	want := []string{"#foo\\>bar", ">", ".child"}
	if !ok || !reflect.DeepEqual(got, want) {
		t.Fatalf("tokenizeCSSSelector(%q) = %#v, %v; want %#v, true", source, got, ok, want)
	}
}

// TestCSSSelectorHexEscapesKeepStructuralCharactersInIdentifiers verifies
// hexadecimal escapes for structural punctuation do not split selector lists.
func TestCSSSelectorHexEscapesKeepStructuralCharactersInIdentifiers(t *testing.T) {
	for _, tc := range []struct {
		name   string
		source string
		first  string
	}{
		{name: "comma", source: "#foo\\2c bar, #tail", first: "#foo\\2c bar"},
		{name: "greater-than", source: "#foo\\3e bar, #tail", first: "#foo\\3e bar"},
		{name: "opening-parenthesis", source: "#foo\\28 bar, #tail", first: "#foo\\28 bar"},
		{name: "closing-bracket", source: "#foo\\5d bar, #tail", first: "#foo\\5d bar"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := splitCSS(tc.source, ',')
			if len(got) != 2 || got[0] != tc.first || got[1] != "#tail" {
				t.Fatalf("splitCSS(%q) = %#v, want [%q #tail]", tc.source, got, tc.first)
			}
		})
	}
}

// TestCSSSelectorHexEscapeTerminatorIsNotDescendantWhitespace verifies the
// optional whitespace consumed by a hexadecimal escape stays with that escape.
func TestCSSSelectorHexEscapeTerminatorIsNotDescendantWhitespace(t *testing.T) {
	source := "#foo\\3e bar > .child"
	got, ok := tokenizeCSSSelector(source)
	want := []string{"#foo\\3e bar", ">", ".child"}
	if !ok || !reflect.DeepEqual(got, want) {
		t.Fatalf("tokenizeCSSSelector(%q) = %#v, %v; want %#v, true", source, got, ok, want)
	}
}

// TestCSSNestedSelectorHexEscapesDoNotSplitOuterList verifies an escaped comma
// inside a nested functional selector does not create an outer selector branch.
func TestCSSNestedSelectorHexEscapesDoNotSplitOuterList(t *testing.T) {
	source := ":is(#foo\\2c bar, .fallback), #tail"
	got := splitCSS(source, ',')
	want := []string{":is(#foo\\2c bar, .fallback)", "#tail"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("splitCSS(%q) = %#v, want %#v", source, got, want)
	}
}

// TestCSSSelectorHexEscapeStopsAfterSixDigits verifies a seventh hexadecimal
// character is not consumed as part of the preceding CSS escape.
func TestCSSSelectorHexEscapeStopsAfterSixDigits(t *testing.T) {
	source := "#foo\\00002cX, #tail"
	got := splitCSS(source, ',')
	want := []string{"#foo\\00002cX", "#tail"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("splitCSS(%q) = %#v, want %#v", source, got, want)
	}
}

// TestCSSSelectorHexEscapeConsumesCRLFTerminator verifies CRLF is consumed as
// one optional escape terminator rather than becoming descendant whitespace.
func TestCSSSelectorHexEscapeConsumesCRLFTerminator(t *testing.T) {
	source := "#foo\\2c\r\nbar > .child"
	got, ok := tokenizeCSSSelector(source)
	want := []string{"#foo\\2c\r\nbar", ">", ".child"}
	if !ok || !reflect.DeepEqual(got, want) {
		t.Fatalf("tokenizeCSSSelector(%q) = %#v, %v; want %#v, true", source, got, ok, want)
	}
}


// TestCSSSelectorCommentsAdjacentToEscapes verifies comment recognition does
// not reinterpret escaped slash/star characters or consume neighboring escapes.
func TestCSSSelectorCommentsAdjacentToEscapes(t *testing.T) {
	for _, tc := range []struct {
		name, source, want string
	}{
		{name: "escaped slash and star", source: ".a\\/*\\*.b", want: ".a\\/*\\*.b"},
		{name: "real comment after escaped punctuation", source: ".a\\/*\\*/**/.b", want: ".a\\/*\\*.b"},
		{name: "comment after six-digit escape", source: ".foo\\00002f/**/bar", want: ".foo\\00002fbar"},
		{name: "comment between escaped identifier pieces", source: ".foo\\2f /**/bar", want: ".foo\\2f bar"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := tokenizeCSSSelector(tc.source)
			if !ok || !reflect.DeepEqual(got, []string{tc.want}) {
				t.Fatalf("tokenizeCSSSelector(%q) = %#v, %v; want [%q], true", tc.source, got, ok, tc.want)
			}
		})
	}
}

// TestCSSSelectorCommentEscapeAdjacencyInsideFunctions verifies comments and
// escaped delimiters remain local to nested selector branches.
func TestCSSSelectorCommentEscapeAdjacencyInsideFunctions(t *testing.T) {
	source := ":is(.foo\\2c /**/bar, [data-note=\"a\\*/**/b\"], .fallback), #tail"
	got := splitCSS(source, ',')
	want := []string{":is(.foo\\2c /**/bar, [data-note=\"a\\*/**/b\"], .fallback)", "#tail"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("splitCSS(%q) = %#v, want %#v", source, got, want)
	}
	tokens, ok := tokenizeCSSSelector(got[0])
	wantTokens := []string{":is(.foo\\2c bar, [data-note=\"a\\*/**/b\"], .fallback)"}
	if !ok || !reflect.DeepEqual(tokens, wantTokens) {
		t.Fatalf("tokenizeCSSSelector(%q) = %#v, %v; want %#v, true", got[0], tokens, ok, wantTokens)
	}
}


// TestCSSSelectorTokenizerPreservesEscapedLineContinuations verifies LF and
// CRLF continuations do not expose punctuation inside quoted attribute values.
func TestCSSSelectorTokenizerPreservesEscapedLineContinuations(t *testing.T) {
	for _, newline := range []string{"\n", "\r\n"} {
		for _, quote := range []string{"double", "single"} {
			t.Run(quote+"_newline_"+fmt.Sprint(len(newline)), func(t *testing.T) {
				var source string
				if quote == "double" {
					source = "[data-note=\"left\\" + newline + "right,)]\"], #tail"
				} else {
					source = "[data-note='left\\" + newline + "right,)]'], #tail"
				}
				branches := splitCSS(source, ',')
				if len(branches) != 2 || branches[1] != "#tail" {
					t.Fatalf("splitCSS(%q) = %#v, want quoted first branch and #tail", source, branches)
				}
				tokens, ok := tokenizeCSSSelector(branches[0])
				if !ok || !reflect.DeepEqual(tokens, []string{branches[0]}) {
					t.Fatalf("tokenizeCSSSelector(%q) = %#v, %v; want intact quoted selector", branches[0], tokens, ok)
				}
			})
		}
	}
}

// TestCSSSelectorTokenizerRejectsUnescapedStringNewlines verifies bad strings
// cannot be accepted as complete attribute selectors.
func TestCSSSelectorTokenizerRejectsUnescapedStringNewlines(t *testing.T) {
	for _, source := range []string{
		"[data-note=\"left\nright\"]",
		"[data-note='left\r\nright']",
	} {
		if tokens, ok := tokenizeCSSSelector(source); ok {
			t.Errorf("tokenizeCSSSelector(%q) = %#v, want unescaped newline rejection", source, tokens)
		}
	}
}


// TestCSSSelectorListsHandleCommentOnlyBranches verifies forgiving lists drop
// comment-only branches while unforgiving lists reject them.
func TestCSSSelectorListsHandleCommentOnlyBranches(t *testing.T) {
	for _, source := range []string{
		"#one, /* comment-only */, #two",
		"/* leading */, #one, /* middle */, #two",
		"#one, /**/, /* another empty branch */, #two",
	} {
		selectors := parseSelectorList(source)
		if len(selectors) != 2 {
			t.Errorf("parseSelectorList(%q) returned %d selectors, want 2", source, len(selectors))
		} else if got := serializeCSSSelectorList(selectors); got != "#one, #two" {
			t.Errorf("serializeCSSSelectorList(%q) = %q, want %q", source, got, "#one, #two")
		}
		if _, ok := parseCSSUnforgivingSelectorList(source); ok {
			t.Errorf("parseCSSUnforgivingSelectorList(%q) accepted a comment-only branch", source)
		}
	}
}

// TestCSSUnforgivingSelectorListRejectsCommentOnlyEdges verifies comments do
// not disguise empty leading or trailing branches as valid selectors.
func TestCSSUnforgivingSelectorListRejectsCommentOnlyEdges(t *testing.T) {
	for _, source := range []string{
		"/* leading only */",
		"#one, /* trailing only */",
		"/* leading */, #one",
		"#one, /**/",
	} {
		if _, ok := parseCSSUnforgivingSelectorList(source); ok {
			t.Errorf("parseCSSUnforgivingSelectorList(%q) accepted an empty comment branch", source)
		}
	}
}


// TestCSSSelectorCommentsAdjacentToCombinators verifies comments disappear
// without creating whitespace, while explicit combinators remain structural.
func TestCSSSelectorCommentsAdjacentToCombinators(t *testing.T) {
	for _, tc := range []struct {
		name, source string
		want         []string
	}{
		{name: "comment joins compound fragments", source: ".a/**/.b", want: []string{".a.b"}},
		{name: "comment does not create descendant whitespace", source: "#a/**/#b", want: []string{"#a#b"}},
		{name: "comment adjacent to child combinator", source: "#a/**/>/**/#b", want: []string{"#a", ">", "#b"}},
		{name: "comment adjacent to adjacent sibling", source: "#a/**/+/**/#b", want: []string{"#a", "+", "#b"}},
		{name: "comment adjacent to general sibling", source: "#a/**/~/**/#b", want: []string{"#a", "~", "#b"}},
		{name: "real whitespace remains descendant combinator", source: "#a/**/ #b", want: []string{"#a", "#b"}},
		{name: "whitespace and comments around combinator", source: "#a /* before */ > /* after */ #b", want: []string{"#a", ">", "#b"}},
		{name: "escaped combinator adjacent to comment", source: "#a\\>b/**/+/**/#c", want: []string{"#a\\>b", "+", "#c"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := tokenizeCSSSelector(tc.source)
			if !ok || !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("tokenizeCSSSelector(%q) = %#v, %v; want %#v, true", tc.source, got, ok, tc.want)
			}
		})
	}
}

// TestCSSSelectorParserPreservesCommentAndCombinatorBoundaries verifies the
// parser serializes comment removal without changing selector relationships.
func TestCSSSelectorParserPreservesCommentAndCombinatorBoundaries(t *testing.T) {
	for _, tc := range []struct {
		source, want string
	}{
		{source: ".a/**/.b", want: ".a.b"},
		{source: "#a/**/>/**/#b", want: "#a > #b"},
		{source: "#a/**/+/**/#b", want: "#a + #b"},
		{source: "#a/**/~/**/#b", want: "#a ~ #b"},
		{source: "#a/**/ #b", want: "#a #b"},
		{source: "#a /* before */ > /* after */ #b", want: "#a > #b"},
	} {
		selectors := parseSelectorList(tc.source)
		if len(selectors) != 1 {
			t.Errorf("parseSelectorList(%q) returned %d selectors, want 1", tc.source, len(selectors))
			continue
		}
		if got := serializeCSSSelectorList(selectors); got != tc.want {
			t.Errorf("serializeCSSSelectorList(%q) = %q, want %q", tc.source, got, tc.want)
		}
	}
}


// TestCSSFunctionalPseudoClassesHandleCommentOnlyMembers verifies forgiving
// :is()/:where() lists discard empty comment members while :not() rejects them.
func TestCSSFunctionalPseudoClassesHandleCommentOnlyMembers(t *testing.T) {
	for _, tc := range []struct {
		name, source, want string
	}{
		{name: "is middle empty member", source: ":is(.active, /* empty */, .fallback)", want: ":is(.active, .fallback)"},
		{name: "is trailing empty member", source: ":is(.active, /**/)", want: ":is(.active)"},
		{name: "where middle empty member", source: ":where(.active, /* empty */, .fallback)", want: ":where(.active, .fallback)"},
		{name: "nested forgiving list", source: ":is(:is(.active, /* nested */), .fallback)", want: ":is(:is(.active), .fallback)"},
		{name: "not valid comment separator", source: ":not(.blocked, /* separator */ .disabled)", want: ":not(.blocked, .disabled)"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := normalizeCSSCompound(tc.source)
			if !ok || got != tc.want {
				t.Fatalf("normalizeCSSCompound(%q) = %q, %v; want %q, true", tc.source, got, ok, tc.want)
			}
		})
	}
}

// TestCSSNotRejectsCommentOnlyMembers verifies comments cannot hide empty
// members from the unforgiving selector list used by :not().
func TestCSSNotRejectsCommentOnlyMembers(t *testing.T) {
	for _, source := range []string{
		":not(/* leading */, .blocked)",
		":not(.blocked, /* middle */, .disabled)",
		":not(.blocked, /**/)",
	} {
		if got, ok := normalizeCSSCompound(source); ok {
			t.Errorf("normalizeCSSCompound(%q) = %q, true; want rejection", source, got)
		}
	}
}


// TestCSSHasRelativeSelectorCommentsPreserveLeadingCombinators verifies
// comments do not consume or synthesize leading relative-selector combinators.
func TestCSSHasRelativeSelectorCommentsPreserveLeadingCombinators(t *testing.T) {
	for _, tc := range []struct {
		name, source, want string
	}{
		{name: "child sibling and descendant branches", source: ":has(/* before */ > /* after */ .child, /* before */ + /* after */ .next, /* before */ ~ /* after */ .later, /* descendant */ .deep)", want: ":has(> .child, + .next, ~ .later, .deep)"},
		{name: "nested forgiving is", source: ":has(> :is(.active, /* empty */, .fallback))", want: ":has(> :is(.active, .fallback))"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := normalizeCSSCompound(tc.source)
			if !ok || got != tc.want {
				t.Fatalf("normalizeCSSCompound(%q) = %q, %v; want %q, true", tc.source, got, ok, tc.want)
			}
		})
	}
}

// TestCSSHasRejectsCommentOnlyRelativeBranches verifies :has() rejects
// comment-only members instead of silently treating the list as forgiving.
func TestCSSHasRejectsCommentOnlyRelativeBranches(t *testing.T) {
	for _, source := range []string{
		":has(/* leading */, > .child)",
		":has(> .child, /* middle */, + .next)",
		":has(> .child, /**/)",
		":has(/* only comment */)",
	} {
		if got, ok := normalizeCSSCompound(source); ok {
			t.Errorf("normalizeCSSCompound(%q) = %q, true; want rejection", source, got)
		}
	}
}


// TestCSSNthChildOfClauseRemovesCommentsAtTokenBoundaries verifies comments
// are removed before locating the whitespace-delimited An+B "of" keyword.
func TestCSSNthChildOfClauseRemovesCommentsAtTokenBoundaries(t *testing.T) {
	for _, tc := range []struct {
		name, source, want string
	}{
		{name: "comment before of whitespace", source: ":nth-child(2n/**/ of .active)", want: ":nth-child(2n of .active)"},
		{name: "comments around of", source: ":nth-child(2n /* formula */ of .active, .featured)", want: ":nth-child(2n of .active, .featured)"},
		{name: "comment joins filter compound", source: ":nth-child(2n of .active/**/.featured)", want: ":nth-child(2n of .active.featured)"},
		{name: "quoted comment-like attribute text", source: ":nth-child(2n of [data-label=\"a/**/b\"])", want: ":nth-child(2n of [data-label=\"a/**/b\"])"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := normalizeCSSCompound(tc.source)
			if !ok || got != tc.want {
				t.Fatalf("normalizeCSSCompound(%q) = %q, %v; want %q, true", tc.source, got, ok, tc.want)
			}
		})
	}
}

// TestCSSNthChildOfKeywordStillRequiresWhitespace verifies comment removal
// cannot turn a concatenated identifier into the standalone "of" keyword.
func TestCSSNthChildOfKeywordStillRequiresWhitespace(t *testing.T) {
	source := ":nth-child(2n/**/of .active)"
	if got, ok := normalizeCSSCompound(source); ok {
		t.Errorf("normalizeCSSCompound(%q) = %q, true; want rejection", source, got)
	}
}


// TestCSSLangLanguageRangesRemoveCommentsBeforeDecoding verifies comments are
// removed before decoding unquoted language ranges and list members.
func TestCSSLangLanguageRangesRemoveCommentsBeforeDecoding(t *testing.T) {
	for _, tc := range []struct {
		name, source, want string
	}{
		{name: "comment joins language identifier", source: ":lang(en/**/-US)", want: ":lang(en-us)"},
		{name: "comment separates list members", source: ":lang(en, /* separator */ fr)", want: ":lang(en, fr)"},
		{name: "comment around comma", source: ":lang(en /* before */, /* after */ fr)", want: ":lang(en, fr)"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := normalizeCSSCompound(tc.source)
			if !ok || got != tc.want {
				t.Fatalf("normalizeCSSCompound(%q) = %q, %v; want %q, true", tc.source, got, ok, tc.want)
			}
		})
	}
	selectors := parseSelectorList(":lang(en/**/-US)")
	if got := serializeCSSSelectorList(selectors); got != ":lang(en-us)" {
		t.Errorf("parseSelectorList with comments = %q, want %q", got, ":lang(en-us)")
	}
}

// TestCSSLangLanguageRangesPreserveQuotedCommentText verifies comment-like
// bytes inside quoted language ranges are data, not comment delimiters.
func TestCSSLangLanguageRangesPreserveQuotedCommentText(t *testing.T) {
	source := ":lang(\"en/**/-US\")"
	if got, ok := normalizeCSSCompound(source); ok {
		t.Errorf("normalizeCSSCompound(%q) = %q, true; want invalid literal language range", source, got)
	}
	if selectors := parseSelectorList(source); len(selectors) != 0 {
		t.Errorf("parseSelectorList(%q) = %#v; want quoted comment-like text preserved and rejected", source, selectors)
	}
	for _, source := range []string{
		":lang(en, /**/, fr)",
		":lang(/* leading */, en)",
	} {
		if got, ok := normalizeCSSCompound(source); ok {
			t.Errorf("normalizeCSSCompound(%q) = %q, true; want empty range rejection", source, got)
		}
	}
}


// TestCSSFunctionalCommentSelectorsMatchThroughTheFullPipeline verifies
// comment-aware functional selectors survive stylesheet tokenization and DOM matching.
func TestCSSFunctionalCommentSelectorsMatchThroughTheFullPipeline(t *testing.T) {
	doc, err := parseDocument(strings.NewReader("<ul>"+
		"<li id=\"first\" class=\"active featured\" lang=\"en-US\"></li>"+
		"<li id=\"plain\" lang=\"fr\"></li>"+
		"<li id=\"third\" class=\"active featured\" lang=\"en-US\"></li>"+
		"</ul>"))
	if err != nil {
		t.Fatal(err)
	}
	for selector, wantID := range map[string]string{
		"li:nth-child(2n/**/ of .active/**/.featured)": "third",
		"li:lang(en/**/-US)":                         "first",
	} {
		got := findCSSMatch(doc.root, selector)
		if got == nil || attribute(got, "id") != wantID {
			t.Errorf("findCSSMatch(%q) = %v, want id=%s", selector, got, wantID)
		}
	}
	if got := findCSSMatch(doc.root, "li:lang(\"en/**/-US\")"); got != nil {
		t.Errorf("quoted comment-like language range unexpectedly matched id=%s", attribute(got, "id"))
	}
}


// TestCSSFunctionalCommentSelectorsReachStylesheetCascade verifies comment-aware
// functional selectors survive style extraction, CSS parsing, matching, and cascade.
func TestCSSFunctionalCommentSelectorsReachStylesheetCascade(t *testing.T) {
	doc, err := parseDocument(strings.NewReader("<html><head><style>"+
		"li:nth-child(2n/**/ of .active/**/.featured) { color: red; }"+
		"li:lang(en/**/-US) { background-color: blue; }"+
		"ul:has(> li/**/.active) { border-color: green; }"+
		"li:lang(\"en/**/-US\") { outline-color: purple; }"+
		"</style></head><body><ul id=\"list\">"+
		"<li id=\"first\" class=\"active featured\" lang=\"en-US\"></li>"+
		"<li id=\"plain\" lang=\"fr\"></li>"+
		"<li id=\"third\" class=\"active featured\" lang=\"en-US\"></li>"+
		"</ul></body></html>"))
	if err != nil {
		t.Fatal(err)
	}

	rules := collectCSSRules(doc.root)
	if len(rules) != 3 {
		t.Fatalf("collectCSSRules() returned %d rules, want 3 valid rules (quoted comment-like :lang selector must be rejected)", len(rules))
	}

	list := findCSSMatch(doc.root, "#list")
	first := findCSSMatch(doc.root, "#first")
	plain := findCSSMatch(doc.root, "#plain")
	third := findCSSMatch(doc.root, "#third")
	if list == nil || first == nil || plain == nil || third == nil {
		t.Fatal("stylesheet fixture elements were not found")
	}

	listStyle := computeNodeStyle(list, rules)
	firstStyle := computeNodeStyle(first, rules)
	plainStyle := computeNodeStyle(plain, rules)
	thirdStyle := computeNodeStyle(third, rules)

	if got := listStyle["border-color"]; got != "green" {
		t.Errorf("list border-color = %q, want green from :has() rule", got)
	}
	if got := firstStyle["background-color"]; got != "blue" {
		t.Errorf("first background-color = %q, want blue from :lang() rule", got)
	}
	if got := thirdStyle["background-color"]; got != "blue" {
		t.Errorf("third background-color = %q, want blue from :lang() rule", got)
	}
	if got := thirdStyle["color"]; got != "red" {
		t.Errorf("third color = %q, want red from filtered :nth-child() rule", got)
	}
	if got := firstStyle["color"]; got == "red" {
		t.Errorf("first unexpectedly matched even-positioned filtered :nth-child() rule")
	}
	if got := plainStyle["color"]; got == "red" || got == "blue" {
		t.Errorf("plain element unexpectedly matched functional selector rules: color=%q background=%q", got, plainStyle["background-color"])
	}
	if got := thirdStyle["outline-color"]; got == "purple" {
		t.Errorf("quoted comment-like :lang() argument unexpectedly survived stylesheet parsing")
	}
}


// TestCSSCommentRemovalPreservesFunctionalSelectorSpecificity verifies
// comment removal does not alter specificity beyond normal token concatenation.
func TestCSSCommentRemovalPreservesFunctionalSelectorSpecificity(t *testing.T) {
	for _, tc := range []struct {
		name, withComments, withoutComments string
	}{
		{name: "compound boundary", withComments: "div/**/.card", withoutComments: "div.card"},
		{name: "is maximum branch", withComments: ":is(.a/**/.b, #chosen)", withoutComments: ":is(.a.b, #chosen)"},
		{name: "where zero argument specificity", withComments: ":where(#chosen/**/, .a)", withoutComments: ":where(#chosen, .a)"},
		{name: "not compound argument", withComments: ":not(.a/**/.b)", withoutComments: ":not(.a.b)"},
		{name: "has relative compounds", withComments: ":has(> .wrap/**/ > #deep)", withoutComments: ":has(> .wrap > #deep)"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			with := parseSelectorList(tc.withComments)
			without := parseSelectorList(tc.withoutComments)
			if len(with) != 1 || len(without) != 1 {
				t.Fatalf("parseSelectorList returned %d and %d selectors; want one each", len(with), len(without))
			}
			got := selectorSpecificity(with[0])
			want := selectorSpecificity(without[0])
			if got.compare(want) != 0 {
				t.Errorf("specificity(%q) = %+v, specificity(%q) = %+v", tc.withComments, got, tc.withoutComments, want)
			}
		})
	}
}

// TestCSSCommentAwareFunctionalSpecificityControlsStylesheetCascade verifies
// comment-bearing functional selectors retain their specificity and source-order behavior.
func TestCSSCommentAwareFunctionalSpecificityControlsStylesheetCascade(t *testing.T) {
	doc, err := parseDocument(strings.NewReader("<html><head><style>"+
		".card/**/.featured { background-color: red; }"+
		".card.featured { background-color: blue; }"+
		"#card.featured { color: red; }"+
		".card:has(> .wrap/**/ > #deep) { color: blue; }"+
		"</style></head><body>"+
		"<section id=\"card\" class=\"card featured\">"+
		"<div class=\"wrap\"><b id=\"deep\"></b></div>"+
		"</section></body></html>"))
	if err != nil {
		t.Fatal(err)
	}

	style, err := doc.ComputedStyle("#card")
	if err != nil {
		t.Fatal(err)
	}
	if got, _ := style.Get("background-color"); got != "blue" {
		t.Errorf("equal-specificity source-order cascade = %q, want blue", got)
	}
	if got, _ := style.Get("color"); got != "blue" {
		t.Errorf("comment-aware :has() specificity cascade = %q, want blue", got)
	}
}


// TestCSSLangFunctionalStringsDecodeEscapesAndLineContinuations verifies
// CSS strings inside :lang() decode LF/CRLF continuations and hex escapes.
func TestCSSLangFunctionalStringsDecodeEscapesAndLineContinuations(t *testing.T) {
	doc, err := parseDocument(strings.NewReader("<html><head><style>"+
		"li:lang(\"en\\"+"\n"+"-US\") { color: red; }"+
		"li:lang(\"en\\"+"\r\n"+"-GB\") { background-color: blue; }"+
		"li:lang(\"en\\2d US\") { border-color: green; }"+
		"</style></head><body><ul>"+
		"<li id=\"us\" lang=\"en-US\"></li>"+
		"<li id=\"gb\" lang=\"en-GB\"></li>"+
		"<li id=\"fr\" lang=\"fr\"></li>"+
		"</ul></body></html>"))
	if err != nil {
		t.Fatal(err)
	}

	for _, tc := range []struct {
		selector, wantID string
	}{
		{":lang(\"en\\"+"\n"+"-US\")", "us"},
		{":lang(\"en\\"+"\r\n"+"-GB\")", "gb"},
		{":lang(\"en\\2d US\")", "us"},
	} {
		if got := findCSSMatch(doc.root, "li"+tc.selector); got == nil || attribute(got, "id") != tc.wantID {
			t.Errorf("findCSSMatch(%q) = %v, want id=%s", "li"+tc.selector, got, tc.wantID)
		}
	}

	rules := collectCSSRules(doc.root)
	if len(rules) != 3 {
		t.Fatalf("collectCSSRules() returned %d rules, want 3", len(rules))
	}
	us := findCSSMatch(doc.root, "#us")
	gb := findCSSMatch(doc.root, "#gb")
	fr := findCSSMatch(doc.root, "#fr")
	if us == nil || gb == nil || fr == nil {
		t.Fatal("language fixture elements were not found")
	}
	usStyle := computeNodeStyle(us, rules)
	gbStyle := computeNodeStyle(gb, rules)
	frStyle := computeNodeStyle(fr, rules)
	if got := usStyle["color"]; got != "red" {
		t.Errorf("en-US color = %q, want red from LF continuation", got)
	}
	if got := gbStyle["background-color"]; got != "blue" {
		t.Errorf("en-GB background-color = %q, want blue from CRLF continuation", got)
	}
	if got := usStyle["border-color"]; got != "green" {
		t.Errorf("en-US border-color = %q, want green from hexadecimal escape", got)
	}
	if got := frStyle["color"]; got == "red" || got == "blue" || got == "green" {
		t.Errorf("unrelated language unexpectedly matched :lang() rules: %+v", frStyle)
	}
}


// TestCSSFunctionalPseudoCommentNameBoundaries verifies comments at pseudo
// name boundaries are removed before functional-selector tokenization.
func TestCSSFunctionalPseudoCommentNameBoundaries(t *testing.T) {
	doc, err := parseDocument(strings.NewReader("<html><head><style>"+
		"li:/**/lang(en-US) { color: red; }"+
		"li:nth-child/**/(2n of .active) { background-color: blue; }"+
		"li:/**/IS(.active) { border-color: green; }"+
		"ul:/**/HAS(> li/**/.active) { outline-color: purple; }"+
		"</style></head><body><ul id=\"list\">"+
		"<li id=\"first\" class=\"active\" lang=\"en-US\"></li>"+
		"<li id=\"second\" class=\"active\" lang=\"fr\"></li>"+
		"</ul></body></html>"))
	if err != nil {
		t.Fatal(err)
	}

	for _, tc := range []struct {
		selector, wantID string
	}{
		{"li:/**/lang(en-US)", "first"},
		{"li:nth-child/**/(2n of .active)", "second"},
		{"li:n/**/th-child(2n of .active)", "second"},
		{"li:/**/IS(.active)", "first"},
	} {
		if got := findCSSMatch(doc.root, tc.selector); got == nil || attribute(got, "id") != tc.wantID {
			t.Errorf("findCSSMatch(%q) = %v, want id=%s", tc.selector, got, tc.wantID)
		}
	}

	rules := collectCSSRules(doc.root)
	if len(rules) != 4 {
		t.Fatalf("collectCSSRules() returned %d rules, want 4", len(rules))
	}
	list := findCSSMatch(doc.root, "#list")
	first := findCSSMatch(doc.root, "#first")
	second := findCSSMatch(doc.root, "#second")
	if list == nil || first == nil || second == nil {
		t.Fatal("pseudo-class comment fixture elements were not found")
	}
	listStyle := computeNodeStyle(list, rules)
	firstStyle := computeNodeStyle(first, rules)
	secondStyle := computeNodeStyle(second, rules)
	if got := firstStyle["color"]; got != "red" {
		t.Errorf(":/**/lang() color = %q, want red", got)
	}
	if got := secondStyle["background-color"]; got != "blue" {
		t.Errorf(":nth-child/**/() background-color = %q, want blue", got)
	}
	if got := firstStyle["border-color"]; got != "green" || secondStyle["border-color"] != "green" {
		t.Errorf(":/**/IS() border colors = %q and %q, want green", got, secondStyle["border-color"])
	}
	if got := listStyle["outline-color"]; got != "purple" {
		t.Errorf(":/**/HAS() outline-color = %q, want purple", got)
	}
}


// TestCSSAttributeSelectorCommentBoundariesPreserveFlagsAndValues verifies
// comments are removed around attribute-selector tokens without creating
// whitespace or altering comment-like bytes inside quoted values.
func TestCSSAttributeSelectorCommentBoundariesPreserveFlagsAndValues(t *testing.T) {
	doc, err := parseDocument(strings.NewReader("<html><body>"+
		"<div id=\"target\" data-case=\"MiXeD\" data-word=\"alpha\" data-note=\"left/*x*/right\"></div>"+
		"</body></html>"))
	if err != nil {
		t.Fatal(err)
	}
	target := findCSSMatch(doc.root, "#target")
	if target == nil {
		t.Fatal("attribute-selector fixture was not found")
	}

	for _, tc := range []struct {
		selector string
		want     bool
	}{
		{"[data/**/-case=\"MiXeD\"]", true},
		{"[data-case/**/=\"MiXeD\"]", true},
		{"[data-case/**/ =/**/ \"MiXeD\" ]", true},
		{"[data-case=\"mixed\"/**/ i]", true},
		{"[data-case=\"MiXeD\"/**/ s]", true},
		{"[data-word=al/**/pha]", true},
		{"[data-note=\"left/*x*/right\"]", true},
		{"[data-case=\"mixed\"/**/i]", true},
		{"[data-case=\"mixed\" i/**/]", true},
	} {
		t.Run(tc.selector, func(t *testing.T) {
			selectors := parseSelectorList(tc.selector)
			if len(selectors) != 1 {
				if tc.want {
					t.Fatalf("parseSelectorList(%q) returned %d selectors, want one", tc.selector, len(selectors))
				}
				return
			}
			got := findCSSMatch(doc.root, tc.selector)
			if (got != nil) != tc.want {
				t.Errorf("findCSSMatch(%q) matched = %v, want %v", tc.selector, got != nil, tc.want)
			}
		})
	}
}

// TestCSSAttributeSelectorCommentFlagsReachStylesheetCascade verifies
// comment-bearing attribute selectors apply declarations only to matching nodes.
func TestCSSAttributeSelectorCommentFlagsReachStylesheetCascade(t *testing.T) {
	doc, err := parseDocument(strings.NewReader("<html><head><style>"+
		"[data/**/-case=\"mixed\"/**/ i] { color: red; }"+
		"[data-case=\"MiXeD\"/**/ s] { background-color: blue; }"+
		"[data-word=al/**/pha] { border-color: green; }"+
		"[data-case=\"mixed\"/**/i] { outline-color: purple; }"+
		"</style></head><body>"+
		"<div id=\"target\" data-case=\"MiXeD\" data-word=\"alpha\"></div>"+
		"<div id=\"other\" data-case=\"other\" data-word=\"beta\"></div>"+
		"</body></html>"))
	if err != nil {
		t.Fatal(err)
	}
	rules := collectCSSRules(doc.root)
	if len(rules) != 4 {
		t.Fatalf("collectCSSRules() returned %d rules, want 4 valid rules", len(rules))
	}
	target := findCSSMatch(doc.root, "#target")
	other := findCSSMatch(doc.root, "#other")
	if target == nil || other == nil {
		t.Fatal("attribute selector cascade fixture elements were not found")
	}
	targetStyle := computeNodeStyle(target, rules)
	otherStyle := computeNodeStyle(other, rules)
	for property, want := range map[string]string{
		"color": "red", "background-color": "blue", "border-color": "green",
	} {
		if got := targetStyle[property]; got != want {
			t.Errorf("target %s = %q, want %q", property, got, want)
		}
		if got := otherStyle[property]; got == want {
			t.Errorf("other unexpectedly received %s=%q", property, want)
		}
	}
	if got := targetStyle["outline-color"]; got != "purple" {
		t.Errorf("comment-separated attribute flag outline-color = %q, want purple", got)
	}
}


// TestCSSAttributeNamespaceCommentBoundariesPreserveQualifiedNames verifies
// comments adjacent to namespace separators do not alter attribute-name parsing.
func TestCSSAttributeNamespaceCommentBoundariesPreserveQualifiedNames(t *testing.T) {
	node := &xhtml.Node{Type: xhtml.ElementNode, Data: "use", Attr: []xhtml.Attribute{
		{Namespace: "urn:xlink", Key: "href", Val: "#linked"},
		{Key: "href", Val: "#plain"},
		{Key: "data|token", Val: "literal"},
	}}
	rules := parseCSS("@namespace xlink \"urn:xlink\";"+
		"[xlink/**/|href] { color: red; }"+
		"[xlink|/**/href] { background-color: blue; }"+
		"[*/**/|href] { border-color: green; }"+
		"[/**/|href] { outline-color: purple; }"+
		"[data\\|token] { text-decoration: underline; }", 0)
	if len(rules) != 5 {
		t.Fatalf("parseCSS returned %d rules, want 5", len(rules))
	}

	for index, want := range []bool{true, true, true, true, true} {
		if got := rules[index].selectors[0].matches(node); got != want {
			t.Errorf("selector %q matched = %v, want %v", rules[index].selectors[0].parts, got, want)
		}
	}
	style := computeNodeStyle(node, rules)
	for property, want := range map[string]string{
		"color": "red",
		"background-color": "blue",
		"border-color": "green",
		"text-decoration": "underline",
	} {
		if got := style[property]; got != want {
			t.Errorf("computed %s = %q, want %q", property, got, want)
		}
	}
	if got := style["outline-color"]; got != "purple" {
		t.Errorf("empty-namespace selector outline-color = %q, want purple", got)
	}
}


// TestCSSFunctionalNamespaceCommentBoundariesPreserveNestedBindings verifies
// comment-bearing qualified attributes retain namespace context in nested
// functional pseudo-classes and relative selector matching.
func TestCSSFunctionalNamespaceCommentBoundariesPreserveNestedBindings(t *testing.T) {
	parent := &xhtml.Node{Type: xhtml.ElementNode, Data: "g", Namespace: "urn:svg"}
	xlinkUse := &xhtml.Node{
		Type: xhtml.ElementNode, Data: "use", Namespace: "urn:svg",
		Attr: []xhtml.Attribute{{Namespace: "urn:xlink", Key: "href", Val: "#linked"}},
	}
	plainUse := &xhtml.Node{
		Type: xhtml.ElementNode, Data: "use", Namespace: "urn:svg",
		Attr: []xhtml.Attribute{{Namespace: "", Key: "href", Val: "#plain"}},
	}
	parent.AppendChild(xlinkUse)
	parent.AppendChild(plainUse)

	rules := parseCSS("@namespace svg \"urn:svg\"; @namespace xlink \"urn:xlink\";"+
		"svg|use:is([xlink/**/|href]) { color: red; }"+
		"svg|use:where([xlink|/**/href]) { background-color: blue; }"+
		"svg|use:not([xlink/**/|href]) { border-color: green; }"+
		"svg|use:nth-child(1 of :is([xlink/**/|href])) { outline-color: purple; }"+
		"svg|g:has(> svg|use:is([xlink|/**/href])) { text-decoration: underline; }"+
		"svg|g:has(> svg|use:not([xlink/**/|href])) { font-weight: bold; }", 0)
	if len(rules) != 6 {
		t.Fatalf("parseCSS returned %d rules, want 6", len(rules))
	}

	for index, tc := range []struct {
		node *xhtml.Node
		want bool
	}{
		{xlinkUse, true}, {xlinkUse, true}, {xlinkUse, false},
		{xlinkUse, true}, {parent, true}, {parent, true},
	} {
		if got := rules[index].selectors[0].matches(tc.node); got != tc.want {
			t.Errorf("rule %d selector %q on <%s> = %v, want %v",
				index, rules[index].selectors[0].parts, tc.node.Data, got, tc.want)
		}
	}
	if got := rules[2].selectors[0].matches(plainUse); !got {
		t.Errorf(":not() with a comment-bearing namespace selector did not match the unqualified attribute")
	}

	xlinkStyle := computeNodeStyle(xlinkUse, rules)
	plainStyle := computeNodeStyle(plainUse, rules)
	parentStyle := computeNodeStyle(parent, rules)
	for property, want := range map[string]string{
		"color": "red", "background-color": "blue", "outline-color": "purple",
	} {
		if got := xlinkStyle[property]; got != want {
			t.Errorf("xlink use %s = %q, want %q", property, got, want)
		}
	}
	if got := plainStyle["border-color"]; got != "green" {
		t.Errorf("plain use border-color = %q, want green", got)
	}
	for property, want := range map[string]string{
		"text-decoration": "underline", "font-weight": "bold",
	} {
		if got := parentStyle[property]; got != want {
			t.Errorf("parent %s = %q, want %q", property, got, want)
		}
	}
}


// TestCSSNamespaceAtRuleCommentBoundariesPreservePreludeTokens verifies
// comments in @namespace preludes preserve token boundaries and quoted URI data.
func TestCSSNamespaceAtRuleCommentBoundariesPreservePreludeTokens(t *testing.T) {
	for _, tc := range []struct {
		name, stylesheet, namespace string
		want                        bool
	}{
		{
			name: "comment between prefix and quoted URI",
			stylesheet: "@namespace xlink/**/ \"urn:xlink\"; [xlink|href] { color: red; }",
			namespace: "urn:xlink",
			want: true,
		},
		{
			name: "quoted URI token remains distinct without whitespace after prefix",
			stylesheet: "@namespace xlink/**/\"urn:xlink\"; [xlink|href] { color: red; }",
			namespace: "urn:xlink",
			want: true,
		},
		{
			name: "comment between prefix and url function",
			stylesheet: "@namespace xlink /**/url(\"urn:xlink\"); [xlink|href] { color: red; }",
			namespace: "urn:xlink",
			want: true,
		},
		{
			name: "comment-like bytes inside quoted URI",
			stylesheet: "@namespace xlink \"urn/**/:xlink\"; [xlink|href] { color: red; }",
			namespace: "urn/**/:xlink",
			want: true,
		},
		{
			name: "whitespace separates keyword from prefix around comment",
			stylesheet: "@namespace /**/xlink \"urn:xlink\"; [xlink|href] { color: red; }",
			namespace: "urn:xlink",
			want: true,
		},
		{
			name: "comment does not synthesize keyword-prefix whitespace",
			stylesheet: "@namespace/**/xlink \"urn:xlink\"; [xlink|href] { color: red; }",
			namespace: "urn:xlink",
			want: false,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			node := &xhtml.Node{Type: xhtml.ElementNode, Data: "use", Attr: []xhtml.Attribute{
				{Namespace: tc.namespace, Key: "href", Val: "#shape"},
			}}
			rules := parseCSS(tc.stylesheet, 0)
			if len(rules) != 1 {
				t.Fatalf("parseCSS returned %d rules, want 1", len(rules))
			}
			if got := rules[0].selectors[0].matches(node); got != tc.want {
				t.Errorf("qualified attribute selector match = %v, want %v", got, tc.want)
			}
		})
	}
}


// TestCSSNamespaceEscapesAdjacentToCommentsPreserveTokenization verifies
// comments do not become CSS escape terminators in namespace prefixes or URLs.
func TestCSSNamespaceEscapesAdjacentToCommentsPreserveTokenization(t *testing.T) {
	for _, tc := range []struct {
		name, stylesheet, namespace string
		want                        bool
	}{
		{
			name: "comment removed inside escaped prefix token",
			stylesheet: "@namespace s\\76/**/g \"urn:svg\"; s\\76/**/g|rect { color: red; }",
			namespace: "urn:svg",
			want: true,
		},
		{
			name: "escape terminator whitespace is consumed before following name character",
			stylesheet: "@namespace s\\76 /**/g \"urn:svg\"; svg|rect { color: red; }",
			namespace: "urn:svg",
			want: true,
		},
		{
			name: "comment after hexadecimal URL escape",
			stylesheet: "@namespace svg url(urn:svg\\20/**/v1); svg|rect { color: blue; }",
			namespace: "urn:svg v1",
			want: true,
		},
		{
			name: "comment after escaped URL parenthesis",
			stylesheet: "@namespace svg url(urn:svg\\28/**/v1\\29); svg|rect { color: green; }",
			namespace: "urn:svg(v1)",
			want: true,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			node := &xhtml.Node{Type: xhtml.ElementNode, Data: "rect", Namespace: tc.namespace}
			rules := parseCSS(tc.stylesheet, 0)
			if len(rules) != 1 {
				t.Fatalf("parseCSS returned %d rules, want 1", len(rules))
			}
			if got := rules[0].selectors[0].matches(node); got != tc.want {
				t.Errorf("escaped namespace selector match = %v, want %v (namespace %q)",
					got, tc.want, tc.namespace)
			}
		})
	}
}


// TestCSSNamespaceAtRuleEscapesAdjacentToCommentsPreserveTokens verifies
// comments do not split escaped at-rule or URL-function identifiers.
func TestCSSNamespaceAtRuleEscapesAdjacentToCommentsPreserveTokens(t *testing.T) {
	for _, tc := range []struct {
		name, stylesheet, namespace string
	}{
		{
			name: "comment after escaped namespace keyword terminator",
			stylesheet: "@namesp\\61 /**/ce svg \"urn:svg\"; svg|rect { color: red; }",
			namespace: "urn:svg",
		},
		{
			name: "comment between url function name and opening parenthesis",
			stylesheet: "@namespace svg url/**/(urn:svg); svg|rect { color: blue; }",
			namespace: "urn:svg",
		},
		{
			name: "comment after escaped url function identifier",
			stylesheet: "@namespace svg u\\72/**/l(urn:svg); svg|rect { color: green; }",
			namespace: "urn:svg",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			node := &xhtml.Node{Type: xhtml.ElementNode, Data: "rect", Namespace: tc.namespace}
			rules := parseCSS(tc.stylesheet, 0)
			if len(rules) != 1 {
				t.Fatalf("parseCSS returned %d rules, want 1", len(rules))
			}
			if got := rules[0].selectors[0].matches(node); !got {
				t.Errorf("namespace-qualified selector did not match namespace %q", tc.namespace)
			}
		})
	}
}


// TestCSSNamespaceURIEscapesAdjacentToCommentsPreservePayload verifies URL
// escapes remain payload characters while quoted comment markers remain literal.
func TestCSSNamespaceURIEscapesAdjacentToCommentsPreservePayload(t *testing.T) {
	for _, tc := range []struct {
		name, stylesheet, namespace string
	}{
		{
			name: "escaped slash in unquoted URL payload",
			stylesheet: "@namespace svg url(urn:svg\\2f/**/v1); svg|rect { color: red; }",
			namespace: "urn:svg/v1",
		},
		{
			name: "escaped closing parenthesis in URL payload",
			stylesheet: "@namespace svg url(urn:svg\\29/**/v1); svg|rect { color: blue; }",
			namespace: "urn:svg)v1",
		},
		{
			name: "comment markers remain literal in escaped quoted URI",
			stylesheet: "@namespace svg \"urn:svg\\2d/**/v1\"; svg|rect { color: green; }",
			namespace: "urn:svg-/**/v1",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			node := &xhtml.Node{Type: xhtml.ElementNode, Data: "rect", Namespace: tc.namespace}
			rules := parseCSS(tc.stylesheet, 0)
			if len(rules) != 1 {
				t.Fatalf("parseCSS returned %d rules, want 1", len(rules))
			}
			if got := rules[0].selectors[0].matches(node); !got {
				t.Errorf("namespace-qualified selector did not match decoded URI %q", tc.namespace)
			}
		})
	}
}


// TestCSSNamespacePreludeOrderingWithComments verifies comments do not alter
// the stylesheet prelude state transitions around imports and block at-rules.
func TestCSSNamespacePreludeOrderingWithComments(t *testing.T) {
	for _, tc := range []struct {
		name, stylesheet string
		wantMatch        bool
	}{
		{
			name: "comment-bearing import permits following namespace declaration",
			stylesheet: "@import /**/url(\"unused.css\"); @namespace svg \"urn:svg\"; svg|rect { color: red; }",
			wantMatch: true,
		},
		{
			name: "comment-bearing block at-rule closes namespace prelude",
			stylesheet: "@media /**/ all { } @namespace svg \"urn:svg\"; svg|rect { color: blue; }",
			wantMatch: false,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			node := &xhtml.Node{Type: xhtml.ElementNode, Data: "rect", Namespace: "urn:svg"}
			rules := parseCSS(tc.stylesheet, 0)
			if len(rules) != 1 {
				t.Fatalf("parseCSS returned %d rules, want 1", len(rules))
			}
			if got := rules[0].selectors[0].matches(node); got != tc.wantMatch {
				t.Errorf("namespace-qualified selector match = %v, want %v", got, tc.wantMatch)
			}
		})
	}
}


// TestCSSNamespaceDeclarationRecoveryAndRepeatedBindings verifies malformed
// namespace declarations are ignored and later valid prefix bindings win.
func TestCSSNamespaceDeclarationRecoveryAndRepeatedBindings(t *testing.T) {
	t.Run("invalid declaration does not bind prefix", func(t *testing.T) {
		node := &xhtml.Node{Type: xhtml.ElementNode, Data: "rect", Namespace: "urn:bad"}
		rules := parseCSS("@namespace svg \"urn:bad\" extra; svg|rect { color: red; }", 0)
		if len(rules) != 1 {
			t.Fatalf("parseCSS returned %d rules, want 1", len(rules))
		}
		if got := rules[0].selectors[0].matches(node); got {
			t.Error("selector matched using a namespace from an invalid declaration")
		}
	})

	t.Run("last valid declaration replaces earlier prefix binding", func(t *testing.T) {
		oldNode := &xhtml.Node{Type: xhtml.ElementNode, Data: "rect", Namespace: "urn:old"}
		newNode := &xhtml.Node{Type: xhtml.ElementNode, Data: "rect", Namespace: "urn:new"}
		stylesheet := "@namespace svg \"urn:old\"; @namespace svg/**/ \"urn:new\"; svg|rect { color: blue; }"
		rules := parseCSS(stylesheet, 0)
		if len(rules) != 1 {
			t.Fatalf("parseCSS returned %d rules, want 1", len(rules))
		}
		if got := rules[0].selectors[0].matches(oldNode); got {
			t.Error("selector matched the superseded namespace URI")
		}
		if got := rules[0].selectors[0].matches(newNode); !got {
			t.Error("selector did not match the final namespace URI")
		}
	})
}


// TestCSSNamespacePrefixCaseSensitivity verifies namespace prefixes are
// resolved as case-sensitive identifiers for both type and attribute selectors.
func TestCSSNamespacePrefixCaseSensitivity(t *testing.T) {
	const upperURI = "urn:namespace:upper"
	const lowerURI = "urn:namespace:lower"

	upperNode := &xhtml.Node{Type: xhtml.ElementNode, Data: "rect", Namespace: upperURI}
	lowerNode := &xhtml.Node{Type: xhtml.ElementNode, Data: "rect", Namespace: lowerURI}
	unrelatedNode := &xhtml.Node{Type: xhtml.ElementNode, Data: "rect", Namespace: "urn:namespace:other"}

	typeRules := parseCSS(`@namespace SVG "urn:namespace:upper";
		@namespace svg "urn:namespace:lower";
		SVG|rect { color: red; }
		svg|rect { color: blue; }
		sVg|rect { color: green; }`, 0)
	if len(typeRules) != 3 {
		t.Fatalf("type selector stylesheet returned %d rules, want 3", len(typeRules))
	}
	for _, tc := range []struct {
		node *xhtml.Node
		want bool
	}{
		{upperNode, true}, {lowerNode, false}, {unrelatedNode, false},
	} {
		if got := typeRules[0].selectors[0].matches(tc.node); got != tc.want {
			t.Errorf("SVG|rect on namespace %q = %v, want %v", tc.node.Namespace, got, tc.want)
		}
	}
	for _, tc := range []struct {
		node *xhtml.Node
		want bool
	}{
		{lowerNode, true}, {upperNode, false}, {unrelatedNode, false},
	} {
		if got := typeRules[1].selectors[0].matches(tc.node); got != tc.want {
			t.Errorf("svg|rect on namespace %q = %v, want %v", tc.node.Namespace, got, tc.want)
		}
	}
	if got := typeRules[2].selectors[0].matches(upperNode); got {
		t.Errorf("undeclared case variant sVg|rect unexpectedly matched")
	}

	attributeNode := &xhtml.Node{Type: xhtml.ElementNode, Data: "use", Attr: []xhtml.Attribute{
		{Namespace: upperURI, Key: "href", Val: "#upper"},
		{Namespace: lowerURI, Key: "href", Val: "#lower"},
	}}
	attributeRules := parseCSS(`@namespace SVG "urn:namespace:upper";
		@namespace svg "urn:namespace:lower";
		[SVG|href] { color: red; }
		[svg|href] { color: blue; }
		[sVg|href] { color: green; }`, 0)
	if len(attributeRules) != 3 {
		t.Fatalf("attribute selector stylesheet returned %d rules, want 3", len(attributeRules))
	}
	for index, want := range []bool{true, true, false} {
		if got := attributeRules[index].selectors[0].matches(attributeNode); got != want {
			t.Errorf("attribute selector %q match = %v, want %v",
				attributeRules[index].selectors[0].parts, got, want)
		}
	}
}


// TestCSSNamespaceEscapedPrefixAliasesShareBindingIdentity verifies escaped
// and plain CSS identifier spellings resolve to the same namespace prefix.
func TestCSSNamespaceEscapedPrefixAliasesShareBindingIdentity(t *testing.T) {
	oldNode := &xhtml.Node{Type: xhtml.ElementNode, Data: "rect", Namespace: "urn:namespace:old"}
	newNode := &xhtml.Node{Type: xhtml.ElementNode, Data: "rect", Namespace: "urn:namespace:new"}

	// Prefix declarations are decoded before lookup, so escaped and plain
	// spellings refer to the same namespace binding. Keep both declarations
	// in the namespace prelude, before qualified style rules.
	rules := parseCSS(`@namespace s\76 g "urn:namespace:old";
		@namespace svg "urn:namespace:new";
		svg|rect { color: red; }
		s\76 g|rect { color: blue; }`, 0)
	if len(rules) != 2 {
		t.Fatalf("parseCSS returned %d rules, want 2", len(rules))
	}
	for index, rule := range rules {
		if rule.selectors[0].matches(oldNode) {
			t.Errorf("rule %d matched superseded namespace URI", index)
		}
		if !rule.selectors[0].matches(newNode) {
			t.Errorf("rule %d did not resolve escaped/plain prefix alias to the redeclared namespace URI", index)
		}
	}
}

func TestCSSNamespacePrefixCaseSensitivityInFunctionalSelectors(t *testing.T) {
	const upperURI = "urn:functional:upper"
	const lowerURI = "urn:functional:lower"

	upperNode := &xhtml.Node{Type: xhtml.ElementNode, Data: "rect", Namespace: upperURI,
		Attr: []xhtml.Attribute{{Namespace: upperURI, Key: "href", Val: "#upper"}}}
	lowerNode := &xhtml.Node{Type: xhtml.ElementNode, Data: "rect", Namespace: lowerURI,
		Attr: []xhtml.Attribute{{Namespace: lowerURI, Key: "href", Val: "#lower"}}}

	rules := parseCSS(`@namespace SVG "urn:functional:upper";
		@namespace svg "urn:functional:lower";
		:is(SVG|rect) { color: red; }
		:where(svg|rect) { color: blue; }
		:not([SVG|href]) { border-color: green; }
		:not([svg|href]) { outline-color: purple; }`, 0)
	if len(rules) != 4 {
		t.Fatalf("parseCSS returned %d rules, want 4", len(rules))
	}

	cases := []struct {
		rule int
		node *xhtml.Node
		want bool
	}{
		{0, upperNode, true}, {0, lowerNode, false},
		{1, lowerNode, true}, {1, upperNode, false},
		{2, upperNode, false}, {2, lowerNode, true},
		{3, lowerNode, false}, {3, upperNode, true},
	}
	for _, tc := range cases {
		if got := rules[tc.rule].selectors[0].matches(tc.node); got != tc.want {
			t.Errorf("rule %d selector %q on namespace %q = %v, want %v",
				tc.rule, rules[tc.rule].selectors[0].parts, tc.node.Namespace, got, tc.want)
		}
	}
}


// TestCSSNamespaceDefaultPropagationThroughNestedNthChildFilters verifies
// default element namespaces reach nested selectors in nth-child "of" clauses.
func TestCSSNamespaceDefaultPropagationThroughNestedNthChildFilters(t *testing.T) {
	parent := &xhtml.Node{Type: xhtml.ElementNode, Data: "section"}
	htmlRect := &xhtml.Node{Type: xhtml.ElementNode, Data: "rect", Attr: []xhtml.Attribute{{Key: "data-kind", Val: "item"}}}
	svgFirst := &xhtml.Node{Type: xhtml.ElementNode, Data: "rect", Namespace: "urn:svg", Attr: []xhtml.Attribute{{Key: "data-kind", Val: "item"}}}
	htmlCircle := &xhtml.Node{Type: xhtml.ElementNode, Data: "circle"}
	svgLast := &xhtml.Node{Type: xhtml.ElementNode, Data: "rect", Namespace: "urn:svg", Attr: []xhtml.Attribute{{Key: "data-kind", Val: "item"}}}

	children := []*xhtml.Node{htmlRect, svgFirst, htmlCircle, svgLast}
	for _, child := range children {
		parent.AppendChild(child)
	}

	rules := parseCSS(`@namespace "urn:svg";
		:nth-child(2 of :is(rect)) { color: red; }
		:nth-last-child(1 of :where(rect)) { color: blue; }
		:nth-child(3 of [data-kind]) { color: green; }`, 0)
	if len(rules) != 3 {
		t.Fatalf("parseCSS returned %d rules, want 3", len(rules))
	}

	cases := []struct {
		rule int
		node *xhtml.Node
		want bool
	}{
		{0, svgFirst, false},
		{0, svgLast, true},
		{0, htmlRect, false},
		{1, svgFirst, false},
		{1, svgLast, true},
		{1, htmlRect, false},
		// Attribute-only filters count matching attributes across namespaces.
		{2, svgFirst, false},
		{2, svgLast, true},
	}
	for _, tc := range cases {
		if got := rules[tc.rule].selectors[0].matches(tc.node); got != tc.want {
			t.Errorf("rule %d selector %q on <%s> namespace %q = %v, want %v",
				tc.rule, rules[tc.rule].selectors[0].parts, tc.node.Data, tc.node.Namespace, got, tc.want)
		}
	}
}


// TestCSSNamespaceDefaultPropagationThroughHasRelativeSelectors verifies
// default element namespaces are retained while :has() evaluates relative lists.
func TestCSSNamespaceDefaultPropagationThroughHasRelativeSelectors(t *testing.T) {
	appendChildren := func(parent *xhtml.Node, children ...*xhtml.Node) {
		for _, child := range children {
			parent.AppendChild(child)
		}
	}

	anchor := &xhtml.Node{Type: xhtml.ElementNode, Data: "section", Namespace: "urn:svg"}
	htmlChild := &xhtml.Node{Type: xhtml.ElementNode, Data: "rect", Attr: []xhtml.Attribute{{Key: "data-kind", Val: "html"}}}
	svgChild := &xhtml.Node{Type: xhtml.ElementNode, Data: "rect", Namespace: "urn:svg"}
	wrapper := &xhtml.Node{Type: xhtml.ElementNode, Data: "div", Attr: []xhtml.Attribute{{Key: "class", Val: "wrapper"}}}
	htmlDescendant := &xhtml.Node{Type: xhtml.ElementNode, Data: "rect"}
	svgDescendant := &xhtml.Node{Type: xhtml.ElementNode, Data: "rect", Namespace: "urn:svg"}
	appendChildren(wrapper, htmlDescendant, svgDescendant)
	appendChildren(anchor, htmlChild, svgChild, wrapper)

	htmlOnlyAnchor := &xhtml.Node{Type: xhtml.ElementNode, Data: "section", Namespace: "urn:svg"}
	htmlOnlyChild := &xhtml.Node{Type: xhtml.ElementNode, Data: "rect", Attr: []xhtml.Attribute{{Key: "data-kind", Val: "control"}}}
	appendChildren(htmlOnlyAnchor, htmlOnlyChild)

	rules := parseCSS(`@namespace "urn:svg";
		section:has(> rect) { color: red; }
		section:has(> :is(rect)) { color: blue; }
		section:has(> .wrapper rect) { color: green; }
		section:has(> [data-kind]) { color: purple; }`, 0)
	if len(rules) != 4 {
		t.Fatalf("parseCSS returned %d rules, want 4", len(rules))
	}

	for rule := 0; rule < 3; rule++ {
		if got := rules[rule].selectors[0].matches(anchor); !got {
			t.Errorf("rule %d selector %q did not match SVG anchor with SVG relative descendant",
				rule, rules[rule].selectors[0].parts)
		}
		if got := rules[rule].selectors[0].matches(htmlOnlyAnchor); got {
			t.Errorf("rule %d selector %q matched anchor containing only HTML descendants",
				rule, rules[rule].selectors[0].parts)
		}
	}
	if got := rules[3].selectors[0].matches(htmlOnlyAnchor); !got {
		t.Error("attribute-only :has() filter incorrectly inherited the default element namespace")
	}
}


// TestCSSPrefixedNamespaceResolutionInsideHasRelativeSelectors verifies
// explicit prefix bindings survive :has() relative and functional matching.
func TestCSSPrefixedNamespaceResolutionInsideHasRelativeSelectors(t *testing.T) {
	appendChildren := func(parent *xhtml.Node, children ...*xhtml.Node) {
		for _, child := range children {
			parent.AppendChild(child)
		}
	}

	anchor := &xhtml.Node{Type: xhtml.ElementNode, Data: "section", Namespace: "urn:svg"}
	htmlChild := &xhtml.Node{Type: xhtml.ElementNode, Data: "rect"}
	svgChild := &xhtml.Node{Type: xhtml.ElementNode, Data: "rect", Namespace: "urn:svg",
		Attr: []xhtml.Attribute{{Namespace: "urn:xlink", Key: "href", Val: "#icon"}}}
	wrapper := &xhtml.Node{Type: xhtml.ElementNode, Data: "div", Attr: []xhtml.Attribute{{Key: "class", Val: "wrapper"}}}
	svgDescendant := &xhtml.Node{Type: xhtml.ElementNode, Data: "rect", Namespace: "urn:svg"}
	appendChildren(wrapper, svgDescendant)
	appendChildren(anchor, htmlChild, svgChild, wrapper)

	htmlOnlyAnchor := &xhtml.Node{Type: xhtml.ElementNode, Data: "section", Namespace: "urn:svg"}
	appendChildren(htmlOnlyAnchor, &xhtml.Node{Type: xhtml.ElementNode, Data: "rect"})

	rules := parseCSS(`@namespace svg "urn:svg";
		@namespace xlink "urn:xlink";
		section:has(> svg|rect) { color: red; }
		section:has(> .wrapper svg|rect) { color: blue; }
		section:has(> :is(svg|rect)) { color: green; }
		section:has(> :is([xlink|href])) { color: purple; }
		section:has(> :is(sVg|rect)) { color: orange; }
		section:has(> missing|rect) { color: black; }
		section:has(> :is(XLINK|href)) { color: gray; }`, 0)
	if len(rules) != 7 {
		t.Fatalf("parseCSS returned %d rules, want 7", len(rules))
	}

	for rule := 0; rule < 4; rule++ {
		if got := rules[rule].selectors[0].matches(anchor); !got {
			t.Errorf("rule %d selector %q did not match declared namespace in :has()",
				rule, rules[rule].selectors[0].parts)
		}
		if got := rules[rule].selectors[0].matches(htmlOnlyAnchor); got {
			t.Errorf("rule %d selector %q matched without the declared namespace",
				rule, rules[rule].selectors[0].parts)
		}
	}
	for _, rule := range []int{4, 5, 6} {
		if got := rules[rule].selectors[0].matches(anchor); got {
			t.Errorf("rule %d selector %q unexpectedly matched an unresolved prefix",
				rule, rules[rule].selectors[0].parts)
		}
	}
}


// TestCSSNamespaceAwareHasSiblingCombinators verifies namespace context is
// preserved while :has() searches adjacent and general following siblings.
func TestCSSNamespaceAwareHasSiblingCombinators(t *testing.T) {
	parent := &xhtml.Node{Type: xhtml.ElementNode, Data: "div"}
	generalAnchor := &xhtml.Node{Type: xhtml.ElementNode, Data: "section", Namespace: "urn:svg"}
	htmlGap := &xhtml.Node{Type: xhtml.ElementNode, Data: "rect"}
	laterSVG := &xhtml.Node{Type: xhtml.ElementNode, Data: "rect", Namespace: "urn:svg"}
	adjacentAnchor := &xhtml.Node{Type: xhtml.ElementNode, Data: "section", Namespace: "urn:svg"}
	immediateSVG := &xhtml.Node{Type: xhtml.ElementNode, Data: "rect", Namespace: "urn:svg"}
	htmlOnlyAnchor := &xhtml.Node{Type: xhtml.ElementNode, Data: "section", Namespace: "urn:svg"}
	immediateHTML := &xhtml.Node{Type: xhtml.ElementNode, Data: "rect"}

	children := []*xhtml.Node{generalAnchor, htmlGap, laterSVG, adjacentAnchor, immediateSVG, htmlOnlyAnchor, immediateHTML}
	for _, child := range children {
		parent.AppendChild(child)
	}

	rules := parseCSS(`@namespace "urn:svg";
		@namespace svg "urn:svg";
		section:has(+ svg|rect) { color: red; }
		section:has(~ svg|rect) { color: blue; }
		section:has(+ :is(svg|rect)) { color: green; }
		section:has(+ rect) { color: purple; }`, 0)
	if len(rules) != 4 {
		t.Fatalf("parseCSS returned %d rules, want 4", len(rules))
	}

	cases := []struct {
		rule int
		node *xhtml.Node
		want bool
	}{
		{0, generalAnchor, false}, {0, adjacentAnchor, true}, {0, htmlOnlyAnchor, false},
		{1, generalAnchor, true}, {1, adjacentAnchor, true}, {1, htmlOnlyAnchor, false},
		{2, generalAnchor, false}, {2, adjacentAnchor, true}, {2, htmlOnlyAnchor, false},
		// The default namespace applies to the unprefixed relative type selector.
		{3, generalAnchor, false}, {3, adjacentAnchor, true}, {3, htmlOnlyAnchor, false},
	}
	for _, tc := range cases {
		if got := rules[tc.rule].selectors[0].matches(tc.node); got != tc.want {
			t.Errorf("rule %d selector %q on anchor namespace %q = %v, want %v",
				tc.rule, rules[tc.rule].selectors[0].parts, tc.node.Namespace, got, tc.want)
		}
	}
}


// TestCSSHasMixedSiblingCombinatorChains verifies :has() backtracking across
// adjacent and general sibling combinators, including mixed leading branches.
func TestCSSHasMixedSiblingCombinatorChains(t *testing.T) {
	newElement := func(name, namespace, class string) *xhtml.Node {
		node := &xhtml.Node{Type: xhtml.ElementNode, Data: name, Namespace: namespace}
		if class != "" {
			node.Attr = []xhtml.Attribute{{Key: "class", Val: class}}
		}
		return node
	}
	anchorPlusGeneral := newElement("section", "urn:svg", "")
	bridgePlusGeneral := newElement("div", "", "bridge")
	gapPlusGeneral := newElement("span", "", "")
	targetPlusGeneral := newElement("rect", "urn:svg", "")

	anchorGeneralPlus := newElement("section", "urn:svg", "")
	bridgeGeneralPlus := newElement("div", "", "bridge")
	targetGeneralPlus := newElement("rect", "urn:svg", "")

	anchorWrongOrder := newElement("section", "urn:svg", "")
	targetBeforeBridge := newElement("rect", "urn:svg", "")
	bridgeAfterTarget := newElement("div", "", "bridge")

	anchorWrongNamespace := newElement("section", "urn:svg", "")
	bridgeWrongNamespace := newElement("div", "", "bridge")
	gapWrongNamespace := newElement("span", "", "")
	htmlTarget := newElement("rect", "", "")

	anchorNonAdjacent := newElement("section", "urn:svg", "")
	bridgeNonAdjacent := newElement("div", "", "bridge")
	gapNonAdjacent := newElement("span", "", "")
	targetNonAdjacent := newElement("rect", "urn:svg", "")

	groups := [][]*xhtml.Node{
		{anchorPlusGeneral, bridgePlusGeneral, gapPlusGeneral, targetPlusGeneral},
		{anchorGeneralPlus, bridgeGeneralPlus, targetGeneralPlus},
		{anchorWrongOrder, targetBeforeBridge, bridgeAfterTarget},
		{anchorWrongNamespace, bridgeWrongNamespace, gapWrongNamespace, htmlTarget},
		{anchorNonAdjacent, bridgeNonAdjacent, gapNonAdjacent, targetNonAdjacent},
	}
	for _, group := range groups {
		groupParent := &xhtml.Node{Type: xhtml.ElementNode, Data: "div"}
		for _, child := range group {
			groupParent.AppendChild(child)
		}
	}

	rules := parseCSS(`@namespace svg "urn:svg";
		section:has(+ .bridge ~ svg|rect) { color: red; }
		section:has(~ .bridge + svg|rect) { color: blue; }
		section:has(+ .bridge ~ :is(svg|rect)) { color: green; }
		section:has(+ .bridge ~ svg|rect, ~ .bridge + svg|rect) { color: purple; }`, 0)
	if len(rules) != 4 {
		t.Fatalf("parseCSS returned %d rules, want 4", len(rules))
	}

	cases := []struct {
		rule int
		node *xhtml.Node
		want bool
	}{
		{0, anchorPlusGeneral, true}, {1, anchorPlusGeneral, false},
		{2, anchorPlusGeneral, true}, {3, anchorPlusGeneral, true},
		{0, anchorGeneralPlus, true}, {1, anchorGeneralPlus, true},
		{2, anchorGeneralPlus, true}, {3, anchorGeneralPlus, true},
		{0, anchorWrongOrder, false}, {1, anchorWrongOrder, false},
		{2, anchorWrongOrder, false}, {3, anchorWrongOrder, false},
		{0, anchorWrongNamespace, false}, {1, anchorWrongNamespace, false},
		{2, anchorWrongNamespace, false}, {3, anchorWrongNamespace, false},
		{0, anchorNonAdjacent, true}, {1, anchorNonAdjacent, false},
		{2, anchorNonAdjacent, true}, {3, anchorNonAdjacent, true},
	}
	for _, tc := range cases {
		if got := rules[tc.rule].selectors[0].matches(tc.node); got != tc.want {
			t.Errorf("rule %d selector %q on anchor = %v, want %v",
				tc.rule, rules[tc.rule].selectors[0].parts, got, tc.want)
		}
	}
}


// TestCSSHasMixedSiblingChainsWithFunctionalPseudoClasses verifies nested
// functional compounds retain their meaning across mixed sibling combinators.
func TestCSSHasMixedSiblingChainsWithFunctionalPseudoClasses(t *testing.T) {
	element := func(name, namespace, class string) *xhtml.Node {
		node := &xhtml.Node{Type: xhtml.ElementNode, Data: name, Namespace: namespace}
		if class != "" {
			node.Attr = []xhtml.Attribute{{Key: "class", Val: class}}
		}
		return node
	}

	anchorIsWhere := element("section", "urn:svg", "")
	bridgeIsWhere := element("div", "", "bridge")
	gapIsWhere := element("span", "", "gap")
	targetIsWhere := element("rect", "urn:svg", "")

	anchorNotIs := element("section", "urn:svg", "")
	excludedBridge := element("div", "", "excluded")
	targetAfterExcluded := element("rect", "urn:svg", "")

	anchorNotPositive := element("section", "urn:svg", "")
	ordinaryBridge := element("div", "", "bridge")
	targetAfterOrdinary := element("rect", "urn:svg", "")

	anchorWrongNamespace := element("section", "urn:svg", "")
	bridgeWrongNamespace := element("div", "", "bridge")
	htmlTarget := element("rect", "", "")

	groups := [][]*xhtml.Node{
		{anchorIsWhere, bridgeIsWhere, gapIsWhere, targetIsWhere},
		{anchorNotIs, excludedBridge, targetAfterExcluded},
		{anchorNotPositive, ordinaryBridge, targetAfterOrdinary},
		{anchorWrongNamespace, bridgeWrongNamespace, htmlTarget},
	}
	for _, group := range groups {
		groupParent := &xhtml.Node{Type: xhtml.ElementNode, Data: "div"}
		for _, child := range group {
			groupParent.AppendChild(child)
		}
	}

	rules := parseCSS(`@namespace svg "urn:svg";
		section:has(+ :is(.bridge, .alternate) ~ :where(svg|rect)) { color: red; }
		section:has(~ :not(.excluded, .gap) + :is(svg|rect)) { color: blue; }
		section:has(~ :not(:is(.excluded, .hidden, .gap)) + :where(svg|rect)) { color: green; }
		section:has(+ :is(.bridge, .alternate) ~ :where(svg|rect), ~ :not(.excluded) + svg|rect) { color: purple; }`, 0)
	if len(rules) != 4 {
		t.Fatalf("parseCSS returned %d rules, want 4", len(rules))
	}

	cases := []struct {
		rule int
		node *xhtml.Node
		want bool
	}{
		{0, anchorIsWhere, true}, {1, anchorIsWhere, false},
		{2, anchorIsWhere, false}, {3, anchorIsWhere, true},
		{0, anchorNotIs, false}, {1, anchorNotIs, false},
		{2, anchorNotIs, false}, {3, anchorNotIs, false},
		{0, anchorNotPositive, true}, {1, anchorNotPositive, true},
		{2, anchorNotPositive, true}, {3, anchorNotPositive, true},
		{0, anchorWrongNamespace, false}, {1, anchorWrongNamespace, false},
		{2, anchorWrongNamespace, false}, {3, anchorWrongNamespace, false},
	}
	for _, tc := range cases {
		if got := rules[tc.rule].selectors[0].matches(tc.node); got != tc.want {
			t.Errorf("rule %d selector %q on anchor = %v, want %v",
				tc.rule, rules[tc.rule].selectors[0].parts, got, tc.want)
		}
	}
}


// TestCSSHasMixedRegionSelectorListOrder verifies :has() selector-list
// branches are independent of whether descendant or sibling regions come first.
func TestCSSHasMixedRegionSelectorListOrder(t *testing.T) {
	parent := &xhtml.Node{Type: xhtml.ElementNode, Data: "div"}
	anchorMatch := &xhtml.Node{Type: xhtml.ElementNode, Data: "section", Namespace: "urn:svg"}
	childMatch := &xhtml.Node{Type: xhtml.ElementNode, Data: "div", Attr: []xhtml.Attribute{{Key: "class", Val: "child"}}}
	anchorMatch.AppendChild(childMatch)

	wrapperMatch := &xhtml.Node{Type: xhtml.ElementNode, Data: "div", Attr: []xhtml.Attribute{{Key: "class", Val: "wrapper"}}}
	svgDescendant := &xhtml.Node{Type: xhtml.ElementNode, Data: "rect", Namespace: "urn:svg"}
	wrapperMatch.AppendChild(svgDescendant)

	anchorNegative := &xhtml.Node{Type: xhtml.ElementNode, Data: "section", Namespace: "urn:svg"}
	wrapperNegative := &xhtml.Node{Type: xhtml.ElementNode, Data: "div", Attr: []xhtml.Attribute{{Key: "class", Val: "wrapper"}}}
	htmlDescendant := &xhtml.Node{Type: xhtml.ElementNode, Data: "rect"}
	wrapperNegative.AppendChild(htmlDescendant)

	children := []*xhtml.Node{anchorMatch, wrapperMatch, anchorNegative, wrapperNegative}
	for _, child := range children {
		parent.AppendChild(child)
	}

	rules := parseCSS(`@namespace svg "urn:svg";
		section:has(> .child, ~ .wrapper svg|rect) { color: red; }
		section:has(~ .wrapper svg|rect, > .child) { color: blue; }
		section:has(~ .wrapper svg|rect, > .missing) { color: green; }
		section:has(> .missing, ~ .wrapper svg|rect) { color: purple; }`, 0)
	if len(rules) != 4 {
		t.Fatalf("parseCSS returned %d rules, want 4", len(rules))
	}

	for rule := 0; rule < 2; rule++ {
		if got := rules[rule].selectors[0].matches(anchorMatch); !got {
			t.Errorf("rule %d selector %q did not match across mixed candidate regions",
				rule, rules[rule].selectors[0].parts)
		}
		if got := rules[rule].selectors[0].matches(anchorNegative); got {
			t.Errorf("rule %d selector %q matched a wrong-namespace sibling subtree",
				rule, rules[rule].selectors[0].parts)
		}
	}
	for rule := 2; rule < 4; rule++ {
		if got := rules[rule].selectors[0].matches(anchorMatch); !got {
			t.Errorf("rule %d selector %q did not find its sibling-region branch",
				rule, rules[rule].selectors[0].parts)
		}
		if got := rules[rule].selectors[0].matches(anchorNegative); got {
			t.Errorf("rule %d selector %q matched a wrong-namespace sibling subtree",
				rule, rules[rule].selectors[0].parts)
		}
	}
}


// TestCSSHasForgivingRelativeSelectorList verifies invalid :has() branches
// are discarded while valid relative-selector branches remain usable.
func TestCSSHasUnforgivingRelativeSelectorListRejectsInvalidBranches(t *testing.T) {
	anchor := &xhtml.Node{Type: xhtml.ElementNode, Data: "section"}
	child := &xhtml.Node{Type: xhtml.ElementNode, Data: "div", Attr: []xhtml.Attribute{{Key: "class", Val: "valid"}}}
	anchor.AppendChild(child)

	for _, source := range []string{
		"section:has(> .valid, > :unsupported) { color: red; }",
		"section:has(> :unsupported, > .valid) { color: blue; }",
		"section:has(> :unsupported, > > .broken) { color: green; }",
	} {
		if rules := parseCSS(source, 0); len(rules) != 0 {
			t.Errorf("parseCSS(%q) returned %d rules, want invalid unforgiving :has() to be discarded", source, len(rules))
		}
	}
}


func TestCSSHasNestedForgivingAndUnforgivingLists(t *testing.T) {
	anchor := &xhtml.Node{Type: xhtml.ElementNode, Data: "section"}
	child := &xhtml.Node{Type: xhtml.ElementNode, Data: "div", Attr: []xhtml.Attribute{{Key: "class", Val: "valid"}}}
	anchor.AppendChild(child)

	rules := parseCSS("section:has(> :is(.valid, :unsupported)) { color: red; }\n"+
		"section:has(> :not(.valid, :unsupported), > .valid) { color: blue; }\n"+
		"section:has(> :not(.valid, :unsupported)) { color: green; }\n"+
		"section:has(> .valid, /* empty branch follows */ , > :unsupported) { color: purple; }", 0)
	if len(rules) != 1 {
		t.Fatalf("parseCSS returned %d rules, want only :has() whose nested :is() forgives its invalid argument", len(rules))
	}
	if got := rules[0].selectors[0].matches(anchor); !got {
		t.Errorf("valid nested :is() relative selector %q did not match", rules[0].selectors[0].parts)
	}
}


func TestCSSHasSpecificityRejectsInvalidRelativeBranches(t *testing.T) {
	for _, source := range []string{
		"section:has(> .valid, > #target:unsupported) { color: red; }",
		"section:has(> #target:unsupported, > .valid) { color: blue; }",
	} {
		if rules := parseCSS(source, 0); len(rules) != 0 {
			t.Errorf("parseCSS(%q) returned %d rules, want invalid unforgiving :has() to be discarded", source, len(rules))
		}
	}
}


func TestCSSHasNestedSpecificityComposition(t *testing.T) {
	cases := []struct {
		name       string
		selector   string
		want       cssSpecificity
	}{
		{
			name:     "maximum across relative branches",
			selector: `section:has(> .item, + #target)`,
			want:     cssSpecificity{ids: 1, types: 1},
		},
		{
			name:     "nested is uses maximum argument",
			selector: `section:has(> :is(.item, #target))`,
			want:     cssSpecificity{ids: 1, types: 1},
		},
		{
			name:     "nested where contributes zero",
			selector: `section:has(> :where(#target, .item))`,
			want:     cssSpecificity{types: 1},
		},
		{
			name:     "nth child of selector list",
			selector: `section:has(> :nth-child(2n of .item, #target))`,
			want:     cssSpecificity{ids: 1, classes: 1, types: 1},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rules := parseCSS(tc.selector+` { color: red; }`, 0)
			if len(rules) != 1 || len(rules[0].selectors) != 1 {
				t.Fatalf("parseCSS(%q) returned %d rules; want one valid selector", tc.selector, len(rules))
			}
			if got := selectorSpecificity(rules[0].selectors[0]); got != tc.want {
				t.Errorf("specificity for %q = %+v, want %+v", tc.selector, got, tc.want)
			}
		})
	}
}


// TestCSSHasSpecificityThroughFunctionalWrappers verifies nested :has()
// specificity propagates through outer functional pseudo-classes.
func TestCSSHasSpecificityThroughFunctionalWrappers(t *testing.T) {
	cases := []struct {
		name     string
		selector string
		want     cssSpecificity
	}{
		{
			name:     "is preserves nested has specificity",
			selector: `section:is(:has(> #target), .fallback)`,
			want:     cssSpecificity{ids: 1, types: 1},
		},
		{
			name:     "not preserves nested has specificity",
			selector: `section:not(:has(> #target))`,
			want:     cssSpecificity{ids: 1, types: 1},
		},
		{
			name:     "where zeroes nested has specificity",
			selector: `section:where(:has(> #target))`,
			want:     cssSpecificity{types: 1},
		},
		{
			name:     "nth child of adds pseudo and nested has specificity",
			selector: `section:nth-child(2n of :has(> #target))`,
			want:     cssSpecificity{ids: 1, classes: 1, types: 1},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rules := parseCSS(tc.selector+` { color: red; }`, 0)
			if len(rules) != 1 || len(rules[0].selectors) != 1 {
				t.Fatalf("parseCSS(%q) returned %d rules; want one valid selector", tc.selector, len(rules))
			}
			if got := selectorSpecificity(rules[0].selectors[0]); got != tc.want {
				t.Errorf("specificity for %q = %+v, want %+v", tc.selector, got, tc.want)
			}
		})
	}
}


// TestCSSHasSpecificityThroughNthLastChild verifies nested :has() specificity
// composes through :nth-last-child() and its unforgiving "of" selector list.
func TestCSSHasSpecificityThroughNthLastChild(t *testing.T) {
	cases := []struct {
		name     string
		selector string
		want     cssSpecificity
	}{
		{
			name:     "nested is maximum inside nth-last-child of list",
			selector: `section:has(> li:nth-last-child(2n of :is(.item, #target)))`,
			want:     cssSpecificity{ids: 1, classes: 1, types: 2},
		},
		{
			name:     "where remains zero inside nth-last-child of list",
			selector: `section:has(> li:nth-last-child(odd of :where(#target, .item)))`,
			want:     cssSpecificity{classes: 1, types: 2},
		},
		{
			name:     "nested has inside outer nth-last-child",
			selector: `section:nth-last-child(odd of :has(> #target))`,
			want:     cssSpecificity{ids: 1, classes: 1, types: 1},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rules := parseCSS(tc.selector+` { color: red; }`, 0)
			if len(rules) != 1 || len(rules[0].selectors) != 1 {
				t.Fatalf("parseCSS(%q) returned %d rules; want one valid selector", tc.selector, len(rules))
			}
			if got := selectorSpecificity(rules[0].selectors[0]); got != tc.want {
				t.Errorf("specificity for %q = %+v, want %+v", tc.selector, got, tc.want)
			}
		})
	}
}


// TestCSSHasForgivingRecoveryWithNestedNthLastChild verifies an invalid
// unforgiving nth-last-child "of" list invalidates only its containing :has()
// relative branch, allowing a separate valid relative branch to survive.
func TestCSSHasUnforgivingRecoveryWithNestedNthLastChild(t *testing.T) {
	for _, source := range []string{
		"section:has(> li:nth-last-child(2n of .valid, :unsupported), > .fallback) { color: red; }",
		"section:has(> li:nth-last-child(2n of .valid, :unsupported)) { color: blue; }",
		"section:has(> li:nth-last-child(2n of :unsupported)) { color: green; }",
	} {
		if rules := parseCSS(source, 0); len(rules) != 0 {
			t.Errorf("parseCSS(%q) returned %d rules, want invalid unforgiving :has() to be discarded", source, len(rules))
		}
	}
}


func TestCSSHasNestedHasIsRejected(t *testing.T) {
	for _, source := range []string{
		"section:has(> div:has(+ .nested), > .fallback) { color: red; }",
		"section:has(> div:has(+ .nested)) { color: blue; }",
	} {
		if rules := parseCSS(source, 0); len(rules) != 0 {
			t.Errorf("parseCSS(%q) returned %d rules, want nested :has() to invalidate the containing selector", source, len(rules))
		}
	}
}


func TestCSSHasDetectionIgnoresAttributeStringsAndEscapedIdentifiers(t *testing.T) {
	cases := []struct {
		name     string
		selector string
		child    *xhtml.Node
	}{
		{
			name:     "quoted attribute value",
			selector: `section:has(> [data-state=":has(.x)"])`,
			child: &xhtml.Node{
				Type: xhtml.ElementNode,
				Data: "div",
				Attr: []xhtml.Attribute{{Key: "data-state", Val: ":has(.x)"}},
			},
		},
		{
			name:     "escaped identifier",
			selector: `section:has(> .\:has\(x\))`,
			child: &xhtml.Node{
				Type: xhtml.ElementNode,
				Data: "div",
				Attr: []xhtml.Attribute{{Key: "class", Val: ":has(x)"}},
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			anchor := &xhtml.Node{Type: xhtml.ElementNode, Data: "section"}
			anchor.AppendChild(tc.child)
			rules := parseCSS(tc.selector+` { color: red; }`, 0)
			if len(rules) != 1 {
				t.Fatalf("parseCSS(%q) returned %d rules, want 1", tc.selector, len(rules))
			}
			if got := rules[0].selectors[0].matches(anchor); !got {
				t.Errorf("selector %q did not match its intended relative child", tc.selector)
			}
		})
	}
}


// TestCSSHasDetectionIgnoresCommentContents verifies pseudo-like text inside
// CSS comments cannot be mistaken for nested :has() tokens.
func TestCSSHasDetectionIgnoresCommentContents(t *testing.T) {
	cases := []struct {
		name     string
		selector string
		child    *xhtml.Node
	}{
		{
			name:     "comment adjacent to attribute name and operator",
			selector: `section:has(> [data-state/* :has(.ignored), ) */="ready"])`,
			child: &xhtml.Node{
				Type: xhtml.ElementNode,
				Data: "div",
				Attr: []xhtml.Attribute{{Key: "data-state", Val: "ready"}},
			},
		},
		{
			name:     "comment after relative compound",
			selector: `section:has(> .target /* :has(.ignored), > .other) */)`,
			child: &xhtml.Node{
				Type: xhtml.ElementNode,
				Data: "div",
				Attr: []xhtml.Attribute{{Key: "class", Val: "target"}},
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			anchor := &xhtml.Node{Type: xhtml.ElementNode, Data: "section"}
			anchor.AppendChild(tc.child)
			rules := parseCSS(tc.selector+` { color: red; }`, 0)
			if len(rules) != 1 || len(rules[0].selectors) != 1 {
				t.Fatalf("parseCSS(%q) returned %d rules, want one valid selector", tc.selector, len(rules))
			}
			if got := rules[0].selectors[0].matches(anchor); !got {
				t.Errorf("selector %q did not match its intended relative child", tc.selector)
			}
		})
	}
}


// TestCSSAttributeSelectorCommentBoundaries verifies comments are removed
// around attribute tokens without changing comment-like quoted string data.
func TestCSSAttributeSelectorCommentBoundaries(t *testing.T) {
	cases := []struct {
		name     string
		selector string
		attrs    []xhtml.Attribute
	}{
		{
			name:     "comments around matcher value and flag",
			selector: `section:has(> [data-state /* before matcher */ = /* before value */ "READY" /* before flag */ i])`,
			attrs:    []xhtml.Attribute{{Key: "data-state", Val: "ready"}},
		},
		{
			name:     "comment-like text inside quoted value is preserved",
			selector: `section:has(> [data-note="literal /* :has(.x) */ value"])`,
			attrs:    []xhtml.Attribute{{Key: "data-note", Val: "literal /* :has(.x) */ value"}},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			anchor := &xhtml.Node{Type: xhtml.ElementNode, Data: "section"}
			child := &xhtml.Node{Type: xhtml.ElementNode, Data: "div", Attr: tc.attrs}
			anchor.AppendChild(child)
			rules := parseCSS(tc.selector+` { color: red; }`, 0)
			if len(rules) != 1 || len(rules[0].selectors) != 1 {
				t.Fatalf("parseCSS(%q) returned %d rules, want one valid selector", tc.selector, len(rules))
			}
			if got := rules[0].selectors[0].matches(anchor); !got {
				t.Errorf("selector %q did not match its intended attribute value", tc.selector)
			}
		})
	}
}


// TestCSSAttributeCommentEscapeAndMalformedRecovery verifies escaped comment
// delimiters remain identifier data and unterminated comments fail closed.
func TestCSSAttributeCommentEscapeAndMalformedRecovery(t *testing.T) {
	t.Run("escaped slash and star in attribute name", func(t *testing.T) {
		anchor := &xhtml.Node{Type: xhtml.ElementNode, Data: "section"}
		child := &xhtml.Node{
			Type: xhtml.ElementNode,
			Data: "div",
			Attr: []xhtml.Attribute{{Key: "data/*note", Val: "present"}},
		}
		anchor.AppendChild(child)
		rules := parseCSS(`section:has(> [data\2f \2a note="present"]) { color: red; }`, 0)
		if len(rules) != 1 || !rules[0].selectors[0].matches(anchor) {
			t.Fatalf("escaped comment delimiters did not match the literal attribute name")
		}
	})

	t.Run("unterminated comment in attribute selector", func(t *testing.T) {
		rules := parseCSS(`section:has(> [data-state/* unterminated) { color: red; }`, 0)
		if len(rules) != 0 {
			t.Fatalf("unterminated comment produced %d rules, want no valid rule", len(rules))
		}
	})
}


// TestCSSFunctionalPseudoCommentBoundaries verifies comments inside nth and
// language pseudo arguments do not alter their tokenization or selector match.
func TestCSSFunctionalPseudoCommentBoundaries(t *testing.T) {
	cases := []struct {
		name     string
		selector string
		child    *xhtml.Node
	}{
		{
			name:     "nth child of selector list",
			selector: `section:has(> li:nth-child(1 /* :has(.fake), ) */ of .item))`,
			child: &xhtml.Node{
				Type: xhtml.ElementNode,
				Data: "li",
				Attr: []xhtml.Attribute{{Key: "class", Val: "item"}},
			},
		},
		{
			name:     "nth last child of selector list",
			selector: `section:has(> li:nth-last-child(1 /* :has(.fake), ) */ of .item))`,
			child: &xhtml.Node{
				Type: xhtml.ElementNode,
				Data: "li",
				Attr: []xhtml.Attribute{{Key: "class", Val: "item"}},
			},
		},
		{
			name:     "lang range list",
			selector: `section:has(> div:lang(en /* :has(.fake), ) */))`,
			child: &xhtml.Node{
				Type: xhtml.ElementNode,
				Data: "div",
				Attr: []xhtml.Attribute{{Key: "lang", Val: "en-US"}},
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			anchor := &xhtml.Node{Type: xhtml.ElementNode, Data: "section"}
			anchor.AppendChild(tc.child)
			rules := parseCSS(tc.selector+` { color: red; }`, 0)
			if len(rules) != 1 || len(rules[0].selectors) != 1 {
				t.Fatalf("parseCSS(%q) returned %d rules, want one valid selector", tc.selector, len(rules))
			}
			if got := rules[0].selectors[0].matches(anchor); !got {
				t.Errorf("selector %q did not match its intended relative child", tc.selector)
			}
		})
	}
}


// TestCSSFunctionalSelectorListCommentBoundaries verifies comments cannot
// create selector-list branches inside :is(), :where(), or :not().
func TestCSSFunctionalSelectorListCommentBoundaries(t *testing.T) {
	cases := []struct {
		name     string
		selector string
	}{
		{
			name:     "is list ignores comment comma and fake pseudo",
			selector: `section:has(> :is(.fallback /* , #fake :has(.bad) */, #target))`,
		},
		{
			name:     "where list ignores comment comma and fake pseudo",
			selector: `section:has(> :where(.fallback /* , :has(.bad) */, .target))`,
		},
		{
			name:     "not list ignores comment comma and fake pseudo",
			selector: `section:has(> :not(.disabled /* , :has(.bad) */))`,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			anchor := &xhtml.Node{Type: xhtml.ElementNode, Data: "section"}
			child := &xhtml.Node{
				Type: xhtml.ElementNode,
				Data: "div",
				Attr: []xhtml.Attribute{
					{Key: "id", Val: "target"},
					{Key: "class", Val: "target"},
				},
			}
			anchor.AppendChild(child)
			rules := parseCSS(tc.selector+` { color: red; }`, 0)
			if len(rules) != 1 || len(rules[0].selectors) != 1 {
				t.Fatalf("parseCSS(%q) returned %d rules, want one valid selector", tc.selector, len(rules))
			}
			if got := rules[0].selectors[0].matches(anchor); !got {
				t.Errorf("selector %q did not match its intended relative child", tc.selector)
			}
		})
	}
}


// TestCSSFunctionalSelectorSpecificityWithComments verifies comments do not
// alter functional pseudo-class specificity or their matching semantics.
func TestCSSFunctionalSelectorSpecificityWithComments(t *testing.T) {
	cases := []struct {
		name       string
		selector   string
		attrs      []xhtml.Attribute
		want       cssSpecificity
	}{
		{
			name:     "is keeps maximum argument specificity",
			selector: `section:has(> :is(.fallback /* , #fake :has(.bad) */, #target))`,
			attrs:    []xhtml.Attribute{{Key: "id", Val: "target"}},
			want:     cssSpecificity{ids: 1, types: 1},
		},
		{
			name:     "not keeps maximum argument specificity",
			selector: `section:has(> :not(.disabled /* , #fake :has(.bad) */, #other))`,
			attrs:    []xhtml.Attribute{{Key: "class", Val: "target"}},
			want:     cssSpecificity{ids: 1, types: 1},
		},
		{
			name:     "where remains zero specificity",
			selector: `section:has(> :where(.fallback /* , #fake :has(.bad) */, .target))`,
			attrs:    []xhtml.Attribute{{Key: "class", Val: "target"}},
			want:     cssSpecificity{types: 1},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			anchor := &xhtml.Node{Type: xhtml.ElementNode, Data: "section"}
			child := &xhtml.Node{Type: xhtml.ElementNode, Data: "div", Attr: tc.attrs}
			anchor.AppendChild(child)
			rules := parseCSS(tc.selector+` { color: red; }`, 0)
			if len(rules) != 1 || len(rules[0].selectors) != 1 {
				t.Fatalf("parseCSS(%q) returned %d rules, want one valid selector", tc.selector, len(rules))
			}
			if got := rules[0].selectors[0].matches(anchor); !got {
				t.Errorf("selector %q did not match its intended relative child", tc.selector)
			}
			if got := selectorSpecificity(rules[0].selectors[0]); got != tc.want {
				t.Errorf("specificity for %q = %+v, want %+v", tc.selector, got, tc.want)
			}
		})
	}
}


// TestCSSHasCommentForgivingRecovery verifies comment contents cannot split
// relative branches and unterminated comments cannot leave partial selectors.
func TestCSSHasCommentForgivingRecovery(t *testing.T) {
	t.Run("comment delimiters do not suppress valid sibling branch", func(t *testing.T) {
		anchor := &xhtml.Node{Type: xhtml.ElementNode, Data: "section"}
		child := &xhtml.Node{
			Type: xhtml.ElementNode,
			Data: "div",
			Attr: []xhtml.Attribute{{Key: "class", Val: "target"}},
		}
		anchor.AppendChild(child)
		selector := `section:has(> .missing /* , ) :unsupported( */, > .target)`
		rules := parseCSS(selector+` { color: red; }`, 0)
		if len(rules) != 1 || !rules[0].selectors[0].matches(anchor) {
			t.Fatalf("comment contents interfered with the valid relative branch")
		}
	})

	t.Run("unterminated comment rejects containing selector", func(t *testing.T) {
		rules := parseCSS(`section:has(> .target /* unterminated) { color: red; }`, 0)
		if len(rules) != 0 {
			t.Fatalf("unterminated comment produced %d rules, want no valid rule", len(rules))
		}
	})
}


// TestCSSAttributeNamespaceCommentBoundaries verifies comments adjacent to
// namespace separators preserve named, escaped, wildcard, and empty namespaces.
func TestCSSAttributeNamespaceCommentBoundaries(t *testing.T) {
	svg := &xhtml.Node{
		Type: xhtml.ElementNode,
		Data: "use",
		Attr: []xhtml.Attribute{{Namespace: "urn:svg", Key: "href", Val: "#svg"}},
	}
	plain := &xhtml.Node{
		Type: xhtml.ElementNode,
		Data: "use",
		Attr: []xhtml.Attribute{{Key: "href", Val: "#plain"}},
	}
	rules := parseCSS(
		`@namespace svg "urn:svg";`+
			`[svg/* comment */|href] { color: red; }`+
			`[sv\67 /* comment */|href] { color: blue; }`+
			`[*/* comment */|href] { color: green; }`+
			`[/* comment */|href] { color: black; }`,
		0,
	)
	if len(rules) != 4 {
		t.Fatalf("parseCSS returned %d rules, want 4", len(rules))
	}
	for index, tc := range []struct {
		node *xhtml.Node
		want bool
	}{
		{svg, true}, {plain, false},
		{svg, true}, {plain, false},
		{svg, true}, {plain, true},
		{svg, false}, {plain, true},
	} {
		rule := index / 2
		got := rules[rule].selectors[0].matches(tc.node)
		if got != tc.want {
			t.Errorf("rule %d match node namespace %q = %v, want %v", rule, tc.node.Attr[0].Namespace, got, tc.want)
		}
	}
}


// TestCSSFunctionalNamespaceCommentSpecificity verifies comment-bearing
// namespace selectors retain specificity through nested functional pseudos.
func TestCSSFunctionalNamespaceCommentSpecificity(t *testing.T) {
	rules := parseCSS(
		`@namespace svg "urn:svg"; @namespace xlink "urn:xlink";`+
			`svg|use:is([xlink/**/|href]) { color: red; }`+
			`svg|use:where([xlink|/**/href]) { color: blue; }`+
			`svg|use:not([xlink/**/|href]) { color: green; }`+
			`svg|use:nth-child(1 of :is([xlink/**/|href])) { color: black; }`+
			`svg|g:has(> svg|use:is([xlink|/**/href])) { color: purple; }`,
		0,
	)
	if len(rules) != 5 {
		t.Fatalf("parseCSS returned %d rules, want 5", len(rules))
	}
	want := []cssSpecificity{
		{classes: 1, types: 1},
		{types: 1},
		{classes: 1, types: 1},
		{classes: 2, types: 1},
		{classes: 1, types: 2},
	}
	for i, rule := range rules {
		if got := selectorSpecificity(rule.selectors[0]); got != want[i] {
			t.Errorf("specificity for %q = %+v, want %+v", rule.selectors[0].parts, got, want[i])
		}
	}
}


// TestCSSAttributeNamespaceNameNormalizationWithComments verifies comment
// boundaries and escaped local names preserve namespace-specific case rules.
func TestCSSAttributeNamespaceNameNormalizationWithComments(t *testing.T) {
	svg := &xhtml.Node{
		Type: xhtml.ElementNode,
		Data: "use",
		Namespace: "urn:svg",
		Attr: []xhtml.Attribute{{Namespace: "urn:svg", Key: "viewBox", Val: "0 0 10 10"}},
	}
	html := &xhtml.Node{
		Type: xhtml.ElementNode,
		Data: "div",
		Attr: []xhtml.Attribute{{Key: "DATA-STATE", Val: "active"}},
	}
	rules := parseCSS(
		`@namespace svg "urn:svg";`+
			`svg|use[svg/**/|viewBox] { color: red; }`+
			`svg|use[svg/**/|viewbox] { color: blue; }`+
			`svg|use[svg/**/|view\42 ox] { border-color: green; }`+
			`div[data\2d state] { outline-color: purple; }`,
		0,
	)
	if len(rules) != 4 {
		t.Fatalf("parseCSS returned %d rules, want 4", len(rules))
	}
	for index, tc := range []struct {
		node *xhtml.Node
		want bool
	}{
		{svg, true},
		{svg, false},
		{svg, true},
		{html, true},
	} {
		if got := rules[index].selectors[0].matches(tc.node); got != tc.want {
			t.Errorf("rule %d selector %q matched = %v, want %v", index, rules[index].selectors[0].parts, got, tc.want)
		}
	}
}


// TestCSSAttributeValueEscapesAndMatchingFlags verifies CSS string escapes
// decode correctly while comment-like text remains literal under i and s.
func TestCSSAttributeValueEscapesAndMatchingFlags(t *testing.T) {
	cases := []struct {
		name     string
		selector string
		value    string
		want     bool
	}{
		{
			name:     "ascii insensitive escaped plus",
			selector: `section:has(> [data-value="literal /* .x */ A\2b B" i])`,
			value:    "literal /* .x */ a+b",
			want:     true,
		},
		{
			name:     "case sensitive exact escaped plus",
			selector: `section:has(> [data-value="literal /* .x */ A\2b B" s])`,
			value:    "literal /* .x */ A+B",
			want:     true,
		},
		{
			name:     "case sensitive rejects different case",
			selector: `section:has(> [data-value="literal /* .x */ A\2b B" s])`,
			value:    "literal /* .x */ a+b",
			want:     false,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			anchor := &xhtml.Node{Type: xhtml.ElementNode, Data: "section"}
			child := &xhtml.Node{
				Type: xhtml.ElementNode,
				Data: "div",
				Attr: []xhtml.Attribute{{Key: "data-value", Val: tc.value}},
			}
			anchor.AppendChild(child)
			rules := parseCSS(tc.selector+` { color: red; }`, 0)
			if len(rules) != 1 || len(rules[0].selectors) != 1 {
				t.Fatalf("parseCSS(%q) returned %d rules, want one valid selector", tc.selector, len(rules))
			}
			if got := rules[0].selectors[0].matches(anchor); got != tc.want {
				t.Errorf("selector %q match = %v, want %v", tc.selector, got, tc.want)
			}
		})
	}
}


// TestCSSAttributeUnicodeCaseMatching verifies the i flag folds ASCII only
// and preserves non-ASCII distinctions, including escaped Unicode values.
func TestCSSAttributeUnicodeCaseMatching(t *testing.T) {
	cases := []struct {
		name     string
		selector string
		value    string
		want     bool
	}{
		{
			name:     "i folds ascii letters in unicode value",
			selector: `[data-name="ÄBC" i]`,
			value:    "Äbc",
			want:     true,
		},
		{
			name:     "i does not fold non ascii letters",
			selector: `[data-name="äBC" i]`,
			value:    "Äbc",
			want:     false,
		},
		{
			name:     "s remains exact",
			selector: `[data-name="ÄBC" s]`,
			value:    "Äbc",
			want:     false,
		},
		{
			name:     "default remains exact",
			selector: `[data-name="Äbc"]`,
			value:    "Äbc",
			want:     true,
		},
		{
			name:     "escaped unicode string",
			selector: `[data-name="\c4 bc" i]`,
			value:    "Äbc",
			want:     true,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			node := &xhtml.Node{
				Type: xhtml.ElementNode,
				Data: "div",
				Attr: []xhtml.Attribute{{Key: "data-name", Val: tc.value}},
			}
			selectors := parseSelectorList(tc.selector)
			if len(selectors) != 1 {
				t.Fatalf("parseSelectorList(%q) returned %d selectors, want 1", tc.selector, len(selectors))
			}
			if got := selectors[0].matches(node); got != tc.want {
				t.Errorf("selector %q match = %v, want %v", tc.selector, got, tc.want)
			}
		})
	}
}

 
// TestCSSAttributeOperatorsWithUnicodeValues verifies all attribute matching
// operators preserve Unicode distinctions while applying ASCII-only i folding.
func TestCSSAttributeOperatorsWithUnicodeValues(t *testing.T) {
	node := &xhtml.Node{
		Type: xhtml.ElementNode,
		Data: "div",
		Attr: []xhtml.Attribute{
			{Key: "data-tags", Val: "Älpha beta"},
			{Key: "data-lang", Val: "Än-US"},
			{Key: "data-prefix", Val: "Äprefix-value"},
			{Key: "data-suffix", Val: "value-Äsuffix"},
			{Key: "data-substring", Val: "before-Ämiddle-after"},
		},
	}
	cases := []struct {
		selector string
		want     bool
	}{
		{"[data-tags~=\"ÄLPHA\" i]", true},
		{"[data-tags~=\"älpha\" i]", false},
		{"[data-lang|=\"ÄN\" i]", true},
		{"[data-prefix^=\"ÄPRE\" i]", true},
		{"[data-suffix$=\"ÄSUFFIX\" i]", true},
		{"[data-substring*=\"ÄMID\" i]", true},
		{"[data-tags~=\"ÄLPHA\" s]", false},
		{"[data-substring*=\"\" i]", false},
		{"[data-prefix^=\"\" i]", false},
		{"[data-suffix$=\"\" i]", false},
	}
	for _, tc := range cases {
		selectors := parseSelectorList(tc.selector)
		if len(selectors) != 1 {
			t.Fatalf("parseSelectorList(%q) returned %d selectors, want 1", tc.selector, len(selectors))
		}
		if got := selectors[0].matches(node); got != tc.want {
			t.Errorf("selector %q match = %v, want %v", tc.selector, got, tc.want)
		}
	}
}


// TestCSSInvalidAttributeSelectorRecovery verifies malformed attribute
// selectors are rejected without suppressing valid sibling selectors/rules.
func TestCSSInvalidAttributeSelectorRecovery(t *testing.T) {
	for _, selector := range []string{
		`[data-state=]`,
		`[data-state~]`,
		`[data-state="ready" x]`,
		`[data-state="ready" i junk]`,
		`[data-state="ready" bogus]`,
		`[data-state==ready]`,
	} {
		if got := parseSelectorList(selector); len(got) != 0 {
			t.Errorf("parseSelectorList(%q) returned %d selectors, want 0", selector, len(got))
		}
	}

	t.Run("valid top level sibling and later rule survive", func(t *testing.T) {
		rules := parseCSS(
			`[data-state="ready" bogus] { color: red; }`+
					`#target, [data-state="ready" bogus] { color: blue; }`,
			0,
		)
		if len(rules) != 1 || len(rules[0].selectors) != 1 {
			t.Fatalf("parseCSS returned %d rules, want only the later rule with its valid selector", len(rules))
		}
		node := &xhtml.Node{
			Type: xhtml.ElementNode,
			Data: "div",
			Attr: []xhtml.Attribute{{Key: "id", Val: "target"}},
		}
		if !rules[0].selectors[0].matches(node) {
			t.Error("valid sibling selector did not survive malformed attribute selector")
		}
	})

	t.Run("is discards invalid attribute branch", func(t *testing.T) {
		anchor := &xhtml.Node{Type: xhtml.ElementNode, Data: "section"}
		child := &xhtml.Node{
			Type: xhtml.ElementNode,
			Data: "div",
			Attr: []xhtml.Attribute{{Key: "class", Val: "target"}},
		}
		anchor.AppendChild(child)
		rules := parseCSS(`section:has(> :is(.target, [data-state="ready" bogus])) { color: red; }`, 0)
		if len(rules) != 1 || !rules[0].selectors[0].matches(anchor) {
			t.Error(":is() did not preserve its valid selector branch")
		}
	})

	t.Run("not rejects invalid attribute branch", func(t *testing.T) {
		rules := parseCSS(`section:has(> :not(.disabled, [data-state="ready" bogus])) { color: red; }`, 0)
		if len(rules) != 0 {
			t.Errorf(":not() with an invalid branch produced %d rules, want 0", len(rules))
		}
	})
}


// TestCSSHasInvalidAttributeBranchRecovery verifies malformed attribute
// branches are discarded while valid relative siblings and later rules survive.
func TestCSSHasInvalidAttributeBranchRejectsWholeSelector(t *testing.T) {
	rules := parseCSS(
		`section:has(> [data-state="ready" bogus], > .target) { color: red; }`+
				`section:has(> [data-state="ready" bogus]) { color: green; }`+
					`#after { color: blue; }`,
		0,
	)
	if len(rules) != 1 {
		t.Fatalf("parseCSS returned %d rules, want only the following valid rule", len(rules))
	}
	if rules[0].selectors[0].parts[0] != "#after" {
		t.Errorf("following valid rule selector = %q, want #after", rules[0].selectors[0].parts[0])
	}
}


func TestCSSAttributeSelectorRoundTripNormalization(t *testing.T) {
	t.Run("escaped name and quoted value", func(t *testing.T) {
		source := `[data\2d state="literal /* :has(.x) */ A\2b B" i]`
		selectors := parseSelectorList(source)
		if len(selectors) != 1 {
			t.Fatalf("parseSelectorList returned %d selectors, want 1", len(selectors))
		}
		serialized := serializeCSSSelectorList(selectors)
		reparsed := parseSelectorList(serialized)
		if len(reparsed) != 1 {
			t.Fatalf("round-trip parseSelectorList(%q) returned %d selectors, want 1", serialized, len(reparsed))
		}
		node := &xhtml.Node{
			Type: xhtml.ElementNode,
			Data: "div",
			Attr: []xhtml.Attribute{{Key: "data-state", Val: "literal /* :has(.x) */ a+b"}},
		}
		if !selectors[0].matches(node) || !reparsed[0].matches(node) {
			t.Errorf("selector round trip changed attribute matching: %q", serialized)
		}
		if got, want := selectorSpecificity(reparsed[0]), selectorSpecificity(selectors[0]); got != want {
			t.Errorf("round-trip specificity = %+v, want %+v", got, want)
		}
	})

	t.Run("namespaced attribute", func(t *testing.T) {
		const namespace = `@namespace xlink "urn:xlink";`
		source := namespace + `[xlink|href="#shape" s] { color: red; }`
		rules := parseCSS(source, 0)
		if len(rules) != 1 {
			t.Fatalf("parseCSS returned %d rules, want 1", len(rules))
		}
		serialized := serializeCSSSelectorList(rules[0].selectors)
		roundTrip := parseCSS(namespace+serialized+` { color: red; }`, 0)
		if len(roundTrip) != 1 {
			t.Fatalf("round-trip parseCSS(%q) returned %d rules, want 1", serialized, len(roundTrip))
		}
		node := &xhtml.Node{
			Type: xhtml.ElementNode,
			Data: "use",
			Attr: []xhtml.Attribute{{Namespace: "urn:xlink", Key: "href", Val: "#shape"}},
		}
		if !rules[0].selectors[0].matches(node) || !roundTrip[0].selectors[0].matches(node) {
			t.Errorf("namespaced selector round trip changed matching: %q", serialized)
		}
	})
}

 
// TestCSSAttributeOperatorRoundTrip verifies operator and flag semantics
// remain stable after canonical selector serialization and reparsing.
func TestCSSAttributeOperatorRoundTrip(t *testing.T) {
	node := &xhtml.Node{
		Type: xhtml.ElementNode,
		Data: "div",
		Attr: []xhtml.Attribute{
			{Key: "data-tags", Val: "alpha beta"},
			{Key: "data-lang", Val: "en-US"},
			{Key: "data-prefix", Val: "prefix-value"},
			{Key: "data-suffix", Val: "value-suffix"},
			{Key: "data-substring", Val: "a-middle-z"},
			{Key: "data-case", Val: "MiXeD"},
		},
	}
	cases := []struct {
		selector string
		want     bool
	}{
		{"[data-tags~=\"ALPHA\" i]", true},
		{"[data-lang|=\"EN\" i]", true},
		{"[data-prefix^=\"PRE\" i]", true},
		{"[data-suffix$=\"SUFFIX\" i]", true},
		{"[data-substring*=\"MIDDLE\" i]", true},
		{"[data-case=\"MiXeD\" s]", true},
		{"[data-substring*=\"\"]", false},
	}
	for _, tc := range cases {
		selectors := parseSelectorList(tc.selector)
		if len(selectors) != 1 {
			t.Fatalf("parseSelectorList(%q) returned %d selectors, want 1", tc.selector, len(selectors))
		}
		serialized := serializeCSSSelectorList(selectors)
		reparsed := parseSelectorList(serialized)
		if len(reparsed) != 1 {
			t.Fatalf("round-trip parseSelectorList(%q) returned %d selectors, want 1", serialized, len(reparsed))
		}
		if got := selectors[0].matches(node); got != tc.want {
			t.Errorf("original selector %q match = %v, want %v", tc.selector, got, tc.want)
		}
		if got := reparsed[0].matches(node); got != tc.want {
			t.Errorf("round-trip selector %q match = %v, want %v", serialized, got, tc.want)
		}
		if got, want := selectorSpecificity(reparsed[0]), selectorSpecificity(selectors[0]); got != want {
			t.Errorf("round-trip specificity for %q = %+v, want %+v", serialized, got, want)
		}
	}
}


// TestCSSAttributeSelectorSpecificityMatrix verifies all attribute operators,
// flags, and namespace prefixes contribute one class-level component only.
func TestCSSAttributeSelectorSpecificityMatrix(t *testing.T) {
	selectors := []string{
		`[data-state]`,
		`[data-state="ready"]`,
		`[data-state~="ready"]`,
		`[data-state|="en"]`,
		`[data-state^="pre"]`,
		`[data-state$="post"]`,
		`[data-state*="mid"]`,
		`[data-state="ready" i]`,
		`[data-state="ready" s]`,
		`[xlink|href]`,
		`[*|href]`,
		`[|href]`,
	}
	for _, source := range selectors {
		parsed := parseSelectorList(source)
		if len(parsed) != 1 {
			t.Fatalf("parseSelectorList(%q) returned %d selectors, want 1", source, len(parsed))
		}
		want := cssSpecificity{classes: 1}
		if got := selectorSpecificity(parsed[0]); got != want {
			t.Errorf("specificity for %q = %+v, want %+v", source, got, want)
		}
		serialized := serializeCSSSelectorList(parsed)
		reparsed := parseSelectorList(serialized)
		if len(reparsed) != 1 {
			t.Fatalf("round-trip parseSelectorList(%q) returned %d selectors, want 1", serialized, len(reparsed))
		}
		if got := selectorSpecificity(reparsed[0]); got != want {
			t.Errorf("round-trip specificity for %q = %+v, want %+v", serialized, got, want)
		}
	}

	compound := parseSelectorList(`svg|use[xlink|href]`)
	if len(compound) != 1 {
		t.Fatalf("parseSelectorList for namespaced compound returned %d selectors, want 1", len(compound))
	}
	if got, want := selectorSpecificity(compound[0]), (cssSpecificity{classes: 1, types: 1}); got != want {
		t.Errorf("namespaced compound specificity = %+v, want %+v", got, want)
	}
}

func TestCSSNestedAttributeSelectorSpecificity(t *testing.T) {
	cases := []struct {
		name     string
		selector string
		want     cssSpecificity
	}{
		{
			name:     "is uses maximum argument specificity",
			selector: `:is([data-state="ready"], #target)`,
			want:     cssSpecificity{ids: 1},
		},
		{
			name:     "not preserves attribute specificity",
			selector: `:not([data-state="ready"])`,
			want:     cssSpecificity{classes: 1},
		},
		{
			name:     "where zeroes nested attribute specificity",
			selector: `:where([data-state="ready"])`,
			want:     cssSpecificity{},
		},
		{
			name:     "nth-child adds pseudo and attribute specificity",
			selector: `:nth-child(2n of [data-state="ready"])`,
			want:     cssSpecificity{classes: 2},
		},
		{
			name:     "nth-last-child adds pseudo and attribute specificity",
			selector: `:nth-last-child(odd of [data-state="ready"])`,
			want:     cssSpecificity{classes: 2},
		},
		{
			name:     "has preserves relative attribute specificity",
			selector: `:has(> [data-state="ready"])`,
			want:     cssSpecificity{classes: 1},
		},
		{
			name:     "has preserves namespaced attribute specificity",
			selector: `section:has(> [xlink|href])`,
			want:     cssSpecificity{classes: 1, types: 1},
		},
		{
			name:     "nested is inside has uses maximum attribute branch",
			selector: `section:has(> :is([data-state="ready"], [xlink|href]))`,
			want:     cssSpecificity{classes: 1, types: 1},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rules := parseCSS(tc.selector+` { color: red; }`, 0)
			if len(rules) != 1 || len(rules[0].selectors) != 1 {
				t.Fatalf("parseCSS(%q) returned %d rules; want one valid selector", tc.selector, len(rules))
			}
			if got := selectorSpecificity(rules[0].selectors[0]); got != tc.want {
				t.Errorf("specificity for %q = %+v, want %+v", tc.selector, got, tc.want)
			}
		})
	}
}


// TestCSSNestedAttributeSpecificity verifies attribute specificity composes
// through functional pseudo-classes, nth-child filters, and :has() branches.
func TestCSSNestedAttributeSpecificity(t *testing.T) {
	cases := []struct {
		name     string
		selector string
		childTag string
		attrs    []xhtml.Attribute
		want     cssSpecificity
	}{
		{
			name:     "is uses maximum argument specificity",
			selector: `section:has(> :is([data-state="ready"], #target))`,
			childTag: "div",
			attrs:    []xhtml.Attribute{{Key: "data-state", Val: "ready"}},
			want:     cssSpecificity{ids: 1, types: 1},
		},
		{
			name:     "not uses maximum argument specificity",
			selector: `section:has(> :not([data-state="missing"], .disabled))`,
			childTag: "div",
			attrs:    []xhtml.Attribute{{Key: "data-state", Val: "ready"}},
			want:     cssSpecificity{classes: 1, types: 1},
		},
		{
			name:     "where zeroes nested attribute specificity",
			selector: `section:has(> :where([data-state="ready"], #target))`,
			childTag: "div",
			attrs:    []xhtml.Attribute{{Key: "data-state", Val: "ready"}},
			want:     cssSpecificity{types: 1},
		},
		{
			name:     "nth child adds filter specificity",
			selector: `section:has(> li:nth-child(1 of [data-state="ready"]))`,
			childTag: "li",
			attrs:    []xhtml.Attribute{{Key: "data-state", Val: "ready"}},
			want:     cssSpecificity{classes: 2, types: 2},
		},
		{
			name:     "nth last child adds filter specificity",
			selector: `section:has(> li:nth-last-child(1 of [data-state="ready"]))`,
			childTag: "li",
			attrs:    []xhtml.Attribute{{Key: "data-state", Val: "ready"}},
			want:     cssSpecificity{classes: 2, types: 2},
		},
		{
			name:     "has uses relative attribute specificity",
			selector: `section:has(> [data-state="ready"])`,
			childTag: "div",
			attrs:    []xhtml.Attribute{{Key: "data-state", Val: "ready"}},
			want:     cssSpecificity{classes: 1, types: 1},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			anchor := &xhtml.Node{Type: xhtml.ElementNode, Data: "section"}
			child := &xhtml.Node{Type: xhtml.ElementNode, Data: tc.childTag, Attr: tc.attrs}
			anchor.AppendChild(child)
			rules := parseCSS(tc.selector+` { color: red; }`, 0)
			if len(rules) != 1 || len(rules[0].selectors) != 1 {
				t.Fatalf("parseCSS(%q) returned %d rules, want one valid selector", tc.selector, len(rules))
			}
			if !rules[0].selectors[0].matches(anchor) {
				t.Errorf("selector %q did not match its intended child", tc.selector)
			}
			if got := selectorSpecificity(rules[0].selectors[0]); got != tc.want {
				t.Errorf("specificity for %q = %+v, want %+v", tc.selector, got, tc.want)
			}
		})
	}
}


// TestCSSNestedAttributeSelectorSpecificityRoundTrip verifies nested
// attribute-selector specificity and matching survive canonical serialization.
func TestCSSNestedAttributeSelectorSpecificityRoundTrip(t *testing.T) {
	parent := &xhtml.Node{
		Type: xhtml.ElementNode,
		Data: "section",
		Attr: []xhtml.Attribute{{Key: "data-state", Val: "ready"}},
	}
	child := &xhtml.Node{
		Type: xhtml.ElementNode,
		Data: "div",
		Attr: []xhtml.Attribute{{Key: "data-state", Val: "ready"}},
	}
	parent.AppendChild(child)

	cases := []struct {
		name     string
		selector string
		node     *xhtml.Node
		want     cssSpecificity
		wantMatch bool
	}{
		{
			name:      "is maximum argument",
			selector:  `:is([data-state="ready"], #target)`,
			node:      parent,
			want:      cssSpecificity{ids: 1},
			wantMatch: true,
		},
		{
			name:      "not attribute argument",
			selector:  `:not([data-state="blocked"])`,
			node:      parent,
			want:      cssSpecificity{classes: 1},
			wantMatch: true,
		},
		{
			name:      "where zeroes attribute argument",
			selector:  `:where([data-state="ready"])`,
			node:      parent,
			want:      cssSpecificity{},
			wantMatch: true,
		},
		{
			name:      "nth child of attribute filter",
			selector:  `:nth-child(1 of [data-state="ready"])`,
			node:      child,
			want:      cssSpecificity{classes: 2},
			wantMatch: true,
		},
		{
			name:      "has relative attribute",
			selector:  `:has(> [data-state="ready"])`,
			node:      parent,
			want:      cssSpecificity{classes: 1},
			wantMatch: true,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			original := parseSelectorList(tc.selector)
			if len(original) != 1 {
				t.Fatalf("parseSelectorList(%q) returned %d selectors, want 1", tc.selector, len(original))
			}
			serialized := serializeCSSSelectorList(original)
			reparsed := parseSelectorList(serialized)
			if len(reparsed) != 1 {
				t.Fatalf("parseSelectorList(%q) returned %d selectors, want 1", serialized, len(reparsed))
			}
			if got := selectorSpecificity(original[0]); got != tc.want {
				t.Errorf("original specificity for %q = %+v, want %+v", tc.selector, got, tc.want)
			}
			if got := selectorSpecificity(reparsed[0]); got != tc.want {
				t.Errorf("round-trip specificity for %q = %+v, want %+v", serialized, got, tc.want)
			}
			if got := original[0].matches(tc.node); got != tc.wantMatch {
				t.Errorf("original selector %q match = %v, want %v", tc.selector, got, tc.wantMatch)
			}
			if got := reparsed[0].matches(tc.node); got != tc.wantMatch {
				t.Errorf("round-trip selector %q match = %v, want %v", serialized, got, tc.wantMatch)
			}
		})
	}
}


// TestCSSCompoundAttributeSelectorSpecificity verifies attribute specificity
// adds exactly one class component to other compound-selector components.
func TestCSSCompoundAttributeSelectorSpecificity(t *testing.T) {
	cases := []struct {
		selector string
		want     cssSpecificity
	}{
		{selector: `section[data-state]`, want: cssSpecificity{classes: 1, types: 1}},
		{selector: `section.notice[data-state="ready"]`, want: cssSpecificity{classes: 2, types: 1}},
		{selector: `#target[data-state]`, want: cssSpecificity{ids: 1, classes: 1}},
		{selector: `svg|use[xlink|href]`, want: cssSpecificity{classes: 1, types: 1}},
		{selector: `[data\2d state]`, want: cssSpecificity{classes: 1}},
		{selector: `[data-state="ready" i]`, want: cssSpecificity{classes: 1}},
		{selector: `[data-state="ready" s]`, want: cssSpecificity{classes: 1}},
	}

	for _, tc := range cases {
		parsed := parseSelectorList(tc.selector)
		if len(parsed) != 1 {
			t.Fatalf("parseSelectorList(%q) returned %d selectors, want 1", tc.selector, len(parsed))
		}
		if got := selectorSpecificity(parsed[0]); got != tc.want {
			t.Errorf("specificity for %q = %+v, want %+v", tc.selector, got, tc.want)
		}
	}
}


// TestCSSCompoundAttributeSpecificity verifies attribute specificity adds
// exactly once alongside IDs, classes, and type selectors.
func TestCSSCompoundAttributeSpecificity(t *testing.T) {
	cases := []struct {
		selector string
		want     cssSpecificity
	}{
		{
			selector: `article#main.feature[data-state="ready"]`,
			want:     cssSpecificity{ids: 1, classes: 2, types: 1},
		},
		{
			selector: `div#main.card[data\2d state="ready" i]`,
			want:     cssSpecificity{ids: 1, classes: 2, types: 1},
		},
		{
			selector: `svg|use#target.active[xlink|href]`,
			want:     cssSpecificity{ids: 1, classes: 2, types: 1},
		},
		{
			selector: `[data-state="ready" i]`,
			want:     cssSpecificity{classes: 1},
		},
	}
	for _, tc := range cases {
		selectors := parseSelectorList(tc.selector)
		if len(selectors) != 1 {
			t.Fatalf("parseSelectorList(%q) returned %d selectors, want 1", tc.selector, len(selectors))
		}
		if got := selectorSpecificity(selectors[0]); got != tc.want {
			t.Errorf("specificity for %q = %+v, want %+v", tc.selector, got, tc.want)
		}
	}
}


func TestCSSAttributeSpecificityCascadeAndSourceOrder(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><head><style>
		#target { color: blue; }
		.item[data-state="ready"] { color: red; }
		div { background-color: blue; }
		[data-state="ready"] { background-color: red; }
		[data-state="ready"] { border-color: red; }
		[data-role="target"] { border-color: blue; }
		[data-state="READY" i] { outline-color: red; }
		[data-role="target"] { outline-color: blue; }
	</style></head><body>
		<div id="target" class="item" data-state="ready" data-role="target">content</div>
	</body></html>`))
	if err != nil {
		t.Fatal(err)
	}
	style, err := doc.ComputedStyle("#target")
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		property string
		want     string
		reason   string
	}{
		{property: "color", want: "blue", reason: "ID specificity must beat a later class-plus-attribute selector"},
		{property: "background-color", want: "red", reason: "attribute specificity must beat a type selector"},
		{property: "border-color", want: "blue", reason: "equal attribute specificity must fall back to later source order"},
		{property: "outline-color", want: "blue", reason: "the i flag must not change attribute specificity or source-order tie-breaking"},
	}
	for _, tc := range cases {
		if got, _ := style.Get(tc.property); got != tc.want {
			t.Errorf("%s: %s = %q, want %q", tc.reason, tc.property, got, tc.want)
		}
	}
}


func TestCSSAttributeSpecificityDoesNotOverrideImportance(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><head><style>
		#target { text-decoration-color: blue; }
		[data-state="READY" i] { text-decoration-color: red !important; }
	</style></head><body>
		<div id="target" data-state="ready">content</div>
	</body></html>`))
	if err != nil {
		t.Fatal(err)
	}
	style, err := doc.ComputedStyle("#target")
	if err != nil {
		t.Fatal(err)
	}
	if got, _ := style.Get("text-decoration-color"); got != "red" {
		t.Errorf("important attribute declaration must beat a normal ID declaration; got %q, want red", got)
	}
}


// TestCSSAttributeSpecificityCascadeOrdering verifies ID > attribute > type,
// equal-specificity source order, and importance precedence independently.
func TestCSSAttributeSpecificityCascadeOrdering(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><head><style>
		#target { color: red; }
		[data-state="active"] { color: blue; }
		div { background-color: red; }
		[data-state="active"] { background-color: blue; }
		[data-state="active"] { border-color: red; }
		[data-state="ACTIVE" i] { border-color: blue; }
		#target { outline-color: red; }
		[data-state="active"] { outline-color: blue !important; }
		#target { font-weight: bold !important; }
		[data-state="active"] { font-weight: normal !important; }
	</style></head><body><div id="target" data-state="active"></div></body></html>`))
	if err != nil {
		t.Fatal(err)
	}
	style, err := doc.ComputedStyle("#target")
	if err != nil {
		t.Fatal(err)
	}
	for property, want := range map[string]string{
		"color": "red",
		"background-color": "blue",
		"border-color": "blue",
		"outline-color": "blue",
		"font-weight": "bold",
	} {
		if got, ok := style.Get(property); !ok || got != want {
			t.Errorf("%s = %q (present %v), want %q", property, got, ok, want)
		}
	}
}


// TestCSSFunctionalAttributeSpecificityCascade verifies :is(), :not(),
// :where(), and :has() attribute specificity participates in cascade ordering.
func TestCSSFunctionalAttributeSpecificityCascade(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><head><style>
		.target { color: blue; }
		:is([data-state="active"], #not-present) { color: red; }
		div { background-color: red; }
		:where(#target, [data-state="active"]) { background-color: blue; }
		.target { border-color: red; }
		:not([data-state="missing"], .disabled) { border-color: blue; }
		section { outline-color: red; }
		section:has(> [data-state="active"]) { outline-color: blue; }
	</style></head><body>
		<div id="target" class="target" data-state="active"></div>
		<section id="parent"><span data-state="active"></span></section>
	</body></html>`))
	if err != nil {
		t.Fatal(err)
	}
	style, err := doc.ComputedStyle("#target")
	if err != nil {
		t.Fatal(err)
	}
	for property, want := range map[string]string{
		"color": "red",
		"background-color": "red",
		"border-color": "blue",
	} {
		if got, ok := style.Get(property); !ok || got != want {
			t.Errorf("target %s = %q (present %v), want %q", property, got, ok, want)
		}
	}
	parentStyle, err := doc.ComputedStyle("#parent")
	if err != nil {
		t.Fatal(err)
	}
	if got, ok := parentStyle.Get("outline-color"); !ok || got != "blue" {
		t.Errorf("parent outline-color = %q (present %v), want blue", got, ok)
	}
}


// TestCSSAttributeNamespaceAndEscapedNameMatching verifies namespace prefixes
// and escaped attribute names resolve consistently during selector matching.
func TestCSSAttributeNamespaceAndEscapedNameMatching(t *testing.T) {
	const xlinkURI = "http://www.w3.org/1999/xlink"
	const xmlURI = "http://www.w3.org/XML/1998/namespace"

	html := &xhtml.Node{
		Type: xhtml.ElementNode,
		Data: "div",
		Attr: []xhtml.Attribute{
			{Key: "DATA-STATE", Val: "ready"},
			{Key: "data-role", Val: "main"},
			{Key: "href", Val: "#local"},
		},
	}
	svg := &xhtml.Node{
		Type:      xhtml.ElementNode,
		Data:      "use",
		Namespace: "http://www.w3.org/2000/svg",
		Attr: []xhtml.Attribute{
			{Namespace: xlinkURI, Key: "href", Val: "#icon"},
			{Namespace: xmlURI, Key: "lang", Val: "en"},
			{Key: "href", Val: "#plain"},
		},
	}
	namespaces := map[string]string{
		"link": xlinkURI,
		"xml":  xmlURI,
	}

	cases := []struct {
		name      string
		node      *xhtml.Node
		selector  string
		namespaces map[string]string
		want      bool
	}{
		{name: "escaped hyphenated HTML attribute", node: html, selector: `[data\2d state="ready"]`, want: true},
		{name: "HTML attribute name is ASCII case insensitive", node: html, selector: `[data-state="ready"]`, want: true},
		{name: "unprefixed attribute matches no namespace only", node: svg, selector: `[href="#plain"]`, want: true},
		{name: "unprefixed attribute does not match namespaced attribute", node: svg, selector: `[href="#icon"]`, want: false},
		{name: "named namespace alias", node: svg, selector: `[link|href="#icon"]`, namespaces: namespaces, want: true},
		{name: "built in XML namespace", node: svg, selector: `[xml|lang="en"]`, namespaces: namespaces, want: true},
		{name: "wildcard namespace matches namespaced attribute", node: svg, selector: `[*|href="#icon"]`, want: true},
		{name: "wildcard namespace matches no namespace attribute", node: svg, selector: `[*|href="#plain"]`, want: true},
		{name: "empty namespace excludes namespaced attribute", node: svg, selector: `[|href="#icon"]`, want: false},
		{name: "empty namespace matches unqualified attribute", node: svg, selector: `[|href="#plain"]`, want: true},
		{name: "unknown namespace prefix does not match", node: svg, selector: `[missing|href]`, namespaces: namespaces, want: false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := matchesCSSAttributeSelectorWithNamespaces(tc.node, tc.selector[1:len(tc.selector)-1], tc.namespaces); got != tc.want {
				t.Errorf("matchesCSSAttributeSelectorWithNamespaces(%q) = %v, want %v", tc.selector, got, tc.want)
			}
		})
	}
}


// TestCSSNamespacedAttributeCascade verifies namespaced and escaped attribute
// selectors retain matching and specificity in the cascade.
func TestCSSNamespacedAttributeCascade(t *testing.T) {
	node := &xhtml.Node{
		Type: xhtml.ElementNode,
		Data: "use",
		Namespace: "urn:svg",
		Attr: []xhtml.Attribute{
			{Key: "id", Val: "target"},
			{Namespace: "urn:svg", Key: "viewBox", Val: "0 0 10 10"},
		},
	}
	rules := parseCSS(`@namespace svg "urn:svg";`+
		`svg|use { color: green; }`+
		`svg|use[svg|viewBox] { color: blue; }`+
		`#target { background-color: green; }`+
		`svg|use[svg|viewBox] { background-color: blue; }`+
		`svg|use[svg|view\42 ox] { border-color: purple; }`+
		`svg|use[svg|viewbox] { outline-color: red; }`, 0)
	if len(rules) != 6 {
		t.Fatalf("parseCSS returned %d rules, want 6", len(rules))
	}
	if !rules[1].selectors[0].matches(node) || rules[5].selectors[0].matches(node) {
		t.Fatal("namespaced attribute matching or foreign-content case sensitivity is incorrect")
	}
	style := computeNodeStyle(node, rules)
	for property, want := range map[string]string{
		"color": "blue",
		"background-color": "green",
		"border-color": "purple",
	} {
		if got := style[property]; got != want {
			t.Errorf("%s = %q, want %q", property, got, want)
		}
	}
	if _, ok := style["outline-color"]; ok {
		t.Error("case-mismatched foreign-content attribute selector unexpectedly matched")
	}
}


// TestCSSAttributeCaseCascadeAcrossNamespaces verifies HTML attribute names
// match case-insensitively while SVG/MathML names remain case-sensitive.
func TestCSSAttributeCaseCascadeAcrossNamespaces(t *testing.T) {
	html := &xhtml.Node{
		Type: xhtml.ElementNode,
		Data: "div",
		Attr: []xhtml.Attribute{{Key: "DATA-STATE", Val: "active"}},
	}
	svg := &xhtml.Node{
		Type: xhtml.ElementNode,
		Data: "svg",
		Namespace: "svg",
		Attr: []xhtml.Attribute{{Key: "viewBox", Val: "0 0 10 10"}},
	}
	math := &xhtml.Node{
		Type: xhtml.ElementNode,
		Data: "mi",
		Namespace: "math",
		Attr: []xhtml.Attribute{{Key: "definitionURL", Val: "urn:example"}},
	}
	rules := parseCSS(
		`[data-state] { color: red; }`+
			`[DATA-STATE] { color: blue; }`+
			`[viewBox] { background-color: red; }`+
			`[viewbox] { background-color: blue; }`+
			`[definitionURL] { border-color: green; }`+
			`[definitionurl] { border-color: purple; }`,
		0,
	)
	if len(rules) != 6 {
		t.Fatalf("parseCSS returned %d rules, want 6", len(rules))
	}
	if !rules[0].selectors[0].matches(html) || !rules[1].selectors[0].matches(html) {
		t.Error("HTML attribute selectors did not match case-insensitively")
	}
	if !rules[2].selectors[0].matches(svg) || rules[3].selectors[0].matches(svg) {
		t.Error("SVG attribute selectors did not preserve case sensitivity")
	}
	if !rules[4].selectors[0].matches(math) || rules[5].selectors[0].matches(math) {
		t.Error("MathML attribute selectors did not preserve case sensitivity")
	}
	if got := computeNodeStyle(html, rules)["color"]; got != "blue" {
		t.Errorf("HTML equal-specificity source order color = %q, want blue", got)
	}
	if got := computeNodeStyle(svg, rules)["background-color"]; got != "red" {
		t.Errorf("SVG case-sensitive cascade background-color = %q, want red", got)
	}
	if got := computeNodeStyle(math, rules)["border-color"]; got != "green" {
		t.Errorf("MathML case-sensitive cascade border-color = %q, want green", got)
	}
}


// TestCSSHTMLAndForeignAttributeCaseCascade verifies HTML attribute names
// match ASCII-case-insensitively while SVG/MathML attribute names remain
// case-sensitive during computed-style cascade evaluation.
func TestCSSHTMLAndForeignAttributeCaseCascade(t *testing.T) {
	htmlNode := &xhtml.Node{
		Type: xhtml.ElementNode,
		Data: "div",
		Attr: []xhtml.Attribute{
			{Key: "id", Val: "html-target"},
			{Key: "DATA-STATE", Val: "ready"},
		},
	}
	svgNode := &xhtml.Node{
		Type:      xhtml.ElementNode,
		Data:      "svg",
		Namespace: "svg",
		Attr: []xhtml.Attribute{
			{Key: "id", Val: "svg-target"},
			{Key: "viewBox", Val: "0 0 10 10"},
		},
	}
	mathNode := &xhtml.Node{
		Type:      xhtml.ElementNode,
		Data:      "mi",
		Namespace: "math",
		Attr: []xhtml.Attribute{
			{Key: "id", Val: "math-target"},
			{Key: "mathvariant", Val: "italic"},
		},
	}

	rules := parseCSS(`
		[data-state] { color: red; }
		[DATA-STATE] { background-color: green; }
		#html-target { color: blue; }
		[viewBox] { fill: green; }
		[viewbox] { stroke: red; }
		[mathvariant] { font-style: italic; }
		[MATHVARIANT] { font-weight: bold; }
	`, 0)

	htmlStyle := computeNodeStyle(htmlNode, rules)
	if got := htmlStyle["color"]; got != "blue" {
		t.Errorf("HTML color = %q, want blue (ID rule should beat case-insensitive attribute rule)", got)
	}
	if got := htmlStyle["background-color"]; got != "green" {
		t.Errorf("HTML background-color = %q, want green (uppercase selector should match uppercase HTML attribute)", got)
	}

	svgStyle := computeNodeStyle(svgNode, rules)
	if got := svgStyle["fill"]; got != "green" {
		t.Errorf("SVG fill = %q, want green (case-exact viewBox selector should match)", got)
	}
	if _, ok := svgStyle["stroke"]; ok {
		t.Error("SVG lowercase viewbox selector unexpectedly matched case-sensitive viewBox")
	}

	mathStyle := computeNodeStyle(mathNode, rules)
	if got := mathStyle["font-style"]; got != "italic" {
		t.Errorf("MathML font-style = %q, want italic", got)
	}
	if got := mathStyle["font-weight"]; got == "bold" {
		t.Error("MathML uppercase MATHVARIANT selector unexpectedly matched lowercase mathvariant")
	}
}


// TestCSSWildcardAndEmptyAttributeNamespaceCascade verifies wildcard,
// empty, and named namespaces match the correct attributes and cascade.
func TestCSSWildcardAndEmptyAttributeNamespaceCascade(t *testing.T) {
	node := &xhtml.Node{
		Type: xhtml.ElementNode,
		Data: "use",
		Attr: []xhtml.Attribute{
			{Namespace: "urn:xlink", Key: "href", Val: "#linked"},
			{Namespace: "urn:custom", Key: "href", Val: "#custom"},
			{Key: "href", Val: "#plain"},
		},
	}
	namespacedOnly := &xhtml.Node{
		Type: xhtml.ElementNode,
		Data: "use",
		Attr: []xhtml.Attribute{
			{Namespace: "urn:xlink", Key: "href", Val: "#linked"},
			{Namespace: "urn:custom", Key: "href", Val: "#custom"},
		},
	}
	rules := parseCSS(
		`@namespace xlink "urn:xlink"; @namespace custom "urn:custom";`+
			`[*|href] { color: red; }`+
			`[|href] { background-color: blue; }`+
			`[xlink|href] { border-color: red; }`+
			`[custom|href] { border-color: blue; }`+
			`[href] { outline-color: purple; }`,
		0,
	)
	if len(rules) != 5 {
		t.Fatalf("parseCSS returned %d rules, want 5", len(rules))
	}
	for _, rule := range rules {
		if !rule.selectors[0].matches(node) {
			t.Errorf("selector %q did not match node containing all three href attributes", rule.selectors[0].parts)
		}
		if got := selectorSpecificity(rule.selectors[0]); got != (cssSpecificity{classes: 1}) {
			t.Errorf("specificity for %q = %+v, want one class component", rule.selectors[0].parts, got)
		}
	}
	if !rules[0].selectors[0].matches(namespacedOnly) {
		t.Error("wildcard namespace selector did not match namespaced attributes")
	}
	if rules[1].selectors[0].matches(namespacedOnly) || rules[4].selectors[0].matches(namespacedOnly) {
		t.Error("empty/unprefixed namespace selector matched a namespaced-only node")
	}
	style := computeNodeStyle(node, rules)
	for property, want := range map[string]string{
		"color": "red",
		"background-color": "blue",
		"border-color": "blue",
		"outline-color": "purple",
	} {
		if got := style[property]; got != want {
			t.Errorf("%s = %q, want %q", property, got, want)
		}
	}
}


func TestCSSNamespacedAttributeValueOperators(t *testing.T) {
	node := &xhtml.Node{
		Type: xhtml.ElementNode,
		Data: "use",
		Attr: []xhtml.Attribute{
			{Key: "data", Val: "plain-only"},
			{Namespace: "urn:xlink", Key: "data", Val: "linked-item token"},
			{Namespace: "urn:custom", Key: "data", Val: "custom-value"},
		},
	}
	rules := parseCSS(
		`@namespace xlink "urn:xlink"; @namespace custom "urn:custom";`+
			`[xlink|data="linked-item token"] { color: red; }`+
			`[xlink|data~="token"] { background-color: red; }`+
			`[xlink|data|="linked"] { border-color: red; }`+
			`[xlink|data^="linked"] { outline-color: red; }`+
			`[xlink|data$="token"] { text-decoration-color: red; }`+
			`[xlink|data*="ked-i"] { text-decoration-line: underline; }`+
			`[*|data~="token"] { font-style: italic; }`+
			`[|data="plain-only"] { font-weight: bold; }`+
			`[xlink|data="plain-only"] { opacity: 0; }`+
			`[custom|data="linked-item token"] { visibility: hidden; }`,
		0,
	)
	if len(rules) != 10 {
		t.Fatalf("parseCSS returned %d rules, want 10", len(rules))
	}
	for i := 0; i < 8; i++ {
		if !rules[i].selectors[0].matches(node) {
			t.Errorf("selector %q did not match the intended attribute", rules[i].selectors[0].parts)
		}
	}
	for _, i := range []int{8, 9} {
		if rules[i].selectors[0].matches(node) {
			t.Errorf("selector %q unexpectedly matched an attribute in another namespace", rules[i].selectors[0].parts)
		}
	}
	style := computeNodeStyle(node, rules)
	for property, want := range map[string]string{
		"color":                  "red",
		"background-color":       "red",
		"border-color":            "red",
		"outline-color":           "red",
		"text-decoration-color":   "red",
		"text-decoration-line":    "underline",
		"font-style":              "italic",
		"font-weight":             "bold",
	} {
		if got := style[property]; got != want {
			t.Errorf("%s = %q, want %q", property, got, want)
		}
	}
}


// TestCSSNamespacedAttributeOperators verifies attribute operators inspect
// only the namespace selected by named, wildcard, or empty namespace prefixes.
func TestCSSNamespacedAttributeOperators(t *testing.T) {
	node := &xhtml.Node{
		Type: xhtml.ElementNode,
		Data: "use",
		Attr: []xhtml.Attribute{
			{Namespace: "urn:xlink", Key: "href", Val: "shape linked"},
			{Namespace: "urn:custom", Key: "href", Val: "urn-example"},
			{Key: "href", Val: "plain value"},
		},
	}
	source := `@namespace xlink "urn:xlink"; @namespace custom "urn:custom";` +
		`[xlink|href="shape linked"] { color: red; }` +
		`[xlink|href~="linked"] { background-color: red; }` +
		`[custom|href|="urn"] { border-color: red; }` +
		`[xlink|href^="shape"] { outline-color: red; }` +
		`[custom|href$="example"] { text-decoration-color: red; }` +
		`[xlink|href*="ape li"] { font-weight: bold; }` +
		`[*|href="plain value"] { display: block; }` +
		`[|href="plain value"] { visibility: visible; }` +
		`[xlink|href="plain value"] { opacity: 0; }` +
		`[custom|href="shape linked"] { z-index: 1; }`
	rules := parseCSS(source, 0)
	if len(rules) != 10 {
		t.Fatalf("parseCSS returned %d rules, want 10", len(rules))
	}
	want := []bool{true, true, true, true, true, true, true, true, false, false}
	for i, rule := range rules {
		if got := rule.selectors[0].matches(node); got != want[i] {
			t.Errorf("selector %q match = %v, want %v", rule.selectors[0].parts, got, want[i])
		}
		if got := selectorSpecificity(rule.selectors[0]); got != (cssSpecificity{classes: 1}) {
			t.Errorf("specificity for %q = %+v, want one class component", rule.selectors[0].parts, got)
		}
	}
}


func TestCSSAttributeValueFlagsWithNamespaces(t *testing.T) {
	svgNode := &xhtml.Node{
		Type: xhtml.ElementNode, Data: "use", Namespace: "urn:svg",
		Attr: []xhtml.Attribute{
			{Namespace: "urn:xlink", Key: "eq", Val: "MiXeD"},
			{Namespace: "urn:xlink", Key: "tokens", Val: "Alpha BeTa"},
			{Namespace: "urn:xlink", Key: "lang", Val: "EN-us"},
			{Namespace: "urn:xlink", Key: "prefix", Val: "PreFixValue"},
			{Namespace: "urn:xlink", Key: "suffix", Val: "ValueSuffix"},
			{Namespace: "urn:xlink", Key: "contains", Val: "MidNeedleEnd"},
		},
	}
	htmlNode := &xhtml.Node{
		Type: xhtml.ElementNode, Data: "div",
		Attr: []xhtml.Attribute{{Key: "DATA-STATE", Val: "MiXeD"}},
	}
	mathNode := &xhtml.Node{
		Type: xhtml.ElementNode, Data: "mi", Namespace: "urn:math",
		Attr: []xhtml.Attribute{{Key: "CaseName", Val: "MiXeD"}},
	}
	rules := parseCSS(
		`@namespace xlink "urn:xlink";`+
			`[xlink|eq="mixed" i] { color: red; }`+
			`[xlink|eq="mixed" s] { color: blue; }`+
			`[xlink|tokens~="beta" i] { background-color: red; }`+
			`[xlink|tokens~="beta" s] { background-color: blue; }`+
			`[xlink|lang|="en" i] { border-color: red; }`+
			`[xlink|lang|="en" s] { border-color: blue; }`+
			`[xlink|prefix^="prefix" i] { outline-color: red; }`+
			`[xlink|prefix^="prefix" s] { outline-color: blue; }`+
			`[xlink|suffix$="suffix" i] { text-decoration-color: red; }`+
			`[xlink|suffix$="suffix" s] { text-decoration-color: blue; }`+
			`[xlink|contains*="needle" i] { column-rule-color: red; }`+
			`[xlink|contains*="needle" s] { column-rule-color: blue; }`+
			`[*|eq="mixed" i] { opacity: 0.5; }`+
			`[|eq="mixed" i] { visibility: hidden; }`+
			`[data-state="mixed" i] { font-style: italic; }`+
			`[data-state="mixed" s] { font-weight: bold; }`+
			`[CaseName="mixed" i] { letter-spacing: 1px; }`+
			`[casename="mixed" i] { word-spacing: 1px; }`,
		0,
	)
	if len(rules) != 18 {
		t.Fatalf("parseCSS returned %d rules, want 18", len(rules))
	}
	for i := 0; i < 6; i++ {
		if !rules[i*2].selectors[0].matches(svgNode) {
			t.Errorf("case-insensitive selector %q did not match SVG attribute value", rules[i*2].selectors[0].parts)
		}
		if rules[i*2+1].selectors[0].matches(svgNode) {
			t.Errorf("case-sensitive selector %q unexpectedly matched mixed-case SVG value", rules[i*2+1].selectors[0].parts)
		}
	}
	if !rules[12].selectors[0].matches(svgNode) || rules[13].selectors[0].matches(svgNode) {
		t.Error("wildcard/empty namespace matching was affected by value flags")
	}
	if !rules[14].selectors[0].matches(htmlNode) || rules[15].selectors[0].matches(htmlNode) {
		t.Error("HTML attribute-name case handling and value flags did not remain independent")
	}
	if !rules[16].selectors[0].matches(mathNode) || rules[17].selectors[0].matches(mathNode) {
		t.Error("MathML attribute-name case sensitivity and value flags did not remain independent")
	}
	style := computeNodeStyle(svgNode, rules)
	for property, want := range map[string]string{
		"color": "red",
		"background-color": "red",
		"border-color": "red",
		"outline-color": "red",
		"text-decoration-color": "red",
		"column-rule-color": "red",
		"opacity": "0.5",
	} {
		if got := style[property]; got != want {
			t.Errorf("%s = %q, want %q", property, got, want)
		}
	}
}


// TestCSSPrefixedAttributeNamespaceDistinguishesLiteralColon verifies XML
// namespace-qualified attributes remain distinct from unqualified colon names.
func TestCSSPrefixedAttributeNamespaceDistinguishesLiteralColon(t *testing.T) {
	node := &xhtml.Node{
		Type: xhtml.ElementNode,
		Data: "p",
		Attr: []xhtml.Attribute{
			{Namespace: "xml", Key: "lang", Val: "en-US"},
			{Key: "xml:lang", Val: "fr"},
		},
	}
	rules := parseCSS(
		`@namespace xml "http://www.w3.org/XML/1998/namespace";`+
			`[xml|lang="en-US"] { color: red; }`+
			`[xml|lang="fr"] { background-color: red; }`+
			`[xml\:lang="fr"] { border-color: blue; }`+
			`[xml\:lang="en-US"] { outline-color: blue; }`,
		0,
	)
	if len(rules) != 4 {
		t.Fatalf("parseCSS returned %d rules, want 4", len(rules))
	}
	want := []bool{true, false, true, false}
	for i, rule := range rules {
		if got := rule.selectors[0].matches(node); got != want[i] {
			t.Errorf("selector %q match = %v, want %v", rule.selectors[0].parts, got, want[i])
		}
	}
}


func TestCSSPrefixedXMLAttributesAndLiteralColons(t *testing.T) {
	const xmlURI = "http://www.w3.org/XML/1998/namespace"
	xmlNode := &xhtml.Node{
		Type: xhtml.ElementNode, Data: "p",
		Attr: []xhtml.Attribute{
			{Namespace: xmlURI, Key: "lang", Val: "en"},
			{Namespace: xmlURI, Key: "space", Val: "preserve"},
		},
	}
	xmlAliasNode := &xhtml.Node{
		Type: xhtml.ElementNode, Data: "p",
		Attr: []xhtml.Attribute{{Namespace: "xml", Key: "lang", Val: "fr"}},
	}
	literalNode := &xhtml.Node{
		Type: xhtml.ElementNode, Data: "p",
		Attr: []xhtml.Attribute{
			{Key: "xml:lang", Val: "de"},
			{Key: "xml:space", Val: "default"},
		},
	}
	rules := parseCSS(
		`@namespace xml "http://www.w3.org/XML/1998/namespace";`+
			`@namespace language "http://www.w3.org/XML/1998/namespace";`+
			`[xml|lang="en"] { color: red; }`+
			`[language|space="preserve"] { white-space: pre; }`+
			`[xml|lang="fr"] { background-color: blue; }`+
			`[xml\:lang="de"] { border-color: green; }`+
			`[|xml\:space="default"] { outline-color: purple; }`,
		0,
	)
	if len(rules) != 5 {
		t.Fatalf("parseCSS returned %d rules, want 5", len(rules))
	}
	assert := func(rule int, node *xhtml.Node, want bool) {
		t.Helper()
		if got := rules[rule].selectors[0].matches(node); got != want {
			t.Errorf("selector %q on attributes %+v = %v, want %v",
				rules[rule].selectors[0].parts, node.Attr, got, want)
		}
	}
	assert(0, xmlNode, true)
	assert(0, literalNode, false)
	assert(1, xmlNode, true)
	assert(1, literalNode, false)
	assert(2, xmlAliasNode, true)
	assert(2, literalNode, false)
	assert(3, literalNode, true)
	assert(3, xmlNode, false)
	assert(4, literalNode, true)
	assert(4, xmlNode, false)

	xmlStyle := computeNodeStyle(xmlNode, rules)
	if got := xmlStyle["color"]; got != "red" {
		t.Errorf("XML color = %q, want red", got)
	}
	if got := xmlStyle["white-space"]; got != "pre" {
		t.Errorf("XML white-space = %q, want pre", got)
	}
	literalStyle := computeNodeStyle(literalNode, rules)
	if got := literalStyle["border-color"]; got != "green" {
		t.Errorf("literal-colon border-color = %q, want green", got)
	}
	if got := literalStyle["outline-color"]; got != "purple" {
		t.Errorf("literal-colon outline-color = %q, want purple", got)
	}
}


func TestCSSHTMLEnumeratedAttributeValueCaseMatching(t *testing.T) {
	htmlNode := &xhtml.Node{
		Type: xhtml.ElementNode,
		Data: "div",
		Attr: []xhtml.Attribute{
			{Key: "dir", Val: "rtl"},
			{Key: "contenteditable", Val: "true"},
			{Key: "draggable", Val: "false"},
			{Key: "spellcheck", Val: "true"},
			{Key: "translate", Val: "yes"},
			{Key: "data-mode", Val: "mixed"},
		},
	}
	svgNode := &xhtml.Node{
		Type: xhtml.ElementNode,
		Data: "g",
		Namespace: "svg",
		Attr: []xhtml.Attribute{{Key: "dir", Val: "rtl"}},
	}
	rules := parseCSS(
		`[dir="RTL"] { color: red; }`+
			`[dir="RTL" s] { color: blue; }`+
			`[dir="RTL" i] { background-color: green; }`+
			`[contenteditable="TRUE"] { border-color: red; }`+
			`[draggable="FALSE"] { outline-color: red; }`+
			`[spellcheck="TRUE"] { text-decoration-color: red; }`+
			`[translate="YES"] { column-rule-color: red; }`+
			`[data-mode="MIXED"] { font-style: italic; }`+
			`[data-mode="MIXED" i] { font-weight: bold; }`+
			`[dir="RTL"] { fill: red; }`+
			`[dir="RTL" i] { stroke: blue; }`,
		0,
	)
	if len(rules) != 11 {
		t.Fatalf("parseCSS returned %d rules, want 11", len(rules))
	}
	for _, i := range []int{0, 2, 3, 4, 5, 6, 8} {
		if !rules[i].selectors[0].matches(htmlNode) {
			t.Errorf("HTML selector %q did not match", rules[i].selectors[0].parts)
		}
	}
	for _, i := range []int{1, 7} {
		if rules[i].selectors[0].matches(htmlNode) {
			t.Errorf("HTML selector %q unexpectedly matched", rules[i].selectors[0].parts)
		}
	}
	if rules[9].selectors[0].matches(svgNode) || !rules[10].selectors[0].matches(svgNode) {
		t.Error("HTML enumerated-value case rules leaked into SVG attribute matching")
	}
	htmlStyle := computeNodeStyle(htmlNode, rules)
	for property, want := range map[string]string{
		"color": "red",
		"background-color": "green",
		"border-color": "red",
		"outline-color": "red",
		"text-decoration-color": "red",
		"column-rule-color": "red",
		"font-weight": "bold",
	} {
		if got := htmlStyle[property]; got != want {
			t.Errorf("HTML %s = %q, want %q", property, got, want)
		}
	}
	svgStyle := computeNodeStyle(svgNode, rules)
	if _, ok := svgStyle["fill"]; ok {
		t.Error("SVG enumerated-looking dir value matched case-insensitively without a flag")
	}
	if got := svgStyle["stroke"]; got != "blue" {
		t.Errorf("SVG stroke = %q, want blue from explicit i flag", got)
	}
}


// TestCSSAttributeSelectorSyntaxValidation verifies malformed attribute
// selectors fail closed while valid values, escapes, and flags remain accepted.
func TestCSSAttributeSelectorSyntaxValidation(t *testing.T) {
	invalid := []string{
		`[data-state=]`,
			`[data-state~=]`,
			`[data-state^]`,
			`[data-state="ready" x]`,
			`[data-state="ready" ii]`,
			`[data-state="ready" i s]`,
			`[data-state="ready" i junk]`,
			`[data-state="unterminated]`,
			`[data-state="trailing\\]`,
			`[data\]`,
	}
	for _, source := range invalid {
		if got := parseSelectorList(source); len(got) != 0 {
			t.Errorf("invalid selector %q returned %d parsed selectors", source, len(got))
		}
	}

	valid := []string{
			`[data-state="ready"]`,
				`[data-state=ready]`,
				`[data-state="ready" I]`,
				`[data\2d state=ready]`,
				`[xml\:lang="en"]`,
	}
	for _, source := range valid {
		if got := parseSelectorList(source); len(got) != 1 {
			t.Errorf("valid selector %q returned %d parsed selectors, want 1", source, len(got))
		}
	}

	t.Run("forgiving is keeps valid sibling", func(t *testing.T) {
		anchor := &xhtml.Node{Type: xhtml.ElementNode, Data: "section"}
		child := &xhtml.Node{Type: xhtml.ElementNode, Data: "div", Attr: []xhtml.Attribute{{Key: "class", Val: "target"}}}
		anchor.AppendChild(child)
		rules := parseCSS(`section:has(> :is(.target, [data-state="ready" x])) { color: red; }`, 0)
		if len(rules) != 1 || !rules[0].selectors[0].matches(anchor) {
			t.Error(":is() did not retain its valid sibling branch")
		}
	})

	t.Run("unforgiving not rejects invalid sibling", func(t *testing.T) {
		rules := parseCSS(`section:has(> :not(.target, [data-state="ready" x])) { color: red; }`, 0)
		if len(rules) != 0 {
			t.Errorf(":not() with malformed attribute argument produced %d rules, want 0", len(rules))
		}
	})
}


func TestCSSWhereInvalidAttributeBranchRecovery(t *testing.T) {
	anchor := &xhtml.Node{Type: xhtml.ElementNode, Data: "section"}
	child := &xhtml.Node{
		Type: xhtml.ElementNode,
		Data: "div",
		Attr: []xhtml.Attribute{{Key: "class", Val: "target"}},
	}
	anchor.AppendChild(child)

	rules := parseCSS(
		`section:has(> :where(.target, [data-state="ready" bogus])) { color: red; }`+
			`section:has(> :where([data-state="ready" bogus])) { background-color: blue; }`+
			`#after { border-color: green; }`,
		0,
	)
	if len(rules) != 2 {
		t.Fatalf("parseCSS returned %d rules, want valid :where() sibling rule and following rule", len(rules))
	}
	if !rules[0].selectors[0].matches(anchor) {
		t.Error("valid :where() branch did not survive the invalid attribute branch")
	}
	if rules[1].selectors[0].parts[0] != "#after" {
		t.Errorf("following valid rule selector = %q, want #after", rules[1].selectors[0].parts[0])
	}
}


func TestCSSAttributeCommentOperatorAndQuotedValueBoundaries(t *testing.T) {
	node := &xhtml.Node{
		Type: xhtml.ElementNode,
		Data: "div",
		Attr: []xhtml.Attribute{
			{Key: "data-state", Val: "ready"},
			{Key: "data-token", Val: "alpha beta"},
			{Key: "data-note", Val: "left/*x*/right"},
		},
	}
	for _, selector := range []string{
		`[data-state !/**/= ready]`,
		`[data-state ~/**/ ready]`,
		`[data-state=/**/]`,
		`[data-state="ready"/**/bogus]`,
		`[data-state="unterminated/**/ i]`,
	} {
		t.Run("invalid_"+selector, func(t *testing.T) {
			if selectors := parseSelectorList(selector); len(selectors) != 0 {
				t.Errorf("parseSelectorList(%q) returned %d selectors, want 0", selector, len(selectors))
			}
			if matchesCSSCompound(node, selector) {
				t.Errorf("matchesCSSCompound matched malformed selector %q", selector)
			}
		})
	}
	for _, selector := range []string{
		`[data-token~/**/=alpha]`,
		`[data-note="left/*x*/right"]`,
	} {
		t.Run("valid_"+selector, func(t *testing.T) {
			selectors := parseSelectorList(selector)
			if len(selectors) != 1 || !selectors[0].matches(node) {
				t.Errorf("valid comment-bearing selector %q did not match", selector)
			}
		})
	}
}


// TestCSSAttributeCommentEscapeInteraction verifies comment stripping does
// not corrupt escaped names or turn malformed attribute tokens into valid ones.
func TestCSSAttributeCommentEscapeInteraction(t *testing.T) {
	node := &xhtml.Node{
		Type: xhtml.ElementNode,
		Data: "div",
		Attr: []xhtml.Attribute{
			{Key: "xml:lang", Val: "fr"},
			{Key: "data-state", Val: "ready"},
			{Key: "data-note", Val: "literal /* :has(.fake) */ value"},
		},
	}
	valid := []string{
		`[xml\:lang/**/="fr"]`,
			`[data-state/**/=ready]`,
				`[data-note="literal /* :has(.fake) */ value" /**/i]`,
	}
	for _, source := range valid {
		selectors := parseSelectorList(source)
		if len(selectors) != 1 {
			t.Errorf("valid selector %q returned %d selectors, want 1", source, len(selectors))
			continue
		}
		if !selectors[0].matches(node) {
			t.Errorf("valid selector %q did not match its intended attribute", source)
		}
	}
	invalid := []string{
				`[data-state/**/==ready]`,
					`[data-state/**/="ready" bogus]`,
					`[data-state=ready\]`,
	}
	for _, source := range invalid {
		if got := parseSelectorList(source); len(got) != 0 {
			t.Errorf("malformed selector %q returned %d selectors, want 0", source, len(got))
		}
	}
}


// TestCSSAttributeNamespaceRoundTripMatrix verifies named, wildcard, empty,
// and literal-colon selectors preserve matching and cascade after serialization.
func TestCSSAttributeNamespaceRoundTripMatrix(t *testing.T) {
	const namespacePrelude = `@namespace xlink "urn:xlink"; @namespace custom "urn:custom";`
	node := &xhtml.Node{
		Type: xhtml.ElementNode,
		Data: "use",
		Attr: []xhtml.Attribute{
			{Namespace: "urn:xlink", Key: "href", Val: "shape linked"},
			{Namespace: "urn:custom", Key: "href", Val: "other"},
			{Key: "href", Val: "plain value"},
			{Key: "xml:lang", Val: "fr"},
		},
	}
	source := namespacePrelude +
		`[xlink|href="shape linked" i] { color: red; }` +
			`[*|href="plain value"] { background-color: blue; }` +
				`[|href="plain value"] { border-color: green; }` +
				`[xml\:lang="fr"] { outline-color: purple; }` +
					`[xlink/**/|href="shape linked" i] { text-decoration-color: orange; }`
	rules := parseCSS(source, 0)
	if len(rules) != 5 {
		t.Fatalf("parseCSS returned %d rules, want 5", len(rules))
	}
	properties := []string{"color", "background-color", "border-color", "outline-color", "text-decoration-color"}
	expectedValues := []string{"red", "blue", "green", "purple", "orange"}
	before := computeNodeStyle(node, rules)
	for i, rule := range rules {
		if !rule.selectors[0].matches(node) {
			t.Errorf("original selector %q did not match", rule.selectors[0].parts)
		}
		serialized := serializeCSSSelectorList(rule.selectors)
		roundTrip := parseCSS(namespacePrelude+serialized+` { `+properties[i]+`: `+expectedValues[i]+`; }`, 0)
		if len(roundTrip) != 1 {
			t.Fatalf("round-trip selector %q returned %d rules, want 1", serialized, len(roundTrip))
		}
		if !roundTrip[0].selectors[0].matches(node) {
			t.Errorf("round-trip selector %q did not match", serialized)
		}
		if got, want := selectorSpecificity(roundTrip[0].selectors[0]), selectorSpecificity(rule.selectors[0]); got != want {
			t.Errorf("round-trip specificity for %q = %+v, want %+v", serialized, got, want)
		}
		if got := computeNodeStyle(node, roundTrip)[properties[i]]; got != before[properties[i]] {
			t.Errorf("round-trip cascade property %s = %q, want %q", properties[i], got, before[properties[i]])
		}
	}
	for _, property := range properties {
		if _, ok := before[property]; !ok {
			t.Errorf("original cascade did not produce %s", property)
		}
	}
}


// TestCSSFunctionalNamespacedAttributeSelectorRoundTripCascade verifies
// namespace bindings survive serialization inside functional and nth-child selectors.
func TestCSSFunctionalNamespacedAttributeSelectorRoundTripCascade(t *testing.T) {
	const prelude = `@namespace xlink "urn:xlink";`
	parent := &xhtml.Node{Type: xhtml.ElementNode, Data: "section"}
	child := &xhtml.Node{
		Type: xhtml.ElementNode,
		Data: "li",
		Attr: []xhtml.Attribute{
			{Namespace: "urn:xlink", Key: "href", Val: "#shape"},
			{Key: "href", Val: "#plain"},
		},
	}
	sibling := &xhtml.Node{Type: xhtml.ElementNode, Data: "li"}
	parent.AppendChild(child)
	parent.AppendChild(sibling)

	cases := []struct {
		name      string
		selector  string
		node      *xhtml.Node
		property  string
		value     string
		wantSpec  cssSpecificity
	}{
		{
			name: "is namespace branch",
			selector: `:is([xlink|href="#shape"], [|href="#plain"])`,
			node: child, property: "color", value: "red",
			wantSpec: cssSpecificity{classes: 1},
		},
		{
			name: "where namespace branch",
			selector: `:where([xlink|href="#shape"])`,
			node: child, property: "background-color", value: "blue",
			wantSpec: cssSpecificity{},
		},
		{
			name: "has nested namespace branch",
			selector: `section:has(> :is([xlink|href="#shape"]))`,
			node: parent, property: "border-color", value: "green",
			wantSpec: cssSpecificity{classes: 1, types: 1},
		},
		{
			name: "nth-child of namespace filter",
			selector: `li:nth-child(1 of [xlink|href="#shape"])`,
			node: child, property: "outline-color", value: "purple",
			wantSpec: cssSpecificity{classes: 2, types: 1},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			source := prelude + tc.selector + " { " + tc.property + ": " + tc.value + "; }"
			original := parseCSS(source, 0)
			if len(original) != 1 || len(original[0].selectors) != 1 {
				t.Fatalf("parseCSS(%q) did not return one selector rule", source)
			}
			selector := original[0].selectors[0]
			if !selector.matches(tc.node) {
				t.Fatalf("original selector %q did not match", tc.selector)
			}
			if got := selectorSpecificity(selector); got != tc.wantSpec {
				t.Fatalf("original specificity = %+v, want %+v", got, tc.wantSpec)
			}

			serialized := serializeCSSSelectorList(original[0].selectors)
			roundTrip := parseCSS(prelude+serialized+" { "+tc.property+": "+tc.value+"; }", 0)
			if len(roundTrip) != 1 || len(roundTrip[0].selectors) != 1 {
				t.Fatalf("round-trip selector %q did not parse", serialized)
			}
			if !roundTrip[0].selectors[0].matches(tc.node) {
				t.Errorf("round-trip selector %q did not match", serialized)
			}
			if got := selectorSpecificity(roundTrip[0].selectors[0]); got != tc.wantSpec {
				t.Errorf("round-trip specificity = %+v, want %+v", got, tc.wantSpec)
			}
			if got := computeNodeStyle(tc.node, original)[tc.property]; got != tc.value {
				t.Errorf("original cascade %s = %q, want %q", tc.property, got, tc.value)
			}
			if got := computeNodeStyle(tc.node, roundTrip)[tc.property]; got != tc.value {
				t.Errorf("round-trip cascade %s = %q, want %q", tc.property, got, tc.value)
			}
		})
	}
}


func TestCSSAttributeStringValueRoundTripEscapes(t *testing.T) {
	cases := []struct {
		name     string
		selector string
		value    string
	}{
		{name: "escaped double quote", selector: `[data-value="quote\"value"]`, value: `quote"value`},
		{name: "escaped single quote", selector: `[data-value='single\'value']`, value: "single'value"},
		{name: "escaped backslash", selector: `[data-value="backslash\\tail"]`, value: `backslash\tail`},
		{name: "hex escape terminator", selector: `[data-value="\41 BC"]`, value: "ABC"},
		{name: "escaped newline continuation", selector: "[data-value=\"line\\\ncontinuation\"]", value: "linecontinuation"},
		{name: "unicode code point escape", selector: `[data-value="\1F642 "]`, value: "🙂"},
		{name: "literal unicode", selector: `[data-value="café 東京"]`, value: "café 東京"},
		{name: "tab control escape", selector: `[data-value="left\9 right"]`, value: "left\tright"},
		{name: "explicit insensitive flag", selector: `[data-value="MiXeD" i]`, value: "mixed"},
		{name: "explicit sensitive flag", selector: `[data-value="MiXeD" s]`, value: "MiXeD"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			node := &xhtml.Node{
				Type: xhtml.ElementNode,
				Data: "div",
				Attr: []xhtml.Attribute{{Key: "data-value", Val: tc.value}},
			}
			source := tc.selector + ` { color: red; }`
			original := parseCSS(source, 0)
			if len(original) != 1 || len(original[0].selectors) != 1 {
				t.Fatalf("parseCSS(%q) did not return one selector rule", source)
			}
			if !original[0].selectors[0].matches(node) {
				t.Fatalf("original selector %q did not match value %q", tc.selector, tc.value)
			}
			serialized := serializeCSSSelectorList(original[0].selectors)
			roundTrip := parseCSS(serialized + ` { color: red; }`, 0)
			if len(roundTrip) != 1 || len(roundTrip[0].selectors) != 1 {
				t.Fatalf("round-trip selector %q did not parse", serialized)
			}
			if !roundTrip[0].selectors[0].matches(node) {
				t.Errorf("round-trip selector %q did not match value %q", serialized, tc.value)
			}
			if got, want := selectorSpecificity(roundTrip[0].selectors[0]), selectorSpecificity(original[0].selectors[0]); got != want {
				t.Errorf("round-trip specificity = %+v, want %+v", got, want)
			}
			if got := computeNodeStyle(node, original)["color"]; got != "red" {
				t.Errorf("original cascade color = %q, want red", got)
			}
			if got := computeNodeStyle(node, roundTrip)["color"]; got != "red" {
				t.Errorf("round-trip cascade color = %q, want red", got)
			}
		})
	}
}


// TestCSSFunctionalAttributeSelectorRoundTrip verifies nested functional
// selectors preserve attribute matching, specificity, and cascade after serialization.
func TestCSSFunctionalAttributeSelectorRoundTrip(t *testing.T) {
	const namespaces = `@namespace svg "urn:svg"; @namespace xlink "urn:xlink";`
	cases := []struct {
		name     string
		selector string
		child    *xhtml.Node
	}{
		{
			name: "is with namespaced attribute",
			selector: `section:has(> svg|use:is([xlink/**/|href="#shape"] /* , #fake */, #target))`,
			child: &xhtml.Node{
				Type: xhtml.ElementNode, Data: "use", Namespace: "urn:svg",
				Attr: []xhtml.Attribute{{Namespace: "urn:xlink", Key: "href", Val: "#shape"}},
			},
		},
		{
			name: "not with namespaced attribute",
			selector: `section:has(> svg|use:not([xlink|href="#missing"], .disabled))`,
			child: &xhtml.Node{
				Type: xhtml.ElementNode, Data: "use", Namespace: "urn:svg",
				Attr: []xhtml.Attribute{{Namespace: "urn:xlink", Key: "href", Val: "#shape"}},
			},
		},
		{
			name: "where zeroes namespaced attribute",
			selector: `section:has(> svg|use:where([xlink|href="#shape"], #target))`,
			child: &xhtml.Node{
				Type: xhtml.ElementNode, Data: "use", Namespace: "urn:svg",
				Attr: []xhtml.Attribute{{Namespace: "urn:xlink", Key: "href", Val: "#shape"}},
			},
		},
		{
			name: "nth child of namespaced attribute",
			selector: `section:has(> li:nth-child(1 of [xlink|href="#shape"]))`,
			child: &xhtml.Node{
				Type: xhtml.ElementNode, Data: "li",
				Attr: []xhtml.Attribute{{Namespace: "urn:xlink", Key: "href", Val: "#shape"}},
			},
		},
		{
			name: "has relative namespaced attribute",
			selector: `section:has(> svg|use[xlink|href="#shape"])`,
			child: &xhtml.Node{
				Type: xhtml.ElementNode, Data: "use", Namespace: "urn:svg",
				Attr: []xhtml.Attribute{{Namespace: "urn:xlink", Key: "href", Val: "#shape"}},
			},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			parent := &xhtml.Node{Type: xhtml.ElementNode, Data: "section"}
			parent.AppendChild(tc.child)
			rules := parseCSS(namespaces+tc.selector+` { color: red; }`, 0)
			if len(rules) != 1 || !rules[0].selectors[0].matches(parent) {
				t.Fatalf("original selector %q did not parse and match", tc.selector)
			}
			serialized := serializeCSSSelectorList(rules[0].selectors)
			roundTrip := parseCSS(namespaces+serialized+` { color: red; }`, 0)
			if len(roundTrip) != 1 || !roundTrip[0].selectors[0].matches(parent) {
				t.Fatalf("round-trip selector %q did not parse and match", serialized)
			}
			if got, want := selectorSpecificity(roundTrip[0].selectors[0]), selectorSpecificity(rules[0].selectors[0]); got != want {
				t.Errorf("round-trip specificity = %+v, want %+v", got, want)
			}
			if got, want := computeNodeStyle(parent, roundTrip)["color"], computeNodeStyle(parent, rules)["color"]; got != want {
				t.Errorf("round-trip computed color = %q, want %q", got, want)
			}
		})
	}
}


func TestCSSNamespaceAliasFunctionalRoundTripCascade(t *testing.T) {
	const prelude = `@namespace a "urn:shared"; @namespace b "urn:shared";`
	parent := &xhtml.Node{Type: xhtml.ElementNode, Data: "section"}
	child := &xhtml.Node{
		Type: xhtml.ElementNode,
		Data: "li",
		Attr: []xhtml.Attribute{{Namespace: "urn:shared", Key: "href", Val: "#shape"}},
	}
	parent.AppendChild(child)

	cases := []struct {
		name     string
		selector string
		node     *xhtml.Node
		property string
		value    string
		wantSpec cssSpecificity
	}{
		{
			name: "is aliases with nested where",
			selector: `:is([a|href="#shape"], :where([b|href="#shape"]))`,
			node: child, property: "color", value: "red",
			wantSpec: cssSpecificity{classes: 1},
		},
		{
			name: "not mixed aliases",
			selector: `:not([a|href="#missing"], :is([b|href="#other"]))`,
			node: child, property: "background-color", value: "blue",
			wantSpec: cssSpecificity{classes: 1},
		},
		{
			name: "has nested alias selector",
			selector: `section:has(> :is([a|href="#shape"], [b|href="#other"]))`,
			node: parent, property: "border-color", value: "green",
			wantSpec: cssSpecificity{classes: 1, types: 1},
		},
		{
			name: "nth child filter aliases",
			selector: `li:nth-child(1 of :is([a|href="#shape"], [b|href="#other"]))`,
			node: child, property: "outline-color", value: "purple",
			wantSpec: cssSpecificity{classes: 2, types: 1},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			source := prelude + tc.selector + " { " + tc.property + ": " + tc.value + "; }"
			original := parseCSS(source, 0)
			if len(original) != 1 || len(original[0].selectors) != 1 {
				t.Fatalf("parseCSS(%q) did not return one selector rule", source)
			}
			if !original[0].selectors[0].matches(tc.node) {
				t.Fatalf("original selector %q did not match", tc.selector)
			}
			if got := selectorSpecificity(original[0].selectors[0]); got != tc.wantSpec {
				t.Fatalf("original specificity = %+v, want %+v", got, tc.wantSpec)
			}

			serialized := serializeCSSSelectorList(original[0].selectors)
			roundTrip := parseCSS(prelude+serialized+" { "+tc.property+": "+tc.value+"; }", 0)
			if len(roundTrip) != 1 || len(roundTrip[0].selectors) != 1 {
				t.Fatalf("round-trip selector %q did not parse", serialized)
			}
			if !roundTrip[0].selectors[0].matches(tc.node) {
				t.Errorf("round-trip selector %q did not match", serialized)
			}
			if got := selectorSpecificity(roundTrip[0].selectors[0]); got != tc.wantSpec {
				t.Errorf("round-trip specificity = %+v, want %+v", got, tc.wantSpec)
			}
			if got := computeNodeStyle(tc.node, original)[tc.property]; got != tc.value {
				t.Errorf("original cascade %s = %q, want %q", tc.property, got, tc.value)
			}
			if got := computeNodeStyle(tc.node, roundTrip)[tc.property]; got != tc.value {
				t.Errorf("round-trip cascade %s = %q, want %q", tc.property, got, tc.value)
			}
		})
	}
}


// TestCSSAttributeNamespaceAliasRoundTrip verifies different prefixes bound
// to one URI remain equivalent through nested selector serialization.
func TestCSSAttributeNamespaceAliasRoundTrip(t *testing.T) {
	const namespaces = `@namespace svg "urn:svg"; @namespace xlink "urn:xlink"; @namespace alt "urn:xlink";`
	cases := []struct {
		name     string
		selector string
		child    *xhtml.Node
	}{
		{
			name: "is accepts either namespace alias",
			selector: `section:has(> svg|use:is([xlink|href="#shape"], [alt|href="#other"]))`,
			child: &xhtml.Node{
				Type: xhtml.ElementNode, Data: "use", Namespace: "urn:svg",
				Attr: []xhtml.Attribute{{Namespace: "urn:xlink", Key: "href", Val: "#shape"}},
			},
		},
		{
			name: "not uses alternate namespace alias",
			selector: `section:has(> svg|use:not([alt|href="#missing"], .disabled))`,
			child: &xhtml.Node{
				Type: xhtml.ElementNode, Data: "use", Namespace: "urn:svg",
				Attr: []xhtml.Attribute{{Namespace: "urn:xlink", Key: "href", Val: "#shape"}},
			},
		},
		{
			name: "nth child uses alternate namespace alias",
			selector: `section:has(> li:nth-child(1 of [alt|href="#shape"]))`,
			child: &xhtml.Node{
				Type: xhtml.ElementNode, Data: "li",
				Attr: []xhtml.Attribute{{Namespace: "urn:xlink", Key: "href", Val: "#shape"}},
			},
		},
		{
			name: "escaped local name keeps alias binding",
			selector: `section:has(> svg|use[alt|view\42 ox="0 0 10 10"])`,
			child: &xhtml.Node{
				Type: xhtml.ElementNode, Data: "use", Namespace: "urn:svg",
				Attr: []xhtml.Attribute{{Namespace: "urn:xlink", Key: "viewBox", Val: "0 0 10 10"}},
			},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			parent := &xhtml.Node{Type: xhtml.ElementNode, Data: "section"}
			parent.AppendChild(tc.child)
			rules := parseCSS(namespaces+tc.selector+` { color: red; }`, 0)
			if len(rules) != 1 || !rules[0].selectors[0].matches(parent) {
				t.Fatalf("original selector %q did not match", tc.selector)
			}
			serialized := serializeCSSSelectorList(rules[0].selectors)
			roundTrip := parseCSS(namespaces+serialized+` { color: red; }`, 0)
			if len(roundTrip) != 1 || !roundTrip[0].selectors[0].matches(parent) {
				t.Fatalf("round-trip selector %q did not match", serialized)
			}
			if got, want := selectorSpecificity(roundTrip[0].selectors[0]), selectorSpecificity(rules[0].selectors[0]); got != want {
				t.Errorf("round-trip specificity = %+v, want %+v", got, want)
			}
			if got, want := computeNodeStyle(parent, roundTrip)["color"], computeNodeStyle(parent, rules)["color"]; got != want {
				t.Errorf("round-trip computed color = %q, want %q", got, want)
			}
		})
	}
}


// TestCSSAttributeNamePunctuationRoundTrip verifies canonical encoding
// escapes digits and punctuation that are invalid in CSS identifier positions.
func TestCSSAttributeNamePunctuationRoundTrip(t *testing.T) {
	node := &xhtml.Node{
		Type: xhtml.ElementNode,
		Data: "div",
		Attr: []xhtml.Attribute{
			{Key: "1data", Val: "one"},
			{Key: "-1data", Val: "hyphen-digit"},
			{Key: "-", Val: "hyphen-only"},
			{Key: "data[part]", Val: "bracket"},
			{Key: "data(part)", Val: "paren"},
			{Key: "data.name", Val: "dot"},
			{Key: "data#id", Val: "hash"},
			{Key: "xml:lang", Val: "fr"},
		},
	}
	selectors := []string{
		`[-\31 data="hyphen-digit"]`,
		`[\2d ="hyphen-only"]`,
		`[\31 data="one"]`,
		`[data\5b part\5d ="bracket"]`,
		`[data\28 part\29 ="paren"]`,
		`[data\2e name="dot"]`,
		`[data\23 id="hash"]`,
		`[xml\:lang="fr"]`,
	}
	for index, source := range selectors {
		parsed := parseSelectorList(source)
		if len(parsed) != 1 || !parsed[0].matches(node) {
			t.Fatalf("original selector %q did not parse and match", source)
		}
		serialized := serializeCSSSelectorList(parsed)
		if index == 0 && serialized != `[-\31 data="hyphen-digit"]` {
			t.Errorf("hyphen-digit attribute serialized as %q, want an escaped digit after the leading hyphen", serialized)
		}
		if index == 1 && serialized != `[\2d ="hyphen-only"]` {
			t.Errorf("lone hyphen attribute serialized as %q, want an escaped hyphen", serialized)
		}
		reparsed := parseSelectorList(serialized)
		if len(reparsed) != 1 || !reparsed[0].matches(node) {
			t.Errorf("round-trip selector %q did not match", serialized)
		}
		if got, want := selectorSpecificity(reparsed[0]), (cssSpecificity{classes: 1}); got != want {
			t.Errorf("round-trip specificity for %q = %+v, want %+v", serialized, got, want)
		}
	}
}


// TestCSSAttributeValueStringRoundTrip verifies quoted CSS attribute values
// preserve quotes, backslashes, line escapes, replacement characters, and Unicode.
func TestCSSAttributeValueStringRoundTrip(t *testing.T) {
	cases := []struct {
		name     string
		selector string
		value    string
	}{
		{
			name:     "escaped quotes",
			selector: `[data-value="say \"hi\""]`,
			value:    `say "hi"`,
		},
		{
			name:     "escaped backslash",
			selector: `[data-value="path\\file"]`,
			value:    `path\file`,
		},
		{
			name:     "hex newline escape",
			selector: `[data-value="line\a next"]`,
			value:    "line\nnext",
		},
		{
			name:     "nul escape replacement",
			selector: `[data-value="\0 "]`,
			value:    "�",
		},
		{
			name:     "explicit replacement character",
			selector: `[data-value="\fffd "]`,
			value:    "�",
		},
		{
			name:     "non ascii string",
			selector: `[data-value="café 雪"]`,
			value:    "café 雪",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			node := &xhtml.Node{
				Type: xhtml.ElementNode,
				Data: "div",
				Attr: []xhtml.Attribute{{Key: "data-value", Val: tc.value}},
			}
			parsed := parseSelectorList(tc.selector)
			if len(parsed) != 1 || !parsed[0].matches(node) {
				t.Fatalf("original selector %q did not parse and match", tc.selector)
			}
			serialized := serializeCSSSelectorList(parsed)
			reparsed := parseSelectorList(serialized)
			if len(reparsed) != 1 || !reparsed[0].matches(node) {
				t.Errorf("round-trip selector %q did not match", serialized)
			}
			if got, want := selectorSpecificity(reparsed[0]), selectorSpecificity(parsed[0]); got != want {
				t.Errorf("round-trip specificity = %+v, want %+v", got, want)
			}
		})
	}
}


// TestCSSAttributeSelectorListDelimiterRoundTrip verifies escaped commas in
// attribute names and commas/parentheses in quoted values survive nested lists.
func TestCSSAttributeSelectorListDelimiterRoundTrip(t *testing.T) {
	node := &xhtml.Node{
		Type: xhtml.ElementNode,
		Data: "div",
		Attr: []xhtml.Attribute{{Key: "data,part", Val: "value, (x) :is(.y)"}},
	}
	cases := []struct {
		name     string
		selector string
	}{
		{
			name:     "direct attribute",
			selector: `[data\2c part="value, (x) :is(.y)"]`,
		},
		{
			name:     "top level selector list",
			selector: `[data\2c part="value, (x) :is(.y)"], .fallback`,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			parsed := parseSelectorList(tc.selector)
			wantCount := 1
			if tc.name == "top level selector list" {
				wantCount = 2
			}
			if len(parsed) != wantCount {
				t.Fatalf("parseSelectorList(%q) returned %d branches, want %d", tc.selector, len(parsed), wantCount)
			}
			serialized := serializeCSSSelectorList(parsed)
			reparsed := parseSelectorList(serialized)
			if len(reparsed) != wantCount {
				t.Fatalf("round-trip selector %q returned %d branches, want %d", serialized, len(reparsed), wantCount)
			}
			if !parsed[0].matches(node) || !reparsed[0].matches(node) {
				t.Errorf("attribute branch failed to match before/after round trip: %q", serialized)
			}
		})
	}

	parent := &xhtml.Node{Type: xhtml.ElementNode, Data: "section"}
	parent.AppendChild(node)
	for _, selector := range []string{
		`section:has(> :is([data\2c part="value, (x) :is(.y)"], .fallback))`,
			`section:has(> :not([data\2c part="other, (x)"], .disabled))`,
	} {
		rules := parseCSS(selector+` { color: red; }`, 0)
		if len(rules) != 1 || !rules[0].selectors[0].matches(parent) {
			t.Errorf("nested selector %q did not match", selector)
			continue
		}
		serialized := serializeCSSSelectorList(rules[0].selectors)
		roundTrip := parseCSS(serialized+` { color: red; }`, 0)
		if len(roundTrip) != 1 || !roundTrip[0].selectors[0].matches(parent) {
			t.Errorf("round-trip nested selector %q did not match", serialized)
		}
	}
}


func TestCSSAttributeCommaNameRoundTripInFunctionalLists(t *testing.T) {
	parent := &xhtml.Node{Type: xhtml.ElementNode, Data: "section"}
	child := &xhtml.Node{
		Type: xhtml.ElementNode,
		Data: "div",
		Attr: []xhtml.Attribute{{
			Key: "data,part",
			Val: "left,(middle),:is(.literal),right",
		}},
	}
	parent.AppendChild(child)

	cases := []struct {
		name     string
		selector string
		target   *xhtml.Node
	}{
		{
			name: "is",
			selector: `:is([data\,part="left,(middle),:is(.literal),right"], .fallback), #outside`,
			target: child,
		},
		{
			name: "not",
			selector: `:not([data\,part="missing,(value)"], .other), #outside`,
			target: child,
		},
		{
			name: "where",
			selector: `:where([data\,part="left,(middle),:is(.literal),right"], .fallback), #outside`,
			target: child,
		},
		{
			name: "has",
			selector: `section:has(> [data\,part="left,(middle),:is(.literal),right"]), #outside`,
			target: parent,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			source := tc.selector + ` { color: red; }`
			original := parseCSS(source, 0)
			if len(original) != 1 || len(original[0].selectors) != 2 {
				t.Fatalf("parseCSS returned %d rules / %d selectors, want 1 / 2",
					len(original), func() int {
						if len(original) == 0 {
							return 0
						}
						return len(original[0].selectors)
					}())
			}
			if !original[0].selectors[0].matches(tc.target) {
				t.Fatalf("original first selector %q did not match", tc.selector)
			}

			serialized := serializeCSSSelectorList(original[0].selectors)
			roundTrip := parseCSS(serialized + ` { color: red; }`, 0)
			if len(roundTrip) != 1 || len(roundTrip[0].selectors) != 2 {
				t.Fatalf("round-trip selector list %q did not preserve two branches", serialized)
			}
			if !roundTrip[0].selectors[0].matches(tc.target) {
				t.Errorf("round-trip first selector %q did not match", serialized)
			}
			if got, want := selectorSpecificity(roundTrip[0].selectors[0]), selectorSpecificity(original[0].selectors[0]); got != want {
				t.Errorf("round-trip specificity = %+v, want %+v", got, want)
			}
			if got := computeNodeStyle(tc.target, original)["color"]; got != "red" {
				t.Errorf("original computed color = %q, want red", got)
			}
			if got := computeNodeStyle(tc.target, roundTrip)["color"]; got != "red" {
				t.Errorf("round-trip computed color = %q, want red", got)
			}
		})
	}
}


func TestCSSAttributeUnicodeNameRoundTrip(t *testing.T) {
	node := &xhtml.Node{
		Type: xhtml.ElementNode,
		Data: "div",
		Attr: []xhtml.Attribute{
			{Key: "café", Val: "accent"},
			{Key: "名", Val: "han"},
			{Key: "datá", Val: "combining"},
			{Key: "emoji😀", Val: "astral"},
			{Key: "dataÉ", Val: "upper"},
			{Key: "dataé", Val: "lower"},
		},
	}
	cases := []struct {
		name     string
		selector string
	}{
		{name: "literal non-ascii", selector: `[café="accent"]`},
		{name: "escaped latin code point", selector: `[caf\00e9="accent"]`},
		{name: "escaped CJK code point", selector: `[\540d="han"]`},
		{name: "combining mark", selector: `[data\301="combining"]`},
		{name: "astral code point", selector: `[emoji\1F600 ="astral"]`},
		{name: "uppercase non-ascii remains distinct", selector: `[dataÉ="upper"]`},
		{name: "lowercase non-ascii remains distinct", selector: `[dataé="lower"]`},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			source := tc.selector + ` { color: red; }`
			original := parseCSS(source, 0)
			if len(original) != 1 || len(original[0].selectors) != 1 {
				t.Fatalf("parseCSS(%q) did not return one selector rule", source)
			}
			if !original[0].selectors[0].matches(node) {
				t.Fatalf("original Unicode selector %q did not match", tc.selector)
			}

			serialized := serializeCSSSelectorList(original[0].selectors)
			roundTrip := parseCSS(serialized + ` { color: red; }`, 0)
			if len(roundTrip) != 1 || len(roundTrip[0].selectors) != 1 {
				t.Fatalf("round-trip selector %q did not parse", serialized)
			}
			if !roundTrip[0].selectors[0].matches(node) {
				t.Errorf("round-trip selector %q did not match", serialized)
			}
			if got, want := selectorSpecificity(roundTrip[0].selectors[0]), selectorSpecificity(original[0].selectors[0]); got != want {
				t.Errorf("round-trip specificity = %+v, want %+v", got, want)
			}
			if got := computeNodeStyle(node, roundTrip)["color"]; got != "red" {
				t.Errorf("round-trip computed color = %q, want red", got)
			}
		})
	}
}


// TestCSSAttributeEscapedDelimiterRoundTrip verifies escaped delimiters in
// attribute names and quoted values survive canonical serialization.
func TestCSSAttributeEscapedDelimiterRoundTrip(t *testing.T) {
	node := &xhtml.Node{
		Type: xhtml.ElementNode,
		Data: "div",
		Attr: []xhtml.Attribute{
			{Key: "data]part", Val: "bracket"},
			{Key: "data)paren", Val: "paren"},
			{Key: `data"quote`, Val: "quote"},
			{Key: "data-state", Val: `value with ] and ) and " quote`},
			{Key: "data-path", Val: `path\to\file`},
		},
	}
	valid := []string{
			`[data\5d part="bracket"]`,
				`[data\29 paren="paren"]`,
					`[data\22 quote="quote"]`,
						`[data-state="value with \] and \) and \" quote"]`,
							`[data-path="path\\to\\file"]`,
	}
	for _, source := range valid {
		parsed := parseSelectorList(source)
		if len(parsed) != 1 || !parsed[0].matches(node) {
			t.Fatalf("original selector %q did not parse and match", source)
		}
		serialized := serializeCSSSelectorList(parsed)
		reparsed := parseSelectorList(serialized)
		if len(reparsed) != 1 || !reparsed[0].matches(node) {
			t.Errorf("round-trip selector %q did not match", serialized)
		}
	}
	for _, source := range []string{
				`[data-state="trailing\"]`,
					`[data\]`,
	} {
		if parsed := parseSelectorList(source); len(parsed) != 0 {
			t.Errorf("malformed selector %q returned %d selectors, want 0", source, len(parsed))
		}
	}
}


// TestCSSAttributeControlCharacterRoundTrip verifies escaped control code
// points decode and serialize safely while raw forbidden controls are rejected.
func TestCSSAttributeControlCharacterRoundTrip(t *testing.T) {
	node := &xhtml.Node{
		Type: xhtml.ElementNode,
		Data: "div",
		Attr: []xhtml.Attribute{
			{Key: "data\tstate", Val: "tab\tvalue"},
			{Key: "data\fstate", Val: "form\ffeed"},
			{Key: "data\x1fstate", Val: "unit\x1fseparator"},
		},
	}
	valid := []string{
				`[data\9 state="tab\9 value"]`,
					`[data\c state="form\c feed"]`,
						`[data\1f state="unit\1f separator"]`,
	}
	for _, source := range valid {
		parsed := parseSelectorList(source)
		if len(parsed) != 1 || !parsed[0].matches(node) {
			t.Fatalf("escaped control selector %q did not parse and match", source)
		}
		serialized := serializeCSSSelectorList(parsed)
		reparsed := parseSelectorList(serialized)
		if len(reparsed) != 1 || !reparsed[0].matches(node) {
			t.Errorf("round-trip selector %q did not match", serialized)
		}
		if got, want := selectorSpecificity(reparsed[0]), selectorSpecificity(parsed[0]); got != want {
			t.Errorf("round-trip specificity = %+v, want %+v", got, want)
		}
		rules := parseCSS(source+` { color: red; }`, 0)
		roundTripRules := parseCSS(serialized+` { color: red; }`, 0)
		if len(rules) != 1 || len(roundTripRules) != 1 {
			t.Fatalf("control-character cascade rules did not parse")
		}
		if got := computeNodeStyle(node, roundTripRules)["color"]; got != "red" {
			t.Errorf("round-trip computed color = %q, want red", got)
		}
	}
	for _, source := range []string{
				`[data-value="raw
newline"]`,
					"[data\tstate]",
		"[data-value=\"raw\rreturn\"]",
		"[data-value=\"raw\fformfeed\"]",
	} {
		if parsed := parseSelectorList(source); len(parsed) != 0 {
			t.Errorf("raw control selector %q returned %d selectors, want 0", source, len(parsed))
		}
	}
}


// TestCSSAttributeInvalidUTF8Handling verifies malformed UTF-8 is rejected
// safely while valid replacement-rune escapes remain round-trip compatible.
func TestCSSAttributeInvalidUTF8Handling(t *testing.T) {
	invalidName := `[data` + string([]byte{0xff}) + `="value"]`
	invalidValue := `[data-value="` + string([]byte{0xff}) + `"]`
	invalidEscapedValue := `[data-value="\\` + string([]byte{0xff}) + `"]`
	for _, source := range []string{invalidName, invalidValue, invalidEscapedValue} {
		if parsed := parseSelectorList(source); len(parsed) != 0 {
			t.Errorf("invalid UTF-8 selector %q returned %d selectors, want 0", source, len(parsed))
		}
	}

	node := &xhtml.Node{
		Type: xhtml.ElementNode,
		Data: "div",
		Attr: []xhtml.Attribute{{Key: "data-value", Val: "\uFFFD"}},
	}
	selector := `[data-value="\fffd "]`
	parsed := parseSelectorList(selector)
	if len(parsed) != 1 || !parsed[0].matches(node) {
		t.Fatalf("valid replacement-rune selector %q did not match", selector)
	}
	serialized := serializeCSSSelectorList(parsed)
	reparsed := parseSelectorList(serialized)
	if len(reparsed) != 1 || !reparsed[0].matches(node) {
		t.Errorf("replacement-rune round-trip selector %q did not match", serialized)
	}
}


func TestCSSAttributeInvalidUTF8AndReplacementRoundTrip(t *testing.T) {
	const replacement = "�"
	node := &xhtml.Node{
		Type: xhtml.ElementNode,
		Data: "div",
		Attr: []xhtml.Attribute{{
			Key: "data" + replacement + "name",
			Val: "value" + replacement,
		}},
	}
	for _, selector := range []string{
		`[data\0 name="value\0 "]`,
		`[data\110000 name="value\110000 "]`,
		`[data�name="value�"]`,
	} {
		parsed := parseSelectorList(selector)
		if len(parsed) != 1 || !parsed[0].matches(node) {
			t.Fatalf("replacement-rune selector %q did not parse and match", selector)
		}
		serialized := serializeCSSSelectorList(parsed)
		reparsed := parseSelectorList(serialized)
		if len(reparsed) != 1 || !reparsed[0].matches(node) {
			t.Errorf("replacement-rune round-trip %q did not match", serialized)
		}
		if got, want := selectorSpecificity(reparsed[0]), selectorSpecificity(parsed[0]); got != want {
			t.Errorf("replacement-rune round-trip specificity = %+v, want %+v", got, want)
		}
	}

	invalidName := string([]byte{'[', 'd', 'a', 't', 'a', 0xff, ']'})
	invalidValueBytes := append([]byte(`[data-value="`), 0xff)
	invalidValue := string(append(invalidValueBytes, []byte(`"]`)...))
	for _, malformed := range []string{invalidName, invalidValue} {
		selectors := parseSelectorList(malformed)
		if len(selectors) > 0 && selectors[0].matches(node) {
			t.Errorf("invalid UTF-8 selector %q unexpectedly matched", malformed)
		}
		if matchesCSSCompound(node, malformed) {
			t.Errorf("matchesCSSCompound accepted invalid UTF-8 selector %q", malformed)
		}
	}
}


func TestCSSNamespacedUnicodeAttributeRoundTrip(t *testing.T) {
	const namespaces = `@namespace u "urn:unicode"; @namespace o "urn:other";`
	node := &xhtml.Node{
		Type: xhtml.ElementNode,
		Data: "div",
		Attr: []xhtml.Attribute{
			{Namespace: "urn:unicode", Key: "café", Val: "accent"},
			{Namespace: "urn:other", Key: "café", Val: "other"},
			{Key: "café", Val: "plain"},
		},
	}
	cases := []struct {
		name     string
		selector string
	}{
		{name: "named namespace escaped local name", selector: `[u|caf\00e9="accent"]`},
		{name: "wildcard namespace escaped local name", selector: `[*|caf\00e9="accent"]`},
		{name: "empty namespace escaped local name", selector: `[|caf\00e9="plain"]`},
		{name: "functional list with two namespace URIs", selector: `:is([u|caf\00e9="accent"], [o|caf\00e9="other"])`},
		{name: "not list with named and empty namespace", selector: `:not([u|caf\00e9="missing"], [|caf\00e9="absent"])`},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			source := namespaces + tc.selector + ` { color: red; }`
			original := parseCSS(source, 0)
			if len(original) != 1 || len(original[0].selectors) != 1 {
				t.Fatalf("parseCSS(%q) did not return one selector rule", source)
			}
			if !original[0].selectors[0].matches(node) {
				t.Fatalf("original namespaced Unicode selector %q did not match", tc.selector)
			}

			serialized := serializeCSSSelectorList(original[0].selectors)
			roundTrip := parseCSS(namespaces+serialized+` { color: red; }`, 0)
			if len(roundTrip) != 1 || len(roundTrip[0].selectors) != 1 {
				t.Fatalf("round-trip selector %q did not parse", serialized)
			}
			if !roundTrip[0].selectors[0].matches(node) {
				t.Errorf("round-trip selector %q did not match", serialized)
			}
			if got, want := selectorSpecificity(roundTrip[0].selectors[0]), selectorSpecificity(original[0].selectors[0]); got != want {
				t.Errorf("round-trip specificity = %+v, want %+v", got, want)
			}
			if got := computeNodeStyle(node, roundTrip)["color"]; got != "red" {
				t.Errorf("round-trip computed color = %q, want red", got)
			}
		})
	}
}


func TestCSSNamespacedUnicodeAttributeValueRoundTrip(t *testing.T) {
	const namespaces = `@namespace u "urn:unicode";`
	cases := []struct {
		name     string
		value    string
		selector string
	}{
		{name: "literal Latin", value: "café", selector: `[u|data-label="café"]`},
		{name: "escaped Latin", value: "café", selector: `[u|data-label="caf\00e9"]`},
		{name: "literal CJK", value: "東京", selector: `[u|data-label="東京"]`},
		{name: "escaped CJK", value: "東京", selector: `[u|data-label="\6771\4eac "]`},
		{name: "literal combining mark", value: "e\u0301", selector: `[u|data-label="é"]`},
		{name: "escaped combining mark", value: "e\u0301", selector: `[u|data-label="e\0301 "]`},
		{name: "literal astral code point", value: "🚀", selector: `[u|data-label="🚀"]`},
		{name: "escaped astral code point", value: "🚀", selector: `[u|data-label="\1f680 "]`},
		{name: "replacement rune", value: "�", selector: `[u|data-label="\fffd "]`},
		{name: "nested functional selector", value: "東京🚀", selector: `:is([u|data-label="東京🚀"], [u|data-label="missing"])`},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			node := &xhtml.Node{
				Type: xhtml.ElementNode,
				Data: "div",
				Attr: []xhtml.Attribute{{Namespace: "urn:unicode", Key: "data-label", Val: tc.value}},
			}
			source := namespaces + tc.selector + ` { color: purple; }`
			original := parseCSS(source, 0)
			if len(original) != 1 || len(original[0].selectors) != 1 {
				t.Fatalf("parseCSS(%q) did not return one selector rule", source)
			}
			if !original[0].selectors[0].matches(node) {
				t.Fatalf("original namespaced Unicode value selector %q did not match %q", tc.selector, tc.value)
			}

			serialized := serializeCSSSelectorList(original[0].selectors)
			roundTrip := parseCSS(namespaces+serialized+` { color: purple; }`, 0)
			if len(roundTrip) != 1 || len(roundTrip[0].selectors) != 1 {
				t.Fatalf("round-trip selector %q did not parse", serialized)
			}
			if !roundTrip[0].selectors[0].matches(node) {
				t.Errorf("round-trip selector %q did not match %q", serialized, tc.value)
			}
			if got, want := selectorSpecificity(roundTrip[0].selectors[0]), selectorSpecificity(original[0].selectors[0]); got != want {
				t.Errorf("round-trip specificity = %+v, want %+v", got, want)
			}
			if got := computeNodeStyle(node, roundTrip)["color"]; got != "purple" {
				t.Errorf("round-trip computed color = %q, want purple", got)
			}
		})
	}
}


func TestCSSNamespacedAttributeASCIICaseSensitivity(t *testing.T) {
	const namespaces = `@namespace u "urn:unicode";`
	cases := []struct {
		name     string
		key      string
		elementNamespace string
		value    string
		selector string
		want     bool
	}{
		{name: "ASCII value folds with i flag", key: "data-label", value: "alpha", selector: `[u|data-label="ALPHA" i]`, want: true},
		{name: "ASCII value remains sensitive with s flag", key: "data-label", value: "alpha", selector: `[u|data-label="ALPHA" s]`, want: false},
		{name: "non-ASCII uppercase does not fold with i flag", key: "data-label", value: "café", selector: `[u|data-label="CAFÉ" i]`, want: false},
		{name: "ASCII portion folds while non-ASCII matches exactly", key: "data-label", value: "café", selector: `[u|data-label="CAFé" i]`, want: true},
		{name: "default value matching remains sensitive", key: "data-label", value: "café", selector: `[u|data-label="CAFÉ"]`, want: false},
		{name: "namespaced attribute name remains sensitive", key: "data-label", elementNamespace: "urn:foreign", value: "alpha", selector: `[u|DATA-LABEL="alpha" i]`, want: false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			node := &xhtml.Node{
				Type: xhtml.ElementNode,
				Data: "div",
				Namespace: tc.elementNamespace,
				Attr: []xhtml.Attribute{{Namespace: "urn:unicode", Key: tc.key, Val: tc.value}},
			}
			source := namespaces + tc.selector + ` { color: teal; }`
			original := parseCSS(source, 0)
			if len(original) != 1 || len(original[0].selectors) != 1 {
				t.Fatalf("parseCSS(%q) did not return one selector rule", source)
			}
			if got := original[0].selectors[0].matches(node); got != tc.want {
				t.Fatalf("original selector match = %t, want %t", got, tc.want)
			}

			serialized := serializeCSSSelectorList(original[0].selectors)
			roundTrip := parseCSS(namespaces+serialized+` { color: teal; }`, 0)
			if len(roundTrip) != 1 || len(roundTrip[0].selectors) != 1 {
				t.Fatalf("round-trip selector %q did not parse", serialized)
			}
			if got := roundTrip[0].selectors[0].matches(node); got != tc.want {
				t.Errorf("round-trip selector %q match = %t, want %t", serialized, got, tc.want)
			}
			if got, want := selectorSpecificity(roundTrip[0].selectors[0]), selectorSpecificity(original[0].selectors[0]); got != want {
				t.Errorf("round-trip specificity = %+v, want %+v", got, want)
			}
			if got := computeNodeStyle(node, roundTrip)["color"]; got != map[bool]string{true: "teal", false: "black"}[tc.want] {
				t.Errorf("round-trip computed color = %q, want match=%t", got, tc.want)
			}
		})
	}
}


func TestCSSNamespacedEscapedAttributeSelectorModifiers(t *testing.T) {
	const namespaces = `@namespace u "urn:unicode";`
	cases := []struct {
		name     string
		value    string
		selector string
		want     bool
	}{
		{name: "uppercase literal i modifier", value: "alpha", selector: `[u|data-label="ALPHA" I]`, want: true},
		{name: "escaped i modifier in quoted selector", value: "alpha", selector: `[u|data-label="ALPHA" \69 ]`, want: true},
		{name: "escaped s modifier in quoted selector", value: "alpha", selector: `[u|data-label="ALPHA" \73 ]`, want: false},
		{name: "escaped i modifier in unquoted selector", value: "alpha", selector: `[u|data-label=ALPHA \69 ]`, want: true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			node := &xhtml.Node{
				Type: xhtml.ElementNode,
				Data: "div",
				Attr: []xhtml.Attribute{{Namespace: "urn:unicode", Key: "data-label", Val: tc.value}},
			}
			source := namespaces + tc.selector + ` { color: navy; }`
			original := parseCSS(source, 0)
			if len(original) != 1 || len(original[0].selectors) != 1 {
				t.Fatalf("parseCSS(%q) did not return one selector rule", source)
			}
			if got := original[0].selectors[0].matches(node); got != tc.want {
				t.Fatalf("original selector match = %t, want %t", got, tc.want)
			}

			serialized := serializeCSSSelectorList(original[0].selectors)
			roundTrip := parseCSS(namespaces+serialized+` { color: navy; }`, 0)
			if len(roundTrip) != 1 || len(roundTrip[0].selectors) != 1 {
				t.Fatalf("round-trip selector %q did not parse", serialized)
			}
			if got := roundTrip[0].selectors[0].matches(node); got != tc.want {
				t.Errorf("round-trip selector %q match = %t, want %t", serialized, got, tc.want)
			}
			if got, want := selectorSpecificity(roundTrip[0].selectors[0]), selectorSpecificity(original[0].selectors[0]); got != want {
				t.Errorf("round-trip specificity = %+v, want %+v", got, want)
			}
			if got := computeNodeStyle(node, roundTrip)["color"]; got != map[bool]string{true: "navy", false: "black"}[tc.want] {
				t.Errorf("round-trip computed color = %q, want match=%t", got, tc.want)
			}
		})
	}
}


func TestCSSAttributeSelectorRejectsInvalidUTF8DuringNormalization(t *testing.T) {
	invalidQuoted := string(append([]byte(`[data-value="`), append([]byte{0xff}, []byte(`"]`)...)...))
	invalidEscaped := string(append([]byte(`[data-value="\\`), append([]byte{0xff}, []byte(`"]`)...)...))
	for _, selector := range []string{invalidQuoted, invalidEscaped} {
		if got := parseSelectorList(selector); len(got) != 0 {
			t.Errorf("parseSelectorList(%q) returned %d selectors, want 0", selector, len(got))
		}
		if matchesCSSCompound(&xhtml.Node{Type: xhtml.ElementNode, Data: "div"}, selector) {
			t.Errorf("matchesCSSCompound accepted invalid UTF-8 selector %q", selector)
		}
	}
}


func TestCSSAttributeSelectorCommentTokenBoundaries(t *testing.T) {
	const namespace = `@namespace xlink "http://www.w3.org/1999/xlink";`
	node := &xhtml.Node{
		Type: xhtml.ElementNode,
		Data: "use",
		Attr: []xhtml.Attribute{
			{Namespace: "http://www.w3.org/1999/xlink", Key: "href", Val: "#shape"},
			{Key: "data-value", Val: "literal /* .x */ A+B"},
		},
	}
	cases := []struct {
		name     string
		selector string
	}{
		{name: "comment before namespace separator", selector: `[xlink/**/|href="#shape"]`},
		{name: "comment after namespace separator", selector: `[xlink|/**/href="#shape"]`},
		{name: "comment before attribute operator", selector: `[xlink|href/**/="#shape"]`},
		{name: "comment-like text inside quoted value", selector: `[data-value="literal /* .x */ A\2b B"]`},
		{name: "comment boundaries in is list", selector: `:is([xlink/**/|href="#shape"], .fallback)`},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			source := namespace + tc.selector + ` { color: olive; }`
			rules := parseCSS(source, 0)
			if len(rules) != 1 || len(rules[0].selectors) != 1 {
				t.Fatalf("parseCSS(%q) did not return one selector rule", source)
			}
			if !rules[0].selectors[0].matches(node) {
				t.Fatalf("selector %q did not match", tc.selector)
			}
			serialized := serializeCSSSelectorList(rules[0].selectors)
			roundTrip := parseCSS(namespace+serialized+` { color: olive; }`, 0)
			if len(roundTrip) != 1 || len(roundTrip[0].selectors) != 1 || !roundTrip[0].selectors[0].matches(node) {
				t.Errorf("round-trip selector %q did not match", serialized)
			}
			if got := computeNodeStyle(node, roundTrip)["color"]; got != "olive" {
				t.Errorf("computed color = %q, want olive", got)
			}
		})
	}
}


func TestCSSFunctionalEscapedIdentifierRoundTrip(t *testing.T) {
	const className = `:has(x)#[].,>+~/(*)`
	const escapedClass = `.\:has\(x\)\#\[\]\.\,\>\+\~\/\(\*\)`
	node := &xhtml.Node{Type: xhtml.ElementNode, Data: "section"}
	child := &xhtml.Node{
		Type: xhtml.ElementNode,
		Data: "div",
		Attr: []xhtml.Attribute{{Key: "class", Val: className}},
	}
	node.AppendChild(child)
	node.AppendChild(&xhtml.Node{
		Type: xhtml.ElementNode,
		Data: "span",
		Attr: []xhtml.Attribute{{Key: "class", Val: "other"}},
	})

	selectors := []string{
		`section:has(> ` + escapedClass + `)`,
		`section:has(> :is(` + escapedClass + `))`,
		`section:has(> :not(.missing, ` + escapedClass + `))`,
	}
	for _, sourceSelector := range selectors {
		t.Run(sourceSelector, func(t *testing.T) {
			rules := parseCSS(sourceSelector+` { color: fuchsia; }`, 0)
			if len(rules) != 1 || len(rules[0].selectors) != 1 {
				t.Fatalf("parseCSS(%q) did not return one selector rule", sourceSelector)
			}
			if !rules[0].selectors[0].matches(node) {
				t.Fatalf("original selector %q did not match escaped class identifier", sourceSelector)
			}

			serialized := serializeCSSSelectorList(rules[0].selectors)
			roundTrip := parseCSS(serialized+` { color: fuchsia; }`, 0)
			if len(roundTrip) != 1 || len(roundTrip[0].selectors) != 1 {
				t.Fatalf("round-trip selector %q did not parse", serialized)
			}
			if !roundTrip[0].selectors[0].matches(node) {
				t.Errorf("round-trip selector %q did not match escaped class identifier", serialized)
			}
			if got, want := selectorSpecificity(roundTrip[0].selectors[0]), selectorSpecificity(rules[0].selectors[0]); got != want {
				t.Errorf("round-trip specificity = %+v, want %+v", got, want)
			}
			if got := computeNodeStyle(node, roundTrip)["color"]; got != "fuchsia" {
				t.Errorf("round-trip computed color = %q, want fuchsia", got)
			}
		})
	}
}

// TestCSSFunctionalEscapedIdentifierReplacementRoundTrip verifies CSS invalid
// code points in hexadecimal identifier escapes normalize to U+FFFD and remain
// matchable after nested functional-selector serialization.
func TestCSSFunctionalEscapedIdentifierReplacementRoundTrip(t *testing.T) {
	parent := &xhtml.Node{Type: xhtml.ElementNode, Data: "section"}
	child := &xhtml.Node{
		Type: xhtml.ElementNode,
		Data: "div",
		Attr: []xhtml.Attribute{{Key: "class", Val: "bad�"}},
	}
	parent.AppendChild(child)

	selectors := []string{
		`section:has(> .bad\0 )`,
		`section:has(> :is(.bad\110000, .fallback))`,
	}
	for _, sourceSelector := range selectors {
		t.Run(sourceSelector, func(t *testing.T) {
			rules := parseCSS(sourceSelector+` { color: purple; }`, 0)
			if len(rules) != 1 || len(rules[0].selectors) != 1 {
				t.Fatalf("parseCSS(%q) did not return one selector rule", sourceSelector)
			}
			if !rules[0].selectors[0].matches(parent) {
				t.Fatalf("original selector %q did not match replacement-character identifier", sourceSelector)
			}

			serialized := serializeCSSSelectorList(rules[0].selectors)
			roundTrip := parseCSS(serialized+` { color: purple; }`, 0)
			if len(roundTrip) != 1 || len(roundTrip[0].selectors) != 1 {
				t.Fatalf("round-trip selector %q did not parse", serialized)
			}
			if !roundTrip[0].selectors[0].matches(parent) {
				t.Errorf("round-trip selector %q did not match replacement-character identifier", serialized)
			}
			if got, want := selectorSpecificity(roundTrip[0].selectors[0]), selectorSpecificity(rules[0].selectors[0]); got != want {
				t.Errorf("round-trip specificity = %+v, want %+v", got, want)
			}
			if got := computeNodeStyle(parent, roundTrip)["color"]; got != "purple" {
				t.Errorf("round-trip computed color = %q, want purple", got)
			}
		})
	}
}

// TestCSSFunctionalSelectorListsRejectInvalidUTF8AccordingToForgivingMode
// verifies forgiving :is() recovery does not weaken the unforgiving :has() and
// :not() selector-list rules when an identifier contains invalid UTF-8.
func TestCSSFunctionalSelectorListsRejectInvalidUTF8AccordingToForgivingMode(t *testing.T) {
	invalid := string([]byte{0xff})
	node := &xhtml.Node{
		Type: xhtml.ElementNode,
		Data: "div",
		Attr: []xhtml.Attribute{{Key: "class", Val: "valid"}},
	}
	parent := &xhtml.Node{Type: xhtml.ElementNode, Data: "section"}
	parent.AppendChild(node)

	forgiving := parseSelectorList(":is(." + invalid + ", .valid)")
	if len(forgiving) != 1 || !forgiving[0].matches(node) {
		t.Fatalf("forgiving :is() did not retain its valid branch: %#v", forgiving)
	}

	for _, tc := range []struct {
		selector string
		target   *xhtml.Node
	}{
		{selector: ":has(> ." + invalid + ", > .valid)", target: parent},
		{selector: ":not(." + invalid + ", .valid)", target: node},
	} {
		for _, candidate := range parseSelectorList(tc.selector) {
			if candidate.matches(tc.target) {
				t.Errorf("unforgiving selector %q matched despite an invalid UTF-8 branch", tc.selector)
			}
		}
	}
}

// TestCSSWhereForgivesInvalidUTF8BranchesWithoutAddingSpecificity verifies
// :where() drops invalid UTF-8 branches and retains its zero-specificity rule.
func TestCSSWhereForgivesInvalidUTF8BranchesWithoutAddingSpecificity(t *testing.T) {
	invalid := string([]byte{0xff})
	node := &xhtml.Node{
		Type: xhtml.ElementNode,
		Data: "div",
		Attr: []xhtml.Attribute{{Key: "class", Val: "valid"}},
	}

	selector := ":where(." + invalid + ", .valid)"
	parsed := parseSelectorList(selector)
	if len(parsed) != 1 || !parsed[0].matches(node) {
		t.Fatalf("forgiving :where() did not retain its valid branch: %#v", parsed)
	}
	if got := selectorSpecificity(parsed[0]); got != (cssSpecificity{}) {
		t.Errorf(":where() specificity = %+v, want zero", got)
	}

	rules := parseCSS(selector+` { color: purple; } .valid { color: green; }`, 0)
	if got := computeNodeStyle(node, rules)["color"]; got != "green" {
		t.Errorf("computed color = %q, want green from the higher-specificity class rule", got)
	}
}

// TestCSSNestedForgivingSelectorListsDiscardInvalidFunctionalBranches verifies
// invalid nested unforgiving pseudo-class branches are discarded by an outer
// forgiving :is()/:where() list without losing its valid alternatives.
func TestCSSNestedForgivingSelectorListsDiscardInvalidFunctionalBranches(t *testing.T) {
	node := &xhtml.Node{
		Type: xhtml.ElementNode,
		Data: "div",
		Attr: []xhtml.Attribute{{Key: "class", Val: "valid"}},
	}

	cases := []struct {
		name        string
		selector    string
		wantSpec    cssSpecificity
	}{
		{
			name:     "is discards nested invalid not branch",
			selector: ":is(:not(.valid, ), .valid)",
			wantSpec: cssSpecificity{classes: 1},
		},
		{
			name:     "is discards nested invalid has branch",
			selector: ":is(:has(> .missing, >), .valid)",
			wantSpec: cssSpecificity{classes: 1},
		},
		{
			name:     "where discards nested invalid not branch",
			selector: ":where(:not(.valid, ), .valid)",
			wantSpec: cssSpecificity{},
		},
		{
			name:     "where discards nested invalid has branch",
			selector: ":where(:has(> .missing, >), .valid)",
			wantSpec: cssSpecificity{},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			parsed := parseSelectorList(tc.selector)
			if len(parsed) != 1 || !parsed[0].matches(node) {
				t.Fatalf("parseSelectorList(%q) did not retain a matching valid branch: %#v", tc.selector, parsed)
			}
			if got := selectorSpecificity(parsed[0]); got != tc.wantSpec {
				t.Errorf("specificity = %+v, want %+v", got, tc.wantSpec)
			}

			rules := parseCSS(tc.selector+` { color: teal; }`, 0)
			if len(rules) != 1 || !rules[0].selectors[0].matches(node) {
				t.Fatalf("parseCSS(%q) did not retain the valid branch", tc.selector)
			}
			if got := computeNodeStyle(node, rules)["color"]; got != "teal" {
				t.Errorf("computed color = %q, want teal", got)
			}
		})
	}
}

// TestCSSNthChildOfFilterPreservesNestedForgivingSelectorSemantics verifies
// :nth-child(... of ...) keeps the forgiving behavior of nested :is(), while
// the selector list directly following "of" remains unforgiving.
func TestCSSNthChildOfFilterPreservesNestedForgivingSelectorSemantics(t *testing.T) {
	invalid := string([]byte{0xff})
	parent := &xhtml.Node{Type: xhtml.ElementNode, Data: "ul"}
	first := &xhtml.Node{
		Type: xhtml.ElementNode,
		Data: "li",
		Attr: []xhtml.Attribute{{Key: "class", Val: "valid"}},
	}
	second := &xhtml.Node{
		Type: xhtml.ElementNode,
		Data: "li",
		Attr: []xhtml.Attribute{{Key: "class", Val: "valid"}},
	}
	parent.AppendChild(first)
	parent.AppendChild(second)

	nested := ":nth-child(1 of :is(." + invalid + ", .valid))"
	parsed := parseSelectorList(nested)
	if len(parsed) != 1 || !parsed[0].matches(first) || parsed[0].matches(second) {
		t.Fatalf("nested forgiving nth-child filter matched incorrectly: %#v", parsed)
	}
	if got, want := selectorSpecificity(parsed[0]), (cssSpecificity{classes: 2}); got != want {
		t.Errorf("nested nth-child specificity = %+v, want %+v", got, want)
	}

	// The "of" selector list itself is unforgiving: one invalid top-level
	// branch invalidates the complete nth-child selector.
	unforgiving := ":nth-child(1 of ." + invalid + ", .valid)"
	if got := parseSelectorList(unforgiving); len(got) != 0 {
		t.Errorf("invalid top-level nth-child filter branch produced selectors: %#v", got)
	}

	rules := parseCSS(nested+` { color: navy; }`, 0)
	if len(rules) != 1 || !rules[0].selectors[0].matches(first) {
		t.Fatalf("stylesheet parser did not retain valid nested nth-child filter")
	}
	if got := computeNodeStyle(first, rules)["color"]; got != "navy" {
		t.Errorf("computed color = %q, want navy", got)
	}
}

// TestCSSNthChildNestedForgivingFilterRoundTrip verifies normalization and
// serialization preserve nested forgiving-list recovery and specificity.
func TestCSSNthChildNestedForgivingFilterRoundTrip(t *testing.T) {
	invalid := string([]byte{0xff})
	parent := &xhtml.Node{Type: xhtml.ElementNode, Data: "ul"}
	first := &xhtml.Node{
		Type: xhtml.ElementNode,
		Data: "li",
		Attr: []xhtml.Attribute{{Key: "class", Val: "valid"}},
	}
	second := &xhtml.Node{
		Type: xhtml.ElementNode,
		Data: "li",
		Attr: []xhtml.Attribute{{Key: "class", Val: "valid"}},
	}
	parent.AppendChild(first)
	parent.AppendChild(second)

	source := ":nth-child(1 of :is(." + invalid + ", .valid))"
	original := parseCSS(source+` { color: maroon; }`, 0)
	if len(original) != 1 || !original[0].selectors[0].matches(first) {
		t.Fatalf("original nested nth-child selector did not match")
	}
	serialized := serializeCSSSelectorList(original[0].selectors)
	roundTrip := parseCSS(serialized+` { color: maroon; }`, 0)
	if len(roundTrip) != 1 || !roundTrip[0].selectors[0].matches(first) || roundTrip[0].selectors[0].matches(second) {
		t.Fatalf("round-trip selector %q changed filtered sibling matching", serialized)
	}
	if got, want := selectorSpecificity(roundTrip[0].selectors[0]), selectorSpecificity(original[0].selectors[0]); got != want {
		t.Errorf("round-trip specificity = %+v, want %+v", got, want)
	}
	if got := computeNodeStyle(first, roundTrip)["color"]; got != "maroon" {
		t.Errorf("round-trip computed color = %q, want maroon", got)
	}
}


func TestCSSSelectorSerializationIdempotence(t *testing.T) {
	parent := &xhtml.Node{Type: xhtml.ElementNode, Data: "section"}
	child := &xhtml.Node{
		Type: xhtml.ElementNode,
		Data: "div",
		Attr: []xhtml.Attribute{
			{Key: "class", Val: `:has(x)#[]`},
			{Key: "data-key", Val: "a+b"},
		},
	}
	parent.AppendChild(child)

	cases := []struct {
		name     string
		selector string
		target   *xhtml.Node
	}{
		{name: "escaped class in has", selector: `section:has(> .\:has\(x\)\#\[\])`, target: parent},
		{name: "escaped attribute name and value", selector: `div[data\2d key="a\2b b"]`, target: child},
		{name: "nested is with escaped class and attribute", selector: `section:has(> :is(.\:has\(x\)\#\[\], [data\2d key="a\2b b"]))`, target: parent},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rules := parseCSS(tc.selector+` { color: darkgreen; }`, 0)
			if len(rules) != 1 || len(rules[0].selectors) != 1 {
				t.Fatalf("parseCSS(%q) did not return one selector rule", tc.selector)
			}
			originalSpecificity := selectorSpecificity(rules[0].selectors[0])
			if !rules[0].selectors[0].matches(tc.target) {
				t.Fatalf("original selector %q did not match", tc.selector)
			}

			current := rules
			var canonical string
			for cycle := 0; cycle < 3; cycle++ {
				serialized := serializeCSSSelectorList(current[0].selectors)
				if cycle > 0 && serialized != canonical {
					t.Fatalf("serialization changed at cycle %d: got %q, want stable %q", cycle+1, serialized, canonical)
				}
				canonical = serialized
				current = parseCSS(serialized+` { color: darkgreen; }`, 0)
				if len(current) != 1 || len(current[0].selectors) != 1 {
					t.Fatalf("cycle %d selector %q did not parse", cycle+1, serialized)
				}
				if !current[0].selectors[0].matches(tc.target) {
					t.Errorf("cycle %d selector %q did not match", cycle+1, serialized)
				}
				if got := selectorSpecificity(current[0].selectors[0]); got != originalSpecificity {
					t.Errorf("cycle %d specificity = %+v, want %+v", cycle+1, got, originalSpecificity)
				}
				if got := computeNodeStyle(tc.target, current)["color"]; got != "darkgreen" {
					t.Errorf("cycle %d computed color = %q, want darkgreen", cycle+1, got)
				}
			}
		})
	}
}

// TestCSSNamespacedCommentSelectorSerializationIdempotence verifies comment
// token boundaries, namespace-qualified attributes, quoted comment markers,
// and escaped value characters remain stable across repeated serialization.
func TestCSSNamespacedCommentSelectorSerializationIdempotence(t *testing.T) {
	const namespace = `@namespace xlink "http://www.w3.org/1999/xlink";`
	node := &xhtml.Node{
		Type: xhtml.ElementNode,
		Data: "use",
		Attr: []xhtml.Attribute{
			{Namespace: "http://www.w3.org/1999/xlink", Key: "href", Val: "#shape"},
			{Key: "data-value", Val: "literal /* .x */ A+B"},
		},
	}
	sourceSelector := `:is([xlink/**/|href="#shape"], [data-value="literal /* .x */ A\2b B"])`
	current := parseCSS(namespace+sourceSelector+` { color: olive; }`, 0)
	if len(current) != 1 || len(current[0].selectors) != 1 {
		t.Fatalf("initial namespaced selector did not parse")
	}
	originalSpecificity := selectorSpecificity(current[0].selectors[0])
	if !current[0].selectors[0].matches(node) {
		t.Fatalf("initial namespaced selector did not match")
	}

	var canonical string
	for cycle := 0; cycle < 4; cycle++ {
		serialized := serializeCSSSelectorList(current[0].selectors)
		if cycle > 0 && serialized != canonical {
			t.Fatalf("serialization changed at cycle %d: got %q, want %q", cycle+1, serialized, canonical)
		}
		canonical = serialized
		current = parseCSS(namespace+serialized+` { color: olive; }`, 0)
		if len(current) != 1 || len(current[0].selectors) != 1 {
			t.Fatalf("cycle %d serialized selector %q did not parse", cycle+1, serialized)
		}
		if !current[0].selectors[0].matches(node) {
			t.Errorf("cycle %d selector %q did not match", cycle+1, serialized)
		}
		if got := selectorSpecificity(current[0].selectors[0]); got != originalSpecificity {
			t.Errorf("cycle %d specificity = %+v, want %+v", cycle+1, got, originalSpecificity)
		}
		if got := computeNodeStyle(node, current)["color"]; got != "olive" {
			t.Errorf("cycle %d computed color = %q, want olive", cycle+1, got)
		}
	}
}


func TestCSSNthLastChildNestedForgivingFilterRoundTrip(t *testing.T) {
	invalid := string([]byte{0xff})
	parent := &xhtml.Node{Type: xhtml.ElementNode, Data: "ul"}
	first := &xhtml.Node{
		Type: xhtml.ElementNode,
		Data: "li",
		Attr: []xhtml.Attribute{{Key: "class", Val: "valid"}},
	}
	last := &xhtml.Node{
		Type: xhtml.ElementNode,
		Data: "li",
		Attr: []xhtml.Attribute{{Key: "class", Val: "valid"}},
	}
	parent.AppendChild(first)
	parent.AppendChild(last)

	source := ":nth-last-child(1 of :is(." + invalid + ", .valid))"
	original := parseCSS(source+` { color: darkred; }`, 0)
	if len(original) != 1 || !original[0].selectors[0].matches(last) || original[0].selectors[0].matches(first) {
		t.Fatalf("original nested nth-last-child selector did not select only the last matching sibling")
	}
	serialized := serializeCSSSelectorList(original[0].selectors)
	roundTrip := parseCSS(serialized+` { color: darkred; }`, 0)
	if len(roundTrip) != 1 || !roundTrip[0].selectors[0].matches(last) || roundTrip[0].selectors[0].matches(first) {
		t.Fatalf("round-trip selector %q changed filtered last-child matching", serialized)
	}
	if got, want := selectorSpecificity(roundTrip[0].selectors[0]), selectorSpecificity(original[0].selectors[0]); got != want {
		t.Errorf("round-trip specificity = %+v, want %+v", got, want)
	}
	if got := computeNodeStyle(last, roundTrip)["color"]; got != "darkred" {
		t.Errorf("round-trip computed color = %q, want darkred", got)
	}
}

// TestCSSNthLastChildWhereFilterKeepsZeroSpecificity verifies :where() inside
// an :nth-last-child() of-filter does not contribute argument specificity and
// reverse sibling counting ignores non-matching siblings.
func TestCSSNthLastChildWhereFilterKeepsZeroSpecificity(t *testing.T) {
	parent := &xhtml.Node{Type: xhtml.ElementNode, Data: "ul"}
	children := []*xhtml.Node{
		{Type: xhtml.ElementNode, Data: "li", Attr: []xhtml.Attribute{{Key: "class", Val: "valid"}}},
		{Type: xhtml.ElementNode, Data: "li", Attr: []xhtml.Attribute{{Key: "class", Val: "skip"}}},
		{Type: xhtml.ElementNode, Data: "li", Attr: []xhtml.Attribute{{Key: "class", Val: "valid"}}},
		{Type: xhtml.ElementNode, Data: "li", Attr: []xhtml.Attribute{{Key: "class", Val: "valid"}}},
	}
	for _, child := range children {
		parent.AppendChild(child)
	}

	source := ":nth-last-child(2 of :where(.valid, .other))"
	original := parseCSS(source+` { color: indigo; }`, 0)
	if len(original) != 1 || len(original[0].selectors) != 1 {
		t.Fatalf("parseCSS(%q) did not return one selector", source)
	}
	selector := original[0].selectors[0]
	if !selector.matches(children[2]) || selector.matches(children[0]) || selector.matches(children[1]) || selector.matches(children[3]) {
		t.Fatalf("nth-last-child where-filter selected the wrong sibling")
	}
	if got, want := selectorSpecificity(selector), (cssSpecificity{classes: 1}); got != want {
		t.Errorf("specificity = %+v, want %+v (only :nth-last-child contributes)", got, want)
	}

	serialized := serializeCSSSelectorList(original[0].selectors)
	roundTrip := parseCSS(serialized+` { color: indigo; }`, 0)
	if len(roundTrip) != 1 || !roundTrip[0].selectors[0].matches(children[2]) || roundTrip[0].selectors[0].matches(children[3]) {
		t.Fatalf("round-trip selector %q changed reverse filtered sibling matching", serialized)
	}
	if got, want := selectorSpecificity(roundTrip[0].selectors[0]), (cssSpecificity{classes: 1}); got != want {
		t.Errorf("round-trip specificity = %+v, want %+v", got, want)
	}
	if got := computeNodeStyle(children[2], roundTrip)["color"]; got != "indigo" {
		t.Errorf("computed color = %q, want indigo", got)
	}
}


func TestCSSNthChildNamespaceAwareFunctionalFiltersRoundTrip(t *testing.T) {
	const namespaces = `@namespace x "urn:xlink";`
	list := &xhtml.Node{Type: xhtml.ElementNode, Data: "ul"}
	first := &xhtml.Node{
		Type: xhtml.ElementNode,
		Data: "li",
		Attr: []xhtml.Attribute{{Namespace: "urn:xlink", Key: "href", Val: "#shape"}},
	}
	second := &xhtml.Node{
		Type: xhtml.ElementNode,
		Data: "li",
		Attr: []xhtml.Attribute{{Key: "class", Val: "fallback"}},
	}
	list.AppendChild(first)
	list.AppendChild(second)

	source := namespaces + `
		li:nth-child(1 of :where([x|href], .fallback)) { color: red; }
		li:nth-child(1 of :is([x|href], .fallback)) { background-color: blue; }
		ul:has(> li:nth-child(1 of :is([x|href], .fallback))) { border-color: green; }`
	rules := parseCSS(source, 0)
	if len(rules) != 3 {
		t.Fatalf("parseCSS returned %d rules, want 3", len(rules))
	}
	if !rules[0].selectors[0].matches(first) || rules[0].selectors[0].matches(second) {
		t.Error(":where() namespace-aware nth-child filter selected the wrong sibling")
	}
	if !rules[1].selectors[0].matches(first) || rules[1].selectors[0].matches(second) {
		t.Error(":is() namespace-aware nth-child filter selected the wrong sibling")
	}
	if !rules[2].selectors[0].matches(list) {
		t.Error(":has() did not preserve namespace bindings in its nested nth-child filter")
	}

	wantSpecificities := []cssSpecificity{
		{classes: 1, types: 1},
		{classes: 2, types: 1},
		{classes: 2, types: 2},
	}
	for index, rule := range rules {
		if got := selectorSpecificity(rule.selectors[0]); got != wantSpecificities[index] {
			t.Errorf("rule %d specificity = %+v, want %+v", index, got, wantSpecificities[index])
		}
	}

	serialized := make([]string, len(rules))
	for i, rule := range rules {
		serialized[i] = serializeCSSSelectorList(rule.selectors)
	}
	roundTripSource := namespaces
	for _, selector := range serialized {
		roundTripSource += selector + ` { color: purple; }`
	}
	roundTrip := parseCSS(roundTripSource, 0)
	if len(roundTrip) != 3 {
		t.Fatalf("round-trip parseCSS returned %d rules, want 3", len(roundTrip))
	}
	if !roundTrip[0].selectors[0].matches(first) || roundTrip[0].selectors[0].matches(second) ||
		!roundTrip[1].selectors[0].matches(first) || roundTrip[1].selectors[0].matches(second) ||
		!roundTrip[2].selectors[0].matches(list) {
		t.Error("namespace-aware nth-child matching changed after parse/serialize/parse")
	}
	if got := computeNodeStyle(first, roundTrip)["color"]; got != "purple" {
		t.Errorf("round-trip first-child color = %q, want purple", got)
	}
	if got := computeNodeStyle(list, roundTrip)["color"]; got != "purple" {
		t.Errorf("round-trip list color = %q, want purple", got)
	}
}


func TestCSSNamespaceNthChildFunctionalFiltersRoundTrip(t *testing.T) {
	const namespaces = `@namespace svg "urn:svg"; @namespace math "urn:math"; @namespace xlink "urn:xlink";`
	parent := &xhtml.Node{Type: xhtml.ElementNode, Data: "g", Namespace: "urn:svg"}
	htmlRect := &xhtml.Node{Type: xhtml.ElementNode, Data: "rect"}
	mathRect := &xhtml.Node{
		Type: xhtml.ElementNode,
		Data: "rect",
		Namespace: "urn:math",
		Attr: []xhtml.Attribute{{Namespace: "urn:xlink", Key: "href", Val: "#math"}},
	}
	svgCircle := &xhtml.Node{
		Type: xhtml.ElementNode,
		Data: "circle",
		Namespace: "urn:svg",
		Attr: []xhtml.Attribute{{Namespace: "urn:xlink", Key: "href", Val: "#svg"}},
	}
	parent.AppendChild(htmlRect)
	parent.AppendChild(mathRect)
	parent.AppendChild(svgCircle)

	cases := []struct {
		name     string
		selector string
		target   *xhtml.Node
	}{
		{
			name: "nth-child is namespace filter",
			selector: `svg|circle:nth-child(2 of :is([xlink|href="#math"], [xlink|href="#svg"]))`,
			target: svgCircle,
		},
		{
			name: "nth-child where namespace filter",
			selector: `svg|circle:nth-child(2 of :where([xlink|href="#math"], [xlink|href="#svg"]))`,
			target: svgCircle,
		},
		{
			name: "has nested nth-child is namespace filter",
			selector: `svg|g:has(> svg|circle:nth-child(2 of :is([xlink|href="#math"], [xlink|href="#svg"])))`,
			target: parent,
		},
		{
			name: "has nested nth-child where namespace filter",
			selector: `svg|g:has(> svg|circle:nth-child(2 of :where([xlink|href="#math"], [xlink|href="#svg"])))`,
			target: parent,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			source := namespaces + tc.selector + ` { color: darkblue; }`
			original := parseCSS(source, 0)
			if len(original) != 1 || len(original[0].selectors) != 1 {
				t.Fatalf("parseCSS(%q) did not return one selector rule", source)
			}
			if !original[0].selectors[0].matches(tc.target) {
				t.Fatalf("original selector %q did not match", tc.selector)
			}

			serialized := serializeCSSSelectorList(original[0].selectors)
			roundTrip := parseCSS(namespaces+serialized+` { color: darkblue; }`, 0)
			if len(roundTrip) != 1 || len(roundTrip[0].selectors) != 1 {
				t.Fatalf("round-trip selector %q did not parse", serialized)
			}
			if !roundTrip[0].selectors[0].matches(tc.target) {
				t.Errorf("round-trip selector %q did not match", serialized)
			}
			if got, want := selectorSpecificity(roundTrip[0].selectors[0]), selectorSpecificity(original[0].selectors[0]); got != want {
				t.Errorf("round-trip specificity = %+v, want %+v", got, want)
			}
			if tc.name == "nth-child where namespace filter" || tc.name == "has nested nth-child where namespace filter" {
				if got := selectorSpecificity(roundTrip[0].selectors[0]).classes; got != 1 {
					t.Errorf(":where() filter specificity contribution = %d, want only the nth-child pseudo-class", got)
				}
			}
			if got := computeNodeStyle(tc.target, roundTrip)["color"]; got != "darkblue" {
				t.Errorf("round-trip computed color = %q, want darkblue", got)
			}
		})
	}
}

// TestCSSNamespaceNthLastChildFunctionalFilterRoundTrip verifies namespace
// bindings survive nested forgiving filters in reverse sibling indexing and
// when the same selector is evaluated through :has().
func TestCSSNamespaceNthLastChildFunctionalFilterRoundTrip(t *testing.T) {
	const namespaces = `@namespace svg "urn:svg"; @namespace xlink "urn:xlink";`
	parent := &xhtml.Node{Type: xhtml.ElementNode, Data: "g", Namespace: "urn:svg"}
	first := &xhtml.Node{
		Type: xhtml.ElementNode,
		Data: "rect",
		Namespace: "urn:svg",
		Attr: []xhtml.Attribute{{Namespace: "urn:xlink", Key: "href", Val: "#first"}},
	}
	middle := &xhtml.Node{Type: xhtml.ElementNode, Data: "circle", Namespace: "urn:svg"}
	last := &xhtml.Node{
		Type: xhtml.ElementNode,
		Data: "rect",
		Namespace: "urn:svg",
		Attr: []xhtml.Attribute{{Namespace: "urn:xlink", Key: "href", Val: "#last"}},
	}
	parent.AppendChild(first)
	parent.AppendChild(middle)
	parent.AppendChild(last)

	cases := []struct {
		name     string
		selector string
		target   *xhtml.Node
		wantSpec cssSpecificity
	}{
		{
			name: "where namespace filter",
			selector: `svg|rect:nth-last-child(1 of :where([xlink|href]))`,
			target: last,
			wantSpec: cssSpecificity{classes: 1, types: 1},
		},
		{
			name: "has nested is namespace filter",
			selector: `svg|g:has(> svg|rect:nth-last-child(1 of :is([xlink|href])))`,
			target: parent,
			wantSpec: cssSpecificity{classes: 2, types: 2},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			source := namespaces + tc.selector + ` { color: darkslateblue; }`
			original := parseCSS(source, 0)
			if len(original) != 1 || len(original[0].selectors) != 1 {
				t.Fatalf("parseCSS(%q) did not return one selector", source)
			}
			if !original[0].selectors[0].matches(tc.target) {
				t.Fatalf("original selector %q did not match", tc.selector)
			}
			if got := selectorSpecificity(original[0].selectors[0]); got != tc.wantSpec {
				t.Errorf("specificity = %+v, want %+v", got, tc.wantSpec)
			}

			serialized := serializeCSSSelectorList(original[0].selectors)
			roundTrip := parseCSS(namespaces+serialized+` { color: darkslateblue; }`, 0)
			if len(roundTrip) != 1 || !roundTrip[0].selectors[0].matches(tc.target) {
				t.Fatalf("round-trip selector %q did not match", serialized)
			}
			if got := selectorSpecificity(roundTrip[0].selectors[0]); got != tc.wantSpec {
				t.Errorf("round-trip specificity = %+v, want %+v", got, tc.wantSpec)
			}
			if got := computeNodeStyle(tc.target, roundTrip)["color"]; got != "darkslateblue" {
				t.Errorf("computed color = %q, want darkslateblue", got)
			}
		})
	}
}


// TestCSSNamespaceNthOfTypeSiblingIndex verifies nth-of-type sibling counting
// uses the expanded element type (namespace plus local name).
func TestCSSNamespaceNthOfTypeSiblingIndex(t *testing.T) {
	const namespaces = `@namespace svg "urn:svg"; @namespace math "urn:math";`
	parent := &xhtml.Node{Type: xhtml.ElementNode, Data: "g", Namespace: "urn:svg"}
	firstSVGRect := &xhtml.Node{Type: xhtml.ElementNode, Data: "rect", Namespace: "urn:svg"}
	mathRect := &xhtml.Node{Type: xhtml.ElementNode, Data: "rect", Namespace: "urn:math"}
	svgCircle := &xhtml.Node{Type: xhtml.ElementNode, Data: "circle", Namespace: "urn:svg"}
	lastSVGRect := &xhtml.Node{Type: xhtml.ElementNode, Data: "rect", Namespace: "urn:svg"}
	for _, child := range []*xhtml.Node{firstSVGRect, mathRect, svgCircle, lastSVGRect} {
		parent.AppendChild(child)
	}

	cases := []struct {
		name     string
		selector string
		target   *xhtml.Node
		wantSpec cssSpecificity
	}{
		{
			name:     "forward namespace-aware type index",
			selector: `svg|rect:nth-of-type(2)`,
			target:   lastSVGRect,
			wantSpec: cssSpecificity{classes: 1, types: 1},
		},
		{
			name:     "reverse namespace-aware type index",
			selector: `svg|rect:nth-last-of-type(1)`,
			target:   lastSVGRect,
			wantSpec: cssSpecificity{classes: 1, types: 1},
		},
		{
			name:     "has nested reverse namespace-aware type index",
			selector: `svg|g:has(> svg|rect:nth-last-of-type(1))`,
			target:   parent,
			wantSpec: cssSpecificity{classes: 1, types: 2},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			source := namespaces + tc.selector + ` { color: midnightblue; }`
			original := parseCSS(source, 0)
			if len(original) != 1 || len(original[0].selectors) != 1 {
				t.Fatalf("parseCSS(%q) did not return one selector", source)
			}
			selector := original[0].selectors[0]
			if !selector.matches(tc.target) {
				t.Fatalf("selector %q did not match its expected target", tc.selector)
			}
			if selector.matches(firstSVGRect) {
				t.Errorf("selector %q unexpectedly matched the first SVG rect", tc.selector)
			}
			if got := selectorSpecificity(selector); got != tc.wantSpec {
				t.Errorf("specificity = %+v, want %+v", got, tc.wantSpec)
			}

			serialized := serializeCSSSelectorList(original[0].selectors)
			roundTrip := parseCSS(namespaces+serialized+` { color: midnightblue; }`, 0)
			if len(roundTrip) != 1 || len(roundTrip[0].selectors) != 1 {
				t.Fatalf("round-trip selector %q did not parse", serialized)
			}
			if !roundTrip[0].selectors[0].matches(tc.target) {
				t.Errorf("round-trip selector %q did not match its expected target", serialized)
			}
			if got := selectorSpecificity(roundTrip[0].selectors[0]); got != tc.wantSpec {
				t.Errorf("round-trip specificity = %+v, want %+v", got, tc.wantSpec)
			}
			if got := computeNodeStyle(tc.target, roundTrip)["color"]; got != "midnightblue" {
				t.Errorf("round-trip computed color = %q, want midnightblue", got)
			}
		})
	}
}


func TestCSSNthFilterNamespaceCommentRoundTrip(t *testing.T) {
	const namespaces = `@namespace xlink "urn:xlink";`
	parent := &xhtml.Node{Type: xhtml.ElementNode, Data: "ul"}
	first := &xhtml.Node{
		Type: xhtml.ElementNode,
		Data: "li",
		Attr: []xhtml.Attribute{{Namespace: "urn:xlink", Key: "href", Val: "#first"}},
	}
	middle := &xhtml.Node{Type: xhtml.ElementNode, Data: "li"}
	last := &xhtml.Node{
		Type: xhtml.ElementNode,
		Data: "li",
		Attr: []xhtml.Attribute{{Namespace: "urn:xlink", Key: "href", Val: "#last/*literal*/"}},
	}
	parent.AppendChild(first)
	parent.AppendChild(middle)
	parent.AppendChild(last)

	cases := []struct {
		name     string
		selector string
		target   *xhtml.Node
	}{
		{
			name: "nth-child is filter with separator comment",
			selector: `li:nth-child(2 of :is([xlink/**/|href="#first"], [xlink/**/|href="#last/*literal*/"]))`,
			target: last,
		},
		{
			name: "nth-last-child where filter with separator comment",
			selector: `li:nth-last-child(1 of :where([xlink/**/|href="#last/*literal*/"]))`,
			target: last,
		},
		{
			name: "has nested nth-last-child where filter",
			selector: `ul:has(> li:nth-last-child(1 of :where([xlink/**/|href="#last/*literal*/"])))`,
			target: parent,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			source := namespaces + tc.selector + ` { color: midnightblue; }`
			original := parseCSS(source, 0)
			if len(original) != 1 || len(original[0].selectors) != 1 {
				t.Fatalf("parseCSS(%q) did not return one selector rule", source)
			}
			if !original[0].selectors[0].matches(tc.target) {
				t.Fatalf("original selector %q did not match", tc.selector)
			}

			serialized := serializeCSSSelectorList(original[0].selectors)
			roundTrip := parseCSS(namespaces+serialized+` { color: midnightblue; }`, 0)
			if len(roundTrip) != 1 || len(roundTrip[0].selectors) != 1 {
				t.Fatalf("round-trip selector %q did not parse", serialized)
			}
			if !roundTrip[0].selectors[0].matches(tc.target) {
				t.Errorf("round-trip selector %q did not match", serialized)
			}
			if got, want := selectorSpecificity(roundTrip[0].selectors[0]), selectorSpecificity(original[0].selectors[0]); got != want {
				t.Errorf("round-trip specificity = %+v, want %+v", got, want)
			}
			if got := computeNodeStyle(tc.target, roundTrip)["color"]; got != "midnightblue" {
				t.Errorf("round-trip computed color = %q, want midnightblue", got)
			}
		})
	}
}


// TestCSSDefaultAndWildcardNamespaceNthOfType verifies namespace wildcards and
// default namespace declarations do not change expanded-type sibling indexing.
func TestCSSDefaultAndWildcardNamespaceNthOfType(t *testing.T) {
	parent := &xhtml.Node{Type: xhtml.ElementNode, Data: "g", Namespace: "urn:svg"}
	firstSVGRect := &xhtml.Node{Type: xhtml.ElementNode, Data: "rect", Namespace: "urn:svg"}
	mathRect := &xhtml.Node{Type: xhtml.ElementNode, Data: "rect", Namespace: "urn:math"}
	lastSVGRect := &xhtml.Node{Type: xhtml.ElementNode, Data: "rect", Namespace: "urn:svg"}
	for _, child := range []*xhtml.Node{firstSVGRect, mathRect, lastSVGRect} {
		parent.AppendChild(child)
	}

	cases := []struct {
		name       string
		namespaces string
		selector   string
		target     *xhtml.Node
		wantSpec   cssSpecificity
	}{
		{
			name:       "wildcard namespace forward index",
			namespaces: ``,
			selector:   `*|rect:nth-of-type(2)`,
			target:     lastSVGRect,
			wantSpec:   cssSpecificity{classes: 1, types: 1},
		},
		{
			name:       "default namespace forward index",
			namespaces: `@namespace "urn:svg";`,
			selector:   `rect:nth-of-type(2)`,
			target:     lastSVGRect,
			wantSpec:   cssSpecificity{classes: 1, types: 1},
		},
		{
			name:       "default namespace reverse index through has",
			namespaces: `@namespace "urn:svg";`,
			selector:   `g:has(> rect:nth-last-of-type(1))`,
			target:     parent,
			wantSpec:   cssSpecificity{classes: 1, types: 2},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			source := tc.namespaces + tc.selector + ` { color: steelblue; }`
			original := parseCSS(source, 0)
			if len(original) != 1 || len(original[0].selectors) != 1 {
				t.Fatalf("parseCSS(%q) did not return one selector", source)
			}
			if !original[0].selectors[0].matches(tc.target) {
				t.Fatalf("selector %q did not match its expected target", tc.selector)
			}
			if got := selectorSpecificity(original[0].selectors[0]); got != tc.wantSpec {
				t.Errorf("specificity = %+v, want %+v", got, tc.wantSpec)
			}

			serialized := serializeCSSSelectorList(original[0].selectors)
			roundTrip := parseCSS(tc.namespaces+serialized+` { color: steelblue; }`, 0)
			if len(roundTrip) != 1 || !roundTrip[0].selectors[0].matches(tc.target) {
				t.Fatalf("round-trip selector %q did not match its expected target", serialized)
			}
			if got := selectorSpecificity(roundTrip[0].selectors[0]); got != tc.wantSpec {
				t.Errorf("round-trip specificity = %+v, want %+v", got, tc.wantSpec)
			}
			if got := computeNodeStyle(tc.target, roundTrip)["color"]; got != "steelblue" {
				t.Errorf("round-trip computed color = %q, want steelblue", got)
			}
		})
	}
}


// TestCSSNoNamespaceNthOfTypeSiblingIndex verifies explicit no-namespace
// type selectors count only siblings in the empty namespace.
func TestCSSNoNamespaceNthOfTypeSiblingIndex(t *testing.T) {
	parent := &xhtml.Node{Type: xhtml.ElementNode, Data: "g"}
	first := &xhtml.Node{Type: xhtml.ElementNode, Data: "rect"}
	svgRect := &xhtml.Node{Type: xhtml.ElementNode, Data: "rect", Namespace: "urn:svg"}
	mathRect := &xhtml.Node{Type: xhtml.ElementNode, Data: "rect", Namespace: "urn:math"}
	last := &xhtml.Node{Type: xhtml.ElementNode, Data: "rect"}
	for _, child := range []*xhtml.Node{first, svgRect, mathRect, last} {
		parent.AppendChild(child)
	}

	cases := []struct {
		name     string
		selector string
		target   *xhtml.Node
		wantSpec cssSpecificity
	}{
		{
			name:     "forward explicit no-namespace index",
			selector: `|rect:nth-of-type(2)`,
			target:   last,
			wantSpec: cssSpecificity{classes: 1, types: 1},
		},
		{
			name:     "reverse explicit no-namespace index",
			selector: `|rect:nth-last-of-type(1)`,
			target:   last,
			wantSpec: cssSpecificity{classes: 1, types: 1},
		},
		{
			name:     "has nested explicit no-namespace reverse index",
			selector: `|g:has(> |rect:nth-last-of-type(1))`,
			target:   parent,
			wantSpec: cssSpecificity{classes: 1, types: 2},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			source := tc.selector + ` { color: darkcyan; }`
			original := parseCSS(source, 0)
			if len(original) != 1 || len(original[0].selectors) != 1 {
				t.Fatalf("parseCSS(%q) did not return one selector", source)
			}
			if !original[0].selectors[0].matches(tc.target) {
				t.Fatalf("selector %q did not match its expected target", tc.selector)
			}
			if got := selectorSpecificity(original[0].selectors[0]); got != tc.wantSpec {
				t.Errorf("specificity = %+v, want %+v", got, tc.wantSpec)
			}

			serialized := serializeCSSSelectorList(original[0].selectors)
			roundTrip := parseCSS(serialized+` { color: darkcyan; }`, 0)
			if len(roundTrip) != 1 || !roundTrip[0].selectors[0].matches(tc.target) {
				t.Fatalf("round-trip selector %q did not match its expected target", serialized)
			}
			if got := selectorSpecificity(roundTrip[0].selectors[0]); got != tc.wantSpec {
				t.Errorf("round-trip specificity = %+v, want %+v", got, tc.wantSpec)
			}
			if got := computeNodeStyle(tc.target, roundTrip)["color"]; got != "darkcyan" {
				t.Errorf("round-trip computed color = %q, want darkcyan", got)
			}
		})
	}
}


func TestCSSNthChildWildcardAndEmptyNamespaceFiltersRoundTrip(t *testing.T) {
	list := &xhtml.Node{Type: xhtml.ElementNode, Data: "ul"}
	named := &xhtml.Node{
		Type: xhtml.ElementNode,
		Data: "li",
		Attr: []xhtml.Attribute{{Namespace: "urn:xlink", Key: "href", Val: "#named"}},
	}
	unnamespaced := &xhtml.Node{
		Type: xhtml.ElementNode,
		Data: "li",
		Attr: []xhtml.Attribute{{Key: "href", Val: "#plain"}},
	}
	otherNamespace := &xhtml.Node{
		Type: xhtml.ElementNode,
		Data: "li",
		Attr: []xhtml.Attribute{{Namespace: "urn:other", Key: "href", Val: "#other"}},
	}
	list.AppendChild(named)
	list.AppendChild(unnamespaced)
	list.AppendChild(otherNamespace)

	source := `
		li:nth-child(1 of :is([*|href])) { color: red; }
		li:nth-child(1 of :is([|href])) { background-color: blue; }
		ul:has(> li:nth-child(1 of :is([*|href]))) { border-color: green; }`
	rules := parseCSS(source, 0)
	if len(rules) != 3 {
		t.Fatalf("parseCSS returned %d rules, want 3", len(rules))
	}
	if !rules[0].selectors[0].matches(named) || rules[0].selectors[0].matches(unnamespaced) {
		t.Error("wildcard namespace filter did not select the first namespaced attribute sibling")
	}
	if !rules[1].selectors[0].matches(unnamespaced) || rules[1].selectors[0].matches(named) {
		t.Error("empty namespace filter did not select the first unnamespaced attribute sibling")
	}
	if !rules[2].selectors[0].matches(list) {
		t.Error(":has() did not preserve wildcard namespace matching in nth-child filter")
	}

	wantSpecificities := []cssSpecificity{
		{classes: 2, types: 1},
		{classes: 2, types: 1},
		{classes: 2, types: 2},
	}
	for index, rule := range rules {
		if got := selectorSpecificity(rule.selectors[0]); got != wantSpecificities[index] {
			t.Errorf("rule %d specificity = %+v, want %+v", index, got, wantSpecificities[index])
		}
	}

	roundTripSource := ""
	for _, rule := range rules {
		roundTripSource += serializeCSSSelectorList(rule.selectors) + ` { color: purple; }`
	}
	roundTrip := parseCSS(roundTripSource, 0)
	if len(roundTrip) != 3 {
		t.Fatalf("round-trip parseCSS returned %d rules, want 3", len(roundTrip))
	}
	if !roundTrip[0].selectors[0].matches(named) || roundTrip[0].selectors[0].matches(unnamespaced) ||
		!roundTrip[1].selectors[0].matches(unnamespaced) || roundTrip[1].selectors[0].matches(named) ||
		!roundTrip[2].selectors[0].matches(list) {
		t.Error("wildcard/empty namespace nth-child matching changed after parse/serialize/parse")
	}
	for _, target := range []*xhtml.Node{named, unnamespaced, list} {
		if got := computeNodeStyle(target, roundTrip)["color"]; got != "purple" {
			t.Errorf("round-trip computed color = %q, want purple", got)
		}
	}
}


// TestCSSNthAnBIntegerBoundaries exercises overflow-safe An+B arithmetic at
// the minimum signed int offset for forward and reverse structural indices.
func TestCSSNthAnBIntegerBoundaries(t *testing.T) {
	minInt := -int(^uint(0)>>1) - 1
	minOffset := fmt.Sprint(minInt)

	parent := &xhtml.Node{Type: xhtml.ElementNode, Data: "ul"}
	first := &xhtml.Node{Type: xhtml.ElementNode, Data: "li"}
	last := &xhtml.Node{Type: xhtml.ElementNode, Data: "li"}
	parent.AppendChild(first)
	parent.AppendChild(last)

	cases := []struct {
		name       string
		selector   string
		target     *xhtml.Node
		wantMatch  bool
		wantColor  string
	}{
		{
			name:      "minimum offset forward index",
			selector:  "li:nth-child(1n" + minOffset + ")",
			target:    first,
			wantMatch: true,
			wantColor: "darkgreen",
		},
		{
			name:      "minimum offset reverse index",
			selector:  "li:nth-last-child(1n" + minOffset + ")",
			target:    last,
			wantMatch: true,
			wantColor: "darkgreen",
		},
		{
			name:      "negative coefficient minimum offset no match",
			selector:  "li:nth-child(-1n" + minOffset + ")",
			target:    first,
			wantMatch: false,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			source := tc.selector + ` { color: darkgreen; }`
			rules := parseCSS(source, 0)
			if len(rules) != 1 || len(rules[0].selectors) != 1 {
				t.Fatalf("parseCSS(%q) did not return one selector rule", source)
			}
			selector := rules[0].selectors[0]
			if got := selector.matches(tc.target); got != tc.wantMatch {
				t.Fatalf("selector %q match = %v, want %v", tc.selector, got, tc.wantMatch)
			}
			if got, want := selectorSpecificity(selector), (cssSpecificity{classes: 1, types: 1}); got != want {
				t.Errorf("specificity = %+v, want %+v", got, want)
			}

			serialized := serializeCSSSelectorList(rules[0].selectors)
			roundTrip := parseCSS(serialized+` { color: darkgreen; }`, 0)
			if len(roundTrip) != 1 || len(roundTrip[0].selectors) != 1 {
				t.Fatalf("round-trip selector %q did not parse", serialized)
			}
			if got := roundTrip[0].selectors[0].matches(tc.target); got != tc.wantMatch {
				t.Errorf("round-trip match = %v, want %v", got, tc.wantMatch)
			}
			if got := selectorSpecificity(roundTrip[0].selectors[0]); got != (cssSpecificity{classes: 1, types: 1}) {
				t.Errorf("round-trip specificity = %+v, want {classes:1 types:1}", got)
			}
			gotColor := computeNodeStyle(tc.target, roundTrip)["color"]
			if tc.wantColor != "" && gotColor != tc.wantColor {
				t.Errorf("computed color = %q, want %q", gotColor, tc.wantColor)
			}
			if !tc.wantMatch && gotColor == "darkgreen" {
				t.Errorf("non-matching selector unexpectedly applied computed color")
			}
		})
	}
}


// TestCSSNthAnBSignWhitespaceNormalization covers valid coefficient and
// offset spellings and verifies serialization preserves their meaning.
func TestCSSNthAnBSignWhitespaceNormalization(t *testing.T) {
	parent := &xhtml.Node{Type: xhtml.ElementNode, Data: "ul"}
	children := make([]*xhtml.Node, 5)
	for i := range children {
		children[i] = &xhtml.Node{Type: xhtml.ElementNode, Data: "li"}
		parent.AppendChild(children[i])
	}

	cases := []struct {
		name      string
		formula   string
		canonical string
		position int
	}{
		{name: "implicit positive coefficient", formula: "n", canonical: "n", position: 2},
		{name: "explicit positive coefficient", formula: "+n", canonical: "+n", position: 2},
		{name: "negative coefficient with offset", formula: "-n+3", canonical: "-n+3", position: 2},
		{name: "whitespace before positive offset", formula: "2n + 1", canonical: "2n+1", position: 5},
		{name: "whitespace before negative offset", formula: "2n - 1", canonical: "2n-1", position: 3},
		{name: "zero coefficient", formula: "0n + 3", canonical: "0n+3", position: 3},
		{name: "integer-only formula", formula: "3", canonical: "3", position: 3},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			target := children[tc.position-1]
			source := "li:nth-child(" + tc.formula + ") { color: rebeccapurple; }"
			rules := parseCSS(source, 0)
			if len(rules) != 1 || len(rules[0].selectors) != 1 {
				t.Fatalf("parseCSS(%q) did not return one selector rule", source)
			}
			selector := rules[0].selectors[0]
			if !selector.matches(target) {
				t.Fatalf("selector %q did not match child at position %d", tc.formula, tc.position)
			}
			if got, want := selectorSpecificity(selector), (cssSpecificity{classes: 1, types: 1}); got != want {
				t.Errorf("specificity = %+v, want %+v", got, want)
			}

			serialized := serializeCSSSelectorList(rules[0].selectors)
			if !strings.Contains(serialized, tc.canonical) {
				t.Errorf("serialized selector %q does not contain canonical formula %q", serialized, tc.canonical)
			}
			roundTrip := parseCSS(serialized+` { color: rebeccapurple; }`, 0)
			if len(roundTrip) != 1 || !roundTrip[0].selectors[0].matches(target) {
				t.Fatalf("round-trip selector %q did not match child at position %d", serialized, tc.position)
			}
			if got := computeNodeStyle(target, roundTrip)["color"]; got != "rebeccapurple" {
				t.Errorf("round-trip computed color = %q, want rebeccapurple", got)
			}
		})
	}
}


func TestCSSNormalizeNthArgumentRejectsMalformedAnB(t *testing.T) {
	invalid := []string{
		"",
		"n+",
		"n-",
		"2n+-1",
		"2n 1",
		"2 n+1",
		"n of",
		"2n+1 of",
	}
	for _, source := range invalid {
		t.Run(fmt.Sprintf("invalid_%q", source), func(t *testing.T) {
			if got, ok := normalizeCSSNthArgument(source); ok {
				t.Errorf("normalizeCSSNthArgument(%q) = %q, want rejection", source, got)
			}
		})
	}
}

func TestCSSNormalizeNthArgumentAcceptsValidAnB(t *testing.T) {
	cases := []struct {
		source string
		want   string
	}{
		{source: "odd", want: "odd"},
		{source: "even", want: "even"},
		{source: "2n + 1", want: "2n+1"},
		{source: "n/**/+1", want: "n+1"},
		{source: "3", want: "3"},
		{source: "2n of .item", want: "2n of .item"},
	}
	for _, tc := range cases {
		t.Run(fmt.Sprintf("valid_%q", tc.source), func(t *testing.T) {
			got, ok := normalizeCSSNthArgument(tc.source)
			if !ok {
				t.Fatalf("normalizeCSSNthArgument(%q) rejected a valid argument", tc.source)
			}
			if got != tc.want {
				t.Errorf("normalizeCSSNthArgument(%q) = %q, want %q", tc.source, got, tc.want)
			}
		})
	}
}


func TestCSSNthOfTypeRejectsOfFilterClause(t *testing.T) {
	for _, name := range []string{"nth-of-type", "nth-last-of-type"} {
		t.Run(name, func(t *testing.T) {
			for _, selector := range []string{
				"li:" + name + "(2 of .active)",
				"li:" + name + "(odd of :is(.active, [data-label=\"of\"]))",
			} {
				if got := parseSelectorList(selector); len(got) != 0 {
					t.Errorf("parseSelectorList(%q) returned %d selectors, want rejection", selector, len(got))
				}
			}
			valid := "li:" + name + "(2)"
			if got := parseSelectorList(valid); len(got) != 1 {
				t.Errorf("parseSelectorList(%q) returned %d selectors, want 1", valid, len(got))
			}
		})
	}
}

func TestCSSNthChildOfClauseTokenBoundariesAndRoundTrip(t *testing.T) {
	cases := []struct {
		name       string
		argument   string
		want       string
		valid      bool
	}{
		{name: "nested filter with quoted of", argument: `2n of :is([data-label="of"], .active)`, want: `2n of :is([data-label="of"], .active)`, valid: true},
		{name: "comment whitespace around keyword", argument: `2n/**/ of/**/ .active`, want: `2n of .active`, valid: true},
		{name: "comment must not invent keyword boundary", argument: `2n/**/of .active`, valid: false},
		{name: "missing filter after keyword", argument: `2n of/**/`, valid: false},
		{name: "keyword without leading whitespace", argument: `2nof .active`, valid: false},
		{name: "keyword prefix is formula text", argument: `2n offer .active`, valid: false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := normalizeCSSNthArgument(tc.argument)
			if ok != tc.valid {
				t.Fatalf("normalizeCSSNthArgument(%q) valid=%v, want %v (normalized %q)", tc.argument, ok, tc.valid, got)
			}
			if tc.valid && got != tc.want {
				t.Errorf("normalizeCSSNthArgument(%q) = %q, want %q", tc.argument, got, tc.want)
			}
		})
	}
}

func TestCSSNthChildOfClauseNestedFilterComputedStyleRoundTrip(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><head><style>
		li:nth-child(2 of :is([data-label="of"], .active)) { color: darkslateblue; }
		li:nth-last-child(1 of :where([data-label="of"], .active)) { background-color: lavender; }
	</style></head><body><ul>
		<li data-label="of"></li>
		<li id="target" class="active"></li>
		<li></li>
	</ul></body></html>`))
	if err != nil {
		t.Fatal(err)
	}
	target := findCSSMatch(doc.root, "#target")
	if target == nil {
		t.Fatal("target element not found")
	}
	rules := parseCSS(`li:nth-child(2 of :is([data-label="of"], .active)) { color: darkslateblue; }`, 0)
	if len(rules) != 1 {
		t.Fatal("valid nth-child of-filter rule did not parse")
	}
	serialized := serializeCSSSelectorList(rules[0].selectors)
	roundTrip := parseCSS(serialized+` { color: darkslateblue; }`, 0)
	if len(roundTrip) != 1 || !roundTrip[0].selectors[0].matches(target) {
		t.Fatalf("round-trip selector %q did not match target", serialized)
	}
	style, err := doc.ComputedStyle("#target")
	if err != nil {
		t.Fatal(err)
	}
	if got, _ := style.Get("color"); got != "darkslateblue" {
		t.Errorf("computed color = %q, want darkslateblue", got)
	}
	if got, _ := style.Get("background-color"); got != "lavender" {
		t.Errorf("computed background-color = %q, want lavender", got)
	}
}


// TestCSSNthOfFiltersIgnoreNonElementSiblings verifies filtered forward and
// reverse indices count only matching element siblings, not text or comments.
func TestCSSNthOfFiltersIgnoreNonElementSiblings(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><head><style>
		li:nth-child(2 of :is(.eligible, [data-include])) { color: darkslateblue; }
		li:nth-last-child(1 of :where(.eligible, #never)) { background-color: lavender; }
	</style></head><body><ul id="items">
		<li id="first" class="eligible"></li><!-- ignored comment -->text
		<li id="ignored"></li>more text
		<li id="forward-target" class="eligible" data-include></li>
		<li id="last-eligible" class="eligible"></li>
	</ul></body></html>`))
	if err != nil {
		t.Fatal(err)
	}

	for _, tc := range []struct {
		selector string
		wantID   string
	}{
		{"li:nth-child(2 of :is(.eligible, [data-include]))", "forward-target"},
		{"li:nth-last-child(1 of :where(.eligible, #never))", "last-eligible"},
	} {
		t.Run(tc.wantID, func(t *testing.T) {
			got := findCSSMatch(doc.root, tc.selector)
			if got == nil || attribute(got, "id") != tc.wantID {
				t.Fatalf("%s matched %v, want id=%s", tc.selector, got, tc.wantID)
			}
			parsed := parseCSS(tc.selector+` { color: darkslateblue; }`, 0)
			if len(parsed) != 1 || len(parsed[0].selectors) != 1 {
				t.Fatalf("parseCSS(%q) did not return one selector", tc.selector)
			}
			serialized := serializeCSSSelectorList(parsed[0].selectors)
			roundTrip := parseCSS(serialized+` { color: darkslateblue; }`, 0)
			if len(roundTrip) != 1 || !roundTrip[0].selectors[0].matches(got) {
				t.Errorf("round-trip selector %q did not match id=%s", serialized, tc.wantID)
			}
			if gotSpec, wantSpec := selectorSpecificity(parsed[0].selectors[0]), (cssSpecificity{classes: 2, types: 1}); gotSpec != wantSpec && tc.wantID == "forward-target" {
				t.Errorf("specificity = %+v, want %+v", gotSpec, wantSpec)
			}
		})
	}

	if got := findCSSMatch(doc.root, "#ignored:nth-child(2 of .eligible)"); got != nil {
		t.Errorf("ineligible element unexpectedly matched filtered index: id=%s", attribute(got, "id"))
	}
	for selector, expected := range map[string][2]string{
		"#forward-target": {"color", "darkslateblue"},
		"#last-eligible":  {"background-color", "lavender"},
	} {
		property, want := expected[0], expected[1]
		style, err := doc.ComputedStyle(selector)
		if err != nil {
			t.Errorf("ComputedStyle(%q): %v", selector, err)
			continue
		}
		if got, _ := style.Get(property); got != want {
			t.Errorf("%s %s = %q, want %q", selector, property, got, want)
		}
	}
}


func TestCSSNthArgumentNormalizationIsIdempotent(t *testing.T) {
	for _, source := range []string{
		"odd",
		"even",
		"2n + 1",
		"-n + 3",
		"0n + 4",
		"2n/**/ of .active, .featured",
		`3 of :is(.active, [data-kind="a,b"])`,
		"2n of ul > li.active",
		`n/**/ of :where([title="of"], .selected)`,
	} {
		t.Run(source, func(t *testing.T) {
			first, ok := normalizeCSSNthArgument(source)
			if !ok {
				t.Fatalf("normalizeCSSNthArgument(%q) rejected valid input", source)
			}
			second, ok := normalizeCSSNthArgument(first)
			if !ok {
				t.Fatalf("normalizing canonical output %q failed", first)
			}
			if second != first {
				t.Errorf("normalization is not idempotent: first=%q second=%q", first, second)
			}
		})
	}
}

func FuzzCSSNthArgumentNormalizationIdempotence(f *testing.F) {
	for _, seed := range []string{
		"odd",
		"2n + 1",
		"-n + 3",
		"2n/**/ of .active",
		`3 of :is(.active, [data-kind="a,b"])`,
		"2n of ul > li.active",
		"2n of ",
		"2n/**/of .active",
		`n of [title="of, n+1"]`,
	} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, source string) {
		if len(source) > 2048 {
			t.Skip()
		}
		first, ok := normalizeCSSNthArgument(source)
		if !ok {
			return
		}
		second, secondOK := normalizeCSSNthArgument(first)
		if !secondOK || second != first {
			t.Fatalf("normalization is not idempotent for %q: first=%q second=%q valid=%v", source, first, second, secondOK)
		}
	})
}


func TestCSSNthOfFilterSupportsNestedHasForwardAndReverse(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><head><style>
		li:nth-child(2 of li:has(> span)) { color: darkslateblue; }
		li:nth-last-child(1 of li:has(span.marker)) { background-color: lavender; }
	</style></head><body><ul>
		<li id="first"><span></span></li>
		<li id="second"><span class="marker"></span></li>
		<li id="ignored"></li>
		<li id="last"><div><span class="marker"></span></div></li>
	</ul></body></html>`))
	if err != nil {
		t.Fatal(err)
	}

	cases := []struct {
		selector string
		wantID   string
		wantSpec cssSpecificity
	}{
		{
			selector: "li:nth-child(2 of li:has(> span))",
			wantID:   "second",
			wantSpec: cssSpecificity{classes: 1, types: 3},
		},
		{
			selector: "li:nth-last-child(1 of li:has(span.marker))",
			wantID:   "last",
			wantSpec: cssSpecificity{classes: 2, types: 3},
		},
	}
	for _, tc := range cases {
		t.Run(tc.wantID, func(t *testing.T) {
			got := findCSSMatch(doc.root, tc.selector)
			if got == nil || attribute(got, "id") != tc.wantID {
				t.Fatalf("%s matched %v, want id=%s", tc.selector, got, tc.wantID)
			}
			parsed := parseCSS(tc.selector+` { color: darkslateblue; }`, 0)
			if len(parsed) != 1 || len(parsed[0].selectors) != 1 {
				t.Fatalf("parseCSS(%q) did not return one selector", tc.selector)
			}
			if gotSpec := selectorSpecificity(parsed[0].selectors[0]); gotSpec != tc.wantSpec {
				t.Errorf("specificity = %+v, want %+v", gotSpec, tc.wantSpec)
			}
			serialized := serializeCSSSelectorList(parsed[0].selectors)
			roundTrip := parseCSS(serialized+` { color: darkslateblue; }`, 0)
			if len(roundTrip) != 1 || !roundTrip[0].selectors[0].matches(got) {
				t.Errorf("round-trip selector %q did not match id=%s", serialized, tc.wantID)
			}
		})
	}

	for selector, expected := range map[string][2]string{
		"#second": {"color", "darkslateblue"},
		"#last":   {"background-color", "lavender"},
	} {
		style, err := doc.ComputedStyle(selector)
		if err != nil {
			t.Errorf("ComputedStyle(%q): %v", selector, err)
			continue
		}
		if got, _ := style.Get(expected[0]); got != expected[1] {
			t.Errorf("%s %s = %q, want %q", selector, expected[0], got, expected[1])
		}
	}
}


func TestCSSNamespaceNestedHasInsideNthOfFilter(t *testing.T) {
	parent := &xhtml.Node{Type: xhtml.ElementNode, Data: "g", Namespace: "urn:svg"}
	first := &xhtml.Node{Type: xhtml.ElementNode, Data: "rect", Namespace: "urn:math"}
	wrongNamespace := &xhtml.Node{Type: xhtml.ElementNode, Data: "rect", Namespace: "urn:math"}
	last := &xhtml.Node{Type: xhtml.ElementNode, Data: "rect", Namespace: "urn:math"}
	first.AppendChild(&xhtml.Node{Type: xhtml.ElementNode, Data: "circle", Namespace: "urn:svg"})
	wrongNamespace.AppendChild(&xhtml.Node{Type: xhtml.ElementNode, Data: "circle", Namespace: "urn:math"})
	last.AppendChild(&xhtml.Node{Type: xhtml.ElementNode, Data: "circle", Namespace: "urn:svg"})
	parent.AppendChild(first)
	parent.AppendChild(wrongNamespace)
	parent.AppendChild(last)

	const namespaces = `@namespace svg "urn:svg"; @namespace math "urn:math";`
	selectors := []string{
		`svg|g > math|rect:nth-child(2 of math|rect:has(> svg|circle))`,
		`svg|g > math|rect:nth-last-child(1 of math|rect:has(> svg|circle))`,
	}
	for index, selector := range selectors {
		t.Run(fmt.Sprintf("direction_%d", index), func(t *testing.T) {
			rules := parseCSS(namespaces+selector+` { color: darkslateblue; }`, 0)
			if len(rules) != 1 || len(rules[0].selectors) != 1 {
				t.Fatalf("parseCSS(%q) did not return one selector", selector)
			}
			parsed := rules[0].selectors[0]
			if !parsed.matches(last) {
				t.Fatalf("selector %q did not match the last eligible MathML rect", selector)
			}
			if parsed.matches(first) {
				t.Errorf("selector %q unexpectedly matched the first eligible MathML rect", selector)
			}
			if parsed.matches(wrongNamespace) {
				t.Errorf("selector %q unexpectedly matched the MathML rect with a MathML circle", selector)
			}
			if got, want := selectorSpecificity(parsed), (cssSpecificity{classes: 1, types: 4}); got != want {
				t.Errorf("specificity = %+v, want %+v", got, want)
			}

			serialized := serializeCSSSelectorList(rules[0].selectors)
			roundTrip := parseCSS(namespaces+serialized+` { color: darkslateblue; }`, 0)
			if len(roundTrip) != 1 || !roundTrip[0].selectors[0].matches(last) {
				t.Fatalf("round-trip selector %q did not match the last eligible rect", serialized)
			}
			if got := computeNodeStyle(last, roundTrip)["color"]; got != "darkslateblue" {
				t.Errorf("round-trip computed color = %q, want darkslateblue", got)
			}
		})
	}
}


func TestCSSNthOfFilterSupportsSiblingRelativeHas(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><head><style>
		li:nth-child(2 of li:has(+ li.special)) { color: darkslateblue; }
		li:nth-last-child(1 of li:has(~ li.special)) { background-color: lavender; }
	</style></head><body><ul>
		<li id="first"></li>
		<li id="second" class="special"></li>
		<li id="third"></li>
		<li id="fourth" class="special"></li>
		<li id="fifth"></li>
	</ul></body></html>`))
	if err != nil {
		t.Fatal(err)
	}

	cases := []struct {
		selector string
		wantID   string
		wantSpec cssSpecificity
	}{
		{
			selector: "li:nth-child(2 of li:has(+ li.special))",
			wantID:   "third",
			wantSpec: cssSpecificity{classes: 2, types: 3},
		},
		{
			selector: "li:nth-last-child(1 of li:has(~ li.special))",
			wantID:   "third",
			wantSpec: cssSpecificity{classes: 2, types: 3},
		},
	}
	for _, tc := range cases {
		t.Run(tc.selector, func(t *testing.T) {
			got := findCSSMatch(doc.root, tc.selector)
			if got == nil || attribute(got, "id") != tc.wantID {
				t.Fatalf("%s matched %v, want id=%s", tc.selector, got, tc.wantID)
			}
			rules := parseCSS(tc.selector+` { color: darkslateblue; }`, 0)
			if len(rules) != 1 || len(rules[0].selectors) != 1 {
				t.Fatalf("parseCSS(%q) did not return one selector", tc.selector)
			}
			if gotSpec := selectorSpecificity(rules[0].selectors[0]); gotSpec != tc.wantSpec {
				t.Errorf("specificity = %+v, want %+v", gotSpec, tc.wantSpec)
			}
			serialized := serializeCSSSelectorList(rules[0].selectors)
			roundTrip := parseCSS(serialized+` { color: darkslateblue; }`, 0)
			if len(roundTrip) != 1 || !roundTrip[0].selectors[0].matches(got) {
				t.Errorf("round-trip selector %q did not match id=%s", serialized, tc.wantID)
			}
		})
	}

	style, err := doc.ComputedStyle("#third")
	if err != nil {
		t.Fatalf("ComputedStyle(#third): %v", err)
	}
	if got, _ := style.Get("color"); got != "darkslateblue" {
		t.Errorf("#third color = %q, want darkslateblue", got)
	}
	if got, _ := style.Get("background-color"); got != "lavender" {
		t.Errorf("#third background-color = %q, want lavender", got)
	}
}


func TestCSSNthFilterNestedHasUsesMaximumRelativeSpecificity(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><head><style>
		.target.active { color: red; }
		li:nth-child(1 of li:has(> .present, > #never)) { color: blue; }
	</style></head><body><ul>
		<li id="target" class="target active"><span class="present"></span></li>
	</ul></body></html>`))
	if err != nil {
		t.Fatal(err)
	}

	selectorText := "li:nth-child(1 of li:has(> .present, > #never))"
	rules := parseCSS(selectorText+` { color: blue; }`, 0)
	if len(rules) != 1 || len(rules[0].selectors) != 1 {
		t.Fatalf("parseCSS(%q) did not return one selector", selectorText)
	}
	selector := rules[0].selectors[0]
	target := findCSSMatch(doc.root, "#target")
	if target == nil || !selector.matches(target) {
		t.Fatal("nth filter with matching :has() branch did not match target")
	}
	wantSpecificity := cssSpecificity{ids: 1, classes: 1, types: 2}
	if got := selectorSpecificity(selector); got != wantSpecificity {
		t.Errorf("specificity = %+v, want %+v", got, wantSpecificity)
	}

	serialized := serializeCSSSelectorList(rules[0].selectors)
	roundTrip := parseCSS(serialized+` { color: blue; }`, 0)
	if len(roundTrip) != 1 || !roundTrip[0].selectors[0].matches(target) {
		t.Fatalf("round-trip selector %q did not match target", serialized)
	}
	if got := selectorSpecificity(roundTrip[0].selectors[0]); got != wantSpecificity {
		t.Errorf("round-trip specificity = %+v, want %+v", got, wantSpecificity)
	}

	style, err := doc.ComputedStyle("#target")
	if err != nil {
		t.Fatal(err)
	}
	if got, _ := style.Get("color"); got != "blue" {
		t.Errorf("nested :has() maximum-branch specificity produced color %q, want blue", got)
	}
}


func TestCSSStructuralPseudoClassesIgnoreInterleavedNonElementSiblings(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><head><style>
		#first:first-child { color: red; }
		#first:first-of-type { outline-color: blue; }
		#last:last-child { background-color: lavender; }
		#first:first-of-type { border-color: blue; }
		#last:last-of-type { outline-color: green; }
		#only:only-child { color: green; }
		ul:has(> li:last-of-type) { display: block; }
		:is(#first:first-child, #last:last-child) { font-weight: bold; }
		:where(#only:only-child) { opacity: 0.5; }
	</style></head><body>
		<ul id="list">leading text<!-- before first --> <li id="first">one</li>
			<span id="middle"></span><!-- between -->text<li id="last">two</li> trailing text
		</ul>
		<div id="single">text<!-- before only --><li id="only">solo</li><!-- after only -->text</div>
	</body></html>`))
	if err != nil {
		t.Fatal(err)
	}

	cases := []struct {
		selector string
		wantID   string
		wantSpec cssSpecificity
	}{
		{selector: "#first:first-child", wantID: "first", wantSpec: cssSpecificity{ids: 1, classes: 1}},
		{selector: "#last:last-child", wantID: "last", wantSpec: cssSpecificity{ids: 1, classes: 1}},
		{selector: "#first:first-of-type", wantID: "first", wantSpec: cssSpecificity{ids: 1, classes: 1}},
		{selector: "#last:last-of-type", wantID: "last", wantSpec: cssSpecificity{ids: 1, classes: 1}},
		{selector: "#only:only-child", wantID: "only", wantSpec: cssSpecificity{ids: 1, classes: 1}},
		{selector: "#only:only-of-type", wantID: "only", wantSpec: cssSpecificity{ids: 1, classes: 1}},
	}
	for _, tc := range cases {
		t.Run(tc.selector, func(t *testing.T) {
			selector := tc.selector
			got := findCSSMatch(doc.root, selector)
			if got == nil || attribute(got, "id") != tc.wantID {
				t.Fatalf("%s matched %v, want id=%s", selector, got, tc.wantID)
			}
			rules := parseCSS(selector+` { color: red; }`, 0)
			if len(rules) != 1 || len(rules[0].selectors) != 1 {
				t.Fatalf("parseCSS(%q) did not return one selector", selector)
			}
			if gotSpec := selectorSpecificity(rules[0].selectors[0]); gotSpec != tc.wantSpec {
				t.Errorf("specificity = %+v, want %+v", gotSpec, tc.wantSpec)
			}
			serialized := serializeCSSSelectorList(rules[0].selectors)
			roundTrip := parseCSS(serialized+` { color: red; }`, 0)
			if len(roundTrip) != 1 || !roundTrip[0].selectors[0].matches(got) {
				t.Errorf("round-trip selector %q did not match id=%s", serialized, tc.wantID)
			}
		})
	}

	for _, tc := range []struct {
		selector string
		property string
		want     string
	}{
		{"#first", "color", "red"},
		{"#last", "background-color", "lavender"},
		{"#first", "outline-color", "blue"},
		{"#last", "outline-color", "green"},
		{"#only", "color", "green"},
		{"#first", "font-weight", "bold"},
		{"#list", "display", "block"},
		{"#only", "opacity", "0.5"},
	} {
		style, err := doc.ComputedStyle(tc.selector)
		if err != nil {
			t.Errorf("ComputedStyle(%q): %v", tc.selector, err)
			continue
		}
		if got, _ := style.Get(tc.property); got != tc.want {
			t.Errorf("%s %s = %q, want %q", tc.selector, tc.property, got, tc.want)
		}
	}
}


func TestCSSNamespaceStructuralOfTypePseudoClasses(t *testing.T) {
	parent := &xhtml.Node{Type: xhtml.ElementNode, Data: "section"}
	nodes := []*xhtml.Node{
		{Type: xhtml.ElementNode, Data: "rect", Attr: []xhtml.Attribute{{Key: "id", Val: "html-first"}}},
		{Type: xhtml.ElementNode, Data: "rect", Namespace: "urn:svg", Attr: []xhtml.Attribute{{Key: "id", Val: "svg-first"}}},
		{Type: xhtml.ElementNode, Data: "rect", Namespace: "urn:math", Attr: []xhtml.Attribute{{Key: "id", Val: "math-only"}}},
		{Type: xhtml.ElementNode, Data: "rect", Namespace: "urn:svg", Attr: []xhtml.Attribute{{Key: "id", Val: "svg-last"}}},
		{Type: xhtml.ElementNode, Data: "rect", Attr: []xhtml.Attribute{{Key: "id", Val: "html-last"}}},
	}
	for _, node := range nodes {
		parent.AppendChild(node)
	}

	const namespaceRules = `@namespace html "urn:html"; @namespace svg "urn:svg"; @namespace math "urn:math";`
	cases := []struct {
		selector     string
		target       *xhtml.Node
		wantMatches  []int
		wantSpec     cssSpecificity
		property     string
		value        string
	}{
		{selector: `rect:first-of-type`, target: nodes[0], wantMatches: []int{0, 1, 2}, wantSpec: cssSpecificity{classes: 1, types: 1}, property: "color", value: "red"},
		{selector: `svg|rect:first-of-type`, target: nodes[1], wantMatches: []int{1}, wantSpec: cssSpecificity{classes: 1, types: 1}, property: "outline-color", value: "blue"},
		{selector: `math|rect:only-of-type`, target: nodes[2], wantMatches: []int{2}, wantSpec: cssSpecificity{classes: 1, types: 1}, property: "background-color", value: "lavender"},
		{selector: `svg|rect:last-of-type`, target: nodes[3], wantMatches: []int{3}, wantSpec: cssSpecificity{classes: 1, types: 1}, property: "border-color", value: "green"},
		{selector: `rect:last-of-type`, target: nodes[4], wantMatches: []int{2, 3, 4}, wantSpec: cssSpecificity{classes: 1, types: 1}, property: "fill", value: "orange"},
	}
	for _, tc := range cases {
		t.Run(tc.selector, func(t *testing.T) {
			rules := parseCSS(namespaceRules+tc.selector+` { `+tc.property+`: `+tc.value+`; }`, 0)
			if len(rules) != 1 || len(rules[0].selectors) != 1 {
				t.Fatalf("parseCSS(%q) did not return one selector", tc.selector)
			}
			selector := rules[0].selectors[0]
			if !selector.matches(tc.target) {
				t.Fatalf("selector %q did not match target %s", tc.selector, attribute(tc.target, "id"))
			}
			if got := selectorSpecificity(selector); got != tc.wantSpec {
				t.Errorf("specificity = %+v, want %+v", got, tc.wantSpec)
			}
			wantMatches := make(map[int]bool, len(tc.wantMatches))
			for _, index := range tc.wantMatches {
				wantMatches[index] = true
			}
			for index, other := range nodes {
				if got, want := selector.matches(other), wantMatches[index]; got != want {
					t.Errorf("selector %q matched %s in namespace %q = %v, want %v", tc.selector, attribute(other, "id"), other.Namespace, got, want)
				}
			}

			serialized := serializeCSSSelectorList(rules[0].selectors)
			roundTrip := parseCSS(namespaceRules+serialized+` { `+tc.property+`: `+tc.value+`; }`, 0)
			if len(roundTrip) != 1 || !roundTrip[0].selectors[0].matches(tc.target) {
				t.Errorf("round-trip selector %q did not match %s", serialized, attribute(tc.target, "id"))
			}
			if got := selectorSpecificity(roundTrip[0].selectors[0]); got != tc.wantSpec {
				t.Errorf("round-trip specificity = %+v, want %+v", got, tc.wantSpec)
			}
			if got := computeNodeStyle(tc.target, roundTrip)[tc.property]; got != tc.value {
				t.Errorf("computed %s = %q, want %q", tc.property, got, tc.value)
			}
		})
	}
}


func TestCSSStructuralFunctionalSelectorsMatchAndCascade(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><head><style>
		li { color: black; outline-color: purple; }
		.entry { color: blue; }
		li:where(:has(> .mark)) { color: green; }
		li:is(:has(> .mark), #never) { color: red; }
		:not(li:has(> .missing)) { background-color: lavender; }
		:where(li:first-child:has(> .mark)) { outline-color: orange; }
	</style></head><body><ul>
		<li id="a" class="entry"><span class="mark"></span></li>
		<li id="b" class="entry"><span class="mark"></span></li>
		<li id="c" class="entry"><span class="other"></span></li>
	</ul></body></html>`))
	if err != nil {
		t.Fatal(err)
	}

	cases := []struct {
		name       string
		selector   string
		wantIDs    []string
		wantSpec   cssSpecificity
	}{
		{
			name:     "where zeroes nested has specificity",
			selector: `li:where(:has(> .mark))`,
			wantIDs:  []string{"a", "b"},
			wantSpec: cssSpecificity{types: 1},
		},
		{
			name:     "is uses maximum branch specificity",
			selector: `li:is(:has(> .mark), #never)`,
			wantIDs:  []string{"a", "b"},
			wantSpec: cssSpecificity{ids: 1, types: 1},
		},
		{
			name:     "not uses nested has specificity",
			selector: `:not(li:has(> .missing))`,
			wantIDs:  []string{"a", "b", "c"},
			wantSpec: cssSpecificity{classes: 1, types: 1},
		},
		{
			name:     "where zeroes structural and has specificity",
			selector: `:where(li:first-child:has(> .mark))`,
			wantIDs:  []string{"a"},
			wantSpec: cssSpecificity{},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rules := parseCSS(tc.selector+` { color: red; }`, 0)
			if len(rules) != 1 || len(rules[0].selectors) != 1 {
				t.Fatalf("parseCSS(%q) did not return one selector", tc.selector)
			}
			selector := rules[0].selectors[0]
			if got := selectorSpecificity(selector); got != tc.wantSpec {
				t.Errorf("specificity = %+v, want %+v", got, tc.wantSpec)
			}

			want := make(map[string]bool, len(tc.wantIDs))
			for _, id := range tc.wantIDs {
				want[id] = true
			}
			for _, id := range []string{"a", "b", "c"} {
				node := findCSSMatch(doc.root, "#"+id)
				if node == nil {
					t.Fatalf("missing fixture node #%s", id)
				}
				if got := selector.matches(node); got != want[id] {
					t.Errorf("selector %q matched #%s = %v, want %v", tc.selector, id, got, want[id])
				}
			}

			serialized := serializeCSSSelectorList(rules[0].selectors)
			roundTrip := parseCSS(serialized+` { color: red; }`, 0)
			if len(roundTrip) != 1 || len(roundTrip[0].selectors) != 1 {
				t.Fatalf("round-trip selector %q did not parse", serialized)
			}
			if got := selectorSpecificity(roundTrip[0].selectors[0]); got != tc.wantSpec {
				t.Errorf("round-trip specificity = %+v, want %+v", got, tc.wantSpec)
			}
			for _, id := range []string{"a", "b", "c"} {
				node := findCSSMatch(doc.root, "#"+id)
				if got := roundTrip[0].selectors[0].matches(node); got != want[id] {
					t.Errorf("round-trip selector %q matched #%s = %v, want %v", serialized, id, got, want[id])
				}
			}
		})
	}

	for _, tc := range []struct {
		id       string
		color    string
		outline  string
	}{
		{id: "a", color: "red", outline: "purple"},
		{id: "b", color: "red", outline: "purple"},
		{id: "c", color: "blue", outline: "purple"},
	} {
		style, err := doc.ComputedStyle("#" + tc.id)
		if err != nil {
			t.Fatalf("ComputedStyle(#%s): %v", tc.id, err)
		}
		if got, _ := style.Get("color"); got != tc.color {
			t.Errorf("#%s color = %q, want %q", tc.id, got, tc.color)
		}
		if got, _ := style.Get("outline-color"); got != tc.outline {
			t.Errorf("#%s outline-color = %q, want %q", tc.id, got, tc.outline)
		}
		if got, _ := style.Get("background-color"); got != "lavender" {
			t.Errorf("#%s background-color = %q, want lavender", tc.id, got)
		}
	}
}


func TestCSSRootPseudoFunctionalSelectorsAndCascade(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><head><style>
		html { color: black; }
		:root { color: red; }
		:where(:root:first-child) { color: blue; }
		:is(:root, #never) { background-color: lavender; }
		body:not(:root) { outline-color: green; }
	</style></head><body><main id="content"></main></body></html>`))
	if err != nil {
		t.Fatal(err)
	}

	root := findCSSMatch(doc.root, "html")
	body := findCSSMatch(doc.root, "body")
	if root == nil || body == nil {
		t.Fatal("document root or body element missing")
	}

	cases := []struct {
		name     string
		selector string
		wantRoot bool
		wantBody bool
		wantSpec cssSpecificity
	}{
		{name: "root pseudo", selector: `:root`, wantRoot: true, wantSpec: cssSpecificity{classes: 1}},
		{name: "root first child", selector: `:root:first-child`, wantRoot: true, wantSpec: cssSpecificity{classes: 2}},
		{name: "is maximum branch", selector: `:is(:root, #never)`, wantRoot: true, wantSpec: cssSpecificity{ids: 1}},
		{name: "where zero specificity", selector: `:where(:root:first-child)`, wantRoot: true, wantSpec: cssSpecificity{}},
		{name: "not root", selector: `:not(:root)`, wantBody: true, wantSpec: cssSpecificity{classes: 1}},
		{name: "typed not root", selector: `body:not(:root)`, wantBody: true, wantSpec: cssSpecificity{classes: 1, types: 1}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rules := parseCSS(tc.selector+` { color: red; }`, 0)
			if len(rules) != 1 || len(rules[0].selectors) != 1 {
				t.Fatalf("parseCSS(%q) did not return one selector", tc.selector)
			}
			selector := rules[0].selectors[0]
			if got := selectorSpecificity(selector); got != tc.wantSpec {
				t.Errorf("specificity = %+v, want %+v", got, tc.wantSpec)
			}
			if got := selector.matches(root); got != tc.wantRoot {
				t.Errorf("selector %q matched document root = %v, want %v", tc.selector, got, tc.wantRoot)
			}
			if got := selector.matches(body); got != tc.wantBody {
				t.Errorf("selector %q matched body = %v, want %v", tc.selector, got, tc.wantBody)
			}

			serialized := serializeCSSSelectorList(rules[0].selectors)
			roundTrip := parseCSS(serialized+` { color: red; }`, 0)
			if len(roundTrip) != 1 || len(roundTrip[0].selectors) != 1 {
				t.Fatalf("round-trip selector %q did not parse", serialized)
			}
			if got := selectorSpecificity(roundTrip[0].selectors[0]); got != tc.wantSpec {
				t.Errorf("round-trip specificity = %+v, want %+v", got, tc.wantSpec)
			}
			if got := roundTrip[0].selectors[0].matches(root); got != tc.wantRoot {
				t.Errorf("round-trip selector %q matched document root = %v, want %v", serialized, got, tc.wantRoot)
			}
			if got := roundTrip[0].selectors[0].matches(body); got != tc.wantBody {
				t.Errorf("round-trip selector %q matched body = %v, want %v", serialized, got, tc.wantBody)
			}
		})
	}

	rootStyle, err := doc.ComputedStyle("html")
	if err != nil {
		t.Fatalf("ComputedStyle(html): %v", err)
	}
	if got, _ := rootStyle.Get("color"); got != "red" {
		t.Errorf("root color = %q, want red (:root outranks later zero-specificity :where())", got)
	}
	if got, _ := rootStyle.Get("background-color"); got != "lavender" {
		t.Errorf("root background-color = %q, want lavender", got)
	}

	bodyStyle, err := doc.ComputedStyle("body")
	if err != nil {
		t.Fatalf("ComputedStyle(body): %v", err)
	}
	if got, _ := bodyStyle.Get("outline-color"); got != "green" {
		t.Errorf("body outline-color = %q, want green", got)
	}
}


func TestCSSEmptyPseudoClassFunctionalSelectorsAndCascade(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><head><style>
		div:empty { color: red; }
		div:where(:empty) { outline-color: green; }
		div:not(:empty) { background-color: lavender; }
		div:is(:empty) { border-top-color: blue; }
	</style></head><body>
		<div id="empty"></div>
		<div id="comment"><!-- ignored by :empty --></div>
		<div id="whitespace"> </div>
		<div id="text">content</div>
		<div id="element"><span></span></div>
	</body></html>`))
	if err != nil {
		t.Fatal(err)
	}

	cases := []struct {
		id       string
		wantEmpty bool
	}{
		{id: "empty", wantEmpty: true},
		{id: "comment", wantEmpty: true},
		{id: "whitespace", wantEmpty: false},
		{id: "text", wantEmpty: false},
		{id: "element", wantEmpty: false},
	}
	for _, tc := range cases {
		t.Run(tc.id, func(t *testing.T) {
			node := findCSSMatch(doc.root, "#"+tc.id)
			if node == nil {
				t.Fatalf("missing fixture node #%s", tc.id)
			}
			for _, selectorText := range []string{":empty", ":where(:empty)", ":is(:empty)"} {
				rules := parseCSS(selectorText+` { color: red; }`, 0)
				if len(rules) != 1 || len(rules[0].selectors) != 1 {
					t.Fatalf("parseCSS(%q) did not return one selector", selectorText)
				}
				selector := rules[0].selectors[0]
				if got := selector.matches(node); got != tc.wantEmpty {
					t.Errorf("%s matched #%s = %v, want %v", selectorText, tc.id, got, tc.wantEmpty)
				}
				serialized := serializeCSSSelectorList(rules[0].selectors)
				roundTrip := parseCSS(serialized+` { color: red; }`, 0)
				if len(roundTrip) != 1 || selectorSpecificity(roundTrip[0].selectors[0]) != selectorSpecificity(selector) {
					t.Errorf("round-trip selector %q changed parse or specificity", serialized)
				}
				if got := roundTrip[0].selectors[0].matches(node); got != tc.wantEmpty {
					t.Errorf("round-trip %s matched #%s = %v, want %v", serialized, tc.id, got, tc.wantEmpty)
				}
			}
		})
	}

	for _, tc := range []struct {
		id              string
		color           string
		outline         string
		background      string
		borderTopColor  string
	}{
		{id: "empty", color: "red", outline: "green", background: "transparent", borderTopColor: "blue"},
		{id: "comment", color: "red", outline: "green", background: "transparent", borderTopColor: "blue"},
		{id: "whitespace", color: "black", outline: "", background: "lavender", borderTopColor: ""},
		{id: "text", color: "black", outline: "", background: "lavender", borderTopColor: ""},
		{id: "element", color: "black", outline: "", background: "lavender", borderTopColor: ""},
	} {
		style, err := doc.ComputedStyle("#" + tc.id)
		if err != nil {
			t.Fatalf("ComputedStyle(#%s): %v", tc.id, err)
		}
		for property, want := range map[string]string{
			"color": tc.color,
			"outline-color": tc.outline,
			"background-color": tc.background,
			"border-top-color": tc.borderTopColor,
		} {
			if got, _ := style.Get(property); got != want {
				t.Errorf("#%s %s = %q, want %q", tc.id, property, got, want)
			}
		}
	}
}


func TestCSSLangFunctionalSelectorsAndCascade(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><head><style>
		p:is(:lang(en), #never) { color: red; }
		p:where(:lang(en)) { outline-color: green; }
		p:not(:lang(fr)) { background-color: lavender; }
	</style></head><body>
		<section lang="en-US"><p id="inherited"></p><p id="empty" lang=""></p></section>
		<p id="french" lang="fr-CA"></p>
		<p id="xml" xml:lang="es"></p>
	</body></html>`))
	if err != nil {
		t.Fatal(err)
	}

	cases := []struct {
		selector string
		wantIDs []string
		wantSpec cssSpecificity
	}{
		{selector: `p:is(:lang(en), #never)`, wantIDs: []string{"inherited"}, wantSpec: cssSpecificity{ids: 1, types: 1}},
		{selector: `p:where(:lang(en))`, wantIDs: []string{"inherited"}, wantSpec: cssSpecificity{types: 1}},
		{selector: `p:not(:lang(fr))`, wantIDs: []string{"inherited", "empty", "xml"}, wantSpec: cssSpecificity{classes: 1, types: 1}},
	}
	for _, tc := range cases {
		rules := parseCSS(tc.selector+` { color: red; }`, 0)
		if len(rules) != 1 || len(rules[0].selectors) != 1 {
			t.Fatalf("parseCSS(%q) did not return one selector", tc.selector)
		}
		selector := rules[0].selectors[0]
		if got := selectorSpecificity(selector); got != tc.wantSpec {
			t.Errorf("%q specificity = %+v, want %+v", tc.selector, got, tc.wantSpec)
		}
		want := make(map[string]bool, len(tc.wantIDs))
		for _, id := range tc.wantIDs { want[id] = true }
		for _, id := range []string{"inherited", "empty", "french", "xml"} {
			node := findCSSMatch(doc.root, "#"+id)
			if node == nil { t.Fatalf("missing fixture #%s", id) }
			if got := selector.matches(node); got != want[id] {
				t.Errorf("%q matched #%s = %v, want %v", tc.selector, id, got, want[id])
			}
		}
		serialized := serializeCSSSelectorList(rules[0].selectors)
		roundTrip := parseCSS(serialized+` { color: red; }`, 0)
		if len(roundTrip) != 1 || selectorSpecificity(roundTrip[0].selectors[0]) != tc.wantSpec {
			t.Errorf("round-trip %q changed parse or specificity", serialized)
		}
		for _, id := range []string{"inherited", "empty", "french", "xml"} {
			node := findCSSMatch(doc.root, "#"+id)
			if got := roundTrip[0].selectors[0].matches(node); got != want[id] {
				t.Errorf("round-trip %q matched #%s = %v, want %v", serialized, id, got, want[id])
			}
		}
	}

	for _, tc := range []struct { id, color, outline, background string }{
		{id: "inherited", color: "red", outline: "green", background: "lavender"},
		{id: "empty", color: "black", outline: "", background: "lavender"},
		{id: "french", color: "black", outline: "", background: "transparent"},
		{id: "xml", color: "black", outline: "", background: "lavender"},
	} {
		style, err := doc.ComputedStyle("#"+tc.id)
		if err != nil { t.Fatalf("ComputedStyle(#%s): %v", tc.id, err) }
		for property, want := range map[string]string{"color": tc.color, "outline-color": tc.outline, "background-color": tc.background} {
			if got, _ := style.Get(property); got != want {
				t.Errorf("#%s %s = %q, want %q", tc.id, property, got, want)
			}
		}
	}
}


func TestCSSFormStateFunctionalSelectorsAndCascade(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><head><style>
		input:is(:required, :disabled) { color: red; }
		input:where(:optional) { outline-color: green; }
		input:not(:disabled) { background-color: lavender; }
	</style></head><body>
		<input id="required" required="">
		<input id="optional">
		<input id="disabled" disabled="">
	</body></html>`))
	if err != nil {
		t.Fatal(err)
	}

	cases := []struct {
		selector string
		wantID string
		wantSpecificity cssSpecificity
	}{
		{selector: `#required:is(:required, :disabled)`, wantID: "required", wantSpecificity: cssSpecificity{ids: 1, classes: 1}},
		{selector: `#optional:where(:optional, :enabled)`, wantID: "optional", wantSpecificity: cssSpecificity{ids: 1}},
		{selector: `#disabled:not(:enabled)`, wantID: "disabled", wantSpecificity: cssSpecificity{ids: 1, classes: 1}},
	}
	for _, tc := range cases {
		rules := parseCSS(tc.selector+` { color: red; }`, 0)
		if len(rules) != 1 || len(rules[0].selectors) != 1 {
			t.Fatalf("parseCSS(%q) did not return one selector", tc.selector)
		}
		selector := rules[0].selectors[0]
		if got := selectorSpecificity(selector); got != tc.wantSpecificity {
			t.Errorf("%q specificity = %+v, want %+v", tc.selector, got, tc.wantSpecificity)
		}
		for _, id := range []string{"required", "optional", "disabled"} {
			node := findCSSMatch(doc.root, "#"+id)
			if node == nil { t.Fatalf("missing fixture #%s", id) }
			want := id == tc.wantID
			if got := selector.matches(node); got != want {
				t.Errorf("%q matched #%s = %v, want %v", tc.selector, id, got, want)
			}
		}
		serialized := serializeCSSSelectorList(rules[0].selectors)
		roundTrip := parseCSS(serialized+` { color: red; }`, 0)
		if len(roundTrip) != 1 || selectorSpecificity(roundTrip[0].selectors[0]) != tc.wantSpecificity {
			t.Errorf("round-trip %q changed parse or specificity", serialized)
			continue
		}
		for _, id := range []string{"required", "optional", "disabled"} {
			node := findCSSMatch(doc.root, "#"+id)
			if got := roundTrip[0].selectors[0].matches(node); got != (id == tc.wantID) {
				t.Errorf("round-trip %q matched #%s = %v, want %v", serialized, id, got, id == tc.wantID)
			}
		}
	}

	for _, tc := range []struct { id, color, outline, background string }{
		{id: "required", color: "red", outline: "", background: "lavender"},
		{id: "optional", color: "black", outline: "green", background: "lavender"},
		{id: "disabled", color: "red", outline: "green", background: "transparent"},
	} {
		style, err := doc.ComputedStyle("#"+tc.id)
		if err != nil { t.Fatalf("ComputedStyle(#%s): %v", tc.id, err) }
		for property, want := range map[string]string{"color": tc.color, "outline-color": tc.outline, "background-color": tc.background} {
			if got, _ := style.Get(property); got != want {
				t.Errorf("#%s %s = %q, want %q", tc.id, property, got, want)
			}
		}
	}
}


func TestCSSFormStatePseudosInHasAndNthFilters(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><head><style>
		#group:has(> input:required) { color: red; }
		input:nth-child(2 of :is(:required, :disabled)) { outline-color: green; }
	</style></head><body>
		<div id="group">
			<input id="required" required="">
			<input id="disabled" disabled="">
			<input id="optional">
		</div>
	</body></html>`))
	if err != nil { t.Fatal(err) }

	cases := []struct { selector string; wantID string; wantSpecificity cssSpecificity }{
		{selector: `#group:has(> input:is(:required, :disabled))`, wantID: "group", wantSpecificity: cssSpecificity{ids: 1, classes: 1, types: 1}},
		{selector: `input:nth-child(1 of :required, :disabled)`, wantID: "required", wantSpecificity: cssSpecificity{classes: 2, types: 1}},
		{selector: `input:nth-child(2 of :is(:required, :disabled))`, wantID: "disabled", wantSpecificity: cssSpecificity{classes: 2, types: 1}},
	}
	for _, tc := range cases {
		rules := parseCSS(tc.selector+` { color: red; }`, 0)
		if len(rules) != 1 || len(rules[0].selectors) != 1 { t.Fatalf("parseCSS(%q) did not return one selector", tc.selector) }
		selector := rules[0].selectors[0]
		if got := selectorSpecificity(selector); got != tc.wantSpecificity {
			t.Errorf("%q specificity = %+v, want %+v", tc.selector, got, tc.wantSpecificity)
		}
		for _, id := range []string{"group", "required", "disabled", "optional"} {
			node := findCSSMatch(doc.root, "#"+id)
			if node == nil { t.Fatalf("missing fixture #%s", id) }
			want := id == tc.wantID
			if got := selector.matches(node); got != want { t.Errorf("%q matched #%s = %v, want %v", tc.selector, id, got, want) }
		}
		serialized := serializeCSSSelectorList(rules[0].selectors)
		roundTrip := parseCSS(serialized+` { color: red; }`, 0)
		if len(roundTrip) != 1 || selectorSpecificity(roundTrip[0].selectors[0]) != tc.wantSpecificity {
			t.Errorf("round-trip %q changed parse or specificity", serialized)
			continue
		}
		for _, id := range []string{"group", "required", "disabled", "optional"} {
			node := findCSSMatch(doc.root, "#"+id)
			if got := roundTrip[0].selectors[0].matches(node); got != (id == tc.wantID) {
				t.Errorf("round-trip %q matched #%s = %v, want %v", serialized, id, got, id == tc.wantID)
			}
		}
	}

	groupStyle, err := doc.ComputedStyle("#group")
	if err != nil { t.Fatal(err) }
	if got, _ := groupStyle.Get("color"); got != "red" { t.Errorf("#group color = %q, want red", got) }
	disabledStyle, err := doc.ComputedStyle("#disabled")
	if err != nil { t.Fatal(err) }
	if got, _ := disabledStyle.Get("outline-color"); got != "green" { t.Errorf("#disabled outline-color = %q, want green", got) }
}


func TestCSSValidityAndRangeFunctionalSelectorsAndCascade(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><head><style>
		input:is(:valid, :in-range) { color: red; }
		input:where(:out-of-range) { outline-color: green; }
		input:not(:invalid) { background-color: lavender; }
	</style></head><body>
		<input id="in-range" type="number" min="1" max="10" value="5">
		<input id="out-range" type="number" min="1" max="10" value="11">
		<input id="empty-required" type="number" required="">
	</body></html>`))
	if err != nil { t.Fatal(err) }

	cases := []struct { selector, wantID string; wantSpecificity cssSpecificity }{
		{selector: `#in-range:is(:valid, :in-range)`, wantID: "in-range", wantSpecificity: cssSpecificity{ids: 1, classes: 1}},
		{selector: `#out-range:is(:invalid, :out-of-range)`, wantID: "out-range", wantSpecificity: cssSpecificity{ids: 1, classes: 1}},
		{selector: `#empty-required:where(:invalid)`, wantID: "empty-required", wantSpecificity: cssSpecificity{ids: 1}},
		{selector: `#out-range:not(:in-range)`, wantID: "out-range", wantSpecificity: cssSpecificity{ids: 1, classes: 1}},
	}
	for _, tc := range cases {
		rules := parseCSS(tc.selector+` { color: red; }`, 0)
		if len(rules) != 1 || len(rules[0].selectors) != 1 { t.Fatalf("parseCSS(%q) did not return one selector", tc.selector) }
		selector := rules[0].selectors[0]
		if got := selectorSpecificity(selector); got != tc.wantSpecificity { t.Errorf("%q specificity = %+v, want %+v", tc.selector, got, tc.wantSpecificity) }
		for _, id := range []string{"in-range", "out-range", "empty-required"} {
			node := findCSSMatch(doc.root, "#"+id)
			if node == nil { t.Fatalf("missing fixture #%s", id) }
			want := id == tc.wantID
			if got := selector.matches(node); got != want { t.Errorf("%q matched #%s = %v, want %v", tc.selector, id, got, want) }
		}
		serialized := serializeCSSSelectorList(rules[0].selectors)
		roundTrip := parseCSS(serialized+` { color: red; }`, 0)
		if len(roundTrip) != 1 || selectorSpecificity(roundTrip[0].selectors[0]) != tc.wantSpecificity {
			t.Errorf("round-trip %q changed parse or specificity", serialized)
			continue
		}
		for _, id := range []string{"in-range", "out-range", "empty-required"} {
			node := findCSSMatch(doc.root, "#"+id)
			if got := roundTrip[0].selectors[0].matches(node); got != (id == tc.wantID) { t.Errorf("round-trip %q matched #%s = %v, want %v", serialized, id, got, id == tc.wantID) }
		}
	}

	for _, tc := range []struct { id string; want map[string]string }{
		{id: "in-range", want: map[string]string{"color": "red", "background-color": "lavender"}},
		{id: "out-range", want: map[string]string{"outline-color": "green"}},
		{id: "empty-required", want: map[string]string{}},
	} {
		style, err := doc.ComputedStyle("#"+tc.id)
		if err != nil { t.Fatalf("ComputedStyle(#%s): %v", tc.id, err) }
		for property, want := range tc.want {
			if got, _ := style.Get(property); got != want { t.Errorf("#%s %s = %q, want %q", tc.id, property, got, want) }
		}
	}
}


func TestCSSCheckedDefaultIndeterminateFunctionalSelectorsAndCascade(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><head><style>
		input:is(:checked, :default) { color: red; }
		option:where(:default) { outline-color: green; }
		input:not(:checked) { background-color: lavender; }
		progress:is(:indeterminate) { border-top-color: blue; }
		form:has(> input:is(:checked, :default)) { border-top-style: solid; }
	</style></head><body>
		<form id="checked-form">
			<input id="checked-box" type="checkbox" checked="">
			<input id="unchecked-box" type="checkbox">
			<input id="checked-radio" type="radio" name="chosen" checked="">
			<input id="other-radio" type="radio" name="chosen">
			<input id="empty-radio-a" type="radio" name="empty-group">
			<input id="empty-radio-b" type="radio" name="empty-group">
		</form>
		<select><option id="default-option" selected="">A</option><option id="other-option">B</option></select>
		<progress id="indeterminate-progress"></progress>
		<progress id="determinate-progress" value="0"></progress>
	</body></html>`))
	if err != nil { t.Fatal(err) }

	cases := []struct { selector, wantID string; wantSpecificity cssSpecificity }{
		{selector: `#checked-box:is(:checked, :default)`, wantID: "checked-box", wantSpecificity: cssSpecificity{ids: 1, classes: 1}},
		{selector: `#default-option:where(:default)`, wantID: "default-option", wantSpecificity: cssSpecificity{ids: 1}},
		{selector: `#empty-radio-a:not(:checked):indeterminate`, wantID: "empty-radio-a", wantSpecificity: cssSpecificity{ids: 1, classes: 2}},
		{selector: `#indeterminate-progress:is(:indeterminate)`, wantID: "indeterminate-progress", wantSpecificity: cssSpecificity{ids: 1, classes: 1}},
		{selector: `form:has(> input:is(:checked, :default))`, wantID: "checked-form", wantSpecificity: cssSpecificity{classes: 1, types: 2}},
	}
	for _, tc := range cases {
		rules := parseCSS(tc.selector+` { color: red; }`, 0)
		if len(rules) != 1 || len(rules[0].selectors) != 1 { t.Fatalf("parseCSS(%q) did not return one selector", tc.selector) }
		selector := rules[0].selectors[0]
		if got := selectorSpecificity(selector); got != tc.wantSpecificity { t.Errorf("%q specificity = %+v, want %+v", tc.selector, got, tc.wantSpecificity) }
		for _, id := range []string{"checked-box", "unchecked-box", "checked-radio", "other-radio", "empty-radio-a", "empty-radio-b", "default-option", "other-option", "indeterminate-progress", "determinate-progress", "checked-form"} {
			node := findCSSMatch(doc.root, "#"+id)
			if id == "checked-form" { node = findCSSMatch(doc.root, "form#checked-form") }
			if node == nil { t.Fatalf("missing fixture %s", id) }
			want := id == tc.wantID
			if got := selector.matches(node); got != want { t.Errorf("%q matched %s = %v, want %v", tc.selector, id, got, want) }
		}
		serialized := serializeCSSSelectorList(rules[0].selectors)
		roundTrip := parseCSS(serialized+` { color: red; }`, 0)
		if len(roundTrip) != 1 || len(roundTrip[0].selectors) != 1 || selectorSpecificity(roundTrip[0].selectors[0]) != tc.wantSpecificity {
			t.Errorf("round-trip %q changed parse or specificity", serialized)
			continue
		}
		for _, id := range []string{"checked-box", "unchecked-box", "checked-radio", "other-radio", "empty-radio-a", "empty-radio-b", "default-option", "other-option", "indeterminate-progress", "determinate-progress", "checked-form"} {
			node := findCSSMatch(doc.root, "#"+id)
			if id == "checked-form" { node = findCSSMatch(doc.root, "form#checked-form") }
			if got := roundTrip[0].selectors[0].matches(node); got != (id == tc.wantID) { t.Errorf("round-trip %q matched %s = %v, want %v", serialized, id, got, id == tc.wantID) }
		}
	}

	for _, tc := range []struct { selector, property, want string }{
		{selector: "#checked-box", property: "color", want: "red"},
		{selector: "#unchecked-box", property: "background-color", want: "lavender"},
		{selector: "#default-option", property: "outline-color", want: "green"},
		{selector: "#indeterminate-progress", property: "border-top-color", want: "blue"},
		{selector: "#checked-form", property: "border-top-style", want: "solid"},
	} {
		style, err := doc.ComputedStyle(tc.selector)
		if err != nil { t.Fatalf("ComputedStyle(%s): %v", tc.selector, err) }
		if got, _ := style.Get(tc.property); got != tc.want { t.Errorf("%s %s = %q, want %q", tc.selector, tc.property, got, tc.want) }
	}
}


func TestCSSEditableAndPlaceholderFunctionalSelectorsAndCascade(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><head><style>
		input:is(:read-write, :placeholder-shown) { color: red; }
		input:where(:read-only) { outline-color: green; }
		input:not(:placeholder-shown) { background-color: lavender; }
		form:has(> input:read-write) { border-top-style: solid; }
	</style></head><body>
		<form id="editable-form">
			<input id="editable-empty" placeholder="name">
			<input id="readonly-empty" readonly="" placeholder="name">
			<input id="disabled-empty" disabled="" placeholder="name">
			<input id="filled" placeholder="name" value="Ada">
			<input id="no-placeholder">
		</form>
		<textarea id="empty-textarea" placeholder="message"></textarea>
		<textarea id="readonly-textarea" readonly="" placeholder="message"></textarea>
	</body></html>`))
	if err != nil { t.Fatal(err) }

	cases := []struct { selector, wantID string; wantSpecificity cssSpecificity }{
		{selector: `#editable-empty:is(:read-write, :placeholder-shown)`, wantID: "editable-empty", wantSpecificity: cssSpecificity{ids: 1, classes: 1}},
		{selector: `#readonly-empty:where(:read-only)`, wantID: "readonly-empty", wantSpecificity: cssSpecificity{ids: 1}},
		{selector: `#filled:not(:placeholder-shown)`, wantID: "filled", wantSpecificity: cssSpecificity{ids: 1, classes: 1}},
		{selector: `form:has(> input:read-write)`, wantID: "editable-form", wantSpecificity: cssSpecificity{classes: 1, types: 2}},
	}
	ids := []string{"editable-empty", "readonly-empty", "disabled-empty", "filled", "no-placeholder", "empty-textarea", "readonly-textarea", "editable-form"}
	for _, tc := range cases {
		rules := parseCSS(tc.selector+` { color: red; }`, 0)
		if len(rules) != 1 || len(rules[0].selectors) != 1 { t.Fatalf("parseCSS(%q) did not return one selector", tc.selector) }
		selector := rules[0].selectors[0]
		if got := selectorSpecificity(selector); got != tc.wantSpecificity { t.Errorf("%q specificity = %+v, want %+v", tc.selector, got, tc.wantSpecificity) }
		for _, id := range ids {
			node := findCSSMatch(doc.root, "#"+id)
			if id == "editable-form" { node = findCSSMatch(doc.root, "form#editable-form") }
			if node == nil { t.Fatalf("missing fixture %s", id) }
			want := id == tc.wantID
			if got := selector.matches(node); got != want { t.Errorf("%q matched %s = %v, want %v", tc.selector, id, got, want) }
		}
		serialized := serializeCSSSelectorList(rules[0].selectors)
		roundTrip := parseCSS(serialized+` { color: red; }`, 0)
		if len(roundTrip) != 1 || len(roundTrip[0].selectors) != 1 || selectorSpecificity(roundTrip[0].selectors[0]) != tc.wantSpecificity {
			t.Errorf("round-trip %q changed parse or specificity", serialized)
			continue
		}
		for _, id := range ids {
			node := findCSSMatch(doc.root, "#"+id)
			if id == "editable-form" { node = findCSSMatch(doc.root, "form#editable-form") }
			if got := roundTrip[0].selectors[0].matches(node); got != (id == tc.wantID) { t.Errorf("round-trip %q matched %s = %v, want %v", serialized, id, got, id == tc.wantID) }
		}
	}

	for _, tc := range []struct { selector, property, want string }{
		{selector: "#editable-empty", property: "color", want: "red"},
		{selector: "#readonly-empty", property: "outline-color", want: "green"},
		{selector: "#filled", property: "background-color", want: "lavender"},
		{selector: "#editable-form", property: "border-top-style", want: "solid"},
	} {
		style, err := doc.ComputedStyle(tc.selector)
		if err != nil { t.Fatalf("ComputedStyle(%s): %v", tc.selector, err) }
		if got, _ := style.Get(tc.property); got != tc.want { t.Errorf("%s %s = %q, want %q", tc.selector, tc.property, got, tc.want) }
	}
}


func TestCSSStructuralChildFunctionalSelectorsAndCascade(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><head><style>
		li:is(:first-child, :last-child) { color: red; }
		li:where(:only-child) { outline-color: green; }
		li:not(:first-child) { background-color: lavender; }
		ul:has(> li:last-child) { border-top-style: solid; }
	</style></head><body>
		<ul id="multiple">
			<li id="first">First</li>
			<li id="middle">Middle</li>
			<li id="last">Last</li>
		</ul>
		<ul id="single"><li id="only">Only</li></ul>
	</body></html>`))
	if err != nil { t.Fatal(err) }

	cases := []struct { selector, wantID string; wantSpecificity cssSpecificity }{
		{selector: `li:is(:first-child, :last-child)`, wantID: "first", wantSpecificity: cssSpecificity{classes: 1, types: 1}},
		{selector: `li:where(:only-child)`, wantID: "only", wantSpecificity: cssSpecificity{types: 1}},
		{selector: `li:not(:first-child)`, wantID: "middle", wantSpecificity: cssSpecificity{classes: 1, types: 1}},
		{selector: `ul:has(> li:last-child)`, wantID: "multiple", wantSpecificity: cssSpecificity{classes: 1, types: 2}},
	}
	ids := []string{"first", "middle", "last", "only", "multiple", "single"}
	wantBySelector := map[string]map[string]bool{
		`li:is(:first-child, :last-child)`: {"first": true, "last": true, "only": true},
		`li:where(:only-child)`: {"only": true},
		`li:not(:first-child)`: {"middle": true, "last": true},
		`ul:has(> li:last-child)`: {"multiple": true, "single": true},
	}
	for _, tc := range cases {
		rules := parseCSS(tc.selector+` { color: red; }`, 0)
		if len(rules) != 1 || len(rules[0].selectors) != 1 { t.Fatalf("parseCSS(%q) did not return one selector", tc.selector) }
		selector := rules[0].selectors[0]
		if got := selectorSpecificity(selector); got != tc.wantSpecificity { t.Errorf("%q specificity = %+v, want %+v", tc.selector, got, tc.wantSpecificity) }
		for _, id := range ids {
			node := findCSSMatch(doc.root, "#"+id)
			if node == nil { t.Fatalf("missing fixture #%s", id) }
			want := wantBySelector[tc.selector][id]
			if got := selector.matches(node); got != want { t.Errorf("%q matched #%s = %v, want %v", tc.selector, id, got, want) }
		}
		serialized := serializeCSSSelectorList(rules[0].selectors)
		roundTrip := parseCSS(serialized+` { color: red; }`, 0)
		if len(roundTrip) != 1 || len(roundTrip[0].selectors) != 1 || selectorSpecificity(roundTrip[0].selectors[0]) != tc.wantSpecificity {
			t.Errorf("round-trip %q changed parse or specificity", serialized)
			continue
		}
		for _, id := range ids {
			node := findCSSMatch(doc.root, "#"+id)
			if got := roundTrip[0].selectors[0].matches(node); got != wantBySelector[tc.selector][id] { t.Errorf("round-trip %q matched #%s = %v, want %v", serialized, id, got, wantBySelector[tc.selector][id]) }
		}
	}

	for _, tc := range []struct { selector, property, want string }{
		{selector: "#first", property: "color", want: "red"},
		{selector: "#last", property: "color", want: "red"},
		{selector: "#only", property: "outline-color", want: "green"},
		{selector: "#middle", property: "background-color", want: "lavender"},
		{selector: "#multiple", property: "border-top-style", want: "solid"},
		{selector: "#single", property: "border-top-style", want: "solid"},
	} {
		style, err := doc.ComputedStyle(tc.selector)
		if err != nil { t.Fatalf("ComputedStyle(%s): %v", tc.selector, err) }
		if got, _ := style.Get(tc.property); got != tc.want { t.Errorf("%s %s = %q, want %q", tc.selector, tc.property, got, tc.want) }
	}
}


func TestCSSStructuralTypeFunctionalSelectorsAndCascade(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><head><style>
		p:is(:first-of-type, :last-of-type) { color: red; }
		span:where(:only-of-type) { outline-color: green; }
		p:not(:first-of-type) { background-color: lavender; }
		div:has(> p:last-of-type) { border-top-style: solid; }
	</style></head><body>
		<div id="mixed">
			<p id="first-p">First</p>
			<span id="only-span">Only span</span>
			<p id="last-p">Last</p>
		</div>
		<div id="single"><p id="single-p">Single</p></div>
	</body></html>`))
	if err != nil { t.Fatal(err) }

	cases := []struct { selector string; wantIDs map[string]bool; wantSpecificity cssSpecificity }{
		{selector: `p:is(:first-of-type, :last-of-type)`, wantIDs: map[string]bool{"first-p": true, "last-p": true, "single-p": true}, wantSpecificity: cssSpecificity{classes: 1, types: 1}},
		{selector: `span:where(:only-of-type)`, wantIDs: map[string]bool{"only-span": true}, wantSpecificity: cssSpecificity{types: 1}},
		{selector: `p:not(:first-of-type)`, wantIDs: map[string]bool{"last-p": true}, wantSpecificity: cssSpecificity{classes: 1, types: 1}},
		{selector: `div:has(> p:last-of-type)`, wantIDs: map[string]bool{"mixed": true, "single": true}, wantSpecificity: cssSpecificity{classes: 1, types: 2}},
	}
	ids := []string{"first-p", "only-span", "last-p", "single-p", "mixed", "single"}
	for _, tc := range cases {
		rules := parseCSS(tc.selector+` { color: red; }`, 0)
		if len(rules) != 1 || len(rules[0].selectors) != 1 { t.Fatalf("parseCSS(%q) did not return one selector", tc.selector) }
		selector := rules[0].selectors[0]
		if got := selectorSpecificity(selector); got != tc.wantSpecificity { t.Errorf("%q specificity = %+v, want %+v", tc.selector, got, tc.wantSpecificity) }
		for _, id := range ids {
			node := findCSSMatch(doc.root, "#"+id)
			if node == nil { t.Fatalf("missing fixture #%s", id) }
			want := tc.wantIDs[id]
			if got := selector.matches(node); got != want { t.Errorf("%q matched #%s = %v, want %v", tc.selector, id, got, want) }
		}
		serialized := serializeCSSSelectorList(rules[0].selectors)
		roundTrip := parseCSS(serialized+` { color: red; }`, 0)
		if len(roundTrip) != 1 || len(roundTrip[0].selectors) != 1 || selectorSpecificity(roundTrip[0].selectors[0]) != tc.wantSpecificity {
			t.Errorf("round-trip %q changed parse or specificity", serialized)
			continue
		}
		for _, id := range ids {
			node := findCSSMatch(doc.root, "#"+id)
			if got := roundTrip[0].selectors[0].matches(node); got != tc.wantIDs[id] { t.Errorf("round-trip %q matched #%s = %v, want %v", serialized, id, got, tc.wantIDs[id]) }
		}
	}

	for _, tc := range []struct { selector, property, want string }{
		{selector: "#first-p", property: "color", want: "red"},
		{selector: "#last-p", property: "color", want: "red"},
		{selector: "#single-p", property: "color", want: "red"},
		{selector: "#only-span", property: "outline-color", want: "green"},
		{selector: "#last-p", property: "background-color", want: "lavender"},
		{selector: "#mixed", property: "border-top-style", want: "solid"},
		{selector: "#single", property: "border-top-style", want: "solid"},
	} {
		style, err := doc.ComputedStyle(tc.selector)
		if err != nil { t.Fatalf("ComputedStyle(%s): %v", tc.selector, err) }
		if got, _ := style.Get(tc.property); got != tc.want { t.Errorf("%s %s = %q, want %q", tc.selector, tc.property, got, tc.want) }
	}
}


// TestCSSNthOfFilteredPositionsInsideFunctionalSelectors verifies forward and
// reverse filtered An+B indices when the nth pseudos are nested in functional
// selectors, including a relative :has() query.
func TestCSSNthOfFilteredPositionsInsideFunctionalSelectors(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><head><style>
		li:is(:nth-child(2 of .eligible), :nth-last-child(1 of .featured)) { color: crimson; }
		li:where(li:nth-child(odd of .eligible)) { outline-color: teal; }
		li:not(:nth-last-child(1 of .eligible)) { background-color: lavender; }
		ul:has(> li:nth-child(2 of :is(.eligible, .featured))) { border-top-style: solid; }
	</style></head><body><ul id="items">
		<li id="eligible-first" class="eligible"></li>
		<li id="skip" class="skip"></li>
		<li id="eligible-second" class="eligible"></li>
		<li id="featured-last" class="featured"></li>
		<li id="eligible-last" class="eligible"></li>
	</ul></body></html>`))
	if err != nil { t.Fatal(err) }

	cases := []struct { selector string; wantIDs map[string]bool; wantSpecificity cssSpecificity }{
		{
			selector: `li:is(:nth-child(2 of .eligible), :nth-last-child(1 of .featured))`,
			wantIDs: map[string]bool{"eligible-second": true, "featured-last": true},
			wantSpecificity: cssSpecificity{classes: 2, types: 1},
		},
		{
			selector: `li:where(li:nth-child(odd of .eligible))`,
			wantIDs: map[string]bool{"eligible-first": true, "eligible-last": true},
			wantSpecificity: cssSpecificity{types: 1},
		},
		{
			selector: `li:not(:nth-last-child(1 of .eligible))`,
			wantIDs: map[string]bool{"eligible-first": true, "skip": true, "eligible-second": true, "featured-last": true},
			wantSpecificity: cssSpecificity{classes: 2, types: 1},
		},
		{
			selector: `ul:has(> li:nth-child(2 of :is(.eligible, .featured)))`,
			wantIDs: map[string]bool{"items": true},
			wantSpecificity: cssSpecificity{classes: 2, types: 2},
		},
	}
	ids := []string{"items", "eligible-first", "skip", "eligible-second", "featured-last", "eligible-last"}
	for _, tc := range cases {
		t.Run(tc.selector, func(t *testing.T) {
			rules := parseCSS(tc.selector+` { color: crimson; }`, 0)
			if len(rules) != 1 || len(rules[0].selectors) != 1 { t.Fatalf("parseCSS(%q) did not return one selector", tc.selector) }
			selector := rules[0].selectors[0]
			if got := selectorSpecificity(selector); got != tc.wantSpecificity { t.Errorf("specificity = %+v, want %+v", got, tc.wantSpecificity) }
			for _, id := range ids {
				node := findCSSMatch(doc.root, "#"+id)
				if node == nil { t.Fatalf("missing fixture #%s", id) }
				want := tc.wantIDs[id]
				if got := selector.matches(node); got != want { t.Errorf("matched #%s = %v, want %v", id, got, want) }
			}
			serialized := serializeCSSSelectorList(rules[0].selectors)
			roundTrip := parseCSS(serialized+` { color: crimson; }`, 0)
			if len(roundTrip) != 1 || len(roundTrip[0].selectors) != 1 { t.Fatalf("round-trip selector %q did not parse", serialized) }
			if got := selectorSpecificity(roundTrip[0].selectors[0]); got != tc.wantSpecificity { t.Errorf("round-trip specificity = %+v, want %+v", got, tc.wantSpecificity) }
			for _, id := range ids {
				node := findCSSMatch(doc.root, "#"+id)
				if got := roundTrip[0].selectors[0].matches(node); got != tc.wantIDs[id] { t.Errorf("round-trip %q matched #%s = %v, want %v", serialized, id, got, tc.wantIDs[id]) }
			}
		})
	}

	for _, tc := range []struct { selector, property, want string }{
		{selector: "#eligible-second", property: "color", want: "crimson"},
		{selector: "#featured-last", property: "color", want: "crimson"},
		{selector: "#eligible-first", property: "outline-color", want: "teal"},
		{selector: "#eligible-last", property: "outline-color", want: "teal"},
		{selector: "#skip", property: "background-color", want: "lavender"},
		{selector: "#items", property: "border-top-style", want: "solid"},
	} {
		style, err := doc.ComputedStyle(tc.selector)
		if err != nil { t.Fatalf("ComputedStyle(%s): %v", tc.selector, err) }
		if got, _ := style.Get(tc.property); got != tc.want { t.Errorf("%s %s = %q, want %q", tc.selector, tc.property, got, tc.want) }
	}
	lastEligible, err := doc.ComputedStyle("#eligible-last")
	if err != nil { t.Fatal(err) }
	if got, _ := lastEligible.Get("background-color"); got == "lavender" { t.Errorf("last eligible sibling unexpectedly matched :not(:nth-last-child(1 of .eligible))") }
}


// TestCSSEnabledDisabledFunctionalSelectorsAndCascade verifies form-control
// disabledness through functional selectors, including fieldset/legend and
// optgroup inheritance boundaries.
func TestCSSEnabledDisabledFunctionalSelectorsAndCascade(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><head><style>
		input:is(:enabled, :disabled) { color: red; }
		input:where(:disabled) { outline-color: green; }
		input:not(:disabled) { background-color: lavender; }
		form:has(> fieldset:disabled) { border-top-style: solid; }
		option:is(:enabled, :disabled) { border-top-color: blue; }
		option:where(:disabled) { border-bottom-color: purple; }
		option:not(:disabled) { text-decoration-line: underline; }
	</style></head><body>
		<form id="form">
			<fieldset id="disabled-fieldset" disabled>
				<legend><input id="first-legend-input"></legend>
				<input id="fieldset-disabled-input">
				<legend><input id="later-legend-input"></legend>
			</fieldset>
			<select disabled><option id="disabled-select-option">A</option></select>
			<select><optgroup disabled><option id="disabled-optgroup-option">B</option></optgroup><option id="enabled-option">C</option></select>
			<button id="enabled-button">Go</button>
		</form>
		<svg xmlns="http://www.w3.org/2000/svg"><input id="svg-input" disabled=""/></svg>
	</body></html>`))
	if err != nil { t.Fatal(err) }

	cases := []struct { selector string; wantIDs map[string]bool; wantSpecificity cssSpecificity }{
		{selector: `input:is(:enabled, :disabled)`, wantIDs: map[string]bool{"first-legend-input": true, "fieldset-disabled-input": true, "later-legend-input": true}, wantSpecificity: cssSpecificity{classes: 1, types: 1}},
		{selector: `input:where(:disabled)`, wantIDs: map[string]bool{"fieldset-disabled-input": true, "later-legend-input": true}, wantSpecificity: cssSpecificity{types: 1}},
		{selector: `input:not(:disabled)`, wantIDs: map[string]bool{"first-legend-input": true, "svg-input": true}, wantSpecificity: cssSpecificity{classes: 1, types: 1}},
		{selector: `form:has(> fieldset:disabled)`, wantIDs: map[string]bool{"form": true}, wantSpecificity: cssSpecificity{classes: 1, types: 2}},
		{selector: `option:is(:enabled, :disabled)`, wantIDs: map[string]bool{"disabled-select-option": true, "disabled-optgroup-option": true, "enabled-option": true}, wantSpecificity: cssSpecificity{classes: 1, types: 1}},
		{selector: `option:where(:disabled)`, wantIDs: map[string]bool{"disabled-optgroup-option": true}, wantSpecificity: cssSpecificity{types: 1}},
		{selector: `option:not(:disabled)`, wantIDs: map[string]bool{"disabled-select-option": true, "enabled-option": true}, wantSpecificity: cssSpecificity{classes: 1, types: 1}},
	}
	ids := []string{"form", "disabled-fieldset", "first-legend-input", "fieldset-disabled-input", "later-legend-input", "disabled-select-option", "disabled-optgroup-option", "enabled-option", "enabled-button", "svg-input"}
	for _, tc := range cases {
		t.Run(tc.selector, func(t *testing.T) {
			rules := parseCSS(tc.selector+` { color: red; }`, 0)
			if len(rules) != 1 || len(rules[0].selectors) != 1 { t.Fatalf("parseCSS(%q) did not return one selector", tc.selector) }
			selector := rules[0].selectors[0]
			if got := selectorSpecificity(selector); got != tc.wantSpecificity { t.Errorf("specificity = %+v, want %+v", got, tc.wantSpecificity) }
			for _, id := range ids {
				node := findCSSMatch(doc.root, "#"+id)
				if node == nil { t.Fatalf("missing fixture #%s", id) }
				if got, want := selector.matches(node), tc.wantIDs[id]; got != want { t.Errorf("matched #%s = %v, want %v", id, got, want) }
			}
			serialized := serializeCSSSelectorList(rules[0].selectors)
			roundTrip := parseCSS(serialized+` { color: red; }`, 0)
			if len(roundTrip) != 1 || len(roundTrip[0].selectors) != 1 { t.Fatalf("round-trip selector %q did not parse", serialized) }
			if got := selectorSpecificity(roundTrip[0].selectors[0]); got != tc.wantSpecificity { t.Errorf("round-trip specificity = %+v, want %+v", got, tc.wantSpecificity) }
			for _, id := range ids {
				node := findCSSMatch(doc.root, "#"+id)
				if got, want := roundTrip[0].selectors[0].matches(node), tc.wantIDs[id]; got != want { t.Errorf("round-trip %q matched #%s = %v, want %v", serialized, id, got, want) }
			}
		})
	}

	for _, tc := range []struct { selector, property, want string }{
		{selector: "#first-legend-input", property: "color", want: "red"},
		{selector: "#first-legend-input", property: "background-color", want: "lavender"},
		{selector: "#fieldset-disabled-input", property: "outline-color", want: "green"},
		{selector: "#later-legend-input", property: "outline-color", want: "green"},
		{selector: "#form", property: "border-top-style", want: "solid"},
		{selector: "#disabled-select-option", property: "text-decoration-line", want: "underline"},
		{selector: "#disabled-optgroup-option", property: "border-bottom-color", want: "purple"},
		{selector: "#enabled-option", property: "text-decoration-line", want: "underline"},
	} {
		style, err := doc.ComputedStyle(tc.selector)
		if err != nil { t.Fatalf("ComputedStyle(%s): %v", tc.selector, err) }
		if got, _ := style.Get(tc.property); got != tc.want { t.Errorf("%s %s = %q, want %q", tc.selector, tc.property, got, tc.want) }
	}
	if node := findCSSMatch(doc.root, "#svg-input"); node == nil { t.Fatal("SVG input fixture not found") } else if matchesCSSStructuralPseudo(node, "enabled") || matchesCSSStructuralPseudo(node, "disabled") {
		t.Error("SVG element with an input local name unexpectedly matched an HTML form-state pseudo-class")
	}
}


// TestCSSContentEditableInheritanceFunctionalSelectorsAndCascade verifies
// inherited contenteditable states, invalid-value inheritance, explicit false
// boundaries, and plaintext-only editing through functional selectors.
func TestCSSContentEditableInheritanceFunctionalSelectorsAndCascade(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><head><style>
		[contenteditable]:is(:read-write, :read-only) { color: red; }
		#editor :where(:read-write) { outline-color: green; }
		#editor :not(:read-write) { background-color: lavender; }
		section:has(> #locked:read-only) { border-top-style: solid; }
	</style></head><body>
		<section id="editor" contenteditable="true">
			<p id="inherited">Inherited</p>
			<div id="invalid" contenteditable="invalid-value"><span id="invalid-inherited">Invalid inherits</span></div>
			<div id="locked" contenteditable="false"><span id="locked-child">Locked</span></div>
			<div id="plaintext" contenteditable="plaintext-only"><span id="plaintext-child">Plain text</span></div>
		</section>
		<p id="outside">Outside</p>
	</body></html>`))
	if err != nil { t.Fatal(err) }

	cases := []struct { selector string; wantIDs map[string]bool; wantSpecificity cssSpecificity }{
		{selector: `[contenteditable]:is(:read-write, :read-only)`, wantIDs: map[string]bool{"editor": true, "invalid": true, "locked": true, "plaintext": true}, wantSpecificity: cssSpecificity{classes: 2}},
		{selector: `#editor :where(:read-write)`, wantIDs: map[string]bool{"inherited": true, "invalid": true, "invalid-inherited": true, "plaintext": true, "plaintext-child": true}, wantSpecificity: cssSpecificity{ids: 1}},
		{selector: `#editor :not(:read-write)`, wantIDs: map[string]bool{"locked": true, "locked-child": true}, wantSpecificity: cssSpecificity{ids: 1, classes: 1}},
		{selector: `section:has(> #locked:read-only)`, wantIDs: map[string]bool{"editor": true}, wantSpecificity: cssSpecificity{ids: 1, classes: 1, types: 1}},
	}
	ids := []string{"editor", "inherited", "invalid", "invalid-inherited", "locked", "locked-child", "plaintext", "plaintext-child", "outside"}
	for _, tc := range cases {
		t.Run(tc.selector, func(t *testing.T) {
			rules := parseCSS(tc.selector+` { color: red; }`, 0)
			if len(rules) != 1 || len(rules[0].selectors) != 1 { t.Fatalf("parseCSS(%q) did not return one selector", tc.selector) }
			selector := rules[0].selectors[0]
			if got := selectorSpecificity(selector); got != tc.wantSpecificity { t.Errorf("specificity = %+v, want %+v", got, tc.wantSpecificity) }
			for _, id := range ids {
				node := findCSSMatch(doc.root, "#"+id)
				if node == nil { t.Fatalf("missing fixture #%s", id) }
				if got, want := selector.matches(node), tc.wantIDs[id]; got != want { t.Errorf("matched #%s = %v, want %v", id, got, want) }
			}
			serialized := serializeCSSSelectorList(rules[0].selectors)
			roundTrip := parseCSS(serialized+` { color: red; }`, 0)
			if len(roundTrip) != 1 || len(roundTrip[0].selectors) != 1 { t.Fatalf("round-trip selector %q did not parse", serialized) }
			if got := selectorSpecificity(roundTrip[0].selectors[0]); got != tc.wantSpecificity { t.Errorf("round-trip specificity = %+v, want %+v", got, tc.wantSpecificity) }
			for _, id := range ids {
				node := findCSSMatch(doc.root, "#"+id)
				if got, want := roundTrip[0].selectors[0].matches(node), tc.wantIDs[id]; got != want { t.Errorf("round-trip %q matched #%s = %v, want %v", serialized, id, got, want) }
			}
		})
	}

	for _, tc := range []struct { selector, property, want string }{
		{selector: "#editor", property: "color", want: "red"},
		{selector: "#invalid", property: "color", want: "red"},
		{selector: "#locked", property: "color", want: "red"},
		{selector: "#plaintext", property: "color", want: "red"},
		{selector: "#inherited", property: "outline-color", want: "green"},
		{selector: "#invalid-inherited", property: "outline-color", want: "green"},
		{selector: "#plaintext-child", property: "outline-color", want: "green"},
		{selector: "#locked-child", property: "background-color", want: "lavender"},
		{selector: "#editor", property: "border-top-style", want: "solid"},
	} {
		style, err := doc.ComputedStyle(tc.selector)
		if err != nil { t.Fatalf("ComputedStyle(%s): %v", tc.selector, err) }
		if got, _ := style.Get(tc.property); got != tc.want { t.Errorf("%s %s = %q, want %q", tc.selector, tc.property, got, tc.want) }
	}
}


// TestCSSReadOnlyReadWriteControlBoundaries covers HTML form-control
// applicability, readonly/disabled boundaries, and inherited editability.
func TestCSSReadOnlyReadWriteControlBoundaries(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><head><style>
		input:is(:read-write, :read-only), textarea:is(:read-write, :read-only) { color: red; }
		#editor :where(:read-write) { outline-color: green; }
		#editor :not(:read-write) { background-color: lavender; }
	</style></head><body>
		<input id="text-default">
		<input id="text-readonly" readonly>
		<input id="number-default" type="number">
		<input id="checkbox" type="checkbox">
		<input id="hidden" type="hidden">
		<input id="disabled" disabled>
		<textarea id="textarea-default"></textarea>
		<textarea id="textarea-readonly" readonly></textarea>
		<fieldset disabled><input id="fieldset-disabled"></fieldset>
		<section id="editor" contenteditable="true">
			<p id="editable-child">Editable</p>
			<div contenteditable="false"><span id="locked-child">Locked</span></div>
		</section>
		<p id="ordinary">Ordinary</p>
	</body></html>`))
	if err != nil { t.Fatal(err) }

	cases := []struct {
		selector string
		wantIDs map[string]bool
		wantSpecificity cssSpecificity
	}{
		{selector: `input:read-write`, wantIDs: map[string]bool{"text-default": true, "number-default": true}, wantSpecificity: cssSpecificity{classes: 1, types: 1}},
		{selector: `input:read-only`, wantIDs: map[string]bool{"text-readonly": true, "checkbox": true, "hidden": true, "disabled": true, "fieldset-disabled": true}, wantSpecificity: cssSpecificity{classes: 1, types: 1}},
		{selector: `textarea:read-write`, wantIDs: map[string]bool{"textarea-default": true}, wantSpecificity: cssSpecificity{classes: 1, types: 1}},
		{selector: `textarea:read-only`, wantIDs: map[string]bool{"textarea-readonly": true}, wantSpecificity: cssSpecificity{classes: 1, types: 1}},
		{selector: `#editor :where(:read-write)`, wantIDs: map[string]bool{"editable-child": true}, wantSpecificity: cssSpecificity{ids: 1}},
		{selector: `#editor :not(:read-write)`, wantIDs: map[string]bool{"locked-child": true}, wantSpecificity: cssSpecificity{ids: 1, classes: 1}},
	}
	ids := []string{"text-default", "text-readonly", "number-default", "checkbox", "hidden", "disabled", "textarea-default", "textarea-readonly", "fieldset-disabled", "editor", "editable-child", "locked-child", "ordinary"}
	for _, tc := range cases {
		t.Run(tc.selector, func(t *testing.T) {
			rules := parseCSS(tc.selector+` { color: red; }`, 0)
			if len(rules) != 1 || len(rules[0].selectors) != 1 { t.Fatalf("parseCSS(%q) did not return one selector", tc.selector) }
			selector := rules[0].selectors[0]
			if got := selectorSpecificity(selector); got != tc.wantSpecificity { t.Errorf("specificity = %+v, want %+v", got, tc.wantSpecificity) }
			for _, id := range ids {
				node := findCSSMatch(doc.root, "#"+id)
				if node == nil { t.Fatalf("missing fixture #%s", id) }
				if got, want := selector.matches(node), tc.wantIDs[id]; got != want { t.Errorf("matched #%s = %v, want %v", id, got, want) }
			}
			serialized := serializeCSSSelectorList(rules[0].selectors)
			roundTrip := parseCSS(serialized+` { color: red; }`, 0)
			if len(roundTrip) != 1 || len(roundTrip[0].selectors) != 1 { t.Fatalf("round-trip selector %q did not parse", serialized) }
			if got := selectorSpecificity(roundTrip[0].selectors[0]); got != tc.wantSpecificity { t.Errorf("round-trip specificity = %+v, want %+v", got, tc.wantSpecificity) }
			for _, id := range ids {
				node := findCSSMatch(doc.root, "#"+id)
				if got, want := roundTrip[0].selectors[0].matches(node), tc.wantIDs[id]; got != want { t.Errorf("round-trip %q matched #%s = %v, want %v", serialized, id, got, want) }
			}
		})
	}

	for _, tc := range []struct{ selector, property, want string }{
		{"#text-default", "color", "red"},
		{"#number-default", "color", "red"},
		{"#checkbox", "color", "red"},
		{"#textarea-default", "color", "red"},
		{"#editable-child", "outline-color", "green"},
		{"#locked-child", "background-color", "lavender"},
	} {
		style, err := doc.ComputedStyle(tc.selector)
		if err != nil { t.Fatalf("ComputedStyle(%s): %v", tc.selector, err) }
		if got, _ := style.Get(tc.property); got != tc.want { t.Errorf("%s %s = %q, want %q", tc.selector, tc.property, got, tc.want) }
	}
}


// TestCSSPlaceholderShownApplicability covers placeholder visibility for
// supported HTML text-entry controls and excludes unsupported control states.
func TestCSSPlaceholderShownApplicability(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><head><style>
		input:placeholder-shown, textarea:placeholder-shown { color: red; }
		#scope :where(:placeholder-shown) { outline-color: green; }
		#scope :not(:placeholder-shown) { background-color: lavender; }
	</style></head><body>
		<input id="text-empty" placeholder="hint">
		<input id="search-empty" type="search" placeholder="hint">
		<input id="email-empty" type="email" placeholder="hint">
		<input id="password-empty" type="password" placeholder="hint">
		<input id="url-empty" type="url" placeholder="hint">
		<input id="tel-empty" type="tel" placeholder="hint">
		<input id="unknown-empty" type="future-state" placeholder="hint">
		<input id="explicit-empty" value="" placeholder="hint">
		<input id="text-filled" value="hello" placeholder="hint">
		<input id="without-placeholder">
		<input id="number-empty" type="number" placeholder="hint">
		<input id="date-empty" type="date" placeholder="hint">
		<input id="range-empty" type="range" placeholder="hint">
		<input id="checkbox-empty" type="checkbox" placeholder="hint">
		<textarea id="textarea-empty" placeholder="hint"></textarea>
		<textarea id="textarea-filled" placeholder="hint">hello</textarea>
		<textarea id="textarea-no-placeholder"></textarea>
		<div id="scope">
			<input id="scoped-empty" placeholder="hint">
			<input id="scoped-filled" value="x" placeholder="hint">
		</div>
		<svg xmlns="http://www.w3.org/2000/svg"><input id="svg-input" placeholder="hint"/></svg>
	</body></html>`))
	if err != nil { t.Fatal(err) }

	cases := []struct {
		selector string
		wantIDs map[string]bool
		wantSpecificity cssSpecificity
	}{
		{selector: `input:placeholder-shown`, wantIDs: map[string]bool{
			"text-empty": true, "search-empty": true, "email-empty": true,
			"password-empty": true, "url-empty": true, "tel-empty": true,
			"unknown-empty": true, "explicit-empty": true, "scoped-empty": true,
		}, wantSpecificity: cssSpecificity{classes: 1, types: 1}},
		{selector: `textarea:placeholder-shown`, wantIDs: map[string]bool{"textarea-empty": true}, wantSpecificity: cssSpecificity{classes: 1, types: 1}},
		{selector: `#scope :where(:placeholder-shown)`, wantIDs: map[string]bool{"scoped-empty": true}, wantSpecificity: cssSpecificity{ids: 1}},
		{selector: `#scope :not(:placeholder-shown)`, wantIDs: map[string]bool{"scoped-filled": true}, wantSpecificity: cssSpecificity{ids: 1, classes: 1}},
	}
	ids := []string{"text-empty", "search-empty", "email-empty", "password-empty", "url-empty", "tel-empty", "unknown-empty", "explicit-empty", "text-filled", "without-placeholder", "number-empty", "date-empty", "range-empty", "checkbox-empty", "textarea-empty", "textarea-filled", "textarea-no-placeholder", "scope", "scoped-empty", "scoped-filled", "svg-input"}
	for _, tc := range cases {
		t.Run(tc.selector, func(t *testing.T) {
			rules := parseCSS(tc.selector+` { color: red; }`, 0)
			if len(rules) != 1 || len(rules[0].selectors) != 1 { t.Fatalf("parseCSS(%q) did not return one selector", tc.selector) }
			selector := rules[0].selectors[0]
			if got := selectorSpecificity(selector); got != tc.wantSpecificity { t.Errorf("specificity = %+v, want %+v", got, tc.wantSpecificity) }
			for _, id := range ids {
				node := findCSSMatch(doc.root, "#"+id)
				if node == nil { t.Fatalf("missing fixture #%s", id) }
				if got, want := selector.matches(node), tc.wantIDs[id]; got != want { t.Errorf("matched #%s = %v, want %v", id, got, want) }
			}
			serialized := serializeCSSSelectorList(rules[0].selectors)
			roundTrip := parseCSS(serialized+` { color: red; }`, 0)
			if len(roundTrip) != 1 || len(roundTrip[0].selectors) != 1 { t.Fatalf("round-trip selector %q did not parse", serialized) }
			if got := selectorSpecificity(roundTrip[0].selectors[0]); got != tc.wantSpecificity { t.Errorf("round-trip specificity = %+v, want %+v", got, tc.wantSpecificity) }
			for _, id := range ids {
				node := findCSSMatch(doc.root, "#"+id)
				if got, want := roundTrip[0].selectors[0].matches(node), tc.wantIDs[id]; got != want { t.Errorf("round-trip %q matched #%s = %v, want %v", serialized, id, got, want) }
			}
		})
	}

	for _, tc := range []struct{ selector, property, want string }{
		{"#text-empty", "color", "red"},
		{"#textarea-empty", "color", "red"},
		{"#scoped-empty", "outline-color", "green"},
		{"#scoped-filled", "background-color", "lavender"},
	} {
		style, err := doc.ComputedStyle(tc.selector)
		if err != nil { t.Fatalf("ComputedStyle(%s): %v", tc.selector, err) }
		if got, _ := style.Get(tc.property); got != tc.want { t.Errorf("%s %s = %q, want %q", tc.selector, tc.property, got, tc.want) }
	}
}


// TestCSSCheckedDefaultFunctionalSelectorBoundaries exercises checked/default
// form states through functional and relative selectors, including SVG lookalikes.
func TestCSSCheckedDefaultFunctionalSelectorBoundaries(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><head><style>
		input:is(:checked, :default) { color: red; }
		:where(:checked) { outline-color: green; }
		#unchecked:not(:checked) { background-color: lavender; }
		form:has(> input:checked) { border-color: blue; }
	</style></head><body>
		<form id="checked-form">
			<input id="checked-checkbox" type="checkbox" checked>
			<input id="checked-radio" type="radio" checked>
			<input id="default-submit" type="submit">
			<input id="unchecked" type="checkbox">
			<input id="ordinary-text" type="text">
		</form>
		<form id="unchecked-form">
			<input id="other-unchecked" type="radio">
		</form>
		<select>
			<option id="selected-option" selected>Selected</option>
			<option id="unselected-option">Other</option>
		</select>
		<svg xmlns="http://www.w3.org/2000/svg">
			<input id="svg-checkbox" type="checkbox" checked="checked"/>
		</svg>
	</body></html>`))
	if err != nil { t.Fatal(err) }

	cases := []struct {
		selector string
		wantIDs map[string]bool
		wantSpecificity cssSpecificity
	}{
		{selector: `input:is(:checked, :default)`, wantIDs: map[string]bool{
			"checked-checkbox": true, "checked-radio": true, "default-submit": true,
		}, wantSpecificity: cssSpecificity{classes: 1, types: 1}},
		{selector: `:where(:checked)`, wantIDs: map[string]bool{
			"checked-checkbox": true, "checked-radio": true, "selected-option": true,
		}, wantSpecificity: cssSpecificity{}},
		{selector: `#unchecked:not(:checked)`, wantIDs: map[string]bool{
			"unchecked": true,
		}, wantSpecificity: cssSpecificity{ids: 1, classes: 1}},
		{selector: `form:has(> input:checked)`, wantIDs: map[string]bool{
			"checked-form": true,
		}, wantSpecificity: cssSpecificity{classes: 1, types: 2}},
	}
	ids := []string{
		"checked-checkbox", "checked-radio", "default-submit", "unchecked",
		"ordinary-text", "other-unchecked", "selected-option",
		"unselected-option", "svg-checkbox", "checked-form", "unchecked-form",
	}
	for _, tc := range cases {
		t.Run(tc.selector, func(t *testing.T) {
			rules := parseCSS(tc.selector+` { color: red; }`, 0)
			if len(rules) != 1 || len(rules[0].selectors) != 1 {
				t.Fatalf("parseCSS(%q) did not return one selector", tc.selector)
			}
			selector := rules[0].selectors[0]
			if got := selectorSpecificity(selector); got != tc.wantSpecificity {
				t.Errorf("specificity = %+v, want %+v", got, tc.wantSpecificity)
			}
			for _, id := range ids {
				node := findCSSMatch(doc.root, "#"+id)
				if node == nil { t.Fatalf("missing fixture #%s", id) }
				if got, want := selector.matches(node), tc.wantIDs[id]; got != want {
					t.Errorf("matched #%s = %v, want %v", id, got, want)
				}
			}
			serialized := serializeCSSSelectorList(rules[0].selectors)
			roundTrip := parseCSS(serialized+` { color: red; }`, 0)
			if len(roundTrip) != 1 || len(roundTrip[0].selectors) != 1 {
				t.Fatalf("round-trip selector %q did not parse", serialized)
			}
			if got := selectorSpecificity(roundTrip[0].selectors[0]); got != tc.wantSpecificity {
				t.Errorf("round-trip specificity = %+v, want %+v", got, tc.wantSpecificity)
			}
			for _, id := range ids {
				node := findCSSMatch(doc.root, "#"+id)
				if got, want := roundTrip[0].selectors[0].matches(node), tc.wantIDs[id]; got != want {
					t.Errorf("round-trip %q matched #%s = %v, want %v", serialized, id, got, want)
				}
			}
		})
	}

	for _, tc := range []struct{ selector, property, want string }{
		{"#checked-checkbox", "color", "red"},
		{"#checked-radio", "outline-color", "green"},
		{"#selected-option", "outline-color", "green"},
		{"#unchecked", "background-color", "lavender"},
		{"#checked-form", "border-color", "blue"},
	} {
		style, err := doc.ComputedStyle(tc.selector)
		if err != nil { t.Fatalf("ComputedStyle(%s): %v", tc.selector, err) }
		if got, _ := style.Get(tc.property); got != tc.want {
			t.Errorf("%s %s = %q, want %q", tc.selector, tc.property, got, tc.want)
		}
	}
}


// TestCSSIndeterminateRadioGroupOwnershipBoundaries verifies that only radios
// in the same named group, tree root, and form owner affect indeterminacy.
func TestCSSIndeterminateRadioGroupOwnershipBoundaries(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><head><style>
		#separate-unchecked:indeterminate { color: red; }
		input:where(:indeterminate) { outline-color: green; }
		#owned-unchecked:not(:indeterminate) { background-color: lavender; }
		progress:is(:indeterminate) { border-top-color: blue; }
	</style></head><body>
		<form id="first-form">
			<input id="first-checked" type="radio" name="shared" checked>
		</form>
		<form id="second-form">
			<input id="separate-unchecked" type="radio" name="shared">
		</form>
		<form id="empty-form"></form>
		<input id="owned-unchecked" type="radio" name="external" form="external-form">
		<form id="external-form">
			<input id="owned-checked" type="radio" name="external" checked>
		</form>
		<input id="unnamed-radio" type="radio">
		<input id="empty-name-radio" type="radio" name="">
		<input id="empty-group-a" type="radio" name="empty-group">
		<input id="empty-group-b" type="radio" name="empty-group">
		<progress id="missing-value-progress"></progress>
		<progress id="empty-value-progress" value=""></progress>
		<progress id="zero-value-progress" value="0"></progress>
		<svg xmlns="http://www.w3.org/2000/svg">
			<progress id="svg-progress"></progress>
			<input id="svg-radio" type="radio" name="shared"/>
		</svg>
	</body></html>`))
	if err != nil { t.Fatal(err) }

	wantIndeterminate := map[string]bool{
		"first-checked": false,
		"separate-unchecked": true,
		"owned-unchecked": false,
		"owned-checked": false,
		"unnamed-radio": false,
		"empty-name-radio": false,
		"empty-group-a": true,
		"empty-group-b": true,
		"missing-value-progress": true,
		"empty-value-progress": false,
		"zero-value-progress": false,
		"svg-progress": false,
		"svg-radio": false,
	}
	selectorRules := parseCSS(`:indeterminate { color: red; }`, 0)
	if len(selectorRules) != 1 || len(selectorRules[0].selectors) != 1 {
		t.Fatal("could not parse :indeterminate")
	}
	selector := selectorRules[0].selectors[0]
	for id, want := range wantIndeterminate {
		node := findCSSMatch(doc.root, "#"+id)
		if node == nil { t.Fatalf("missing fixture #%s", id) }
		if got := selector.matches(node); got != want {
			t.Errorf("#%s :indeterminate = %v, want %v", id, got, want)
		}
	}

	for _, tc := range []struct {
		selector string
		wantSpecificity cssSpecificity
		wantIDs map[string]bool
	}{
		{
			selector: `#separate-unchecked:indeterminate`,
			wantSpecificity: cssSpecificity{ids: 1, classes: 1},
			wantIDs: map[string]bool{"separate-unchecked": true},
		},
		{
			selector: `#owned-unchecked:not(:indeterminate)`,
			wantSpecificity: cssSpecificity{ids: 1, classes: 1},
			wantIDs: map[string]bool{"owned-unchecked": true},
		},
		{
			selector: `progress:is(:indeterminate)`,
			wantSpecificity: cssSpecificity{classes: 1, types: 1},
			wantIDs: map[string]bool{"missing-value-progress": true},
		},
	} {
		rules := parseCSS(tc.selector+` { color: red; }`, 0)
		if len(rules) != 1 || len(rules[0].selectors) != 1 {
			t.Fatalf("parseCSS(%q) did not return one selector", tc.selector)
		}
		parsed := rules[0].selectors[0]
		if got := selectorSpecificity(parsed); got != tc.wantSpecificity {
			t.Errorf("%q specificity = %+v, want %+v", tc.selector, got, tc.wantSpecificity)
		}
		for id := range wantIndeterminate {
			node := findCSSMatch(doc.root, "#"+id)
			if node == nil { t.Fatalf("missing fixture #%s", id) }
			if got, want := parsed.matches(node), tc.wantIDs[id]; got != want {
				t.Errorf("%q matched #%s = %v, want %v", tc.selector, id, got, want)
			}
		}
		serialized := serializeCSSSelectorList(rules[0].selectors)
		roundTrip := parseCSS(serialized+` { color: red; }`, 0)
		if len(roundTrip) != 1 || len(roundTrip[0].selectors) != 1 {
			t.Fatalf("round-trip selector %q did not parse", serialized)
		}
		if got := selectorSpecificity(roundTrip[0].selectors[0]); got != tc.wantSpecificity {
			t.Errorf("round-trip %q specificity = %+v, want %+v", serialized, got, tc.wantSpecificity)
		}
	}

	for _, tc := range []struct{ selector, property, want string }{
		{"#separate-unchecked", "color", "red"},
		{"#separate-unchecked", "outline-color", "green"},
		{"#owned-unchecked", "background-color", "lavender"},
		{"#missing-value-progress", "border-top-color", "blue"},
	} {
		style, err := doc.ComputedStyle(tc.selector)
		if err != nil { t.Fatalf("ComputedStyle(%s): %v", tc.selector, err) }
		if got, _ := style.Get(tc.property); got != tc.want {
			t.Errorf("%s %s = %q, want %q", tc.selector, tc.property, got, tc.want)
		}
	}
}


// TestCSSFilteredNthChildSelectorLists verifies that the optional selector list
// filters sibling positions before applying the An+B formula.
func TestCSSFilteredNthChildSelectorLists(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><head><style>
		li:nth-child(2n of .eligible, .special) { color: red; }
		li:nth-last-child(2 of .eligible, .special) { outline-color: green; }
		#four:nth-child(3 of ul > li.eligible) { background-color: lavender; }
	</style></head><body>
		<ul id="items">
			<li id="one" class="eligible">one</li>
			<li id="skip-one" class="other">skip</li>
			<li id="two" class="eligible">two</li>
			<li id="three" class="special">three</li>
			<li id="four" class="eligible">four</li>
			<li id="skip-two" class="other">skip</li>
		</ul>
	</body></html>`))
	if err != nil { t.Fatal(err) }

	cases := []struct {
		selector string
		wantIDs map[string]bool
		wantSpecificity cssSpecificity
	}{
		{
			selector: `li:nth-child(2n of .eligible, .special)`,
			wantIDs: map[string]bool{"two": true, "four": true},
			wantSpecificity: cssSpecificity{classes: 2, types: 1},
		},
		{
			selector: `li:nth-last-child(2 of .eligible, .special)`,
			wantIDs: map[string]bool{"three": true},
			wantSpecificity: cssSpecificity{classes: 2, types: 1},
		},
		{
			selector: `#four:nth-child(3 of ul > li.eligible)`,
			wantIDs: map[string]bool{"four": true},
			wantSpecificity: cssSpecificity{ids: 1, classes: 2, types: 2},
		},
	}
	ids := []string{"one", "skip-one", "two", "three", "four", "skip-two"}
	for _, tc := range cases {
		rules := parseCSS(tc.selector+` { color: red; }`, 0)
		if len(rules) != 1 || len(rules[0].selectors) != 1 {
			t.Fatalf("parseCSS(%q) did not return one selector", tc.selector)
		}
		selector := rules[0].selectors[0]
		if got := selectorSpecificity(selector); got != tc.wantSpecificity {
			t.Errorf("%q specificity = %+v, want %+v", tc.selector, got, tc.wantSpecificity)
		}
		for _, id := range ids {
			node := findCSSMatch(doc.root, "#"+id)
			if node == nil { t.Fatalf("missing fixture #%s", id) }
			if got, want := selector.matches(node), tc.wantIDs[id]; got != want {
				t.Errorf("%q matched #%s = %v, want %v", tc.selector, id, got, want)
			}
		}
		serialized := serializeCSSSelectorList(rules[0].selectors)
		roundTrip := parseCSS(serialized+` { color: red; }`, 0)
		if len(roundTrip) != 1 || len(roundTrip[0].selectors) != 1 {
			t.Fatalf("round-trip selector %q did not parse", serialized)
		}
		if got := selectorSpecificity(roundTrip[0].selectors[0]); got != tc.wantSpecificity {
			t.Errorf("round-trip %q specificity = %+v, want %+v", serialized, got, tc.wantSpecificity)
		}
		for _, id := range ids {
			node := findCSSMatch(doc.root, "#"+id)
			if got, want := roundTrip[0].selectors[0].matches(node), tc.wantIDs[id]; got != want {
				t.Errorf("round-trip %q matched #%s = %v, want %v", serialized, id, got, want)
			}
		}
	}

	for _, selector := range []string{
		`li:nth-child(2n of)`,
		`li:nth-child(2n of .eligible,)`,
		`li:nth-child(2n of .eligible >)`,
		`li:nth-last-child(2 of .eligible,, .special)`,
	} {
		if got := findCSSMatch(doc.root, selector); got != nil {
			t.Errorf("invalid filtered nth selector %q matched #%s", selector, attribute(got, "id"))
		}
	}

	for _, tc := range []struct{ selector, property, want string }{
		{"#two", "color", "red"},
		{"#four", "color", "red"},
		{"#three", "outline-color", "green"},
		{"#four", "background-color", "lavender"},
	} {
		style, err := doc.ComputedStyle(tc.selector)
		if err != nil { t.Fatalf("ComputedStyle(%s): %v", tc.selector, err) }
		if got, _ := style.Get(tc.property); got != tc.want {
			t.Errorf("%s %s = %q, want %q", tc.selector, tc.property, got, tc.want)
		}
	}
}


// TestCSSLangAttributePrecedenceAndNearestInheritance verifies that HTML lang
// takes precedence over xml:lang on the same element regardless of attribute
// order, while the nearest ancestor declaration controls inheritance.
func TestCSSLangAttributePrecedenceAndNearestInheritance(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><head><style>
		#html-first:lang(en) { color: red; }
		#xml-first:lang(en) { outline-color: green; }
		#nearest-xml:lang(fr) { background-color: lavender; }
		#xml-only:lang(es) { border-top-color: blue; }
		:where(:lang(en)) { text-decoration: underline; }
	</style></head><body>
		<p id="html-first" lang="en" xml:lang="fr">HTML first</p>
		<p id="xml-first" xml:lang="fr" lang="en">XML first</p>
		<section lang="en">
			<p xml:lang="fr"><span id="nearest-xml">Nearest XML declaration</span></p>
			<p id="empty-lang" lang="" xml:lang="fr">Empty HTML language</p>
		</section>
		<p id="xml-only" xml:lang="es">XML only</p>
	</body></html>`))
	if err != nil { t.Fatal(err) }

	cases := []struct {
		selector string
		wantID string
		wantSpecificity cssSpecificity
	}{
		{selector: `#html-first:lang(en)`, wantID: "html-first", wantSpecificity: cssSpecificity{ids: 1, classes: 1}},
		{selector: `#xml-first:lang(en)`, wantID: "xml-first", wantSpecificity: cssSpecificity{ids: 1, classes: 1}},
		{selector: `#nearest-xml:lang(fr)`, wantID: "nearest-xml", wantSpecificity: cssSpecificity{ids: 1, classes: 1}},
		{selector: `#xml-only:lang(es)`, wantID: "xml-only", wantSpecificity: cssSpecificity{ids: 1, classes: 1}},
	}
	for _, tc := range cases {
		rules := parseCSS(tc.selector+` { color: red; }`, 0)
		if len(rules) != 1 || len(rules[0].selectors) != 1 {
			t.Fatalf("parseCSS(%q) did not return one selector", tc.selector)
		}
		selector := rules[0].selectors[0]
		if got := selectorSpecificity(selector); got != tc.wantSpecificity {
			t.Errorf("%q specificity = %+v, want %+v", tc.selector, got, tc.wantSpecificity)
		}
		node := findCSSMatch(doc.root, "#"+tc.wantID)
		if node == nil || !selector.matches(node) {
			t.Errorf("%q did not match #%s", tc.selector, tc.wantID)
		}
		serialized := serializeCSSSelectorList(rules[0].selectors)
		roundTrip := parseCSS(serialized+` { color: red; }`, 0)
		if len(roundTrip) != 1 || len(roundTrip[0].selectors) != 1 ||
			selectorSpecificity(roundTrip[0].selectors[0]) != tc.wantSpecificity ||
			!roundTrip[0].selectors[0].matches(node) {
			t.Errorf("round-trip %q did not preserve match and specificity", serialized)
		}
	}

	if got := findCSSMatch(doc.root, `#html-first:lang(fr)`); got != nil {
		t.Errorf("same-element xml:lang overrode lang on #html-first")
	}
	if got := findCSSMatch(doc.root, `#xml-first:lang(fr)`); got != nil {
		t.Errorf("same-element xml:lang overrode lang on #xml-first")
	}
	if got := findCSSMatch(doc.root, `#empty-lang:lang(en)`); got != nil {
		t.Errorf("explicit empty lang inherited ancestor language")
	}
	if got := findCSSMatch(doc.root, `#empty-lang:lang(fr)`); got != nil {
		t.Errorf("same-element xml:lang overrode explicit empty lang")
	}

	for _, tc := range []struct{ selector, property, want string }{
		{"#html-first", "color", "red"},
		{"#xml-first", "outline-color", "green"},
		{"#nearest-xml", "background-color", "lavender"},
		{"#xml-only", "border-top-color", "blue"},
	} {
		style, err := doc.ComputedStyle(tc.selector)
		if err != nil { t.Fatalf("ComputedStyle(%s): %v", tc.selector, err) }
		if got, _ := style.Get(tc.property); got != tc.want {
			t.Errorf("%s %s = %q, want %q", tc.selector, tc.property, got, tc.want)
		}
	}
}


// TestCSSScopeDocumentRoot verifies :scope against the document element and
// checks its integration with combinators, functional selectors, and cascade.
func TestCSSScopeDocumentRoot(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<!doctype html><html id="document-root"><head><style>
		:scope { color: red; }
		:scope > body { outline-color: green; }
		:is(:scope) { text-decoration: underline; }
		:where(:scope) { font-weight: bold; }
		:scope:has(> body) { border-top-color: blue; }
	</style></head><body id="document-body">
		<main id="descendant"><p id="nested"></p></main>
	</body></html>`))
	if err != nil { t.Fatal(err) }

	root := findCSSMatch(doc.root, "#document-root")
	body := findCSSMatch(doc.root, "#document-body")
	descendant := findCSSMatch(doc.root, "#descendant")
	if root == nil || body == nil || descendant == nil {
		t.Fatal("document scope fixture is incomplete")
	}
	for _, tc := range []struct {
		selector string
		node *xhtml.Node
		want bool
		specificity cssSpecificity
	}{
		{selector: `:scope`, node: root, want: true, specificity: cssSpecificity{classes: 1}},
		{selector: `:scope`, node: body, want: false, specificity: cssSpecificity{classes: 1}},
		{selector: `:scope`, node: descendant, want: false, specificity: cssSpecificity{classes: 1}},
		{selector: `:scope > body`, node: body, want: true, specificity: cssSpecificity{classes: 1, types: 1}},
		{selector: `:scope body`, node: body, want: true, specificity: cssSpecificity{classes: 1, types: 1}},
		{selector: `:is(:scope)`, node: root, want: true, specificity: cssSpecificity{classes: 1}},
		{selector: `:where(:scope)`, node: root, want: true, specificity: cssSpecificity{}},
		{selector: `:not(:scope)`, node: body, want: true, specificity: cssSpecificity{classes: 1}},
		{selector: `:scope:has(> body)`, node: root, want: true, specificity: cssSpecificity{classes: 1, types: 1}},
	} {
		rules := parseCSS(tc.selector+` { color: red; }`, 0)
		if len(rules) != 1 || len(rules[0].selectors) != 1 {
			t.Fatalf("parseCSS(%q) did not return one selector", tc.selector)
		}
		selector := rules[0].selectors[0]
		if got := selector.matches(tc.node); got != tc.want {
			t.Errorf("%q matches node <%s> = %v, want %v", tc.selector, tc.node.Data, got, tc.want)
		}
		if got := selectorSpecificity(selector); got != tc.specificity {
			t.Errorf("%q specificity = %+v, want %+v", tc.selector, got, tc.specificity)
		}
		serialized := serializeCSSSelectorList(rules[0].selectors)
		roundTrip := parseCSS(serialized+` { color: red; }`, 0)
		if len(roundTrip) != 1 || len(roundTrip[0].selectors) != 1 {
			t.Fatalf("round-trip selector %q did not parse", serialized)
		}
		if got := roundTrip[0].selectors[0].matches(tc.node); got != tc.want {
			t.Errorf("round-trip %q matches node <%s> = %v, want %v", serialized, tc.node.Data, got, tc.want)
		}
		if got := selectorSpecificity(roundTrip[0].selectors[0]); got != tc.specificity {
			t.Errorf("round-trip %q specificity = %+v, want %+v", serialized, got, tc.specificity)
		}
	}

	detached := &xhtml.Node{Type: xhtml.ElementNode, Data: "html"}
	if got := matchesCSSCompound(detached, ":scope"); got {
		t.Error("detached element unexpectedly matched document :scope")
	}
	for _, tc := range []struct{ selector, property, want string }{
		{"#document-root", "color", "red"},
		{"#document-root", "text-decoration", "underline"},
		{"#document-root", "font-weight", "bold"},
		{"#document-root", "border-top-color", "blue"},
		{"#document-body", "outline-color", "green"},
	} {
		style, err := doc.ComputedStyle(tc.selector)
		if err != nil { t.Fatalf("ComputedStyle(%s): %v", tc.selector, err) }
		if got, _ := style.Get(tc.property); got != tc.want {
			t.Errorf("%s %s = %q, want %q", tc.selector, tc.property, got, tc.want)
		}
	}
}


// TestCSSLinkAndAnyLinkStaticApplicability verifies HTML hyperlink detection
// from href presence without relying on unavailable browsing-history state.
func TestCSSLinkAndAnyLinkStaticApplicability(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<!doctype html><html><head>
		<link id="stylesheet-link" href="/site.css">
		<style>
			#anchor:link { color: red; }
			#empty-href:any-link { outline-color: green; }
			#area:link { border-top-color: blue; }
			:is(:link) { text-decoration: underline; }
			:where(:any-link) { font-weight: bold; }
			#plain:not(:any-link) { background-color: lavender; }
		</style>
	</head><body>
		<a id="anchor" href="/next">anchor</a>
		<a id="empty-href" href="">empty href</a>
		<a id="plain">no href</a>
		<area id="area" href="/map">
		<div id="href-non-link" href="/not-a-link"></div>
		<svg xmlns="http://www.w3.org/2000/svg">
			<a id="svg-link" href="/vector"></a>
		</svg>
	</body></html>`))
	if err != nil { t.Fatal(err) }

	cases := []struct {
		selector string
		id string
		want bool
		specificity cssSpecificity
	}{
		{selector: `:link`, id: "anchor", want: true, specificity: cssSpecificity{classes: 1}},
		{selector: `:any-link`, id: "anchor", want: true, specificity: cssSpecificity{classes: 1}},
		{selector: `:link`, id: "empty-href", want: true, specificity: cssSpecificity{classes: 1}},
		{selector: `:any-link`, id: "stylesheet-link", want: true, specificity: cssSpecificity{classes: 1}},
		{selector: `:link`, id: "area", want: true, specificity: cssSpecificity{classes: 1}},
		{selector: `:link`, id: "plain", want: false, specificity: cssSpecificity{classes: 1}},
		{selector: `:any-link`, id: "href-non-link", want: false, specificity: cssSpecificity{classes: 1}},
		{selector: `:any-link`, id: "svg-link", want: false, specificity: cssSpecificity{classes: 1}},
		{selector: `:is(:link)`, id: "anchor", want: true, specificity: cssSpecificity{classes: 1}},
		{selector: `:where(:any-link)`, id: "anchor", want: true, specificity: cssSpecificity{}},
		{selector: `:not(:any-link)`, id: "plain", want: true, specificity: cssSpecificity{classes: 1}},
	}
	for _, tc := range cases {
		rules := parseCSS(tc.selector+` { color: red; }`, 0)
		if len(rules) != 1 || len(rules[0].selectors) != 1 {
			t.Fatalf("parseCSS(%q) did not return one selector", tc.selector)
		}
		node := findCSSMatch(doc.root, "#"+tc.id)
		if node == nil { t.Fatalf("missing fixture #%s", tc.id) }
		selector := rules[0].selectors[0]
		if got := selector.matches(node); got != tc.want {
			t.Errorf("%q matches #%s = %v, want %v", tc.selector, tc.id, got, tc.want)
		}
		if got := selectorSpecificity(selector); got != tc.specificity {
			t.Errorf("%q specificity = %+v, want %+v", tc.selector, got, tc.specificity)
		}
		serialized := serializeCSSSelectorList(rules[0].selectors)
		roundTrip := parseCSS(serialized+` { color: red; }`, 0)
		if len(roundTrip) != 1 || len(roundTrip[0].selectors) != 1 ||
			roundTrip[0].selectors[0].matches(node) != tc.want ||
			selectorSpecificity(roundTrip[0].selectors[0]) != tc.specificity {
			t.Errorf("round-trip %q did not preserve match and specificity", serialized)
		}
	}

	for _, tc := range []struct{ selector, property, want string }{
		{"#anchor", "color", "red"},
		{"#anchor", "text-decoration", "underline"},
		{"#anchor", "font-weight", "bold"},
		{"#empty-href", "outline-color", "green"},
		{"#area", "border-top-color", "blue"},
		{"#plain", "background-color", "lavender"},
	} {
		style, err := doc.ComputedStyle(tc.selector)
		if err != nil { t.Fatalf("ComputedStyle(%s): %v", tc.selector, err) }
		if got, _ := style.Get(tc.property); got != tc.want {
			t.Errorf("%s %s = %q, want %q", tc.selector, tc.property, got, tc.want)
		}
	}
}


// TestCSSScopeHasAnchorContext verifies that :scope inside a :has() relative
// selector refers to the :has() anchor rather than the document element.
func TestCSSScopeHasAnchorContext(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<!doctype html><html><head><style>
		#anchor:has(:scope > .child) { color: red; }
		#anchor:has(:scope .deep) { outline-color: green; }
		#anchor:has(:scope + .sibling) { text-decoration: underline; }
		#neighbor:has(:scope > .child) { border-top-color: blue; }
	</style></head><body>
		<div id="anchor"><span class="child"></span><section><i class="deep"></i></section></div>
		<aside class="sibling" id="after-anchor"></aside>
		<div id="empty-anchor"></div>
		<div id="neighbor"><span class="child"></span></div>
	</body></html>`))
	if err != nil { t.Fatal(err) }

	for _, tc := range []struct {
		selector string
		id string
		want bool
		specificity cssSpecificity
	}{
		{selector: `#anchor:has(:scope > .child)`, id: "anchor", want: true, specificity: cssSpecificity{ids: 1, classes: 2}},
		{selector: `#anchor:has(:scope .deep)`, id: "anchor", want: true, specificity: cssSpecificity{ids: 1, classes: 2}},
		{selector: `#anchor:has(:scope + .sibling)`, id: "anchor", want: true, specificity: cssSpecificity{ids: 1, classes: 2}},
		{selector: `#empty-anchor:has(:scope > .child)`, id: "empty-anchor", want: false, specificity: cssSpecificity{ids: 1, classes: 2}},
		{selector: `#empty-anchor:has(:scope .child)`, id: "empty-anchor", want: false, specificity: cssSpecificity{ids: 1, classes: 2}},
		{selector: `#neighbor:has(:scope > .child)`, id: "neighbor", want: true, specificity: cssSpecificity{ids: 1, classes: 2}},
	} {
		node := findCSSMatch(doc.root, "#"+tc.id)
		if node == nil { t.Fatalf("missing fixture #%s", tc.id) }
		rules := parseCSS(tc.selector+` { color: red; }`, 0)
		if len(rules) != 1 || len(rules[0].selectors) != 1 {
			t.Fatalf("parseCSS(%q) did not return one selector", tc.selector)
		}
		selector := rules[0].selectors[0]
		if got := selector.matches(node); got != tc.want {
			t.Errorf("%q matches #%s = %v, want %v", tc.selector, tc.id, got, tc.want)
		}
		if got := selectorSpecificity(selector); got != tc.specificity {
			t.Errorf("%q specificity = %+v, want %+v", tc.selector, got, tc.specificity)
		}
		serialized := serializeCSSSelectorList(rules[0].selectors)
		roundTrip := parseCSS(serialized+` { color: red; }`, 0)
		if len(roundTrip) != 1 || len(roundTrip[0].selectors) != 1 ||
			roundTrip[0].selectors[0].matches(node) != tc.want ||
			selectorSpecificity(roundTrip[0].selectors[0]) != tc.specificity {
			t.Errorf("round-trip %q did not preserve match and specificity", serialized)
		}
	}

	for _, tc := range []struct{ selector, property, want string }{
		{"#anchor", "color", "red"},
		{"#anchor", "outline-color", "green"},
		{"#anchor", "text-decoration", "underline"},
		{"#neighbor", "border-top-color", "blue"},
	} {
		style, err := doc.ComputedStyle(tc.selector)
		if err != nil { t.Fatalf("ComputedStyle(%s): %v", tc.selector, err) }
		if got, _ := style.Get(tc.property); got != tc.want {
			t.Errorf("%s %s = %q, want %q", tc.selector, tc.property, got, tc.want)
		}
	}
}


// TestCSSScopeHasMixedRelativeBranches verifies that a selector list containing
// both anchor-relative sibling and child branches searches each candidate
// region without allowing one anchor to borrow another anchor's descendants.
func TestCSSScopeHasMixedRelativeBranches(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<!doctype html><html><head><style>
		#mixed:has(:scope + .sibling, :scope > .child) { color: red; }
		#child-only:has(:scope + .sibling, :scope > .child) { outline-color: green; }
		#sibling-only:has(:scope + .sibling, :scope > .child) { border-top-color: blue; }
	</style></head><body>
		<div id="mixed"><span class="child"></span></div><aside class="sibling"></aside>
		<div id="child-only"><span class="child"></span></div>
		<div id="sibling-only"></div><aside class="sibling"></aside>
		<div id="neither"></div>
	</body></html>`))
	if err != nil {
		t.Fatal(err)
	}

	selectorText := `:has(:scope + .sibling, :scope > .child)`
	rules := parseCSS(selectorText+` { color: red; }`, 0)
	if len(rules) != 1 || len(rules[0].selectors) != 1 {
		t.Fatalf("parseCSS(%q) did not return one selector", selectorText)
	}
	selector := rules[0].selectors[0]
	wantSpecificity := cssSpecificity{classes: 2}
	if got := selectorSpecificity(selector); got != wantSpecificity {
		t.Errorf("specificity = %+v, want %+v", got, wantSpecificity)
	}

	for _, tc := range []struct {
		id   string
		want bool
	}{
		{id: "mixed", want: true},
		{id: "child-only", want: true},
		{id: "sibling-only", want: true},
		{id: "neither", want: false},
	} {
		node := findCSSMatch(doc.root, "#"+tc.id)
		if node == nil {
			t.Fatalf("missing fixture #%s", tc.id)
		}
		if got := selector.matches(node); got != tc.want {
			t.Errorf("%q matches #%s = %v, want %v", selectorText, tc.id, got, tc.want)
		}
	}

	serialized := serializeCSSSelectorList(rules[0].selectors)
	roundTrip := parseCSS(serialized+` { color: red; }`, 0)
	if len(roundTrip) != 1 || len(roundTrip[0].selectors) != 1 {
		t.Fatalf("round-trip selector %q did not parse", serialized)
	}
	if got := selectorSpecificity(roundTrip[0].selectors[0]); got != wantSpecificity {
		t.Errorf("round-trip specificity = %+v, want %+v", got, wantSpecificity)
	}
	for _, id := range []string{"mixed", "child-only", "sibling-only"} {
		node := findCSSMatch(doc.root, "#"+id)
		if !roundTrip[0].selectors[0].matches(node) {
			t.Errorf("round-trip selector %q did not match #%s", serialized, id)
		}
	}
	for _, tc := range []struct{ selector, property, want string }{
		{"#mixed", "color", "red"},
		{"#child-only", "outline-color", "green"},
		{"#sibling-only", "border-top-color", "blue"},
	} {
		style, err := doc.ComputedStyle(tc.selector)
		if err != nil {
			t.Fatalf("ComputedStyle(%s): %v", tc.selector, err)
		}
		if got, _ := style.Get(tc.property); got != tc.want {
			t.Errorf("%s %s = %q, want %q", tc.selector, tc.property, got, tc.want)
		}
	}
}


// TestCSSHasMixedDescendantAndGeneralSiblingScopeBranches verifies that
// :has() evaluates descendant and general-sibling :scope branches in their
// respective candidate regions, including later siblings beyond the first.
func TestCSSHasMixedDescendantAndGeneralSiblingScopeBranches(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<!doctype html><html><head><style>
		#both:has(:scope .deep, :scope ~ .later) { color: red; }
		#descendant-only:has(:scope .deep, :scope ~ .later) { outline-color: green; }
		#general-only:has(:scope .deep, :scope ~ .later) { border-top-color: blue; }
	</style></head><body>
		<div id="both"><section><i class="deep"></i></section></div><aside></aside><p class="later"></p>
		<div id="descendant-only"><section><i class="deep"></i></section></div>
		<div id="general-only"></div><aside></aside><aside></aside><p class="later"></p>
		<div id="neither"></div>
	</body></html>`))
	if err != nil {
		t.Fatal(err)
	}

	rules := parseCSS(`:has(:scope .deep, :scope ~ .later) { color: red; }`, 0)
	if len(rules) != 1 || len(rules[0].selectors) != 1 {
		t.Fatal("mixed descendant/general-sibling selector did not parse")
	}
	selector := rules[0].selectors[0]
	for _, tc := range []struct {
		id string
		want bool
	}{
		{id: "both", want: true},
		{id: "descendant-only", want: true},
		{id: "general-only", want: true},
		{id: "neither", want: false},
	} {
		node := findCSSMatch(doc.root, "#"+tc.id)
		if node == nil {
			t.Fatalf("missing fixture #%s", tc.id)
		}
		if got := selector.matches(node); got != tc.want {
			t.Errorf("mixed selector matches #%s = %v, want %v", tc.id, got, tc.want)
		}
	}

	serialized := serializeCSSSelectorList(rules[0].selectors)
	roundTrip := parseCSS(serialized+` { color: red; }`, 0)
	if len(roundTrip) != 1 || len(roundTrip[0].selectors) != 1 {
		t.Fatalf("round-trip selector %q did not parse", serialized)
	}
	for _, id := range []string{"both", "descendant-only", "general-only"} {
		if !roundTrip[0].selectors[0].matches(findCSSMatch(doc.root, "#"+id)) {
			t.Errorf("round-trip selector %q did not match #%s", serialized, id)
		}
	}
	for _, tc := range []struct{ selector, property, want string }{
		{"#both", "color", "red"},
		{"#descendant-only", "outline-color", "green"},
		{"#general-only", "border-top-color", "blue"},
	} {
		style, err := doc.ComputedStyle(tc.selector)
		if err != nil {
			t.Fatalf("ComputedStyle(%s): %v", tc.selector, err)
		}
		if got, _ := style.Get(tc.property); got != tc.want {
			t.Errorf("%s %s = %q, want %q", tc.selector, tc.property, got, tc.want)
		}
	}
}


// TestCSSHasAdjacentAndGeneralSiblingScopeBranches verifies that adjacent
// sibling branches remain restricted to the first element sibling even when
// a general-sibling branch causes later sibling regions to be traversed.
func TestCSSHasAdjacentAndGeneralSiblingScopeBranches(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<!doctype html><html><head><style>
		#both:has(:scope + .adjacent, :scope ~ .later) { color: red; }
		#adjacent-only:has(:scope + .adjacent, :scope ~ .later) { outline-color: green; }
		#general-only:has(:scope + .adjacent, :scope ~ .later) { border-top-color: blue; }
	</style></head><body>
		<div id="both"></div><aside class="adjacent"></aside><p class="later"></p>
		<div id="adjacent-only"></div><aside class="adjacent"></aside><p></p>
		<div id="general-only"></div><aside></aside><p class="later"></p>
		<div id="neither"></div><aside></aside><p></p>
		<div id="later-adjacent-only"></div><aside></aside><aside class="adjacent"></aside>
	</body></html>`))
	if err != nil {
		t.Fatal(err)
	}
	rules := parseCSS(`:has(:scope + .adjacent, :scope ~ .later) { color: red; }`, 0)
	if len(rules) != 1 || len(rules[0].selectors) != 1 {
		t.Fatal("adjacent/general-sibling selector did not parse")
	}
	for _, tc := range []struct {
		id string
		want bool
	}{
		{id: "both", want: true},
		{id: "adjacent-only", want: true},
		{id: "general-only", want: true},
		{id: "neither", want: false},
		{id: "later-adjacent-only", want: false},
	} {
		node := findCSSMatch(doc.root, "#"+tc.id)
		if node == nil {
			t.Fatalf("missing fixture #%s", tc.id)
		}
		if got := rules[0].selectors[0].matches(node); got != tc.want {
			t.Errorf("mixed sibling selector matches #%s = %v, want %v", tc.id, got, tc.want)
		}
	}
	for _, tc := range []struct{ selector, property, want string }{
		{"#both", "color", "red"},
		{"#adjacent-only", "outline-color", "green"},
		{"#general-only", "border-top-color", "blue"},
	} {
		style, err := doc.ComputedStyle(tc.selector)
		if err != nil {
			t.Fatalf("ComputedStyle(%s): %v", tc.selector, err)
		}
		if got, _ := style.Get(tc.property); got != tc.want {
			t.Errorf("%s %s = %q, want %q", tc.selector, tc.property, got, tc.want)
		}
	}
}


// TestCSSHasRelativeBranchOrderInvariance verifies reordering mixed relative
// branches does not change matching or maximum-argument specificity.
func TestCSSHasRelativeBranchOrderInvariance(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<!doctype html><html><head><style>
		:has(:scope > .child, :scope + #next, :scope ~ .later) { color: red; }
	</style></head><body>
		<div id="child"><span class="child"></span></div>
		<div id="adjacent"></div><aside id="next"></aside>
		<div id="general"></div><aside></aside><p class="later"></p>
		<div id="neither"></div>
	</body></html>`))
	if err != nil {
		t.Fatal(err)
	}
	selectors := []string{
		`:has(:scope > .child, :scope + #next, :scope ~ .later)`,
		`:has(:scope ~ .later, :scope + #next, :scope > .child)`,
		`:has(:scope + #next, :scope > .child, :scope ~ .later)`,
	}
	parsed := make([]cssSelector, 0, len(selectors))
	for _, source := range selectors {
		rules := parseCSS(source+` { color: red; }`, 0)
		if len(rules) != 1 || len(rules[0].selectors) != 1 {
			t.Fatalf("parseCSS(%q) did not return one selector", source)
		}
		parsed = append(parsed, rules[0].selectors[0])
	}
	wantSpecificity := cssSpecificity{ids: 1, classes: 1}
	for i, selector := range parsed {
		if got := selectorSpecificity(selector); got != wantSpecificity {
			t.Errorf("selector %q specificity = %+v, want %+v", selectors[i], got, wantSpecificity)
		}
	}
	for i, selector := range parsed {
		serialized := serializeCSSSelectorList([]cssSelector{selector})
		roundTrip := parseCSS(serialized+` { color: red; }`, 0)
		if len(roundTrip) != 1 || len(roundTrip[0].selectors) != 1 {
			t.Fatalf("round-trip selector %q did not parse", serialized)
		}
		if got := selectorSpecificity(roundTrip[0].selectors[0]); got != wantSpecificity {
			t.Errorf("round-trip selector order %d specificity = %+v, want %+v", i, got, wantSpecificity)
		}
		for _, id := range []string{"child", "adjacent", "general"} {
			if !roundTrip[0].selectors[0].matches(findCSSMatch(doc.root, "#"+id)) {
				t.Errorf("round-trip selector order %d did not match #%s", i, id)
			}
		}
		if roundTrip[0].selectors[0].matches(findCSSMatch(doc.root, "#neither")) {
			t.Errorf("round-trip selector order %d unexpectedly matched #neither", i)
		}
	}
	style, err := doc.ComputedStyle("#child")
	if err != nil {
		t.Fatalf("ComputedStyle(#child): %v", err)
	}
	if got, _ := style.Get("color"); got != "red" {
		t.Errorf("#child color = %q, want red from :has() cascade", got)
	}
	negativeStyle, err := doc.ComputedStyle("#neither")
	if err != nil {
		t.Fatalf("ComputedStyle(#neither): %v", err)
	}
	if got, ok := negativeStyle.Get("color"); ok && got == "red" {
		t.Errorf("#neither unexpectedly received :has() color %q", got)
	}
	for _, tc := range []struct {
		id string
		want bool
	}{
		{id: "child", want: true},
		{id: "adjacent", want: true},
		{id: "general", want: true},
		{id: "neither", want: false},
	} {
		node := findCSSMatch(doc.root, "#"+tc.id)
		if node == nil {
			t.Fatalf("missing fixture #%s", tc.id)
		}
		for i, selector := range parsed {
			if got := selector.matches(node); got != tc.want {
				t.Errorf("selector order %d (%q) matches #%s = %v, want %v", i, selectors[i], tc.id, got, tc.want)
			}
		}
	}
}


// TestCSSHasNestedIsBranchOrderPreservesCascade verifies that reordering the
// forgiving :is() alternatives nested inside :has() preserves matching,
// specificity, serialization, and cascade behavior.
func TestCSSHasNestedIsBranchOrderPreservesCascade(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<!doctype html><html><head><style>
		.target.active { color: red; }
		div:is(:has(> span:is(.item, #never)), .fallback) { color: blue; }
		div:is(.fallback, :has(> span:is(#never, .item))) { background-color: lavender; }
	</style></head><body>
		<div id="first" class="target active"><span class="item"></span></div>
		<div id="second" class="target active"><span class="item"></span></div>
		<div id="neither" class="target active"><span class="other"></span></div>
	</body></html>`))
	if err != nil {
		t.Fatal(err)
	}

	selectors := []string{
		`div:is(:has(> span:is(.item, #never)), .fallback)`,
		`div:is(.fallback, :has(> span:is(#never, .item)))`,
	}
	wantSpecificity := cssSpecificity{ids: 1, types: 2}
	for index, source := range selectors {
		rules := parseCSS(source+` { color: blue; }`, 0)
		if len(rules) != 1 || len(rules[0].selectors) != 1 {
			t.Fatalf("parseCSS(%q) did not return one selector", source)
		}
		selector := rules[0].selectors[0]
		if got := selectorSpecificity(selector); got != wantSpecificity {
			t.Errorf("selector %d specificity = %+v, want %+v", index, got, wantSpecificity)
		}
		serialized := serializeCSSSelectorList(rules[0].selectors)
		roundTrip := parseCSS(serialized+` { color: blue; }`, 0)
		if len(roundTrip) != 1 || len(roundTrip[0].selectors) != 1 {
			t.Fatalf("round-trip selector %q did not parse", serialized)
		}
		if got := selectorSpecificity(roundTrip[0].selectors[0]); got != wantSpecificity {
			t.Errorf("round-trip selector %d specificity = %+v, want %+v", index, got, wantSpecificity)
		}
		for _, id := range []string{"first", "second"} {
			node := findCSSMatch(doc.root, "#"+id)
			if node == nil || !roundTrip[0].selectors[0].matches(node) {
				t.Errorf("round-trip selector %d did not match #%s", index, id)
			}
		}
		if node := findCSSMatch(doc.root, "#neither"); node != nil && roundTrip[0].selectors[0].matches(node) {
			t.Errorf("round-trip selector %d unexpectedly matched #neither", index)
		}
	}

	for _, id := range []string{"first", "second"} {
		style, err := doc.ComputedStyle("#" + id)
		if err != nil {
			t.Fatalf("ComputedStyle(#%s): %v", id, err)
		}
		if got, _ := style.Get("color"); got != "blue" {
			t.Errorf("#%s color = %q, want blue from nested :has() selector", id, got)
		}
		if got, _ := style.Get("background-color"); got != "lavender" {
			t.Errorf("#%s background-color = %q, want lavender from reversed nested branches", id, got)
		}
	}
	negativeStyle, err := doc.ComputedStyle("#neither")
	if err != nil {
		t.Fatal(err)
	}
	if got, ok := negativeStyle.Get("color"); ok && got == "blue" {
		t.Errorf("#neither unexpectedly received nested :has() color %q", got)
	}
	if got, ok := negativeStyle.Get("background-color"); ok && got == "lavender" {
		t.Errorf("#neither unexpectedly received nested :has() background %q", got)
	}
}


// TestCSSHasNestedForgivingIsDiscardsInvalidAlternativeAndKeepsCascade verifies
// an invalid nested unforgiving alternative is discarded by :is() without
// invalidating the enclosing :has() branch or changing its surviving specificity.
func TestCSSHasNestedForgivingIsDiscardsInvalidAlternativeAndKeepsCascade(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><head><style>
		.target { color: red; }
		div:has(> span:is(.item, :not(.broken,))) { color: blue; }
	</style></head><body>
		<div id="valid" class="target active"><span class="item"></span></div>
		<div id="invalid-only" class="target active"><span class="broken"></span></div>
	</body></html>`))
	if err != nil {
		t.Fatal(err)
	}

	const source = `div:has(> span:is(.item, :not(.broken,)))`
	rules := parseCSS(source+` { color: blue; }`, 0)
	if len(rules) != 1 || len(rules[0].selectors) != 1 {
		t.Fatalf("parseCSS(%q) did not preserve the valid forgiving branch", source)
	}
	wantSpecificity := cssSpecificity{classes: 1, types: 2}
	selector := rules[0].selectors[0]
	if got := selectorSpecificity(selector); got != wantSpecificity {
		t.Errorf("specificity = %+v, want %+v after invalid :is() alternative is discarded", got, wantSpecificity)
	}
	serialized := serializeCSSSelectorList(rules[0].selectors)
	roundTrip := parseCSS(serialized+` { color: blue; }`, 0)
	if len(roundTrip) != 1 || len(roundTrip[0].selectors) != 1 {
		t.Fatalf("round-trip selector %q did not parse", serialized)
	}
	if got := selectorSpecificity(roundTrip[0].selectors[0]); got != wantSpecificity {
		t.Errorf("round-trip specificity = %+v, want %+v", got, wantSpecificity)
	}
	valid := findCSSMatch(doc.root, "#valid")
	invalidOnly := findCSSMatch(doc.root, "#invalid-only")
	if valid == nil || !roundTrip[0].selectors[0].matches(valid) {
		t.Error("round-trip selector did not match valid .item alternative")
	}
	if invalidOnly == nil || roundTrip[0].selectors[0].matches(invalidOnly) {
		t.Error("round-trip selector matched an anchor with only the discarded alternative")
	}
	style, err := doc.ComputedStyle("#valid")
	if err != nil {
		t.Fatal(err)
	}
	if got, _ := style.Get("color"); got != "blue" {
		t.Errorf("#valid color = %q, want blue", got)
	}
	negativeStyle, err := doc.ComputedStyle("#invalid-only")
	if err != nil {
		t.Fatal(err)
	}
	if got, _ := negativeStyle.Get("color"); got != "red" {
		t.Errorf("#invalid-only color = %q, want baseline red", got)
	}
}


// TestCSSNestedUnforgivingHasBoundaryInsideNot verifies an invalid relative
// selector list nested under :has() invalidates an enclosing unforgiving
// :not(), without discarding a following valid rule or a separate forgiving
// :is() rule.
func TestCSSNestedUnforgivingHasBoundaryInsideNot(t *testing.T) {
	anchor := &xhtml.Node{Type: xhtml.ElementNode, Data: "section"}
	child := &xhtml.Node{Type: xhtml.ElementNode, Data: "div", Attr: []xhtml.Attribute{{Key: "class", Val: "valid"}}}
	anchor.AppendChild(child)

	rules := parseCSS(
		`section:not(:has(> .valid, >)) { color: red; }`+
			`section:is(:has(> .valid, > .missing), .fallback) { color: blue; }`+
			`#after { color: green; }`,
		0,
	)
	if len(rules) != 2 {
		t.Fatalf("parseCSS returned %d rules, want valid forgiving :is() and following rule only", len(rules))
	}
	if got := rules[0].selectors[0].matches(anchor); !got {
		t.Error("forgiving :is() branch containing a valid :has() alternative did not match")
	}
	if got := rules[1].selectors[0].parts[0]; got != "#after" {
		t.Errorf("following selector = %q, want #after", got)
	}
	if got := rules[1].selectors[0].matches(anchor); got {
		t.Error("following #after rule unexpectedly matched section anchor")
	}
}


// TestCSSMultiLayerForgivingSelectorRecoveryPreservesSpecificity verifies
// recovery across :is() -> :where() -> invalid :not() nesting. The invalid
// inner branch must not erase the valid outer alternative or inflate its
// specificity after selector serialization.
func TestCSSMultiLayerForgivingSelectorRecoveryPreservesSpecificity(t *testing.T) {
	valid := &xhtml.Node{
		Type: xhtml.ElementNode,
		Data: "div",
		Attr: []xhtml.Attribute{{Key: "class", Val: "valid"}},
	}
	invalidOnly := &xhtml.Node{
		Type: xhtml.ElementNode,
		Data: "div",
		Attr: []xhtml.Attribute{{Key: "class", Val: "broken"}},
	}

	const source = `div:is(:where(:not(.broken,)), .valid)`
	parsed := parseSelectorList(source)
	if len(parsed) != 1 {
		t.Fatalf("parseSelectorList(%q) returned %d selectors, want 1", source, len(parsed))
	}
	wantSpecificity := cssSpecificity{classes: 1, types: 1}
	if got := selectorSpecificity(parsed[0]); got != wantSpecificity {
		t.Errorf("specificity = %+v, want %+v", got, wantSpecificity)
	}
	if !parsed[0].matches(valid) {
		t.Error("multi-layer forgiving selector did not retain its valid .valid alternative")
	}
	if parsed[0].matches(invalidOnly) {
		t.Error("multi-layer forgiving selector matched only the discarded .broken alternative")
	}

	serialized := serializeCSSSelectorList(parsed)
	roundTrip := parseSelectorList(serialized)
	if len(roundTrip) != 1 {
		t.Fatalf("round-trip parseSelectorList(%q) returned %d selectors, want 1", serialized, len(roundTrip))
	}
	if got := selectorSpecificity(roundTrip[0]); got != wantSpecificity {
		t.Errorf("round-trip specificity = %+v, want %+v", got, wantSpecificity)
	}
	if !roundTrip[0].matches(valid) || roundTrip[0].matches(invalidOnly) {
		t.Errorf("round-trip selector %q changed valid/invalid matching", serialized)
	}

	rules := parseCSS(source+` { color: blue; }`, 0)
	if len(rules) != 1 || !rules[0].selectors[0].matches(valid) {
		t.Fatalf("stylesheet parser did not retain the valid multi-layer branch")
	}
	if got := computeNodeStyle(valid, rules)["color"]; got != "blue" {
		t.Errorf("computed color = %q, want blue", got)
	}
}


// TestCSSForgivingRecoveryExcludesDiscardedHighSpecificityBranches verifies
// invalid nested alternatives do not inflate the maximum specificity of an
// outer forgiving :is(), including after serialization and cascade sorting.
func TestCSSForgivingRecoveryExcludesDiscardedHighSpecificityBranches(t *testing.T) {
	doc, err := parseDocument(strings.NewReader(`<html><head><style>
		.valid.active { color: red; }
		div:is(:not(#never, ), .valid) { color: blue; }
	</style></head><body>
		<div id="target" class="valid active"></div>
	</body></html>`))
	if err != nil {
		t.Fatal(err)
	}

	const source = `div:is(:not(#never, ), .valid)`
	rules := parseCSS(source+` { color: blue; }`, 0)
	if len(rules) != 1 || len(rules[0].selectors) != 1 {
		t.Fatalf("parseCSS(%q) did not retain exactly the valid forgiving branch", source)
	}
	wantSpecificity := cssSpecificity{classes: 1, types: 1}
	if got := selectorSpecificity(rules[0].selectors[0]); got != wantSpecificity {
		t.Errorf("specificity = %+v, want %+v; discarded #never branch must not contribute", got, wantSpecificity)
	}

	serialized := serializeCSSSelectorList(rules[0].selectors)
	roundTrip := parseCSS(serialized+` { color: blue; }`, 0)
	if len(roundTrip) != 1 || len(roundTrip[0].selectors) != 1 {
		t.Fatalf("round-trip selector %q did not parse", serialized)
	}
	if got := selectorSpecificity(roundTrip[0].selectors[0]); got != wantSpecificity {
		t.Errorf("round-trip specificity = %+v, want %+v", got, wantSpecificity)
	}
	target := findCSSMatch(doc.root, "#target")
	if target == nil || !roundTrip[0].selectors[0].matches(target) {
		t.Fatal("round-trip selector did not match target through surviving .valid alternative")
	}

	style, err := doc.ComputedStyle("#target")
	if err != nil {
		t.Fatal(err)
	}
	if got, _ := style.Get("color"); got != "red" {
		t.Errorf("color = %q, want red; discarded #never specificity must not override .valid.active", got)
	}
}


// TestCSSForgivingRecoverySpecificityIsIndependentOfInvalidBranchOrder verifies
// a discarded high-specificity branch cannot affect :is() regardless of its
// position relative to surviving alternatives.
func TestCSSForgivingRecoverySpecificityIsIndependentOfInvalidBranchOrder(t *testing.T) {
	node := &xhtml.Node{
		Type: xhtml.ElementNode,
		Data: "div",
		Attr: []xhtml.Attribute{{Key: "class", Val: "valid"}},
	}
	cases := []struct {
		name     string
		selector string
	}{
		{
			name:     "invalid branch first",
			selector: ":is(:not(#phantom, ), .valid)",
		},
		{
			name:     "invalid branch last",
			selector: ":is(.valid, :not(#phantom, ))",
		},
		{
			name:     "invalid branch between valid alternatives",
			selector: ":is(.fallback, :not(#phantom, ), .valid)",
		},
	}
	want := cssSpecificity{classes: 1}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			selectors := parseSelectorList(tc.selector)
			if len(selectors) != 1 || !selectors[0].matches(node) {
				t.Fatalf("parseSelectorList(%q) did not preserve a matching alternative: %#v", tc.selector, selectors)
			}
			if got := selectorSpecificity(selectors[0]); got != want {
				t.Errorf("specificity = %+v, want %+v", got, want)
			}
			rules := parseCSS(tc.selector+` { color: purple; }`, 0)
			if len(rules) != 1 || !rules[0].selectors[0].matches(node) {
				t.Fatalf("parseCSS(%q) did not preserve matching alternative", tc.selector)
			}
			if got := computeNodeStyle(node, rules)["color"]; got != "purple" {
				t.Errorf("computed color = %q, want purple", got)
			}
			serialized := serializeCSSSelectorList(selectors)
			roundTrip := parseSelectorList(serialized)
			if len(roundTrip) != 1 || !roundTrip[0].matches(node) {
				t.Fatalf("round-trip selector %q did not preserve matching", serialized)
			}
			if got := selectorSpecificity(roundTrip[0]); got != want {
				t.Errorf("round-trip specificity = %+v, want %+v", got, want)
			}
		})
	}
}

 
// TestCSSForgivingSpecificityKeepsUnmatchedValidMaximum verifies :is() keeps
// specificity from a valid but non-matching alternative while excluding an
// invalid nested alternative with a different high-specificity selector.
func TestCSSForgivingSpecificityKeepsUnmatchedValidMaximum(t *testing.T) {
	node := &xhtml.Node{
		Type: xhtml.ElementNode,
		Data: "div",
		Attr: []xhtml.Attribute{{Key: "class", Val: "valid active"}},
	}
	const selector = `:is(.valid, #legitimate-but-absent, :not(#discarded, ))`
	parsed := parseSelectorList(selector)
	if len(parsed) != 1 || !parsed[0].matches(node) {
		t.Fatalf("selector %q did not match through .valid", selector)
	}
	want := cssSpecificity{ids: 1}
	if got := selectorSpecificity(parsed[0]); got != want {
		t.Errorf("specificity = %+v, want %+v; valid non-matching #id must count, invalid #discarded must not", got, want)
	}

	rules := parseCSS(`
		.valid.active { color: red; }
		`+selector+` { color: blue; }
	`, 0)
	if len(rules) != 2 {
		t.Fatalf("parseCSS returned %d rules, want two", len(rules))
	}
	if got := computeNodeStyle(node, rules)["color"]; got != "blue" {
		t.Errorf("computed color = %q, want blue from valid unmatched ID specificity", got)
	}
	serialized := serializeCSSSelectorList(parsed)
	roundTrip := parseSelectorList(serialized)
	if len(roundTrip) != 1 || !roundTrip[0].matches(node) {
		t.Fatalf("round-trip selector %q did not preserve matching", serialized)
	}
	if got := selectorSpecificity(roundTrip[0]); got != want {
		t.Errorf("round-trip specificity = %+v, want %+v", got, want)
	}
}


// TestCSSWhereForgivingRecoveryKeepsZeroSpecificity verifies nested forgiving
// recovery inside :where() never leaks specificity from valid alternatives,
// including a valid non-matching ID selector.
func TestCSSWhereForgivingRecoveryKeepsZeroSpecificity(t *testing.T) {
	node := &xhtml.Node{
		Type: xhtml.ElementNode,
		Data: "div",
		Attr: []xhtml.Attribute{{Key: "class", Val: "valid winner"}},
	}
	const selector = `:where(:not(#discarded, ), #valid-but-absent, .valid)`
	parsed := parseSelectorList(selector)
	if len(parsed) != 1 || !parsed[0].matches(node) {
		t.Fatalf("selector %q did not match through .valid", selector)
	}
	if got := selectorSpecificity(parsed[0]); got != (cssSpecificity{}) {
		t.Errorf("specificity = %+v, want zero for :where()", got)
	}
	rules := parseCSS(`
		.winner { color: red; }
		`+selector+` { color: blue; }
	`, 0)
	if len(rules) != 2 {
		t.Fatalf("parseCSS returned %d rules, want two", len(rules))
	}
	if got := computeNodeStyle(node, rules)["color"]; got != "red" {
		t.Errorf("computed color = %q, want red; :where() must retain zero specificity", got)
	}
	serialized := serializeCSSSelectorList(parsed)
	roundTrip := parseSelectorList(serialized)
	if len(roundTrip) != 1 || !roundTrip[0].matches(node) {
		t.Fatalf("round-trip selector %q did not preserve matching", serialized)
	}
	if got := selectorSpecificity(roundTrip[0]); got != (cssSpecificity{}) {
		t.Errorf("round-trip specificity = %+v, want zero", got)
	}
}


// TestCSSIsSpecificityRespectsNestedWhereRecovery verifies a nested :where()
// remains zero-specificity inside an outer forgiving :is(), even when its
// arguments contain discarded and valid-but-unmatched high-specificity branches.
func TestCSSIsSpecificityRespectsNestedWhereRecovery(t *testing.T) {
	node := &xhtml.Node{
		Type: xhtml.ElementNode,
		Data: "div",
		Attr: []xhtml.Attribute{{Key: "class", Val: "valid active"}},
	}
	const selector = `:is(:where(:not(#discarded, ), #valid-but-absent, .valid), .fallback)`
	parsed := parseSelectorList(selector)
	if len(parsed) != 1 || !parsed[0].matches(node) {
		t.Fatalf("selector %q did not match through the surviving nested .valid branch", selector)
	}
	want := cssSpecificity{classes: 1}
	if got := selectorSpecificity(parsed[0]); got != want {
		t.Errorf("specificity = %+v, want %+v; :where() must suppress all inner argument specificity", got, want)
	}

	negative := &xhtml.Node{
		Type: xhtml.ElementNode,
		Data: "div",
		Attr: []xhtml.Attribute{{Key: "class", Val: "unrelated"}},
	}
	if parsed[0].matches(negative) {
		t.Errorf("selector %q unexpectedly matched an element without .valid or .fallback", selector)
	}

	rules := parseCSS(`
		.valid.active { color: red; }
		`+selector+` { color: blue; }
	`, 0)
	if len(rules) != 2 {
		t.Fatalf("parseCSS returned %d rules, want two", len(rules))
	}
	if got := computeNodeStyle(node, rules)["color"]; got != "red" {
		t.Errorf("computed color = %q, want red; nested :where() must not leak #valid-but-absent specificity", got)
	}

	serialized := serializeCSSSelectorList(parsed)
	roundTrip := parseSelectorList(serialized)
	if len(roundTrip) != 1 || !roundTrip[0].matches(node) {
		t.Fatalf("round-trip selector %q did not preserve matching", serialized)
	}
	if roundTrip[0].matches(negative) {
		t.Errorf("round-trip selector %q unexpectedly matched the negative element", serialized)
	}
	if got := selectorSpecificity(roundTrip[0]); got != want {
		t.Errorf("round-trip specificity = %+v, want %+v", got, want)
	}
}


// TestCSSHasSpecificityRespectsNestedWhere verifies :has() uses the
// specificity of its relative selector argument, while a nested :where()
// suppresses specificity from both matching and unmatched alternatives.
func TestCSSHasSpecificityRespectsNestedWhere(t *testing.T) {
	parent := &xhtml.Node{
		Type: xhtml.ElementNode,
		Data: "div",
		Attr: []xhtml.Attribute{{Key: "id", Val: "parent"}},
	}
	child := &xhtml.Node{
		Type: xhtml.ElementNode,
		Data: "span",
		Attr: []xhtml.Attribute{{Key: "class", Val: "child"}},
	}
	parent.AppendChild(child)

	const selector = `div:has(:where(.child, #unmatched))`
	parsed := parseSelectorList(selector)
	if len(parsed) != 1 || !parsed[0].matches(parent) {
		t.Fatalf("selector %q did not match parent through .child", selector)
	}
	want := cssSpecificity{types: 1}
	if got := selectorSpecificity(parsed[0]); got != want {
		t.Errorf("specificity = %+v, want %+v; nested :where() arguments must contribute zero", got, want)
	}

	negative := &xhtml.Node{Type: xhtml.ElementNode, Data: "div"}
	negative.AppendChild(&xhtml.Node{
		Type: xhtml.ElementNode,
		Data: "span",
		Attr: []xhtml.Attribute{{Key: "class", Val: "other"}},
	})
	if parsed[0].matches(negative) {
		t.Errorf("selector %q unexpectedly matched a parent without a .child descendant", selector)
	}

	rules := parseCSS(`
		#parent { color: red; }
		`+selector+` { color: blue; }
	`, 0)
	if len(rules) != 2 {
		t.Fatalf("parseCSS returned %d rules, want two", len(rules))
	}
	if got := computeNodeStyle(parent, rules)["color"]; got != "red" {
		t.Errorf("computed color = %q, want red; unmatched #unmatched inside :where() must not raise :has() specificity", got)
	}

	serialized := serializeCSSSelectorList(parsed)
	roundTrip := parseSelectorList(serialized)
	if len(roundTrip) != 1 || !roundTrip[0].matches(parent) {
		t.Fatalf("round-trip selector %q did not preserve relative matching", serialized)
	}
	if roundTrip[0].matches(negative) {
		t.Errorf("round-trip selector %q unexpectedly matched the negative parent", serialized)
	}
	if got := selectorSpecificity(roundTrip[0]); got != want {
		t.Errorf("round-trip specificity = %+v, want %+v", got, want)
	}
}


// TestCSSHasNestedForgivingIsSpecificityIsIndependentOfBranchOrder verifies
// invalid high-specificity alternatives discarded by nested :is() never leak
// into :has() specificity, regardless of their position among valid branches.
func TestCSSHasNestedForgivingIsSpecificityIsIndependentOfBranchOrder(t *testing.T) {
	parent := &xhtml.Node{
		Type: xhtml.ElementNode,
		Data: "div",
		Attr: []xhtml.Attribute{{Key: "class", Val: "baseline active"}},
	}
	child := &xhtml.Node{
		Type: xhtml.ElementNode,
		Data: "span",
		Attr: []xhtml.Attribute{{Key: "class", Val: "item"}},
	}
	parent.AppendChild(child)

	cases := []struct {
		name string
		args string
	}{
		{
			name: "invalid branch first",
			args: `:not(#discarded, ), .item, #valid-but-absent`,
		},
		{
			name: "invalid branch middle",
			args: `.item, :not(#discarded, ), #valid-but-absent`,
		},
		{
			name: "invalid branch last",
			args: `.item, #valid-but-absent, :not(#discarded, )`,
		},
	}
	want := cssSpecificity{ids: 1, types: 2}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			source := `div:has(> span:is(` + tc.args + `))`
			rules := parseCSS(source+ ` { color: blue; }`, 0)
			if len(rules) != 1 || len(rules[0].selectors) != 1 {
				t.Fatalf("parseCSS(%q) did not preserve its valid nested :is() alternatives", source)
			}
			selector := rules[0].selectors[0]
			if !selector.matches(parent) {
				t.Errorf("selector %q did not match through the surviving .item alternative", source)
			}
			if got := selectorSpecificity(selector); got != want {
				t.Errorf("specificity = %+v, want %+v; discarded #discarded must not affect :has() maximum", got, want)
			}

			serialized := serializeCSSSelectorList(rules[0].selectors)
			roundTrip := parseCSS(serialized+ ` { color: blue; }`, 0)
			if len(roundTrip) != 1 || len(roundTrip[0].selectors) != 1 {
				t.Fatalf("round-trip selector %q did not parse", serialized)
			}
			if !roundTrip[0].selectors[0].matches(parent) {
				t.Errorf("round-trip selector %q lost the surviving .item match", serialized)
			}
			if got := selectorSpecificity(roundTrip[0].selectors[0]); got != want {
				t.Errorf("round-trip specificity = %+v, want %+v", got, want)
			}
			if got := computeNodeStyle(parent, roundTrip)["color"]; got != "blue" {
				t.Errorf("computed color = %q, want blue", got)
			}
		})
	}
}

 
// TestCSSHasNestedForgivingIsRecoveryAcrossSiblingRelations verifies nested
// :is() recovery works for both adjacent and subsequent sibling relations in
// :has(), without leaking the discarded invalid ID branch into specificity.
func TestCSSHasNestedForgivingIsRecoveryAcrossSiblingRelations(t *testing.T) {
	cases := []struct {
		name           string
		combinator     string
		addIntervening bool
	}{
		{name: "adjacent sibling", combinator: "+"},
		{name: "subsequent sibling", combinator: "~", addIntervening: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			root := &xhtml.Node{Type: xhtml.ElementNode, Data: "main"}
			anchor := &xhtml.Node{
				Type: xhtml.ElementNode,
				Data: "div",
				Attr: []xhtml.Attribute{
					{Key: "id", Val: "anchor"},
					{Key: "class", Val: "baseline active"},
				},
			}
			root.AppendChild(anchor)
			if tc.addIntervening {
				root.AppendChild(&xhtml.Node{Type: xhtml.ElementNode, Data: "span", Attr: []xhtml.Attribute{{Key: "class", Val: "other"}}})
			}
			root.AppendChild(&xhtml.Node{Type: xhtml.ElementNode, Data: "span", Attr: []xhtml.Attribute{{Key: "class", Val: "item"}}})

			source := "div:has(" + tc.combinator + " span:is(:not(#discarded, ), .item))"
			parsed := parseSelectorList(source)
			if len(parsed) != 1 || !parsed[0].matches(anchor) {
				t.Fatalf("selector %q did not match through the surviving .item sibling", source)
			}
			want := cssSpecificity{classes: 1, types: 2}
			if got := selectorSpecificity(parsed[0]); got != want {
				t.Errorf("specificity = %+v, want %+v; discarded #discarded must not contribute", got, want)
			}

			negativeRoot := &xhtml.Node{Type: xhtml.ElementNode, Data: "main"}
			negativeAnchor := &xhtml.Node{Type: xhtml.ElementNode, Data: "div"}
			negativeRoot.AppendChild(negativeAnchor)
			if tc.addIntervening {
				negativeRoot.AppendChild(&xhtml.Node{Type: xhtml.ElementNode, Data: "span", Attr: []xhtml.Attribute{{Key: "class", Val: "other"}}})
			}
			negativeRoot.AppendChild(&xhtml.Node{Type: xhtml.ElementNode, Data: "span", Attr: []xhtml.Attribute{{Key: "class", Val: "broken"}}})
			if parsed[0].matches(negativeAnchor) {
				t.Errorf("selector %q unexpectedly matched a sibling that only satisfies the discarded alternative", source)
			}

			rules := parseCSS("\n\t#anchor { color: red; }\n\t" + source + " { color: blue; }\n", 0)
			if len(rules) != 2 {
				t.Fatalf("parseCSS(%q) returned %d rules, want two", source, len(rules))
			}
			if got := computeNodeStyle(anchor, rules)["color"]; got != "red" {
				t.Errorf("computed color = %q, want red; invalid #discarded must not raise sibling :has() specificity", got)
			}

			serialized := serializeCSSSelectorList(parsed)
			roundTrip := parseSelectorList(serialized)
			if len(roundTrip) != 1 || !roundTrip[0].matches(anchor) {
				t.Fatalf("round-trip selector %q did not preserve sibling matching", serialized)
			}
			if roundTrip[0].matches(negativeAnchor) {
				t.Errorf("round-trip selector %q unexpectedly matched the negative anchor", serialized)
			}
			if got := selectorSpecificity(roundTrip[0]); got != want {
				t.Errorf("round-trip specificity = %+v, want %+v", got, want)
			}
		})
	}
}


// TestCSSHasNestedForgivingIsRecoveryAcrossRelativeChain verifies nested
// forgiving recovery in an intermediate sibling compound does not corrupt
// matching or specificity across a multi-compound :has() relative selector.
func TestCSSHasNestedForgivingIsRecoveryAcrossRelativeChain(t *testing.T) {
	root := &xhtml.Node{Type: xhtml.ElementNode, Data: "main"}
	anchor := &xhtml.Node{
		Type: xhtml.ElementNode,
		Data: "div",
		Attr: []xhtml.Attribute{
			{Key: "id", Val: "anchor"},
			{Key: "class", Val: "active featured"},
		},
	}
	root.AppendChild(anchor)
	sibling := &xhtml.Node{
		Type: xhtml.ElementNode,
		Data: "span",
		Attr: []xhtml.Attribute{{Key: "class", Val: "item"}},
	}
	anchor.AppendChild(&xhtml.Node{Type: xhtml.ElementNode, Data: "i"})
	root.AppendChild(sibling)
	target := &xhtml.Node{
		Type: xhtml.ElementNode,
		Data: "em",
		Attr: []xhtml.Attribute{{Key: "id", Val: "target"}},
	}
	sibling.AppendChild(target)

	const source = "div:has(+ span:is(:not(#discarded, ), .item) > em#target)"
	parsed := parseSelectorList(source)
	if len(parsed) != 1 || !parsed[0].matches(anchor) {
		t.Fatalf("selector %q did not match through the sibling-to-descendant chain", source)
	}
	want := cssSpecificity{ids: 1, classes: 1, types: 3}
	if got := selectorSpecificity(parsed[0]); got != want {
		t.Errorf("specificity = %+v, want %+v; discarded #discarded must not be counted", got, want)
	}

	negativeRoot := &xhtml.Node{Type: xhtml.ElementNode, Data: "main"}
	negativeAnchor := &xhtml.Node{Type: xhtml.ElementNode, Data: "div"}
	negativeRoot.AppendChild(negativeAnchor)
	negativeSibling := &xhtml.Node{
		Type: xhtml.ElementNode,
		Data: "span",
		Attr: []xhtml.Attribute{{Key: "class", Val: "broken"}},
	}
	negativeRoot.AppendChild(negativeSibling)
	negativeSibling.AppendChild(&xhtml.Node{Type: xhtml.ElementNode, Data: "em", Attr: []xhtml.Attribute{{Key: "id", Val: "target"}}})
	if parsed[0].matches(negativeAnchor) {
		t.Errorf("selector %q matched a chain whose intermediate sibling only satisfies the discarded branch", source)
	}

	rules := parseCSS(
		"#anchor.active.featured { color: red; }\n" +
			source + " { color: blue; }",
		0,
	)
	if len(rules) != 2 {
		t.Fatalf("parseCSS(%q) returned %d rules, want two", source, len(rules))
	}
	if got := computeNodeStyle(anchor, rules)["color"]; got != "red" {
		t.Errorf("computed color = %q, want red; invalid #discarded must not raise relative-chain specificity", got)
	}

	serialized := serializeCSSSelectorList(parsed)
	roundTrip := parseSelectorList(serialized)
	if len(roundTrip) != 1 || !roundTrip[0].matches(anchor) {
		t.Fatalf("round-trip selector %q did not preserve relative-chain matching", serialized)
	}
	if roundTrip[0].matches(negativeAnchor) {
		t.Errorf("round-trip selector %q unexpectedly matched the negative chain", serialized)
	}
	if got := selectorSpecificity(roundTrip[0]); got != want {
		t.Errorf("round-trip specificity = %+v, want %+v", got, want)
	}
}


// TestCSSHasWhereSpecificityAcrossSiblingRelations verifies :where() keeps
// every nested alternative at zero specificity inside adjacent and
// subsequent-sibling :has() relative selectors.
func TestCSSHasWhereSpecificityAcrossSiblingRelations(t *testing.T) {
	cases := []struct {
		name           string
		combinator     string
		addIntervening bool
	}{
		{name: "adjacent sibling", combinator: "+"},
		{name: "subsequent sibling", combinator: "~", addIntervening: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			root := &xhtml.Node{Type: xhtml.ElementNode, Data: "main"}
			anchor := &xhtml.Node{
				Type: xhtml.ElementNode,
				Data: "div",
				Attr: []xhtml.Attribute{{Key: "id", Val: "anchor"}},
			}
			root.AppendChild(anchor)
			if tc.addIntervening {
				root.AppendChild(&xhtml.Node{
					Type: xhtml.ElementNode, Data: "span",
					Attr: []xhtml.Attribute{{Key: "class", Val: "unrelated"}},
				})
			}
			root.AppendChild(&xhtml.Node{
				Type: xhtml.ElementNode, Data: "span",
				Attr: []xhtml.Attribute{{Key: "class", Val: "item"}},
			})

			source := "div:has(" + tc.combinator + " span:where(.item, #valid-but-absent))"
			parsed := parseSelectorList(source)
			if len(parsed) != 1 || !parsed[0].matches(anchor) {
				t.Fatalf("selector %q did not match through the .item sibling", source)
			}
			want := cssSpecificity{types: 2}
			if got := selectorSpecificity(parsed[0]); got != want {
				t.Errorf("specificity = %+v, want %+v; :where() must suppress nested ID and class specificity", got, want)
			}

			negativeRoot := &xhtml.Node{Type: xhtml.ElementNode, Data: "main"}
			negativeAnchor := &xhtml.Node{Type: xhtml.ElementNode, Data: "div"}
			negativeRoot.AppendChild(negativeAnchor)
			if tc.addIntervening {
				negativeRoot.AppendChild(&xhtml.Node{Type: xhtml.ElementNode, Data: "span"})
			}
			negativeRoot.AppendChild(&xhtml.Node{
				Type: xhtml.ElementNode, Data: "span",
				Attr: []xhtml.Attribute{{Key: "class", Val: "unrelated"}},
			})
			if parsed[0].matches(negativeAnchor) {
				t.Errorf("selector %q unexpectedly matched a sibling outside :where() alternatives", source)
			}

			rules := parseCSS(
				"#anchor { color: red; }\n"+source+" { color: blue; }",
				0,
			)
			if len(rules) != 2 {
				t.Fatalf("parseCSS(%q) returned %d rules, want two", source, len(rules))
			}
			if got := computeNodeStyle(anchor, rules)["color"]; got != "red" {
				t.Errorf("computed color = %q, want red; :where() nested specificity must remain zero", got)
			}

			serialized := serializeCSSSelectorList(parsed)
			roundTrip := parseSelectorList(serialized)
			if len(roundTrip) != 1 || !roundTrip[0].matches(anchor) {
				t.Fatalf("round-trip selector %q did not preserve sibling matching", serialized)
			}
			if roundTrip[0].matches(negativeAnchor) {
				t.Errorf("round-trip selector %q unexpectedly matched the negative sibling", serialized)
			}
			if got := selectorSpecificity(roundTrip[0]); got != want {
				t.Errorf("round-trip specificity = %+v, want %+v", got, want)
			}
		})
	}
}


// TestCSSHasNestedIsWhereSpecificityAcrossRelativeChain verifies a nested
// zero-specificity :where() branch does not distort :is() maximum specificity
// across a sibling-to-descendant :has() relative selector chain.
func TestCSSHasNestedIsWhereSpecificityAcrossRelativeChain(t *testing.T) {
	root := &xhtml.Node{Type: xhtml.ElementNode, Data: "main"}
	anchor := &xhtml.Node{
		Type: xhtml.ElementNode,
		Data: "div",
		Attr: []xhtml.Attribute{{Key: "id", Val: "anchor"}},
	}
	root.AppendChild(anchor)
	sibling := &xhtml.Node{
		Type: xhtml.ElementNode,
		Data: "span",
		Attr: []xhtml.Attribute{{Key: "class", Val: "fallback"}},
	}
	root.AppendChild(sibling)
	sibling.AppendChild(&xhtml.Node{
		Type: xhtml.ElementNode,
		Data: "em",
		Attr: []xhtml.Attribute{{Key: "class", Val: "target"}},
	})

	const source = "div:has(+ span:is(:where(#ignored, .ignored), .fallback) > em.target)"
	parsed := parseSelectorList(source)
	if len(parsed) != 1 || !parsed[0].matches(anchor) {
		t.Fatalf("selector %q did not match through the surviving .fallback chain", source)
	}
	want := cssSpecificity{classes: 2, types: 3}
	if got := selectorSpecificity(parsed[0]); got != want {
		t.Errorf("specificity = %+v, want %+v; nested :where() must contribute zero to :is() maximum", got, want)
	}

	negativeRoot := &xhtml.Node{Type: xhtml.ElementNode, Data: "main"}
	negativeAnchor := &xhtml.Node{Type: xhtml.ElementNode, Data: "div"}
	negativeRoot.AppendChild(negativeAnchor)
	negativeSibling := &xhtml.Node{
		Type: xhtml.ElementNode,
		Data: "span",
		Attr: []xhtml.Attribute{{Key: "class", Val: "other"}},
	}
	negativeRoot.AppendChild(negativeSibling)
	negativeSibling.AppendChild(&xhtml.Node{
		Type: xhtml.ElementNode,
		Data: "em",
		Attr: []xhtml.Attribute{{Key: "class", Val: "target"}},
	})
	if parsed[0].matches(negativeAnchor) {
		t.Errorf("selector %q unexpectedly matched a chain without the surviving .fallback branch", source)
	}

	rules := parseCSS(
		"#anchor { color: red; }\n"+source+" { color: blue; }",
		0,
	)
	if len(rules) != 2 {
		t.Fatalf("parseCSS(%q) returned %d rules, want two", source, len(rules))
	}
	if got := computeNodeStyle(anchor, rules)["color"]; got != "red" {
		t.Errorf("computed color = %q, want red; nested :where() must not leak ID specificity", got)
	}

	serialized := serializeCSSSelectorList(parsed)
	roundTrip := parseSelectorList(serialized)
	if len(roundTrip) != 1 || !roundTrip[0].matches(anchor) {
		t.Fatalf("round-trip selector %q did not preserve relative-chain matching", serialized)
	}
	if roundTrip[0].matches(negativeAnchor) {
		t.Errorf("round-trip selector %q unexpectedly matched the negative chain", serialized)
	}
	if got := selectorSpecificity(roundTrip[0]); got != want {
		t.Errorf("round-trip specificity = %+v, want %+v", got, want)
	}
}


// TestCSSHasNotWhereSpecificity verifies :not() uses its argument's
// specificity while a nested :where() argument contributes zero specificity.
func TestCSSHasNotWhereSpecificity(t *testing.T) {
	root := &xhtml.Node{Type: xhtml.ElementNode, Data: "main"}
	anchor := &xhtml.Node{
		Type: xhtml.ElementNode,
		Data: "div",
		Attr: []xhtml.Attribute{{Key: "id", Val: "anchor"}},
	}
	root.AppendChild(anchor)
	positive := &xhtml.Node{
		Type: xhtml.ElementNode,
		Data: "span",
		Attr: []xhtml.Attribute{{Key: "class", Val: "item"}},
	}
	anchor.AppendChild(positive)

	const source = "div:has(> span:not(:where(#ignored, .blocked)).item)"
	parsed := parseSelectorList(source)
	if len(parsed) != 1 || !parsed[0].matches(anchor) {
		t.Fatalf("selector %q did not match the positive .item child", source)
	}
	want := cssSpecificity{classes: 1, types: 2}
	if got := selectorSpecificity(parsed[0]); got != want {
		t.Errorf("specificity = %+v, want %+v; nested :where() must contribute zero inside :not()", got, want)
	}

	blockedRoot := &xhtml.Node{Type: xhtml.ElementNode, Data: "main"}
	blockedAnchor := &xhtml.Node{Type: xhtml.ElementNode, Data: "div"}
	blockedRoot.AppendChild(blockedAnchor)
	blockedChild := &xhtml.Node{
		Type: xhtml.ElementNode,
		Data: "span",
		Attr: []xhtml.Attribute{{Key: "class", Val: "item blocked"}},
	}
	blockedAnchor.AppendChild(blockedChild)
	if parsed[0].matches(blockedAnchor) {
		t.Errorf("selector %q unexpectedly matched a child rejected by :not(:where(.blocked))", source)
	}

	ignoredRoot := &xhtml.Node{Type: xhtml.ElementNode, Data: "main"}
	ignoredAnchor := &xhtml.Node{Type: xhtml.ElementNode, Data: "div"}
	ignoredRoot.AppendChild(ignoredAnchor)
	ignoredChild := &xhtml.Node{
		Type: xhtml.ElementNode,
		Data: "span",
		Attr: []xhtml.Attribute{{Key: "id", Val: "ignored"}, {Key: "class", Val: "item"}},
	}
	ignoredAnchor.AppendChild(ignoredChild)
	if parsed[0].matches(ignoredAnchor) {
		t.Errorf("selector %q unexpectedly matched a child rejected by :not(:where(#ignored))", source)
	}

	rules := parseCSS("#anchor { color: red; }\n"+source+" { color: blue; }", 0)
	if len(rules) != 2 {
		t.Fatalf("parseCSS(%q) returned %d rules, want two", source, len(rules))
	}
	if got := computeNodeStyle(anchor, rules)["color"]; got != "red" {
		t.Errorf("computed color = %q, want red; :where() must not leak nested ID specificity", got)
	}

	serialized := serializeCSSSelectorList(parsed)
	roundTrip := parseSelectorList(serialized)
	if len(roundTrip) != 1 || !roundTrip[0].matches(anchor) {
		t.Fatalf("round-trip selector %q did not preserve matching", serialized)
	}
	if roundTrip[0].matches(blockedAnchor) || roundTrip[0].matches(ignoredAnchor) {
		t.Errorf("round-trip selector %q matched a child rejected by nested :where()", serialized)
	}
	if got := selectorSpecificity(roundTrip[0]); got != want {
		t.Errorf("round-trip specificity = %+v, want %+v", got, want)
	}
}


// TestCSSHasNotWhereSpecificityAcrossSiblingRelations verifies nested
// :where() alternatives stay zero-specificity under :not() for both sibling
// combinators, while :not() still filters the actual matching candidates.
func TestCSSHasNotWhereSpecificityAcrossSiblingRelations(t *testing.T) {
	cases := []struct {
		name           string
		combinator     string
		addIntervening bool
	}{
		{name: "adjacent sibling", combinator: "+"},
		{name: "subsequent sibling", combinator: "~", addIntervening: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			root := &xhtml.Node{Type: xhtml.ElementNode, Data: "main"}
			anchor := &xhtml.Node{
				Type: xhtml.ElementNode,
				Data: "div",
				Attr: []xhtml.Attribute{{Key: "id", Val: "anchor"}},
			}
			root.AppendChild(anchor)
			if tc.addIntervening {
				root.AppendChild(&xhtml.Node{Type: xhtml.ElementNode, Data: "span", Attr: []xhtml.Attribute{{Key: "class", Val: "other"}}})
			}
			root.AppendChild(&xhtml.Node{
				Type: xhtml.ElementNode,
				Data: "span",
				Attr: []xhtml.Attribute{{Key: "class", Val: "item"}},
			})

			source := "div:has(" + tc.combinator + " span:not(:where(#blocked, .blocked)).item)"
			parsed := parseSelectorList(source)
			if len(parsed) != 1 || !parsed[0].matches(anchor) {
				t.Fatalf("selector %q did not match the unaffected .item sibling", source)
			}
			want := cssSpecificity{classes: 1, types: 2}
			if got := selectorSpecificity(parsed[0]); got != want {
				t.Errorf("specificity = %+v, want %+v; :where() must contribute zero under :not()", got, want)
			}

			for _, blocked := range []struct {
				name string
				attr []xhtml.Attribute
			}{
				{name: "blocked class", attr: []xhtml.Attribute{{Key: "class", Val: "item blocked"}}},
				{name: "blocked ID", attr: []xhtml.Attribute{{Key: "id", Val: "blocked"}, {Key: "class", Val: "item"}}},
			} {
				t.Run(blocked.name, func(t *testing.T) {
					negativeRoot := &xhtml.Node{Type: xhtml.ElementNode, Data: "main"}
					negativeAnchor := &xhtml.Node{Type: xhtml.ElementNode, Data: "div"}
					negativeRoot.AppendChild(negativeAnchor)
					if tc.addIntervening {
						negativeRoot.AppendChild(&xhtml.Node{Type: xhtml.ElementNode, Data: "span"})
					}
					negativeRoot.AppendChild(&xhtml.Node{Type: xhtml.ElementNode, Data: "span", Attr: blocked.attr})
					if parsed[0].matches(negativeAnchor) {
						t.Errorf("selector %q unexpectedly matched sibling rejected by :not(:where())", source)
					}
				})
			}

			rules := parseCSS("#anchor { color: red; }\n"+source+" { color: blue; }", 0)
			if len(rules) != 2 {
				t.Fatalf("parseCSS(%q) returned %d rules, want two", source, len(rules))
			}
			if got := computeNodeStyle(anchor, rules)["color"]; got != "red" {
				t.Errorf("computed color = %q, want red; nested :where() specificity must remain zero", got)
			}

			serialized := serializeCSSSelectorList(parsed)
			roundTrip := parseSelectorList(serialized)
			if len(roundTrip) != 1 || !roundTrip[0].matches(anchor) {
				t.Fatalf("round-trip selector %q did not preserve sibling matching", serialized)
			}
			if got := selectorSpecificity(roundTrip[0]); got != want {
				t.Errorf("round-trip specificity = %+v, want %+v", got, want)
			}
		})
	}
}


// TestCSSHasRejectsNestedHasPseudo verifies the CSS restriction that :has()
// cannot be nested inside another :has() argument.
func TestCSSHasRejectsNestedHasPseudo(t *testing.T) {
	const source = "div:has(> section:has(> span.item))"
	if parsed := parseSelectorList(source); len(parsed) != 0 {
		t.Errorf("parseSelectorList(%q) returned %d selectors, want nested :has() rejected", source, len(parsed))
	}
	if rules := parseCSS(source+" { color: blue; }", 0); len(rules) != 0 {
		t.Errorf("parseCSS(%q) returned %d rules, want nested :has() rule discarded", source, len(rules))
	}
}


// TestCSSHasNestedHasRecoveryBoundaries verifies invalid nested :has() is
// discarded as a top-level selector-list branch, but invalidates the entire
// unforgiving relative selector list when nested inside one :has().
func TestCSSHasNestedHasRecoveryBoundaries(t *testing.T) {
	root := &xhtml.Node{Type: xhtml.ElementNode, Data: "main"}
	anchor := &xhtml.Node{
		Type: xhtml.ElementNode,
		Data: "div",
		Attr: []xhtml.Attribute{{Key: "id", Val: "anchor"}},
	}
	root.AppendChild(anchor)
	anchor.AppendChild(&xhtml.Node{
		Type: xhtml.ElementNode,
		Data: "span",
		Attr: []xhtml.Attribute{{Key: "class", Val: "valid"}},
	})

	const invalidBranch = "div:has(> section:has(> span.item))"
	const validBranch = "div:has(> span.valid)"
	combined := invalidBranch + ", " + validBranch
	parsed := parseSelectorList(combined)
	if len(parsed) != 1 {
		t.Fatalf("parseSelectorList(%q) returned %d selectors, want only the valid top-level branch", combined, len(parsed))
	}
	if !parsed[0].matches(anchor) {
		t.Errorf("surviving selector %q did not match the valid child", serializeCSSSelectorList(parsed))
	}
	serialized := serializeCSSSelectorList(parsed)
	if strings.Contains(serialized, ":has(> section:has(") {
		t.Errorf("serialized selector %q retained the invalid nested :has() branch", serialized)
	}
	roundTrip := parseSelectorList(serialized)
	if len(roundTrip) != 1 || !roundTrip[0].matches(anchor) {
		t.Errorf("round-trip selector %q did not preserve the surviving valid branch", serialized)
	}

	unforgiving := "div:has(> section:has(> span.item), > span.valid)"
	if got := parseSelectorList(unforgiving); len(got) != 0 {
		t.Errorf("parseSelectorList(%q) returned %d selectors, want entire :has() rejected", unforgiving, len(got))
	}
	if got := parseCSS(unforgiving+" { color: blue; }", 0); len(got) != 0 {
		t.Errorf("parseCSS(%q) returned %d rules, want invalid unforgiving :has() rule discarded", unforgiving, len(got))
	}

	rules := parseCSS("div { color: red; }\n"+combined+" { color: blue; }", 0)
	if len(rules) != 2 {
		t.Fatalf("parseCSS(combined selector) returned %d rules, want baseline plus surviving valid rule", len(rules))
	}
	if got := computeNodeStyle(anchor, rules)["color"]; got != "blue" {
		t.Errorf("computed color = %q, want blue from surviving valid :has() branch", got)
	}
}


// TestCSSNotHasRelationalSpecificity verifies :not() can negate a relational
// :has() selector and adopts the specificity of its relative selector.
func TestCSSNotHasRelationalSpecificity(t *testing.T) {
	root := &xhtml.Node{Type: xhtml.ElementNode, Data: "main"}
	anchor := &xhtml.Node{
		Type: xhtml.ElementNode,
		Data: "div",
		Attr: []xhtml.Attribute{{Key: "id", Val: "anchor"}},
	}
	root.AppendChild(anchor)
	anchor.AppendChild(&xhtml.Node{
		Type: xhtml.ElementNode,
		Data: "span",
		Attr: []xhtml.Attribute{{Key: "class", Val: "allowed"}},
	})

	const source = "div:not(:has(> span.blocked))"
	parsed := parseSelectorList(source)
	if len(parsed) != 1 || !parsed[0].matches(anchor) {
		t.Fatalf("selector %q did not match an element without a blocked descendant", source)
	}
	want := cssSpecificity{classes: 1, types: 2}
	if got := selectorSpecificity(parsed[0]); got != want {
		t.Errorf("specificity = %+v, want %+v; :not() must adopt :has() argument specificity", got, want)
	}

	blockedRoot := &xhtml.Node{Type: xhtml.ElementNode, Data: "main"}
	blockedAnchor := &xhtml.Node{Type: xhtml.ElementNode, Data: "div"}
	blockedRoot.AppendChild(blockedAnchor)
	blockedAnchor.AppendChild(&xhtml.Node{
		Type: xhtml.ElementNode,
		Data: "span",
		Attr: []xhtml.Attribute{{Key: "class", Val: "blocked"}},
	})
	if parsed[0].matches(blockedAnchor) {
		t.Errorf("selector %q unexpectedly matched an element with a blocked descendant", source)
	}

	rules := parseCSS("#anchor { color: red; }\n"+source+" { color: blue; }", 0)
	if len(rules) != 2 {
		t.Fatalf("parseCSS(%q) returned %d rules, want two", source, len(rules))
	}
	if got := computeNodeStyle(anchor, rules)["color"]; got != "red" {
		t.Errorf("computed color = %q, want red; :not(:has()) specificity must remain below the ID selector", got)
	}

	serialized := serializeCSSSelectorList(parsed)
	roundTrip := parseSelectorList(serialized)
	if len(roundTrip) != 1 || !roundTrip[0].matches(anchor) {
		t.Fatalf("round-trip selector %q did not preserve relational negation", serialized)
	}
	if roundTrip[0].matches(blockedAnchor) {
		t.Errorf("round-trip selector %q unexpectedly matched the blocked element", serialized)
	}
	if got := selectorSpecificity(roundTrip[0]); got != want {
		t.Errorf("round-trip specificity = %+v, want %+v", got, want)
	}
}


// TestCSSIsForgivesInvalidNestedHasBranch verifies forgiving :is() drops a
// branch containing forbidden nested :has() while preserving an independent
// valid relational branch and its specificity.
func TestCSSIsForgivesInvalidNestedHasBranch(t *testing.T) {
	root := &xhtml.Node{Type: xhtml.ElementNode, Data: "main"}
	anchor := &xhtml.Node{
		Type: xhtml.ElementNode,
		Data: "div",
		Attr: []xhtml.Attribute{{Key: "id", Val: "anchor"}},
	}
	root.AppendChild(anchor)
	anchor.AppendChild(&xhtml.Node{
		Type: xhtml.ElementNode,
		Data: "span",
		Attr: []xhtml.Attribute{{Key: "class", Val: "valid"}},
	})

	const invalidBranch = ":has(> section:has(> span.item))"
	const validBranch = ":has(> span.valid)"
	source := "div:is(" + invalidBranch + ", " + validBranch + ")"
	parsed := parseSelectorList(source)
	if len(parsed) != 1 || !parsed[0].matches(anchor) {
		t.Fatalf("selector %q did not match through its surviving valid :has() branch", source)
	}
	want := cssSpecificity{classes: 1, types: 2}
	if got := selectorSpecificity(parsed[0]); got != want {
		t.Errorf("specificity = %+v, want %+v; invalid nested :has() branch must not affect :is() maximum", got, want)
	}

	negativeRoot := &xhtml.Node{Type: xhtml.ElementNode, Data: "main"}
	negativeAnchor := &xhtml.Node{Type: xhtml.ElementNode, Data: "div"}
	negativeRoot.AppendChild(negativeAnchor)
	negativeAnchor.AppendChild(&xhtml.Node{
		Type: xhtml.ElementNode,
		Data: "span",
		Attr: []xhtml.Attribute{{Key: "class", Val: "other"}},
	})
	if parsed[0].matches(negativeAnchor) {
		t.Errorf("selector %q unexpectedly matched without the surviving valid relational condition", source)
	}

	rules := parseCSS("div { color: red; }\n"+source+" { color: blue; }", 0)
	if len(rules) != 2 {
		t.Fatalf("parseCSS(%q) returned %d rules, want two", source, len(rules))
	}
	if got := computeNodeStyle(anchor, rules)["color"]; got != "blue" {
		t.Errorf("computed color = %q, want blue from surviving :is() branch", got)
	}

	serialized := serializeCSSSelectorList(parsed)
	if strings.Contains(serialized, "section:has(") {
		t.Errorf("serialized selector %q retained the invalid nested :has() branch", serialized)
	}
	roundTrip := parseSelectorList(serialized)
	if len(roundTrip) != 1 || !roundTrip[0].matches(anchor) {
		t.Fatalf("round-trip selector %q did not preserve the valid relational branch", serialized)
	}
	if got := selectorSpecificity(roundTrip[0]); got != want {
		t.Errorf("round-trip specificity = %+v, want %+v", got, want)
	}
}


// TestCSSWhereForgivesInvalidNestedHasBranch verifies :where() discards an
// invalid nested relational branch, preserves a valid :has() branch, and
// contributes zero specificity to the outer selector.
func TestCSSWhereForgivesInvalidNestedHasBranch(t *testing.T) {
	root := &xhtml.Node{Type: xhtml.ElementNode, Data: "main"}
	anchor := &xhtml.Node{
		Type: xhtml.ElementNode,
		Data: "div",
		Attr: []xhtml.Attribute{{Key: "class", Val: "baseline"}},
	}
	root.AppendChild(anchor)
	anchor.AppendChild(&xhtml.Node{
		Type: xhtml.ElementNode,
		Data: "span",
		Attr: []xhtml.Attribute{{Key: "class", Val: "valid"}},
	})

	const invalidBranch = ":has(> section:has(> span.item))"
	const validBranch = ":has(> span.valid)"
	source := "div:where(" + invalidBranch + ", " + validBranch + ")"
	parsed := parseSelectorList(source)
	if len(parsed) != 1 || !parsed[0].matches(anchor) {
		t.Fatalf("selector %q did not match through its surviving valid :has() branch", source)
	}
	want := cssSpecificity{types: 1}
	if got := selectorSpecificity(parsed[0]); got != want {
		t.Errorf("specificity = %+v, want %+v; :where() must contribute zero", got, want)
	}

	negativeRoot := &xhtml.Node{Type: xhtml.ElementNode, Data: "main"}
	negativeAnchor := &xhtml.Node{Type: xhtml.ElementNode, Data: "div"}
	negativeRoot.AppendChild(negativeAnchor)
	negativeAnchor.AppendChild(&xhtml.Node{
		Type: xhtml.ElementNode,
		Data: "span",
		Attr: []xhtml.Attribute{{Key: "class", Val: "other"}},
	})
	if parsed[0].matches(negativeAnchor) {
		t.Errorf("selector %q unexpectedly matched without the surviving relational condition", source)
	}

	rules := parseCSS("div.baseline { color: red; }\n"+source+" { color: blue; }", 0)
	if len(rules) != 2 {
		t.Fatalf("parseCSS(%q) returned %d rules, want two", source, len(rules))
	}
	if got := computeNodeStyle(anchor, rules)["color"]; got != "red" {
		t.Errorf("computed color = %q, want red because :where() contributes zero specificity", got)
	}

	serialized := serializeCSSSelectorList(parsed)
	if strings.Contains(serialized, "section:has(") {
		t.Errorf("serialized selector %q retained the invalid nested :has() branch", serialized)
	}
	roundTrip := parseSelectorList(serialized)
	if len(roundTrip) != 1 || !roundTrip[0].matches(anchor) {
		t.Fatalf("round-trip selector %q did not preserve the valid relational branch", serialized)
	}
	if got := selectorSpecificity(roundTrip[0]); got != want {
		t.Errorf("round-trip specificity = %+v, want %+v", got, want)
	}
}


// TestCSSNotIsForgivingNestedHasRecovery verifies an inner forgiving :is()
// discards a forbidden nested :has() branch before :not() evaluates and
// computes specificity from the surviving valid alternative.
func TestCSSNotIsForgivingNestedHasRecovery(t *testing.T) {
	root := &xhtml.Node{Type: xhtml.ElementNode, Data: "main"}
	anchor := &xhtml.Node{
		Type: xhtml.ElementNode,
		Data: "div",
		Attr: []xhtml.Attribute{{Key: "id", Val: "anchor"}},
	}
	root.AppendChild(anchor)
	anchor.AppendChild(&xhtml.Node{
		Type: xhtml.ElementNode,
		Data: "span",
		Attr: []xhtml.Attribute{{Key: "class", Val: "allowed"}},
	})

	const invalidBranch = ":has(> section:has(> span.item))"
	const source = "div:not(:is(" + invalidBranch + ", .blocked))"
	parsed := parseSelectorList(source)
	if len(parsed) != 1 || !parsed[0].matches(anchor) {
		t.Fatalf("selector %q did not match an element without the surviving .blocked alternative", source)
	}
	want := cssSpecificity{classes: 1, types: 1}
	if got := selectorSpecificity(parsed[0]); got != want {
		t.Errorf("specificity = %+v, want %+v; :not() must use only surviving :is() branch specificity", got, want)
	}

	blockedRoot := &xhtml.Node{Type: xhtml.ElementNode, Data: "main"}
	blockedAnchor := &xhtml.Node{
		Type: xhtml.ElementNode,
		Data: "div",
		Attr: []xhtml.Attribute{{Key: "class", Val: "blocked"}},
	}
	blockedRoot.AppendChild(blockedAnchor)
	blockedAnchor.AppendChild(&xhtml.Node{
		Type: xhtml.ElementNode,
		Data: "span",
		Attr: []xhtml.Attribute{{Key: "class", Val: "blocked"}},
	})
	if parsed[0].matches(blockedAnchor) {
		t.Errorf("selector %q unexpectedly matched an element satisfying the surviving .blocked alternative", source)
	}

	rules := parseCSS("#anchor { color: red; }\n"+source+" { color: blue; }", 0)
	if len(rules) != 2 {
		t.Fatalf("parseCSS(%q) returned %d rules, want two", source, len(rules))
	}
	if got := computeNodeStyle(anchor, rules)["color"]; got != "red" {
		t.Errorf("computed color = %q, want red; discarded nested :has() must not leak specificity", got)
	}

	serialized := serializeCSSSelectorList(parsed)
	if strings.Contains(serialized, "section:has(") {
		t.Errorf("serialized selector %q retained the invalid nested :has() branch", serialized)
	}
	roundTrip := parseSelectorList(serialized)
	if len(roundTrip) != 1 || !roundTrip[0].matches(anchor) {
		t.Fatalf("round-trip selector %q did not preserve :not(:is()) matching", serialized)
	}
	if roundTrip[0].matches(blockedAnchor) {
		t.Errorf("round-trip selector %q unexpectedly matched the blocked element", serialized)
	}
	if got := selectorSpecificity(roundTrip[0]); got != want {
		t.Errorf("round-trip specificity = %+v, want %+v", got, want)
	}
}


// TestCSSIsSpecificityWithNotHasAlternative verifies :is() computes the
// maximum specificity from a relational :not(:has()) alternative and a
// simpler class fallback, while matching follows the selected branch.
func TestCSSIsSpecificityWithNotHasAlternative(t *testing.T) {
	root := &xhtml.Node{Type: xhtml.ElementNode, Data: "main"}
	anchor := &xhtml.Node{
		Type: xhtml.ElementNode,
		Data: "div",
		Attr: []xhtml.Attribute{{Key: "id", Val: "anchor"}},
	}
	root.AppendChild(anchor)
	anchor.AppendChild(&xhtml.Node{
		Type: xhtml.ElementNode,
		Data: "span",
		Attr: []xhtml.Attribute{{Key: "class", Val: "allowed"}},
	})

	const source = "div:is(:not(:has(> span.blocked)), .fallback)"
	parsed := parseSelectorList(source)
	if len(parsed) != 1 || !parsed[0].matches(anchor) {
		t.Fatalf("selector %q did not match through the relational-negation alternative", source)
	}
	want := cssSpecificity{classes: 1, types: 2}
	if got := selectorSpecificity(parsed[0]); got != want {
		t.Errorf("specificity = %+v, want %+v; :is() must use the maximum :not(:has()) alternative", got, want)
	}

	blockedRoot := &xhtml.Node{Type: xhtml.ElementNode, Data: "main"}
	blockedAnchor := &xhtml.Node{Type: xhtml.ElementNode, Data: "div"}
	blockedRoot.AppendChild(blockedAnchor)
	blockedAnchor.AppendChild(&xhtml.Node{
		Type: xhtml.ElementNode,
		Data: "span",
		Attr: []xhtml.Attribute{{Key: "class", Val: "blocked"}},
	})
	if parsed[0].matches(blockedAnchor) {
		t.Errorf("selector %q unexpectedly matched an element with a blocked descendant", source)
	}

	rules := parseCSS("#anchor { color: red; }\n"+source+" { color: blue; }", 0)
	if len(rules) != 2 {
		t.Fatalf("parseCSS(%q) returned %d rules, want two", source, len(rules))
	}
	if got := computeNodeStyle(anchor, rules)["color"]; got != "red" {
		t.Errorf("computed color = %q, want red; relational :is() specificity must remain below ID", got)
	}

	serialized := serializeCSSSelectorList(parsed)
	roundTrip := parseSelectorList(serialized)
	if len(roundTrip) != 1 || !roundTrip[0].matches(anchor) {
		t.Fatalf("round-trip selector %q did not preserve relational-negation matching", serialized)
	}
	if roundTrip[0].matches(blockedAnchor) {
		t.Errorf("round-trip selector %q unexpectedly matched the blocked element", serialized)
	}
	if got := selectorSpecificity(roundTrip[0]); got != want {
		t.Errorf("round-trip specificity = %+v, want %+v", got, want)
	}
}


// TestCSSWhereNotHasZeroSpecificity verifies a relational negation nested
// inside :where() filters matching candidates without contributing any
// specificity to the outer selector.
func TestCSSWhereNotHasZeroSpecificity(t *testing.T) {
	root := &xhtml.Node{Type: xhtml.ElementNode, Data: "main"}
	anchor := &xhtml.Node{
		Type: xhtml.ElementNode,
		Data: "div",
		Attr: []xhtml.Attribute{{Key: "class", Val: "baseline"}},
	}
	root.AppendChild(anchor)
	anchor.AppendChild(&xhtml.Node{
		Type: xhtml.ElementNode,
		Data: "span",
		Attr: []xhtml.Attribute{{Key: "class", Val: "allowed"}},
	})

	const source = "div:where(:not(:has(> span.blocked)))"
	parsed := parseSelectorList(source)
	if len(parsed) != 1 || !parsed[0].matches(anchor) {
		t.Fatalf("selector %q did not match an element without a blocked descendant", source)
	}
	want := cssSpecificity{types: 1}
	if got := selectorSpecificity(parsed[0]); got != want {
		t.Errorf("specificity = %+v, want %+v; :where() must suppress nested :not(:has()) specificity", got, want)
	}

	blockedRoot := &xhtml.Node{Type: xhtml.ElementNode, Data: "main"}
	blockedAnchor := &xhtml.Node{Type: xhtml.ElementNode, Data: "div"}
	blockedRoot.AppendChild(blockedAnchor)
	blockedAnchor.AppendChild(&xhtml.Node{
		Type: xhtml.ElementNode,
		Data: "span",
		Attr: []xhtml.Attribute{{Key: "class", Val: "blocked"}},
	})
	if parsed[0].matches(blockedAnchor) {
		t.Errorf("selector %q unexpectedly matched an element with a blocked descendant", source)
	}

	rules := parseCSS("div.baseline { color: red; }\n"+source+" { color: blue; }", 0)
	if len(rules) != 2 {
		t.Fatalf("parseCSS(%q) returned %d rules, want two", source, len(rules))
	}
	if got := computeNodeStyle(anchor, rules)["color"]; got != "red" {
		t.Errorf("computed color = %q, want red because nested :not(:has()) contributes zero in :where()", got)
	}

	serialized := serializeCSSSelectorList(parsed)
	roundTrip := parseSelectorList(serialized)
	if len(roundTrip) != 1 || !roundTrip[0].matches(anchor) {
		t.Fatalf("round-trip selector %q did not preserve relational negation", serialized)
	}
	if roundTrip[0].matches(blockedAnchor) {
		t.Errorf("round-trip selector %q unexpectedly matched the blocked element", serialized)
	}
	if got := selectorSpecificity(roundTrip[0]); got != want {
		t.Errorf("round-trip specificity = %+v, want %+v", got, want)
	}
}


// TestCSSIsWhereNotHasDeepSpecificityComposition verifies nested :where(),
// :not(), and :has() composition inside :is(): :where() contributes zero,
// while :is() takes the maximum specificity of its surviving alternatives.
func TestCSSIsWhereNotHasDeepSpecificityComposition(t *testing.T) {
	root := &xhtml.Node{Type: xhtml.ElementNode, Data: "main"}
	anchor := &xhtml.Node{
		Type: xhtml.ElementNode,
		Data: "div",
		Attr: []xhtml.Attribute{
			{Key: "id", Val: "anchor"},
			{Key: "class", Val: "baseline active"},
		},
	}
	root.AppendChild(anchor)
	anchor.AppendChild(&xhtml.Node{
		Type: xhtml.ElementNode,
		Data: "span",
		Attr: []xhtml.Attribute{{Key: "class", Val: "allowed"}},
	})

	const source = "div:is(:where(:not(:has(> span#blocked))), .fallback)"
	parsed := parseSelectorList(source)
	if len(parsed) != 1 || !parsed[0].matches(anchor) {
		t.Fatalf("selector %q did not match through the relational-negation alternative", source)
	}
	want := cssSpecificity{classes: 1, types: 1}
	if got := selectorSpecificity(parsed[0]); got != want {
		t.Errorf("specificity = %+v, want %+v; :where() must zero nested :not(:has()) before :is() takes its maximum", got, want)
	}

	blockedRoot := &xhtml.Node{Type: xhtml.ElementNode, Data: "main"}
	blockedAnchor := &xhtml.Node{Type: xhtml.ElementNode, Data: "div"}
	blockedRoot.AppendChild(blockedAnchor)
	blockedAnchor.AppendChild(&xhtml.Node{
		Type: xhtml.ElementNode,
		Data: "span",
		Attr: []xhtml.Attribute{{Key: "id", Val: "blocked"}},
	})
	if parsed[0].matches(blockedAnchor) {
		t.Errorf("selector %q unexpectedly matched an element with the blocked relative descendant", source)
	}

	rules := parseCSS(".baseline.active { color: red; }\n"+source+" { color: blue; }", 0)
	if len(rules) != 2 {
		t.Fatalf("parseCSS(%q) returned %d rules, want two", source, len(rules))
	}
	if got := computeNodeStyle(anchor, rules)["color"]; got != "red" {
		t.Errorf("computed color = %q, want red; leaked ID specificity from inside :where() must not outrank two classes", got)
	}

	serialized := serializeCSSSelectorList(parsed)
	roundTrip := parseSelectorList(serialized)
	if len(roundTrip) != 1 || !roundTrip[0].matches(anchor) {
		t.Fatalf("round-trip selector %q did not preserve matching", serialized)
	}
	if roundTrip[0].matches(blockedAnchor) {
		t.Errorf("round-trip selector %q unexpectedly matched the blocked element", serialized)
	}
	if got := selectorSpecificity(roundTrip[0]); got != want {
		t.Errorf("round-trip specificity = %+v, want %+v", got, want)
	}
	if again := serializeCSSSelectorList(roundTrip); again != serialized {
		t.Errorf("selector serialization is not idempotent: first %q, second %q", serialized, again)
	}
}


// TestCSSNotWhereHasZeroSpecificity verifies :not() adopts the zero
// specificity of a nested :where(), even when :where() contains :has().
func TestCSSNotWhereHasZeroSpecificity(t *testing.T) {
	root := &xhtml.Node{Type: xhtml.ElementNode, Data: "main"}
	anchor := &xhtml.Node{
		Type: xhtml.ElementNode,
		Data: "div",
		Attr: []xhtml.Attribute{{Key: "class", Val: "baseline"}},
	}
	root.AppendChild(anchor)
	anchor.AppendChild(&xhtml.Node{
		Type: xhtml.ElementNode,
		Data: "span",
		Attr: []xhtml.Attribute{{Key: "class", Val: "allowed"}},
	})

	const source = "div:not(:where(:has(> span#blocked)))"
	parsed := parseSelectorList(source)
	if len(parsed) != 1 || !parsed[0].matches(anchor) {
		t.Fatalf("selector %q did not match an element without a blocked relative descendant", source)
	}
	want := cssSpecificity{types: 1}
	if got := selectorSpecificity(parsed[0]); got != want {
		t.Errorf("specificity = %+v, want %+v; :not() must inherit zero specificity from :where()", got, want)
	}

	blockedRoot := &xhtml.Node{Type: xhtml.ElementNode, Data: "main"}
	blockedAnchor := &xhtml.Node{Type: xhtml.ElementNode, Data: "div"}
	blockedRoot.AppendChild(blockedAnchor)
	blockedAnchor.AppendChild(&xhtml.Node{
		Type: xhtml.ElementNode,
		Data: "span",
		Attr: []xhtml.Attribute{{Key: "id", Val: "blocked"}},
	})
	if parsed[0].matches(blockedAnchor) {
		t.Errorf("selector %q unexpectedly matched an element with the blocked relative descendant", source)
	}

	rules := parseCSS(".baseline { color: red; }\n"+source+" { color: blue; }", 0)
	if len(rules) != 2 {
		t.Fatalf("parseCSS(%q) returned %d rules, want two", source, len(rules))
	}
	if got := computeNodeStyle(anchor, rules)["color"]; got != "red" {
		t.Errorf("computed color = %q, want red; nested ID specificity must be suppressed by :where()", got)
	}

	serialized := serializeCSSSelectorList(parsed)
	roundTrip := parseSelectorList(serialized)
	if len(roundTrip) != 1 || !roundTrip[0].matches(anchor) {
		t.Fatalf("round-trip selector %q did not preserve matching", serialized)
	}
	if roundTrip[0].matches(blockedAnchor) {
		t.Errorf("round-trip selector %q unexpectedly matched the blocked element", serialized)
	}
	if got := selectorSpecificity(roundTrip[0]); got != want {
		t.Errorf("round-trip specificity = %+v, want %+v", got, want)
	}
	if again := serializeCSSSelectorList(roundTrip); again != serialized {
		t.Errorf("selector serialization is not idempotent: first %q, second %q", serialized, again)
	}
}


// TestCSSNotWhereIsSpecificitySuppression verifies :where() suppresses the
// maximum specificity of a nested forgiving :is(), including when wrapped
// by :not().
func TestCSSNotWhereIsSpecificitySuppression(t *testing.T) {
	root := &xhtml.Node{Type: xhtml.ElementNode, Data: "main"}
	anchor := &xhtml.Node{
		Type: xhtml.ElementNode,
		Data: "div",
		Attr: []xhtml.Attribute{{Key: "class", Val: "baseline"}},
	}
	root.AppendChild(anchor)

	const source = "div:not(:where(:is(.blocked, #blocked)))"
	parsed := parseSelectorList(source)
	if len(parsed) != 1 || !parsed[0].matches(anchor) {
		t.Fatalf("selector %q did not match a subject without either blocked marker", source)
	}
	want := cssSpecificity{types: 1}
	if got := selectorSpecificity(parsed[0]); got != want {
		t.Errorf("specificity = %+v, want %+v; :where() must suppress the inner :is() maximum before :not() adopts it", got, want)
	}

	for _, attr := range []xhtml.Attribute{
		{Key: "class", Val: "blocked"},
		{Key: "id", Val: "blocked"},
	} {
		blockedRoot := &xhtml.Node{Type: xhtml.ElementNode, Data: "main"}
		blocked := &xhtml.Node{
			Type: xhtml.ElementNode,
			Data: "div",
			Attr: []xhtml.Attribute{attr},
		}
		blockedRoot.AppendChild(blocked)
		if parsed[0].matches(blocked) {
			t.Errorf("selector %q unexpectedly matched subject with %s=%q", source, attr.Key, attr.Val)
		}
	}

	rules := parseCSS(".baseline { color: red; }\n"+source+" { color: blue; }", 0)
	if len(rules) != 2 {
		t.Fatalf("parseCSS(%q) returned %d rules, want two", source, len(rules))
	}
	if got := computeNodeStyle(anchor, rules)["color"]; got != "red" {
		t.Errorf("computed color = %q, want red; nested ID specificity must be suppressed by :where()", got)
	}

	serialized := serializeCSSSelectorList(parsed)
	roundTrip := parseSelectorList(serialized)
	if len(roundTrip) != 1 || !roundTrip[0].matches(anchor) {
		t.Fatalf("round-trip selector %q did not preserve matching", serialized)
	}
	if got := selectorSpecificity(roundTrip[0]); got != want {
		t.Errorf("round-trip specificity = %+v, want %+v", got, want)
	}
	if again := serializeCSSSelectorList(roundTrip); again != serialized {
		t.Errorf("selector serialization is not idempotent: first %q, second %q", serialized, again)
	}
}


// TestCSSHasSiblingNotWhereIsSpecificity verifies a relative sibling
// compound can nest :not(:where(:is(...))) without leaking the inner
// :is() maximum through :not() and :has().
func TestCSSHasSiblingNotWhereIsSpecificity(t *testing.T) {
	root := &xhtml.Node{Type: xhtml.ElementNode, Data: "main"}
	anchor := &xhtml.Node{
		Type: xhtml.ElementNode,
		Data: "div",
		Attr: []xhtml.Attribute{{Key: "class", Val: "baseline active"}},
	}
	root.AppendChild(anchor)
	sibling := &xhtml.Node{
		Type: xhtml.ElementNode,
		Data: "span",
		Attr: []xhtml.Attribute{{Key: "class", Val: "allowed"}},
	}
	root.AppendChild(sibling)

	const source = "div:has(+ span:not(:where(:is(.blocked, #blocked))))"
	parsed := parseSelectorList(source)
	if len(parsed) != 1 || !parsed[0].matches(anchor) {
		t.Fatalf("selector %q did not match through its allowed adjacent sibling", source)
	}
	want := cssSpecificity{types: 2}
	if got := selectorSpecificity(parsed[0]); got != want {
		t.Errorf("specificity = %+v, want %+v; nested :where() must suppress :is() specificity inside :has()", got, want)
	}

	for _, attr := range []xhtml.Attribute{
		{Key: "class", Val: "blocked"},
		{Key: "id", Val: "blocked"},
	} {
		blockedRoot := &xhtml.Node{Type: xhtml.ElementNode, Data: "main"}
		blockedAnchor := &xhtml.Node{Type: xhtml.ElementNode, Data: "div"}
		blockedSibling := &xhtml.Node{
			Type: xhtml.ElementNode,
			Data: "span",
			Attr: []xhtml.Attribute{attr},
		}
		blockedRoot.AppendChild(blockedAnchor)
		blockedRoot.AppendChild(blockedSibling)
		if parsed[0].matches(blockedAnchor) {
			t.Errorf("selector %q unexpectedly matched adjacent sibling with %s=%q", source, attr.Key, attr.Val)
		}
	}

	rules := parseCSS(".baseline.active { color: red; }\n"+source+" { color: blue; }", 0)
	if len(rules) != 2 {
		t.Fatalf("parseCSS(%q) returned %d rules, want two", source, len(rules))
	}
	if got := computeNodeStyle(anchor, rules)["color"]; got != "red" {
		t.Errorf("computed color = %q, want red; inner #blocked specificity must not escape :where()", got)
	}

	serialized := serializeCSSSelectorList(parsed)
	roundTrip := parseSelectorList(serialized)
	if len(roundTrip) != 1 || !roundTrip[0].matches(anchor) {
		t.Fatalf("round-trip selector %q did not preserve sibling matching", serialized)
	}
	if got := selectorSpecificity(roundTrip[0]); got != want {
		t.Errorf("round-trip specificity = %+v, want %+v", got, want)
	}
	if again := serializeCSSSelectorList(roundTrip); again != serialized {
		t.Errorf("selector serialization is not idempotent: first %q, second %q", serialized, again)
	}
}


// TestCSSHasGeneralSiblingNotWhereIsSpecificity verifies the nested
// functional sibling condition also searches past intervening siblings
// without leaking :is() specificity through :where().
func TestCSSHasGeneralSiblingNotWhereIsSpecificity(t *testing.T) {
	root := &xhtml.Node{Type: xhtml.ElementNode, Data: "main"}
	anchor := &xhtml.Node{
		Type: xhtml.ElementNode,
		Data: "div",
		Attr: []xhtml.Attribute{{Key: "class", Val: "baseline active"}},
	}
	root.AppendChild(anchor)
	root.AppendChild(&xhtml.Node{Type: xhtml.ElementNode, Data: "em"})
	sibling := &xhtml.Node{
		Type: xhtml.ElementNode,
		Data: "span",
		Attr: []xhtml.Attribute{{Key: "class", Val: "allowed"}},
	}
	root.AppendChild(sibling)

	const source = "div:has(~ span:not(:where(:is(.blocked, #blocked))))"
	parsed := parseSelectorList(source)
	if len(parsed) != 1 || !parsed[0].matches(anchor) {
		t.Fatalf("selector %q did not match the later allowed sibling", source)
	}
	want := cssSpecificity{types: 2}
	if got := selectorSpecificity(parsed[0]); got != want {
		t.Errorf("specificity = %+v, want %+v; :where() must suppress nested :is() specificity", got, want)
	}

	for _, attr := range []xhtml.Attribute{
		{Key: "class", Val: "blocked"},
		{Key: "id", Val: "blocked"},
	} {
		blockedRoot := &xhtml.Node{Type: xhtml.ElementNode, Data: "main"}
		blockedAnchor := &xhtml.Node{Type: xhtml.ElementNode, Data: "div"}
		blockedRoot.AppendChild(blockedAnchor)
		blockedRoot.AppendChild(&xhtml.Node{Type: xhtml.ElementNode, Data: "em"})
		blockedRoot.AppendChild(&xhtml.Node{
			Type: xhtml.ElementNode,
			Data: "span",
			Attr: []xhtml.Attribute{attr},
		})
		if parsed[0].matches(blockedAnchor) {
			t.Errorf("selector %q unexpectedly matched later sibling with %s=%q", source, attr.Key, attr.Val)
		}
	}

	rules := parseCSS(".baseline.active { color: red; }\n"+source+" { color: blue; }", 0)
	if len(rules) != 2 {
		t.Fatalf("parseCSS(%q) returned %d rules, want two", source, len(rules))
	}
	if got := computeNodeStyle(anchor, rules)["color"]; got != "red" {
		t.Errorf("computed color = %q, want red; inner #blocked specificity must not escape :where()", got)
	}

	serialized := serializeCSSSelectorList(parsed)
	roundTrip := parseSelectorList(serialized)
	if len(roundTrip) != 1 || !roundTrip[0].matches(anchor) {
		t.Fatalf("round-trip selector %q did not preserve general-sibling matching", serialized)
	}
	if got := selectorSpecificity(roundTrip[0]); got != want {
		t.Errorf("round-trip specificity = %+v, want %+v", got, want)
	}
	if again := serializeCSSSelectorList(roundTrip); again != serialized {
		t.Errorf("selector serialization is not idempotent: first %q, second %q", serialized, again)
	}
}


// TestCSSIsFallbackAfterWhereNotHasFails verifies :is() continues to its
// independent fallback alternative when the relational :where(:not(:has()))
// branch does not match, without changing maximum-specificity semantics.
func TestCSSIsFallbackAfterWhereNotHasFails(t *testing.T) {
	root := &xhtml.Node{Type: xhtml.ElementNode, Data: "main"}
	anchor := &xhtml.Node{
		Type: xhtml.ElementNode,
		Data: "div",
		Attr: []xhtml.Attribute{{Key: "class", Val: "fallback baseline active"}},
	}
	root.AppendChild(anchor)
	anchor.AppendChild(&xhtml.Node{
		Type: xhtml.ElementNode,
		Data: "span",
		Attr: []xhtml.Attribute{{Key: "id", Val: "blocked"}},
	})

	const source = "div:is(:where(:not(:has(> span#blocked))), .fallback)"
	parsed := parseSelectorList(source)
	if len(parsed) != 1 || !parsed[0].matches(anchor) {
		t.Fatalf("selector %q did not match through .fallback after its relational branch failed", source)
	}
	want := cssSpecificity{classes: 1, types: 1}
	if got := selectorSpecificity(parsed[0]); got != want {
		t.Errorf("specificity = %+v, want %+v; :is() maximum must include its valid fallback branch", got, want)
	}

	negativeRoot := &xhtml.Node{Type: xhtml.ElementNode, Data: "main"}
	negative := &xhtml.Node{Type: xhtml.ElementNode, Data: "div"}
	negativeRoot.AppendChild(negative)
	negative.AppendChild(&xhtml.Node{
		Type: xhtml.ElementNode,
		Data: "span",
		Attr: []xhtml.Attribute{{Key: "id", Val: "blocked"}},
	})
	if parsed[0].matches(negative) {
		t.Errorf("selector %q unexpectedly matched after relational branch failed without .fallback", source)
	}

	rules := parseCSS(".baseline.active { color: red; }\n"+source+" { color: blue; }", 0)
	if len(rules) != 2 {
		t.Fatalf("parseCSS(%q) returned %d rules, want two", source, len(rules))
	}
	if got := computeNodeStyle(anchor, rules)["color"]; got != "red" {
		t.Errorf("computed color = %q, want red; fallback specificity should remain below two classes", got)
	}

	serialized := serializeCSSSelectorList(parsed)
	roundTrip := parseSelectorList(serialized)
	if len(roundTrip) != 1 || !roundTrip[0].matches(anchor) {
		t.Fatalf("round-trip selector %q did not preserve fallback matching", serialized)
	}
	if got := selectorSpecificity(roundTrip[0]); got != want {
		t.Errorf("round-trip specificity = %+v, want %+v", got, want)
	}
	if again := serializeCSSSelectorList(roundTrip); again != serialized {
		t.Errorf("selector serialization is not idempotent: first %q, second %q", serialized, again)
	}
}


// TestCSSHasMixedSiblingListUsesForgivingIsAlternatives verifies that invalid
// alternatives are discarded inside :is(), while the surrounding :has()
// relative-selector list keeps its unforgiving branch semantics.
func TestCSSHasMixedSiblingListUsesForgivingIsAlternatives(t *testing.T) {
	const source = "div:has(+ span:is(.adjacent, >), ~ span:is(.later, #))"
	parsed := parseSelectorList(source)
	if len(parsed) != 1 {
		t.Fatalf("parseSelectorList(%q) returned %d selectors, want one", source, len(parsed))
	}

	makeAnchor := func(withAdjacent, withLater bool) *xhtml.Node {
		root := &xhtml.Node{Type: xhtml.ElementNode, Data: "main"}
		anchor := &xhtml.Node{
			Type: xhtml.ElementNode,
			Data: "div",
			Attr: []xhtml.Attribute{{Key: "class", Val: "baseline active"}},
		}
		root.AppendChild(anchor)
		if withAdjacent {
			root.AppendChild(&xhtml.Node{
				Type: xhtml.ElementNode,
				Data: "span",
				Attr: []xhtml.Attribute{{Key: "class", Val: "adjacent"}},
			})
		} else {
			root.AppendChild(&xhtml.Node{Type: xhtml.ElementNode, Data: "em"})
		}
		if withLater {
			root.AppendChild(&xhtml.Node{
				Type: xhtml.ElementNode,
				Data: "span",
				Attr: []xhtml.Attribute{{Key: "class", Val: "later"}},
			})
		}
		return anchor
	}

	adjacentAnchor := makeAnchor(true, false)
	if !parsed[0].matches(adjacentAnchor) {
		t.Errorf("selector %q did not match its valid adjacent-sibling :is() alternative", source)
	}
	generalAnchor := makeAnchor(false, true)
	if !parsed[0].matches(generalAnchor) {
		t.Errorf("selector %q did not match its valid general-sibling :is() alternative", source)
	}
	negativeAnchor := makeAnchor(false, false)
	if parsed[0].matches(negativeAnchor) {
		t.Errorf("selector %q unexpectedly matched without a valid sibling alternative", source)
	}

	// The invalid nested alternatives (>, bare #) must not contribute
	// specificity. Each surviving :is() branch contributes one class and
	// one type; :has() takes the maximum branch, then the outer div adds a type.
	want := cssSpecificity{classes: 1, types: 2}
	if got := selectorSpecificity(parsed[0]); got != want {
		t.Errorf("specificity = %+v, want %+v", got, want)
	}

	rules := parseCSS(".baseline.active { color: red; }\n"+source+" { color: blue; }", 0)
	if len(rules) != 2 {
		t.Fatalf("parseCSS returned %d rules, want two", len(rules))
	}
	if got := computeNodeStyle(adjacentAnchor, rules)["color"]; got != "red" {
		t.Errorf("computed color = %q, want red; surviving :is() specificity must remain below two classes", got)
	}

	serialized := serializeCSSSelectorList(parsed)
	roundTrip := parseSelectorList(serialized)
	if len(roundTrip) != 1 || !roundTrip[0].matches(adjacentAnchor) || !roundTrip[0].matches(generalAnchor) {
		t.Fatalf("round-trip selector %q did not preserve both sibling branches", serialized)
	}
	if got := selectorSpecificity(roundTrip[0]); got != want {
		t.Errorf("round-trip specificity = %+v, want %+v", got, want)
	}
	if again := serializeCSSSelectorList(roundTrip); again != serialized {
		t.Errorf("selector serialization is not idempotent: first %q, second %q", serialized, again)
	}

	// :has() itself remains unforgiving: an invalid top-level relative branch
	// invalidates the complete functional selector instead of being skipped.
	invalidOuter := parseSelectorList("div:has(+ span:is(.adjacent, >), ~)")
	if len(invalidOuter) != 0 {
		t.Errorf("invalid top-level :has() branch yielded %d selectors, want none", len(invalidOuter))
	}
}


// TestCSSHasRelativeListCommentBoundaries verifies comments adjacent to
// relative combinators, branch commas, and nested forgiving :is() tokens are
// removed without changing matching or normalized selector serialization.
func TestCSSHasRelativeListCommentBoundaries(t *testing.T) {
	const clean = "div:has(+ span:is(.adjacent, >), ~ span:is(.later, #))"
	const commented = "div:has(/*lead*/+/**/span:is(/*inner*/.adjacent, >)/*tail*/,/*branch*/~/**/span:is(/*inner*/.later, #)/*end*/)"
	cleanSelectors := parseSelectorList(clean)
	commentedSelectors := parseSelectorList(commented)
	if len(cleanSelectors) != 1 || len(commentedSelectors) != 1 {
		t.Fatalf("clean/commented selector counts = %d/%d, want one each", len(cleanSelectors), len(commentedSelectors))
	}

	makeAnchor := func(adjacent, later bool) *xhtml.Node {
		root := &xhtml.Node{Type: xhtml.ElementNode, Data: "main"}
		anchor := &xhtml.Node{Type: xhtml.ElementNode, Data: "div"}
		root.AppendChild(anchor)
		if adjacent {
			root.AppendChild(&xhtml.Node{Type: xhtml.ElementNode, Data: "span", Attr: []xhtml.Attribute{{Key: "class", Val: "adjacent"}}})
		} else {
			root.AppendChild(&xhtml.Node{Type: xhtml.ElementNode, Data: "em"})
		}
		if later {
			root.AppendChild(&xhtml.Node{Type: xhtml.ElementNode, Data: "span", Attr: []xhtml.Attribute{{Key: "class", Val: "later"}}})
		}
		return anchor
	}
	for _, fixture := range []struct {
		name string
		node *xhtml.Node
		want bool
	}{
		{name: "adjacent", node: makeAnchor(true, false), want: true},
		{name: "general sibling", node: makeAnchor(false, true), want: true},
		{name: "no matching sibling", node: makeAnchor(false, false), want: false},
	} {
		cleanMatch := cleanSelectors[0].matches(fixture.node)
		commentedMatch := commentedSelectors[0].matches(fixture.node)
		if cleanMatch != fixture.want || commentedMatch != fixture.want {
			t.Errorf("%s matching clean/commented = %v/%v, want %v", fixture.name, cleanMatch, commentedMatch, fixture.want)
		}
	}
	if got, want := selectorSpecificity(commentedSelectors[0]), selectorSpecificity(cleanSelectors[0]); got != want {
		t.Errorf("commented specificity = %+v, clean specificity = %+v", got, want)
	}
	cleanSerialized := serializeCSSSelectorList(cleanSelectors)
	commentedSerialized := serializeCSSSelectorList(commentedSelectors)
	if commentedSerialized != cleanSerialized {
		t.Errorf("commented selector normalized to %q, want %q", commentedSerialized, cleanSerialized)
	}
	if roundTrip := parseSelectorList(commentedSerialized); len(roundTrip) != 1 ||
		serializeCSSSelectorList(roundTrip) != commentedSerialized {
		t.Errorf("normalized selector %q did not round-trip idempotently", commentedSerialized)
	}
}


// TestCSSHasMixedSiblingListUsesForgivingWhereAlternatives verifies that
// nested :where() lists discard invalid alternatives while contributing zero
// specificity through the enclosing :has() relative-selector list.
func TestCSSHasMixedSiblingListUsesForgivingWhereAlternatives(t *testing.T) {
	const source = "div:has(+ span:where(.adjacent, >), ~ span:where(.later, #))"
	parsed := parseSelectorList(source)
	if len(parsed) != 1 {
		t.Fatalf("parseSelectorList(%q) returned %d selectors, want one", source, len(parsed))
	}

	makeAnchor := func(adjacent, later bool) *xhtml.Node {
		root := &xhtml.Node{Type: xhtml.ElementNode, Data: "main"}
		anchor := &xhtml.Node{Type: xhtml.ElementNode, Data: "div", Attr: []xhtml.Attribute{{Key: "class", Val: "baseline"}}}
		root.AppendChild(anchor)
		if adjacent {
			root.AppendChild(&xhtml.Node{Type: xhtml.ElementNode, Data: "span", Attr: []xhtml.Attribute{{Key: "class", Val: "adjacent"}}})
		} else {
			root.AppendChild(&xhtml.Node{Type: xhtml.ElementNode, Data: "em"})
		}
		if later {
			root.AppendChild(&xhtml.Node{Type: xhtml.ElementNode, Data: "span", Attr: []xhtml.Attribute{{Key: "class", Val: "later"}}})
		}
		return anchor
	}
	adjacentAnchor := makeAnchor(true, false)
	generalAnchor := makeAnchor(false, true)
	negativeAnchor := makeAnchor(false, false)
	for _, fixture := range []struct {
		name string
		node *xhtml.Node
		want bool
	}{
		{name: "adjacent", node: adjacentAnchor, want: true},
		{name: "general sibling", node: generalAnchor, want: true},
		{name: "no matching sibling", node: negativeAnchor, want: false},
	} {
		if got := parsed[0].matches(fixture.node); got != fixture.want {
			t.Errorf("%s match = %v, want %v", fixture.name, got, fixture.want)
		}
	}

	want := cssSpecificity{types: 2}
	if got := selectorSpecificity(parsed[0]); got != want {
		t.Errorf("specificity = %+v, want %+v; :where() arguments must contribute zero", got, want)
	}
	rules := parseCSS(".baseline { color: red; }\n"+source+" { color: blue; }", 0)
	if len(rules) != 2 {
		t.Fatalf("parseCSS returned %d rules, want two", len(rules))
	}
	if got := computeNodeStyle(adjacentAnchor, rules)["color"]; got != "red" {
		t.Errorf("computed color = %q, want red; :where() must not add class specificity", got)
	}

	serialized := serializeCSSSelectorList(parsed)
	roundTrip := parseSelectorList(serialized)
	if len(roundTrip) != 1 || !roundTrip[0].matches(adjacentAnchor) || !roundTrip[0].matches(generalAnchor) {
		t.Fatalf("round-trip selector %q did not preserve both sibling branches", serialized)
	}
	if got := selectorSpecificity(roundTrip[0]); got != want {
		t.Errorf("round-trip specificity = %+v, want %+v", got, want)
	}
	if again := serializeCSSSelectorList(roundTrip); again != serialized {
		t.Errorf("selector serialization is not idempotent: first %q, second %q", serialized, again)
	}
}


// TestCSSHasMixedSiblingListUsesUnforgivingNotAlternatives verifies that
// valid :not() selector-list alternatives all exclude candidates, while an
// invalid alternative rejects the containing :has() selector.
func TestCSSHasMixedSiblingListUsesUnforgivingNotAlternatives(t *testing.T) {
	const source = "div#subject:has(+ span:not(.blocked, #excluded), ~ span:not(.blocked, #excluded))"
	parsed := parseSelectorList(source)
	if len(parsed) != 1 {
		t.Fatalf("parseSelectorList(%q) returned %d selectors, want one", source, len(parsed))
	}

	makeAnchor := func(adjacentClass, laterID string, addGap bool) *xhtml.Node {
		root := &xhtml.Node{Type: xhtml.ElementNode, Data: "main"}
		anchor := &xhtml.Node{Type: xhtml.ElementNode, Data: "div", Attr: []xhtml.Attribute{{Key: "id", Val: "subject"}}}
		root.AppendChild(anchor)
		if addGap {
			root.AppendChild(&xhtml.Node{Type: xhtml.ElementNode, Data: "em"})
		}
		if adjacentClass != "" {
			root.AppendChild(&xhtml.Node{Type: xhtml.ElementNode, Data: "span", Attr: []xhtml.Attribute{{Key: "class", Val: adjacentClass}}})
		}
		if laterID != "" {
			root.AppendChild(&xhtml.Node{Type: xhtml.ElementNode, Data: "span", Attr: []xhtml.Attribute{{Key: "id", Val: laterID}}})
		}
		return anchor
	}
	fixtures := []struct {
		name string
		node *xhtml.Node
		want bool
	}{
		{name: "allowed adjacent sibling", node: makeAnchor("allowed", "", false), want: true},
		{name: "allowed general sibling", node: makeAnchor("", "allowed", true), want: true},
		{name: "blocked adjacent sibling", node: makeAnchor("blocked", "", false), want: false},
		{name: "excluded general sibling", node: makeAnchor("", "excluded", true), want: false},
		{name: "no eligible sibling", node: makeAnchor("", "", true), want: false},
	}
	for _, fixture := range fixtures {
		if got := parsed[0].matches(fixture.node); got != fixture.want {
			t.Errorf("%s match = %v, want %v", fixture.name, got, fixture.want)
		}
	}

	want := cssSpecificity{ids: 2, types: 2}
	if got := selectorSpecificity(parsed[0]); got != want {
		t.Errorf("specificity = %+v, want %+v; :not() must adopt its maximum argument specificity through :has() in addition to the outer #subject", got, want)
	}
	rules := parseCSS("#subject { color: red; }\n"+source+" { color: blue; }", 0)
	if len(rules) != 2 {
		t.Fatalf("parseCSS returned %d rules, want two", len(rules))
	}
	if got := computeNodeStyle(fixtures[0].node, rules)["color"]; got != "blue" {
		t.Errorf("computed color = %q, want blue; :has(:not()) must retain the argument's maximum specificity", got)
	}

	serialized := serializeCSSSelectorList(parsed)
	roundTrip := parseSelectorList(serialized)
	if len(roundTrip) != 1 || !roundTrip[0].matches(fixtures[0].node) || !roundTrip[0].matches(fixtures[1].node) {
		t.Fatalf("round-trip selector %q did not preserve both valid sibling branches", serialized)
	}
	if got := selectorSpecificity(roundTrip[0]); got != want {
		t.Errorf("round-trip specificity = %+v, want %+v", got, want)
	}
	if again := serializeCSSSelectorList(roundTrip); again != serialized {
		t.Errorf("selector serialization is not idempotent: first %q, second %q", serialized, again)
	}

	invalidNot := parseSelectorList("div:has(+ span:not(.blocked, ), ~ span:not(.blocked, #excluded))")
	if len(invalidNot) != 0 {
		t.Errorf("invalid :not() list yielded %d selectors, want the containing :has() selector rejected", len(invalidNot))
	}
}


// TestCSSNthChildOfFilterPreservesNestedForgivingBoundariesInHas verifies
// that :nth-child(of ...) keeps its outer list unforgiving while nested
// :is() alternatives remain forgiving and nested :not() lists remain strict.
func TestCSSNthChildOfFilterPreservesNestedForgivingBoundariesInHas(t *testing.T) {
	const source = "ul#list:has(> li:nth-child(1 of :is(.eligible, >), :not(.blocked)))"
	parsed := parseSelectorList(source)
	if len(parsed) != 1 {
		t.Fatalf("parseSelectorList(%q) returned %d selectors, want one", source, len(parsed))
	}

	root := &xhtml.Node{Type: xhtml.ElementNode, Data: "main"}
	list := &xhtml.Node{Type: xhtml.ElementNode, Data: "ul", Attr: []xhtml.Attribute{{Key: "id", Val: "list"}}}
	root.AppendChild(list)
	list.AppendChild(&xhtml.Node{Type: xhtml.ElementNode, Data: "li", Attr: []xhtml.Attribute{{Key: "class", Val: "eligible"}}})
	list.AppendChild(&xhtml.Node{Type: xhtml.ElementNode, Data: "li", Attr: []xhtml.Attribute{{Key: "class", Val: "blocked"}}})
	if !parsed[0].matches(list) {
		t.Errorf("selector %q did not match first eligible filtered child", source)
	}

	want := cssSpecificity{ids: 1, classes: 2, types: 2}
	if got := selectorSpecificity(parsed[0]); got != want {
		t.Errorf("specificity = %+v, want %+v", got, want)
	}
	rules := parseCSS("#list { color: red; }\n"+source+" { color: blue; }", 0)
	if len(rules) != 2 {
		t.Fatalf("parseCSS returned %d rules, want two", len(rules))
	}
	if got := computeNodeStyle(list, rules)["color"]; got != "blue" {
		t.Errorf("computed color = %q, want blue; nth-child filter specificity must propagate through :has()", got)
	}

	serialized := serializeCSSSelectorList(parsed)
	roundTrip := parseSelectorList(serialized)
	if len(roundTrip) != 1 || !roundTrip[0].matches(list) {
		t.Fatalf("round-trip selector %q did not preserve matching", serialized)
	}
	if got := selectorSpecificity(roundTrip[0]); got != want {
		t.Errorf("round-trip specificity = %+v, want %+v", got, want)
	}
	if again := serializeCSSSelectorList(roundTrip); again != serialized {
		t.Errorf("selector serialization is not idempotent: first %q, second %q", serialized, again)
	}

	invalidNestedNot := parseSelectorList("ul:has(> li:nth-child(1 of :is(.eligible, >), :not(.blocked, )))")
	if len(invalidNestedNot) != 0 {
		t.Errorf("invalid nested :not() list yielded %d selectors, want enclosing :has() rejected", len(invalidNestedNot))
	}
	invalidOuterFilter := parseSelectorList("ul:has(> li:nth-child(1 of :is(.eligible, >), ))")
	if len(invalidOuterFilter) != 0 {
		t.Errorf("empty outer nth-child filter branch yielded %d selectors, want enclosing :has() rejected", len(invalidOuterFilter))
	}
}


// TestCSSScopeDocumentRootAcrossFunctionalAndHasSelectors verifies that
// :scope remains anchored to the document element through functional
// selectors and is not re-rooted to descendants examined by :has().
func TestCSSScopeDocumentRootAcrossFunctionalAndHasSelectors(t *testing.T) {
	doc, err := parseDocument(strings.NewReader("<html><head></head><body id=\"body\"><main id=\"main\"></main></body></html>"))
	if err != nil {
		t.Fatal(err)
	}
	html := findCSSMatch(doc.root, "html")
	body := findCSSMatch(doc.root, "#body")
	main := findCSSMatch(doc.root, "#main")
	if html == nil || body == nil || main == nil {
		t.Fatal("document fixture is missing html, body, or main")
	}

	cases := []struct {
		selector string
		html     bool
		body     bool
		main     bool
		wantSpec cssSpecificity
	}{
		{selector: ":scope", html: true, wantSpec: cssSpecificity{classes: 1}},
		{selector: ":is(:scope)", html: true, wantSpec: cssSpecificity{classes: 1}},
		{selector: ":where(:scope)", html: true},
		{selector: ":not(:scope)", body: true, main: true, wantSpec: cssSpecificity{classes: 1}},
		{selector: "html:is(:scope)", html: true, wantSpec: cssSpecificity{classes: 1, types: 1}},
		{selector: "html:where(:scope)", html: true, wantSpec: cssSpecificity{types: 1}},
		{selector: "html:not(:scope)", wantSpec: cssSpecificity{classes: 1, types: 1}},
		{selector: "html:has(> body)", html: true, wantSpec: cssSpecificity{types: 2}},
		{selector: "html:has(> :scope)", wantSpec: cssSpecificity{classes: 1, types: 1}},
	}
	nodes := map[string]*xhtml.Node{"html": html, "body": body, "main": main}
	for _, tc := range cases {
		t.Run(tc.selector, func(t *testing.T) {
			parsed := parseSelectorList(tc.selector)
			if len(parsed) != 1 {
				t.Fatalf("parseSelectorList(%q) returned %d selectors, want one", tc.selector, len(parsed))
			}
			for name, node := range nodes {
				want := tc.html && name == "html" || tc.body && name == "body" || tc.main && name == "main"
				if got := parsed[0].matches(node); got != want {
					t.Errorf("%s match = %v, want %v", name, got, want)
				}
			}
			if got := selectorSpecificity(parsed[0]); got != tc.wantSpec {
				t.Errorf("specificity = %+v, want %+v", got, tc.wantSpec)
			}
			serialized := serializeCSSSelectorList(parsed)
			roundTrip := parseSelectorList(serialized)
			if len(roundTrip) != 1 {
				t.Fatalf("round-trip selector %q returned %d selectors, want one", serialized, len(roundTrip))
			}
			if again := serializeCSSSelectorList(roundTrip); again != serialized {
				t.Errorf("serialization is not idempotent: first %q, second %q", serialized, again)
			}
			if got := selectorSpecificity(roundTrip[0]); got != tc.wantSpec {
				t.Errorf("round-trip specificity = %+v, want %+v", got, tc.wantSpec)
			}
			for name, node := range nodes {
				want := tc.html && name == "html" || tc.body && name == "body" || tc.main && name == "main"
				if got := roundTrip[0].matches(node); got != want {
					t.Errorf("round-trip %s match = %v, want %v", name, got, want)
				}
			}
		})
	}

	rules := parseCSS("html { color: red; }\n:scope { color: blue; }\nbody { background-color: white; }\n:not(:scope) { background-color: lavender; }", 0)
	if got := computeNodeStyle(html, rules)["color"]; got != "blue" {
		t.Errorf("document-element color = %q, want blue from :scope", got)
	}
	if got := computeNodeStyle(body, rules)["background-color"]; got != "lavender" {
		t.Errorf("body background-color = %q, want lavender from :not(:scope)", got)
	}
}


// TestCSSOfTypeStructuralPseudoUsesNamespaceSensitiveLocalNameIdentity
// verifies foreign-namespace element names remain case-sensitive when
// structural pseudo-classes compute sibling positions.
func TestCSSOfTypeStructuralPseudoUsesNamespaceSensitiveLocalNameIdentity(t *testing.T) {
	const namespaces = `@namespace svg "urn:svg"; @namespace math "urn:math";`
	parent := &xhtml.Node{Type: xhtml.ElementNode, Data: "g", Namespace: "urn:svg"}
	lowerRect := &xhtml.Node{Type: xhtml.ElementNode, Data: "rect", Namespace: "urn:svg"}
	firstRect := &xhtml.Node{Type: xhtml.ElementNode, Data: "Rect", Namespace: "urn:svg"}
	circle := &xhtml.Node{Type: xhtml.ElementNode, Data: "circle", Namespace: "urn:svg"}
	lastRect := &xhtml.Node{Type: xhtml.ElementNode, Data: "Rect", Namespace: "urn:svg"}
	mathRect := &xhtml.Node{Type: xhtml.ElementNode, Data: "Rect", Namespace: "urn:math"}
	for _, child := range []*xhtml.Node{lowerRect, firstRect, circle, lastRect, mathRect} {
		parent.AppendChild(child)
	}

	cases := []struct {
		name, selector string
		target *xhtml.Node
		want bool
		spec cssSpecificity
	}{
		{"foreign first-of-type", "svg|Rect:first-of-type", firstRect, true, cssSpecificity{classes: 1, types: 1}},
		{"foreign last-of-type", "svg|Rect:last-of-type", lastRect, true, cssSpecificity{classes: 1, types: 1}},
		{"foreign only-of-type", "svg|circle:only-of-type", circle, true, cssSpecificity{classes: 1, types: 1}},
		{"foreign nth-of-type", "svg|Rect:nth-of-type(1)", firstRect, true, cssSpecificity{classes: 1, types: 1}},
		{"foreign nth-last-of-type", "svg|Rect:nth-last-of-type(1)", lastRect, true, cssSpecificity{classes: 1, types: 1}},
		{"foreign lowercase remains separate", "svg|rect:first-of-type", lowerRect, true, cssSpecificity{classes: 1, types: 1}},
		{"foreign different namespace remains separate", "math|Rect:only-of-type", mathRect, true, cssSpecificity{classes: 1, types: 1}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			source := namespaces + tc.selector + ` { color: darkslateblue; }`
			rules := parseCSS(source, 0)
			if len(rules) != 1 || len(rules[0].selectors) != 1 {
				t.Fatalf("parseCSS(%q) did not return one selector", source)
			}
			selector := rules[0].selectors[0]
			if got := selector.matches(tc.target); got != tc.want {
				t.Fatalf("selector %q match = %v, want %v", tc.selector, got, tc.want)
			}
			if got := selectorSpecificity(selector); got != tc.spec {
				t.Errorf("specificity = %+v, want %+v", got, tc.spec)
			}
			if got := computeNodeStyle(tc.target, rules)["color"]; got != "darkslateblue" {
				t.Errorf("computed color = %q, want darkslateblue", got)
			}
			serialized := serializeCSSSelectorList(rules[0].selectors)
			roundTrip := parseCSS(namespaces + serialized + ` { color: darkslateblue; }`, 0)
			if len(roundTrip) != 1 || len(roundTrip[0].selectors) != 1 {
				t.Fatalf("round-trip selector %q did not parse", serialized)
			}
			if !roundTrip[0].selectors[0].matches(tc.target) {
				t.Errorf("round-trip selector %q did not match target", serialized)
			}
		})
	}

	htmlParent := &xhtml.Node{Type: xhtml.ElementNode, Data: "div"}
	upperHTML := &xhtml.Node{Type: xhtml.ElementNode, Data: "DIV"}
	lowerHTML := &xhtml.Node{Type: xhtml.ElementNode, Data: "div"}
	htmlParent.AppendChild(upperHTML)
	htmlParent.AppendChild(lowerHTML)
	htmlRules := parseCSS("div:nth-of-type(2) { color: teal; }", 0)
	if len(htmlRules) != 1 || !htmlRules[0].selectors[0].matches(lowerHTML) {
		t.Fatal("HTML type identity should remain ASCII case-insensitive")
	}
	if got := computeNodeStyle(lowerHTML, htmlRules)["color"]; got != "teal" {
		t.Errorf("HTML second-of-type color = %q, want teal", got)
	}

	hasRules := parseCSS(namespaces+`svg|g:has(> svg|Rect:nth-of-type(1)) { outline-color: orange; }`, 0)
	if len(hasRules) != 1 || !hasRules[0].selectors[0].matches(parent) {
		t.Fatal("nested :has() should preserve case-sensitive foreign of-type indexing")
	}
	if got := selectorSpecificity(hasRules[0].selectors[0]); got != (cssSpecificity{classes: 1, types: 2}) {
		t.Errorf("nested :has() specificity = %+v, want classes:1 types:2", got)
	}
	if got := computeNodeStyle(parent, hasRules)["outline-color"]; got != "orange" {
		t.Errorf("nested :has() outline-color = %q, want orange", got)
	}
}


// TestCSSTypeSelectorsUseNamespaceSensitiveLocalNameMatching verifies
// case-sensitive type names in foreign namespaces and unchanged HTML rules.
func TestCSSTypeSelectorsUseNamespaceSensitiveLocalNameMatching(t *testing.T) {
	const namespaces = `@namespace svg "urn:svg";`
	parent := &xhtml.Node{Type: xhtml.ElementNode, Data: "g", Namespace: "urn:svg"}
	upper := &xhtml.Node{Type: xhtml.ElementNode, Data: "Rect", Namespace: "urn:svg"}
	lower := &xhtml.Node{Type: xhtml.ElementNode, Data: "rect", Namespace: "urn:svg"}
	parent.AppendChild(upper)
	parent.AppendChild(lower)

	cases := []struct {
		name, selector string
		target *xhtml.Node
		want bool
	}{
		{"explicit uppercase", "svg|Rect", upper, true},
		{"explicit uppercase rejects lowercase", "svg|Rect", lower, false},
		{"explicit lowercase", "svg|rect", lower, true},
		{"explicit lowercase rejects uppercase", "svg|rect", upper, false},
		{"wildcard namespace preserves case", "*|Rect", upper, true},
		{"wildcard namespace rejects case variant", "*|Rect", lower, false},
		{"escaped uppercase local name", `svg|R\65 ct`, upper, true},
		{"nested is preserves case", ":is(svg|Rect)", upper, true},
		{"nested is rejects case variant", ":is(svg|Rect)", lower, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rules := parseCSS(namespaces+tc.selector+` { color: darkgreen; }`, 0)
			if len(rules) != 1 || len(rules[0].selectors) != 1 {
				t.Fatalf("parseCSS(%q) did not return one selector", tc.selector)
			}
			selector := rules[0].selectors[0]
			if got := selector.matches(tc.target); got != tc.want {
				t.Fatalf("selector %q match = %v, want %v", tc.selector, got, tc.want)
			}
			if got := selectorSpecificity(selector); got != (cssSpecificity{types: 1}) {
				t.Errorf("specificity = %+v, want types:1", got)
			}
			if tc.want {
				if got := computeNodeStyle(tc.target, rules)["color"]; got != "darkgreen" {
					t.Errorf("computed color = %q, want darkgreen", got)
				}
			}
			serialized := serializeCSSSelectorList(rules[0].selectors)
			roundTrip := parseCSS(namespaces+serialized+` { color: darkgreen; }`, 0)
			if len(roundTrip) != 1 || len(roundTrip[0].selectors) != 1 ||
				roundTrip[0].selectors[0].matches(tc.target) != tc.want {
				t.Errorf("round-trip %q did not preserve expected matching", serialized)
			}
		})
	}

	htmlParent := &xhtml.Node{Type: xhtml.ElementNode, Data: "section"}
	upperHTML := &xhtml.Node{Type: xhtml.ElementNode, Data: "DIV"}
	lowerHTML := &xhtml.Node{Type: xhtml.ElementNode, Data: "div"}
	htmlParent.AppendChild(upperHTML)
	htmlParent.AppendChild(lowerHTML)
	htmlSelector := parseSelectorList("div")
	if len(htmlSelector) != 1 || !htmlSelector[0].matches(upperHTML) || !htmlSelector[0].matches(lowerHTML) {
		t.Fatal("HTML/no-namespace type selectors must remain ASCII case-insensitive")
	}

	hasRules := parseCSS(namespaces+`svg|g:has(> svg|Rect) { outline-color: olive; }`, 0)
	if len(hasRules) != 1 || !hasRules[0].selectors[0].matches(parent) {
		t.Fatal("nested :has() failed to match the exact-case foreign type")
	}
	if hasRules[0].selectors[0].matches(&xhtml.Node{Type: xhtml.ElementNode, Data: "g", Namespace: "urn:svg"}) {
		t.Error("nested :has() matched without the exact-case foreign descendant")
	}
	if got := selectorSpecificity(hasRules[0].selectors[0]); got != (cssSpecificity{types: 2}) {
		t.Errorf("nested :has() specificity = %+v, want types:2", got)
	}
}


// TestCSSLangPrecedenceIgnoresAttributeStorageOrder verifies HTML lang wins
// over xml:lang independently of how the node stores its attributes.
func TestCSSLangPrecedenceIgnoresAttributeStorageOrder(t *testing.T) {
	parent := &xhtml.Node{Type: xhtml.ElementNode, Data: "section", Attr: []xhtml.Attribute{
		{Key: "lang", Val: "de"},
	}}
	xmlFirst := &xhtml.Node{Type: xhtml.ElementNode, Data: "p", Attr: []xhtml.Attribute{
		{Namespace: "xml", Key: "lang", Val: "fr"},
		{Key: "lang", Val: "en"},
	}}
	langFirst := &xhtml.Node{Type: xhtml.ElementNode, Data: "p", Attr: []xhtml.Attribute{
		{Key: "lang", Val: "en"},
		{Namespace: "xml", Key: "lang", Val: "fr"},
	}}
	emptyLangXMLFirst := &xhtml.Node{Type: xhtml.ElementNode, Data: "p", Attr: []xhtml.Attribute{
		{Namespace: "xml", Key: "lang", Val: "fr"},
		{Key: "lang", Val: ""},
	}}
	for _, child := range []*xhtml.Node{xmlFirst, langFirst, emptyLangXMLFirst} {
		parent.AppendChild(child)
	}

	cases := []struct {
		name string
		node *xhtml.Node
		selector string
		want bool
	}{
		{"xml first lang wins", xmlFirst, ":lang(en)", true},
		{"xml first cannot override lang", xmlFirst, ":lang(fr)", false},
		{"lang first lang wins", langFirst, ":lang(en)", true},
		{"lang first cannot override xml", langFirst, ":lang(fr)", false},
		{"empty lang suppresses xml fallback", emptyLangXMLFirst, ":lang(fr)", false},
		{"empty lang suppresses ancestor", emptyLangXMLFirst, ":lang(de)", false},
		{"nearest ancestor applies without local language", &xhtml.Node{Type: xhtml.ElementNode, Data: "span", Parent: parent}, ":lang(de)", true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			selectors := parseSelectorList(tc.selector)
			if len(selectors) != 1 {
				t.Fatalf("parseSelectorList(%q) returned %d selectors", tc.selector, len(selectors))
			}
			if got := selectors[0].matches(tc.node); got != tc.want {
				t.Errorf("%s match = %v, want %v", tc.selector, got, tc.want)
			}
		})
	}

	for _, tc := range []struct {
		selector string
		want cssSpecificity
	}{
		{":lang(en)", cssSpecificity{classes: 1}},
		{":is(:lang(en))", cssSpecificity{classes: 1}},
		{":where(:lang(en))", cssSpecificity{}},
	} {
		rules := parseCSS(tc.selector+` { color: rebeccapurple; }`, 0)
		if len(rules) != 1 || len(rules[0].selectors) != 1 {
			t.Fatalf("parseCSS(%q) did not produce one selector", tc.selector)
		}
		if got := selectorSpecificity(rules[0].selectors[0]); got != tc.want {
			t.Errorf("%s specificity = %+v, want %+v", tc.selector, got, tc.want)
		}
		serialized := serializeCSSSelectorList(rules[0].selectors)
		roundTrip := parseCSS(serialized+` { color: rebeccapurple; }`, 0)
		if len(roundTrip) != 1 || len(roundTrip[0].selectors) != 1 ||
			selectorSpecificity(roundTrip[0].selectors[0]) != tc.want {
			t.Errorf("round-trip %q changed selector specificity", serialized)
		}
	}
	rules := parseCSS(`:lang(en) { color: rebeccapurple; }`, 0)
	if got := computeNodeStyle(xmlFirst, rules)["color"]; got != "rebeccapurple" {
		t.Errorf("cascade color = %q, want rebeccapurple", got)
	}
}


// TestCSSXMLLangLocalNameIsCaseSensitive verifies XML namespace attribute
// local names are case-sensitive while HTML no-namespace spellings remain
// ASCII case-insensitive.
func TestCSSXMLLangLocalNameIsCaseSensitive(t *testing.T) {
	ancestor := &xhtml.Node{Type: xhtml.ElementNode, Data: "section", Attr: []xhtml.Attribute{
		{Namespace: "xml", Key: "lang", Val: "de"},
	}}
	misCased := &xhtml.Node{Type: xhtml.ElementNode, Data: "p", Parent: ancestor, Attr: []xhtml.Attribute{
		{Namespace: "xml", Key: "Lang", Val: "fr"},
	}}
	exact := &xhtml.Node{Type: xhtml.ElementNode, Data: "p", Parent: ancestor, Attr: []xhtml.Attribute{
		{Namespace: "xml", Key: "lang", Val: "fr"},
	}}
	htmlFallback := &xhtml.Node{Type: xhtml.ElementNode, Data: "p", Attr: []xhtml.Attribute{
		{Key: "XML:LANG", Val: "es"},
	}}

	cases := []struct {
		name string
		node *xhtml.Node
		selector string
		want bool
	}{
		{"mis-cased XML attr does not match", misCased, ":lang(fr)", false},
		{"mis-cased XML attr does not block ancestor", misCased, ":lang(de)", true},
		{"exact XML attr matches", exact, ":lang(fr)", true},
		{"exact XML attr overrides ancestor", exact, ":lang(de)", false},
		{"HTML literal xml lang remains insensitive", htmlFallback, ":lang(es)", true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			selectors := parseSelectorList(tc.selector)
			if len(selectors) != 1 || selectors[0].matches(tc.node) != tc.want {
				t.Errorf("%s match = %v, want %v", tc.selector, len(selectors) == 1 && selectors[0].matches(tc.node), tc.want)
			}
		})
	}

	rules := parseCSS(`:is(:lang(fr)) { color: darkcyan; }`, 0)
	if len(rules) != 1 || len(rules[0].selectors) != 1 {
		t.Fatal("functional :lang selector did not parse")
	}
	if got := selectorSpecificity(rules[0].selectors[0]); got != (cssSpecificity{classes: 1}) {
		t.Errorf("specificity = %+v, want classes:1", got)
	}
	if got := computeNodeStyle(exact, rules)["color"]; got != "darkcyan" {
		t.Errorf("computed color = %q, want darkcyan", got)
	}
	serialized := serializeCSSSelectorList(rules[0].selectors)
	roundTrip := parseCSS(serialized+` { color: darkcyan; }`, 0)
	if len(roundTrip) != 1 || !roundTrip[0].selectors[0].matches(exact) {
		t.Errorf("round-trip selector %q did not preserve matching", serialized)
	}
}
