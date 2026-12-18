# Stage 338 — Radio-group validity across nested Fieldset and Form ownership

## Goal

Audit and extend the interaction between radio-group membership, explicit Form Owner resolution, and Fieldset descendant aggregation. The key boundary is that radio grouping follows name plus Form Owner, while Fieldset aggregation follows descendant containment; a group member outside a Fieldset may therefore determine the validity of a member inside it.

## Plan and progress

- [x] Refresh main HEAD and confirm Stage 337 is recorded.
- [ ] Review existing radio-group ownership and Fieldset aggregation tests to avoid duplicate scenarios.
- [ ] Add a focused regression only for a concrete uncovered combination of duplicate Form IDs, nested Fieldsets, and radio membership.
- [ ] Verify group membership is partitioned by resolved Form Owner and non-empty name.
- [ ] Verify Fieldset aggregation uses the validity of descendant radio members without incorrectly absorbing external controls as descendants.
- [ ] Update the stage record and roadmap with exact coverage or an explicit no-change audit result.
- [ ] Run focused/full Go tests and `go vet` when a checked-out Go workspace is available.
- [ ] Record exact-head GitHub Actions status; CI does not gate Stage 339.

## Status

PLAN RECORDED; IMPLEMENTATION NOT STARTED.
