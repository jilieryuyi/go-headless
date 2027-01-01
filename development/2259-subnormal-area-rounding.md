# Stage 2259 — Exact clipped-area conversion at subnormal boundaries

## Goal

Exercise the conversion from exact rational polygon area to float64 at the underflow boundary and the transition from subnormal to normal values.

## Regression coverage

Added `TestRasterExactClippedPolygonAreaRoundsSubnormalCoverageCorrectly` to the existing `raster_test.go`:

- An exact area of half the smallest subnormal, which rounds to zero using round-to-nearest, ties-to-even.
- The smallest subnormal and two subnormal units.
- The largest subnormal.
- The smallest normal and its immediate float64 successor.
- Both polygon windings, with bitwise result comparison.

This isolates the final `big.Rat.Float64` conversion from clipping-plane behavior and verifies that tiny positive exact areas are neither spuriously inflated nor incorrectly discarded when representable.

No new test file was added.

## Status

- [x] Mark Stage 2258 passed based on user-reported full-suite validation.
- [x] Add grouped subnormal-boundary conversion regression.
- [x] Update `DEVELOPMENT_PLAN.md`.
- [x] Commit directly to `main`; CI is ignored.
- [x] User reported the full `go test ./... -count=1 -v -timeout 300s` suite passed.

Implementation progress: 100%; validation passed in the user-reported full suite.
