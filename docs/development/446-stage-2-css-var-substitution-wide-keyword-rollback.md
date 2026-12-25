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
- [x] Add `TestCSSVarSubstitutedRollbackKeywordsInvalidateShorthands` in root `css_test.go`.
- [x] Cover fallback-produced `revert` / `revert-layer` for margin, padding, border-width, and overflow, including escaped identifiers supplied by a custom property and fallback.
- [x] Fix `css.go`: use the CSS identifier decoder when detecting a substituted CSS-wide keyword, then apply the existing invalid-at-computed-value unset expansion while retaining cascade metadata.
- [ ] Focused/full tests and vet: not independently run in this environment.
- [ ] Exact current-head Go CI and CSS fuzz: [CSS has relative-selector fuzz 50425936616](https://github.com/jilieryuyi/go-headless/actions/runs/50425936616) in progress; [Go 50425936790](https://github.com/jilieryuyi/go-headless/actions/runs/50425936790) queued. CI does not block Stage 447.

## Status

IMPLEMENTED; VALIDATION PENDING.
