# Stage 347 — Mixed-case button default submitter with explicit Form Owner

## Goal

Verify that mixed-case button type values continue to resolve the correct default submitter when buttons are associated with a Form through the explicit form attribute rather than their ancestor Form.

## Plan and progress

- [x] Confirm Stage 346 regression was committed and its Actions run is queued.
- [x] Review existing explicit Form Owner default-submitter tests; they use lowercase button type values.
- [ ] Add a focused external-owner regression to css_default_state_test.go using mixed-case SUBMIT and BUTTON values.
- [ ] Verify explicit-owner submitters do not leak into the ancestor Form's default-button selection.
- [ ] Verify the first submit-state button for each Form Owner is selected independently.
- [ ] Update this record and docs/roadmap.md with implementation and validation status.
- [ ] Record exact-head Actions; CI does not block subsequent work.

## Status

PLAN RECORDED; IMPLEMENTATION NOT STARTED.
