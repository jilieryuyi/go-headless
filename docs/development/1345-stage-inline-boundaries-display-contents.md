# Stage 1345 — preserve inline formatting boundaries through nested display: contents

## Goal

Verify that non-whitespace inline content promoted through nested `display: contents` wrappers remains a formatting boundary between adjacent empty block margin struts, while whitespace-only text remains transparent.

## Coverage

The test places two empty blocks inside a parent `flow-root`, with their content recursively promoted through `display: contents` wrappers. It checks three cases:

- Non-whitespace text between the empty blocks: each empty block's own top/bottom margins collapse internally (+30px/-12px => 18px; +25px/-20px => 5px), but inline content prevents those two struts from joining, so the gap is 23px.
- An inline element between the empty blocks: the same 23px gap is required.
- Whitespace-only text between the empty blocks: it does not interrupt block adjacency, so the combined extrema (+30px/-20px) produce a 10px gap.

Each case verifies that only the two block elements produce promoted block layout boxes.

## Implementation

- Added `TestLayoutParentBFCInlineContentThroughDisplayContentsSeparatesEmptyStruts` to `layout_test.go`.
- Updated `layoutBlock` to preserve complete empty-subtree margin struts in BFC flow. Adjacent empty blocks combine extrema; inline boundaries keep their strut values separate; whitespace-only text remains transparent.
- Added `shiftLayoutBoxY` so repositioning a promoted empty block also keeps any descendant layout coordinates aligned.
- No new test file; the existing grouped regression remains in `layout_test.go`.
- Updated `DEVELOPMENT_PLAN.md` with Stage 1345.

## Validation

- [ ] Run `TestLayoutParentBFCInlineContentThroughDisplayContentsSeparatesEmptyStruts` and adjacent inline/display-contents/empty-block margin regressions.
- [ ] Run `go test ./... -count=1 -v -timeout 10s` and `go vet ./...`; record actual local results.
- **Current status:** Production implementation committed; validation is pending user-local execution. The GitHub connector cannot run Go commands, so this stage is not marked complete.
- CI results are intentionally ignored per project instruction.
