# Stage 1339 — validate three-level empty-block signed margin extrema

## Goal

Extend the Stage 1338 regression beyond a two-level empty descendant chain. The test places the largest positive and most-negative margins on different boxes in two permutations, ensuring the collapsed strut is computed from extrema rather than traversal order or repeated scalar bottom-margin accumulation.

## Coverage

- A parent `display: flow-root` contains three nested empty ordinary blocks.
- Case 1 places the maximum positive margin on the outer block (+30px) and the minimum negative margin on the inner block (-20px), producing a 10px collapsed strut.
- Case 2 places the maximum positive margin on the inner block (+28px) and the minimum negative margin on the middle block (-25px), producing a 3px collapsed strut.
- Both cases assert the parent content height, preserve the parent's own +7px bottom margin, and verify the following sibling starts after that parent margin. The descendant strut must remain inside the parent BFC.

## Implementation

- Added `TestLayoutParentBFCContainsThreeLevelEmptyBlockMarginStrut` to the existing `layout_test.go`.
- No production code changes and no new test file.
- Updated `DEVELOPMENT_PLAN.md` with Stage 1339.

## Validation

- [ ] Run `go test ./... -run '^(TestLayoutParentBFCContainsNestedEmptyBlockSignedMarginStrut|TestLayoutParentBFCContainsThreeLevelEmptyBlockMarginStrut)$' -count=1 -v`.
- [ ] Run adjacent nested-empty/BFC margin-strut regressions, then `go test ./... -count=1 -v -timeout 10s` and `go vet ./...`; record actual local results.
- CI results are intentionally ignored per project instruction.
