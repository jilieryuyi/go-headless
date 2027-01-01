# Stage 1309 — CSS Display outer-type root filtering matrix

## Goal

Verify that the block-only document entry point filters by the CSS Display outer type, rather than by the inner formatting model or a hard-coded list of legacy display keywords.

## Regression coverage

The existing inline-root test now also checks:

- `inline ruby` and `ruby inline`
- `inline list-item` and `list-item inline`

A positive companion test, `TestDocumentLayoutKeepsBlockOuterDisplayRoots`, verifies that block-outer roots remain eligible for layout, including:

- `block flow-root` and `flow-root block`
- block/flex/grid combinations in both keyword orders

## Scope

Test-only. No production layout behavior changed. All cases remain grouped in `layout_test.go`; no additional test file.

## Validation

Pending user-local execution. CI is ignored per project instruction.

```bash
go test ./... -run 'TestDocumentLayoutSkipsAllInlineOuterDisplayRoots|TestDocumentLayoutKeepsBlockOuterDisplayRoots|TestLayoutInlineContentSeparatesBlockSiblingMargins|TestLayoutInlineContentBlocksParentEdgeMarginCollapse|TestLayoutNestedBFCInlineBlockAutoHeightWrapperDoesNotResolveGrandchildContentBoxPercentageMinMaxHeight' -count=1 -v
go test ./... -count=1 -v -timeout 10s
go vet ./...
```
