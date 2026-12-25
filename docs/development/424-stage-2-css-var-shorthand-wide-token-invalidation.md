# Stage 424 — CSS variable-backed shorthand CSS-wide token invalidation

## Goal

Ensure CSS-wide keywords that appear as components of a multi-token custom-property substitution do not gain CSS-wide semantics on individual longhands produced by shorthand expansion.

## Planned changes

- Add regressions for substituted `inherit`, `initial`, and `unset` tokens mixed with ordinary components in supported box-model shorthands.
- Verify invalid substituted shorthand values are rejected before any longhand candidates are expanded.
- Preserve authored standalone CSS-wide keyword behavior and valid shorthand expansion.
- Keep tests in root `css_test.go`; make the smallest shared computed-candidate validation fix.
- Track Go CI and CSS fuzz independently. CI does not block Stage 425.

## Progress

- [x] Stage 423 added post-substitution component-count validation for supported box-model shorthands.
- [x] Add `TestCSSVarBoxModelShorthandRejectsMixedCSSWideKeywordsBeforeExpansion` in root `css_test.go` (`1870aaf`), covering `inherit`, `initial`, and `unset` mixed with ordinary components, plus valid shorthand expansion.
- [x] Reproduced that substituted shorthand values were expanded into longhand candidates before the full shorthand value was validated, allowing CSS-wide tokens to gain unintended per-longhand semantics.
- [x] Validate substituted shorthand values before expansion and reject CSS-wide keyword components in multi-component box-model shorthand values (`a772207`).
- [ ] Go CI [50422404944](https://github.com/jilieryuyi/go-headless/actions/runs/50422404944) and CSS fuzz [50422404960](https://github.com/jilieryuyi/go-headless/actions/runs/50422404960) queued; local Go tests/vet not run. CI does not block Stage 425.

## Status

IMPLEMENTED; VALIDATION PENDING.
