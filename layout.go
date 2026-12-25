package goheadless

import (
	"errors"
	"image"
	"math"
	"strconv"
	"strings"

	xhtml "github.com/jilieryuyi/go-headless/internal/html5"
)

// Rect describes a CSS-pixel rectangle.
type Rect struct {
	X, Y, Width, Height float64
}

// LayoutBox is the initial block-flow layout result for one element.
// Coordinates describe the content box; edges are exposed separately.
func layoutBoxMatchesNode(box *LayoutBox, node *xhtml.Node) bool {
	if box == nil || node == nil {
		return false
	}
	if box.sourceNode != nil {
		return box.sourceNode == node
	}
	// Keep manually constructed boxes useful in focused helper tests.
	return box.TagName == node.Data
}

type LayoutBox struct {
	TagName string
	// sourceNode preserves the exact DOM identity used to build this box.
	// TagName alone cannot distinguish same-tag siblings during flattened
	// display:contents traversal.
	sourceNode *xhtml.Node
	Content Rect
	MarginTop, MarginRight, MarginBottom, MarginLeft float64
	PaddingTop, PaddingRight, PaddingBottom, PaddingLeft float64
	BorderTop, BorderRight, BorderBottom, BorderLeft float64
	Children []*LayoutBox
	// TextLines contains measured inline text geometry when LayoutWithTextShaper is used.
	// It remains empty for boxes with block children until mixed inline/block flow is modeled.
	TextLines []TextLine
	// InlineGroups records measured inline runs interleaved with this box's block children.
	InlineGroups []InlineFlowGroup

	// Preserve the positive and negative extrema of margins that collapse
	// through this box's first/last in-flow descendants. A single summed
	// MarginTop/MarginBottom cannot represent a multi-box collapse chain.
	bottomMarginStrut verticalMarginStrut
	// Preserve authored vertical margins resolved against this box's
	// containing-block width; the public MarginTop/MarginBottom fields may
	// later be rewritten by parent/child collapse.
	authoredTopMargin, authoredBottomMargin float64
}

// Layout calculates the supported block-flow subset for the given CSS-pixel viewport.
// It is an early layout implementation: adjacent in-flow block-sibling vertical margins collapse, including the bounded
// empty-block-through case and first-child top-edge collapse for eligible parents.
// Inline formatting, intrinsic sizing, positioning, flexbox, and grid are not implemented.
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
	rules := collectCSSRules(d, viewportWidth, viewportHeight)
	imageResources := d.imageResourcesSnapshot()
	var boxes []*LayoutBox
	cursor := 0.0
	var previousMargins verticalMarginStrut
	hasPreviousBlock := false
	for _, child := range flattenedLayoutChildren(d.root, rules) {
		if child.Type != xhtml.ElementNode {
			continue
		}
		childStyle := computeNodeStyle(child, rules)
		// Document roots are block-only entry points: even an inline-block root
		// is not promoted to a root LayoutBox. Atomic inline-block geometry is
		// supported only when encountered inside an already-laid-out block.
		if childStyle["display"] == "none" || (isInlineLevelDisplay(childStyle["display"]) && !isReplacedImageElement(child)) {
			continue
		}
		childY := cursor
		if hasPreviousBlock {
			nextTopMargin := layoutMarginLength(childStyle["margin-top"], float64(viewportWidth))
			childY = cursor - previousMargins.value() + previousMargins.add(nextTopMargin).value() - nextTopMargin
		}
		box := layoutBlock(child, 0, childY, float64(viewportWidth), float64(viewportHeight), true, rules, imageResources)
		if box != nil {
			boxes = append(boxes, box)
			cursor, previousMargins = advanceBlockFlow(cursor, previousMargins, hasPreviousBlock, child, box, true, float64(viewportHeight), rules)
			hasPreviousBlock = true
		}
	}
	return boxes, nil
}

// flattenedLayoutChildren returns the children that generate boxes in the
// supported block-flow tree. display: contents elements contribute their
// descendants directly; display: none subtrees contribute nothing. Text nodes
// are retained because non-whitespace inline content is a margin-collapse
// boundary even though inline geometry is not implemented yet.
// isLayoutWhitespaceText reports whether text consists only of CSS whitespace.
// CSS whitespace is limited to TAB, LF, FF, CR, and SPACE; Go's Unicode-aware
// strings.TrimSpace would incorrectly classify NBSP and other Unicode spaces.
func isLayoutWhitespaceText(value string) bool {
	for i := 0; i < len(value); i++ {
		switch value[i] {
		case '\t', '\n', '\f', '\r', ' ':
		default:
			return false
		}
	}
	return true
}

func flattenedLayoutChildren(parent *xhtml.Node, rules []cssRule) []*xhtml.Node {
	if parent == nil {
		return nil
	}
	var children []*xhtml.Node
	var appendChildren func(*xhtml.Node)
	appendChildren = func(container *xhtml.Node) {
		for child := container.FirstChild; child != nil; child = child.NextSibling {
			if child.Type == xhtml.TextNode {
				children = append(children, child)
				continue
			}
			if child.Type != xhtml.ElementNode {
				continue
			}
			display := computeNodeStyle(child, rules)["display"]
			switch display {
			case "none":
				continue
			case "contents":
				appendChildren(child)
			default:
				children = append(children, child)
			}
		}
	}
	appendChildren(parent)
	return children
}

func layoutBlock(node *xhtml.Node, x, y, availableWidth, availableHeight float64, hasDefiniteHeight bool, rules []cssRule, imageResources map[*xhtml.Node]image.Image) *LayoutBox {
	style := computeNodeStyle(node, rules)
	display := style["display"]
	if display == "none" || (isInlineLevelDisplay(display) && !shouldLayoutAtomicInlineBlock(node, display, availableHeight, hasDefiniteHeight, rules)) {
		return nil
	}
	box := &LayoutBox{TagName: node.Data, sourceNode: node}
	box.MarginTop = layoutMarginLength(style["margin-top"], availableWidth)
	box.authoredTopMargin = box.MarginTop
	box.MarginRight = layoutMarginLength(style["margin-right"], availableWidth)
	box.MarginBottom = layoutMarginLength(style["margin-bottom"], availableWidth)
	box.authoredBottomMargin = box.MarginBottom
	box.MarginLeft = layoutMarginLength(style["margin-left"], availableWidth)
	// CSS percentage padding (including the vertical sides) resolves
	// against the containing block's inline size.
	box.PaddingTop = layoutPaddingLength(style["padding-top"], availableWidth)
	box.PaddingRight = layoutPaddingLength(style["padding-right"], availableWidth)
	box.PaddingBottom = layoutPaddingLength(style["padding-bottom"], availableWidth)
	box.PaddingLeft = layoutPaddingLength(style["padding-left"], availableWidth)
	box.BorderTop = layoutLength(style["border-top-width"])
	box.BorderRight = layoutLength(style["border-right-width"])
	box.BorderBottom = layoutLength(style["border-bottom-width"])
	box.BorderLeft = layoutLength(style["border-left-width"])

	borderBox := strings.EqualFold(style["box-sizing"], "border-box")
	horizontalInnerEdges := box.BorderLeft + box.BorderRight + box.PaddingLeft + box.PaddingRight
	containingBlockDirection := "ltr"
	if node.Parent != nil && node.Parent.Type == xhtml.ElementNode {
		parentStyle := computeNodeStyle(node.Parent, rules)
		if direction := trimCSSWhitespace(parentStyle["direction"]); direction != "" {
			containingBlockDirection = direction
		}
	}
	widthStyle := style
	replacedImage := isReplacedImageElement(node)
	intrinsicImageWidth, intrinsicImageHeight := replacedImageIntrinsicSize(node, imageResources)
	atomicInline := isAtomicInlineBlockDisplay(display) || replacedImage
	if atomicInline && (strings.EqualFold(trimCSSWhitespace(style["margin-left"]), "auto") ||
		strings.EqualFold(trimCSSWhitespace(style["margin-right"]), "auto")) {
		// Do not pass inline-level auto margins into the block-width equation:
		// in RTL that equation deliberately assigns positive free space to
		// both auto margins, which is correct for blocks but not atomic inline
		// boxes. Keep the authored values in style for the post-resolution
		// restoration below.
		widthStyle = make(map[string]string, len(style))
		for key, value := range style {
			widthStyle[key] = value
		}
		if strings.EqualFold(trimCSSWhitespace(style["margin-left"]), "auto") {
			widthStyle["margin-left"] = "0px"
		}
		if strings.EqualFold(trimCSSWhitespace(style["margin-right"]), "auto") {
			widthStyle["margin-right"] = "0px"
		}
	}
	emptyAtomicInline := atomicInline && !replacedImage && atomicInlineHasNoVisibleContent(node, rules)
	if emptyAtomicInline {
		// For an empty atomic inline box, shrink-to-fit has zero preferred
		// width. Preserve min-width constraints, but do not stretch it like
		// an auto-width block box. Inline-level auto margins resolve to zero.
		if strings.EqualFold(trimCSSWhitespace(style["width"]), "auto") || trimCSSWhitespace(style["width"]) == "" {
			widthStyle = make(map[string]string, len(style)+1)
			for key, value := range style {
				widthStyle[key] = value
			}
			widthStyle["width"] = "0px"
		}
	}
	if replacedImage && (trimCSSWhitespace(style["width"]) == "" || strings.EqualFold(trimCSSWhitespace(style["width"]), "auto")) {
		if intrinsicImageWidth > 0 {
			usedWidth := intrinsicImageWidth
			if intrinsicImageHeight > 0 {
				if specifiedHeight, ok := layoutLengthValue(style["height"]); ok {
					usedWidth = specifiedHeight * intrinsicImageWidth / intrinsicImageHeight
				}
			}
			widthStyle = make(map[string]string, len(style)+1)
			for key, value := range style { widthStyle[key] = value }
			widthStyle["width"] = strconv.FormatFloat(usedWidth, 'f', -1, 64) + "px"
		}
	}
	contentWidth, marginLeft, marginRight := resolveBlockWidth(widthStyle, availableWidth, box, borderBox, horizontalInnerEdges, containingBlockDirection)
	if atomicInline {
		// resolveBlockWidth applies block-level free-space balancing. Atomic
		// inline-level boxes do not participate in that equation: preserve
		// authored fixed margins and resolve each auto margin to zero.
		marginLeft = box.MarginLeft
		marginRight = box.MarginRight
		if strings.EqualFold(trimCSSWhitespace(style["margin-left"]), "auto") {
			marginLeft = 0
		}
		if strings.EqualFold(trimCSSWhitespace(style["margin-right"]), "auto") {
			marginRight = 0
		}
	}
	box.MarginLeft, box.MarginRight = marginLeft, marginRight
	innerX := x + marginLeft + box.BorderLeft + box.PaddingLeft
	box.Content.X = innerX
	firstBlockChild := firstInFlowBlockChild(node, rules)
	collapseFirstChildTop := firstBlockChild != nil &&
		!establishesBlockFormattingContext(style) &&
		!establishesBlockFormattingContext(computeNodeStyle(firstBlockChild, rules)) &&
		box.BorderTop == 0 && box.PaddingTop == 0
	topMarginStrut := blockTopMarginStrut(node, availableWidth, rules)
	box.Content.Y = y + topMarginStrut.value()
	box.Content.Y += box.BorderTop + box.PaddingTop
	box.Content.Width = contentWidth

	verticalInnerEdges := box.BorderTop + box.BorderBottom + box.PaddingTop + box.PaddingBottom
	specifiedHeight, heightSpecified := 0.0, false
	if height, ok := layoutLengthValue(style["height"]); ok {
		specifiedHeight, heightSpecified = height, true
	} else if replacedImage && intrinsicImageWidth > 0 && intrinsicImageHeight > 0 && contentWidth >= 0 {
		specifiedHeight = intrinsicImageHeight * contentWidth / intrinsicImageWidth
		heightSpecified = true
	} else if replacedImage && intrinsicImageHeight > 0 {
		specifiedHeight = intrinsicImageHeight
		heightSpecified = true
	} else if hasDefiniteHeight {
		if percent, ok := layoutPercentValue(style["height"]); ok {
			specifiedHeight, heightSpecified = availableHeight*percent/100, true
		}
	}
	if heightSpecified && borderBox {
		specifiedHeight -= verticalInnerEdges
	}
	contentHeightForChildren, childHasDefiniteHeight := specifiedHeight, heightSpecified
	if heightSpecified {
		// Descendant percentage heights resolve against the containing block's
		// used content height after this block's min/max constraints, not its
		// pre-clamp specified height.
		contentHeightForChildren = constrainBlockContentHeight(
			specifiedHeight, availableHeight, style, hasDefiniteHeight, borderBox, verticalInnerEdges,
		)
	}

	cursor := box.Content.Y
	var previousMargins verticalMarginStrut
	hasPreviousBlock := false
	var previousFlowNode *xhtml.Node
	var previousFlowBox *LayoutBox
	inlineBoundarySincePrevious := false
	for _, child := range flattenedLayoutChildren(node, rules) {
		if child.Type == xhtml.TextNode {
			// Non-whitespace text creates inline content between block siblings.
			// Inline formatting is not laid out yet, but it still prevents the
			// adjoining block margins on either side from collapsing together.
			if !isLayoutWhitespaceText(child.Data) && previousFlowBox != nil {
				hasPreviousBlock = false
				inlineBoundarySincePrevious = true
			}
			continue
		}
		if child.Type != xhtml.ElementNode { continue }
		childStyle := computeNodeStyle(child, rules)
		if childStyle["display"] == "none" { continue }
		atomicInlineBoundary := isInlineLevelDisplay(childStyle["display"]) &&
			shouldLayoutAtomicInlineBlock(child, childStyle["display"], contentHeightForChildren, childHasDefiniteHeight, rules)
		if isInlineLevelDisplay(childStyle["display"]) && !atomicInlineBoundary {
			// An inline-level box is a line-box boundary even though its own
			// geometry is outside this block-only layout subset. Preserve the
			// previous block's bottom margin and apply the next top margin
			// separately instead of collapsing either margin away.
			if previousFlowBox != nil {
				hasPreviousBlock = false
				inlineBoundarySincePrevious = true
			}
			continue
		}
		if atomicInlineBoundary && previousFlowBox != nil {
			// Atomic inline-level boxes retain their own layout box in this
			// subset, but their margins do not collapse with block siblings.
			// Treat the inline-level boundary like skipped inline content on
			// its leading edge while still laying out the atomic box itself.
			hasPreviousBlock = false
			inlineBoundarySincePrevious = true
		}
		childTopStrut := blockTopMarginStrut(child, contentWidth, rules)
		childY := cursor
		if hasPreviousBlock {
			combined := previousMargins.addStrut(childTopStrut)
			childY = cursor - previousMargins.value() + combined.value() - childTopStrut.value()
		} else if collapseFirstChildTop && child == firstBlockChild {
			childY -= childTopStrut.value()
		}
		childBox := layoutBlock(child, box.Content.X, childY, contentWidth, contentHeightForChildren, childHasDefiniteHeight, rules, imageResources)
		if childBox == nil { continue }
		box.Children = append(box.Children, childBox)
		cursor, previousMargins = advanceBlockFlow(cursor, previousMargins, hasPreviousBlock, child, childBox, childHasDefiniteHeight, contentHeightForChildren, rules)

		// BFC child-flow cursor accounting intentionally remains unchanged.
		// Correct only the visible content edge when two empty promoted blocks
		// are separated by display:contents inline content, or remain adjacent
		// through whitespace. The cursor still drives parent content sizing.
		previousIsEmpty := isEmptyBlockForMarginCollapse(
			previousFlowNode, previousFlowBox, childHasDefiniteHeight, contentHeightForChildren, rules,
		)
		currentIsEmpty := isEmptyBlockForMarginCollapse(
			child, childBox, childHasDefiniteHeight, contentHeightForChildren, rules,
		)
		if previousFlowBox != nil && previousIsEmpty && currentIsEmpty {
			previousStrut := emptyBlockMarginStrut(previousFlowNode, previousFlowBox, rules)
			currentStrut := emptyBlockMarginStrut(child, childBox, rules)
			// The previous content edge is the reference point for the gap
			// between these empty leaves. Its through-strut determines the
			// distance to the next edge; do not subtract its top-edge chain,
			// which is already represented by Content.Y.
			var targetY float64
			if inlineBoundarySincePrevious {
				// Inline content separates the two block struts, but each
				// empty block still collapses its own top and bottom margins.
				targetY = previousFlowBox.Content.Y + previousStrut.value() + currentStrut.value()
			} else {
				// Whitespace is transparent: all four margins join one strut.
				targetY = previousFlowBox.Content.Y + previousStrut.addStrut(currentStrut).value()
			}
			shiftLayoutBoxY(childBox, targetY-childBox.Content.Y)
		}
		previousFlowNode, previousFlowBox = child, childBox
		inlineBoundarySincePrevious = atomicInlineBoundary
		hasPreviousBlock = !atomicInlineBoundary
	}
	contentHeight := cursor - box.Content.Y
	lastBlockChild := lastInFlowBlockChild(node, rules)
	// Build this predicate incrementally to keep the margin-collapse barriers
	// explicit and avoid a fragile multi-line boolean expression.
	collapseLastChildBottom := lastBlockChild != nil
	if collapseLastChildBottom {
		collapseLastChildBottom = !establishesBlockFormattingContext(style)
	}
	if collapseLastChildBottom {
		lastChildStyle := computeNodeStyle(lastBlockChild, rules)
		collapseLastChildBottom = !establishesBlockFormattingContext(lastChildStyle)
	}
	if collapseLastChildBottom {
		collapseLastChildBottom = box.BorderBottom == 0 && box.PaddingBottom == 0
	}
	if collapseLastChildBottom {
		collapseLastChildBottom = layoutHeightAllowsMarginCollapse(style["height"], hasDefiniteHeight)
	}
	if collapseLastChildBottom {
		collapseLastChildBottom = layoutMinHeightAllowsBottomMarginCollapse(
			style["min-height"], hasDefiniteHeight, collapseFirstChildTop,
		)
	}
	box.bottomMarginStrut = newVerticalMarginStrut(layoutMarginLength(style["margin-bottom"], availableWidth))
	if collapseLastChildBottom && len(box.Children) > 0 && layoutBoxMatchesNode(box.Children[len(box.Children)-1], lastBlockChild) {
		lastChildBox := box.Children[len(box.Children)-1]
		contentHeight -= lastChildBox.bottomMarginStrut.value()
		box.MarginBottom = collapseVerticalMargins(box.MarginBottom, lastChildBox.MarginBottom)
		box.bottomMarginStrut = box.bottomMarginStrut.addStrut(lastChildBox.bottomMarginStrut)
		// An unresolved percentage min-height computes to zero. When the
		// parent's top edge also collapses with its first child, the last
		// child's bottom margin first collapses into the parent's own bottom
		// margin. Only that resulting parent margin adjoins the next sibling;
		// do not leak the child's original positive/negative extrema past the
		// parent boundary.
		if collapseFirstChildTop && !hasDefiniteHeight {
			if _, unresolvedPercentage := layoutPercentValue(style["min-height"]); unresolvedPercentage {
				box.bottomMarginStrut = newVerticalMarginStrut(box.MarginBottom)
			}
		}
	}
	if heightSpecified {
		contentHeight = contentHeightForChildren
	} else {
		contentHeight = constrainBlockContentHeight(
			contentHeight, availableHeight, style, hasDefiniteHeight, borderBox, verticalInnerEdges,
		)
	}
	// Expose the natural content height while checking descendant percentage
	// max-height values: it is the containing block height for empty children.
	box.Content.Height = contentHeight
	if !replacedImage && emptyBlockSubtree(node, box, rules, hasDefiniteHeight, availableHeight) {
		contentHeight = 0
	}
	box.Content.Height = contentHeight
	return box
}


// shiftLayoutBoxY moves a laid-out subtree without changing its measured flow
// contribution. It is used only for the visual content-edge correction of
// consecutive empty promoted blocks; the parent flow cursor and content-height
// calculation remain untouched.
func shiftLayoutBoxY(box *LayoutBox, delta float64) {
	if box == nil || delta == 0 {
		return
	}
	box.Content.Y += delta
	if len(box.InlineGroups) > 0 {
		for i := range box.InlineGroups {
			box.InlineGroups[i].Y += delta
			for j := range box.InlineGroups[i].Lines {
				box.InlineGroups[i].Lines[j].Y += delta
			}
		}
	} else {
		for i := range box.TextLines {
			box.TextLines[i].Y += delta
		}
	}
	for _, child := range box.Children {
		shiftLayoutBoxY(child, delta)
	}
}

// firstInFlowBlockChild returns the first child represented by this block-flow
// subset. Non-rendered and inline children are skipped consistently with layoutBlock.
func firstInFlowBlockChild(node *xhtml.Node, rules []cssRule) *xhtml.Node {
	if node == nil { return nil }
	for _, child := range flattenedLayoutChildren(node, rules) {
		if child.Type == xhtml.TextNode {
			if !isLayoutWhitespaceText(child.Data) { return nil }
			continue
		}
		if child.Type != xhtml.ElementNode { continue }
		style := computeNodeStyle(child, rules)
		display := style["display"]
		if display == "none" { continue }
		// Inline content can establish a line box and prevents parent/child
		// margin adjacency. Inline layout is not implemented, so be conservative.
		if isInlineLevelDisplay(display) { return nil }
		return child
	}
	return nil
}

// lastInFlowBlockChild returns the final child that participates in the
// supported block-flow subset. Inline content makes the edge non-adjoining.
func lastInFlowBlockChild(node *xhtml.Node, rules []cssRule) *xhtml.Node {
	if node == nil { return nil }
	var last *xhtml.Node
	inlineAfterLastBlock := false
	for _, child := range flattenedLayoutChildren(node, rules) {
		if child.Type == xhtml.TextNode {
			// Inline content before the final block is above it in normal flow
			// and does not affect bottom-edge adjacency. Only content after the
			// final block prevents its bottom margin from collapsing with parent.
			if !isLayoutWhitespaceText(child.Data) && last != nil {
				inlineAfterLastBlock = true
			}
			continue
		}
		if child.Type != xhtml.ElementNode { continue }
		style := computeNodeStyle(child, rules)
		display := style["display"]
		if display == "none" { continue }
		if isInlineLevelDisplay(display) {
			if last != nil { inlineAfterLastBlock = true }
			continue
		}
		last = child
		inlineAfterLastBlock = false
	}
	if inlineAfterLastBlock { return nil }
	return last
}

// layoutHeightAllowsMarginCollapse reports whether height is auto for
// parent/child margin adjacency. An unresolved percentage height computes
// as auto; a percentage with a definite containing block remains a barrier.
func layoutHeightAllowsMarginCollapse(value string, hasDefiniteHeight bool) bool {
	value = trimCSSWhitespace(value)
	if value == "" || strings.EqualFold(value, "auto") {
		return true
	}
	if _, ok := layoutPercentValue(value); ok {
		return !hasDefiniteHeight
	}
	// Invalid or unsupported declarations are ignored by layoutBlock, so
	// they cannot establish a fixed-height margin-collapse barrier.
	if _, ok := layoutLengthValue(value); !ok {
		return true
	}
	return false
}
// layoutMaxHeightAllowsEmptyBlockCollapse implements the max-height part of
// the CSS empty-block margin-collapse test: the computed value must be none or
// zero. An unresolved percentage computes as none; a resolved zero percentage
// is therefore allowed, while any positive used maximum prevents empty-through
// collapse even when the block's natural content height is zero.
func layoutMaxHeightAllowsEmptyBlockCollapse(value string, hasDefiniteHeight bool, availableHeight float64) bool {
	value = trimCSSWhitespace(value)
	if value == "" || strings.EqualFold(value, "none") {
		return true
	}
	if length, ok := layoutLengthValue(value); ok {
		if length < 0 { return true } // Invalid negative max-height is ignored.
		return length == 0
	}
	if percent, ok := layoutPercentValue(value); ok {
		if percent < 0 || !hasDefiniteHeight { return true }
		return availableHeight*percent/100 == 0
	}
	// Invalid or unsupported declarations are ignored by layoutBlock.
	return true
}
// constrainBlockContentHeight applies max-height before min-height, including
// percentage resolution against a definite containing-block height and
// border-box edge conversion. Applying min-height last makes it win when the
// resolved constraints conflict.
func constrainBlockContentHeight(height, availableHeight float64, style map[string]string, hasDefiniteHeight, borderBox bool, verticalInnerEdges float64) float64 {
	if maxHeight, ok := layoutLengthValue(style["max-height"]); ok && maxHeight >= 0 {
		if borderBox { maxHeight -= verticalInnerEdges }
		if height > maxHeight { height = maxHeight }
	} else if hasDefiniteHeight {
		if percent, ok := layoutPercentValue(style["max-height"]); ok && percent >= 0 {
			maxHeight := availableHeight * percent / 100
			if borderBox { maxHeight -= verticalInnerEdges }
			if height > maxHeight { height = maxHeight }
		}
	}
	if minHeight, ok := layoutLengthValue(style["min-height"]); ok {
		if borderBox { minHeight -= verticalInnerEdges }
		if height < minHeight { height = minHeight }
	} else if hasDefiniteHeight {
		if percent, ok := layoutPercentValue(style["min-height"]); ok {
			minHeight := availableHeight * percent / 100
			if borderBox { minHeight -= verticalInnerEdges }
			if height < minHeight { height = minHeight }
		}
	}
	if height < 0 { return 0 }
	return height
}

// layoutMinHeightAllowsBottomMarginCollapse applies the CSS 2.1/2.2 special
// min-height rule: a non-zero min-height on an auto-height block prevents its
// last child's bottom margin from reaching the parent's bottom margin only
// when the parent's top margin also collapses with its first in-flow child.
func layoutMinHeightAllowsBottomMarginCollapse(value string, hasDefiniteHeight, topMarginCollapsed bool) bool {
	if !topMarginCollapsed {
		return true
	}
	return layoutMinHeightAllowsMarginCollapse(value, hasDefiniteHeight)
}

// layoutMinHeightAllowsMarginCollapse reports whether min-height contributes
// a non-zero used minimum. Percentage min-heights are unresolved when the
// containing block has no definite height, so they do not block margin collapse.
func layoutMinHeightAllowsMarginCollapse(value string, hasDefiniteHeight bool) bool {
	value = trimCSSWhitespace(value)
	// The initial min-height value is auto; for ordinary block layout its
	// used minimum is zero and therefore does not prevent margin collapse.
	if value == "" || strings.EqualFold(value, "auto") {
		return true
	}
	if length, ok := layoutLengthValue(value); ok {
		// CSS min-height rejects negative lengths. Keep margin-collapse
		// classification aligned with block sizing, which ignores them.
		if length < 0 {
			return true
		}
		return length == 0
	}
	if percent, ok := layoutPercentValue(value); ok {
		return percent < 0 || !hasDefiniteHeight || percent == 0
	}
	// Invalid or unsupported values are ignored by layoutBlock.
	return true
}

// layoutMarginLength accepts negative px values; padding and border widths do not.
// resolveBlockWidth applies the CSS 2.1 horizontal constraint equations for
// an ordinary left-to-right block in normal flow. Intrinsic sizing is not part
// of this early implementation.
func resolveBlockWidth(style map[string]string, available float64, box *LayoutBox, borderBox bool, innerEdges float64, direction string) (width, marginLeft, marginRight float64) {
	marginLeft, marginRight = box.MarginLeft, box.MarginRight
	leftAuto := strings.EqualFold(trimCSSWhitespace(style["margin-left"]), "auto")
	rightAuto := strings.EqualFold(trimCSSWhitespace(style["margin-right"]), "auto")

	edgesWithoutMargins := box.BorderLeft + box.BorderRight + box.PaddingLeft + box.PaddingRight
	specifiedWidth, widthSpecified := layoutSizeValue(style["width"], available)
	if widthSpecified && borderBox { specifiedWidth -= innerEdges }
	if !widthSpecified {
		// An auto width absorbs the remaining inline space; auto margins are zero.
		if leftAuto { marginLeft = 0 }
		if rightAuto { marginRight = 0 }
		width = available - marginLeft - marginRight - edgesWithoutMargins
	} else {
		width = specifiedWidth
	}

	// Apply min/max constraints to the content-box width.
	if maxWidth, ok := layoutSizeValue(style["max-width"], available); ok {
		if borderBox { maxWidth -= innerEdges }
		if width > maxWidth { width = maxWidth }
	}
	if minWidth, ok := layoutSizeValue(style["min-width"], available); ok {
		if borderBox { minWidth -= innerEdges }
		if width < minWidth { width = minWidth }
	}
	if width < 0 { width = 0 }

	// Re-run the horizontal constraint equation after min/max clamping.
	// A constrained auto width behaves like a specified used width here, so
	// auto margins absorb the remaining space (for example, centering a
	// max-width block). When no constraint changes the width, remaining is 0.
	remaining := available - width - edgesWithoutMargins - marginLeft - marginRight
	if !widthSpecified && remaining < 0 {
		// An auto width constrained upward by min-width can overflow its
		// containing block. Auto margins stay zero for auto-width blocks;
		// do not turn the overflow into a negative end-side margin.
		if leftAuto { marginLeft = 0 }
		if rightAuto { marginRight = 0 }
		return width, marginLeft, marginRight
	}
	rtl := strings.EqualFold(trimCSSWhitespace(direction), "rtl")
	switch {
	case leftAuto && rightAuto:
		if remaining >= 0 {
			marginLeft, marginRight = remaining/2, remaining/2
		} else if rtl {
			// In RTL, the right auto margin becomes zero and the left margin
			// absorbs negative free space.
			marginLeft, marginRight = remaining, 0
		} else {
			// In LTR, the left auto margin becomes zero and the right margin
			// absorbs negative free space.
			marginLeft, marginRight = 0, remaining
		}
	case leftAuto:
		marginLeft = remaining
	case rightAuto:
		marginRight = remaining
	default:
		// CSS 2.1 resolves over-constraint on the end side: right in LTR,
		// left in RTL.
		if rtl {
			marginLeft += remaining
		} else {
			marginRight += remaining
		}
	}
	return width, marginLeft, marginRight
}

func layoutMarginLength(value string, referenceWidth float64) float64 {
	if length, ok := layoutSignedLengthValue(value); ok {
		return length
	}
	// CSS percentage margins (including vertical margins) resolve against
	// the containing block's inline size, not its height.
	if percent, ok := layoutSignedPercentValue(value); ok {
		return referenceWidth * percent / 100
	}
	return 0
}

func layoutSignedPercentValue(value string) (float64, bool) {
	value = trimCSSWhitespace(value)
	if !strings.HasSuffix(value, "%") {
		return 0, false
	}
	return parseLayoutCSSNumber(strings.TrimSuffix(value, "%"))
}

func layoutSignedLengthValue(value string) (float64, bool) {
	value, ok := normalizeLayoutLengthUnit(value)
	if !ok {
		return 0, false
	}
	if value == "0" {
		return 0, true
	}
	if !strings.HasSuffix(value, "px") {
		return 0, false
	}
	return parseLayoutCSSNumber(strings.TrimSuffix(value, "px"))
}

func normalizeLayoutLengthUnit(value string) (string, bool) {
	value = trimCSSWhitespace(value)
	if value == "" {
		return "", false
	}
	if i := strings.IndexByte(value, 92); i >= 0 {
		unitStart := i
		for unitStart > 0 && ((value[unitStart-1] >= 'a' && value[unitStart-1] <= 'z') ||
			(value[unitStart-1] >= 'A' && value[unitStart-1] <= 'Z')) {
			unitStart--
		}
		unit, ok := decodeCSSIdentifier(value[unitStart:])
		if !ok {
			return "", false
		}
		value = value[:unitStart] + unit
	}
	return strings.ToLower(value), true
}

func layoutSizeValue(value string, referenceWidth float64) (float64, bool) {
	if px, ok := layoutLengthValue(value); ok { return px, true }
	if percent, ok := layoutPercentValue(value); ok {
		return referenceWidth * percent / 100, true
	}
	return 0, false
}

func layoutPaddingLength(value string, referenceWidth float64) float64 {
	if length, ok := layoutLengthValue(value); ok {
		return length
	}
	if percent, ok := layoutPercentValue(value); ok {
		return referenceWidth * percent / 100
	}
	return 0
}

func layoutLength(value string) float64 {
	length, _ := layoutLengthValue(value)
	return length
}

func layoutLengthValue(value string) (float64, bool) {
	value, ok := normalizeLayoutLengthUnit(value)
	if !ok || value == "auto" {
		return 0, false
	}
	if value == "0" {
		return 0, true
	}
	if !strings.HasSuffix(value, "px") {
		return 0, false
	}
	number, ok := parseLayoutCSSNumber(strings.TrimSuffix(value, "px"))
	if !ok || number < 0 {
		return 0, false
	}
	return number, true
}

func layoutPercentValue(value string) (float64, bool) {
	value = trimCSSWhitespace(value)
	if !strings.HasSuffix(value, "%") {
		return 0, false
	}
	number, ok := parseLayoutCSSNumber(strings.TrimSuffix(value, "%"))
	if !ok || number < 0 {
		return 0, false
	}
	return number, true
}

// parseLayoutCSSNumber accepts exactly one CSS number token. ParseFloat alone
// is too permissive for CSS dimensions (for example, it accepts "1.").
// CSS numbers require digits after a decimal point and a complete exponent.
func parseLayoutCSSNumber(value string) (float64, bool) {
	if value == "" {
		return 0, false
	}
	i := 0
	if value[i] == '+' || value[i] == '-' {
		i++
		if i == len(value) {
			return 0, false
		}
	}
	integerDigits := 0
	for i < len(value) && value[i] >= '0' && value[i] <= '9' {
		i++
		integerDigits++
	}
	fractionDigits := 0
	if i < len(value) && value[i] == '.' {
		i++
		for i < len(value) && value[i] >= '0' && value[i] <= '9' {
			i++
			fractionDigits++
		}
		if fractionDigits == 0 {
			return 0, false
		}
	}
	if integerDigits == 0 && fractionDigits == 0 {
		return 0, false
	}
	if i < len(value) && (value[i] == 'e' || value[i] == 'E') {
		i++
		if i < len(value) && (value[i] == '+' || value[i] == '-') {
			i++
		}
		exponentDigits := 0
		for i < len(value) && value[i] >= '0' && value[i] <= '9' {
			i++
			exponentDigits++
		}
		if exponentDigits == 0 {
			return 0, false
		}
	}
	if i != len(value) {
		return 0, false
	}
	number, err := strconv.ParseFloat(value, 64)
	if err != nil || math.IsNaN(number) || math.IsInf(number, 0) {
		return 0, false
	}
	return number, true
}

// verticalMarginStrut preserves the largest positive and most negative
// adjoining margins. Keeping both components is necessary because collapsing
// a chain is not associative when represented as a single summed float.
type verticalMarginStrut struct {
	positive float64
	negative float64
}

func newVerticalMarginStrut(margin float64) verticalMarginStrut {
	var strut verticalMarginStrut
	return strut.add(margin)
}

func (s verticalMarginStrut) add(margin float64) verticalMarginStrut {
	if margin > s.positive { s.positive = margin }
	if margin < s.negative { s.negative = margin }
	return s
}

func (s verticalMarginStrut) addStrut(other verticalMarginStrut) verticalMarginStrut {
	if other.positive > s.positive { s.positive = other.positive }
	if other.negative < s.negative { s.negative = other.negative }
	return s
}

func (s verticalMarginStrut) value() float64 {
	return s.positive + s.negative
}

// collapseVerticalMargins implements the adjoining vertical-margin rule for
// two in-flow block siblings: the largest positive plus the most negative.
func collapseVerticalMargins(a, b float64) float64 {
	positive := a
	if b > positive { positive = b }
	if positive < 0 { positive = 0 }
	negative := a
	if b < negative { negative = b }
	if negative > 0 { negative = 0 }
	return positive + negative
}


// blockTopMarginStrut collects the complete adjoining first-child margin
// chain. Keeping the positive and negative extrema separate is essential:
// collapsing each parent/child pair first is not associative with the margin
// of the preceding sibling.
func blockTopMarginStrut(node *xhtml.Node, availableWidth float64, rules []cssRule) verticalMarginStrut {
	if node == nil {
		return verticalMarginStrut{}
	}
	style := computeNodeStyle(node, rules)
	strut := newVerticalMarginStrut(layoutMarginLength(style["margin-top"], availableWidth))
	if layoutLength(style["border-top-width"]) != 0 || layoutLength(style["padding-top"]) != 0 ||
		establishesBlockFormattingContext(style) {
		return strut
	}
	first := firstInFlowBlockChild(node, rules)
	if first == nil || establishesBlockFormattingContext(computeNodeStyle(first, rules)) {
		return strut
	}
	// Descendant percentage margins resolve against this block's used
	// content width, not the original containing block width. Recompute the
	// width before descending so a nested 5% margin inside a 400px block uses
	// 20px even when an ancestor's containing block is 800px wide.
	childWidth := blockContentWidthForMarginStrut(node, availableWidth, style, rules)
	return strut.addStrut(blockTopMarginStrut(first, childWidth, rules))
}

// blockContentWidthForMarginStrut mirrors layoutBlock's horizontal sizing
// inputs so recursive margin-strut collection uses each child's actual
// containing-block inline size for percentage margins.
func blockContentWidthForMarginStrut(node *xhtml.Node, availableWidth float64, style map[string]string, rules []cssRule) float64 {
	box := &LayoutBox{
		MarginLeft:  layoutMarginLength(style["margin-left"], availableWidth),
		MarginRight: layoutMarginLength(style["margin-right"], availableWidth),
		PaddingLeft: layoutLength(style["padding-left"]),
		PaddingRight: layoutLength(style["padding-right"]),
		BorderLeft: layoutLength(style["border-left-width"]),
		BorderRight: layoutLength(style["border-right-width"]),
	}
	borderBox := strings.EqualFold(style["box-sizing"], "border-box")
	innerEdges := box.BorderLeft + box.BorderRight + box.PaddingLeft + box.PaddingRight
	direction := "ltr"
	if node != nil && node.Parent != nil && node.Parent.Type == xhtml.ElementNode {
		if value := trimCSSWhitespace(computeNodeStyle(node.Parent, rules)["direction"]); value != "" {
			direction = value
		}
	}
	width, _, _ := resolveBlockWidth(style, availableWidth, box, borderBox, innerEdges, direction)
	return width
}


// advanceBlockFlow updates the block cursor and the pending bottom-margin strut.
// Empty blocks with no in-flow content, vertical padding, or border collapse
// their own top and bottom margins through to adjacent block siblings.
func advanceBlockFlow(cursor float64, previous verticalMarginStrut, hasPrevious bool, node *xhtml.Node, box *LayoutBox, hasDefiniteHeight bool, availableHeight float64, rules []cssRule) (float64, verticalMarginStrut) {
	if !isEmptyBlockForMarginCollapse(node, box, hasDefiniteHeight, availableHeight, rules) {
		return box.Content.Y + box.Content.Height + box.PaddingBottom + box.BorderBottom + box.bottomMarginStrut.value(), box.bottomMarginStrut
	}

	collapsed := emptyBlockMarginStrut(node, box, rules)
	// Content.Y already includes the complete first-child top-margin chain.
	// Reconstruct that chain from the laid-out boxes (whose percentage margins
	// are already resolved against the correct containing-block widths) before
	// removing the margins that were included in the original sibling position.
	topEdge := layoutBoxTopMarginStrut(node, box, rules)
	base := box.Content.Y - topEdge.value()
	if hasPrevious {
		collapsed = previous.addStrut(collapsed)
		base -= previous.addStrut(topEdge).value() - topEdge.value()
	}
	return base + collapsed.value(), collapsed
}

// layoutBoxTopMarginStrut mirrors blockTopMarginStrut using resolved layout
// boxes. This is used when advancing an empty block, where the complete
// descendant top-edge chain must be subtracted from Content.Y before the
// full empty-subtree strut is combined with adjacent sibling margins.
func layoutBoxTopMarginStrut(node *xhtml.Node, box *LayoutBox, rules []cssRule) verticalMarginStrut {
	if node == nil || box == nil {
		return verticalMarginStrut{}
	}
	strut := newVerticalMarginStrut(box.MarginTop)
	style := computeNodeStyle(node, rules)
	if box.BorderTop != 0 || box.PaddingTop != 0 || establishesBlockFormattingContext(style) {
		return strut
	}
	first := firstInFlowBlockChild(node, rules)
	if first == nil || len(box.Children) == 0 ||
		establishesBlockFormattingContext(computeNodeStyle(first, rules)) {
		return strut
	}
	firstBox := box.Children[0]
	// The DOM walk unwraps display:contents and skips display:none. Do not
	// recurse through a layout box unless it represents that first in-flow
	// block child; otherwise an unrelated box can leak its top margin upward.
	if !layoutBoxMatchesNode(firstBox, first) {
		return strut
	}
	return strut.addStrut(layoutBoxTopMarginStrut(first, firstBox, rules))
}

// emptyBlockSubtree reports whether a block and all of its descendants form
// an empty, margin-collapsible chain. Non-whitespace text, inline content,
// padding, borders, and non-zero height constraints stop the chain.
func establishesBlockFormattingContext(style map[string]string) bool {
	// content-visibility:auto/hidden apply layout containment (and therefore
	// establish an independent formatting context). "visible" does not.
	switch value := strings.ToLower(trimCSSWhitespace(style["content-visibility"])); value {
	case "auto", "hidden":
		return true
	}
	// Size and inline-size query containers imply layout containment and
	// therefore establish an independent formatting context. Scroll-state
	// containers do not imply that layout boundary.
	switch value := strings.ToLower(trimCSSWhitespace(style["container-type"])); value {
	case "size", "inline-size":
		return true
	}
	// Layout and paint containment establish an independent formatting
	// context. The composite content/strict keywords include those modes;
	// size and style containment alone do not establish a BFC.
	if containmentEstablishesBlockFormattingContext(style["contain"]) {
		return true
	}
	// These display modes establish an independent formatting context. Their
	// complete formatting models are not implemented, but child margins must
	// not collapse through the container.
	if displayEstablishesBlockFormattingContext(style["display"]) {
		return true
	}
	// Absolutely and fixed positioned boxes establish an independent
	// formatting context for their in-flow descendants. Their out-of-flow
	// positioning is not yet implemented, but child margins must not escape.
	switch value := strings.ToLower(trimCSSWhitespace(style["position"])); value {
	case "absolute", "fixed":
		return true
	}
	// Floats establish an independent block formatting context even though
	// float positioning itself is not yet implemented by this layout engine.
	switch value := strings.ToLower(trimCSSWhitespace(style["float"])); value {
	case "left", "right", "inline-start", "inline-end":
		return true
	}
	x, y := computedOverflowAxes(style)
	return overflowEstablishesBFC(x) || overflowEstablishesBFC(y)
}

// isAtomicInlineBlockDisplay identifies inline-block boxes that can be
// represented as atomic block-flow boxes by this layout subset. Inline layout
// is not implemented, but inline-block establishes a BFC and its explicit
// width/auto height can still be laid out without treating its descendants as
// siblings of the surrounding block.
func isAtomicInlineBlockDisplay(value string) bool {
	value = strings.ToLower(trimCSSWhitespace(value))
	if value == "inline-block" {
		return true
	}
	// The legacy inline-block keyword computes to inline flow-root. The
	// inline-level list-item form can add list-item to the same outer/inner
	// pair; both keyword orders are accepted by the display classifier.
	fields := splitCSSWhitespace(value)
	if len(fields) < 2 || len(fields) > 3 {
		return false
	}
	var hasInline, hasFlowRoot, hasListItem bool
	for _, field := range fields {
		switch field {
		case "inline":
			if hasInline { return false }
			hasInline = true
		case "flow-root":
			if hasFlowRoot { return false }
			hasFlowRoot = true
		case "list-item":
			if hasListItem { return false }
			hasListItem = true
		default:
			return false
		}
	}
	return hasInline && hasFlowRoot
}


func isReplacedImageElement(node *xhtml.Node) bool {
	return node != nil && node.Type == xhtml.ElementNode && strings.EqualFold(node.Data, "img")
}

// htmlImageDimension parses the non-negative integer pixel dimensions used
// by HTML img width/height attributes. Unlike CSS dimensions, HTML dimension
// attributes do not require a "px" suffix.
func htmlImageDimension(value string) float64 {
	value = trimCSSWhitespace(value)
	if value == "" { return 0 }
	number, ok := parseLayoutCSSNumber(value)
	if !ok || number < 0 || math.Trunc(number) != number { return 0 }
	return number
}

func htmlImageAttributeDimension(node *xhtml.Node, name string) float64 {
	if node == nil { return 0 }
	for _, attr := range node.Attr {
		if strings.EqualFold(attr.Key, name) {
			return htmlImageDimension(attr.Val)
		}
	}
	return 0
}

func replacedImageIntrinsicSize(node *xhtml.Node, resources map[*xhtml.Node]image.Image) (float64, float64) {
	if !isReplacedImageElement(node) { return 0, 0 }
	if decoded := resources[node]; decoded != nil {
		bounds := decoded.Bounds()
		if bounds.Dx() > 0 && bounds.Dy() > 0 {
			return float64(bounds.Dx()), float64(bounds.Dy())
		}
	}
	// Read the attributes from the image node itself. These are HTML
	// presentational dimensions, not computed CSS lengths.
	return htmlImageAttributeDimension(node, "width"), htmlImageAttributeDimension(node, "height")
}

// shouldLayoutAtomicInlineBlock selects atomic inline boxes whose geometry
// this block-flow subset can represent: boxes with block-flow descendants, or
// empty boxes with an explicit width/height. Text/inline-only content remains
// a line-content boundary because inline formatting is not implemented yet.
func atomicInlineHasNoVisibleContent(node *xhtml.Node, rules []cssRule) bool {
	for _, child := range flattenedLayoutChildren(node, rules) {
		if child.Type == xhtml.TextNode && !isLayoutWhitespaceText(child.Data) {
			return false
		}
		if child.Type == xhtml.ElementNode && computeNodeStyle(child, rules)["display"] != "none" {
			return false
		}
	}
	return true
}

func shouldLayoutAtomicInlineBlock(node *xhtml.Node, display string, availableHeight float64, hasDefiniteHeight bool, rules []cssRule) bool {
	if node != nil && isReplacedImageElement(node) { return true }
	if !isAtomicInlineBlockDisplay(display) || node == nil {
		return false
	}
	children := flattenedLayoutChildren(node, rules)
	for _, child := range children {
		if child.Type != xhtml.ElementNode {
			continue
		}
		childDisplay := computeNodeStyle(child, rules)["display"]
		if childDisplay != "none" && !isInlineLevelDisplay(childDisplay) {
			return true
		}
	}
	// Text/inline-only content requires inline formatting, which is not yet
	// represented by this block-flow layout tree. Empty boxes are supported
	// when an explicit size or a non-zero edge gives them observable geometry.
	if !atomicInlineHasNoVisibleContent(node, rules) {
		return false
	}
	style := computeNodeStyle(node, rules)
	_, hasWidth := layoutLengthValue(style["width"])
	_, hasWidthPercent := layoutPercentValue(style["width"])
	_, hasHeight := layoutLengthValue(style["height"])
	_, hasDefiniteHeightPercent := layoutPercentValue(style["height"])
	minWidth, hasPositiveMinWidth := layoutLengthValue(style["min-width"])
	minWidthPercent, hasPositiveMinWidthPercent := layoutPercentValue(style["min-width"])
	minHeight, hasPositiveMinHeight := layoutLengthValue(style["min-height"])
	minHeightPercent, hasPositiveMinHeightPercent := layoutPercentValue(style["min-height"])
	edges := layoutLength(style["padding-left"]) + layoutLength(style["padding-right"]) +
		layoutLength(style["padding-top"]) + layoutLength(style["padding-bottom"]) +
		layoutLength(style["border-left-width"]) + layoutLength(style["border-right-width"]) +
		layoutLength(style["border-top-width"]) + layoutLength(style["border-bottom-width"])
	return hasWidth || hasWidthPercent || hasHeight || (hasDefiniteHeight && hasDefiniteHeightPercent) ||
		(hasPositiveMinWidth && minWidth > 0) ||
		(hasPositiveMinWidthPercent && minWidthPercent > 0) ||
		(hasPositiveMinHeight && minHeight > 0) ||
		(hasDefiniteHeight && hasPositiveMinHeightPercent && minHeightPercent > 0 && availableHeight > 0) ||
		edges > 0
}

// isInlineLevelDisplay reports whether a computed display value has an
// inline outer display type. Legacy single-keyword aliases and modern
// multi-keyword forms share the same margin-collapse boundary behavior.
func isInlineLevelDisplay(value string) bool {
	value = strings.ToLower(trimCSSWhitespace(value))
	switch value {
	case "inline", "inline-block", "inline-table", "inline-flex", "inline-grid":
		return true
	}

	// CSS Display's multi-keyword forms allow the outer and inner display
	// keywords in either order. Parse the complete token set so a valid
	// inline outer type is not mistaken for a block box merely because the
	// inner keyword appears first.
	fields := splitCSSWhitespace(value)
	if len(fields) < 2 || len(fields) > 3 {
		return false
	}
	var hasInline, hasListItem bool
	var inner string
	for _, field := range fields {
		switch field {
		case "inline":
			if hasInline {
				return false
			}
			hasInline = true
		case "flow", "flow-root", "table", "flex", "grid", "ruby":
			if inner != "" {
				return false
			}
			inner = field
		case "list-item":
			if hasListItem {
				return false
			}
			hasListItem = true
		default:
			return false
		}
	}
	if !hasInline {
		return false
	}
	// The display-listitem grammar only permits flow or flow-root as its
	// optional inner display type.
	if hasListItem && inner != "" && inner != "flow" && inner != "flow-root" {
		return false
	}
	return inner != "" || hasListItem
}

func displayEstablishesBlockFormattingContext(value string) bool {
	value = strings.ToLower(trimCSSWhitespace(value))
	switch value {
	case "flow-root", "inline-block", "table", "inline-table", "table-cell", "table-caption",
		"flex", "inline-flex", "grid", "inline-grid":
		return true
	}
	// CSS Display's multi-keyword syntax separates the outer display type
	// from the inner formatting model. Flow-root, table, flex, and grid inner
	// types establish independent formatting contexts in either keyword order.
	fields := splitCSSWhitespace(value)
	if len(fields) == 2 {
		// The outer and inner display keywords are order-independent.
		// Accept a BFC-establishing inner type on either side of block/inline.
		outer, inner := fields[0], fields[1]
		if outer == "flow-root" || outer == "table" || outer == "flex" || outer == "grid" {
			outer, inner = inner, outer
		}
		switch outer {
		case "block", "inline":
			switch inner {
			case "flow-root", "table", "flex", "grid":
				return true
			}
		}
		if (fields[0] == "list-item" && fields[1] == "flow-root") ||
			(fields[0] == "flow-root" && fields[1] == "list-item") {
			return true
		}
	}
	// The list-item display form can combine an optional outside type with
	// the flow-root inside type. Its independent formatting context must be
	// recognized even though the three-keyword form is not a simple pair.
	if len(fields) == 3 {
		var outside, inside, listItem bool
		for _, field := range fields {
			switch field {
			case "block", "inline":
				if outside { return false }
				outside = true
			case "flow-root":
				if inside { return false }
				inside = true
			case "list-item":
				if listItem { return false }
				listItem = true
			default:
				return false
			}
		}
		if outside && inside && listItem { return true }
	}
	return false
}

func containmentEstablishesBlockFormattingContext(value string) bool {
	fields := splitCSSWhitespace(strings.ToLower(trimCSSWhitespace(value)))
	if len(fields) == 0 {
		return false
	}
	// The composite keywords are standalone values; they cannot be combined
	// with individual containment tokens or with each other.
	if len(fields) == 1 {
		switch fields[0] {
		case "content", "strict":
			return true
		}
	}
	var size, inlineSize, layout, paint, style bool
	for _, token := range fields {
		switch token {
		case "size":
			if size || inlineSize { return false }
			size = true
		case "inline-size":
			if inlineSize || size { return false }
			inlineSize = true
		case "layout":
			if layout { return false }
			layout = true
		case "paint":
			if paint { return false }
			paint = true
		case "style":
			if style { return false }
			style = true
		default:
			// "none", composite keywords, and unknown identifiers are not
			// valid alongside the individual containment components.
			return false
		}
	}
	return layout || paint
}

func normalizedOverflowValue(value string) string {
	value = strings.ToLower(trimCSSWhitespace(value))
	if value == "" { return "visible" }
	return value
}

func overflowEstablishesBFC(value string) bool {
	switch value {
	case "hidden", "auto", "scroll", "overlay":
		return true
	default:
		return false
	}
}

func emptyBlockSubtree(node *xhtml.Node, box *LayoutBox, rules []cssRule, hasDefiniteHeight bool, availableHeight float64) bool {
	// Replaced elements have intrinsic content even when they have no DOM
	// children. Do not let empty-block cleanup erase an image's used height.
	if node == nil || box == nil || isReplacedImageElement(node) ||
		box.PaddingTop != 0 || box.PaddingBottom != 0 ||
		box.BorderTop != 0 || box.BorderBottom != 0 {
		return false
	}
	style := computeNodeStyle(node, rules)
	// A BFC root is a margin-collapse boundary even when it has no
	// in-flow children. In particular, an empty flow-root must keep its own
	// top and bottom margins on opposite sides of the box instead of allowing
	// them to join the surrounding sibling margin strut.
	if establishesBlockFormattingContext(style) {
		return false
	}
	if height := trimCSSWhitespace(style["height"]); height != "" && !strings.EqualFold(height, "auto") {
		if value, ok := layoutLengthValue(height); ok {
			if value != 0 { return false }
		} else if percent, ok := layoutPercentValue(height); ok {
			// Match layoutBlock: an unresolved percentage height behaves as
			// auto, while a definite zero percentage remains collapsible.
			if hasDefiniteHeight && percent != 0 { return false }
		}
		// Invalid or unsupported height declarations are ignored by layoutBlock
		// and therefore do not make this subtree non-empty.
	}
	if !layoutMinHeightAllowsMarginCollapse(style["min-height"], hasDefiniteHeight) {
		return false
	}
	if !layoutMaxHeightAllowsEmptyBlockCollapse(style["max-height"], hasDefiniteHeight, availableHeight) {
		return false
	}

	// Descendant percentage heights resolve only when this block has a
	// definite content height, matching layoutBlock's child sizing input.
	childHasDefiniteHeight := false
	if _, ok := layoutLengthValue(style["height"]); ok {
		childHasDefiniteHeight = true
	} else if _, ok := layoutPercentValue(style["height"]); ok && hasDefiniteHeight {
		childHasDefiniteHeight = true
	}

	boxIndex := 0
	for _, child := range flattenedLayoutChildren(node, rules) {
		if child.Type == xhtml.TextNode {
			if !isLayoutWhitespaceText(child.Data) { return false }
			continue
		}
		if child.Type != xhtml.ElementNode { continue }
		childStyle := computeNodeStyle(child, rules)
		if childStyle["display"] == "none" { continue }
		if isInlineLevelDisplay(childStyle["display"]) ||
			establishesBlockFormattingContext(childStyle) || boxIndex >= len(box.Children) {
			// A BFC descendant is a non-adjoining formatting boundary: its
			// margins contribute to this ancestor's content, not its strut.
			return false
		}
		childBox := box.Children[boxIndex]
		if !layoutBoxMatchesNode(childBox, child) {
			// The flattened DOM traversal and layout tree must remain aligned;
			// never infer an empty subtree from an unrelated layout box.
			return false
		}
		// Parent/first-child top margins are already collapsed by layoutBlock.
		// Include each original margin in the subtree strut so it can continue
		// through the empty chain to an adjoining in-flow sibling.
		if !emptyBlockSubtree(child, childBox, rules, childHasDefiniteHeight, box.Content.Height) { return false }
		boxIndex++
	}
	return boxIndex == len(box.Children)
}

func isEmptyBlockForMarginCollapse(node *xhtml.Node, box *LayoutBox, hasDefiniteHeight bool, availableHeight float64, rules []cssRule) bool {
	// A positive child-sizing height is supplied only when the containing
	// block has a resolved height. Preserve that signal here even if an
	// ancestor's definiteness flag was not propagated through an auto-height
	// wrapper.
	hasResolvedContainingHeight := hasDefiniteHeight || availableHeight > 0
	return box != nil && box.Content.Height == 0 &&
		emptyBlockSubtree(node, box, rules, hasResolvedContainingHeight, availableHeight)
}

// overflowClipAllowsEmptyThrough reports whether either computed overflow
// axis clips without establishing a BFC. Resolve the shorthand first, then
// apply longhands so overflow-x/overflow-y correctly override it.
// computedOverflowAxes returns the computed overflow values for both axes.
// computeNodeStyle has already expanded the shorthand and resolved cascade
// precedence, so only the longhands belong here. Keeping the cross-axis
// adjustment shared prevents BFC detection and clip propagation from drifting.
func computedOverflowAxes(style map[string]string) (string, string) {
	x := normalizedOverflowValue(style["overflow-x"])
	y := normalizedOverflowValue(style["overflow-y"])
	// Per CSS overflow computation, visible computes to auto when the other
	// axis is neither visible nor clip; clip computes to hidden in that case.
	if x != "visible" && x != "clip" {
		if y == "visible" { y = "auto" } else if y == "clip" { y = "hidden" }
	}
	if y != "visible" && y != "clip" {
		if x == "visible" { x = "auto" } else if x == "clip" { x = "hidden" }
	}
	return x, y
}

func overflowClipAllowsEmptyThrough(style map[string]string) bool {
	x, y := computedOverflowAxes(style)
	// A remaining clip axis is non-BFC. If the other axis required a
	// non-visible/non-clip value, computedOverflowAxes converted clip to
	// hidden, which correctly rejects propagation here.
	return x == "clip" || y == "clip"
}

func inFlowBlockChildren(node *xhtml.Node, rules []cssRule) []*xhtml.Node {
	var children []*xhtml.Node
	for _, child := range flattenedLayoutChildren(node, rules) {
		if child.Type != xhtml.ElementNode {
			continue
		}
		style := computeNodeStyle(child, rules)
		if style["display"] == "none" || isInlineLevelDisplay(style["display"]) {
			continue
		}
		children = append(children, child)
	}
	return children
}

// emptyBlockMarginStrut collects the signed margin extrema that remain
// internal to an empty block subtree. Top and bottom edges are reconstructed
// independently from laid-out descendants because a zero-height specified
// box may not have folded its last child's bottom strut into its own box.
// The root bottomMarginStrut is normally unioned as well to preserve extrema
// already accumulated by layoutBlock; multiple-child overflow:clip is the
// exception because that strut also contains internal sibling margins.
func emptyBlockMarginStrut(node *xhtml.Node, box *LayoutBox, rules []cssRule) verticalMarginStrut {
	if node == nil || box == nil {
		return verticalMarginStrut{}
	}
	topStrut := emptyBlockTopMarginStrut(node, box, rules)
	bottomStrut := emptyBlockBottomMarginStrut(node, box, rules)
	// overflow:clip does not establish a BFC, but with multiple in-flow
	// children only the last child's bottom edge adjoins the clip's outer
	// bottom edge. layoutBlock's accumulated strut also contains interior
	// sibling margins, so do not union it back into this reconstructed edge.
	first, last := firstInFlowBlockChild(node, rules), lastInFlowBlockChild(node, rules)
	if !overflowClipAllowsEmptyThrough(computeNodeStyle(node, rules)) ||
		first == nil || last == nil || first == last {
		// Retain extrema already accumulated for ordinary empty chains and
		// the single-child overflow:clip through-strut case.
		bottomStrut = bottomStrut.addStrut(box.bottomMarginStrut)
	}
	return topStrut.addStrut(bottomStrut)
}

// emptyBlockBottomMarginStrut collects the bottom-edge margins of an empty
// descendant chain from the laid-out boxes. Do not rely only on the root's
// bottomMarginStrut: a zero-height specified box can be empty for sibling-flow
// accounting while still preventing layoutBlock from folding its last child's
// bottom strut into that box. The descendant walk recovers that edge; the
// caller normally unions the root strut to retain extrema already accumulated
// during layout, except when those extrema include internal clip sibling margins.
func emptyBlockBottomMarginStrut(node *xhtml.Node, box *LayoutBox, rules []cssRule) verticalMarginStrut {
	if node == nil || box == nil {
		return verticalMarginStrut{}
	}
	// The accumulated strut may have been normalized when an ancestor's
	// first/last-edge collapse changes which margin adjoins the outside flow.
	// Reintroduce this box's own authored bottom margin from computed style;
	// unioning it is idempotent when bottomMarginStrut already contains it.
	style := computeNodeStyle(node, rules)
	strut := box.bottomMarginStrut.add(box.authoredBottomMargin)
	if establishesBlockFormattingContext(style) {
		return strut
	}
	firstChild, lastChild := firstInFlowBlockChild(node, rules), lastInFlowBlockChild(node, rules)
	if overflowClipAllowsEmptyThrough(style) && firstChild != nil && lastChild != nil && firstChild != lastChild {
		// The accumulated bottom strut includes margins between the clip's
		// children. Those are internal sibling margins, not part of the
		// clip's external bottom edge; rebuild it from the authored edge.
		strut = newVerticalMarginStrut(box.authoredBottomMargin)
	}
	last := lastInFlowBlockChild(node, rules)
	if last == nil || len(box.Children) == 0 {
		return strut
	}
	lastBox := box.Children[len(box.Children)-1]
	if !layoutBoxMatchesNode(lastBox, last) {
		return strut
	}
	lastStyle := computeNodeStyle(last, rules)
	if establishesBlockFormattingContext(lastStyle) {
		return strut
	}
	// overflow:clip does not establish a BFC. When its only in-flow
	// descendant is itself empty, that descendant's top and bottom margins
	// collapse together and the resulting through-strut reaches both clip
	// edges. Do not apply this to multiple siblings: their interior margins
	// remain internal to the sibling chain.
	if overflowClipAllowsEmptyThrough(style) &&
		firstInFlowBlockChild(node, rules) == last &&
		lastInFlowBlockChild(node, rules) == last &&
		emptyBlockSubtree(last, lastBox, rules, false, box.Content.Height) {
		return strut.addStrut(emptyBlockMarginStrut(last, lastBox, rules))
	}
	return strut.addStrut(emptyBlockBottomMarginStrut(last, lastBox, rules))
}

// emptyBlockTopMarginStrut collects the top margins along an empty block
// chain. Bottom margins are collected independently by
// emptyBlockBottomMarginStrut so both edge extrema survive intermediate boxes.
func emptyBlockTopMarginStrut(node *xhtml.Node, box *LayoutBox, rules []cssRule) verticalMarginStrut {
	if node == nil || box == nil {
		return verticalMarginStrut{}
	}
	// MarginTop can be rewritten after first-child collapse. Rebuild this
	// edge from the authored value, just as the bottom-edge helper does.
	strut := newVerticalMarginStrut(box.authoredTopMargin)
	if establishesBlockFormattingContext(computeNodeStyle(node, rules)) {
		return strut
	}
	// Only the first in-flow block child can adjoin the parent's top edge.
	// Later siblings participate in the internal sibling strut, not this
	// external edge; including them here incorrectly lets a later, larger
	// margin move the ancestor's top edge.
	for _, child := range flattenedLayoutChildren(node, rules) {
		if child.Type == xhtml.TextNode {
			// Non-whitespace text creates inline content before the first
			// block and prevents its top margin from adjoining this edge.
			if !isLayoutWhitespaceText(child.Data) {
				return strut
			}
			continue
		}
		if child.Type != xhtml.ElementNode {
			continue
		}
		childStyle := computeNodeStyle(child, rules)
		if childStyle["display"] == "none" {
			continue
		}
		// Inline-level content and descendant BFCs stop top-edge collapse.
		if isInlineLevelDisplay(childStyle["display"]) ||
			establishesBlockFormattingContext(childStyle) {
			return strut
		}
		if len(box.Children) == 0 {
			return strut
		}
		childBox := box.Children[0]
		// The flattened DOM walk skips display:none and unwraps
		// display:contents. Guard the DOM-to-layout association before
		// descending, matching the corresponding bottom-edge helper.
		if !layoutBoxMatchesNode(childBox, child) {
			return strut
		}
		childStrut := emptyBlockTopMarginStrut(child, childBox, rules)
		// A single empty descendant under overflow:clip has one adjoining
		// through-strut: both of its own vertical margins reach the clip's
		// top edge. overflow:clip is deliberately not a BFC boundary.
		if overflowClipAllowsEmptyThrough(computeNodeStyle(node, rules)) &&
			firstInFlowBlockChild(node, rules) == child &&
			lastInFlowBlockChild(node, rules) == child &&
			emptyBlockSubtree(child, childBox, rules, false, box.Content.Height) {
			childStrut = childStrut.addStrut(emptyBlockBottomMarginStrut(child, childBox, rules))
		}
		return strut.addStrut(childStrut)
	}
	return strut
}
