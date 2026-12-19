# Stage 410 — CSS var() empty fallback and empty custom-property values

## Goal

Lock down the distinction between an absent custom property with an explicitly empty `var()` fallback and a present custom property whose computed token stream is empty. The latter must not activate the fallback.

## Planned changes

- Add resolver table coverage for `var(--missing,)`, nested empty fallbacks, and a present empty custom property with a non-empty fallback.
- Add computed-style integration coverage to ensure empty substitution is invalid for a value-bearing ordinary property without retroactively applying CSS-wide semantics.
- Verify that a custom property with an empty value remains present and suppresses the fallback when consumed.
- Keep all tests in root `css_test.go`; change `css.go` only if tests expose a defect.

## Progress

- [x] Reviewed `splitCSSVarArguments` and `resolveCSSCustomPropertyWithCycle`; both preserve the distinction between a missing name and a present empty-string value in the resolver path.
- [x] Add `TestCSSVarEmptyFallbackAndPresentEmptyCustomProperty` in root `css_test.go` (`49e39b7`), covering explicit/nested empty fallbacks, present-empty values suppressing fallback, and computed-style invalidation after empty substitution.
- [x] Resolver paths preserve missing-versus-present-empty distinction by inspection; no `css.go` change was justified.
- [ ] Go CI [50420670004](https://github.com/jilieryuyi/go-headless/actions/runs/50420670004) and CSS fuzz [50420669963](https://github.com/jilieryuyi/go-headless/actions/runs/50420669963) are queued for `49e39b7`. Local Go tests/vet have not been run in this environment. CI does not block Stage 411.

## Status

IMPLEMENTED; VALIDATION PENDING.
