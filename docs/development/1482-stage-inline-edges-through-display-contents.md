# Stage 1482 — inline edge boundaries through display: contents

## Goal

Verify that inline content promoted through one or more `display: contents` wrappers participates in first/last in-flow block-child discovery exactly like inline content at the direct child level.

## Changes

- Extended `TestLayoutInFlowBlockChildDiscoveryRespectsInlineEdges` in the existing `layout_test.go`.
- Added nested-contents leading inline, contents-promoted trailing inline, and contents-promoted middle inline before a later block.
- Asserted that leading/trailing promoted inline content blocks the corresponding parent/child margin-adjacency edge, while middle inline content does not hide the later final block.
- No production layout code changed; no new test file created.

## Validation

- [ ] Run `go test ./... -run TestLayoutInFlowBlockChildDiscoveryRespectsInlineEdges -count=1 -v`.
- [ ] Run `go test ./... -count=1 -v -timeout 10s`.
- CI results are intentionally ignored per project instructions.
