# Stage 340 — Number and Range constraint-validity interaction matrix

## Goal

Audit numeric constraint coverage and add a targeted regression for any missing interaction among min/max bounds, step mismatch, `step=any`, default step behavior, and aggregate Form / Fieldset validity. Preserve the existing numeric validity test module.

## Plan and progress

- [x] Refresh main HEAD and confirm Stage 339 Select audit outcome.
- [x] Inventory number/range tests for bounds, step base, sanitization, disabled/readonly barriers, and aggregates.
- [x] Identify a concrete gap: in-range step mismatch versus out-of-range step mismatch, with `step=any` as a control case.
- [x] Add a focused regression in `css_validity_container_test.go` for the numeric bounds/step interaction and Form / Fieldset aggregation.
- [x] Verify in-range step mismatch, out-of-range plus step mismatch, and `step=any` remain distinct.
- [x] Verify Form / Fieldset aggregate validity follows each numeric control's resulting validity.
- [x] Update the stage record and roadmap.
- [ ] Run focused/full Go tests and `go vet` when a checked-out Go workspace is available.
- [ ] Record exact-head GitHub Actions status; CI does not gate Stage 341.

## Status

PLAN RECORDED; REGRESSION TEST COMMITTED; VALIDATION PENDING.
