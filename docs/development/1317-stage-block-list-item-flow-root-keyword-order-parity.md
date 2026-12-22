# Stage 1317 — block list-item flow-root keyword-order parity

## Goal

Ensure that all valid keyword orders for a block-outer list-item flow-root display establish the same BFC boundary in actual block layout.

## Changes

- Expanded `TestLayoutBlockFormattingContextPreventsParentChildMarginCollapse` to cover all six permutations of `block`, `flow-root`, and `list-item`.
- This existing fixture checks that the parent's top margin does not collapse with its first in-flow child's top margin when the display establishes a BFC.
- Expanded `TestDisplayListItemClassificationConsistency` to include the two previously missing permutations.
- Kept tests in `layout_test.go`; no production change and no new test file.

## Validation

Pending user-local execution. CI is ignored per project instruction.

```bash
go test ./... -run 'TestLayoutBlockFormattingContextPreventsParentChildMarginCollapse|TestDisplayListItemClassificationConsistency|TestIsAtomicInlineBlockDisplay|TestIsInlineLevelDisplay|TestDisplayEstablishesBlockFormattingContextMultiKeywordForms' -count=1 -v
go test ./... -count=1 -v -timeout 10s
go vet ./...
```
