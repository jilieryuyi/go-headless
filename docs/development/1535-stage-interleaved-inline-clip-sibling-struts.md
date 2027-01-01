# Stage 1535 — interleaved inline content and multiple empty clip siblings

## Goal

Check that `overflow:clip` handles multiple empty block siblings correctly when inline content appears between them after nested `display:contents` flattening. The outer top and bottom edge collectors must select only the first and last block margins; the middle sibling chain must not be merged into a single through-strut.

## Regression coverage

Added `TestLayoutOverflowClipInterleavedInlineKeepsSiblingAndOuterStrutsSeparate` to the existing `layout_test.go`.

- Inline element between two empty block siblings, promoted through a contents wrapper.
- Whitespace-only separator as a transparency control.
- Explicitly verifies distinct first/last in-flow block nodes.
- Expected top edge: (+30, 0).
- Expected bottom edge: (+9, -20).
- Expected combined external extrema: (+30, -20).

No production code change or new test file.

## Status

- [x] Regression source added.
- [x] Development plan and roadmap updated.
- [ ] Focused local test passed.
- [ ] Full local test suite passed.
- CI is intentionally ignored.

## Validation

```sh
go test ./... -run '^TestLayoutOverflowClipInterleavedInlineKeepsSiblingAndOuterStrutsSeparate$' -count=1 -v
go test ./... -run '^TestLayoutOverflowClip' -count=1 -v
go test ./... -count=1 -v -timeout 10s
```
