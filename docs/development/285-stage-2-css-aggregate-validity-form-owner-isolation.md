# Stage 285 — Aggregate validity and explicit form-owner isolation

## Goal

Verify that form-level `:valid` / `:invalid` aggregation follows each form-associated control's resolved form owner, not merely its DOM ancestor. Extend coverage beyond radio groups to ordinary required controls.

## Plan and progress

- [x] Audit aggregate validity traversal and `cssRadioFormOwner`.
- [x] Review existing form, fieldset, datalist, disabled, nested-fieldset, and external-radio-owner tests.
- [ ] Add a colocated regression to `css_validity_container_test.go` for a descendant control explicitly owned by another form.
- [ ] Verify that the ancestor form ignores the reassigned control and the explicit owner includes it.
- [ ] Verify an ordinary external required control still contributes to its explicit owner.
- [ ] Run focused/full CGO-disabled tests, vet, and exact-head cross-platform CI.

## Scope notes

This stage is limited to static parsed HTML form ownership and aggregate pseudo-class matching. It does not model script-driven reassociation or runtime validity state.

## Status

- Plan recorded; regression test pending.
