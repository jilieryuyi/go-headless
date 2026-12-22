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
- No production code changes and no new test file.
- Updated `DEVELOPMENT_PLAN.md` with Stage 1345.

## Validation

- [ ] Run Stage 1338–1345 focused tests and adjacent inline/display-contents/empty-block margin regressions.
- [ ] Run `go test ./... -count=1 -v -timeout 10s` and `go vet ./...`; record actual local results.
- CI results are intentionally ignored per project instruction.
