# Stage 1310 — CSS Display BFC classification matrix

## Goal

Verify that BFC establishment is classified consistently for legacy display aliases and modern CSS Display multi-keyword forms, independent of the order of outer and inner keywords.

## Regression coverage

Added `TestDisplayEstablishesBlockFormattingContextMultiKeywordForms` to the existing `layout_test.go`.

The table covers:

- Flow-root, inline-block, table, flex, and grid aliases and multi-keyword forms.
- Both `inline flow-root` / `flow-root inline` and equivalent table/flex/grid orderings.
- Three-keyword list-item + flow-root combinations with block and inline outer types.
- Negative forms including plain flow, list-item without flow-root, and ruby.

## Scope

Test-only. No production behavior changed. No new test file.

## Validation

Pending user-local execution. CI is ignored per project instruction.

```bash
go test ./... -run 'TestDisplayEstablishesBlockFormattingContextMultiKeywordForms|TestDocumentLayoutSkipsAllInlineOuterDisplayRoots|TestDocumentLayoutKeepsBlockOuterDisplayRoots|TestLayoutInlineContentSeparatesBlockSiblingMargins|TestLayoutInlineContentBlocksParentEdgeMarginCollapse|TestLayoutNestedBFCInlineBlockAutoHeightWrapperDoesNotResolveGrandchildContentBoxPercentageMinMaxHeight' -count=1 -v
go test ./... -count=1 -v -timeout 10s
go vet ./...
```
