# Stage 1331 — preserve bottom struts when a first-child BFC blocks top collapse

## Status

Regression coverage committed on `main`; local validation is pending.

## Purpose

Stage 1330 covers border and padding as barriers to first-child top-margin collapse. A first child that establishes a block formatting context is another independent barrier. This stage checks that the bottom-edge behavior remains correct when the top-edge barrier comes from the child rather than the parent.

## Coverage

`TestLayoutIndefinitePercentageMinHeightPreservesBottomStrutAfterFirstChildBFC` builds an auto-height parent with unresolved `min-height: 50%` and `margin-bottom: 7px`. Its first child establishes a BFC using `overflow: hidden`; a separate last child has 10px content height and `margin-bottom: -15px`; the following sibling has `margin-top: 5px`.

The assertions cover:

- the parent's 11px content height;
- the parent's pairwise bottom margin of -8px;
- the following sibling's position after the complete +7/-15/+5 adjoining margin chain, whose strut value is -8px.

The regression is added to the existing `layout_test.go`; no production change or new test file is introduced.

## Validation

- [x] Regression committed.
- [x] Development plan updated.
- [ ] Run Stage 1329–1331 focused tests and adjacent BFC/margin-strut regressions.
- [ ] Run `go test ./... -count=1 -v -timeout 10s` and `go vet ./...`; record actual results.
- CI results are intentionally ignored per project instruction.
