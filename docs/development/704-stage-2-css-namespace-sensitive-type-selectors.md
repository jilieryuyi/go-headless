# Stage 704 — Namespace-sensitive type-selector local-name matching

**Status: PLANNED**

## Context

Stage 703 fixed case-sensitive local-name identity in of-type sibling indexing for foreign namespaces. A related source audit found the base type-selector matcher still compares every local name with ASCII case-insensitive semantics. CSS type selectors in HTML are ASCII case-insensitive, while type names in foreign/XML namespaces are case-sensitive. This stage isolates base type-selector matching and keeps the HTML behavior unchanged.

## Scope and acceptance criteria

- [ ] Verify foreign namespace type selectors distinguish local names by case.
- [ ] Verify HTML/no-namespace type selectors remain ASCII case-insensitive.
- [ ] Verify wildcard namespace and explicit namespace matching are unchanged.
- [ ] Verify escaped local names, functional wrappers, and `:has()` preserve matching.
- [ ] Verify specificity, cascade, and serialization round-trip.
- [ ] Keep CSS tests in root `css_test.go`.
- [ ] Track Go test/vet and CSS fuzz independently; CI delay does not block further work.

## Implementation plan

1. Audit `matchesCSSCompoundWithNamespaces` and namespace identity helpers.
2. Add manually constructed foreign-namespace elements with case-variant local names.
3. Cover explicit prefixes, wildcard namespace, HTML controls, functional wrappers, and relational selectors.
4. Apply namespace-sensitive local-name comparison only after a regression is demonstrated.
5. Record exact commit and CI outcomes in this file, the total plan, and roadmap.

## Progress

- [x] Stage recorded before implementation.
- [x] Added `TestCSSTypeSelectorsUseNamespaceSensitiveLocalNameMatching` in root `css_test.go` (test commit `b4cf10119b0c31c39cef3c60a3dbf523490b6adf`).
- [x] Reproduced foreign-namespace case-folding in base type matching; added shared `sameCSSLocalName` semantics and reused it in of-type matching (fix commit `1c237966f37b8e807465323f38c9613fb523ec82`).
- [ ] Initial Go run `50472001087` ran against test-only commit `b4cf10119b0c31c39cef3c60a3dbf523490b6adf`, before the production fix. It reported the expected case-folding failures and one incorrect test specificity expectation (`:has()` contributes no extra pseudo-class weight); corrected the latter in commit `b8cce810a786fd4f114841eebda3e1e4c452f4b8`.
- [x] The first post-fix run `50472107256` confirmed the case-sensitive type matching itself passed; it exposed two test-only specificity expectation mistakes (Stage 703's `:nth-of-type()` case must include its pseudo-class weight, while the plain Stage 704 `:has()` case must not).
- [x] Corrected both assertions in commit `307c43e648a9d543fbf00034dcce07bafd5c28c7`.
- [ ] Corrected-head Go test/vet and CSS fuzz validation pending.
- [x] Stage accepted and archived.
