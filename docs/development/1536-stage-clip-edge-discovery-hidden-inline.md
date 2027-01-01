# Stage 1536 — hidden and whitespace nodes in clip edge discovery

## Goal

Verify that edge discovery for `overflow:clip` ignores `display:none` descendants and whitespace-only text, while non-whitespace inline content blocks only the corresponding outer edge.

## Regression coverage

Added `TestLayoutOverflowClipEdgeDiscoverySkipsHiddenAndWhitespaceButHonorsInline` to the existing `layout_test.go`.

- Hidden siblings before, between, and after two empty block siblings do not alter first/last block selection or signed extrema.
- Whitespace-only text remains transparent.
- Leading inline content makes the first in-flow block edge unavailable but leaves the bottom edge discoverable.
- Trailing inline content makes the last in-flow block edge unavailable but leaves the top edge discoverable.
- Large hidden margins ensure `display:none` margins cannot leak into either edge.

No production code change and no new test file.

## Status

- [x] Regression source added.
- [x] Development plan and roadmap updated.
- [ ] Focused local test passed.
- [ ] Full local test suite passed.
- CI is intentionally ignored.

## Validation

```sh
go test ./... -run '^TestLayoutOverflowClipEdgeDiscoverySkipsHiddenAndWhitespaceButHonorsInline$' -count=1 -v
go test ./... -run '^TestLayoutOverflowClip' -count=1 -v
go test ./... -count=1 -v -timeout 10s
```
