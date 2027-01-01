# Stage 1552 — hidden-node transparency in promoted clip sibling geometry

## Goal

Verify that hidden nodes inside nested `display:contents` wrappers do not alter the actual layout geometry or margin collapse between a preceding block, a promoted `overflow:clip` box, and a following block.

## Changes

- Added `TestLayoutPromotedOverflowClipSiblingGeometryIgnoresHiddenContents` to the existing `layout_test.go`.
- Covered hidden nodes between the first block and clip, and between clip and last block, with extreme authored margins (+900px/-800px).
- Verified flattened child count and each source-node/LayoutBox association.
- Verified sibling gaps: (+17px/-12px) collapses to 5px; (+25px/-19px) collapses to 6px.
- Verified parent BFC content height remains 41px.
- No production changes and no new test file.

## Status

Regression test committed in `15d08ec6ffebbc36d495b1be7caa7a9ceb9c2fd2`. Focused and full local validation pending. CI ignored.

## Validation

```sh
go test ./... -run '^TestLayoutPromotedOverflowClipSiblingGeometryIgnoresHiddenContents$' -count=1 -v
go test ./... -count=1 -v -timeout 10s
```
