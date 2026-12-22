# Stage 1372 — geometry for explicitly sized empty inline flow-root boxes

## Goal

Retain atomic inline geometry for an empty modern inline flow-root when CSS supplies an explicit width or height. An empty atomic box still establishes an inline-level boundary and must keep adjacent block margins separate.

## Implementation

- Updated `shouldLayoutAtomicInlineBlock` in `layout.go`.
- Continue promoting atomic inline flow-root boxes with block-flow descendants.
- Also promote an empty atomic inline flow-root when it has an explicit length width or height.
- Deliberately do not promote text/inline-only content: inline formatting is outside the current block-flow subset.
- No new test file.

## Regression coverage

Added `TestLayoutExplicitlySizedEmptyInlineFlowRootRetainsGeometry` to the existing `layout_test.go`:
- Both accepted two-keyword forms: `inline flow-root` and `flow-root inline`.
- Direct placement and promotion through two nested `display: contents` wrappers.
- Confirms a childless explicitly sized box remains in the layout tree under both `content-box` and `border-box` sizing.
- Covers 3px padding and 2px borders on every side, verifying the resulting content dimensions (24px × 16px for `content-box`; 14px × 6px for `border-box`).
- Measures sibling separation at the outer border edges: 30px leading and 40px trailing.
- Runs both accepted display keyword orders directly and through two nested `display: contents` wrappers.

## Validation

- [ ] Run `go test ./... -run '^TestLayoutExplicitlySizedEmptyInlineFlowRootRetainsGeometry$' -count=1 -v`.
- [ ] Run adjacent inline flow-root, inline-block, and display-contents layout regressions.
- [ ] Run `go test ./... -count=1 -v -timeout 10s` and `go vet ./...`; record actual local results.
- **Current status:** Implementation and expanded regression matrix committed; local execution pending. Do not mark validated until user-local output confirms the results.
- CI results are intentionally ignored per project instruction.
