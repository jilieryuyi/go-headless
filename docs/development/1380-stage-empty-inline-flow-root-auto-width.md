# Stage 1380 — auto width for empty atomic inline flow-root boxes

## Goal

Do not apply block-level auto-width stretching or auto-margin centering to an empty atomic inline flow-root box. With no content and no explicit width, its intrinsic preferred width is zero in this supported empty-box case; padding and borders still contribute to its outer size.

## Implementation

- Added `atomicInlineHasNoVisibleContent` to share the empty-content decision between promotion and sizing.
- Promote an empty atomic inline flow-root when explicit width/height exists or non-zero padding/border gives it visible geometry.
- For empty atomic inline boxes with auto width, resolve the content width from zero before min/max constraints rather than filling the containing block.
- Preserve the original `auto` margin declarations through `resolveBlockWidth`, then normalize the used inline-level horizontal margins to zero. Do not rewrite auto margins to `0px` before the block equation: doing so can make the resolver assign remaining width to the right margin.
- Text/inline-only content and non-empty intrinsic shrink-to-fit remain outside the current block-flow subset.

## Regression coverage

Tests remain grouped in the existing `layout_test.go`; no new test file was added.

- `TestLayoutEmptyInlineFlowRootAutoWidthShrinkToFit`: both display keyword orders, direct and nested `display: contents` placement, padding/border edges, zero content width, and zero auto margins.
- `TestLayoutEmptyInlineFlowRootAutoWidthConstraints`: `min-width` raises the zero intrinsic width, `max-width: 0` clamps it, and `border-box` converts a 20px minimum to 10px content width after 10px horizontal edges.

## Validation

Run the focused tests:

```bash
go test ./... -run '^TestLayoutEmptyInlineFlowRootAutoWidthShrinkToFit$' -count=1 -v
go test ./... -run '^TestLayoutEmptyInlineFlowRootAutoWidthConstraints$' -count=1 -v
go test ./... -run 'TestLayout.*InlineFlowRoot|TestLayout.*InlineBlock' -count=1 -v
go test ./... -count=1 -v -timeout 10s
```

- **Current status:** Implementation and regression tests committed; local validation pending. No test result is claimed.
- CI results are intentionally ignored per project instruction.
