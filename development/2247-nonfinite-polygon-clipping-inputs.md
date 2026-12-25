# Stage 2247 — Reject non-finite polygon clipping inputs

## Objective

Prevent invalid floating-point geometry from contaminating polygon clipping and subsequent raster coverage calculations.

## Changes

- Reject axes other than X (0) or Y (1).
- Reject NaN and infinite clipping boundaries.
- Reject any polygon containing NaN or infinite coordinates before performing clipping.
- Add regressions for NaN, positive infinity, negative infinity, and invalid axes.
- Reuse raster.go and raster_test.go; no new test file.

## Status

- [x] Implement fail-closed validation in clipRasterPolygonAxis.
- [x] Add focused regression coverage.
- [x] Update DEVELOPMENT_PLAN.md and prior stage verification records.
- [x] Commit directly to main; ignore CI results.
- [ ] Await user-local validation: go test ./... -count=1 -v -timeout 300s.

Implementation progress: 100%; validation pending.
