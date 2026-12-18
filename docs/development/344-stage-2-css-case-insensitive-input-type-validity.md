# Stage 344 — Case-insensitive input type validity and readonly regression

## Goal

Pin HTML's case-insensitive input type state handling across constraint-validation candidacy, readonly applicability, and Form / Fieldset aggregate validity. This is a focused test-only follow-up to the Stage 343 audit.

## Plan and progress

- [x] Confirm current `main` head and Stage 343 audit findings.
- [x] Confirm `cssInputType` normalizes attribute values using ASCII lowercasing.
- [ ] Add mixed-case text, checkbox, and hidden input cases to `css_validity_container_test.go`.
- [ ] Verify readonly text inputs are barred while readonly checkbox inputs remain validation candidates.
- [ ] Verify hidden inputs match neither validity pseudo-class and do not invalidate Form / Fieldset aggregates.
- [ ] Run available local Go tests/vet; record unavailable validation explicitly.
- [ ] Record exact-head GitHub Actions status; do not block the next stage on CI.

## Status

PLAN RECORDED; IMPLEMENTATION NOT STARTED.
