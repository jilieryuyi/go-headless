# Stage 1472 — Percentage bottom-margin reference width

## Goal

Protect the resolved-authored-margin invariant introduced in Stage 1471: percentage margins must be resolved against the containing block's inline size, not the element's own content width.

## Regression

Added `TestLayoutNestedEmptyBottomMarginPercentageUsesContainingBlockWidth` to the existing `layout_test.go`:

- containing block width: 800px;
- nested empty descendant content width: 200px;
- authored bottom margin: 10%;
- expected stored resolved margin: 80px;
- expected reconstructed bottom-edge strut: (+80, 0).

No production code changed and no new test file was added.

## Progress

- [x] Add the percentage reference-width regression to the existing layout test module.
- [x] Update roadmap and bugfix tracker.
- [ ] Run focused test: `go test ./... -run '^TestLayoutNestedEmptyBottomMarginPercentageUsesContainingBlockWidth$' -count=1 -v`.
- [ ] Run signed-strut regression: `go test ./... -run '^TestLayoutParentBFCContainsNestedEmptyBlockSignedMarginStrut$' -count=1 -v`.
- [ ] Run full suite: `go test ./... -count=1 -v -timeout 10s`.

CI results are intentionally ignored. Local validation is pending.
