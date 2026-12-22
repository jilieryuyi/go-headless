# Stage 1483 — text-node boundaries through display: contents

## Goal

Confirm that non-whitespace text descendants promoted by `display: contents` are treated as inline formatting content when discovering the first and last in-flow block children.

## Changes

- Extended `TestLayoutInFlowBlockChildDiscoveryRespectsInlineEdges` in the existing `layout_test.go`.
- Added leading, trailing, and middle text-node cases inside `display: contents`.
- Leading/trailing text blocks the corresponding parent-edge margin adjacency; middle text does not hide a later final block.
- No production layout code changed; no new test file.

## Validation

- [ ] Run `go test ./... -run TestLayoutInFlowBlockChildDiscoveryRespectsInlineEdges -count=1 -v`.
- [ ] Run `go test ./... -count=1 -v -timeout 10s`.
- CI results are intentionally ignored per project instructions.
