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
- [x] No production code changed.
- [x] No new test file created.
- [ ] User-local full-suite verification pending: `go test ./... -count=1 -v -timeout 300s`.

Implementation progress: 100%; validation: pending.
