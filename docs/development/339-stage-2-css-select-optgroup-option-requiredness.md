# Stage 339 — Select, Optgroup, and Option requiredness boundaries

## Goal

Audit and extend required Select placeholder and selected-value behavior around disabled Options, disabled Optgroups, nested Optgroups, multiple selection, and display size. Keep all Select validity regressions colocated in `css_validity_container_test.go`.

## Plan and progress

- [x] Refresh main HEAD and confirm Stage 338 audit outcome.
- [ ] Review existing required Select tests for disabled selected options, Optgroup ownership, multiple selection, and size boundaries.
- [ ] Add a regression only for a concrete uncovered selected-option/aggregate boundary.
- [ ] Verify disabled selected options remain selected values where requiredness rules say they count.
- [ ] Verify disabled Optgroup ancestry does not accidentally change placeholder classification or selectedness.
- [ ] Verify Form and Fieldset aggregate Select validity consistently.
- [ ] Update the stage record and roadmap.
- [ ] Run focused/full Go tests and `go vet` when a checked-out Go workspace is available.
- [ ] Record exact-head GitHub Actions status; CI does not gate Stage 340.

## Status

PLAN RECORDED; IMPLEMENTATION NOT STARTED.
