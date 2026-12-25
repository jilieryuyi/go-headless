# Stage 1323 — non-empty list-item descendant margin struts across adjacent BFCs

## Goal

Verify that a non-empty block-level list-item flow box propagates its first/last in-flow child's vertical margins through its own adjoining margin struts, while the neighboring flow-root boxes remain independent formatting contexts.

## Changes

- Add `TestLayoutNonEmptyListItemDescendantMarginsCollapseAcrossAdjacentBFCs` to the existing `layout_test.go`.
- Cover all six keyword permutations of block/flow/list-item display.
- Exercise positive, negative, and mixed-sign margins across the preceding BFC, list-item, its non-empty child, and the following BFC.
- Assert the list-item and child retain their 10px content heights and verify the measured external sibling gap.
- No new test file; no production code change unless the regression exposes a layout defect.

## Validation

The user-local full run exposed 18 failures, which were addressed in Stage 1325. Re-run the focused and full tests to confirm the fix. CI is ignored per project instruction.

```bash
go test ./... -run 'TestLayoutNonEmptyListItemDescendantMarginsCollapseAcrossAdjacentBFCs|TestLayoutNonEmptyListItemMarginsAgainstAdjacentBFCs|TestLayoutEmptyListItemMarginStrutAcrossBFCs' -count=1 -v
go test ./... -count=1 -v -timeout 10s
go vet ./...
```
