# Stage 2251 — Reduce exact rational clipped-area accumulation cost

## Context

The raster fallback `rasterExactClippedPolygonArea` retains exact rational intersection coordinates through clipping, then computes the polygon shoelace sum using absolute coordinates. This is robust, but each product can contain large common coordinate components even when the clipped polygon is only a tiny local region.

## Objective

Reduce intermediate rational arithmetic in the exact-area fallback without changing its geometric result, normalized coverage cap, or behavior for extreme finite coordinates.

## Planned work

- [ ] Translate each exact polygon vertex by the first vertex before the shoelace accumulation.
- [ ] Keep all translated coordinates as `big.Rat`; do not convert intersections to float64 before area accumulation.
- [ ] Preserve zero-area handling and saturation at normalized coverage 1.
- [ ] Add regression cases to the existing `raster_test.go` for large common offsets, reversed winding, and cyclic vertex rotations.
- [ ] Validate focused raster tests and the full local Go suite; record user-provided results.
- [ ] Update `DEVELOPMENT_PLAN.md` and this stage record after validation.

## Constraints

- Work directly on `main`.
- Keep raster tests in the existing `raster_test.go`; do not create another raster test file.
- Do not inspect, monitor, or use CI results.

## Status

Queued after the user-reported full-suite pass for the preceding raster clipping stage. No implementation or validation is claimed in this record.
