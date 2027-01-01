package goheadless

import (
	"errors"
	"image"
	"math"
	"strconv"
	"strings"

	xhtml "github.com/jilieryuyi/go-headless/internal/html5"
)

// PaintCommandKind identifies a primitive in the ordered display list.
type PaintCommandKind string

const (
	// PaintBackground fills an element's background painting area selected by
	// background-clip.
	PaintBackground PaintCommandKind = "background"
	// PaintBorder paints one CSS border edge. The raster backend currently
	// supports solid, dashed, dotted, double, groove, ridge, inset, and outset styles.
	PaintBorder       PaintCommandKind = "border"
	PaintBorderCorner PaintCommandKind = "border-corner"
	// PaintText emits one measured text fragment at its line baseline. A fragment may combine multiple shaped clusters with the same style.
	PaintText PaintCommandKind = "text"
	// PaintImage draws a decoded image into Rect, scaling and clipping it.
	PaintImage PaintCommandKind = "image"
)

type PaintPoint struct{ X, Y float64 }

// PaintCommand is one ordered, CSS-pixel paint operation. Rect describes the
// image positioning area or ordinary paint geometry; ClipRect optionally
// narrows the rasterized region. Color retains the computed CSS color token;
// parsing and alpha compositing belong to the raster backend, not DOM traversal.
type PaintCommand struct {
	Kind PaintCommandKind
	Rect Rect
	// ClipRect optionally restricts painting without changing the positioning
	// area represented by Rect. A zero-sized ClipRect means no extra clipping.
	ClipRect       Rect
	Color          string
	BorderStyle    string
	TagName        string
	BorderSide     string
	BorderTriangle [3]PaintPoint
	Text           string
	TextStyle      TextStyle
	Baseline       float64
	// ShapedClusters retain the exact glyph identities and GPOS positioning
	// produced by layout. Shaped-aware rasterizers consume these without reshaping.
	ShapedClusters []ShapedCluster
	Image          image.Image
	SourceRect     image.Rectangle
	TileImage      bool
	RepeatX        bool
	RepeatY        bool
	TileOffsetX    float64
	TileOffsetY    float64
	TileWidth      float64
	TileHeight     float64
	SpaceX         bool
	SpaceY         bool
	TileGapX       float64
	TileGapY       float64
}

// DisplayList is the deterministic, page-local sequence of paint operations
// produced from the currently supported block-flow layout subset.
type DisplayList struct {
	Viewport Rect
	Items    []PaintCommand
}

// Document.DisplayList builds the initial display list for a CSS-pixel
// viewport. It emits element backgrounds and visible border edges in paint
// order; text is included by DisplayListWithTextShaper.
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
	imageResources := d.imageResourcesSnapshot()
	backgroundImageResources := d.backgroundImageResourcesSnapshot()
	for _, box := range boxes {
		appendLayoutPaintCommands(list, box, rules, imageResources, backgroundImageResources)
	}
	return list, nil
}

// DisplayListWithTextShaper builds layout and a display list containing
// measured text clusters. The caller supplies the shaping/font backend;
// glyph rasterization remains the responsibility of a later paint backend.
func (d *Document) DisplayListWithTextShaper(viewportWidth, viewportHeight int, shaper TextShaper) (*DisplayList, error) {
	if d == nil || d.root == nil {
		return nil, errors.New("goheadless: document is not initialized")
	}
	boxes, err := d.LayoutWithTextShaper(viewportWidth, viewportHeight, shaper)
	if err != nil {
		return nil, err
	}
	list := &DisplayList{Viewport: Rect{Width: float64(viewportWidth), Height: float64(viewportHeight)}}
	rules := collectCSSRules(d)
	imageResources := d.imageResourcesSnapshot()
	backgroundImageResources := d.backgroundImageResourcesSnapshot()
	for _, box := range boxes {
		appendLayoutPaintCommandsWithText(list, box, rules, imageResources, backgroundImageResources)
	}
	return list, nil
}

// DisplayListWithTextShaper builds the page display list with measured text
// commands using the caller-provided shaping backend.
func (p *Page) DisplayListWithTextShaper(shaper TextShaper) (*DisplayList, error) {
	if p == nil {
		return nil, errors.New("goheadless: page has no document")
	}
	p.jsMu.Lock()
	defer p.jsMu.Unlock()
	if p.document == nil {
		return nil, errors.New("goheadless: page has no document")
	}
	return p.document.DisplayListWithTextShaper(
		p.renderConfig.ViewportWidth, p.renderConfig.ViewportHeight, shaper,
	)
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

func appendLayoutPaintCommands(list *DisplayList, box *LayoutBox, rules []cssRule, images map[*xhtml.Node]image.Image, backgrounds map[*xhtml.Node][]image.Image) {
	appendLayoutPaintCommandsInternal(list, box, rules, false, images, backgrounds, Rect{})
}

func appendLayoutPaintCommandsWithText(list *DisplayList, box *LayoutBox, rules []cssRule, images map[*xhtml.Node]image.Image, backgrounds map[*xhtml.Node][]image.Image) {
	appendLayoutPaintCommandsInternal(list, box, rules, true, images, backgrounds, Rect{})
}

func appendLayoutPaintCommandsInternal(list *DisplayList, box *LayoutBox, rules []cssRule, includeText bool, images map[*xhtml.Node]image.Image, backgrounds map[*xhtml.Node][]image.Image, inheritedClip Rect) {
	if list == nil || box == nil || box.sourceNode == nil {
		return
	}
	firstCommand := len(list.Items)
	style := computeNodeStyle(box.sourceNode, rules)
	paddingBox := Rect{
		X:      box.Content.X - box.PaddingLeft,
		Y:      box.Content.Y - box.PaddingTop,
		Width:  box.Content.Width + box.PaddingLeft + box.PaddingRight,
		Height: box.Content.Height + box.PaddingTop + box.PaddingBottom,
	}
	borderBox := Rect{
		X:      paddingBox.X - box.BorderLeft,
		Y:      paddingBox.Y - box.BorderTop,
		Width:  paddingBox.Width + box.BorderLeft + box.BorderRight,
		Height: paddingBox.Height + box.BorderTop + box.BorderBottom,
	}
	contentBox := box.Content

	clipLayers := splitCSS(style["background-clip"], ',')
	backgroundImages := backgrounds[box.sourceNode]
	// The background color is painted beneath every image layer and uses
	// the clip value belonging to the final background layer. CSS repeats
	// shorter comma-separated property lists to match the image layer count.
	colorClip := borderBox
	if len(clipLayers) > 0 {
		colorClipIndex := 0
		if len(backgroundImages) > 0 {
			colorClipIndex = (len(backgroundImages) - 1) % len(clipLayers)
		}
		colorClip = cssBackgroundBoxRect(clipLayers[colorClipIndex], borderBox, paddingBox, contentBox)
	}
	background := strings.TrimSpace(style["background-color"])
	if background != "" && !strings.EqualFold(background, "transparent") {
		list.Items = append(list.Items, PaintCommand{
			Kind: PaintBackground, Rect: borderBox, ClipRect: colorClip,
			Color: background, TagName: box.TagName,
		})
	}

	// CSS paints background images above the background color and below
	// borders and element contents. The first CSS layer is topmost, so emit
	// layers in reverse order for back-to-front raster compositing.
	repeatLayers := splitCSS(style["background-repeat"], ',')
	positionLayers := splitCSS(style["background-position"], ',')
	sizeLayers := splitCSS(style["background-size"], ',')
	originLayers := splitCSS(style["background-origin"], ',')
	attachmentLayers := splitCSS(style["background-attachment"], ',')
	for i := len(backgroundImages) - 1; i >= 0; i-- {
		decoded := backgroundImages[i]
		if decoded == nil {
			continue
		}
		positioningArea := paddingBox
		if len(originLayers) > 0 {
			positioningArea = cssBackgroundBoxRect(originLayers[i%len(originLayers)], borderBox, paddingBox, contentBox)
		}
		attachment := "scroll"
		if len(attachmentLayers) > 0 {
			attachment = strings.ToLower(strings.TrimSpace(attachmentLayers[i%len(attachmentLayers)]))
		}
		// A fixed attachment uses the viewport as its positioning area,
		// while the element's background-clip still limits the painted pixels.
		// "local" currently shares scroll positioning because scroll-container
		// painting and scroll offsets are not represented by this renderer.
		fixedAttachment := attachment == "fixed"
		if fixedAttachment {
			positioningArea = list.Viewport
		}
		clippingArea := borderBox
		if len(clipLayers) > 0 {
			clippingArea = cssBackgroundBoxRect(clipLayers[i%len(clipLayers)], borderBox, paddingBox, contentBox)
		}
		if positioningArea.Width <= 0 || positioningArea.Height <= 0 || clippingArea.Width <= 0 || clippingArea.Height <= 0 {
			continue
		}
		repeatModeX, repeatModeY := "repeat", "repeat"
		if len(repeatLayers) > 0 {
			repeatModeX, repeatModeY = cssBackgroundRepeatModes(repeatLayers[i%len(repeatLayers)])
		}
		imageWidth, imageHeight := float64(decoded.Bounds().Dx()), float64(decoded.Bounds().Dy())
		tileWidth, tileHeight := imageWidth, imageHeight
		if len(sizeLayers) > 0 {
			tileWidth, tileHeight = cssBackgroundSize(sizeLayers[i%len(sizeLayers)], positioningArea.Width, positioningArea.Height, imageWidth, imageHeight)
		}
		if repeatModeX == "round" {
			tileWidth = cssBackgroundRoundTileSize(positioningArea.Width, tileWidth)
		}
		if repeatModeY == "round" {
			tileHeight = cssBackgroundRoundTileSize(positioningArea.Height, tileHeight)
		}
		// CSS permits zero-sized background images (for example,
		// background-size: 0px 10px). They paint no pixels and must not be
		// replaced with the decoded image's intrinsic dimensions by rasterize.
		if tileWidth <= 0 || tileHeight <= 0 {
			continue
		}
		position := "0% 0%"
		if len(positionLayers) > 0 {
			position = positionLayers[i%len(positionLayers)]
		}
		offsetX, offsetY := cssBackgroundPositionOffset(position, positioningArea.Width, positioningArea.Height, tileWidth, tileHeight)
		repeatX, repeatY := repeatModeX == "repeat" || repeatModeX == "round", repeatModeY == "repeat" || repeatModeY == "round"
		spaceX, spaceY := repeatModeX == "space", repeatModeY == "space"
		gapX, repeatSpaceX, spaceOffsetX := cssBackgroundSpaceAxis(positioningArea.Width, tileWidth, offsetX)
		gapY, repeatSpaceY, spaceOffsetY := cssBackgroundSpaceAxis(positioningArea.Height, tileHeight, offsetY)
		if spaceX {
			repeatX, offsetX = repeatSpaceX, spaceOffsetX
		}
		if spaceY {
			repeatY, offsetY = repeatSpaceY, spaceOffsetY
		}
		paintRect := positioningArea
		if fixedAttachment {
			// Rect is viewport-relative for fixed backgrounds; ClipRect remains
			// element-relative, so raster sampling stays viewport anchored.
			paintRect = list.Viewport
		}
		list.Items = append(list.Items, PaintCommand{
			Kind: PaintImage, Rect: paintRect, ClipRect: clippingArea, Image: decoded,
			SourceRect: decoded.Bounds(), TagName: box.TagName,
			TileImage: true, RepeatX: repeatX, RepeatY: repeatY,
			TileOffsetX: offsetX, TileOffsetY: offsetY, TileWidth: tileWidth, TileHeight: tileHeight,
			SpaceX: spaceX && repeatSpaceX, SpaceY: spaceY && repeatSpaceY,
			TileGapX: gapX, TileGapY: gapY,
		})
	}

	borderStyle := func(side string) string {
		value := strings.TrimSpace(style["border-"+side+"-style"])
		if value == "" {
			value = "solid"
		}
		return strings.ToLower(value)
	}
	borderColor := func(side string) string {
		value := strings.TrimSpace(style["border-"+side+"-color"])
		if value == "" || strings.EqualFold(value, "currentcolor") {
			value = strings.TrimSpace(style["color"])
			if value == "" {
				value = "black"
			}
		}
		return value
	}
	appendBorder := func(side string, rect Rect, width float64) {
		if width <= 0 || rect.Width <= 0 || rect.Height <= 0 {
			return
		}
		styleValue := borderStyle(side)
		if styleValue == "none" || styleValue == "hidden" {
			return
		}
		list.Items = append(list.Items, PaintCommand{Kind: PaintBorder, Rect: rect, Color: borderColor(side), BorderStyle: styleValue, TagName: box.TagName, BorderSide: side})
	}
	appendCorner := func(side string, triangle [3]PaintPoint) {
		minX, maxX := triangle[0].X, triangle[0].X
		minY, maxY := triangle[0].Y, triangle[0].Y
		for _, point := range triangle[1:] {
			minX = math.Min(minX, point.X)
			maxX = math.Max(maxX, point.X)
			minY = math.Min(minY, point.Y)
			maxY = math.Max(maxY, point.Y)
		}
		if maxX <= minX || maxY <= minY {
			return
		}
		list.Items = append(list.Items, PaintCommand{Kind: PaintBorderCorner, Rect: Rect{X: minX, Y: minY, Width: maxX - minX, Height: maxY - minY}, Color: borderColor(side), BorderStyle: "solid", BorderSide: side, BorderTriangle: triangle, TagName: box.TagName})
	}

	// Solid borders use diagonal triangular corner joins; patterned or hidden
	// borders retain the established rectangular fallback until their corner
	// pattern semantics are implemented.
	borderLeft := box.Content.X - box.PaddingLeft - box.BorderLeft
	borderTop := box.Content.Y - box.PaddingTop - box.BorderTop
	borderRight := box.Content.X + box.Content.Width + box.PaddingRight
	borderBottom := box.Content.Y + box.Content.Height + box.PaddingBottom
	outerRight := borderRight + box.BorderRight
	outerBottom := borderBottom + box.BorderBottom
	innerLeft, innerRight := borderLeft+box.BorderLeft, borderRight
	innerTop, innerBottom := borderTop+box.BorderTop, borderBottom
	allSolid := true
	for _, side := range []string{"top", "right", "bottom", "left"} {
		if borderStyle(side) != "solid" {
			allSolid = false
		}
	}
	allVisible := box.BorderTop > 0 && box.BorderRight > 0 && box.BorderBottom > 0 && box.BorderLeft > 0
	if allSolid && allVisible {
		appendBorder("top", Rect{X: innerLeft, Y: borderTop, Width: innerRight - innerLeft, Height: box.BorderTop}, box.BorderTop)
		appendBorder("right", Rect{X: innerRight, Y: innerTop, Width: box.BorderRight, Height: innerBottom - innerTop}, box.BorderRight)
		appendBorder("bottom", Rect{X: innerLeft, Y: innerBottom, Width: innerRight - innerLeft, Height: box.BorderBottom}, box.BorderBottom)
		appendBorder("left", Rect{X: borderLeft, Y: innerTop, Width: box.BorderLeft, Height: innerBottom - innerTop}, box.BorderLeft)
		appendCorner("top", [3]PaintPoint{{borderLeft, borderTop}, {innerLeft, borderTop}, {innerLeft, innerTop}})
		appendCorner("left", [3]PaintPoint{{borderLeft, borderTop}, {innerLeft, innerTop}, {borderLeft, innerTop}})
		appendCorner("top", [3]PaintPoint{{innerRight, borderTop}, {outerRight, borderTop}, {innerRight, innerTop}})
		appendCorner("right", [3]PaintPoint{{innerRight, borderTop}, {outerRight, innerTop}, {innerRight, innerTop}})
		appendCorner("right", [3]PaintPoint{{innerRight, innerBottom}, {outerRight, innerBottom}, {outerRight, outerBottom}})
		appendCorner("bottom", [3]PaintPoint{{innerRight, innerBottom}, {outerRight, outerBottom}, {innerRight, outerBottom}})
		appendCorner("bottom", [3]PaintPoint{{borderLeft, innerBottom}, {innerLeft, innerBottom}, {innerLeft, outerBottom}})
		appendCorner("left", [3]PaintPoint{{borderLeft, innerBottom}, {innerLeft, innerBottom}, {borderLeft, outerBottom}})
	} else {
		outerWidth := box.BorderLeft + paddingBox.Width + box.BorderRight
		verticalEdgeY := borderTop + box.BorderTop
		verticalEdgeHeight := paddingBox.Height
		appendBorder("top", Rect{X: borderLeft, Y: borderTop, Width: outerWidth, Height: box.BorderTop}, box.BorderTop)
		appendBorder("right", Rect{X: borderRight, Y: verticalEdgeY, Width: box.BorderRight, Height: verticalEdgeHeight}, box.BorderRight)
		appendBorder("bottom", Rect{X: borderLeft, Y: borderBottom, Width: outerWidth, Height: box.BorderBottom}, box.BorderBottom)
		appendBorder("left", Rect{X: borderLeft, Y: verticalEdgeY, Width: box.BorderLeft, Height: verticalEdgeHeight}, box.BorderLeft)
	}

	if decoded, ok := images[box.sourceNode]; ok && strings.EqualFold(box.TagName, "img") && decoded != nil {
		target := box.Content
		bounds := decoded.Bounds()
		if target.Width <= 0 {
			target.Width = float64(bounds.Dx())
		}
		if target.Height <= 0 {
			target.Height = float64(bounds.Dy())
		}
		if target.Width > 0 && target.Height > 0 {
			list.Items = append(list.Items, PaintCommand{Kind: PaintImage, Rect: target, Image: decoded, SourceRect: bounds, TagName: box.TagName})
		}
	}

	// An ancestor's overflow clip constrains this element's own paint,
	// but the element's own overflow applies only to its descendants.
	if inheritedClip.Width > 0 && inheritedClip.Height > 0 {
		list.Items = applyPaintCommandClip(list.Items, firstCommand, inheritedClip)
	}
	childClip := inheritedClip
	overflowX, overflowY := computedOverflowAxes(style)
	if overflowX != "visible" || overflowY != "visible" {
		// Overflow clips are axis-specific. Use the viewport extent for an
		// axis whose computed overflow remains visible; rasterization already
		// bounds all paint to that viewport. This avoids accidentally clipping
		// vertical descendants for overflow-x, or horizontal descendants for
		// overflow-y.
		axisClip := Rect{
			X: list.Viewport.X, Y: list.Viewport.Y,
			Width: list.Viewport.Width, Height: list.Viewport.Height,
		}
		if overflowX != "visible" {
			axisClip.X = paddingBox.X
			axisClip.Width = paddingBox.Width
		}
		if overflowY != "visible" {
			axisClip.Y = paddingBox.Y
			axisClip.Height = paddingBox.Height
		}
		if childClip.Width > 0 && childClip.Height > 0 {
			childClip = intersectPaintClip(childClip, axisClip)
		} else {
			childClip = axisClip
		}
		if childClip.Width <= 0 || childClip.Height <= 0 {
			return
		}
	}

	if !includeText {
		for _, child := range box.Children {
			appendLayoutPaintCommandsInternal(list, child, rules, false, images, backgrounds, childClip)
		}
		return
	}
	groupIndex := 0
	for childIndex, child := range box.Children {
		for groupIndex < len(box.InlineGroups) && box.InlineGroups[groupIndex].BeforeChildIndex == childIndex {
			before := len(list.Items)
			appendInlineGroupPaintCommands(list, box, box.InlineGroups[groupIndex])
			if childClip.Width > 0 && childClip.Height > 0 {
				list.Items = applyPaintCommandClip(list.Items, before, childClip)
			}
			groupIndex++
		}
		appendLayoutPaintCommandsInternal(list, child, rules, true, images, backgrounds, childClip)
	}
	for groupIndex < len(box.InlineGroups) {
		before := len(list.Items)
		appendInlineGroupPaintCommands(list, box, box.InlineGroups[groupIndex])
		if childClip.Width > 0 && childClip.Height > 0 {
			list.Items = applyPaintCommandClip(list.Items, before, childClip)
		}
		groupIndex++
	}
}

// intersectPaintClip returns the intersection of two positive-area clips.
// A zero-sized input represents the absence of an additional clip.
func intersectPaintClip(a, b Rect) Rect {
	if a.Width <= 0 || a.Height <= 0 {
		return b
	}
	if b.Width <= 0 || b.Height <= 0 {
		return a
	}
	left := math.Max(a.X, b.X)
	top := math.Max(a.Y, b.Y)
	right := math.Min(a.X+a.Width, b.X+b.Width)
	bottom := math.Min(a.Y+a.Height, b.Y+b.Height)
	if right <= left || bottom <= top {
		return Rect{}
	}
	return Rect{X: left, Y: top, Width: right - left, Height: bottom - top}
}

// applyPaintCommandClip intersects newly emitted commands with an inherited
// overflow clip, removing commands whose visible area becomes empty.
func applyPaintCommandClip(items []PaintCommand, start int, clip Rect) []PaintCommand {
	if start < 0 {
		start = 0
	}
	if start >= len(items) {
		return items
	}
	out := items[:start]
	for _, command := range items[start:] {
		visible := command.Rect
		if command.ClipRect.Width > 0 && command.ClipRect.Height > 0 {
			visible = intersectPaintClip(visible, command.ClipRect)
		}
		visible = intersectPaintClip(visible, clip)
		if visible.Width <= 0 || visible.Height <= 0 {
			continue
		}
		command.ClipRect = visible
		out = append(out, command)
	}
	return out
}

func appendInlineGroupPaintCommands(list *DisplayList, box *LayoutBox, group InlineFlowGroup) {
	for _, line := range group.Lines {
		for _, fragment := range line.Fragments {
			clusters := make([]ShapedCluster, 0, len(fragment.SourceSpans))
			for _, span := range fragment.SourceSpans {
				clusters = append(clusters, ShapedCluster{
					Text: span.Text, Advance: span.Width, BreakAfter: span.BreakAfter,
					GlyphID: span.GlyphID, HasGlyph: span.HasGlyph, Font: span.Font,
					VariationCoordinates: cloneSFNTVariationCoordinates(span.VariationCoordinates),
					LigatureComponents:       append([]string(nil), span.LigatureComponents...),
					LigatureSpanContinuation: span.LigatureSpanContinuation,
					XOffset:                  span.GlyphXOffset, YOffset: span.GlyphYOffset, YAdvance: span.VerticalAdvance,
				})
			}
			list.Items = append(list.Items, PaintCommand{
				Kind:           PaintText,
				Rect:           Rect{X: box.Content.X + fragment.X, Y: line.Y, Width: fragment.Width, Height: line.Height},
				Color:          fragment.Style.Color,
				TagName:        box.TagName,
				Text:           fragment.Text,
				TextStyle:      fragment.Style,
				Baseline:       line.Y + line.Baseline,
				ShapedClusters: clusters,
			})
		}
	}
}

// cssBackgroundBoxRect resolves the box keywords shared by background-origin
// and background-clip. Invalid and unsupported values use the CSS initial box.
func cssBackgroundBoxRect(value string, borderBox, paddingBox, contentBox Rect) Rect {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "border-box":
		return borderBox
	case "content-box":
		return contentBox
	case "padding-box", "":
		return paddingBox
	default:
		return paddingBox
	}
}

// cssBackgroundRepeatAxes returns the supported repeat axes for one background
// layer. Unsupported repeat keywords conservatively fall back to CSS's initial
// repeat/repeat behavior rather than changing the image's paint area.
func cssBackgroundRepeatModes(value string) (string, string) {
	parts := strings.Fields(strings.ToLower(trimCSSWhitespace(value)))
	if len(parts) == 0 {
		return "repeat", "repeat"
	}
	if len(parts) == 1 {
		switch parts[0] {
		case "repeat-x":
			return "repeat", "no-repeat"
		case "repeat-y":
			return "no-repeat", "repeat"
		case "repeat", "space", "round", "no-repeat":
			return parts[0], parts[0]
		default:
			return "repeat", "repeat"
		}
	}
	if len(parts) == 2 {
		valid := func(v string) bool { return v == "repeat" || v == "space" || v == "round" || v == "no-repeat" }
		if valid(parts[0]) && valid(parts[1]) {
			return parts[0], parts[1]
		}
	}
	return "repeat", "repeat"
}

func cssBackgroundRepeatAxes(value string) (bool, bool) {
	x, y := cssBackgroundRepeatModes(value)
	return x == "repeat" || x == "space" || x == "round", y == "repeat" || y == "space" || y == "round"
}

// cssBackgroundRoundTileSize adjusts one tile so an integer number fills the axis.
func cssBackgroundRoundTileSize(area, tile float64) float64 {
	if area <= 0 || tile <= 0 || math.IsNaN(area) || math.IsNaN(tile) || math.IsInf(area, 0) || math.IsInf(tile, 0) {
		return tile
	}
	count := math.Max(1, math.Round(area/tile))
	return area / count
}

// cssBackgroundSpaceAxis computes the gap and origin for space repetition.
// When fewer than two whole tiles fit, CSS places one positioned image.
func cssBackgroundSpaceAxis(area, tile, positionedOffset float64) (gap float64, repeat bool, offset float64) {
	if area <= 0 || tile <= 0 || math.IsNaN(area) || math.IsNaN(tile) || math.IsInf(area, 0) || math.IsInf(tile, 0) {
		return 0, false, positionedOffset
	}
	count := math.Floor(area / tile)
	if count < 2 {
		return 0, false, positionedOffset
	}
	gap = (area - count*tile) / (count - 1)
	return gap, true, 0
}

// cssBackgroundPositionOffset resolves one- through four-value background-position
// syntax against the free space between the positioning area and the image tile.
// Percentages apply to that free space, not to the area dimensions.
func cssBackgroundPositionOffset(value string, areaWidth, areaHeight float64, imageWidth, imageHeight float64) (float64, float64) {
	parts := strings.Fields(strings.ToLower(trimCSSWhitespace(value)))
	freeX, freeY := areaWidth-imageWidth, areaHeight-imageHeight
	if len(parts) == 0 {
		return cssBackgroundPositionAxisOffset("0%", freeX), cssBackgroundPositionAxisOffset("0%", freeY)
	}
	if len(parts) <= 2 {
		xPart, yPart := "50%", "50%"
		if len(parts) == 1 {
			if parts[0] == "top" || parts[0] == "bottom" {
				yPart = parts[0]
			} else {
				xPart = parts[0]
			}
		} else {
			xPart, yPart = parts[0], parts[1]
			firstIsVertical := parts[0] == "top" || parts[0] == "bottom"
			secondIsHorizontal := parts[1] == "left" || parts[1] == "right"
			if firstIsVertical && (secondIsHorizontal || parts[1] == "center") {
				// CSS also permits the vertical keyword before the horizontal
				// keyword; keep center attached to the axis it qualifies.
				xPart, yPart = parts[1], parts[0]
			} else if parts[0] == "center" && secondIsHorizontal {
				xPart, yPart = parts[1], parts[0]
			}
		}
		return cssBackgroundPositionAxisOffset(xPart, freeX), cssBackgroundPositionAxisOffset(yPart, freeY)
	}

	x, y := float64(0), float64(0)
	xSet, ySet := false, false
	for i := 0; i < len(parts); i++ {
		part := parts[i]
		switch part {
		case "left", "right":
			offset := "0"
			if i+1 < len(parts) && cssBackgroundPositionIsOffset(parts[i+1]) {
				i++
				offset = parts[i]
			}
			x = cssBackgroundPositionEdgeOffset(part, offset, areaWidth, freeX)
			xSet = true
		case "top", "bottom":
			offset := "0"
			if i+1 < len(parts) && cssBackgroundPositionIsOffset(parts[i+1]) {
				i++
				offset = parts[i]
			}
			y = cssBackgroundPositionEdgeOffset(part, offset, areaHeight, freeY)
			ySet = true
		case "center":
			if !xSet {
				x = freeX / 2
				xSet = true
			} else if !ySet {
				y = freeY / 2
				ySet = true
			}
		default:
			if !xSet {
				x = cssBackgroundPositionAxisOffset(part, freeX)
				xSet = true
			} else if !ySet {
				y = cssBackgroundPositionAxisOffset(part, freeY)
				ySet = true
			}
		}
	}
	if !xSet {
		x = freeX / 2
	}
	if !ySet {
		y = freeY / 2
	}
	return x, y
}

func cssBackgroundPositionIsOffset(value string) bool {
	if value == "left" || value == "right" || value == "top" || value == "bottom" || value == "center" {
		return false
	}
	if strings.HasSuffix(value, "%") || strings.HasSuffix(value, "px") {
		return true
	}
	_, err := strconv.ParseFloat(value, 64)
	return err == nil
}

func cssBackgroundPositionEdgeOffset(edge, offset string, areaSize, freeSpace float64) float64 {
	value := cssBackgroundPositionAxisOffset(offset, freeSpace)
	if strings.HasSuffix(offset, "%") {
		if n, err := strconv.ParseFloat(strings.TrimSpace(strings.TrimSuffix(offset, "%")), 64); err == nil && !math.IsNaN(n) && !math.IsInf(n, 0) {
			value = areaSize * n / 100
		}
	}
	if edge == "right" || edge == "bottom" {
		return freeSpace - value
	}
	return value
}

func cssBackgroundPositionAxisOffset(value string, freeSpace float64) float64 {
	switch value {
	case "left", "top":
		return 0
	case "center":
		return freeSpace / 2
	case "right", "bottom":
		return freeSpace
	}
	value = strings.TrimSpace(value)
	if strings.HasSuffix(value, "%") {
		n, err := strconv.ParseFloat(strings.TrimSpace(strings.TrimSuffix(value, "%")), 64)
		if err == nil && !math.IsNaN(n) && !math.IsInf(n, 0) {
			return freeSpace * n / 100
		}
	}
	if strings.HasSuffix(value, "px") {
		value = strings.TrimSpace(strings.TrimSuffix(value, "px"))
	}
	n, err := strconv.ParseFloat(value, 64)
	if err == nil && !math.IsNaN(n) && !math.IsInf(n, 0) {
		return n
	}
	return 0
}

// cssBackgroundSize resolves the supported background-size subset. Zero or
// invalid dimensions fall back to the image's intrinsic dimensions.
func cssBackgroundSize(value string, areaWidth, areaHeight, imageWidth, imageHeight float64) (float64, float64) {
	parts := strings.Fields(strings.ToLower(trimCSSWhitespace(value)))
	if imageWidth <= 0 || imageHeight <= 0 {
		return imageWidth, imageHeight
	}
	if len(parts) == 0 {
		return imageWidth, imageHeight
	}
	switch parts[0] {
	case "cover", "contain":
		sx, sy := areaWidth/imageWidth, areaHeight/imageHeight
		scale := math.Max(sx, sy)
		if parts[0] == "contain" {
			scale = math.Min(sx, sy)
		}
		if math.IsNaN(scale) || math.IsInf(scale, 0) || scale < 0 {
			return imageWidth, imageHeight
		}
		return imageWidth * scale, imageHeight * scale
	}
	width, widthAuto := cssBackgroundSizeAxis(parts[0], areaWidth)
	height, heightAuto := imageHeight, true
	if len(parts) > 1 {
		height, heightAuto = cssBackgroundSizeAxis(parts[1], areaHeight)
	}
	if widthAuto && heightAuto {
		return imageWidth, imageHeight
	}
	if widthAuto {
		width = height * imageWidth / imageHeight
	}
	if heightAuto {
		height = width * imageHeight / imageWidth
	}
	if width < 0 || height < 0 || math.IsNaN(width) || math.IsNaN(height) || math.IsInf(width, 0) || math.IsInf(height, 0) {
		return imageWidth, imageHeight
	}
	// Zero is a valid CSS background-size. Keep it distinct from invalid
	// negative dimensions; the display-list builder omits zero-area images.
	return width, height
}

func cssBackgroundSizeAxis(value string, area float64) (float64, bool) {
	if value == "auto" {
		return 0, true
	}
	value = strings.TrimSpace(value)
	if strings.HasSuffix(value, "%") {
		n, err := strconv.ParseFloat(strings.TrimSpace(strings.TrimSuffix(value, "%")), 64)
		if err == nil {
			return area * n / 100, false
		}
		return 0, true
	}
	if strings.HasSuffix(value, "px") {
		value = strings.TrimSpace(strings.TrimSuffix(value, "px"))
	}
	n, err := strconv.ParseFloat(value, 64)
	if err != nil {
		return 0, true
	}
	return n, false
}
