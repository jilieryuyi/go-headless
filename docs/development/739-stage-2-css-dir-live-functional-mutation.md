# Stage 739 — CSS :dir() live mutation with functional and relational selectors

**Status: PLAN ARCHIVED — regression tests in progress**

## Context

Stage 738 verifies that direct `:dir()` matching reflects mutations to text, input values, and inherited `dir` attributes. CSS selectors can also compose directionality through `:is()`, `:not()`, `:has()`, and filtered structural selectors. This stage ensures those composed selectors are reevaluated against the current DOM rather than retaining stale match state after directionality changes.

## Scope and acceptance criteria

- [ ] Verify `:is(:dir())` changes match after the target element's text direction changes.
- [ ] Verify `:not(:dir())` changes match after directionality changes.
- [ ] Verify ancestor `:has(> child:dir())` changes when a child's auto direction changes.
- [ ] Verify `:nth-child(... of :dir())` uses the current directionality after mutation.
- [ ] Keep tests in root `css_test.go`; production changes only if stale composed-selector behavior is reproduced.
- [ ] Verify exact-head Go Test/Vet on Ubuntu, macOS, Windows and bounded CSS fuzz independently.

## Implementation plan

1. Add a parent with multiple `dir=auto` children and selectors using functional, relational, and filtered structural composition.
2. Mutate a text node from LTR to RTL and back, asserting selectors before and after each change.
3. Correct matching only if the current DOM state is not reflected.
4. Keep all regressions colocated in root `css_test.go`.
5. Update master plan, roadmap, and this record with commits and CI outcomes.

## Progress

- [x] Archived Stage 739 plan before implementation.
- [ ] Add colocated composed-selector mutation regressions.
- [ ] Record exact-head CI and fuzz outcomes.

CI failures or delays do not block unrelated development increments.
