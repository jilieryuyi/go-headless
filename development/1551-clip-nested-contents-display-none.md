# Stage 1551 — display:none transparency in nested overflow:clip margin chains

## Goal

Ensure `display:none` descendants are transparent to first/last in-flow edge discovery after nested `display:contents` flattening. Their authored margins, including extreme positive and negative values, must not leak into the clip's edge or through margin struts.

## Changes

- Added table-driven `TestLayoutOverflowClipNestedContentsIgnoreDisplayNoneMarginExtrema` to the existing `layout_test.go`.
- Covered hidden nodes before and after an empty descendant, plus hidden nodes interleaved inside nested `display:contents` wrappers.
- Asserted top (+40px, 0), bottom (0, -30px), through (+40px, -30px), and zero clip content height.
- No production changes and no new test file.

## Status

Regression test committed in `49b9e0f159e389493adf39728217dedf7f4021b5`. Focused and full local validation pending. CI ignored.

## Validation

```sh
go test ./... -run '^TestLayoutOverflowClipNestedContentsIgnoreDisplayNoneMarginExtrema$' -count=1 -v
go test ./... -count=1 -v -timeout 10s
```
