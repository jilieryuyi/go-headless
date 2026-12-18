# Stage 250 — CSS required single-select effective selected option

## Goal

Evaluate required validity for a single-select using its effective selected option rather than treating any selected attribute as sufficient. When malformed or manually constructed DOM contains multiple selected options, placeholder selection must not be masked by another selected option.

## Plan and progress

- [ ] Audit single-select selectedness semantics for multiple selected attributes.
- [ ] Determine and document the effective selected option ordering used by this static DOM model.
- [ ] Update required-select validity to evaluate the effective selection while preserving multiple-select behavior.
- [ ] Add root `css_test.go` regressions for placeholder plus non-empty selected options and multiple-select controls.
- [ ] Run full tests, vet, cross-platform CI, and bounded CSS fuzz; continue regardless of CI failures.

## Scope

- Required select static validity only.
- Preserve option-list traversal boundaries, optgroup behavior, disabledness, placeholder rules, and implicit defaults.
- CSS tests remain in root `css_test.go`.

## Progress log

- Audit found the current required-select code accepts any explicitly selected non-placeholder option. It does not distinguish single-select effective selection when conflicting selected attributes exist.

## Commits

- Plan: pending.
- Implementation: pending.
- Tests: pending.
- Verification: pending.
