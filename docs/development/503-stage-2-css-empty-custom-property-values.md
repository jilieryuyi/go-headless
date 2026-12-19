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
- [x] Preserve empty/whitespace-only custom-property declarations in `parseCSSDeclarationsWithoutCommentRemoval`; empty ordinary declarations remain discarded.
- [x] Treat empty results from ordinary-property `var()` substitution as invalid at computed-value time so modeled initial/inherited values remain in place.
- [x] Added `TestParseCSSDeclarationsPreservesEmptyCustomProperties` in root `css_test.go`.
- [ ] Run focused/full tests and vet; no local Go execution evidence is available in this workflow.
- [ ] Record exact-head Go and CSS Fuzz CI for the latest code/test head.

## Status

IMPLEMENTED; VALIDATION PENDING.
