# Stage 256 — CSS required radio-group validity

## Goal

Make static `:valid` and `:invalid` matching respect the group-level missing-value rule for required radio buttons.

## Plan and progress

- [x] Audit required-control validity behavior for radio inputs.
- [x] Determine whether any radio in the same group is required.
- [x] Treat the entire group as value-missing when it has a required member and no checked member.
- [x] Reuse tree-root and form-owner grouping, including explicit `form` attributes.
- [x] Add colocated tests for shared validity, checked-group recovery, different forms, and explicit form ownership.
- [ ] Run focused/full tests, vet, and cross-platform CI.
- [ ] Review disabled members, empty names, and runtime checkedness limitations.

## Scope and limitations

This is based on static `required` and `checked` content attributes. Script-driven checkedness, dynamic form-owner changes, and shadow-tree grouping are outside the parser's static model. Controls barred from constraint validation continue to be handled by the existing candidate check.

## Files

- `css.go`: radio-group missing-value helper integrated into static validity.
- `css_radio_validity_test.go`: colocated radio validity regressions.
- `docs/development/256-stage-2-css-required-radio-group-validity.md`: this record.

## Verification

- Implementation and tests committed; local Go execution is unavailable in this GitHub-only editing session.
- Exact-head CI validation: pending.

## Status

- Implementation and regression tests committed; validation pending.
