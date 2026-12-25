# Stage 103 — Nested structural pseudo-classes in nth-child filters

## Goal

Exercise recursive structural pseudo-class matching inside the selector list accepted by `:nth-child(An+B of S)`, including reverse indexing and complex selector ancestry.

## Plan

1. Add cases where the `of` filter itself contains `:nth-child()` and `:nth-last-child()`.
2. Verify that the inner structural pseudo-class is evaluated against the complete sibling list, while the outer pseudo-class counts only siblings that pass the filter.
3. Include non-matching siblings and a complex ancestor/descendant selector.
4. Keep all CSS tests in root `css_test.go`.
5. Verify exact-head tests and vet on Ubuntu, macOS, and Windows.

## Changes

- Added `TestCSSNthChildOfFilterCanContainNestedStructuralPseudo`.
- Added `TestCSSNthChildOfFilterNestedStructuralPseudoWithNonMatchingSiblings`.
- Corrected the latter expected element against the inner pseudo-class's original sibling index before committing the test update.

## Verification

- Passed exact-head GitHub Actions Run `50212320216`: `CGO_ENABLED=0 go test ./...` and `CGO_ENABLED=0 go vet ./...` succeeded on Ubuntu, macOS, and Windows.

