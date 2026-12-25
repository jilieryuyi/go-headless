# Stage 240 — CSS required select disabled option validity

## Goal

Do not treat a selected option inside a disabled optgroup as a successful value for a required select control.

## Plan and progress

- [x] Audit required-select static validity and existing disabled option matching.
- [x] Identify the gap: required-select validity skips an option with its own disabled attribute but does not account for a disabled parent optgroup.
- [x] Centralize option disabled-state detection for the existing static validity walk.
- [x] Add colocated css_test.go coverage for selected options inside disabled optgroups and valid enabled selections.
- [x] Ubuntu full tests and vet passed in run 50290372683.
- [x] Windows full tests and vet passed in run 50290372683.
- [ ] macOS remains queued; bounded CSS fuzz run 50290372705 remains in progress.

## Scope

- Static HTML selected/disabled attribute state only.
- Preserve the current bounded select validity model; do not claim complete HTML constraint validation.
- Keep tests in root css_test.go alongside CSS implementation.
- CI failures do not block subsequent development increments.

## Commits

- Plan: d5ab6c368f868f8282c10c4e29a5a6d3c58c3d2a.
- Implementation: 8af8beaa1ddcb7e7b9b96f1e715cf7fe17770039
- Tests: 8c841756685d31c419b3446faa5114b73ee01bb7.
- Verification: pending.
