# Stage 1302 — inline-block BFC percentage height isolation

## Goal

Verify that an auto-height nested wrapper establishes its own BFC through `display: inline-block` and does not make a grandchild content-box percentage min/max constraint resolvable.

## Regression

Added `TestLayoutNestedBFCInlineBlockAutoHeightWrapperDoesNotResolveGrandchildContentBoxPercentageMinMaxHeight` to existing `layout_test.go`.

The fixture retains the Stage 1301 ancestry and 400/200/130/130/40/30 geometry, changing the nested wrapper's BFC trigger from `overflow: hidden` to `display: inline-block; width: 100%`.

Assertions verify:
- Outer/middle/wrapper/nested/inner content heights remain 400/200/130/130/40px.
- Inner vertical padding/borders remain 30px.
- The 60px filler remains a direct child of nested wrapper.
- Inner content-box percentage min-height 60% and max-height 40% remain unresolved through the inline-block auto-height wrapper.
- Incorrect resolution against 130px would make min-over-max produce 78px.

## Acceptance

- [x] Add the inline-block-established BFC regression to existing `layout_test.go`.
- [x] Preserve explicit ancestry, filler, and geometry assertions.
- [x] Reuse existing test file; no production layout change.
- [ ] Run focused Stage 1301/1302 tests and full local Go tests.
- [ ] Run `go vet ./...` and record actual output.
- CI results ignored.

**Status: REGRESSION COMMITTED; LOCAL VALIDATION PENDING.**
