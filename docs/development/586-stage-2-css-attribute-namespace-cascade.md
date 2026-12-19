# Stage 586 — Attribute namespace and escaped-name cascade

## Goal
Audit CSS attribute-selector matching for escaped local names and namespace-qualified attributes, then extend coverage toward functional-pseudo cascade interactions.

## Scope
- Escaped attribute local names.
- Named, wildcard, and empty namespace forms.
- HTML/SVG attribute matching behavior supported by the DOM model.
- Namespace aliases, built-in XML namespace, and unknown prefixes.
- Follow-on: functional pseudo-class attribute specificity in computed-style cascade.
- Keep tests in root `css_test.go`; production changes require a demonstrated regression.

## Progress
- [x] Reviewed `splitCSSAttributeNamespace`, `decodeCSSIdentifier`, and `matchesCSSAttributeSelectorWithNamespaces`.
- [x] Added `TestCSSAttributeNamespaceAndEscapedNameMatching` to root `css_test.go`.
- [x] Covered escaped hyphenated HTML attribute names and HTML ASCII-case-insensitive matching.
- [x] Covered unprefixed, named namespace alias, built-in XML, wildcard namespace, empty namespace, and unknown-prefix matching against HTML/SVG-shaped nodes.
- [x] No production defect demonstrated by the inspected matching path; no production code changed.
- [x] Test commit: `69a129a209c6f713e0c4406f8ee4b70b8f48a5b5`.
- [ ] Inspect exact-head Go/CSS Fuzz CI when runs are available; run focused/full Go tests and vet when an execution environment is available.
- [ ] Continue the functional-pseudo cascade portion before closing Stage 586; CI queue/failure does not block Stage 587.

## Acceptance
- Escaped local names resolve consistently with decoded identifiers.
- Unprefixed attributes match no-namespace attributes only.
- Named prefixes resolve through the namespace map; wildcard and empty prefixes retain their distinct matching semantics.
- Computed-style cascade remains consistent with direct selector matching and specificity rules.

## Status
NAMESPACE MATCHING REGRESSION TESTS COMMITTED; FUNCTIONAL-PSEUDO CASCADE FOLLOW-UP OPEN; CI/LOCAL TEST STATUS PENDING.
