# Stage 1306 — inline-block line-boundary and atomic geometry separation

## Regression

Admitting every inline-block as a block-flow child caused text-only inline-blocks to appear as extra children in the block layout tree. It also made first/last in-flow block-child discovery treat inline-block as a block child, incorrectly changing parent-edge margin-collapse behavior.

## Design distinction

Inline-block has two separate roles in this partial layout engine:

- It is always inline-level content for line-boundary and margin-collapse decisions.
- Its atomic box is materialized only when it contains block-flow descendants that this engine can lay out.

## Implementation

- Add `shouldLayoutAtomicInlineBlock(node, display, rules)` to detect representable block-flow descendants.
- Use it at root traversal, child traversal, and the `layoutBlock` display guard.
- Keep every inline-level display out of first/last in-flow block-child discovery.
- Reuse existing tests in `layout_test.go`; no new test file.

## Validation

- [ ] Run `go test ./... -run 'TestLayoutInlineContentSeparatesBlockSiblingMargins|TestLayoutInlineContentBlocksParentEdgeMarginCollapse|TestLayoutNestedBFCInlineBlockAutoHeightWrapperDoesNotResolveGrandchildContentBoxPercentageMinMaxHeight' -count=1 -v`.
- [ ] Run `go test ./... -count=1 -v -timeout 10s`.
- [ ] Run `go vet ./...`.
- CI results intentionally ignored.
