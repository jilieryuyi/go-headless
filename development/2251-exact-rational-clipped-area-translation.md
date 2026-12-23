# Stage 2251 — Reduce exact rational clipped-area accumulation cost

## Context

The raster fallback `rasterExactClippedPolygonArea` retains exact rational intersection coordinates through clipping, then computes the polygon shoelace sum using absolute coordinates. This is robust, but each product can contain large common coordinate components even when the clipped polygon is only a tiny local region.

## Objective

Reduce intermediate rational arithmetic in the exact-area fallback without changing its geometric result, normalized coverage cap, or behavior for extreme finite coordinates.

## Planned work

- [x] Translate each exact polygon vertex by the first vertex before the shoelace accumulation.
- [x] Keep all translated coordinates as `big.Rat`; do not convert intersections to float64 before area accumulation.
- [x] Preserve zero-area handling and saturation at normalized coverage 1.
- [x] Add a regression to the existing `raster_test.go` for a large common offset, reversed winding, and cyclic vertex rotations.
- [ ] Validate focused raster tests and the full local Go suite; record user-provided results.
- [x] Update `DEVELOPMENT_PLAN.md` and this stage record; validation remains pending.

## Constraints

- Work directly on `main`.
- Keep raster tests in the existing `raster_test.go`; do not create another raster test file.
- Do not inspect, monitor, or use CI results.

## Status

Implementation committed as `ad7439b6c870fbecf9d5269f0482478233e0f5a0`; grouped regression committed as `5b67179030c06e2ea766dfb66fe5426d6760f3ed`. Focused and full local validation are pending; no test pass is claimed.
