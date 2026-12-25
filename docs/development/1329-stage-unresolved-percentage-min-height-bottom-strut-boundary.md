# Stage 1329 — unresolved percentage min-height bottom-strut boundary

## Status

Implementation committed on `main`; local validation is pending.

## Problem

`TestLayoutIndefinitePercentageMinHeightAllowsBottomMarginCollapse/negative_child_margin` reported the following sibling at Y=2 instead of Y=7. The parent correctly exposed the pairwise-collapsed bottom margin (-8px), but its outgoing `bottomMarginStrut` still carried the child's original positive/negative extrema. Combining those extrema again with the following sibling's top margin collapsed a larger set of margins across a parent boundary that should expose only the resulting parent margin.

## Change

When all of the following hold:

- the parent's last-child bottom margin collapses with the parent;
- the parent's top edge also collapses with its first child;
- the containing block height is indefinite; and
- `min-height` is a percentage and therefore unresolved,

the parent's outgoing bottom strut is now rebuilt from the already-collapsed `MarginBottom`. The child margin still participates in the parent/child collapse, but its original extrema no longer leak past the parent boundary.

The change is deliberately scoped to this unresolved-percentage-min-height case so the full positive/negative strut propagation added for other non-empty block descendants remains intact.

## Regression coverage

Reuse the existing table-driven test in `layout_test.go`:

- positive child bottom margin;
- negative child bottom margin, asserting the following sibling Y is 7px.

No new test file was added.

## Validation

- [x] Production fix committed.
- [x] Development plan updated.
- [ ] Run the focused regression and adjacent margin-collapse tests locally.
- [ ] Run `go test ./... -count=1 -v -timeout 10s` and `go vet ./...`; record user-reported local results.
- CI results are intentionally ignored per project instruction.
