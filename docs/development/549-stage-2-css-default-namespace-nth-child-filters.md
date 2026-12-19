# Stage 549 — Default namespace propagation through nested nth-child filters

## Goal
Verify a stylesheet's default element namespace is consistently propagated through `:nth-child()` / `:nth-last-child()` `of` selector lists, including nested functional pseudo-classes.

## Scope
- Exercise `:nth-child(2 of :is(rect))` with HTML and foreign-namespace siblings interleaved.
- Exercise `:nth-last-child(1 of :where(rect))` to cover reverse counting and nested functional filters.
- Verify default element namespace filtering applies to type selectors in the `of` clause, while attribute-only filters remain namespace-agnostic as required.
- Keep all CSS regressions in root `css_test.go`; change production code only if a test demonstrates a defect.

## Progress
- [x] Inspected `matchesCSSNthPseudo` and confirmed namespace/default-namespace context is copied into `of` selector candidates.
- [ ] Add stylesheet-level interleaved sibling regression cases.
- [ ] Add an attribute-only `of` filter control case.
- [ ] Fix production behavior only if a regression demonstrates a defect.
- [ ] Run focused/full Go tests and vet; inspect exact-head Go and CSS Fuzz runs.
- [ ] Continue Stage 550 regardless of CI queue/failure.

## Acceptance
- Nested `:is()` / `:where()` filters inherit the stylesheet default namespace.
- HTML siblings do not contribute to the index of unprefixed type selectors when a default namespace is active.
- Attribute-only filters do not accidentally inherit the element default namespace.

## Status
PLANNED.
