# Stage 2202 — Triangle edge coverage at extreme coordinate scales

## Goal

Keep triangle inclusion and shared-edge classification stable when finite coordinates are so large that the determinant overflows, or so small that it underflows to zero.

## Scope

- Preserve the ordinary determinant path for normal viewport coordinates.
- Re-evaluate the edge function in a common normalized coordinate space when intermediate subtraction/product results overflow or the determinant underflows to zero.
- Preserve canonical endpoint ordering so reversing an edge returns the exact opposite value.
- Cover very large (`1e160`) and very small (`1e-200`) triangle scales.
- Keep all related regression cases in the existing `raster_test.go`; do not add a test file.

## Status

- [x] Added normalized-coordinate fallback to `rasterTriangleEdge`.
- [x] Added interior coverage regressions at large and small coordinate scales.
- [x] Added reversed-edge antisymmetry assertion.
- [x] Changes committed directly to `main`.
- [x] User confirmed full-suite validation: `go test ./... -count=1 -v -timeout 300s` passed.

Implementation progress: 100%; validation: pending.