# Stage 244 — CSS required select implicit default selection

## Goal

Model the static default selectedness of a single-select control when no option has an explicit `selected` attribute, so required validity does not incorrectly treat an ordinary first option as unselected.

## Plan and progress

- [ ] Audit the static HTML select default-selection rule and its interaction with required placeholder options, disabled options/optgroups, `multiple`, and display size.
- [ ] When no option has an explicit selected attribute, apply the bounded default-selection behavior only to a single-line single-select and choose the first eligible option according to the HTML selection rule.
- [ ] Preserve placeholder-label invalidity when the implicitly selected first option is the empty first option.
- [ ] Add colocated root `css_test.go` regressions for ordinary first option, empty placeholder, disabled first option, multiple, and size-greater-than-one cases.
- [ ] Run focused/full tests, vet, cross-platform CI, and bounded CSS fuzzing; record results without blocking later stages.

## Scope

- Static markup only; no dynamic form-control state or script-driven selectedness.
- Keep tests beside CSS implementation in root `css_test.go`.
- Avoid changing behavior for explicit selected attributes.

## Progress log

- Planned after auditing `isCSSStaticallyValidControl`: required select validity currently counts only options carrying an explicit `selected` attribute. A single-select with no such attribute therefore fails even when the browser's default option selection supplies a value.

## Commits

- Plan: pending.
- Implementation: pending.
- Tests: pending.
- Verification: pending.
