# Stage 334 — Aggregate validity with mixed barred and eligible descendants

## Goal

Verify Form and nested Fieldset aggregate validity when the same subtree contains controls barred for different reasons (disabled, readonly, and datalist ancestry) alongside eligible invalid controls. Explicit Form Owner must affect only Form aggregation, not ancestor Fieldset descendant aggregation.

## Plan and progress

- [x] Review existing aggregate tests for disabled, readonly, datalist, explicit owner, and nested Fieldset boundaries.
- [x] Add colocated regression coverage in `css_validity_container_test.go` for mixed barred and eligible descendants.
- [x] Verify disabled, readonly-applicable, and datalist-descendant controls do not independently invalidate aggregates.
- [x] Verify an eligible required invalid control still invalidates its explicit Form owner.
- [x] Verify every ancestor Fieldset aggregates eligible descendant controls regardless of explicit Form Owner.
- [x] Verify the ancestor Form does not inherit invalidity from a control explicitly owned by another Form.
- [ ] Run focused/full Go tests and `go vet` when a checked-out Go workspace is available.
- [ ] Record exact-head GitHub Actions status; CI does not gate Stage 335.

## Status

PLAN RECORDED; REGRESSION TESTS COMMITTED; VALIDATION PENDING.
