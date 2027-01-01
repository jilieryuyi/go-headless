# Stage 1457 — hidden promoted flow-root BFC boundary

## Goal

Verify that a `visibility:hidden` flow-root promoted through nested `display:contents` wrappers keeps its own BFC boundary and layout geometry.

## Regression coverage

- Extended the existing `TestLayoutDisplayContentsPreservesPromotedBFCBoundaries` table in `layout_test.go`.
- Added a case with nested `display:contents` wrappers and a promoted child styled `display:flow-root; visibility:hidden`.
- Preserve the promoted flow-root's external margins while containing its descendant's vertical margins.
- Assert the parent starts at 10px, the grandchild starts at 60px, parent content height is 95px, and the following sibling starts at 120px.
- No production code change and no new test file.

## Status

- [x] Add hidden promoted flow-root BFC regression to the existing grouped test.
- [x] Commit directly to `main`.
- [ ] Run focused and full local Go tests; validation remains pending.
- CI results are intentionally ignored.
