# Stage 196 — CSS escaped functional pseudo-class identifiers

## Goal

Extend escaped pseudo-class identifier coverage to functional pseudo-classes and nested selector-list contexts, including malformed escape handling.

## Plan and progress

- [x] Audit functional pseudo dispatch and existing selector/Fuzz coverage.
- [ ] Add DOM-level regressions for escaped `:is()`, `:not()`, and `:nth-child()` names.
- [ ] Cover escaped functional names nested inside another functional selector.
- [ ] Add malformed escaped function-name seeds to selector parser Fuzz corpus.
- [ ] Verify focused/full tests, vet, three-platform CI, and selector fuzz; record exact-head results.

## Findings

- Functional pseudo-class dispatch shares the escaped-identifier normalization path added in Stage 195, but current regressions only cover escaped `:root`.
- This leaves a meaningful integration gap: escaped names must be decoded before the parser chooses each functional grammar, including recursive selector-list parsing.
- No additional production defect is asserted before regression tests exercise these paths.

## Implementation

Pending.

## Verification

Pending exact-head verification.
