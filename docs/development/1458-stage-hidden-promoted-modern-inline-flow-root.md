# Stage 1458 — hidden promoted modern inline flow-root margin boundary

## Goal

Verify that `visibility:hidden` does not remove the atomic inline margin boundary of modern multi-keyword `inline flow-root` / `flow-root inline` displays promoted through nested `display:contents` wrappers.

## Regression coverage

- Added `TestLayoutHiddenPromotedModernInlineFlowRootSeparatesAdjacentBlockMargins` to the existing `layout_test.go`.
- Covers both modern display keyword orders.
- Uses two nested `display:contents` wrappers and a hidden atomic inline flow-root with a 10px child.
- Asserts the hidden atomic box retains child geometry and keeps the leading/trailing block-margin gaps at 30px and 40px.
- No production code change and no new test file.

## Status

- [x] Add hidden promoted modern inline flow-root regression.
- [x] Commit directly to `main`.
- [ ] Run focused and full local Go tests; validation remains pending.
- CI results are intentionally ignored.
