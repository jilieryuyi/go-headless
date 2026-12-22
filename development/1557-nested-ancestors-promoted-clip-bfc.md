# Stage 1557 — nested empty ancestors stop at a promoted overflow:clip BFC

## Goal

Exercise both external margin edges across multiple ordinary ancestors when an `overflow:clip` descendant promotes a `display:flow-root` child through nested `display:contents` wrappers. The BFC's own and descendant margins must not leak through the clip edge into the ancestor chain.

## Changes

- Added `TestLayoutNestedEmptyAncestorsStopAtPromotedClipBFC` to the existing `layout_test.go`.
- Covers outer/middle/clip edge margins and a promoted flow-root child with deliberately extreme margins, plus hidden siblings before and after it.
- Verifies outer top-edge extrema (+38px,0) and bottom-edge extrema (+6px,-47px).
- Verifies LayoutBox/source-node identity across the ancestor chain and promoted BFC.
- No production change and no new test file.

## Status

Regression test committed directly to `main` in `8075b109f10835c918c86c7999fbfe2ffe76a5eb`. Focused and full local validation pending. CI ignored.

## Validation

```sh
go test ./... -run '^TestLayoutNestedEmptyAncestorsStopAtPromotedClipBFC$' -count=1 -v
go test ./... -count=1 -v -timeout 10s
```
