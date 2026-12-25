# Stage 068 — Nested CSS functional pseudo-class composition

## Goal

Validate functional pseudo-class composition across `:not()`, `:is()`, and `:where()`, including nested matching behavior and specificity propagation.

## Implementation

The selector engine already normalizes functional pseudo-class arguments through the shared selector-list parser. This stage adds integration regression coverage to lock down supported nesting and prevent future parser/matcher regressions.

## Regression coverage

`TestCSSNestedFunctionalPseudoClassComposition` exercises:

- `:not(:is(...))` with a selector-list argument and a high-specificity ID branch.
- `:not(:where(...))` and zero-specificity `:where()` behavior.
- `:is(:not(...), ...)` with alternative branches.
- `:where(:not(...), ...)` with nested negation.
- Positive and negative matching and computed-style cascade results.

All CSS tests remain in `css_test.go`.

## Verification

GitHub Actions Run 485 completed successfully on Ubuntu, macOS, and Windows. Both `CGO_ENABLED=0 go test ./...` and `CGO_ENABLED=0 go vet ./...` passed on all three platforms. Stage 068 is accepted.
