# Stage 702 — Document-root :scope semantics through functional selectors

**Status: PLANNED**

## Context

The selector engine implements `:scope` as the document element. Existing CSS tests cover many structural and functional pseudo-classes, but do not directly lock down document-root scope behavior when nested in `:is()`, `:where()`, and `:not()`, or when a relative query is evaluated by `:has()`.

## Scope and acceptance criteria

- [ ] Verify only the document element matches `:scope` in document-root matching.
- [ ] Verify `:is(:scope)`, `:where(:scope)`, and `:not(:scope)` preserve the same scope identity.
- [ ] Verify `:has()` descendant/child branches do not incorrectly treat each candidate descendant as a new scope root.
- [ ] Verify specificity, cascade behavior, and selector serialization round-trip/idempotence.
- [ ] Keep CSS regressions in root `css_test.go`; change `css.go` only for a demonstrated defect.
- [ ] Track exact-head Go test/vet and bounded CSS fuzz independently.

## Implementation plan

1. Audit `matchesCSSStructuralPseudo` and functional selector matching for `:scope` propagation.
2. Add a focused document fixture covering direct, nested, and relational scope behavior in root `css_test.go`.
3. Verify matching, negative cases, specificity, cascade, and serialization.
4. Run exact-head Go test/vet and CSS fuzz; keep subsequent work moving if CI is delayed.
5. Update the total plan, roadmap, and this record with exact outcomes.

## Progress

- [x] Stage scope recorded before implementation.
- [ ] Regression tests committed.
- [ ] Production fix (only if required by a demonstrated defect).
- [ ] Exact-head Go test/vet and bounded CSS fuzz results recorded.
- [ ] Stage accepted.
