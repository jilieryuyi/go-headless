# Stage 1190 — Inline content at parent block-flow edges

## Goal

Make parent/child vertical margin-collapse boundaries sensitive to the position of inline content rather than treating any inline content anywhere as a barrier.

## Findings

- Inline text or an inline-level child before the final in-flow block child prevents first-child top-margin collapse, but does not prevent the final block child's bottom margin from collapsing with the parent.
- Inline content after the final in-flow block child prevents last-child bottom-margin collapse.
- Whitespace-only text and `display:none` children remain transparent.
- The previous `lastInFlowBlockChild` implementation returned nil as soon as it encountered any non-whitespace inline content, incorrectly suppressing bottom collapse even when that content preceded the final block.

## Changes

- Updated `lastInFlowBlockChild` to track inline barriers after the most recent in-flow block child. A later block resets the barrier; a barrier still pending at the end prevents bottom collapse.
- Added `TestLayoutInlineContentBlocksParentEdgeMarginCollapse` to the existing `layout_test.go`.
- Kept all cases in the existing layout test module; no new test file.

## Progress

- [x] Identify the positional inline-content boundary defect.
- [x] Fix final-block discovery and bottom-edge barrier handling.
- [x] Add grouped leading/trailing text and inline-element cases, plus whitespace and `display:none` controls.
- [x] Update `DEVELOPMENT_PLAN.md` and `bugfix.md`.
- [ ] Run the focused regression and adjacent margin-collapse tests with a 10-second timeout.
- [ ] Run `go test ./... -count=1 -v -timeout 10s` and record the actual local result.

## Verification status

Source, regression, and documentation changes are committed directly to `main`. Tests have not been executed in this environment. GitHub Actions/CI status is intentionally ignored.
