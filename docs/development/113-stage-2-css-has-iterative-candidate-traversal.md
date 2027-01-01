# Stage 113 — Make `:has()` candidate traversal iterative

## Goal

Keep candidate traversal predictable on deeply nested DOM trees and avoid descending through non-element nodes that cannot contain element descendants.

## Plan

1. Replace recursive candidate-subtree traversal with an explicit depth-first stack.
2. Preserve document order by pushing element children in reverse sibling order.
3. Skip text and comment nodes while retaining traversal of all element descendants.
4. Add a deep-tree regression test with interleaved text and comment nodes in root `css_test.go`.

## Changes

- Updated the candidate subtree visitor in `matchesCSSHas` to use an explicit stack rather than recursive calls.
- The visitor now queues only element children; text and comment nodes are ignored as candidate nodes and traversal branches.
- Added `TestCSSHasIterativeTraversalHandlesDeepElementTrees`, which builds a 12,000-level element chain with text/comment separators and verifies the terminal candidate is found.

## Verification

- Iterative traversal implementation commit: `b028ed87589829ab811a0a8171e42cba3eeebcad`.
- Deep-tree regression-test commit: `6526900f7c77a060188f013f716cfd33d21a4e46`.
- Ubuntu and Windows: `CGO_ENABLED=0 go test ./...` and `CGO_ENABLED=0 go vet ./...` passed on the deep-tree test commit (Run 50214592835).
- macOS: queued; full three-platform verification remains pending.

## Constraints

- Candidate visitation remains depth-first and in document order.
- Text and comment nodes are not CSS element candidates and cannot contain element descendants.
- CSS regression tests remain consolidated in root `css_test.go`.
