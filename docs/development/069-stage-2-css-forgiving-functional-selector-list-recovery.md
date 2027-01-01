# Stage 069 — Forgiving selector-list recovery for :is() and :where()

## Goal

Lock down the forgiving selector-list behavior of `:is()` and `:where()`: invalid branches must be ignored individually, while valid branches continue to match. If no valid branches remain, the functional pseudo-class must not match.

## Scope

This stage adds integration regression coverage for the existing bounded selector parser. It does not claim complete Selectors Level 4 conformance or expand the supported simple-selector grammar.

## Regression coverage

`TestCSSForgivingFunctionalPseudoClassSelectorLists` verifies:

- Unknown pseudo-classes and malformed combinator branches are discarded without invalidating valid sibling branches.
- Trailing empty branches are ignored for forgiving lists.
- Lists with no valid branches do not match.
- `:is()` specificity is derived from valid branches only.
- `:where()` contributes zero specificity while still matching valid branches.
- All CSS regression tests remain together in `css_test.go`.

## Verification

GitHub Actions Run 490 completed successfully on Ubuntu, macOS, and Windows. Both `CGO_ENABLED=0 go test ./...` and `CGO_ENABLED=0 go vet ./...` passed on all three platforms. Stage 069 is accepted.
