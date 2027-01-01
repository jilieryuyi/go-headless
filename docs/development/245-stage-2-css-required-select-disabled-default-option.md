# Stage 245 — CSS required select disabled first-option default selectedness

## Goal

Correct the implicit selectedness model for a single-line single-select: the default option is determined by option order, not by filtering disabled options first. A disabled empty first placeholder remains the default selected option and must keep a required select invalid.

## Plan and progress

- [x] Audit default selectedness separately from whether an option is disabled or eligible for user interaction.
- [x] When there is no explicit selected attribute, choose the first option in the select's option list for single-line single-select default selectedness, including a disabled first option.
- [x] Continue applying disabled-state checks to explicitly selected options as currently modeled; do not broaden this stage beyond implicit selection.
- [x] Add root `css_test.go` regression for a disabled empty first option followed by a non-empty option, and retain the disabled non-empty first-option regression.
- [x] Run `50294718010`: Ubuntu and Windows full tests/vet passed.
- [x] Ubuntu and Windows full tests/vet passed in run `50294718010`.
- [x] All bounded CSS fuzz stages passed in run `50294717936`.
- [ ] macOS remains queued.

## Scope

- Static markup only.
- CSS tests stay colocated in root `css_test.go`.
- No change to multiple selects, size-greater-than-one selects, or explicit selection behavior.

## Progress log

- Follow-up audit found Stage 244's `firstEligibleOption` skips disabled options before deriving the implicit default. Option order determines default selectedness; disabled state is a separate constraint. This can incorrectly bypass a disabled empty first placeholder and report a later non-empty option as selected.

## Commits

- Plan: `eb6e2335f1b075878f71b2f03e4e7ae4b45717ec`.
- Implementation: `b1ceae81e5b0ce7cfd80e3c2bce035c4af80fc97`.
- Tests: `e272b4ba500ec2853428925f48cbb7ca296a238f`.
- Verification: pending; CI triggered after the test commit.
