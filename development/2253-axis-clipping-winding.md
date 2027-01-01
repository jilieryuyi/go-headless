# Stage 2253 — Axis-aligned polygon clipping preserves winding

## Motivation

Clipping a simple polygon against axis-aligned half-planes should preserve its vertex traversal direction whenever the result has non-zero area. A regression here can invert downstream signed-area calculations even when absolute coverage appears correct.

## Changes

- Add one grouped property test to the existing `raster_test.go`.
- Exercise all 24 permutations of the four viewport half-planes.
- Exercise clockwise and counter-clockwise input winding.
- Exercise every cyclic starting vertex for each winding and plane order.
- Compare signed clipped area against the expected positive or negative area, using a translated-origin shoelace calculation to reduce cancellation.
- Do not add a new test file.

## Status

- [x] Add grouped winding-preservation regression.
- [x] Update `DEVELOPMENT_PLAN.md`.
- [x] Commit directly to `main`; ignore CI results.
- [x] User reported full-suite validation passed: `go test ./... -count=1 -v -timeout 300s`.

Implementation and validation progress: 100%.
