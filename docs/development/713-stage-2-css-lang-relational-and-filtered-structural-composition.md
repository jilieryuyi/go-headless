# Stage 713 — CSS :lang() composition with relational and filtered structural selectors

**Status: IN PROGRESS — plan archived before implementation**

## Context

The repository has broad direct :lang(), inheritance, BCP 47 extended-filtering, :is(), :where(), and :not() coverage. The next gap is composition through relational and filtered structural selectors, where language inheritance is evaluated on descendant candidates and then affects an ancestor or sibling-filter result.

## Scope and acceptance criteria

- [x] Verify `:has()` can match an ancestor based on descendants whose effective language is inherited, explicitly overridden, or explicitly empty.
- [x] Verify `:nth-child(... of :lang(...))` filters siblings using each candidate's effective language.
- [x] Verify explicit empty language stops inherited language within both compositions.
- [x] Verify nested functional composition, specificity, serialization round-trip, and cascade.
- [ ] Keep all CSS tests beside implementation in root `css_test.go`; do not change production code without a reproduced defect.
- [ ] Track Go test/vet and bounded CSS fuzz independently; CI outcomes do not block the next increment.

## Implementation plan

1. Inspect existing :lang(), :has(), and nth-child filtered selector tests.
2. Add focused fixtures covering inherited, overridden, and explicitly empty language values.
3. Assert matching and filtered sibling indices, plus serialization/specificity/cascade integration.
4. Correct production behavior only if a new regression test exposes a defect.
5. Update the total plan, roadmap, and this stage record with commit and CI outcomes.

## Progress

- [x] Audited existing :lang() inheritance, extended-range, functional selector, and cascade coverage.
- [x] Archived Stage 713 plan before implementation.
- [x] Added `TestCSSLangComposesThroughHasAndFilteredNthChild` to root `css_test.go` (test commits `19546b040c702997adc2a76033597c7eed28b3ea`, `6ada017ddd32f9007a5e2c6b4b92120db3dadcb2`, and `e89e66a7271f68fc36a21f6686a424a8648a5a8f`).
- [x] Reviewed the existing :lang(), :has(), and nth-child filtered matcher paths; this increment adds regression coverage only, with no production defect yet demonstrated.
- [ ] Record exact-head Go test/vet and fuzz outcomes; workflow dispatch is not yet visible for the latest test head.
