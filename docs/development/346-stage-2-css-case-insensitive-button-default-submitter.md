# Stage 346 — Case-insensitive button type default submitter regression

## Goal

Pin ASCII case-insensitive handling of the HTML button[type] enumerated value in default submitter selection. Keep the regression in the existing CSS default-state test module.

## Plan and progress

- [x] Confirm Stage 345 audit findings and the current main head.
- [x] Confirm isCSSSubmitButton normalizes button type values with ASCII lowercasing.
- [ ] Add mixed-case SUBMIT, BUTTON, and RESET button type cases to css_default_state_test.go.
- [ ] Verify the first submit-state button is the default per resolved Form Owner.
- [ ] Verify explicit button/reset states do not become default submitters.
- [ ] Run local Go tests/vet if a local Go workspace is available; otherwise record the limitation.
- [ ] Record exact-head GitHub Actions status; CI does not gate subsequent development.

## Status

PLAN RECORDED; IMPLEMENTATION NOT STARTED.
