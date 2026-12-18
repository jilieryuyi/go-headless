# Stage 293 — Disabled select inheritance for option and optgroup

## Goal

Make `:enabled` / `:disabled` state consistent across a disabled select and its descendant options/optgroups, including a select disabled by fieldset inheritance, while preserving the first-legend exception.

## Plan and progress

- [x] Inspect the disabled-state matcher and existing select/option/optgroup matrix.
- [x] Identify the missing propagation: option and optgroup checked only their own/optgroup disabled attribute and ignored a disabled owning select.
- [x] Extend the matcher to inherit disabledness from the nearest owning select, including fieldset-disabled selects.
- [x] Add a colocated regression test in `css_disabled_state_test.go` for direct select disabledness, fieldset inheritance, first-legend exemption, and enabled-select controls.
- [ ] Run focused and full CGO-disabled Go tests and `go vet`.
- [ ] Record exact-head GitHub Actions results independently; queued or failing CI does not block Stage 294.
 
## Scope

Only static CSS pseudo-class matching for option/optgroup ownership is changed. Runtime DOM mutation, form submission, and unrelated select algorithms remain out of scope. Tests remain beside the CSS pseudo-class implementation.

## Status

IMPLEMENTATION AND COLOCATED REGRESSION TEST COMMITTED; LOCAL TEST/VET AND EXACT-HEAD CI VALIDATION PENDING. The implementation follows the existing test contract that descendant options and optgroups reflect the disabled owning select. No CI success is claimed.
