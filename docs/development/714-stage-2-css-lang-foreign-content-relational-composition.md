# Stage 714 — CSS :lang() composition across HTML and foreign-content namespaces

**Status: IN PROGRESS — plan archived before implementation**

## Context

Existing tests cover :lang() inheritance on foreign elements and HTML/XML language-attribute name handling independently. Stage 713 covers :has() and filtered nth-child composition on HTML fixtures. The next increment combines these dimensions to guard against namespace-specific language lookup regressions inside relational and filtered structural matching.

## Scope and acceptance criteria

- [ ] Cover SVG descendants inheriting language from foreign and HTML ancestors.
- [ ] Cover exact-case foreign `lang`, XML-namespaced `xml:lang`, and explicit empty language reset.
- [ ] Exercise the language cases through `:has()`, `:nth-child(... of :lang(...))`, and `:nth-last-child(...)`.
- [ ] Verify HTML case-insensitive attribute-name handling does not leak into SVG.
- [ ] Verify cascade and selector serialization preserve matching behavior.
- [ ] Keep all CSS tests beside implementation in root `css_test.go`; production changes require a reproduced defect.
- [ ] Track exact-head Go test/vet and bounded CSS fuzz independently; CI outcomes do not block further work.

## Implementation plan

1. Audit existing foreign-content :lang() tests and Stage 713 composition fixtures.
2. Add a focused mixed HTML/SVG fixture covering inherited, overridden, and empty language values.
3. Assert relational matching, filtered sibling positions, cascade, and serialization.
4. Make the smallest production correction only if a regression test demonstrates a defect.
5. Update the master plan, roadmap, and this stage record with exact commit and validation outcomes.

## Progress

- [x] Audited existing foreign-content language attribute and inheritance tests.
- [x] Confirmed Stage 713 composition tests are colocated in root `css_test.go`.
- [x] Archived Stage 714 plan before implementation.
- [x] Added `TestCSSLangForeignContentComposesThroughHasAndNthFilters` to root `css_test.go` (latest test commit `63593978f308963ee09facd5333d1603a1f75b2f`).
- [x] Reviewed namespace-aware language lookup paths; no production defect has yet been demonstrated, so production code remains unchanged.
- [ ] Record exact-head Go test/vet and fuzz outcomes; no workflow run is visible for the latest test commit.
