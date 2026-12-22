# Stage 1254 — percentage max-width and promoted BFC margins

**Status: REGRESSION ADDED; LOCAL VALIDATION PENDING.**

- [x] Cover a 600px border-box width constrained by `max-width: 50%` in an 800px containing block.
- [x] Verify the percentage max-width resolves to a 400px border box and 360px content box after horizontal padding.
- [x] Verify promoted BFC vertical percentage margins use the final 360px content width (36px/18px).
- [x] Verify descendant margin containment, parent auto height, and following sibling geometry.
- [x] Keep the regression in the existing `layout_test.go` file.
- [ ] Run focused tests and the full local Go suite; record actual results. CI is ignored.
