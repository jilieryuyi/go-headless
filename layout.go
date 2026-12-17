package goheadless

import (
	"errors"
	"strconv"
	"strings"

	xhtml "golang.org/x/net/html"
)

// Rect describes a CSS-pixel rectangle.
type Rect struct {
	X, Y, Width, Height float64
}

// LayoutBox is the initial block-flow layout result for one element.
// Coordinates describe the content box; edges are exposed separately.
type LayoutBox struct {
	TagName string
	Content Rect
	MarginTop, MarginRight, MarginBottom, MarginLeft float64
	PaddingTop, PaddingRight, PaddingBottom, PaddingLeft float64
	BorderTop, BorderRight, BorderBottom, BorderLeft float64
	Children []*LayoutBox
}

// Layout calculates the supported block-flow subset for the given CSS-pixel viewport.
// It is an early layout implementation: inline formatting, margin collapsing,
// intrinsic sizing, positioned elements, flexbox, and grid are not implemented.
func (d *Document) Layout(viewportWidth, viewportHeight int) ([]*LayoutBox, error) {
	if d == nil || d.root == nil {
		return nil, errors.New("goheadless: document is not initialized")
	}
	if viewportWidth <= 0 || viewportHeight <= 0 {
		return nil, errors.New("goheadless: layout viewport dimensions must be positive")
	}
	const maxPixels = 64 * 1024 * 1024
	if int64(viewportWidth) > maxPixels/int64(viewportHeight) {
		return nil, errors.New("goheadless: layout viewport exceeds the maximum pixel budget")
	}
	rules := collectCSSRules(d.root)
	var boxes []*LayoutBox
	cursor := 0.0
	for child := d.root.FirstChild; child != nil; child = child.NextSibling {
		if child.Type != xhtml.ElementNode {
			continue
		}
		box := layoutBlock(child, 0, cursor, float64(viewportWidth), rules)
		if box != nil {
			boxes = append(boxes, box)
			cursor = box.Content.Y + box.Content.Height + box.PaddingBottom + box.BorderBottom + box.MarginBottom
		}
	}
	return boxes, nil
}

func layoutBlock(node *xhtml.Node, x, y, availableWidth float64, rules []cssRule) *LayoutBox {
	style := computeNodeStyle(node, rules)
	display := style["display"]
	if display == "none" || display == "inline" || display == "inline-block" {
		return nil
	}
	box := &LayoutBox{TagName: node.Data}
	box.MarginTop = layoutMarginLength(style["margin-top"])
	box.MarginRight = layoutMarginLength(style["margin-right"])
	box.MarginBottom = layoutMarginLength(style["margin-bottom"])
	box.MarginLeft = layoutMarginLength(style["margin-left"])
	box.PaddingTop = layoutLength(style["padding-top"])
	box.PaddingRight = layoutLength(style["padding-right"])
	box.PaddingBottom = layoutLength(style["padding-bottom"])
	box.PaddingLeft = layoutLength(style["padding-left"])
	box.BorderTop = layoutLength(style["border-top-width"])
	box.BorderRight = layoutLength(style["border-right-width"])
	box.BorderBottom = layoutLength(style["border-bottom-width"])
	box.BorderLeft = layoutLength(style["border-left-width"])

	outerX := x + box.MarginLeft
	innerX := outerX + box.BorderLeft + box.PaddingLeft
	edgesX := box.MarginLeft + box.MarginRight + box.BorderLeft + box.BorderRight + box.PaddingLeft + box.PaddingRight
	contentWidth := availableWidth - edgesX
	borderBox := strings.EqualFold(style["box-sizing"], "border-box")
	horizontalInnerEdges := box.BorderLeft + box.BorderRight + box.PaddingLeft + box.PaddingRight
	if specified, ok := layoutSizeValue(style["width"], availableWidth); ok {
		contentWidth = specified
		if borderBox { contentWidth -= horizontalInnerEdges }
	}
	if maxWidth, ok := layoutSizeValue(style["max-width"], availableWidth); ok {
		if borderBox { maxWidth -= horizontalInnerEdges }
		if contentWidth > maxWidth { contentWidth = maxWidth }
	}
	if minWidth, ok := layoutSizeValue(style["min-width"], availableWidth); ok {
		if borderBox { minWidth -= horizontalInnerEdges }
		if contentWidth < minWidth { contentWidth = minWidth }
	}
	if contentWidth < 0 { contentWidth = 0 }
	box.Content.X = innerX
	box.Content.Y = y + box.MarginTop + box.BorderTop + box.PaddingTop
	box.Content.Width = contentWidth

	cursor := box.Content.Y
	for child := node.FirstChild; child != nil; child = child.NextSibling {
		if child.Type != xhtml.ElementNode { continue }
		childStyle := computeNodeStyle(child, rules)
		if childStyle["display"] == "none" { continue }
		if childStyle["display"] == "inline" || childStyle["display"] == "inline-block" {
			continue
		}
		childBox := layoutBlock(child, box.Content.X, cursor, contentWidth, rules)
		if childBox == nil { continue }
		box.Children = append(box.Children, childBox)
		cursor = childBox.Content.Y + childBox.Content.Height +
			childBox.PaddingBottom + childBox.BorderBottom + childBox.MarginBottom
	}
	contentHeight := cursor - box.Content.Y
	if height, ok := layoutLengthValue(style["height"]); ok {
		contentHeight = height
	}
	if contentHeight < 0 { contentHeight = 0 }
	box.Content.Height = contentHeight
	return box
}

// layoutMarginLength accepts negative px values; padding and border widths do not.
func layoutMarginLength(value string) float64 {
	length, ok := layoutSignedLengthValue(value)
	if !ok { return 0 }
	return length
}

func layoutSignedLengthValue(value string) (float64, bool) {
	value = strings.TrimSpace(strings.ToLower(value))
	if value == "0" { return 0, true }
	if !strings.HasSuffix(value, "px") { return 0, false }
	number, err := strconv.ParseFloat(strings.TrimSpace(strings.TrimSuffix(value, "px")), 64)
	if err != nil { return 0, false }
	return number, true
}

func layoutSizeValue(value string, referenceWidth float64) (float64, bool) {
	if px, ok := layoutLengthValue(value); ok { return px, true }
	if percent, ok := layoutPercentValue(value); ok {
		return referenceWidth * percent / 100, true
	}
	return 0, false
}

func layoutLength(value string) float64 {
	length, _ := layoutLengthValue(value)
	return length
}

func layoutLengthValue(value string) (float64, bool) {
	value = strings.TrimSpace(strings.ToLower(value))
	if value == "" || value == "auto" {
		return 0, false
	}
	if value == "0" {
		return 0, true
	}
	if !strings.HasSuffix(value, "px") {
		return 0, false
	}
	number, err := strconv.ParseFloat(strings.TrimSpace(strings.TrimSuffix(value, "px")), 64)
	if err != nil || number < 0 {
		return 0, false
	}
	return number, true
}

func layoutPercentValue(value string) (float64, bool) {
	value = strings.TrimSpace(value)
	if !strings.HasSuffix(value, "%") { return 0, false }
	number, err := strconv.ParseFloat(strings.TrimSpace(strings.TrimSuffix(value, "%")), 64)
	if err != nil || number < 0 { return 0, false }
	return number, true
}
