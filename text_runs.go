package goheadless

import (
	"strings"

	xhtml "github.com/jilieryuyi/go-headless/internal/html5"
)

// TextStyle is the computed text-style subset captured for a DOM text node.
// Values remain CSS tokens so text layout and font backends can parse them
// without coupling DOM traversal to a particular font implementation.
type TextStyle struct {
	FontFamily    string
	FontSize      string
	FontWeight    string
	FontStyle     string
	LineHeight    string
	Color         string
	WhiteSpace    string
	TextAlign     string
	TextTransform string
	VerticalAlign string
	Visibility string
}

// TextRun is one non-empty DOM text node in rendered tree order. Text is kept
// verbatim: whitespace collapsing, text transformation, shaping, line breaking,
// and glyph positioning belong to the subsequent inline-layout stage.
type TextRun struct {
	Text  string
	Style TextStyle
}

// TextRuns extracts rendered DOM text nodes with their computed inherited
// text styles. It deliberately does not measure or position text. display:none
// subtrees and non-rendering metadata/script elements are omitted; whitespace
// is preserved exactly for the inline formatter to process later.
func (d *Document) TextRuns() []TextRun {
	if d == nil || d.root == nil {
		return nil
	}
	rules := collectCSSRules(d)
	cache := make(map[*xhtml.Node]map[string]string)
	var runs []TextRun
	var visit func(*xhtml.Node, bool)
	visit = func(node *xhtml.Node, hidden bool) {
		if node == nil {
			return
		}
		if node.Type == xhtml.ElementNode {
			switch strings.ToLower(node.Data) {
			case "head", "script", "style", "template", "noscript":
				return
			}
			style := computeNodeStyleCached(node, rules, cache)
			if hidden || strings.EqualFold(strings.TrimSpace(style["display"]), "none") {
				return
			}
			hidden = false
		}
		if node.Type == xhtml.TextNode {
			if node.Data == "" || hidden || node.Parent == nil || node.Parent.Type != xhtml.ElementNode {
				return
			}
			style := computeNodeStyleCached(node.Parent, rules, cache)
			visibility := strings.ToLower(strings.TrimSpace(style["visibility"]))
			if visibility == "hidden" || visibility == "collapse" {
				return
			}
			runs = append(runs, TextRun{
				Text: node.Data,
				Style: TextStyle{
					FontFamily: strings.TrimSpace(style["font-family"]),
					FontSize: strings.TrimSpace(style["font-size"]),
					FontWeight: strings.TrimSpace(style["font-weight"]),
					FontStyle: strings.TrimSpace(style["font-style"]),
					LineHeight: strings.TrimSpace(style["line-height"]),
					Color: strings.TrimSpace(style["color"]),
					WhiteSpace: strings.TrimSpace(style["white-space"]),
					TextAlign: strings.TrimSpace(style["text-align"]),
					TextTransform: strings.TrimSpace(style["text-transform"]),
					VerticalAlign: strings.TrimSpace(style["vertical-align"]),
					Visibility: strings.TrimSpace(style["visibility"]),
				},
			})
			return
		}
		for child := node.FirstChild; child != nil; child = child.NextSibling {
			visit(child, hidden)
		}
	}
	visit(d.root, false)
	return runs
}
