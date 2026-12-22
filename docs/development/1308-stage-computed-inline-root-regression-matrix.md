# Stage 1308 — computed inline outer root regression matrix

## Purpose

Keep the document-level layout entry point block-only for both legacy and modern CSS Display syntax.

## Change

Extended the existing `TestDocumentLayoutSkipsAllInlineOuterDisplayRoots` cases with:

- `inline flow-root`
- `flow-root inline`

Both forms have an inline outer display type and must produce no document root LayoutBox in this block-only layout subset.

## Scope

- Regression tests only; production layout behavior is unchanged.
- Existing `layout_test.go` is reused.
- No additional test file.

## Validation

Pending user-local execution. CI is ignored per project instruction.

```bash
go test ./... -run 'TestDocumentLayoutSkipsAllInlineOuterDisplayRoots|TestLayoutInlineContentSeparatesBlockSiblingMargins|TestLayoutInlineContentBlocksParentEdgeMarginCollapse|TestLayoutNestedBFCInlineBlockAutoHeightWrapperDoesNotResolveGrandchildContentBoxPercentageMinMaxHeight' -count=1 -v
go test ./... -count=1 -v -timeout 10s
go vet ./...
```
