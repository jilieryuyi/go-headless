# Stage 065 — CSS :is() and :where() functional pseudo-classes

## Goal

Extend the supported CSS selector subset with selector-list matching through `:is()` and `:where()`, while preserving their distinct cascade specificity rules.

## Implementation

- Parse each function argument as a forgiving selector list: unsupported branches are discarded, and the function is invalid when no valid branch remains.
- Support both compound and complex branches using the existing selector matcher.
- Compute `:is()` specificity as the maximum specificity of its valid arguments.
- Give `:where()` zero specificity, including the specificity of its arguments.
- Keep implementation in `css.go` and all regression coverage beside it in `css_test.go`.

## Regression coverage

`TestCSSIsAndWhereFunctionalPseudoClasses` covers matching, invalid-only and empty argument lists, complex selector branches, maximum-specificity behavior for `:is()`, and zero-specificity behavior for `:where()`.

## Verification

- Static source review completed against the current `main` implementation.
- Exact-head cross-platform `go test` and `go vet` verification is pending; do not mark this stage accepted until GitHub Actions completes successfully on Ubuntu, macOS, and Windows.

## Follow-up

Continue with a bounded selector feature only after the exact Stage 065 head passes CI. Preserve the supported-subset boundary; this is not full Selectors Level 4 conformance.
