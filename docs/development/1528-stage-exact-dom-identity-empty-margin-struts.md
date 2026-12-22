# Stage 1528 — exact DOM identity across repeated-tag empty siblings

## Goal

Protect margin-strut reconstruction from pairing a flattened DOM child with a different layout box when several siblings share the same tag name.

## Change

- Added `TestLayoutEmptyMarginStrutsMatchRepeatedTagNodesAcrossDisplayContents` to the existing `layout_test.go`.
- The fixture places two empty `div` siblings behind nested `display:contents` wrappers, with a same-tag `display:none` sibling between them.
- Asserted that each visible layout box retains the exact DOM node identity.
- Asserted top-edge extrema `(+30, 0)`, bottom-edge extrema `(+9, -20)`, and through-strut extrema `(+30, -20)`.
- No production code or new test file was added.

## Status

- [x] Regression source added.
- [ ] Focused local test passed.
- [ ] Full local test suite passed.
- [x] Development plan and roadmap updated.
- CI is intentionally ignored and is not part of validation.

## Validation commands

```sh
go test ./... -run '^TestLayoutEmptyMarginStrutsMatchRepeatedTagNodesAcrossDisplayContents$' -count=1 -v
go test ./... -count=1 -v -timeout 10s
```

Do not mark validation complete until local command output confirms it.
