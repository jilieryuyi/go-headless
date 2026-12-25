# Stage 1250 — Percentage margins after max-width clamping

**Status: REGRESSION ADDED; LOCAL VALIDATION PENDING.**

- [x] Add an auto-width, border-box containing block with horizontal padding and a max-width constraint.
- [x] Verify the used content width is 360px after the 400px border-box max-width clamp.
- [x] Verify promoted BFC percentage top/bottom margins resolve to 36px/18px from that used content width.
- [x] Verify descendant margin containment, parent auto height, and following-sibling position.
- [x] Keep the regression in the existing `layout_test.go` file.
- [ ] Run focused tests and the full local Go suite; record actual output. CI results are intentionally ignored.
