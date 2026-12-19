# Stage 446 — CSS variable substitution and CSS-wide rollback keywords

## Goal

Ensure CSS-wide keywords introduced by `var()` substitution do not retroactively acquire cascade-wide semantics, and invalid computed shorthand values consistently apply unset behavior to the modeled longhands.

## Planned changes

- Cover `revert` and `revert-layer` produced by direct custom-property substitution and fallback substitution.
- Verify affected shorthand longhands do not retain lower-priority declarations or expose the substituted keyword as a computed value.
- Cover supported `margin`, `padding`, `border-width`, and `overflow` shorthand expansion where applicable.
- Preserve declaration importance, specificity, and source order when applying invalid-at-computed-value unset behavior.
- Keep tests in root `css_test.go`; modify `css.go` only where regression tests demonstrate a defect.
- CI does not block Stage 447.

## Progress

- [x] Audit shows the invalid-var shorthand guard handles `inherit`, `initial`, and `unset`, but does not explicitly reject substituted `revert` / `revert-layer`.
- [ ] Add regression coverage for direct custom-property and fallback substitution.
- [ ] Fix any demonstrated computed-value handling gap.
- [ ] Record local test/vet evidence when available.
- [ ] Record exact-head Go CI and CSS fuzz results independently.

## Status

PLANNED.
