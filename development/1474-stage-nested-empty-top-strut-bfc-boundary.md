# Stage 1474 — Nested empty top-strut BFC boundary

## Finding

A code review of the paired empty-edge walkers found an asymmetry. `emptyBlockBottomMarginStrut` checks a child BFC before descending into it, while `emptyBlockTopMarginStrut` previously recursed into every element child. That allowed the descendant BFC's own top margin to leak into the ancestor's external top-edge strut.

## Change

`emptyBlockTopMarginStrut` now checks each child's computed style and stops at a descendant BFC. It still advances the corresponding `box.Children` index when skipping that child, preserving DOM/layout-child alignment for subsequent siblings.

## Regression

Added `TestLayoutNestedEmptyTopMarginStrutStopsAtDescendantBFC` to the existing `layout_test.go`:

- outer top margin: +12px;
- nested `display:flow-root` top margin: +90px;
- inner empty child's top margin: -40px;
- expected outer top-edge strut: `(+12, 0)`.

## Progress

- [x] Fix top-edge traversal at descendant BFC boundaries.
- [x] Add regression to the existing layout test module.
- [x] Update roadmap and bugfix tracker.
- [ ] Run focused top/bottom BFC boundary tests and signed-extrema regression.
- [ ] Run full suite: `go test ./... -count=1 -v -timeout 10s`.

CI results are intentionally ignored. Local validation is pending.
