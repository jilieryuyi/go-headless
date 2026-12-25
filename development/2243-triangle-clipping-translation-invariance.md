# Stage 2243 — Preserve triangle clipping coverage under large integer translations

## Goal

Verify that triangle clipping and pixel-intersection area remain stable when the same finite geometry is translated far from the origin.

## Scope

- Compare clipped triangle/pixel intersection area at the origin and after translation by `1<<40`.
- Compare polygon clipping intersections before and after translation, using a tolerance appropriate to the representable precision at that magnitude.
- Keep regression coverage in the existing `raster_test.go`.

## Status

- [x] Added large-translation clipped-area equivalence regression.
- [x] Added translated polygon-intersection regression.
- [x] Changes committed directly to `main`.
- [ ] User-local validation pending: `go test ./... -count=1 -v -timeout 300s`.

Implementation progress: 100%; validation: pending.