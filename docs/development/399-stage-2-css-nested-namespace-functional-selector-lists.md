# Stage 399 — Nested CSS namespace functional selector lists

## Goal

Stress nested functional pseudo-classes and selector-list branches with namespace bindings, including matching, forgiving/unforgiving parsing, and recursive specificity.

## Planned changes

- Verify nested `:is()`, `:where()`, and `:not()` preserve stylesheet prefix/default namespace bindings at every nesting level.
- Verify selector-list alternatives independently match the appropriate namespace URI.
- Verify `:has()` can evaluate nested functional selectors in relative selector branches.
- Verify nested functional pseudo-class specificity is computed recursively, including the zero-specificity behavior of `:where()`.
- Verify invalid selector-list branches follow forgiving versus unforgiving parsing behavior.
- Keep all CSS tests in root `css_test.go`.

## Progress

- [x] Audit current namespace propagation for `:is()`, `:where()`, `:not()`, and `:has()`.
- [x] Audit recursive specificity calculation and selector-list parsing paths.
- [ ] Add nested namespace matching and specificity regressions in `css_test.go`.
- [ ] Fix any behavior defect exposed by focused tests.
- [ ] Record exact-head Go CI, CSS fuzz, full tests, and vet results when evidence is available; CI does not block Stage 400.

## Status

IN PROGRESS.
