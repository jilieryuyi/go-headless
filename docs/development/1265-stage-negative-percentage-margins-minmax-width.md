# Stage 1265 — negative percentage margins with min/max-width constraints

**Status: REGRESSION ADDED; LOCAL VALIDATION PENDING.**

- [x] Verify content-box percentage `min-width` overrides a smaller `max-width` with negative percentage left margin.
- [x] Verify border-box min/max conversion preserves padding/border edges and adjusts the end-side margin correctly.
- [x] Verify RTL single-auto-margin allocation when a negative percentage margin and min-width produce negative free space.
- [x] Keep all regressions in `layout_test.go`; no new test file.
- [ ] Run focused and full local Go tests; record actual results. CI ignored.

## Expected geometry

- LTR content-box: width 600px, margins -80px/280px, content X=-80px.
- LTR border-box: content width 576px, margins -80px/280px, content X=-68px (24px horizontal edges).
- RTL: width 500px, margins -40px/-60px, content X=-40px.
