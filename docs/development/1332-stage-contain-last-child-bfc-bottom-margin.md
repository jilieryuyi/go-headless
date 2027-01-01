# Stage 1332 — contain last-child BFC bottom margins under indefinite percentage min-height

## Status

Regression coverage committed on `main`; local validation is pending.

## Purpose

Stages 1330–1331 cover cases where a parent's bottom margin can collapse with its last in-flow block child. This stage covers the complementary formatting boundary: when the last child establishes a BFC, its bottom margin must remain contained and must not escape through the parent.

## Coverage

`TestLayoutIndefinitePercentageMinHeightDoesNotCollapseLastChildBFCBottomMargin` covers two BFC mechanisms:

- `overflow: hidden`;
- `display: flow-root`.

Each case uses an auto-height parent with unresolved `min-height: 50%` and `margin-bottom: 7px`. The last child has 10px content height and `margin-bottom: -15px`; the following sibling has `margin-top: 5px`.

The test asserts that the parent content height remains zero after the unresolved percentage minimum is ignored, the parent's exposed bottom margin remains +7px, and the following sibling is positioned using the parent's margin. The child's negative bottom margin must not cross the BFC boundary.

The test is kept in the existing `layout_test.go`; no production code or new test file is introduced.

## Validation

- [x] Regression coverage committed.
- [x] Development plan updated.
- [ ] Run Stage 1329–1332 focused tests and adjacent BFC/margin-strut regressions.
- [ ] Run `go test ./... -count=1 -v -timeout 10s` and `go vet ./...`; record actual results.
- CI results are intentionally ignored per project instruction.
