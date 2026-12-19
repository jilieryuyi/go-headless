# Stage 513 — Namespace-aware structural pseudo-class filter lists

## Goal

Strengthen namespace handling in :nth-child() and :nth-last-child() selector-list filters, especially nested functional selectors and mixed SVG/MathML siblings.

## Scope and decisions

- Add colocated tests in root css_test.go.
- Use explicit SVG and MathML namespace bindings with identical local names in sibling positions.
- Verify forward and reverse filtered positions for :is(), :where(), and :not() branches.
- Verify a wrong-namespace sibling is excluded from the filtered count.
- Exercise namespace context through nested functional selector lists; include specificity where supported.
- Modify production code only if a regression test demonstrates a defect.
- CI failures/delays do not block Stage 514.

## Verification

- Run focused/full Go tests and vet when local execution is available.
- Track exact-head Go platform matrix and CSS selector fuzz workflow independently.

## Status

IMPLEMENTED; VALIDATION PENDING.

- [x] Add colocated namespace-aware nth-child/of selector-list regression tests.
- [x] Cover forward/reverse positions with nested :is(), :where(), and :not() filters.
- [x] Include same-local-name siblings in different namespaces and wrong-namespace exclusion cases.
- [ ] Run focused/full Go tests and vet where available.
- [x] Triggered exact-head Go [50440004620](https://github.com/jilieryuyi/go-headless/actions/runs/50440004620) and CSS Fuzz [50440004678](https://github.com/jilieryuyi/go-headless/actions/runs/50440004678) for test commit `321c0864336b39b489f6acb4ae3a75e43a9d12aa`; Go queued and CSS Fuzz in progress at last check. Final outcomes pending.
- [ ] Run focused/full tests and vet where available.
- [ ] Record exact-head Go and CSS Fuzz outcomes.
