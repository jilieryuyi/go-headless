# Stage 343 — Constraint-validation candidate applicability edge audit

## Goal

Audit requiredness and validity candidate applicability across input type fallbacks, readonly applicability, disabled Fieldset inheritance, datalist ancestry, and Form / Fieldset aggregation. Focus on interactions not already covered by Stages 329–342 and add only a concrete missing regression.

## Plan and progress

- [x] Refresh main HEAD and confirm Stage 342 validation handoff.
- [ ] Inventory existing candidate-applicability tests and helper branches.
- [ ] Identify a concrete untested input-type or ancestry boundary.
- [ ] Add a focused regression in the existing module test file if warranted.
- [ ] Verify required/optional attribute applicability remains independent of validity candidacy.
- [ ] Verify aggregate validity includes only eligible controls.
- [ ] Update the stage record and roadmap.
- [ ] Record exact-head Actions and local Go validation availability; do not gate further work on CI.

## Status

PLAN RECORDED; IMPLEMENTATION NOT STARTED.
