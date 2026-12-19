# Stage 504 — Defer property grammar validation for var()-backed declarations

## Goal

Declarations containing a valid `var()` function must survive parsing based on structural component-value validity. Property-specific grammar cannot be evaluated until custom-property substitution has completed. The computed-value stage remains responsible for rejecting invalid substituted values and applying shorthand unset behavior.

## Planned changes

- Skip eager property-specific value validation only when a real `var()` function is present.
- Continue validating declaration structure, malformed delimiters, strings, and escapes at parse time.
- Preserve eager property grammar validation for declarations without `var()`.
- Verify overflow shorthand/longhands and margin/padding/border-width component counts after substitution.
- Keep all CSS regressions in root `css_test.go`, beside `css.go`.
- Record focused/full tests, vet, and exact-head Go/CSS Fuzz results. CI failures do not block Stage 505.

## Progress

- [x] Reviewed Go run [50437292697](https://github.com/jilieryuyi/go-headless/actions/runs/50437292697); remaining failures include variable-backed overflow shorthand/longhands and box-model component-count validation.
- [x] Identified the likely shared cause: `parseCSSDeclarationsWithoutCommentRemoval` calls `validCSSPropertyValue` before substitution even when the value contains `var()`, causing valid placeholder forms such as `overflow: var(--axes)` to be rejected too early.
- [x] Updated `parseCSSDeclarationsWithoutCommentRemoval` to retain structurally valid var()-backed declarations and defer property-specific grammar checks.
- [x] Kept eager validation unchanged for declarations without `var()`.
- [x] Added `TestCSSVarBackedDeclarationsDeferPropertyGrammarValidation` in root `css_test.go`.
- [x] Invalid substituted shorthand declarations no longer synthesize longhand candidates; this preserves independent longhands and avoids exposing synthetic margin/padding shorthand defaults.
- [x] Updated invalid shorthand regressions to assert CSS unset behavior: invalid substituted shorthand longhands take initial/unset values, and synthetic shorthand defaults are checked only for the shorthand under test.
- [x] Corrected escaped `revert` fallback fixtures to use a single CSS backslash.
- [ ] Verify the corrected Stage 504 tests in the latest exact-head Go run; earlier run [50437721054](https://github.com/jilieryuyi/go-headless/actions/runs/50437721054) predates these fixture corrections.
- [ ] Record CSS Fuzz [50437478389](https://github.com/jilieryuyi/go-headless/actions/runs/50437478389) result.

## Status

IMPLEMENTED; CI VALIDATION PENDING.
