# Stage 1315 — inline flow-root list-item keyword permutation parity

## Goal

Ensure every accepted keyword order for the inline-level flow-root list-item display form is treated consistently by atomic inline layout and BFC classification.

## Changes

- Expanded the existing nested inline BFC percentage-height regression to all six permutations of `inline`, `flow-root`, and `list-item`.
- Expanded the BFC classification matrix to the same six permutations.
- Added direct positive and negative table-driven cases for `isAtomicInlineBlockDisplay`, including duplicate and incompatible tokens.
- Existing `isInlineLevelDisplay` tests already cover the six permutations and remain grouped in `layout_test.go`.
- No production change and no new test file.

## Validation

Pending user-local execution. CI is ignored per project instruction.

```bash
go test ./... -run 'TestIsAtomicInlineBlockDisplay|TestIsInlineLevelDisplay|TestInlineOuterDisplayEstablishesBlockFormattingContext|TestDisplayEstablishesBlockFormattingContextMultiKeywordForms|TestLayoutNestedBFCInlineBlockAutoHeightWrapperDoesNotResolveGrandchildContentBoxPercentageMinMaxHeight' -count=1 -v
go test ./... -count=1 -v -timeout 10s
go vet ./...
```
