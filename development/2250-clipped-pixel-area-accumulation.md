# Stage 2250 — Improve clipped pixel-area accumulation stability

## Context

The clipped triangle/pixel intersection area is computed with a translated shoelace sum. Translation limits large-coordinate cancellation, but the sum of edge cross products can still lose precision when contributions nearly cancel.

## Changes

- Evaluate each cross-product difference with `math.FMA` to reduce intermediate rounding.
- Accumulate edge contributions with compensated summation.
- Return zero defensively if the accumulated result is non-finite.
- Add an extreme-coordinate regression checking finite bounded area and identical results for reversed triangle winding.
- Reuse raster.go and raster_test.go; no new test file.

## Status

- [x] User confirmed Stage 2249 full-suite verification passed.
- [x] Implement fused cross-product evaluation and compensated accumulation.
- [x] Add extreme-scale winding-invariance regression.
- [x] Update DEVELOPMENT_PLAN.md.
- [x] Commit directly to main; ignore CI results.
- [x] User confirmed full-suite validation: go test ./... -count=1 -v -timeout 300s passed.

Implementation progress: 100%; user-local full-suite validation passed.
