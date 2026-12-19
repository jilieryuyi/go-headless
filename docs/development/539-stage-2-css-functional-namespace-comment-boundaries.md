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
- [x] Added nested namespace/comment coverage for `:is()`, `:where()`, `:not()`, `:nth-child(of ...)`, and `:has()`.
- [x] Added direct matching assertions for namespaced and unqualified attributes.
- [x] Added computed-style checks for nested functional rules and `:has()` on the parent.
- [ ] Run focused/full Go tests and vet; exact-head workflow lookup is pending.
- [ ] Fix any production defect demonstrated by tests.
- [ ] Inspect exact-commit Go and CSS Fuzz CI; failures/queue delays do not block Stage 540.

## Status
IMPLEMENTED; VALIDATION PENDING.
