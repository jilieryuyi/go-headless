# Stage 1131 — Flow-root descendant struts remain isolated from sibling margins

## Goal

Verify that a flow-root's own margins participate in adjacent sibling margin collapse while descendant margins remain contained by the flow-root and affect its content height.

## Changes

- Added `TestLayoutFlowRootSiblingMarginsStayExternalToDescendantStrut` to the existing `layout_test.go`.
- Used a preceding sibling with a 30px bottom margin, a flow-root with 20px top and -10px bottom margins, and a following sibling with a 15px top margin.
- Compared child top margins of 20px and 50px.
- Verified the external preceding and following sibling gaps remain 30px and 5px in both cases.
- Verified the flow-root height and following sibling Y coordinate change by exactly 30px, while the child offset inside the root reflects its own margin.
- No new test file was added.

## Validation

```sh
go test . -run '^TestLayoutFlowRootSiblingMarginsStayExternalToDescendantStrut$' -count=1 -timeout 10s
go test . -run 'TestLayout(FlowRoot|NestedFlowRoot|NestedEmpty|EmptyBlock|BlockFormattingContext)' -count=1 -timeout 10s
go test ./... -count=1 -timeout 10s
go vet ./...
```

Execution is pending; no test pass is claimed.

## Scope boundary

This stage verifies the separation between a BFC root's external sibling margins and internally contained descendant margins. It does not implement full float, inline, table, Flexbox, or Grid layout.
