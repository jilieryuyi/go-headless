# Stage 1321 — empty list-item margin struts across BFC boundaries

## Goal

Verify that empty block-level list-item flow boxes participate in ordinary vertical margin collapse between adjacent block formatting contexts, including signed margin chains.

## Changes

- Added `TestLayoutEmptyListItemMarginStrutAcrossBFCs` to `layout_test.go`.
- Places two empty list-item flow boxes between an `overflow: hidden` BFC and a `flow-root` BFC.
- Covers all six keyword permutations of `block`, `flow`, and `list-item`.
- Exercises positive, negative, and mixed-sign margins and checks the actual gap between the BFC siblings.
- Confirms both intervening list-item boxes remain empty.
- No production code change and no new test file.

## Validation

Pending user-local execution. CI is ignored per project instruction.

```bash
go test ./... -run 'TestLayoutEmptyListItemMarginStrutAcrossBFCs|TestLayoutSignedMarginsCollapseAcrossMultipleEmptyBlocksBetweenBFCs|TestLayoutEmptyBlockPaddingStopsMarginCollapseBetweenBFCs|TestLayoutListItemFlowPreservesEmptySiblingMarginStrut' -count=1 -v
go test ./... -count=1 -v -timeout 10s
go vet ./...
```
