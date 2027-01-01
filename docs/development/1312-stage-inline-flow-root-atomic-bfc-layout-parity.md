# Stage 1312 — modern inline flow-root atomic BFC layout parity

## Goal

Verify that modern two-keyword inline flow-root forms are materialized as eligible atomic BFC descendants in the same way as legacy inline-block.

## Regression coverage

Parameterized the existing `TestLayoutNestedBFCInlineBlockAutoHeightWrapperDoesNotResolveGrandchildContentBoxPercentageMinMaxHeight` fixture over:

- `inline-block`
- `inline flow-root`
- `flow-root inline`

All variants run the same nested BFC ancestry and percentage-height isolation assertions. The fixture is shared rather than duplicated.

## Scope

Test-only. No production changes and no new test file.

## Validation

Pending user-local execution. CI is ignored per project instruction.

```bash
go test ./... -run 'TestLayoutNestedBFCInlineBlockAutoHeightWrapperDoesNotResolveGrandchildContentBoxPercentageMinMaxHeight|TestLayoutInlineContentSeparatesBlockSiblingMargins|TestLayoutInlineContentBlocksParentEdgeMarginCollapse|TestDisplayEstablishesBlockFormattingContextMultiKeywordForms|TestDocumentLayoutSkipsAllInlineOuterDisplayRoots|TestDocumentLayoutKeepsBlockOuterDisplayRoots' -count=1 -v
go test ./... -count=1 -v -timeout 10s
go vet ./...
```
