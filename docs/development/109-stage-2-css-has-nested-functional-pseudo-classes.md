# Stage 109 — Nested functional pseudo-classes in `:has()` relative compounds

## Goal

Exercise nested `:is()`, `:not()`, and `:where()` inside a compound selector in a `:has()` relative selector, including positive and negative cases.

## Plan

1. Use a direct-child relative selector whose compound contains all three functional pseudo-classes.
2. Verify an eligible child matches through an `:is()` selector-list branch.
3. Verify `:not()` excludes disabled children and `:where()` still requires its argument to match.
4. Verify the direct-child combinator does not accept a matching descendant hidden under an extra wrapper.
5. Keep all CSS selector regression cases in root `css_test.go`.

## Changes

- Added `TestCSSHasNestedFunctionalPseudoClassesInRelativeCompound`.
- The fixture checks one positive case and three negative cases: disabled, not visible, and nested rather than direct child.
- No production code change was needed; the stage records expected behavior for the existing nested functional-pseudo matcher.

## Verification

- Test commit: `04d85fbd0508ade28938ffa554be98772694f826`.
- Exact test commit `04d85fbd0508ade28938ffa554be98772694f826`: `CGO_ENABLED=0 go test ./...` and `CGO_ENABLED=0 go vet ./...` passed on Ubuntu, macOS, and Windows (Run 50213808149).

## Constraints

- This test covers these nested functional pseudo-classes in one relative compound; it does not claim complete Selectors Level 4 conformance.
- CSS tests remain consolidated in root `css_test.go`.
