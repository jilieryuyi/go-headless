# Stage 2069 — CSS color() missing-component coverage across all spaces

Date: 2026-12-23

## Scope

Expand missing-component regression coverage from XYZ-only inputs to every color space supported by CSS `color()` parsing.

## Changes

- Cover `srgb`, `srgb-linear`, `display-p3`, `a98-rgb`, `prophoto-rgb`, `rec2020`, `xyz`, `xyz-d65`, and `xyz-d50`.
- For each channel, compare `none` against explicit numeric zero and percentage zero.
- Verify alpha `none` and explicit `/ 0` resolve to zero, while omitted alpha retains the default 255.
- Keep the test in the existing `raster_test.go`; no additional test file.
- No production parser changes in this stage.

## Validation

- [x] Regression test committed directly to `main`.
- [ ] Await user-local focused and full-suite test results.
- CI is intentionally ignored per project instruction.

```powershell
go test . -run '^TestParseRasterColorFunctionMissingComponentsAcrossSpaces$' -count=1 -v
go test ./... -count=1 -v -timeout 300s
```

## Progress

Implementation: complete. Validation: pending user feedback.