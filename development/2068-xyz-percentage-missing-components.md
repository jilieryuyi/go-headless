# Stage 2068 — CSS XYZ percentage missing-component coverage

Date: 2026-12-23

## Scope

Extend the existing `TestParseRasterXYZMissingComponents` regression so percentage-form XYZ channels receive the same missing-component coverage as normalized numeric channels.

## Changes

- For `xyz-d65`, `xyz`, and `xyz-d50`, replace each percentage channel in turn with `none`.
- Compare each result with the same input using explicit `0%` in that channel.
- Keep all cases in `raster_test.go`; no additional test file is introduced.
- No production parser change is made: this stage adds regression coverage for the existing normalization path.

## Validation

- [x] Changes committed directly to `main`.
- [ ] Await user-local focused test.
- [ ] Await user-local full-suite test.
- CI is intentionally ignored per project instruction.

Commands:

```powershell
go test . -run '^TestParseRasterXYZMissingComponents$' -count=1 -v
go test ./... -count=1 -v -timeout 300s
```

## Progress

Implementation: complete. Validation: pending user feedback.