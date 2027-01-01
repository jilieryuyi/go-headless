# Stage 1130 — Empty margin chains around nested flow-root boundaries

## Goal

Exercise the margin-collapse boundary when a flow-root is nested several levels below ordinary blocks that otherwise participate in empty-block margin propagation.

## Changes

- Added `TestLayoutNestedEmptyBlockChainStopsAtFlowRootMarginBoundary` to the existing `layout_test.go`.
- Built an outer block > empty block > empty block > flow-root > child hierarchy.
- Included positive and negative margins across the ordinary ancestor chain and the flow-root boundary.
- Compared descendant top margins of 20px and 50px.
- Verified the flow-root content height, ancestor content heights, and following sibling position change by exactly 30px.
- Verified the outer, intermediate, and flow-root top coordinates do not move when only the descendant margin changes.
- No new test file was added.

## Validation

```sh
go test . -run '^TestLayoutNestedEmptyBlockChainStopsAtFlowRootMarginBoundary$' -count=1 -timeout 10s
go test . -run 'TestLayout(NestedEmpty|EmptyBlock|BlockFormattingContext|FlowRoot|NestedFlowRoot)' -count=1 -timeout 10s
go test ./... -count=1 -timeout 10s
go vet ./...
```

Execution is pending; no test pass is claimed.

## Scope boundary

This stage tests margin-chain containment at a nested flow-root boundary in the current block-flow subset. It does not implement float positioning, inline wrapping, table layout, Flexbox, Grid, or clear placement.
