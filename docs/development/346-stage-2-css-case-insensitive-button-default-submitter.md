# Stage 346 — Case-insensitive button type default submitter regression

## Goal

Pin ASCII case-insensitive handling of the HTML button[type] enumerated value in default submitter selection. Keep the regression in the existing CSS default-state test module.

## Plan and progress

- [x] Confirm Stage 345 audit findings and the current main head.
- [x] Confirm isCSSSubmitButton normalizes button type values with ASCII lowercasing.
- [x] Add mixed-case SUBMIT, BUTTON, and RESET button type cases to css_default_state_test.go.
- [x] Verify the first submit-state button is the default per resolved Form Owner.
- [x] Verify explicit button/reset states do not become default submitters.
- [x] Keep the regression colocated in the CSS default-state module; no production change was needed.
- [ ] Run local Go tests/vet; no local Go workspace is available in this session.
- [ ] Record exact-head GitHub Actions status; CI does not gate subsequent development.

## Changes

Added TestCSSDefaultSubmitterUsesCaseInsensitiveButtonTypeValues. It covers mixed-case submit, button, and reset values, including default submitter selection after a non-submit button or reset button.

## Validation

- Local go test ./... and go vet ./...: not run because this session has no local Go workspace.
- GitHub Actions: follow up against the exact test commit; queued or failing CI does not block the next stage.

## Status

REGRESSION TEST COMMITTED; VALIDATION PENDING.
