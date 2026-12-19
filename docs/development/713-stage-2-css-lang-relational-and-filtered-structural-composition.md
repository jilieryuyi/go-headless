# Stage 713 — CSS :lang() composition with relational and filtered structural selectors

**Status: IN PROGRESS — plan archived before implementation**

## Context

The repository has broad direct :lang(), inheritance, BCP 47 extended-filtering, :is(), :where(), and :not() coverage. The next gap is composition through relational and filtered structural selectors, where language inheritance is evaluated on descendant candidates and then affects an ancestor or sibling-filter result.

## Scope and acceptance criteria

- [ ] Verify `:has()` can match an ancestor based on descendants whose effective language is inherited.
- [ ] Verify `:nth-child(... of :lang(...))` filters siblings using each candidate's effective language.
- [ ] Verify explicit empty language stops inherited language within both compositions.
- [ ] Verify nested functional composition, specificity, serialization round-trip, and cascade where supported.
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
- [ ] Add relational and filtered structural composition regressions.
- [ ] Review matcher behavior and make a minimal production correction only if required.
- [ ] Record exact-head Go test/vet and fuzz outcomes.
