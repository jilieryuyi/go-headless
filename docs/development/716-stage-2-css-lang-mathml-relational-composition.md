# Stage 716 — CSS :lang() MathML relational composition

**Status: IN PROGRESS — plan archived before implementation**

## Context

Stage 714 verified :lang() inheritance and namespace-aware attribute-name behavior through SVG descendants and relational/filtered structural selectors. MathML is a separate HTML foreign-content namespace and should receive the same regression coverage, including XML language attributes and explicit empty-language inheritance resets.

## Scope and acceptance criteria

- [ ] Cover MathML descendants inheriting language from HTML and foreign-content ancestors.
- [ ] Cover exact-case MathML lang and XML-namespaced xml:lang precedence.
- [ ] Verify explicit empty lang blocks inheritance while following siblings inherit again.
- [ ] Exercise :has(), :nth-child(... of :lang(...)), and :nth-last-child(... of :lang(...)).
- [ ] Verify cascade, selector specificity, and serialization round-trip.
- [ ] Keep all CSS tests in root css_test.go; production changes require a reproduced defect.
- [ ] Track exact-head Go Test/Vet and bounded CSS fuzz independently; CI failures do not block development.

## Implementation plan

1. Audit existing MathML namespace and :lang() fixtures.
2. Add a mixed HTML/MathML document fixture with inherited, overridden, XML-namespaced, and empty language declarations.
3. Assert direct, relational, and filtered structural matching, plus cascade and serialization.
4. Correct production behavior only if a regression test reproduces a defect.
5. Update the master plan, roadmap, and this stage record with commit and validation results.

## Progress

- [x] Audited existing namespace-aware :lang() matching and Stage 714 SVG composition coverage.
- [x] Archived Stage 716 plan before implementation.
- [x] Added `TestCSSLangMathMLComposesThroughHasAndNthFilters` to root `css_test.go` (commit `894f8f57431574184ce0b8545068e784612569b3`).
- [x] Audited MathML foreign-content language matching; no production defect has been demonstrated yet.
- [x] Go Test/Vet run `50486925013` passed on Ubuntu, macOS, and Windows.
- [ ] CSS fuzz run `50486925042` initially failed during job setup; failed job retry was accepted and is queued.
