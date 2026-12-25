# Stage 1249 — Constrained containing-block width for promoted BFC margins

**Status: REGRESSION ADDED; LOCAL VALIDATION PENDING.**

- [x] Add a promoted `display: flow-root` descendant behind nested `display: contents` wrappers.
- [x] Constrain the formatting parent's border-box width and add horizontal padding.
- [x] Assert percentage top/bottom margins resolve against the 360px content width, not the 400px border box or 800px viewport.
- [x] Assert descendant margin containment, parent auto height, and following-sibling position.
- [x] Keep the regression in the existing `layout_test.go` file.
- [ ] Run focused tests and the full local Go suite; record actual output. CI results are intentionally ignored.
