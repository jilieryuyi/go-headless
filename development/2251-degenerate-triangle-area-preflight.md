# Stage 2251 — Reject exactly degenerate triangles before pixel clipping

## Motivation

Exactly collinear triangles have no covered area. Sending them through polygon clipping can create redundant vertices and leaves the area calculation to discover a zero-area result later. At extreme or subnormal scales, the fast determinant may be non-finite or underflow to zero, so a direct floating-point zero check is not sufficient by itself.

## Changes

- Evaluate the triangle determinant with the existing fast edge predicate.
- Only when the result is zero or non-finite, resolve its sign with the exact rational predicate over the represented float64 inputs.
- Return zero immediately when the exact determinant is zero.
- Add ordinary, extreme-magnitude, and subnormal collinear regression cases.
- Reuse raster.go and raster_test.go; no new test file.

## Status

- [x] Stage 2250 full-suite verification confirmed by user.
- [x] Implement exact-degeneracy preflight before clipping.
- [x] Add focused regressions across coordinate scales.
- [x] Update DEVELOPMENT_PLAN.md.
- [x] Commit directly to main; ignore CI results.
- [x] User reported the complete `go test ./... -count=1 -v -timeout 300s` suite passed.

Implementation progress: 100%; validation passed in user-reported full suite.
