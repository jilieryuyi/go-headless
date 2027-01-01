# P1 interleaved inline-flow groups

## Scope

The shaping-backed layout path now splits a block's inline content into groups at represented block-level children. Each group is measured with the containing block's actual content width and exposed as `LayoutBox.InlineGroups`; line Y positions are absolute viewport coordinates. Group heights are inserted into normal flow by shifting following block subtrees. Auto-height ancestors absorb descendant flow-height changes, and later sibling subtrees are displaced; fixed-height ancestors retain their used height.

Whitespace-only groups at block boundaries are discarded so indentation between block children does not create spurious line boxes. Nested inline styles and `<br>` are retained by the existing DOM text-run collector. A block's own leaf text remains represented in `TextLines` through the same group mechanism (a leaf is one inline group).

## Boundaries

This is an incremental block/inline flow model, not full CSS inline formatting. Atomic inline boxes are not positioned as atomic fragments; floats, absolute/fixed positioning interactions, bidi visual reordering, vertical-align line-box struts, full margin-collapse recomputation around inline groups and percentage/definite-height re-resolution remain unsupported. Pixel min/max constraints are applied when descendant flow height is propagated through auto-height ancestors. Text is still geometry only and is not emitted to the display list or rasterized.

## Validation

Added a regression test for inline text before and after a block child, including downstream block displacement and parent content-height contribution. Tests were not executed in this editing session; local validation is pending:

```sh
CGO_ENABLED=0 go test ./...
CGO_ENABLED=0 go vet ./...
```

## Next increment

Move inline-group measurement into the block-flow pass so margin collapse and height constraints are resolved in one pass, then emit text paint commands and connect them to rasterization.
