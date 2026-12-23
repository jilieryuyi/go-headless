package goheadless

import (
	"errors"
	"strings"
)

// PaintCommandKind identifies a primitive in the ordered display list.
type PaintCommandKind string

const (
	// PaintBackground fills an element's background painting area (the
	// padding box in this initial model).
	PaintBackground PaintCommandKind = "background"
	// PaintBorder paints one solid border edge. Dashed, dotted, double,
	// groove, ridge, inset, and outset styles are retained as metadata but
	// are not rasterized by the first backend.
	PaintBorder PaintCommandKind = "border"
)

// PaintCommand is one ordered, CSS-pixel paint operation. Rect is clipped
// later by the raster backend to DisplayList.Viewport. Color retains the
// computed CSS color token; parsing and alpha compositing belong to the
// raster backend, not DOM traversal.
type PaintCommand struct {
	Kind PaintCommandKind
	Rect Rect
	Color string
	BorderStyle string
	TagName string
	BorderSide string
}

// DisplayList is the deterministic, page-local sequence of paint operations
// produced from the currently supported block-flow layout subset.
type DisplayList struct {
	Viewport Rect
	Items []PaintCommand
}

// Document.DisplayList builds the initial display list for a CSS-pixel
// viewport. It emits element backgrounds and visible border edges in paint
// order (parent before descendants). Text, inline formatting, stacking
// contexts, clipping, opacity, and replaced elements are intentionally not
// emitted until their layout/paint contracts are implemented.
func (d *Document) DisplayList(viewportWidth, viewportHeight int) (*DisplayList, error) {
	if d == nil || d.root == nil {
		return nil, errors.New("goheadless: document is not initialized")
	}
	boxes, err := d.Layout(viewportWidth, viewportHeight)
	if err != nil {
		return nil, err
	}
	list := &DisplayList{Viewport: Rect{Width: float64(viewportWidth), Height: float64(viewportHeight)}}
	rules := collectCSSRules(d)
	for _, box := range boxes {
		appendLayoutPaintCommands(list, box, rules)
	}
	return list, nil
}

// DisplayList builds the page's current display list using its configured
// viewport. The document lock is shared with navigation, script execution,
// and DOM mutation so the layout and style snapshot cannot be interleaved
// with a page-owned JavaScript mutation.
func (p *Page) DisplayList() (*DisplayList, error) {
	if p == nil {
		return nil, errors.New("goheadless: page has no document")
	}
	p.jsMu.Lock()
	defer p.jsMu.Unlock()
	if p.document == nil {
		return nil, errors.New("goheadless: page has no document")
	}
	return p.document.DisplayList(p.renderConfig.ViewportWidth, p.renderConfig.ViewportHeight)
}

func appendLayoutPaintCommands(list *DisplayList, box *LayoutBox, rules []cssRule) {
	if list == nil || box == nil || box.sourceNode == nil {
		return
	}
	style := computeNodeStyle(box.sourceNode, rules)
	paddingBox := Rect{
		X: box.Content.X - box.PaddingLeft,
		Y: box.Content.Y - box.PaddingTop,
		Width: box.Content.Width + box.PaddingLeft + box.PaddingRight,
		Height: box.Content.Height + box.PaddingTop + box.PaddingBottom,
	}
	background := strings.TrimSpace(style["background-color"])
	if background != "" && !strings.EqualFold(background, "transparent") {
		list.Items = append(list.Items, PaintCommand{
			Kind: PaintBackground,
			Rect: paddingBox,
			Color: background,
			TagName: box.TagName,
		})
	}

	borderColor := strings.TrimSpace(style["border-top-color"])
	if borderColor == "" || strings.EqualFold(borderColor, "currentcolor") {
		borderColor = strings.TrimSpace(style["color"])
	}
	appendBorder := func(side string, rect Rect, width float64) {
		if width <= 0 || rect.Width <= 0 || rect.Height <= 0 {
			return
		}
		styleValue := strings.TrimSpace(style["border-"+side+"-style"])
		if styleValue == "" {
			// The current CSS cascade expands border shorthands to widths only.
			// Until border-style is modeled, a positive layout border width is
			// painted as a solid edge in the initial display-list subset.
			styleValue = "solid"
		}
		if strings.EqualFold(styleValue, "none") || strings.EqualFold(styleValue, "hidden") {
			return
		}
		color := strings.TrimSpace(style["border-"+side+"-color"])
		if color == "" || strings.EqualFold(color, "currentcolor") {
			color = borderColor
		}
		list.Items = append(list.Items, PaintCommand{
			Kind: PaintBorder,
			Rect: rect,
			Color: color,
			BorderStyle: styleValue,
			TagName: box.TagName,
			BorderSide: side,
		})
	}

	// CSS border edges are emitted clockwise. Their rectangles are non-
	// overlapping strips so a simple raster backend can fill them directly.
	borderLeft := box.Content.X - box.PaddingLeft - box.BorderLeft
	borderTop := box.Content.Y - box.PaddingTop - box.BorderTop
	borderRight := box.Content.X + box.Content.Width + box.PaddingRight
	borderBottom := box.Content.Y + box.Content.Height + box.PaddingBottom
	outerWidth := box.BorderLeft + paddingBox.Width + box.BorderRight
	outerHeight := box.BorderTop + paddingBox.Height + box.BorderBottom
	appendBorder("top", Rect{X: borderLeft, Y: borderTop, Width: outerWidth, Height: box.BorderTop}, box.BorderTop)
	appendBorder("right", Rect{X: borderRight, Y: borderTop, Width: box.BorderRight, Height: outerHeight}, box.BorderRight)
	appendBorder("bottom", Rect{X: borderLeft, Y: borderBottom, Width: outerWidth, Height: box.BorderBottom}, box.BorderBottom)
	appendBorder("left", Rect{X: borderLeft, Y: borderTop, Width: box.BorderLeft, Height: outerHeight}, box.BorderLeft)

	for _, child := range box.Children {
		appendLayoutPaintCommands(list, child, rules)
	}
}
