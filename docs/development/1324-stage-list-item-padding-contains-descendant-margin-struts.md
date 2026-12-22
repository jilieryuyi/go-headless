# Stage 1324 — list-item padding contains descendant margin struts

## Goal

Verify that vertical padding on a non-empty list-item prevents its first/last child's margins from escaping through the list-item, while the list-item's own margins still collapse with adjacent BFC siblings.

## Changes

- Add `TestLayoutListItemPaddingContainsDescendantMarginsAcrossAdjacentBFCs` to the existing `layout_test.go`.
- Cover all six block/flow/list-item keyword permutations.
- Use large positive child margins with 1px top/bottom padding to make containment observable.
- Assert the padded list-item height, child content height, and external gap between adjacent flow-root BFCs is 132px.
- No new test file.

## Validation

Stage 1325 changed margin-strut propagation used by this test. Re-run focused and full tests to confirm no regressions. CI is ignored per project instruction.

```bash
go test ./... -run 'TestLayoutListItemPaddingContainsDescendantMarginsAcrossAdjacentBFCs|TestLayoutNonEmptyListItemDescendantMarginsCollapseAcrossAdjacentBFCs|TestLayoutNonEmptyListItemMarginsAgainstAdjacentBFCs' -count=1 -v
go test ./... -count=1 -v -timeout 10s
go vet ./...
```
