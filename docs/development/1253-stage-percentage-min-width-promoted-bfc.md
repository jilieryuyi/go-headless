# Stage 1253 — percentage min-width and promoted BFC margins

**Status: REGRESSION ADDED; LOCAL VALIDATION PENDING.**

- [x] Cover `min-width: 50%` on a border-box containing block with an 800px containing block.
- [x] Verify the percentage constraint resolves to a 400px border box and 360px content box after padding.
- [x] Verify the promoted BFC resolves its vertical percentage margins against the final 360px content width (36px/18px).
- [x] Verify descendant containment, parent auto height, and following sibling position.
- [x] Keep the regression in the existing `layout_test.go` file.
- [ ] Run focused tests and the full local Go suite; record actual results. CI is ignored.
