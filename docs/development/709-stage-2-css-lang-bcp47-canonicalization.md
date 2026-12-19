# Stage 709 — BCP 47 canonicalization for CSS :lang()

**Status: PLANNED**

## Context

Stage 708 implements RFC 4647 extended filtering, but Selectors Level 4 additionally requires language tags and ranges to be canonicalized and converted to extlang form before filtering. The repository already depends on golang.org/x/text indirectly, which provides BCP 47 parsing and canonicalization. This stage verifies whether that package can supply the required normalization without changing the project's public API or introducing excessive rejection of valid-but-unregistered subtags.

Reference: https://www.w3.org/TR/selectors-4/#lang-pseudo

## Scope and acceptance criteria

- [ ] Canonicalize BCP 47 language tags before matching, including extlang and deprecated-tag preferred values.
- [ ] Canonicalize fixed subtags in language ranges while preserving wildcard positions and RFC 4647 extended-filtering behavior.
- [ ] Preserve script/region/variant/extension distinctions unless BCP 47 canonicalization requires a transformation.
- [ ] Ensure syntactically malformed tags never match; determine and test behavior for valid but unregistered subtags.
- [ ] Preserve empty-range, universal wildcard, namespace-sensitive attribute lookup, precedence, and inheritance behavior from earlier stages.
- [ ] Add direct and functional selector tests, specificity, cascade, and serialization coverage in root css_test.go.
- [ ] Keep the dependency version aligned with the existing x/text version; update go.mod directness only if imported directly.
- [ ] Track Go test/vet and CSS fuzz independently.

## Implementation plan

1. Inspect x/text v0.23 language parsing and BCP47 canonicalization behavior for aliases, extlangs, and unknown subtags.
2. Add failing tests for deprecated language aliases, extlang forms, and suppress-script canonicalization.
3. Implement a helper that canonicalizes tags and non-wildcard range portions without losing wildcard structure.
4. Add malformed/unknown-subtag boundary tests and document any intentional compatibility decisions.
5. Verify all Stage 708 matching behavior remains unchanged.
6. Record commits and CI outcomes in this file, the total plan, and roadmap.

## Progress

- [x] Stage plan archived before implementation.
- [ ] x/text behavior verified against repository version.
- [ ] Regression tests committed.
- [ ] Canonicalization implementation committed.
- [ ] Go test/vet and CSS fuzz results recorded.
- [ ] Stage accepted.
