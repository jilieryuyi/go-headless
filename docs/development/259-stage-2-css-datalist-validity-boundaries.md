# Stage 259 — Datalist and nested aggregate validity boundaries

## Goal

Align static constraint-validation candidate detection with the HTML rule that controls inside a datalist are barred from constraint validation, and verify nested/empty aggregate containers.

## Plan and progress

- [x] Audit candidate-validation exclusions against the HTML constraint-validation rules.
- [x] Exclude controls with a datalist ancestor from constraint-validation candidacy.
- [x] Verify datalist descendants match neither `:valid` nor `:invalid`.
- [x] Verify datalist descendants do not invalidate an owning form or ancestor fieldset.
- [x] Verify nested fieldsets both reflect invalid descendant candidates.
- [x] Verify empty fieldsets and fieldsets containing only barred controls match `:valid`.
- [x] Add selector composition coverage using `:not()`.
- [ ] Run focused/full tests, vet, and cross-platform CI.
- [ ] Review remaining barred-from-validation conditions and parser-specific tree behavior.

## Findings

The HTML Standard lists controls with a datalist ancestor among those barred from constraint validation. Such controls are neither valid nor invalid for the validity pseudo-classes, and must not contribute to form/fieldset aggregate invalidity. The candidate check now accounts for this ancestor condition.

Nested fieldsets aggregate all descendant candidates, so an invalid control inside an inner fieldset makes both inner and outer fieldsets match `:invalid`. Empty fieldsets and containers whose controls are all barred match `:valid`.

## Files

- `css.go`: datalist-ancestor exclusion in constraint-validation candidate detection.
- `css_validity_container_test.go`: datalist, nested fieldset, and empty/barred-only regressions.
- `docs/development/259-stage-2-css-datalist-validity-boundaries.md`: this record.

## Verification

- Implementation and regression tests committed. The first exact-head Actions run [50299241531](https://github.com/jilieryuyi/go-headless/actions/runs/50299241531) stopped during Go package setup because a separate CSS test file contained a duplicate package declaration. Stage 260 tracks the correction.
- Exact-head behavioral validation remains pending until the corrected build runs.

## Status

- Implementation, regression tests, and documentation committed; validation pending.
