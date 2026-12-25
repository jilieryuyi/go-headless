# Stage 1484 — whitespace and empty contents wrappers at flow edges

## Goal

Verify that whitespace-only text and empty `display: contents` wrappers do not falsely prevent parent/child margin adjacency.

## Changes

- Extended `TestLayoutInFlowBlockChildDiscoveryRespectsInlineEdges` in the existing `layout_test.go`.
- Added leading whitespace promoted through contents, trailing whitespace promoted through nested contents, and empty contents wrappers around edge blocks.
- No production layout code changed; no new test file created.

## Validation

- [ ] Run `go test ./... -run TestLayoutInFlowBlockChildDiscoveryRespectsInlineEdges -count=1 -v`.
- [ ] Run `go test ./... -count=1 -v -timeout 10s`.
- CI results are intentionally ignored per project instructions.
