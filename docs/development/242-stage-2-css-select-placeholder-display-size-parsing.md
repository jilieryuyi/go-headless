# Stage 242 — CSS select placeholder display-size parsing

## Goal

Make required-select placeholder-label detection honor the HTML `size` attribute parsing boundary instead of treating malformed or zero values as the default display size of one.

## Plan and progress

- [ ] Audit the display-size default and non-negative-integer parsing used by placeholder-label option applicability.
- [ ] Keep the absent `size` attribute default distinct from present-but-invalid values.
- [ ] Require a valid parsed display size of exactly one; reject zero, malformed values, and signed values such as `+1`.
- [ ] Add colocated root `css_test.go` regressions for absent, `1`, `0`, malformed, `+1`, and `2` values.
- [ ] Run focused/full tests, vet, cross-platform CI, and bounded CSS fuzzing; record results without blocking later stages.

## Scope

- Static select attributes and placeholder-label option applicability only.
- Keep tests beside the CSS implementation in root `css_test.go`.
- Do not broaden runtime form-control behavior beyond the current static matcher.

## Progress log

- Planned after reviewing Stage 241's `isCSSSelectPlaceholderOption` implementation: the current `Atoi` branch only excludes values greater than one, so zero and parse failures fall through as if the size attribute were absent.

## Commits

- Plan: pending.
- Implementation: pending.
- Tests: pending.
- Verification: pending.
