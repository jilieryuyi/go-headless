# Stage 2064 — CSS XYZ alias percentage chromatic sample

## Scope

Cover percentage-form channel input through the `xyz` alias, which follows the D65 XYZ conversion path.

## Regression coverage

- Add an `xyz` percentage input equivalent to the existing explicit `xyz-d65` sample.
- Assert the same opaque RGB channels and 50% alpha byte (128).
- Keep the case in the existing percentage chromatic sample test in `raster_test.go`.

## Status

- [x] Implementation and regression committed on `main`.
- [ ] User-local focused and full-suite validation pending.
- [x] CI results intentionally ignored.
