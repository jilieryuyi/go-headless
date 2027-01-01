# Stage 1255 — percentage min-width overrides percentage max-width

**Status: REGRESSION ADDED; LOCAL VALIDATION PENDING.**

- [x] Cover `min-width: 60%` and `max-width: 50%` in an 800px containing block.
- [x] Verify min-width wins: 480px border box and 440px content box after 40px horizontal padding.
- [x] Verify promoted BFC percentage margins use the final 440px content width (44px/22px).
- [x] Verify descendant margin containment, parent auto height, and following sibling geometry.
- [x] Keep the regression in the existing `layout_test.go` file.
- [ ] Run focused tests and the full local Go suite; record actual results. CI is ignored.
