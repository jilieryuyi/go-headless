# Stage 1326 — correct padded list-item margin containment geometry expectations

## Failure and root cause

The user-local run reported failures in Stage 1324's padded list-item regression. The test expected the list-item content height to be 12px, which incorrectly excluded the child's vertical margins.

Padding prevents the first/last child margins from collapsing through the parent; it does not remove those margins from the parent's auto content height. With a 40px child top margin, 10px child content height, and 50px child bottom margin, the parent's content height is 100px. The 1px top/bottom padding sits outside that content height. The second BFC starts at Y=132 while the first ends at Y=10, so the measured adjacent-BFC gap is 122px.

## Changes

- Correct the list-item content-height assertion from 12px to 100px.
- Correct the external adjacent-BFC gap assertion from 32px to 122px.
- Keep the regression in the existing layout_test.go. No production layout code changed and no new test file was added.

## Validation

Focused Stage 1323–1324 tests, the full user-local test suite, and vet are pending. CI is ignored per project instruction.

```bash
go test ./... -run 'TestLayoutListItemPaddingContainsDescendantMarginsAcrossAdjacentBFCs|TestLayoutNonEmptyListItemDescendantMarginsCollapseAcrossAdjacentBFCs|TestLayoutNonEmptyListItemMarginsAgainstAdjacentBFCs' -count=1 -v
go test ./... -count=1 -v -timeout 10s
go vet ./...
```
