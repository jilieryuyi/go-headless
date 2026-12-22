# Stage 1256 — constrained auto width and horizontal auto margins

**Status: IMPLEMENTATION AND REGRESSION ADDED; LOCAL VALIDATION PENDING.**

- [x] Identify and fix the early return that skipped horizontal constraint resolution for auto width after min/max clamping.
- [x] Reapply the block-width equation after clamping so horizontal auto margins distribute remaining space.
- [x] Cover a promoted `flow-root` with auto width, `max-width: 50%`, and `margin-left/right: auto`.
- [x] Verify the 400px used content width is centered in an 800px containing block (200px margins on each side).
- [x] Verify vertical percentage margins still use the containing block's 800px inline size and preserve descendant/ancestor geometry.
- [x] Keep the regression in the existing `layout_test.go` file.
- [ ] Run the focused regression and full local Go suite; record actual results. CI is ignored.
