# Stage 067 — CSS :not() selector-list support

## Goal

Complete the supported functional-pseudo-class behavior by extending `:not()` to accept selector lists and complex selector branches.

## Implementation

- Parse a non-empty selector list inside `:not()`.
- Reject unsupported nested `:not()` forms to avoid ambiguous recursion in the bounded selector implementation.
- Match each argument against the subject element using the existing full selector matcher.
- Apply the maximum argument specificity to `:not()`.
- Keep selector implementation in `css.go` and all CSS regression tests together in `css_test.go`.

## Regression coverage

`TestCSSNotFunctionalPseudoClassSelectorLists` covers multiple arguments, complex combinator branches, negative matching, empty argument rejection, and cascade specificity.

## Verification

- Static source review completed. CI exposed legacy assertions that treated newly supported complex/list arguments as invalid; those assertions were updated. The `:not()` parser now rejects the whole argument list if any branch is empty or invalid, matching its unforgiving-list behavior.
- Corrected source and regression tests are committed; exact-head cross-platform A first test draft incorrectly expected the second matching element for a selector that also matches the first; the case-specific expectations were corrected in `css_test.go`.
- CI Run 473 is executing against the corrected test commit. Exact-head cross-platform `go test` and `go vet` verification is pending. Stage acceptance requires all three CI platforms to pass.

## Follow-up

Review nested functional pseudo-class behavior and selector-list invalid-branch recovery without claiming full Selectors Level 4 conformance.


## Final acceptance

GitHub Actions Run 479 completed successfully on Ubuntu, macOS, and Windows. Both `CGO_ENABLED=0 go test ./...` and `CGO_ENABLED=0 go vet ./...` passed on all three platforms. Stage 067 is accepted.
