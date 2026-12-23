package goheadless

import (
	"errors"
	"fmt"
	"strings"

	xhtml "github.com/jilieryuyi/go-headless/internal/html5"
)

// LayoutWithTextShaper performs block layout and attaches measured text-line
// geometry to text-only layout boxes. The caller supplies the font/shaping
// backend; this package never estimates glyph widths.
//
// Boxes that contain block children are deliberately left without TextLines:
// mixed inline/block flow requires line groups interleaved with block-flow
// placement, which is not yet represented by LayoutBox. Their child boxes are
// processed independently. A box with no block children may contain nested
// inline elements and explicit <br> elements.
func (d *Document) LayoutWithTextShaper(viewportWidth, viewportHeight int, shaper TextShaper) ([]*LayoutBox, error) {
	if d == nil || d.root == nil {
		return nil, errors.New("goheadless: document is not initialized")
	}
	if shaper == nil {
		return nil, errors.New("goheadless: text layout requires a text shaper")
	}
	boxes, err := d.Layout(viewportWidth, viewportHeight)
	if err != nil {
		return nil, err
	}
	rules := collectCSSRules(d)
	cache := make(map[*xhtml.Node]map[string]string)
	var layoutText func(*LayoutBox) error
	layoutText = func(box *LayoutBox) error {
		if box == nil || box.sourceNode == nil {
			return nil
		}
		// Do not flatten text on both sides of block children into one line
		// stream. The current block-flow model has no inline-flow group slots.
		if len(box.Children) == 0 && box.Content.Width > 0 {
			runs := collectLayoutBoxTextRuns(box.sourceNode, rules, cache)
			items := FormatTextRuns(runs)
			if len(items) > 0 {
				lines, lineErr := BuildTextLines(items, box.Content.Width, shaper)
				if lineErr != nil {
					return fmt.Errorf("goheadless: layout text in <%s>: %w", box.TagName, lineErr)
				}
				box.TextLines = lines
			}
		}
		for _, child := range box.Children {
			if err := layoutText(child); err != nil {
				return err
			}
		}
		return nil
	}
	for _, box := range boxes {
		if err := layoutText(box); err != nil {
			return nil, err
		}
	}
	return boxes, nil
}

// LayoutWithTextShaper lays out the current page using its configured
// viewport and attaches text-line geometry. The page lock keeps DOM/style
// state stable while the layout snapshot is built.
func (p *Page) LayoutWithTextShaper(shaper TextShaper) ([]*LayoutBox, error) {
	if p == nil {
		return nil, errors.New("goheadless: page has no document")
	}
	p.jsMu.Lock()
	defer p.jsMu.Unlock()
	if p.document == nil {
		return nil, errors.New("goheadless: page has no document")
	}
	return p.document.LayoutWithTextShaper(
		p.renderConfig.ViewportWidth, p.renderConfig.ViewportHeight, shaper,
	)
}

func collectLayoutBoxTextRuns(root *xhtml.Node, rules []cssRule, cache map[*xhtml.Node]map[string]string) []TextRun {
	var runs []TextRun
	var visit func(*xhtml.Node)
	visit = func(node *xhtml.Node) {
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
			if strings.EqualFold(strings.TrimSpace(style["display"]), "none") {
				return
			}
			if tag == "br" {
				visibility := strings.ToLower(strings.TrimSpace(style["visibility"]))
				if visibility != "hidden" && visibility != "collapse" {
					runs = append(runs, TextRun{Style: textStyleFromComputed(style), HardBreak: true})
				}
				return
			}
		}
		if node.Type == xhtml.TextNode {
			if node.Parent == nil || node.Parent.Type != xhtml.ElementNode {
				return
			}
			style := computeNodeStyleCached(node.Parent, rules, cache)
			visibility := strings.ToLower(strings.TrimSpace(style["visibility"]))
			if visibility == "hidden" || visibility == "collapse" {
				return
			}
			runs = append(runs, TextRun{Text: node.Data, Style: textStyleFromComputed(style)})
			return
		}
		for child := node.FirstChild; child != nil; child = child.NextSibling {
			visit(child)
		}
	}
	visit(root)
	return runs
}
