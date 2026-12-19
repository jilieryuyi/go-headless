# Stage 503 — Preserve explicitly empty custom-property values

## Goal

Fix the CSS custom-property distinction between an explicitly empty token stream and an absent/invalid declaration. Earlier Go CI evidence reported that `--empty` was missing and that empty `var()` substitution did not retain the expected computed behavior.

## Planned changes

- Trace declaration splitting and parsing for custom-property declarations whose value is empty or whitespace-only.
- Preserve a present empty custom property without accepting empty ordinary property declarations.
- Verify inheritance, `var(--empty)`, empty fallback behavior, and local overrides.
- Keep all CSS regression tests in root `css_test.go`, beside `css.go`.
- Record focused/full test and vet evidence plus exact-head Go and CSS Fuzz CI. CI failures do not block Stage 504.

## Progress

- [x] Reviewed Stage 501 CI logs; identified failures in `TestCSSVarEmptyFallbackAndPresentEmptyCustomProperty` and `TestCSSVarEmptySubstitutionDoesNotExpandShorthandsOrOverrideLonghands`.
- [x] Confirmed `parseCSSDeclarationsWithoutCommentRemoval` currently drops all declarations when `value == ""`, including custom properties.
- [ ] Implement the narrow parser correction and add targeted tests.
- [ ] Record exact-head validation and next-stage handoff.

## Status

PLANNED.
