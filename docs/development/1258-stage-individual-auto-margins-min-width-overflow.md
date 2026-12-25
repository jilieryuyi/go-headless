# Stage 1258 — individual auto margins under min-width overflow

**Status: REGRESSION ADDED; LOCAL VALIDATION PENDING.**

- [x] Extend Stage 1257's both-auto case to one-auto/one-fixed margin combinations.
- [x] Cover left-auto and right-auto overflow in LTR.
- [x] Cover paired auto margins in RTL to verify the overflow guard is direction-independent.
- [x] Assert 960px used content width, retained fixed margin, zero auto margin, and expected X position.
- [x] Keep all related coverage in the existing `layout_test.go`.
- [ ] Run focused and full local Go tests; record actual results. Ignore CI.
