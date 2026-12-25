# Stage 291 — Enabled/disabled pseudo-class applicability boundaries

## Goal

Verify `:enabled` and `:disabled` applicability only on disable-capable elements and distinguish an element's own disabled state from inherited disabledness.

## Plan and progress

- [x] Audit the `:enabled` / `:disabled` matcher and disabled-fieldset/select helpers.
- [x] Review existing option/optgroup and fieldset regression coverage.
- [x] Add a positive/negative applicability matrix for disable-capable elements versus ordinary elements.
- [x] Verify direct disabled attributes and disabled fieldset inheritance, including first-legend exception.
- [x] Verify option inherits disabledness from disabled optgroup, but not merely from disabled select.
- [x] Verify optgroup state is not incorrectly inherited from its containing select.
- [x] Fix implementation: `:disabled` on `option` now derives from its own disabled attribute or its containing disabled `optgroup`; `optgroup` no longer inherits disabledness from its containing `select`.
- [x] Keep nested `fieldset` state attribute-based while disabledness still propagates to its descendant controls.
- [ ] Run focused/full CGO-disabled tests, vet, and exact-head CI; record platform results.

## Scope

Static markup matching only. Runtime form-control state changes are out of scope.

## Status

- Updated `css.go` and replaced the misleading `TestCSSDisabledOptionAndOptgroupInheritSelectState` with `TestCSSDisabledOptionAndOptgroupStateIsIndependentOfSelect`.
- Added `TestCSSDisabledPseudoClassApplicabilityAndFieldsetLegendBoundary`.
- Implementation commit: [defa50eb](https://github.com/jilieryuyi/go-headless/commit/defa50ebdb658b95c86fdc61fcf51c0c43de1112).
- Regression-test commit: [9b5d0066](https://github.com/jilieryuyi/go-headless/commit/9b5d00667b8fc200681d6f3954da66a1a78a22ff).
- Nested-fieldset implementation follow-up: [f8bd5959](https://github.com/jilieryuyi/go-headless/commit/f8bd5959e654e68c8c6a03ae3ff50c284c1ad7ae).
- Nested-fieldset regression follow-up: [aec20aba](https://github.com/jilieryuyi/go-headless/commit/aec20aba136fee1f2f79eca956fee0ca3b5686e6).
- Exact-head push workflow lookup returned no run; tests/vet have not been executed in this environment. Validation remains pending.
