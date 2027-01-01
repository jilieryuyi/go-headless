# Stage 1252 — min-width overrides max-width for promoted BFC margins

**Status: REGRESSION ADDED; LOCAL VALIDATION PENDING.**

- [x] Add a border-box containing block whose specified width is below both constraints.
- [x] Set `min-width: 500px` above `max-width: 400px` and include 40px horizontal padding.
- [x] Verify the CSS minimum wins, yielding a 500px border box and 460px content width.
- [x] Verify promoted BFC percentage margins resolve to 46px/23px from the final used content width.
- [x] Verify descendant margin containment, parent auto height, and following-sibling position.
- [x] Keep the regression in the existing `layout_test.go` file.
- [ ] Run focused tests and the full local Go suite; record actual output. CI results are intentionally ignored.
