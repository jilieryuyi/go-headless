# Stage 515 — Namespace-qualified attribute filters inside structural :has() candidates

## Goal

Verify that attribute namespace bindings remain intact when attribute selectors are evaluated inside :nth-child(of ...) filters that themselves occur in :has() relative selectors.

## Scope and decisions

- Add regression tests beside css.go in root css_test.go.
- Cover xlink-qualified attributes inside direct and nested :is() / :not() filter lists.
- Distinguish xlink, unnamespaced, and unrelated-namespace attributes with the same local attribute name.
- Verify positive and negative :has() matches and sibling filter positions.
- Add specificity assertions for the nested selector composition.
- Modify production code only if a focused test demonstrates a defect.
- CI failures or delays do not block Stage 516.

## Verification

- Run focused/full Go tests and vet when local execution is available.
- Track exact-head Go matrix and CSS selector fuzz workflow.

## Status

PLANNED.

- [ ] Add :has() + :nth-child(of [namespace|attribute]) regression tests.
- [ ] Verify nested functional selector context and namespace isolation.
- [ ] Record exact-head CI outcomes.
