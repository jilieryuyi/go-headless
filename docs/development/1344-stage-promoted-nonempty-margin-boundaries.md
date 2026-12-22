# Stage 1344 — keep promoted non-empty blocks as empty-sibling margin-strut boundaries

## Goal

Ensure a non-empty block promoted through nested `display: contents` wrappers remains a real margin-collapse boundary between empty siblings. Empty margin struts must collapse with the adjacent margin on each side, but must not pass through the non-empty block's content.

## Coverage

The parent establishes a `flow-root` BFC and receives an empty/non-empty/empty sequence through recursively nested `display: contents` wrappers.

- First empty block bottom margin -12px and middle block top margin +18px produce a 6px gap.
- Middle block has 10px of content, so its top and bottom margin struts cannot join across the block.
- Middle block bottom margin -20px and last empty block top margin +25px produce a separate 5px gap.

The test also verifies that exactly three block layout boxes are promoted and that the outer blocks remain empty.

## Implementation

- Added `TestLayoutParentBFCNonEmptyPromotedBlockSeparatesEmptySiblingStruts` to `layout_test.go`.
- No production code changes and no new test file.
- Updated `DEVELOPMENT_PLAN.md` with Stage 1344.

## Validation

- [ ] Run Stage 1338–1344 focused tests and adjacent display-contents/empty-block margin regressions.
- [ ] Run `go test ./... -count=1 -v -timeout 10s` and `go vet ./...`; record actual local results.
- CI results are intentionally ignored per project instruction.
