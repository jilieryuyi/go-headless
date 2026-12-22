# Stage 1470 — Restore authored bottom margin extrema

## Context

The user's rerun after Stage 1469 reproduced all three nested empty-block BFC bottom-edge failures unchanged. The prior fix treated `box.bottomMarginStrut` as a complete record of the current box's own authored margin. That assumption was not valid after ancestor edge-collapse normalization.

## Change

`emptyBlockBottomMarginStrut` now unions the current node's computed-style `margin-bottom` into the accumulated `bottomMarginStrut`. This restores the current box's own authored signed margin even when the accumulator was normalized. The recursive descendant walk and BFC boundary remain unchanged.

Percentage margins are resolved using `box.Content.Width` as the available-width approximation in this layout representation; this should be revisited if a regression demonstrates a containing-block width distinction.

## Progress

- [x] Reproduced diagnosis from the unchanged three expected/actual extrema.
- [x] Update implementation directly on `main`.
- [x] Update roadmap and bugfix tracker.
- [ ] Run focused test: `go test ./... -run '^TestLayoutParentBFCContainsNestedEmptyBlockSignedMarginStrut$' -count=1 -v`.
- [ ] Run full suite: `go test ./... -count=1 -v -timeout 10s`.

## Commit

`d74e9f5d309b8a1d454be675bf64adb9e9deda65`

CI results are intentionally ignored. Local validation remains pending.
