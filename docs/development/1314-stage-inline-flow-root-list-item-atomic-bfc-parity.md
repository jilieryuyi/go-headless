# Stage 1314 — inline flow-root list-item atomic BFC parity

## Goal

Keep the layout behavior of inline-level flow-root list-item display forms consistent with the existing inline-block / inline flow-root subset. These forms establish an independent formatting context and should remain atomic when they contain block-flow descendants.

## Changes

- Generalized `isAtomicInlineBlockDisplay` to recognize the valid inline + flow-root + optional list-item token set, accepting either keyword order.
- Extended the existing nested inline atomic BFC percentage-height regression matrix with `inline flow-root list-item` and `list-item inline flow-root`.
- Extended the CSS Display BFC classification matrix with the reversed keyword order.
- Kept coverage in `layout_test.go`; no new test file.

## Validation

Pending user-local execution. CI is ignored per project instruction.

```bash
go test ./... -run 'TestLayoutNestedBFCInlineBlockAutoHeightWrapperDoesNotResolveGrandchildContentBoxPercentageMinMaxHeight|TestDisplayEstablishesBlockFormattingContextMultiKeywordForms' -count=1 -v
go test ./... -count=1 -v -timeout 10s
go vet ./...
```
