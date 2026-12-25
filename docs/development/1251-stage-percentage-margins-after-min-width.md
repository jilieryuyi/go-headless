# Stage 1251 — Percentage margins after min-width clamping

**Status: REGRESSION ADDED; LOCAL VALIDATION PENDING.**

- [x] Add a border-box containing block with a specified width below its min-width.
- [x] Include horizontal padding so the used content width differs from the min-width border-box value.
- [x] Verify the 400px min-width produces a 360px content width.
- [x] Verify promoted BFC percentage margins resolve to 36px/18px from that used content width.
- [x] Verify descendant margin containment, parent auto height, and following-sibling position.
- [x] Keep the regression in the existing `layout_test.go` file.
- [ ] Run focused tests and the full local Go suite; record actual output. CI results are intentionally ignored.
