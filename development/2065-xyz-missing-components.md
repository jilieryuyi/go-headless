# Stage 2065 — CSS XYZ missing-component semantics

## Scope

Add focused coverage for CSS `none` components in all XYZ reference-white forms.

## Regression coverage

- Each of the three XYZ channels is independently tested with `none` and compared with explicit zero.
- D65 (`xyz-d65`), its `xyz` alias, and D50 are all covered.
- `none` alpha is compared with omitted alpha, which defaults to fully opaque.
- All cases stay in `raster_test.go`.

## Status

- [x] Implementation and regression committed on `main`.
- [ ] User-local focused and full-suite validation pending.
- [x] CI results intentionally ignored.
