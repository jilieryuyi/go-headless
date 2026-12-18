# Stage 293 — Option/optgroup disabled-state ownership isolation

## Goal

Lock down the distinction between a disabled select and the disabled state of its option/optgroup descendants. An option is disabled by its own `disabled` attribute or a disabled containing optgroup; it does not become disabled merely because its owning select is disabled. A disabled fieldset disables the select control, while option/optgroup pseudo-class state remains independently determined.

## Plan and progress

- [x] Inspect the `:enabled` / `:disabled` matcher and existing select/option/optgroup tests.
- [x] Confirm the existing matcher intentionally keeps option/optgroup disabledness independent from the owning select.
- [x] Add a colocated regression matrix in `css_disabled_state_test.go` for disabled select ownership, own disabled option/optgroup attributes, fieldset-disabled select, and first-legend exemption.
- [x] Preserve the existing matcher semantics; reject select-to-option disabled-state propagation because it contradicts the established ownership contract.
- [ ] Run focused and full CGO-disabled Go tests and `go vet`.
- [ ] Record exact-head GitHub Actions results independently; queued or failing CI does not block Stage 294.

## Scope

Static CSS pseudo-class state only. Runtime IDL state and form submission remain out of scope. Tests stay beside the CSS pseudo-class implementation.

## Status

COLOCATED REGRESSION TEST COMMITTED; IMPLEMENTATION UNCHANGED AFTER OWNERSHIP AUDIT. Validation remains pending. The existing `TestCSSDisabledOptionAndOptgroupStateIsIndependentOfSelect` contract is preserved. No CI success is claimed.
