# Stage 539 — Comment-aware namespace bindings inside functional selectors

## Goal
Verify namespace-qualified attribute selectors remain correctly bound when comment separators occur inside nested functional pseudo-class arguments.

## Scope
- Cover comment-adjacent namespace separators inside :is(), :where(), and :not().
- Cover :nth-child(An+B of ...) filters containing comment-bearing qualified attributes.
- Cover nested :has() relative selectors that combine namespace-qualified element and attribute selectors.
- Verify matching and computed-style cascade for namespaced and unqualified attributes.
- Keep tests in root css_test.go; change production code only for a demonstrated defect.

## Progress
- [x] Inspected existing namespace propagation tests for :is(), :where(), :not(), :nth-child(), and :has().
- [ ] Add nested functional-selector namespace/comment regression cases.
- [ ] Fix any demonstrated production defect, if present.
- [ ] Run focused/full Go tests and vet.
- [ ] Inspect exact-commit Go and CSS Fuzz CI; failures/queue delays do not block Stage 540.
- [ ] Archive outcomes and update roadmap.

## Status
PLANNED.
