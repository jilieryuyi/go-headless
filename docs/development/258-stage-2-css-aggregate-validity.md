# Stage 258 — Aggregate form and fieldset validity

## Goal

Extend static `:valid` and `:invalid` matching from individual controls to form and fieldset aggregate state.

## Plan and progress

- [x] Audit HTML aggregate validity behavior for form and fieldset elements.
- [x] Evaluate form validity across controls whose form owner is the form, including external `form`-associated controls.
- [x] Evaluate fieldset validity across descendant constraint-validation candidates.
- [x] Exclude disabled and otherwise barred controls from aggregate invalidity.
- [x] Add colocated tests for invalid/valid forms, external controls, unowned controls, and fieldset descendants.
- [ ] Run focused/full tests, vet, and cross-platform CI.
- [ ] Review nested fieldsets and complex form-owner/parser edge cases.

## Scope and limitations

Aggregate state is derived from static attributes and the repository's parsed tree. Runtime value edits, dynamic form reassociation, and browser validation UI state are not observable. Form ownership is resolved using the existing static helper.

## Files

- `css.go`: aggregate validity evaluation for form and fieldset.
- `css_validity_container_test.go`: colocated aggregate validity tests.
- `docs/development/258-stage-2-css-aggregate-validity.md`: this record.

## Verification

- Implementation and regression tests committed; local Go execution is unavailable in this GitHub-only editing session.
- Exact-head CI validation: pending.

## Status

- Implementation and regression tests committed; validation pending.
