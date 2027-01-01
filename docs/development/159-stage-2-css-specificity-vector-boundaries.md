# Stage 159 — CSS selector specificity vector boundaries

## Goal

Audit the specificity tuple (inline, IDs, classes/attributes/pseudo-classes, types) across nested functional pseudo-classes and compound selectors. Verify that nested selector-list maximums compose correctly and that relative-selector anchor placeholders do not contribute specificity.

## Plan

1. Add a table-driven unit test that asserts the exact specificity vector for representative simple, compound, nested, and relative selectors.
2. Keep all CSS regression tests in the root `css_test.go`.
3. Run focused Go tests, full tests/vet, cross-platform CI, and bounded CSS Fuzz.
4. Change production specificity logic only if an exact-vector regression fails; archive any reproducible defect and its fix.

## Progress

- [x] Reviewed `cssSpecificity.compare`, `selectorSpecificity`, `cssCompoundSpecificity`, selector-list maximum calculation, and relative-selector specificity.
- [x] Add table-driven exact specificity-vector regression coverage (12 cases) in root `css_test.go` (test commit `98ad407a443b467fe2de4976d48171cd88aee8be`).
- [x] Bounded CSS Fuzz passed on test head `98ad407a443b467fe2de4976d48171cd88aee8be` (run `50255222762`).
- [x] Ubuntu and Windows Go tests/vet passed in run `50255222853`.
- [ ] macOS Go tests/vet remains queued in run `50255222853`; the CI queue does not block Stage 160.
- [ ] Close only after required checks have reported results.

## Test organization

All Stage 159 tests belong in the existing root `css_test.go`; do not create a separate CSS test file.

## CI policy

CI is asynchronous evidence, not a development gate. A queued, failed, or unavailable CI job does not stop the next planned development increment. Record the exact result and distinguish it from local/test evidence.
