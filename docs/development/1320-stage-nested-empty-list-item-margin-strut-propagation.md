# Stage 1320 — nested empty list-item ancestor margin-strut propagation

## Goal

Verify that a non-flow-root list-item participates in vertical margin collapse through an empty ancestor block, rather than prematurely terminating the ancestor margin strut.

## Changes

- Added `TestLayoutNestedEmptyListItemFlowJoinsAncestorMarginStrut` to `layout_test.go`.
- Covered all six keyword permutations of `block`, `flow`, and `list-item`.
- Exercised positive, negative, and mixed-sign margins across the preceding sibling, outer empty block, nested empty list-item, and following sibling.
- Asserted the actual external sibling gap and confirmed both nested boxes remain empty.
- No production code change and no new test file.

## Validation

Pending user-local execution. CI is ignored per project instruction.

```bash
go test ./... -run 'TestLayoutNestedEmptyListItemFlowJoinsAncestorMarginStrut|TestLayoutListItemFlowPreservesEmptySiblingMarginStrut|TestLayoutEmptyBlockMarginCollapsingBetweenSiblings|TestLayoutNestedEmptyBlockParentEdgeMarginsJoinSiblingStrut' -count=1 -v
go test ./... -count=1 -v -timeout 10s
go vet ./...
```
