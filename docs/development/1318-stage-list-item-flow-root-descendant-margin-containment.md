# Stage 1318 — list-item flow-root descendant margin containment

## Goal

Exercise the block-outer list-item flow-root forms in real layout, not only in display-classifier and BFC predicate tests.

## Changes

- Added `TestLayoutListItemFlowRootContainsDescendantMargins` to `layout_test.go`.
- Covered all six permutations of `block`, `flow-root`, and `list-item`.
- Asserted that the parent's top margin remains external, the first child's top margin is contained by the BFC, the parent's used height includes that margin, and the following sibling retains the expected external margin flow.
- No production code change and no new test file.

## Validation

Pending user-local execution. CI is ignored per project instruction.

```bash
go test ./... -run 'TestLayoutListItemFlowRootContainsDescendantMargins|TestLayoutBlockFormattingContextPreventsParentChildMarginCollapse|TestLayoutNestedBFCDescendantMarginsStayWithinInnermostContext|TestDisplayListItemClassificationConsistency' -count=1 -v
go test ./... -count=1 -v -timeout 10s
go vet ./...
```
