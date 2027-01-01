# Stage 1324 — list-item padding contains descendant margin struts

## Goal

Verify that vertical padding on a non-empty list-item prevents its first/last child's margins from escaping through the list-item, while the list-item's own margins still collapse with adjacent BFC siblings.

## Changes

- Add `TestLayoutListItemPaddingContainsDescendantMarginsAcrossAdjacentBFCs` to the existing `layout_test.go`.
- Cover all six block/flow/list-item keyword permutations.
- Use large positive child margins with 1px top/bottom padding to make containment observable.
- Assert the list-item content height is 100px (40px top margin + 10px child content + 50px bottom margin), the child content height is 10px, and the measured gap between adjacent flow-root BFCs is 122px.
- No new test file.

## Correct geometry

Padding prevents descendant margins from collapsing through the parent; it does not exclude them from the parent's auto content height. Therefore the list-item content height is 100px, while the 1px top/bottom padding remains outside that content height. The second BFC starts at Y=132 while the first ends at Y=10, so the measured adjacent-BFC gap is 122px.

## Validation

Stage 1325 changed margin-strut propagation used by this test. Re-run focused and full tests to confirm no regressions. The local failure text `padded list-item height = 100, want 12` does not match the current `main` test source, which asserts 100px; synchronize the local checkout before interpreting that report. CI is ignored per project instruction.

```bash
go test ./... -run 'TestLayoutListItemPaddingContainsDescendantMarginsAcrossAdjacentBFCs|TestLayoutNonEmptyListItemDescendantMarginsCollapseAcrossAdjacentBFCs|TestLayoutNonEmptyListItemMarginsAgainstAdjacentBFCs' -count=1 -v
go test ./... -count=1 -v -timeout 10s
go vet ./...
```
