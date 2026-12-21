# Stage 1127 — Flow-root child-margin containment regression

## Goal

Verify the existing block-flow implementation respects the child-margin containment boundary created by display: flow-root.

## Changes

- Added an integration regression to the existing layout_test.go.
- Asserted the first child's top margin remains inside the flow-root content box.
- Asserted that contained margin contributes to the parent's content height.
- Asserted the next in-flow sibling starts after the flow-root box and its adjoining top margin.
- Reused the existing layout test file; no new test file was added.

## Validation

Focused command:

```sh
go test . -run '^TestLayoutFlowRootContainsChildMarginsAndPreservesSiblingFlow$' -count=1 -timeout 10s
```

Related BFC and margin-collapse coverage:

```sh
go test . -run 'TestLayout(BlockFormattingContext|FloatAndClearFormattingContext|FlowRoot)' -count=1 -timeout 10s
```

Full package validation:

```sh
go test ./... -count=1 -timeout 10s
go vet ./...
```

Execution is pending; no test pass is claimed.

## Scope boundary

This stage verifies flow-root margin containment only. It does not implement float positioning, inline text wrapping, table layout, Flexbox, Grid, or clear placement.
