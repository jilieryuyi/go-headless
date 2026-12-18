# Stage 248 — CSS required select disabled selected-option validity

## Goal

Separate option selectedness from disabled state when evaluating a required select. A disabled option (including one disabled through its optgroup) can still be selected; required validity should depend on whether a selected option exists and whether it is the placeholder-label option, not on whether that option is enabled.

## Plan and progress

- [ ] Audit explicit selected-option validity and existing disabled-optgroup expectations.
- [ ] Remove disabled-state filtering from explicit selectedness evaluation while preserving placeholder detection.
- [ ] Add colocated root `css_test.go` regressions for selected non-empty disabled options and disabled optgroup options.
- [ ] Update any conflicting expectation to match selectedness semantics.
- [ ] Run full tests, vet, cross-platform CI, and bounded CSS fuzz; do not block further work on CI failures.

## Scope

- Required-select static validity only.
- Keep disabled-state pseudo-class logic unchanged.
- Preserve placeholder, implicit default selection, multiple, and size behavior.
- CSS tests remain in root `css_test.go`.

## Progress log

- Audit found explicit selectedness is currently discarded when `isCSSOptionDisabled` is true, even though disabledness does not erase an option's selectedness. This conflicts with the existing implicit-default path, which already separates disabledness from default selectedness.

## Commits

- Plan: pending.
- Implementation: pending.
- Tests: pending.
- Verification: pending.
