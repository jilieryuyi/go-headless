# Stage 1549 — childless overflow:clip own through-strut

## Goal

Cover the empty-block boundary case where an `overflow: clip` element has no in-flow descendants. Its own top and bottom margins should remain part of one empty through-strut because `overflow: clip` does not establish a BFC. An ancestor `display: flow-root` must still contain those margins.

## Changes

- Added `TestLayoutOverflowClipWithoutChildrenKeepsOwnThroughStrut` to the existing `layout_test.go`.
- Asserted top edge (+12px, 0), bottom edge (0, -7px), and combined through-strut (+12px, -7px).
- Asserted both ancestor BFC edge struts remain zero.
- No production code changes and no new test file.

## Status

Regression coverage committed in `4cffaf050646525d83defaeac1e8b103c1f6446c`; focused and full local validation pending. CI ignored.

## Validation

```sh
go test ./... -run '^TestLayoutOverflowClipWithoutChildrenKeepsOwnThroughStrut$' -count=1 -v
go test ./... -count=1 -v -timeout 10s
```
