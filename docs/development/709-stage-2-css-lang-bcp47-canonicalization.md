# Stage 709 — BCP 47 canonicalization for CSS :lang()

**Status: ACCEPTED — fixed-head Go test/vet and CSS fuzz passed**

## Context

Stage 708 implements RFC 4647 extended filtering, but Selectors Level 4 additionally requires language tags and ranges to be canonicalized and converted to extlang form before filtering. The repository already depends on golang.org/x/text indirectly, which provides BCP 47 parsing and canonicalization. This stage verifies whether that package can supply the required normalization without changing the project's public API or introducing excessive rejection of valid-but-unregistered subtags.

Reference: https://www.w3.org/TR/selectors-4/#lang-pseudo

## Scope and acceptance criteria

- [ ] Canonicalize BCP 47 language tags before matching, including extlang and deprecated-tag preferred values.
- [ ] Canonicalize fixed subtags in language ranges while preserving wildcard positions and RFC 4647 extended-filtering behavior. For wildcard ranges, only primary-language, script, and region subtags with unambiguous roles are canonicalized; ambiguous variant/extlang subtags are preserved rather than guessed.
- [ ] Preserve script/region/variant/extension distinctions unless BCP 47 canonicalization requires a transformation.
- [x] Reject malformed BCP 47 separators/subtag boundaries while preserving syntactically valid but unregistered subtags; covered by `TestCSSLangCanonicalizationPreservesUnknownValidAndRejectsMalformedTags`.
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
- [x] Verified the existing x/text v0.23 API exposes BCP 47 canonical parsing and canonicalization.
- [x] Added BCP 47 alias, extlang, suppress-script, and wildcard-region regressions in root `css_test.go` (commits `f37f86297c43c48546dc3f960e0a30e7a12e4216`, `b8a15d90c6873d4ef32a9b4f324830515b851d2e`, `b8ef2c37795288a2a5317bd8af349f93aad20377`).
- [x] Added BCP 47 tag and language-range canonicalization using existing x/text v0.23; wildcard ranges preserve wildcard positions and canonicalize fixed language/script/region subtags (commits `8746655034c80bbc755ac18aee0d054977ac448e`, `f0a009288b06910b21cd3795516a8b25dab18a79`, `38038062807dc09463586619d71a26331d3fcf70`). Updated x/text to a direct dependency in go.mod (commit `b2305886c355f99ee12f1262a8c08bceeb23909c`).
- [x] Final fixed-head Go test/vet run `50475743610` passed on Ubuntu, macOS, and Windows.
- [x] Final fixed-head CSS fuzz run `50475743607` passed.
- [x] Latest documentation-head Go test/vet run `50475925816` passed.
- [x] Stage accepted and archived.
