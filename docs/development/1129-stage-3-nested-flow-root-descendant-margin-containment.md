# Stage 1129 — Nested flow-root descendant-margin containment

## Goal

Verify that a flow-root nested inside an ordinary block contains its child's top margin, while the resulting content-height change is propagated through the enclosing block to the following sibling.

## Changes

- Added `TestLayoutNestedFlowRootContainsDescendantMargins` to the existing `layout_test.go`.
- Compared otherwise identical documents with child top margins of 20px and 50px.
- Asserted that the child offset inside flow-root equals its own top margin.
- Asserted that the 30px margin difference increases the flow-root height, enclosing block height, and following sibling Y coordinate by exactly 30px.
- Asserted that the enclosing block's top coordinate is unaffected.
- No new test file was added.

## Validation

```sh
go test . -run '^TestLayoutNestedFlowRootContainsDescendantMargins$' -count=1 -timeout 10s
go test . -run 'TestLayout(BlockFormattingContext|FloatAndClearFormattingContext|FlowRoot|NestedFlowRoot)' -count=1 -timeout 10s
go test ./... -count=1 -timeout 10s
go vet ./...
```

Execution is pending; no test pass is claimed.

## Scope boundary

This stage covers nested flow-root margin containment in the existing block-flow subset. It does not implement float positioning, inline wrapping, table layout, Flexbox, Grid, or clear placement.
