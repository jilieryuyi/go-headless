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
- In a BFC, the layout loop now retains the previous promoted block and inline-boundary state. When two consecutive promoted blocks are empty, it computes their visible content-edge offset from the complete empty-subtree margin struts.
- Across non-whitespace inline content, the two independently collapsed strut values are added (18px + 5px = 23px). Across whitespace-only content, the extrema are combined (+30px/-20px = 10px).
- The generic flow cursor and parent content-height accounting are intentionally unchanged; only the current empty subtree's geometry is shifted.
- Reuses the grouped regression in `layout_test.go`; no new test file.

## Validation

- [ ] Run `TestLayoutParentBFCInlineContentThroughDisplayContentsSeparatesEmptyStruts` and adjacent inline/display-contents/empty-block margin regressions.
- [ ] Run `go test ./... -count=1 -v -timeout 10s` and `go vet ./...`; record actual local results.
- **Current status:** Narrow content-edge correction committed in `d49fd0b6e56ba4bd057e055dc8925d19fa21f8de`; focused and full local validation pending. Do not mark complete until user-local test output confirms the three regressions and adjacent stages pass.
- CI results are intentionally ignored per project instruction.
