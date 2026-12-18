# Stage 240 — CSS required select disabled option validity

## Goal

Do not treat a selected option inside a disabled optgroup as a successful value for a required select control.

## Plan and progress

- [x] Audit required-select static validity and existing disabled option matching.
- [x] Identify the gap: required-select validity skips an option with its own disabled attribute but does not account for a disabled parent optgroup.
- [ ] Centralize option disabled-state detection for the existing static validity walk.
- [ ] Add colocated css_test.go coverage for selected options inside disabled optgroups and valid enabled selections.
- [ ] Run focused/full tests and vet; record exact-head cross-platform CI.

## Scope

- Static HTML selected/disabled attribute state only.
- Preserve the current bounded select validity model; do not claim complete HTML constraint validation.
- Keep tests in root css_test.go alongside CSS implementation.
- CI failures do not block subsequent development increments.

## Commits

- Plan: pending.
- Implementation/tests: pending.
- Verification: pending.
