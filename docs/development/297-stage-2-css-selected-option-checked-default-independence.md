# Stage 297 — Selected option checked/default state independence

## Goal

Verify that option `:checked` and `:default` are determined by the option's static `selected` attribute, independently of disabled select/optgroup ancestry and single- versus multiple-select context. Unselected options must match neither pseudo-class.

## Plan and progress

- [x] Audit the `:checked` and `:default` option branches in the CSS pseudo-class matcher.
- [x] Identify missing combinations involving disabled select, disabled optgroup, and multiple select.
- [x] Add a colocated regression test to `css_checked_state_test.go`.
- [ ] Run focused and full CGO-disabled Go tests and `go vet`.
- [ ] Record exact-head cross-platform CI results independently; CI does not block Stage 298.

## Scope

Static `selected` content attributes only. Runtime selection changes and browser form submission are out of scope. Tests remain beside checked/default pseudo-class tests.

## Status

PLAN ARCHIVED; COLOCATED REGRESSION TEST COMMITTED. Local test/vet were not run because this execution has repository API access but no checked-out Go workspace. Exact-head CI validation is pending; no CI success is claimed.
