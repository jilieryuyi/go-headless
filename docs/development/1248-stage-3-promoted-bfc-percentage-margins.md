# Stage 1248 — Percentage margins on promoted BFCs

**Status: REGRESSION ADDED; LOCAL VALIDATION PENDING.**

- [x] Add coverage for a `display: flow-root` descendant promoted through multiple `display: contents` wrappers.
- [x] Verify percentage top/bottom margins resolve against the formatting parent's content width.
- [x] Verify descendant margins remain contained by the promoted BFC.
- [x] Verify promoted external margins contribute to the ancestor's auto height and following-sibling position.
- [x] Keep the regression in the existing `layout_test.go` module test file.
- [ ] Run the focused regression and full local Go tests; record actual output. CI results are intentionally ignored.
