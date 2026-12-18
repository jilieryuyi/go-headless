# Stage 245 — CSS required select disabled first-option default selectedness

## Goal

Correct the implicit selectedness model for a single-line single-select: the default option is determined by option order, not by filtering disabled options first. A disabled empty first placeholder remains the default selected option and must keep a required select invalid.

## Plan and progress

- [ ] Audit default selectedness separately from whether an option is disabled or eligible for user interaction.
- [ ] When there is no explicit selected attribute, choose the first option in the select's option list for single-line single-select default selectedness, including a disabled first option.
- [ ] Continue applying disabled-state checks to explicitly selected options as currently modeled; do not broaden this stage beyond implicit selection.
- [ ] Add root `css_test.go` regression for a disabled empty first option followed by a non-empty option, and retain the disabled non-empty first-option regression.
- [ ] Run focused/full tests, vet, cross-platform CI, and bounded CSS fuzz; record failures and continue development independently.

## Scope

- Static markup only.
- CSS tests stay colocated in root `css_test.go`.
- No change to multiple selects, size-greater-than-one selects, or explicit selection behavior.

## Progress log

- Follow-up audit found Stage 244's `firstEligibleOption` skips disabled options before deriving the implicit default. Option order determines default selectedness; disabled state is a separate constraint. This can incorrectly bypass a disabled empty first placeholder and report a later non-empty option as selected.

## Commits

- Plan: pending.
- Implementation: pending.
- Tests: pending.
- Verification: pending.
