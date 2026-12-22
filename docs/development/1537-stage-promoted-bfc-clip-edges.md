# Stage 1537 — promoted BFC roots stop adjacent clip edge collapse

## Goal

Verify that BFC roots remain hard margin-collapse boundaries when nested inside wrappers flattened by `display:contents` under an `overflow:clip` ancestor.

## Regression coverage

Added `TestLayoutOverflowClipPromotedBFCStopsOnlyItsAdjacentOuterEdge` to the existing `layout_test.go`.

- A leading `flow-root` prevents its top margin from reaching the clip top edge; a later ordinary empty block still reaches the bottom edge.
- A trailing `flow-root` prevents its bottom margin from reaching the clip bottom edge; the leading ordinary empty block still reaches the top edge.
- An interior `flow-root` remains isolated without preventing the first and last ordinary empty blocks from contributing to their respective outer edges.
- BFC margins use large positive and negative values to detect accidental leakage.

No production code change and no new test file.

## Status

- [x] Regression source added.
- [x] Development plan and roadmap updated.
- [ ] Focused local test passed.
- [ ] Full local test suite passed.
- CI is intentionally ignored.

## Validation

```sh
go test ./... -run '^TestLayoutOverflowClipPromotedBFCStopsOnlyItsAdjacentOuterEdge$' -count=1 -v
go test ./... -run '^TestLayoutOverflowClip' -count=1 -v
go test ./... -count=1 -v -timeout 10s
```
