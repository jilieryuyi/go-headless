# Stage 255 — CSS :default form-owner boundaries

## Goal

Audit and correct static `:default` matching for submit buttons whose form owner is established through the `form` attribute, including controls outside the form element.

## Plan and progress

- [x] Audit `:checked`, `:default`, `:valid`, and `:invalid` handling.
- [x] Reuse static form-owner resolution for default submit button selection.
- [x] Select the first submit button associated with a form in tree order, rather than only searching descendants of the form element.
- [x] Preserve default checked checkbox/radio and selected option matching.
- [x] Add colocated tests for explicit form association, separate forms, non-submit controls, and checked/selected defaults.
- [ ] Run focused/full tests, vet, and cross-platform CI.
- [ ] Continue auditing constraint-validation applicability and static-value limitations.

## Findings and scope

The previous default-submit-button search only traversed descendants of the nearest ancestor form. It missed submit buttons associated through an explicit `form` attribute and located outside the form subtree. The matcher now resolves the form owner and searches the document tree in order for the first associated submit button.

The matcher remains a static-markup approximation: checkedness, selectedness, and form ownership changes made by script are not observable.

## Files

- `css.go`: default submit button selection by form owner.
- `css_default_test.go`: colocated regressions.
- `docs/development/255-stage-2-css-default-form-owner-boundaries.md`: this record.

## Verification

- Implementation and tests committed; local Go execution is unavailable in this GitHub-only editing session.
- Exact-head CI validation: pending.

## Status

- Implementation and regression tests committed; validation pending.
