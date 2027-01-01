# Stage 1133 — Nested BFC descendant-margin containment

## Goal

Verify that descendant margins remain contained at each independent formatting-context boundary when BFC roots are nested, while resulting content heights propagate through ancestor flow.

## Changes

- Added `TestLayoutNestedBFCDescendantMarginsStayWithinInnermostContext` to the existing `layout_test.go`.
- Structure: outer `overflow: hidden` BFC > preceding sibling > `display: flow-root` > inner `overflow: hidden` BFC > descendant > following sibling.
- Compare innermost descendant top margins of 15px and 45px.
- Assert the 30px delta changes inner BFC, middle flow-root, outer BFC heights and the positions of following siblings.
- Assert the outer/middle/inner BFC top coordinates and sibling gaps inside the outer context remain stable.
- No production layout code or additional test file was added.

## Validation

```sh
go test . -run '^TestLayoutNestedBFCDescendantMarginsStayWithinInnermostContext$' -count=1 -timeout 10s
go test . -run 'TestLayout(NestedBFC|NestedEmpty|EmptyBlock|BlockFormattingContext|FlowRoot|NestedFlowRoot)' -count=1 -timeout 10s
go test ./... -count=1 -timeout 10s
go vet ./...
```

Execution is pending; no test pass is claimed.

## Scope boundary

This stage verifies descendant margin containment across multiple nested BFC boundaries. It does not implement complete float, inline, table, Flexbox, or Grid layout.
