# Stage 196 — CSS escaped functional pseudo-class identifiers

## Goal

Extend escaped pseudo-class identifier coverage to functional pseudo-classes and nested selector-list contexts, including malformed escape handling.

## Plan and progress

- [x] Audit functional pseudo dispatch and existing selector/Fuzz coverage.
- [x] Add DOM-level regressions for escaped `:is()`, `:not()`, and `:nth-child()` names.
- [x] Cover escaped functional names nested inside another functional selector.
- [x] Add malformed escaped function-name cases and escaped functional names to selector parser Fuzz corpus.
- [ ] Verify focused/full tests, vet, three-platform CI, and selector fuzz; record exact-head results.

## Findings

- Functional pseudo-class dispatch shares the escaped-identifier normalization path added in Stage 195, but current regressions only cover escaped `:root`.
- This leaves a meaningful integration gap: escaped names must be decoded before the parser chooses each functional grammar, including recursive selector-list parsing.
- No additional production defect is asserted before regression tests exercise these paths.

## Implementation

- Added `TestCSSSelectorEscapedFunctionalPseudoClassIdentifiers` to root `css_test.go`.
- DOM-level cases cover escaped `:is()`, `:not()`, and `:nth-child()` identifiers, plus an escaped `:is()` containing an escaped nested `:not()`.
- Negative cases cover incomplete hex escapes and unsupported decoded function names.
- Extended `FuzzCSSSelectorParserDeterminism` with escaped functional pseudo-class spellings to exercise tokenizer and parser stability.
- No production change was needed: Stage 195's common escaped identifier dispatch correctly normalizes these functional names; this stage closes the recursive integration coverage gap.

## Verification

- Regression test commit: `294a49ed1d8fea9e7639f6af59a5f30b5e4cdcd9`.
- Fuzz seed commit: `f556d761b82e5646e3c6a012811e4a8c3e29e3e8`.
- Exact-head Go CI and CSS selector Fuzz pending. Local Go tests/vet were not run in this GitHub-only editing session.
