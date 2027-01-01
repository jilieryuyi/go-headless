# Stage 1550 — childless overflow:clip computed-axis margin boundaries

## Goal

Ensure empty childless margin propagation uses computed overflow axes, not just the authored shorthand. A remaining clip axis does not establish a BFC, while cross-axis computation can turn clip into hidden when the other axis is scroll-container overflow.

## Changes

- Added table-driven `TestLayoutChildlessOverflowClipMarginsUseComputedAxes` to the existing `layout_test.go`.
- Covered shorthand `overflow: clip`, x-only clip, y-only clip, clip overridden by `overflow-y: hidden`, and clip overridden by `overflow-y: auto`.
- Verified mixed-sign through-strut (+14px, -9px) only when computed overflow remains clip without a BFC.
- Verified computed hidden/auto combinations establish a BFC and block empty-subtree through-collapse.
- No production changes and no new test file.

## Status

Regression coverage committed in `a70a9a413599443b5aba56a084ac83c4e7ff0d73` and refined in `be5dfb83f60bf3bf0f66a62b7d33b07d378611d0`. Focused and full local validation pending. CI ignored.

## Validation

```sh
go test ./... -run '^TestLayoutChildlessOverflowClipMarginsUseComputedAxes$' -count=1 -v
go test ./... -count=1 -v -timeout 10s
```
