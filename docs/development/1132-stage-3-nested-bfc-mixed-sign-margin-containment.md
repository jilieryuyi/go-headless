# Stage 1132 — Mixed-sign margins inside a BFC nested in an empty-block ancestor

## Goal

Exercise mixed positive and negative vertical margins when a BFC is nested inside an otherwise empty ordinary block chain. Ensure descendant margins remain inside the BFC while the resulting BFC height participates in ancestor flow.

## Changes

- Added `TestLayoutNestedEmptyAncestorContainsMixedSignedBFCMargins` to the existing `layout_test.go`.
- Structure: preceding sibling > outer block > empty block > `overflow: hidden` BFC > child > following sibling.
- The fixture mixes positive and negative margins on the outer chain, BFC root, descendant, and adjacent siblings.
- Compare child top margins of 10px and 40px. The test expects the 30px delta to change BFC and ancestor content heights and following sibling position, without moving the ancestor/BFC top edges or changing the external gaps immediately before and after the ancestor.
- No production layout code or additional test file was added.

## Validation

```sh
go test . -run '^TestLayoutNestedEmptyAncestorContainsMixedSignedBFCMargins$' -count=1 -timeout 10s
go test . -run 'TestLayout(NestedEmpty|EmptyBlock|BlockFormattingContext|FlowRoot|NestedFlowRoot)' -count=1 -timeout 10s
go test ./... -count=1 -timeout 10s
go vet ./...
```

Execution is pending; no test pass is claimed.

## Scope boundary

This stage is a regression for mixed-sign margin containment across a nested BFC boundary. It does not implement full float, inline, table, Flexbox, or Grid layout.
