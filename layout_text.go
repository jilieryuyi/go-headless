package goheadless

import (
	"errors"
	"fmt"
	"strings"

	xhtml "github.com/jilieryuyi/go-headless/internal/html5"
)

// LayoutWithTextShaper performs block layout and attaches measured text-line
// geometry to eligible layout boxes. The caller supplies the font/shaping
// backend; this package never estimates glyph widths.
//
// Inline text is grouped around represented block children. Leaf boxes also
// retain their measured lines through TextLines for backwards compatibility.
// InlineFlowGroup is a measured run of inline content between block-flow children.
// Y is absolute in the layout viewport; line fragment X coordinates remain relative
// to the containing block's content edge.
type InlineFlowGroup struct {
	// BeforeChildIndex is the number of block children painted before this group.
	BeforeChildIndex int
	Y float64
	Height float64
	Lines []TextLine
}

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
		for i, child := range box.Children {
			oldHeight := child.Content.Height
			if err := layoutText(child); err != nil {
				return err
			}
			delta := child.Content.Height - oldHeight
			if delta > 0 {
				for _, later := range box.Children[i+1:] {
					shiftLayoutBoxY(later, delta)
				}
				addAutoFlowHeight(box, delta, rules, cache)
			}
		}
		return layoutInlineFlowGroups(box, rules, cache, shaper)
	}
	for i, box := range boxes {
		oldHeight := box.Content.Height
		if err := layoutText(box); err != nil {
			return nil, err
		}
		delta := box.Content.Height - oldHeight
		if delta > 0 {
			for _, later := range boxes[i+1:] {
				shiftLayoutBoxY(later, delta)
			}
		}
	}
	return boxes, nil
}

// addAutoFlowHeight propagates a descendant's normal-flow contribution only
// when the containing box has auto height. Fixed-height boxes keep their used
// height and allow overflowing descendants, matching the supported CSS subset.
func addAutoFlowHeight(box *LayoutBox, delta float64, rules []cssRule, cache map[*xhtml.Node]map[string]string) {
	if box == nil || delta <= 0 {
		return
	}
	style := computeNodeStyleCached(box.sourceNode, rules, cache)
	height := strings.ToLower(strings.TrimSpace(style["height"]))
	if height != "" && height != "auto" {
		return
	}
	next := box.Content.Height + delta
	if minHeight, ok := layoutLengthValue(style["min-height"]); ok && next < minHeight {
		next = minHeight
	}
	if maxHeight, ok := layoutLengthValue(style["max-height"]); ok && next > maxHeight {
		next = maxHeight
	}
	box.Content.Height = next
}

// layoutInlineFlowGroups shapes inline runs in DOM order, splitting them at
// block-level children already represented by LayoutBox. Each group's height
// is inserted into the parent flow and subsequent block subtrees are shifted.
// This is the bounded inline/block integration supported by the current
// block-flow model; floats, positioned descendants, bidi reordering, atomic
// inline placement, and full CSS line-box strut rules remain out of scope.
func layoutInlineFlowGroups(box *LayoutBox, rules []cssRule, cache map[*xhtml.Node]map[string]string, shaper TextShaper) error {
	children := flattenedLayoutChildren(box.sourceNode, rules)
	if len(children) == 0 {
		return nil
	}
	boxByNode := make(map[*xhtml.Node]*LayoutBox, len(box.Children))
	for _, childBox := range box.Children {
		if childBox != nil && childBox.sourceNode != nil {
			boxByNode[childBox.sourceNode] = childBox
		}
	}
	var pending []TextRun
	var groups []InlineFlowGroup
	insertedHeight := 0.0
	var previousBlock *LayoutBox
	// Decide whether this parent has mixed inline/block content before
	// collecting any runs. A block child may be represented in the flattened
	// DOM list even when no corresponding LayoutBox was emitted; its text
	// must still not be shaped as part of the parent's inline formatting.
	suppressInlineAroundContentBlock := false
	for _, child := range children {
		if child.Type != xhtml.ElementNode {
			continue
		}
		style := computeNodeStyleCached(child, rules, cache)
		display := strings.ToLower(strings.TrimSpace(style["display"]))
		if display != "none" && !isInlineLevelDisplay(display) && layoutSubtreeHasVisibleText(child, rules, cache) {
			suppressInlineAroundContentBlock = true
			break
		}
	}
	blockChildIndex := 0
	flush := func() error {
		if len(pending) == 0 {
			return nil
		}
		items := FormatTextRuns(pending)
		pending = nil
		hasLineContent := false
		for _, item := range items {
			if item.Kind == InlineTextHardBreak || (item.Kind == InlineTextContent && !isLayoutWhitespaceText(item.Text)) {
				hasLineContent = true
				break
			}
		}
		if !hasLineContent {
			return nil
		}
		if box.Content.Width <= 0 {
			return fmt.Errorf("goheadless: cannot lay out inline content in <%s> with non-positive content width", box.TagName)
		}
		lines, err := BuildTextLines(items, box.Content.Width, shaper)
		if err != nil {
			return fmt.Errorf("goheadless: layout inline group in <%s>: %w", box.TagName, err)
		}
		height := 0.0
		for i := range lines {
			height += lines[i].Height
		}
		y := box.Content.Y
		if previousBlock != nil {
			y = previousBlock.Content.Y + previousBlock.Content.Height + previousBlock.BorderBottom + previousBlock.PaddingBottom + previousBlock.MarginBottom
		}
		if previousBlock == nil {
			y += insertedHeight
		}
		for i := range lines {
			lines[i].Y += y
		}
		groups = append(groups, InlineFlowGroup{BeforeChildIndex: blockChildIndex, Y: y, Height: height, Lines: lines})
		insertedHeight += height
		pending = nil
		return nil
	}
	for _, child := range children {
		if child.Type == xhtml.TextNode {
			if child.Parent != nil && child.Parent.Type == xhtml.ElementNode {
				style := computeNodeStyleCached(child.Parent, rules, cache)
				visibility := strings.ToLower(strings.TrimSpace(style["visibility"]))
				if !suppressInlineAroundContentBlock && visibility != "hidden" && visibility != "collapse" {
					pending = append(pending, TextRun{Text: child.Data, Style: textStyleFromComputed(style)})
				}
			}
			continue
		}
		if child.Type != xhtml.ElementNode {
			continue
		}
		style := computeNodeStyleCached(child, rules, cache)
		display := strings.ToLower(strings.TrimSpace(style["display"]))
		if display == "none" {
			continue
		}
		if isInlineLevelDisplay(display) {
			if childBox := boxByNode[child]; childBox != nil {
				// Atomic inline boxes have independent layout geometry. They are
				// kept as a separate flow boundary until inline atomic placement
				// is implemented; never duplicate their descendants as text here.
				if err := flush(); err != nil {
					return err
				}
				if insertedHeight != 0 {
					shiftLayoutBoxY(childBox, insertedHeight)
				}
				previousBlock = childBox
				blockChildIndex++
				continue
			}
			pending = append(pending, collectLayoutBoxTextRuns(child, rules, cache)...)
			continue
		}
		if suppressInlineAroundContentBlock {
			pending = nil
		} else if err := flush(); err != nil {
			return err
		}
		if childBox := boxByNode[child]; childBox != nil {
			if insertedHeight != 0 {
				shiftLayoutBoxY(childBox, insertedHeight)
			}
			previousBlock = childBox
			blockChildIndex++
		}
	}
	if err := flush(); err != nil {
		return err
	}
	if len(groups) == 0 {
		return nil
	}
	box.InlineGroups = groups
	if len(box.Children) == 0 && len(groups) == 1 {
		// Preserve the original leaf-box API while exposing the richer group model.
		box.TextLines = groups[0].Lines
	}
	// Text groups occupy normal-flow height. Add their measured contribution
	// before the parent's min/max-height constraints have already been applied
	// by the block layout pass; this post-layout adjustment is intentionally
	// bounded and does not claim full CSS height constraint recomputation.
	addAutoFlowHeight(box, insertedHeight, rules, cache)
	return nil
}


func layoutSubtreeHasVisibleText(node *xhtml.Node, rules []cssRule, cache map[*xhtml.Node]map[string]string) bool {
	if node == nil {
		return false
	}
	if node.Type == xhtml.TextNode {
		return !isLayoutWhitespaceText(node.Data)
	}
	if node.Type == xhtml.ElementNode {
		tag := strings.ToLower(node.Data)
		if tag == "head" || tag == "script" || tag == "style" || tag == "template" || tag == "noscript" {
			return false
		}
		style := computeNodeStyleCached(node, rules, cache)
		if strings.EqualFold(strings.TrimSpace(style["display"]), "none") ||
			strings.EqualFold(strings.TrimSpace(style["visibility"]), "hidden") ||
			strings.EqualFold(strings.TrimSpace(style["visibility"]), "collapse") {
			return false
		}
	}
	for child := node.FirstChild; child != nil; child = child.NextSibling {
		if layoutSubtreeHasVisibleText(child, rules, cache) {
			return true
		}
	}
	return false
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
