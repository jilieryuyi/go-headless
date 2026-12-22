# Stage 1380 — auto width for empty atomic inline flow-root boxes

## Goal

Do not apply block-level auto-width stretching or auto-margin centering to an empty atomic inline flow-root box. With no content and no explicit width, its intrinsic preferred width is zero in this supported empty-box case; padding and borders still contribute to its outer size.

## Implementation

- Added `atomicInlineHasNoVisibleContent` to share the empty-content decision between promotion and sizing.
- Promote an empty atomic inline flow-root when explicit width/height exists or non-zero padding/border gives it visible geometry.
- For empty atomic inline boxes with auto width, resolve the content width from zero before min/max constraints rather than filling the containing block.
- Resolve inline-level auto horizontal margins to zero instead of centering the box. Keep the original `auto` declarations visible to the shared width resolver until its constraint equation has been evaluated; replacing them with `0px` prematurely makes the resolver treat the box as over-constrained and can assign the remaining width to the right margin. The final inline-level margin normalization is applied after resolution.
- Text/inline-only content and non-empty intrinsic shrink-to-fit remain outside the current block-flow subset.

## Regression coverage

Added `TestLayoutEmptyInlineFlowRootAutoWidthShrinkToFit` to the existing `layout_test.go`:
- Both `inline flow-root` and `flow-root inline` keyword orders.
- Direct placement and nested `display: contents` promotion.
- Auto width with 3px horizontal padding and 2px borders.
- Confirms zero content width, zero auto margins, and a 5px content-edge offset.
- Added `TestLayoutEmptyInlineFlowRootAutoWidthConstraints` in the same test file: verifies `min-width` raises the zero intrinsic width, `max-width: 0` clamps it, and `border-box` converts a 20px minimum to 10px content width after 10px horizontal edges.
- No new test file.

## Validation

- [ ] Run `go test ./... -run '^TestLayoutEmptyInlineFlowRootAutoWidthShrinkToFit$' -count=1 -v`.
- [ ] Run `go test ./... -run '^TestLayoutEmptyInlineFlowRootAutoWidthConstraints
- [ ] Run `go test ./... -count=1 -v -timeout 10s`; record actual local results.
- **Follow-up fix:** Removed the premature auto-margin declaration rewrite; `resolveBlockWidth` now sees the original auto semantics, and the inline atomic box's margins are normalized to zero after the shared equation runs.
- **Current status:** Implementation and regression committed; local validation pending. The new constraint cases are not yet locally executed.
- CI results are intentionally ignored per project instruction.
 -count=1 -v`.
- [ ] Run empty/explicit inline flow-root and inline-block layout regressions.
- [ ] Run `go test ./... -count=1 -v -timeout 10s`; record actual local results.
- **Follow-up fix:** Removed the premature auto-margin declaration rewrite; `resolveBlockWidth` now sees the original auto semantics, and the inline atomic box's margins are normalized to zero after the shared equation runs.
- **Current status:** Implementation and regression committed; local validation pending.
- CI results are intentionally ignored per project instruction.
