# Stage 347 — Mixed-case button default submitter with explicit Form Owner

## Goal

Verify that mixed-case button type values continue to resolve the correct default submitter when buttons are associated with a Form through the explicit form attribute rather than their ancestor Form.

## Plan and progress

- [x] Confirm Stage 346 regression was committed and its Actions run is queued.
- [x] Review existing explicit Form Owner default-submitter tests; they use lowercase button type values.
- [x] Add a focused external-owner regression to css_default_state_test.go using mixed-case SUBMIT values.
- [x] Verify explicit-owner submitters do not leak into the ancestor Form's default-button selection.
- [x] Verify the first submit-state button for each Form Owner is selected independently.
- [x] Keep the test beside the CSS default-state implementation tests; no production change was needed.
- [ ] Run local Go tests/vet; no local Go workspace is available in this session.
- [ ] Record exact-head Actions; CI does not block subsequent work.

## Changes

Added TestCSSDefaultSubmitterMixedCaseButtonTypesRespectExplicitFormOwners. The regression verifies that the first mixed-case submit button explicitly owned by an external Form is its default submitter, the ancestor Form independently selects its own default, and a later external submitter does not match.

## Validation

- Local go test ./... and go vet ./...: not run because no local Go workspace is available.
- GitHub Actions: follow up on the exact test commit; CI remains non-blocking.

## Status

REGRESSION TEST COMMITTED; VALIDATION PENDING.
