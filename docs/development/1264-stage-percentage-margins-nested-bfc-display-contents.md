# Stage 1264 — percentage margins across nested BFC and display:contents

**Status: REGRESSION ADDED; LOCAL VALIDATION PENDING.**

- [x] Verify horizontal and vertical percentage margins resolve against the containing block's content width through nested border-box/BFC ancestors.
- [x] Verify auto-width sizing accounts for percentage margins without losing the containing-block reference.
- [x] Verify nested `display:contents` wrappers do not become percentage-margin reference boxes.
- [x] Keep regression tests in `layout_test.go`; no new test file.
- [ ] Run focused and full local Go tests; record actual results. CI ignored.

## Expected geometry

- Nested BFC: middle content width 278px; target margins left/right/top/bottom = 27.8/13.9/27.8/13.9px; target auto content width 236.3px.
- Promoted child: actual parent content width 800px; margins = 80/40/80/40px; content width 680px and X=80px.
