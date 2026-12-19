# Stage 422 — CSS overflow var() fallback computed-value boundaries

## Goal

Verify that fallback arguments substituted into `overflow`, `overflow-x`, and `overflow-y` are validated as final property values, including nested fallbacks and invalid fallback component counts.

## Planned changes

- Test a missing custom property with a valid two-axis overflow fallback.
- Test a missing custom property with an invalid three-component overflow fallback.
- Test nested fallback resolution feeding one axis and the shorthand.
- Confirm invalid winning fallback declarations do not reveal lower-priority cascade candidates.
- Keep tests in root `css_test.go`; modify implementation only for reproduced defects.

## Progress

- [x] Stage 420 fixed post-substitution validation for overflow shorthand.
- [x] Stage 421 added overflow axis-longhand validation coverage.
- [ ] Add fallback-specific computed-value regressions.
- [ ] Record Go CI and CSS fuzz independently. CI does not block Stage 423.

## Status

PLANNED.
