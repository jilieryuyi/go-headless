# Stage 1316 — list-item display classifier consistency

## Goal

Prevent drift between the three layout decisions that consume CSS Display list-item forms: inline outer-boundary classification, BFC establishment, and atomic inline BFC layout eligibility.

## Changes

- Added `TestDisplayListItemClassificationConsistency` as a table-driven cross-classifier matrix.
- Verified inline list-item flow forms remain inline boundaries but do not establish a BFC or qualify as atomic inline BFC boxes.
- Verified inline list-item flow-root forms are inline boundaries, establish a BFC, and qualify for atomic inline layout.
- Verified block-outer list-item flow-root forms establish a BFC without being misclassified as inline or atomic inline boxes.
- Kept tests in `layout_test.go`; no production change and no new test file.

## Validation

Pending user-local execution. CI is ignored per project instruction.

```bash
go test ./... -run 'TestDisplayListItemClassificationConsistency|TestIsAtomicInlineBlockDisplay|TestIsInlineLevelDisplay|TestInlineOuterDisplayEstablishesBlockFormattingContext|TestDisplayEstablishesBlockFormattingContextMultiKeywordForms|TestLayoutNestedBFCInlineBlockAutoHeightWrapperDoesNotResolveGrandchildContentBoxPercentageMinMaxHeight' -count=1 -v
go test ./... -count=1 -v -timeout 10s
go vet ./...
```
