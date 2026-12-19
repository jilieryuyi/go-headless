# Stage 514 — Compose :has() with namespace-aware nth-child(of ...) filters

## Goal

Exercise relational matching where :has() relative selectors contain :nth-child() / :nth-last-child() filters, with nested functional selector lists and mixed namespaces.

## Scope and decisions

- Add colocated tests in root css_test.go.
- Cover child and sibling relative selectors containing structural pseudo-classes with an of-clause.
- Mix SVG and MathML nodes sharing local names to verify namespace isolation in both the relative selector and its sibling filter.
- Cover nested :is(), :where(), and :not() filters, forward/reverse positions, and a negative wrong-namespace case.
- Include selector specificity and computed-style cascade if existing APIs support reliable assertions.
- Modify production code only if tests expose a concrete defect.
- CI failures or delays do not block Stage 515.

## Verification

- Run focused/full Go tests and vet when local execution is available.
- Track exact-head Go matrix and CSS relative-selector fuzz workflow.

## Status

IMPLEMENTED; VALIDATION PENDING.

- [x] Add :has() plus namespace-aware nth-child(of ...) regression tests in root css_test.go.
- [x] Cover nested :is(), :where(), and :not() filters, forward/reverse positions, and wrong-namespace negatives.
- [x] Verify selector specificity for nested :is() and :where() filters.
- [ ] Verify computed-style cascade in a follow-up integration assertion if a reliable DOM fixture is warranted.
- [ ] Run focused/full Go tests and vet where available.
- [x] Triggered exact-head Go [50440131132](https://github.com/jilieryuyi/go-headless/actions/runs/50440131132) and CSS Fuzz [50440131124](https://github.com/jilieryuyi/go-headless/actions/runs/50440131124) for corrected test commit `c17a9b31c5ecc21f925492ff07d98fe0d4089546`; Go queued and CSS Fuzz in progress at last check. Final outcomes pending.
