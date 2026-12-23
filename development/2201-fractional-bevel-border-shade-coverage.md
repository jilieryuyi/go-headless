# Stage 2201 — Exact fractional double/bevel border shade coverage

## Goal

Strengthen raster regression coverage after fractional antialiasing was added for double and bevel-style border strips. The existing tests checked fractional alpha but did not assert which shade was selected or whether shade aggregation produced the exact premultiplied pixel values.

## Scope

- Verify fractional clip coverage for `double`, `groove`, `ridge`, `inset`, and `outset`.
- Cover horizontal and vertical border orientations and both outer-edge shade directions.
- Assert exact premultiplied RGB and alpha values for the partially covered pixel.
- Keep all related cases in the existing `raster_test.go`.

## Status

- [x] Regression cases added.
- [x] Follow-up compile fix reuses the existing `clipActive` variable in the dashed/dotted path; no new state or behavior introduced.
- [x] No new test file created.
- [x] Corrected the reported `raster.go:510:13` short-declaration compile error by changing the duplicate `clipActive :=` to `clipActive =`.
- [x] Correct the two double-border expected RGB values to the base-color premultiplied value (64); the implementation intentionally does not bevel-shade CSS double borders.
- [ ] User-local full-suite verification pending: `go test ./... -count=1 -v -timeout 300s`.

Implementation progress: 100%; validation: pending.
