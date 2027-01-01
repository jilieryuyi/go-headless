# Stage 348 — Case-insensitive input type checked/default pseudo-class regression

## Goal

Pin ASCII case-insensitive handling of input type values in the :checked and :default pseudo-classes, complementing the existing uppercase IMAGE submitter case and the Stage 346–347 button-type coverage.

## Plan and progress

- [x] Confirm Stage 347 mixed-case explicit Form Owner regression is committed; Actions remains queued.
- [x] Review checked/default test coverage and cssInputType normalization.
- [x] Add mixed-case CHECKBOX and RADIO cases to css_default_state_test.go.
- [x] Verify checked controls match both :checked and :default where applicable.
- [x] Verify unchecked mixed-case controls do not match either pseudo-class.
- [x] Keep all cases colocated in the CSS default-state module; no production change was needed.
- [ ] Run local Go tests/vet; no local Go workspace is available in this session.
- [ ] Record exact-head GitHub Actions status; CI does not gate further development.

## Changes

Added TestCSSCheckedAndDefaultPseudoClassesUseCaseInsensitiveInputTypes. It checks mixed-case CHECKBOX and RADIO type values for both checked and unchecked markup states against :checked and :default.

## Validation

- Local go test ./... and go vet ./...: not run because no local Go workspace is available.
- GitHub Actions: follow up on the exact test commit; CI remains non-blocking.

## Status

REGRESSION TEST COMMITTED; VALIDATION PENDING.
