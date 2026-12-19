# Stage 711 — namespaced attribute operator edge semantics

**Status: IMPLEMENTED — Go test/vet passed; CSS fuzz pending**

## Context

The CSS selector matcher already supports namespace-qualified attribute selectors, all six operators, and the `i`/`s` modifiers. Existing tests cover the ordinary matching paths, namespace isolation, and value flags. This increment narrows the remaining edge audit to empty expected values and the interaction between dash-match, token-match, prefix/suffix/substring operators, and named/wildcard/empty namespace selectors.

## Scope and acceptance criteria

- [x] Lock down empty expected-value behavior for `=`, `~=`, `|=`, `^=`, `$=`, and `*=`.
- [x] Verify the dash-match empty-value boundary, including empty actual values and values beginning with a hyphen.
- [x] Verify `i` and `s` modifiers on namespaced attributes without changing namespace selection.
- [x] Cover named, wildcard, and explicitly empty attribute namespaces.
- [x] Add focused tests in root `css_test.go`; keep CSS tests colocated with `css.go`.
- [x] Change production code only if a regression demonstrates a mismatch with Selectors semantics; no defect was reproduced, so no production change was needed.
- [x] Track Go test/vet and bounded CSS fuzz independently; CI failures or queued jobs do not stop the next increment.

## Implementation plan

1. Inspect the current namespace matcher and existing namespaced-attribute operator tests.
2. Add a compact table-driven regression matrix for empty values, dash-match, flags, and namespace selectors.
3. Run the focused test and full Go test/vet through repository CI.
4. If a test exposes a defect, make the smallest matcher correction and rerun the exact-head checks.
5. Record CI outcomes, update the total plan and roadmap, and retain any unresolved validation as pending.

## Progress

- [x] Reviewed the latest `main` state and existing matcher/tests.
- [x] Archived this plan before implementation.
- [x] Added `TestCSSNamespacedAttributeOperatorEmptyValueEdges` to root `css_test.go` (commit `1226c6de12f86bc5b9c9261e0aec766890df8a36`).
- [x] Reviewed matcher behavior against the new matrix; no production defect was reproduced, so `css.go` remains unchanged.
- [x] Exact-head Go test/vet run `50484615950` passed on Ubuntu, macOS, and Windows.
- [ ] Bounded CSS fuzz run `50484615933` remains in progress; relative-selector fuzz passed and comment-removal fuzz is running.
