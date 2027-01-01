# Stage 1344 — keep promoted non-empty blocks as empty-sibling margin-strut boundaries

## Goal

Ensure a non-empty block promoted through nested `display: contents` wrappers remains a real margin-collapse boundary between empty siblings. Empty margin struts must collapse with the adjacent margin on each side, but must not pass through the non-empty block's content.

## Coverage

The parent establishes a `flow-root` BFC and receives an empty/non-empty/empty sequence through recursively nested `display: contents` wrappers.

- The first empty block's top +30px and bottom -12px margins collapse through to the middle block's top +18px margin. The resulting adjoining strut is +30px/-12px (=18px) from the parent's flow origin. The empty block's own `Content.Y` already includes its +30px top margin, so the measured offset from that content edge to the middle block is -12px.
- Middle block has 10px of content, so its top and bottom margin struts cannot join across the block.
- Middle block bottom margin -20px and last empty block top margin +25px produce a separate 5px gap.

The test also verifies that exactly three block layout boxes are promoted and that the outer blocks remain empty.

## Failure analysis and correction

The initial assertion expected a 6px content-edge gap, but that incorrectly ignored the first empty block's +30px top margin, which is already reflected in its `Content.Y`. The actual -12px content-edge offset is consistent with the collapsed +30px/-12px strut from the parent's flow origin. The middle-to-last 5px gap remains the independent check that the non-empty block stops the strut from crossing its content.

## Implementation

- Added `TestLayoutParentBFCNonEmptyPromotedBlockSeparatesEmptySiblingStruts` to `layout_test.go`.
- No production code changes and no new test file.
- Updated `DEVELOPMENT_PLAN.md` with Stage 1344.

## Validation

- [ ] Run Stage 1338–1344 focused tests and adjacent display-contents/empty-block margin regressions.
- [ ] Run `go test ./... -count=1 -v -timeout 10s` and `go vet ./...`; record actual local results.
- CI results are intentionally ignored per project instruction.
