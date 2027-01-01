# Stage 2254 — Preserve clipping winding at large coordinate offsets

## Motivation

A polygon's winding is a topological property and must not change merely because the same geometry is translated far from the origin. Large common coordinate components can expose cancellation or interpolation defects that ordinary near-origin tests miss.

## Changes

- Add one grouped regression to the existing `raster_test.go`.
- Exercise large positive and negative translations (`±2^40`).
- Exercise all 24 permutations of the four viewport half-planes.
- Exercise both input windings and every cyclic starting vertex.
- Check the signed clipped area using coordinates translated to a local origin.
- Keep all raster clipping tests in the existing module test file.

## Status

- [x] Add translated winding-preservation regression.
- [x] Update `DEVELOPMENT_PLAN.md`.
- [x] Commit directly to `main`; ignore CI results.
- [ ] Await user-local validation: `go test ./... -count=1 -v -timeout 300s`.

Implementation progress: 100%; validation pending.
