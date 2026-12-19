# Stage 703 — Namespace-sensitive type identity in of-type structural selectors

**Status: PLANNED**

## Context

The CSS matcher has namespace-aware sibling filtering for `:nth-of-type()` and related structural pseudo-classes. Source review shows local-name comparison currently uses ASCII case-insensitive comparison even for elements in non-HTML namespaces. XML-derived element names are case-sensitive, so differently cased names in the same foreign namespace must not share an of-type sibling index. This stage isolates that behavior without broadening into unrelated type-selector parsing changes.

## Scope and acceptance criteria

- [ ] Verify same-namespace foreign elements with differently cased local names are distinct of-types.
- [ ] Verify forward/reverse nth-of-type and first/last/only-of-type boundaries.
- [ ] Verify HTML-namespace type identity remains ASCII case-insensitive.
- [ ] Verify different namespaces remain distinct regardless of local-name equality.
- [ ] Cover nested `:has()`, specificity, cascade, and serialization round-trip.
- [ ] Keep all CSS tests in root `css_test.go`; production changes only for reproduced failures.
- [ ] Track Go test/vet and CSS fuzz independently; do not block follow-on work on CI delays.

## Implementation plan

1. Audit both filtered sibling-index paths: nth-of-type and non-nth of-type structural pseudo-classes.
2. Add manually constructed namespace fixtures with case-variant local names and HTML controls.
3. Add regression coverage for forward/reverse indices, edge pseudos, nested relational matching, and cascade.
4. Apply a shared namespace-aware local-name equality rule if the tests reproduce the defect.
5. Record exact commit and CI outcomes in this file, the total plan, and roadmap.

## Progress

- [x] Stage recorded before implementation.
- [ ] Regression tests committed.
- [ ] Production fix committed (if required).
- [ ] Go test/vet and CSS fuzz results recorded.
- [ ] Stage accepted.
