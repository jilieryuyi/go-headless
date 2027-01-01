# Stage 1128 — Flow-root external sibling margin collapse

## Goal

Verify that establishing a flow-root contains descendant margins without disabling normal margin collapse between the flow-root box and its adjacent block siblings.

## Changes

- Added a regression to the existing layout_test.go.
- Covered a preceding sibling with a positive bottom margin and a flow-root with a smaller positive top margin.
- Confirmed the flow-root's first child's top margin stays inside the formatting context.
- Covered a negative flow-root bottom margin collapsing with a positive following-sibling top margin.
- Kept all coverage in the existing layout test file.

## Expected geometry

- Previous block: Y=0, height=10.
- Flow-root: Y=40, content height=40.
- First child: Y=70.
- Following sibling: Y=90.

The preceding pair collapses to 30px; the following pair (flow-root bottom -10px and next top 20px) collapses to 10px.

## Validation

```sh
go test . -run '^TestLayoutFlowRootPreservesExternalSiblingMarginCollapse$' -count=1 -timeout 10s
go test . -run 'TestLayout(BlockFormattingContext|FloatAndClearFormattingContext|FlowRoot)' -count=1 -timeout 10s
go test ./... -count=1 -timeout 10s
go vet ./...
```

Execution is pending; no test pass is claimed.

## Scope boundary

This stage validates external sibling margin collapse around flow-root. It does not implement float positioning, inline wrapping, table layout, Flexbox, Grid, or clear placement.
