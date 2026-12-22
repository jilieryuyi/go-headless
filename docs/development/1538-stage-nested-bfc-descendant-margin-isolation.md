# Stage 1538 — nested BFC descendant margin isolation through display:contents

## Goal

Strengthen the margin-strut boundary coverage for a BFC promoted through multiple `display: contents` wrappers beneath an `overflow: clip` ancestor. Descendant positive/negative margins and the BFC root's own margins must remain internal to the BFC and must not leak into the clip ancestor's external top/bottom edge struts.

## Regression coverage

Added `TestLayoutOverflowClipNestedBFCContainsDescendantMarginExtrema` to the existing `layout_test.go`.

- Exercises two nested transparent wrappers before the BFC root.
- Covers large positive-top/negative-bottom descendant margins and the reversed signs.
- Gives the BFC root its own non-zero signed margins and a definite content height.
- Asserts the clip ancestor's outer struts retain only its authored +7px top and +9px bottom margins.
- No production code change and no new test file.

## Status

- [x] Add nested-BFC margin-isolation regression coverage.
- [x] Keep layout tests grouped in `layout_test.go`.
- [x] Commit directly to `main`.
- [ ] Run focused local test.
- [ ] Run full local Go test suite.
- CI is intentionally ignored.

## Validation

```sh
go test ./... -run '^TestLayoutOverflowClipNestedBFCContainsDescendantMarginExtrema$' -count=1 -v
go test ./... -run '^TestLayoutOverflowClip' -count=1 -v
go test ./... -count=1 -v -timeout 10s
```

Implementation/test commit: `a0c89f537aecee2a71473569a776d705115a56e7`.
