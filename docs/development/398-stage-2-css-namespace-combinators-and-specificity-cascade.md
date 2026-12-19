# Stage 398 — CSS namespace combinators and specificity cascade

## Goal

Validate namespace-qualified selectors across all supported combinator relationships and ensure namespace syntax composes correctly with selector specificity and cascade precedence.

## Planned changes

- Exercise namespace-qualified type selectors in descendant and child combinators.
- Exercise namespace-qualified type selectors in adjacent-sibling and general-sibling combinators.
- Verify namespace-qualified type/universal selectors contribute the correct type specificity.
- Verify specificity contributed by `:not()`, `:is()`, `:where()`, `:has()`, and `:nth-child(... of ...)`.
- Verify a more-specific namespace-qualified rule wins over a later less-specific rule.
- Keep CSS regression tests in root `css_test.go`.

## Progress

- [x] Audit right-to-left combinator matching and namespace-aware compound matching.
- [x] Audit namespace-aware selector specificity and candidate cascade comparison.
- [x] Add colocated combinator matrix for descendant, child, adjacent-sibling, and general-sibling selectors.
- [x] Add specificity assertions for namespace-qualified type/universal selectors and functional pseudo-classes.
- [x] Add computed-style cascade regression proving class specificity wins over a later namespace-qualified type selector.
- [ ] Verify exact-head Go CI, focused namespace tests, full tests, and vet. Stage 397 Go run [50418062850](https://github.com/jilieryuyi/go-headless/actions/runs/50418062850) remains queued and CSS fuzz run [50418062839](https://github.com/jilieryuyi/go-headless/actions/runs/50418062839) remains in progress on commit `21ee32f`; these do not block Stage 399.
- [ ] Record exact-head CI/fuzz evidence for this stage after the run is created.

## Status

IMPLEMENTED; VALIDATION PENDING.
