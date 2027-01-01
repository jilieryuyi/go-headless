# Stage 1330 — preserve unresolved percentage min-height bottom struts when top collapse is blocked

## Status

Regression coverage committed on `main`; local validation is pending.

## Purpose

Stage 1329 intentionally narrows the outgoing bottom margin strut to the parent's pairwise-collapsed `MarginBottom` only when the parent's top edge also collapses with its first child. This stage guards the complementary case: a border or padding blocks that top-edge collapse, so the full positive/negative bottom strut must remain available to adjoining margins.

## Coverage

The table-driven test `TestLayoutIndefinitePercentageMinHeightPreservesBottomStrutWhenTopCollapseBlocked` covers:

- a 1px top border;
- 1px top padding.

Both cases use a parent bottom margin of +7px, a last-child bottom margin of -15px, and a following sibling top margin of +5px. The complete adjoining chain is therefore +7/-15/+5 and collapses to -8px. The test also verifies that the parent's content height remains 10px and its exposed pairwise `MarginBottom` is -8px.

The test is kept in `layout_test.go`; no new test file or production change was needed.

## Validation

- [x] Regression coverage committed.
- [x] Development plan updated.
- [ ] Run Stage 1329 and 1330 regressions together.
- [ ] Run adjacent Stage 1325 full-strut regressions, `go test ./... -count=1 -v -timeout 10s`, and `go vet ./...`.
- CI results are intentionally ignored per project instruction.
