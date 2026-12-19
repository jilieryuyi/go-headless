# Stage 591 — Prefixed attribute namespaces

## Goal
Verify prefixed attribute names, especially XML namespace attributes, are parsed and matched as namespace-qualified attributes rather than unqualified names containing colons.

## Scope
- `xml|*` attribute namespace aliases and alternate prefixes bound to the XML namespace URI.
- `xml:lang` and `xml:space`-style attributes.
- Literal colon characters in unqualified attribute names versus namespace separators.
- Keep tests in root `css_test.go`; production changes require a demonstrated defect.

## Progress
- [x] Reviewed XML namespace alias handling and prefixed attribute parsing.
- [x] Added `TestCSSPrefixedXMLAttributesAndLiteralColons` to root `css_test.go`.
- [x] Covered XML namespace URI attributes through `xml|` and alternate `language|` prefixes.
- [x] Covered the `xml` namespace alias representation used by the DOM.
- [x] Covered escaped literal-colon names `[xml\\:lang]` and explicit empty-namespace `[|xml\\:space]`, proving they do not cross-match namespace-qualified attributes.
- [x] Added computed-style assertions for namespace-qualified and literal-colon declarations.
- [x] Test commit: `f66ed35f9aef78daa69bdd0c2959bf3b0f0cf500`.
- [ ] Record exact-head Go/CSS Fuzz CI completion and local focused/full Go tests plus vet when an execution environment is available. CI failures/queue delays do not block Stage 592.

## Acceptance
- `xml|lang` matches attributes in the XML namespace.
- Alternate prefixes bound to the same URI match the same XML namespace attributes.
- Unqualified `[xml\\:lang]` remains distinct from the namespace-qualified form.
- Namespace aliases and literal colons do not cross-match.

## Status
REGRESSION TEST COMMITTED; CI/LOCAL TEST VALIDATION PENDING.
