# Stage 1311 — modern inline flow-root margin boundaries

## Goal

Verify that modern multi-keyword inline flow-root forms preserve the same margin-collapse boundaries as the legacy inline-block alias.

## Regression coverage

Extended the existing `layout_test.go` cases:

- `TestLayoutInlineContentSeparatesBlockSiblingMargins`: adds `inline flow-root` and `flow-root inline` separators.
- `TestLayoutInlineContentBlocksParentEdgeMarginCollapse`: adds leading and trailing `inline flow-root` content.

The cases assert that block sibling margins remain separate and parent/child edge margins do not collapse across inline content.

## Scope

Test-only. No production code change and no new test file.

## Validation

Pending user-local execution. CI is ignored per project instruction.

```bash
go test ./... -run 'TestLayoutInlineContentSeparatesBlockSiblingMargins|TestLayoutInlineContentBlocksParentEdgeMarginCollapse|TestDisplayEstablishesBlockFormattingContextMultiKeywordForms|TestDocumentLayoutSkipsAllInlineOuterDisplayRoots|TestDocumentLayoutKeepsBlockOuterDisplayRoots|TestLayoutNestedBFCInlineBlockAutoHeightWrapperDoesNotResolveGrandchildContentBoxPercentageMinMaxHeight' -count=1 -v
go test ./... -count=1 -v -timeout 10s
go vet ./...
```
