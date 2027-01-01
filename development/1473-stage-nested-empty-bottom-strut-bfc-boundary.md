# Stage 1473 — Nested empty bottom-strut BFC boundary

## Goal

Ensure recursive bottom-edge margin collection does not cross a descendant block formatting context (BFC) boundary.

## Regression

Added `TestLayoutNestedEmptyBottomMarginStrutStopsAtDescendantBFC` to the existing `layout_test.go`:

- outer empty block: `margin-bottom:12px`;
- nested `display:flow-root`: `margin-bottom:90px`;
- inner empty child inside that BFC: `margin-bottom:-40px`;
- expected outer bottom-edge strut: `(+12, 0)`.

The nested BFC's own margin and its descendant's negative margin must not leak into the outer empty block's bottom-edge strut.

## Progress

- [x] Add regression to the existing layout test module.
- [x] Update roadmap and bugfix tracker.
- [ ] Run focused test: `go test ./... -run '^TestLayoutNestedEmptyBottomMarginStrutStopsAtDescendantBFC$' -count=1 -v`.
- [ ] Run signed-extrema test: `go test ./... -run '^TestLayoutParentBFCContainsNestedEmptyBlockSignedMarginStrut$' -count=1 -v`.
- [ ] Run full suite: `go test ./... -count=1 -v -timeout 10s`.

CI results are intentionally ignored. Local validation is pending.
