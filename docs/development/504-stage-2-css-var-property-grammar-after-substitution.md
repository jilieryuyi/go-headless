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
- [x] Invalid substituted shorthand declarations now apply unset values to their controlled longhands with the original cascade metadata; synthetic shorthand convenience keys are removed where applicable.
- [x] Updated invalid shorthand regressions to assert CSS unset behavior and check only the relevant shorthand key.
- [x] Corrected escaped `revert` fallback fixtures to use a single CSS backslash.
- [x] Allowed authored single CSS-wide keywords through shorthand grammar validation and rejected mixed wide-keyword components.
- [x] Added the modeled initial transparent `background-color` value for invalid empty substitutions.
- [x] Repaired missing elements in shorthand integration fixtures and aligned invalid border shorthand expectations.
- [x] Go [50438696144](https://github.com/jilieryuyi/go-headless/actions/runs/50438696144) no longer reports overflow, box-model shorthand, authored CSS-wide keyword, inheritance, or empty background-color regressions. Remaining failures were in comment parsing and var dependency fixtures.
- [ ] Record CSS Fuzz [50437478389](https://github.com/jilieryuyi/go-headless/actions/runs/50437478389) result.

## Status

TARGETED VAR-SHORTHAND REGRESSIONS PASS; FULL CI STILL HAS UNRELATED FAILURES.
