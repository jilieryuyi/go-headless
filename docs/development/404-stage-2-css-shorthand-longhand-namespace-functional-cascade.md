# Stage 404 — CSS shorthand/longhand cascade and namespace-functional integration

## Goal

Strengthen cascade behavior where shorthand expansion creates longhand candidates, including interactions between stylesheet and inline declarations, importance, declaration order, and namespace-aware functional selectors.

## Planned changes

- Verify inline `margin` shorthand overrides normal stylesheet longhand declarations through inline specificity.
- Verify stylesheet longhand `!important` beats inline normal shorthand, while inline important shorthand beats stylesheet important longhand.
- Verify shorthand/longhand source order and importance are preserved within a declaration block, including declarations after a shorthand.
- Verify namespace-qualified SVG/MathML selectors nested in `:is()`, `:where()`, and `:not()` feed the expected cascade and specificity in an integrated document.
- Keep all CSS tests in root `css_test.go`; scan for duplicate test function declarations.
- Modify `css.go` only if regression tests expose an implementation defect.

## Progress

- [x] Audit declaration parsing/expansion: shorthand and expanded longhands retain importance; `setCSSDeclaration` protects an earlier important declaration from a later normal declaration.
- [x] Audit computed-style candidate ordering: important precedes specificity; inline specificity participates per expanded property.
- [x] Added `TestCSSShorthandLonghandCascadeAcrossInlineAndStylesheetDeclarations` and `TestCSSNamespaceFunctionalSelectorsParticipateInIntegratedCascade` in root `css_test.go` (test commit `131fa9a`).
- [x] Audited the expanded-longhand candidate path; no implementation defect was identified by inspection, so `css.go` remains unchanged pending executable test evidence.
- [ ] Record exact-head Go CI and CSS fuzz status. Local Go test/vet have not been run in this environment. CI does not block Stage 405.

## Status

IMPLEMENTED; VALIDATION PENDING.
