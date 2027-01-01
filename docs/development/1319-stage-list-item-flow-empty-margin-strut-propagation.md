# Stage 1319 — list-item flow empty margin-strut propagation

## Goal

Verify that block-outer list-item flow displays (without `flow-root`) participate in ordinary empty-block sibling margin collapse, including signed margin struts.

## Changes

- Added `TestLayoutListItemFlowPreservesEmptySiblingMarginStrut` to `layout_test.go`.
- Covered all six keyword permutations of `block`, `flow`, and `list-item`.
- Each display form is checked with positive, negative, and mixed-sign margins on the preceding sibling, empty list-item, and following sibling.
- Assertions inspect the actual gap between rendered sibling boxes.
- No production code change and no new test file.

## Validation

Pending user-local execution. CI is ignored per project instruction.

```bash
go test ./... -run 'TestLayoutListItemFlowPreservesEmptySiblingMarginStrut|TestLayoutEmptyBlockMarginCollapsingBetweenSiblings|TestLayoutNestedEmptyBlockParentEdgeMarginsJoinSiblingStrut|TestLayoutListItemFlowRootContainsDescendantMargins' -count=1 -v
go test ./... -count=1 -v -timeout 10s
go vet ./...
```
