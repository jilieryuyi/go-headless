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
- [x] Add nested namespace matching, recursive specificity, and invalid-list handling regressions in `css_test.go` (`02a0e23`).
- [x] Existing namespace propagation, recursive specificity, and forgiving/unforgiving list handling cover the added scenarios; no implementation change was required by this test expansion.
- [x] Add nested namespace matching coverage for nested `:is()`, `:where()`, `:not()`, and `:has()` selector branches in root `css_test.go` (`02a0e23`).
- [x] Add recursive Specificity assertions including `:where()` zeroing and maximum-branch behavior.
- [x] Add forgiving `:is()`/`:where()` versus unforgiving `:not()` invalid-branch regressions.
- [ ] Verify exact-head Go run [50418424089](https://github.com/jilieryuyi/go-headless/actions/runs/50418424089) and CSS fuzz run [50418424084](https://github.com/jilieryuyi/go-headless/actions/runs/50418424084); both are queued. Focused/full tests and vet still need execution evidence. CI does not block Stage 400.

## Status

IMPLEMENTED; VALIDATION PENDING.
