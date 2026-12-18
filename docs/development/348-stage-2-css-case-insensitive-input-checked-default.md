# Stage 348 — Case-insensitive input type checked/default pseudo-class regression

## Goal

Pin ASCII case-insensitive handling of input type values in the :checked and :default pseudo-classes, complementing the existing uppercase IMAGE submitter case and the Stage 346–347 button-type coverage.

## Plan and progress

- [x] Confirm Stage 347 mixed-case explicit Form Owner regression is committed; Actions remains queued.
- [x] Review checked/default test coverage and cssInputType normalization.
- [ ] Add mixed-case CHECKBOX and RADIO cases to css_default_state_test.go.
- [ ] Verify checked controls match both :checked and :default where applicable.
- [ ] Verify unchecked mixed-case controls do not match either pseudo-class.
- [ ] Keep all cases colocated in the CSS default-state module.
- [ ] Record validation availability and exact-head Actions; CI does not gate further development.

## Status

PLAN RECORDED; IMPLEMENTATION NOT STARTED.
