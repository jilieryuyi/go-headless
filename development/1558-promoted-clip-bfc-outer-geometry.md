# Stage 1558 — promoted clip BFC descendant margins preserve outer geometry

## Goal

Complement the edge-strut tests with a geometry-level differential regression. Changing only the margins of a descendant inside a promoted `display:flow-root` must not move the BFC itself, its `overflow:clip`/ordinary ancestors, or outer siblings.

## Changes

- Added `TestLayoutPromotedClipBFCDescendantMarginsDoNotMoveOuterSiblings` to the existing `layout_test.go`.
- Builds a fixed-height chain: ordinary outer/middle blocks, `overflow:clip`, and a promoted `flow-root` through `display:contents`.
- Runs the same layout with inner descendant margins changed from +20px/-15px to +80px/-70px.
- Compares Y coordinates and content heights of the preceding sibling, all ancestors, the promoted BFC, and following sibling.
- Asserts fixed 10px flow-root, 40px clip, and 60px outer heights remain unchanged.
- No production change and no new test file.

## Status

Regression test committed directly to `main` in `3394cd95c030c90ef89d6fdc13787f107c3a1fdf`. Focused and full local validation pending. CI ignored.

## Validation

```sh
go test ./... -run '^TestLayoutPromotedClipBFCDescendantMarginsDoNotMoveOuterSiblings$' -count=1 -v
go test ./... -count=1 -v -timeout 10s
```
