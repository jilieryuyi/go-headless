package goheadless

import (
	"strings"

	xhtml "github.com/jilieryuyi/go-headless/internal/html5"
)

// TextStyle is the computed text-style subset captured for a DOM text node or
// explicit line-break element. Values remain CSS tokens for later layout.
type TextStyle struct {
	FontFamily            string
	FontSize              string
	FontWeight            string
	FontStyle             string
	FontStretch           string
	FontOpticalSizing     string
	FontVariationSettings string
	FontKerning           string
	LetterSpacing         string
	WordSpacing           string
	TextIndent            string
	LineHeight            string
	Color                 string
	WhiteSpace            string
	TextAlign             string
	TextAlignLast         string
	Direction             string
	TextTransform         string
	VerticalAlign         string
	Visibility            string
}

// TextRun is one non-empty DOM text node or an explicit <br> line break in
// rendered tree order. Text is kept verbatim for later inline preprocessing.
type TextRun struct {
	Text      string
	Style     TextStyle
	HardBreak bool
	// SourceNodeID identifies the DOM text node within the current document
	// snapshot. SourceStartByte is the byte offset of Text within node.Data.
	SourceNodeID    int
	SourceStartByte int
}

func textStyleFromComputed(style map[string]string) TextStyle {
	return TextStyle{
		FontFamily:            strings.TrimSpace(style["font-family"]),
		FontSize:              strings.TrimSpace(style["font-size"]),
		FontWeight:            strings.TrimSpace(style["font-weight"]),
		FontStyle:             strings.TrimSpace(style["font-style"]),
		FontStretch:           strings.TrimSpace(style["font-stretch"]),
		FontOpticalSizing:     strings.TrimSpace(style["font-optical-sizing"]),
		FontVariationSettings: strings.TrimSpace(style["font-variation-settings"]),
		FontKerning:           strings.TrimSpace(style["font-kerning"]),
		LetterSpacing:         strings.TrimSpace(style["letter-spacing"]),
		WordSpacing:           strings.TrimSpace(style["word-spacing"]),
		TextIndent:            strings.TrimSpace(style["text-indent"]),
		LineHeight:            strings.TrimSpace(style["line-height"]),
		Color:                 strings.TrimSpace(style["color"]),
		WhiteSpace:            strings.TrimSpace(style["white-space"]),
		TextAlign:             strings.TrimSpace(style["text-align"]),
		TextAlignLast:         strings.TrimSpace(style["text-align-last"]),
		Direction:             strings.TrimSpace(style["direction"]),
		TextTransform:         strings.TrimSpace(style["text-transform"]),
		VerticalAlign:         strings.TrimSpace(style["vertical-align"]),
		Visibility:            strings.TrimSpace(style["visibility"]),
	}
}

// TextRuns extracts rendered DOM text and explicit <br> line breaks in tree
// order with their computed text styles. It does not measure or position text.
// display:none subtrees and non-rendering metadata/script elements are omitted.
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
			tag := strings.ToLower(node.Data)
			switch tag {
			case "head", "script", "style", "template", "noscript":
				return
			}
			style := computeNodeStyleCached(node, rules, cache)
			if hidden || strings.EqualFold(strings.TrimSpace(style["display"]), "none") {
				return
			}
			visibility := strings.ToLower(strings.TrimSpace(style["visibility"]))
			if tag == "br" {
				if visibility != "hidden" && visibility != "collapse" {
					runs = append(runs, TextRun{Style: textStyleFromComputed(style), HardBreak: true})
				}
				return
			}
			hidden = false
		}
		if node.Type == xhtml.TextNode {
			sourceNodeID := d.textSourceNodeID(node)
			if node.Data == "" || hidden || node.Parent == nil || node.Parent.Type != xhtml.ElementNode || (strings.EqualFold(node.Parent.Data, "html") && strings.TrimSpace(node.Data) == "") {
				return
			}
			style := computeNodeStyleCached(node.Parent, rules, cache)
			visibility := strings.ToLower(strings.TrimSpace(style["visibility"]))
			if visibility == "hidden" || visibility == "collapse" {
				return
			}
			text := node.Data
			sourceStartByte := 0
			if strings.EqualFold(node.Parent.Data, "body") {
				whiteSpace := strings.ToLower(strings.TrimSpace(style["white-space"]))
				if whiteSpace == "" || whiteSpace == "normal" || whiteSpace == "nowrap" {
					// The HTML5 parser places document-formatting line breaks
					// around the body into its leading/trailing text nodes. Under
					// collapsing white-space modes these edge segment breaks do
					// not contribute rendered text.
					original := text
					text = strings.TrimLeft(text, "\r\n\f")
					sourceStartByte = len(original) - len(text)
					text = strings.TrimRight(text, "\r\n\f")
				}
			}
			if text != "" {
				runs = append(runs, TextRun{
					Text: text, Style: textStyleFromComputed(style),
					SourceNodeID: sourceNodeID, SourceStartByte: sourceStartByte,
				})
			}
			return
		}
		for child := node.FirstChild; child != nil; child = child.NextSibling {
			visit(child, hidden)
		}
	}
	body := findFirst(d.root, func(node *xhtml.Node) bool {
		return node.Type == xhtml.ElementNode && strings.EqualFold(node.Data, "body")
	})
	if body == nil {
		return nil
	}
	visit(body, false)
	return runs
}
