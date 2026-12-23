# Stage 2245 — Resolve ambiguous triangle edges with exact float64 predicates

## Reported failures

- Fractional border-corner coverage was counting samples lying exactly on the non-top-left hypotenuse.
- The very-large triangle test still excluded an interior point after normalized determinant fallback.

## Changes

- Use exact rational arithmetic only when the floating-point edge determinant is zero, non-finite, or within a small cancellation bound.
- Return the exact determinant sign (or exact zero), preserving canonical endpoint antisymmetry.
- Add explicit regressions for the three diagonal supersamples and all three edges of a triangle scaled to 1e160.
- Keep tests in the existing raster_test.go.

## Status

- [x] Implement exact ambiguous-edge predicate in raster.go.
- [x] Add focused coverage regressions in raster_test.go.
- [x] Update DEVELOPMENT_PLAN.md.
- [x] Commit directly to main.
- [x] User confirmed full-suite validation: go test ./... -count=1 -v -timeout 300s passed.

Implementation progress: 100%; validation pending.
