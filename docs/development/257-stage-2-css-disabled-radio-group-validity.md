# Stage 257 — Disabled radio-group validity boundaries

## Goal

Verify that radio-group requiredness and each control's constraint-validation eligibility are handled separately, and document the static-only checkbox indeterminate boundary.

## Plan and progress

- [x] Inspect candidate validation and radio-group missing-value evaluation.
- [x] Verify that a disabled/fieldset-disabled required radio still contributes the group's requiredness.
- [x] Verify that disabled radio members are themselves barred from constraint validation.
- [x] Verify that an enabled peer in an unsatisfied required group remains invalid.
- [x] Add colocated regression tests for both directions.
- [x] Add a regression documenting that checkbox `:indeterminate` cannot be inferred from checked/required content attributes.
- [ ] Run focused/full tests, vet, and cross-platform CI.
- [ ] Revisit any behavior flagged by CI or standards review.

## Findings

Radio-group requiredness is a group property, while candidate eligibility is per control. Therefore a disabled required member can establish the group's required constraint, while that disabled member itself remains barred from constraint validation; enabled peers without a checked group member remain invalid.

Checkbox indeterminacy is an IDL/runtime state. Static markup alone cannot determine it, so this matcher intentionally does not infer checkbox indeterminacy from the `checked` or `required` content attributes.

## Files

- `css_radio_validity_test.go`: colocated disabled-member and checkbox-state regressions.
- `docs/development/257-stage-2-css-disabled-radio-group-validity.md`: this record.

## Verification

- Regression tests committed; local Go execution is unavailable in this GitHub-only editing session.
- Exact-head CI validation: pending.

## Status

- Boundary coverage and documentation committed; validation pending.
