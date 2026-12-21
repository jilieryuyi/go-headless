# Stage 1134 — Adjacent BFC sibling margin collapse

## Goal

Verify that adjacent BFC roots collapse their own external sibling margins while each root continues to contain its descendants' margins.

## Changes

- Added `TestLayoutAdjacentBFCsCollapseOnlyTheirOwnSiblingMargins` to the existing `layout_test.go`.
- Structure: preceding sibling > `overflow: hidden` BFC > `display: flow-root` BFC > following sibling.
- Both BFC roots have fixed mixed-sign external margins and contain in-flow children with margins.
- Compare the first BFC child's top margin at 10px and 40px.
- Assert the 30px internal height delta propagates to the second BFC and following sibling, without moving the first BFC top edge.
- Assert the external gap between adjacent BFC roots and the second BFC's following sibling gap remain stable.
- No production layout code or additional test file was added.

## Validation

```sh
go test . -run '^TestLayoutAdjacentBFCsCollapseOnlyTheirOwnSiblingMargins$' -count=1 -timeout 10s
go test . -run 'TestLayout(AdjacentSibling|BlockFormattingContext|FlowRoot|NestedFlowRoot|NestedBFC|NestedEmpty|EmptyBlock)' -count=1 -timeout 10s
go test ./... -count=1 -timeout 10s
go vet ./...
```

Execution is pending; no test pass is claimed.

## Scope boundary

This stage verifies sibling margin collapse between adjacent BFC roots separately from each root's contained descendant margins. It does not implement complete float, inline, table, Flexbox, or Grid layout.
