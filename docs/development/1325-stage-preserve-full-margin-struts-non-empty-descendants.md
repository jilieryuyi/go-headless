# Stage 1325 — preserve full margin struts across non-empty block descendants

## Failure and root cause

The user-local full test run reported 18 failures in Stage 1323. Pairwise parent/child margin collapse reduced a chain to one scalar before it was combined with the adjacent sibling's margin. This loses the independent positive and negative extrema; vertical margin collapse across an adjoining chain is not associative when represented as repeated pairwise scalar collapses.

## Changes

- Add blockTopMarginStrut to preserve the full first-child margin chain through non-BFC ancestors.
- Position block siblings by combining the previous bottom strut with the next box's complete top strut.
- Preserve the complete bottom margin strut of non-empty boxes when advancing block flow, including the last in-flow descendant when bottom-edge collapse is permitted.
- Exclude the complete descendant bottom strut—not only its pairwise scalar—from the parent's content-height calculation.
- Keep the existing layout_test.go Stage 1323 test as the regression oracle; no new test file.

## Validation

Implementation committed. Focused and full user-local tests plus vet are pending. CI is ignored per project instruction.

```bash
go test ./... -run 'TestLayoutNonEmptyListItemDescendantMarginsCollapseAcrossAdjacentBFCs|TestLayoutNonEmptyListItemMarginsAgainstAdjacentBFCs|TestLayoutListItemPaddingContainsDescendantMarginsAcrossAdjacentBFCs' -count=1 -v
go test ./... -count=1 -v -timeout 10s
go vet ./...
```
