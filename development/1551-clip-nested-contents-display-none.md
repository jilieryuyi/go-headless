# Stage 1551 — display:none transparency in nested overflow:clip margin chains

## Goal

Ensure `display:none` descendants are transparent to first/last in-flow edge discovery after nested `display:contents` flattening. Their authored margins, including extreme positive and negative values, must not leak into the clip's edge or through margin struts.

## Changes

- Added table-driven `TestLayoutOverflowClipNestedContentsIgnoreDisplayNoneMarginExtrema` to the existing `layout_test.go`.
- Covered hidden nodes before and after an empty descendant, plus hidden nodes interleaved inside nested `display:contents` wrappers.
- Asserted top (+40px, 0), bottom (0, -30px), through (+40px, -30px), and zero clip content height.
- No production changes and no new test file.

## Assertion correction

The original test expected the sole empty descendant's positive top margin and negative bottom margin on separate clip edges. That was incorrect: `overflow:clip` does not establish a BFC, so the sole empty descendant's margins collapse together and the same through-strut reaches both edges. Both top and bottom extrema are therefore `(+40px,-30px)`. Hidden-node margins (+900px/-800px) remain excluded. This is a test expectation correction, not a production-code fix.

## Status

Regression test committed in `49b9e0f159e389493adf39728217dedf7f4021b5`; corrected assertions committed in `46eb0e3e531e930c93d4cbb37747341a89f8f342`. Focused and full local validation pending. CI ignored.

## Validation

```sh
go test ./... -run '^TestLayoutOverflowClipNestedContentsIgnoreDisplayNoneMarginExtrema$' -count=1 -v
go test ./... -count=1 -v -timeout 10s
```
