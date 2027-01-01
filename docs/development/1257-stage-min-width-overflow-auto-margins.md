# Stage 1257 — min-width overflow and auto margins

**Status: IMPLEMENTATION AND REGRESSION ADDED; LOCAL VALIDATION PENDING.**

- [x] Identify that a min-width-constrained auto-width block could receive a negative end-side auto margin after overflowing.
- [x] Keep horizontal auto margins at zero when an auto-width block overflows after min-width clamping.
- [x] Cover a promoted `flow-root` with `min-width: 120%` and horizontal auto margins in an 800px containing block.
- [x] Verify the 960px used content width, zero horizontal margins, and X=0 overflow origin.
- [x] Verify vertical percentage margins and descendant/ancestor geometry.
- [x] Keep the regression in the existing `layout_test.go` file.
- [ ] Run the focused regression and full local Go suite; record actual results. CI is ignored.
