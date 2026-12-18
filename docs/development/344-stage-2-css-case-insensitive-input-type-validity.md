# Stage 344 — Case-insensitive input type validity and readonly regression

## Goal

Pin HTML's case-insensitive input type state handling across constraint-validation candidacy, readonly applicability, and Form / Fieldset aggregate validity. This is a focused test-only follow-up to the Stage 343 audit.

## Plan and progress

- [x] Confirm current `main` head and Stage 343 audit findings.
- [x] Confirm `cssInputType` normalizes attribute values using ASCII lowercasing.
- [x] Add mixed-case `TEXT`, `CHECKBOX`, and `HIDDEN` cases to `css_validity_container_test.go`.
- [x] Verify readonly text inputs are barred while readonly checkbox inputs remain validation candidates.
- [x] Verify hidden inputs match neither validity pseudo-class and do not invalidate Form / Fieldset aggregates.
- [x] Keep the test beside the CSS validity module; no production source changes were needed.
- [ ] Run local Go tests/vet; no local Go workspace is available in this session.
- [ ] Record exact-head GitHub Actions result when the run is created; CI does not gate the next stage.

## Changes

Added `TestCSSConstraintValidationUsesCaseInsensitiveInputTypeValues` in `css_validity_container_test.go`. It checks mixed-case type values across readonly candidacy, barred hidden controls, and Form / Fieldset aggregation. The test is colocated with the existing CSS validity tests.

## Validation

- Local `go test ./...` and `go vet ./...`: not run (no local Go workspace available).
- GitHub Actions for the test commit: no run was returned at the initial exact-commit lookup; follow up asynchronously.
- The next stage may proceed independently of CI status.

## Status

REGRESSION TEST COMMITTED; VALIDATION PENDING.
