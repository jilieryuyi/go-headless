# Stage 1322 — non-empty list-item margins against adjacent BFCs

## Goal

Check that a non-empty block-level list-item flow box participates in sibling margin collapse at both adjacent BFC boundaries, while retaining its own content height.

## Changes

- Added `TestLayoutNonEmptyListItemMarginsAgainstAdjacentBFCs` to `layout_test.go`.
- Places a 10px non-empty list-item between two `flow-root` BFC siblings.
- Covers all six keyword permutations of `block`, `flow`, and `list-item`.
- Exercises positive, negative, and mixed-sign top/bottom margin pairs.
- Asserts the actual distance between the BFC siblings, including the list-item's content height and the two collapsed margin pairs.
- No production code change and no new test file.

## Validation

Pending user-local execution. CI is ignored per project instruction.

```bash
go test ./... -run 'TestLayoutNonEmptyListItemMarginsAgainstAdjacentBFCs|TestLayoutEmptyListItemMarginStrutAcrossBFCs|TestLayoutSignedMarginsCollapseAcrossMultipleEmptyBlocksBetweenBFCs|TestLayoutListItemFlowPreservesEmptySiblingMarginStrut' -count=1 -v
go test ./... -count=1 -v -timeout 10s
go vet ./...
```
