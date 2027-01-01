# Stage 1471 — Preserve resolved authored bottom margin

## Context

Stage 1470 restored missing signed extrema by resolving the current node's computed `margin-bottom` during edge reconstruction. That used `box.Content.Width` as the percentage reference, but CSS vertical percentage margins resolve against the containing block's inline size, not the element's own content width.

## Change

- Add private `LayoutBox.authoredBottomMargin`.
- Capture it in `layoutBlock` from the same `availableWidth` used to initialize `MarginBottom`.
- Use the stored resolved value when reconstructing the empty descendant bottom-edge strut.
- Preserve the accumulated strut, recursive descendant walk, and BFC boundary.

This removes a second, potentially incorrect percentage resolution and keeps the authored margin stable when `MarginBottom` is later rewritten by collapse.

## Progress

- [x] Preserve the resolved authored margin on each layout box.
- [x] Use the preserved value in bottom-edge reconstruction.
- [x] Update roadmap and bugfix tracker.
- [ ] Run focused regression: `go test ./... -run '^TestLayoutParentBFCContainsNestedEmptyBlockSignedMarginStrut$' -count=1 -v`.
- [ ] Run full suite: `go test ./... -count=1 -v -timeout 10s`.

## Commit

`9caae3fb0a698795679247974d7e8883cd61eaa3`

CI results are intentionally ignored. Local validation remains pending.
