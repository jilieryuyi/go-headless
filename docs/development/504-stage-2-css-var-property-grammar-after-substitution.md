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
- [ ] Implement the narrow validation deferral.
- [ ] Add a colocated parser regression and verify existing computed-style tests.
- [ ] Record exact-head Go/CSS Fuzz outcomes.

## Status

PLANNED.
