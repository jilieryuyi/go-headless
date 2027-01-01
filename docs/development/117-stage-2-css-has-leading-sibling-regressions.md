# Stage 117 — Cover leading sibling `:has()` relative selectors

## Goal

Strengthen regression coverage for relative selectors whose first combinator is an explicit sibling combinator.

## Changes

- Added coverage for a leading adjacent-sibling selector followed by a child combinator (`+ .next > .target`), exercising the deterministic linear matcher.
- Added coverage for a leading general-sibling selector followed by a descendant combinator (`~ .later .target`), exercising memoized backtracking.
- Added a negative case to ensure an unrelated following sibling does not satisfy the general-sibling branch.
- Kept all CSS regression cases in root `css_test.go`.

## Verification

- Regression test commit: `281cb59671b69532fa1f9665687b2520e737934d`.
- Exact-head `CGO_ENABLED=0 go test ./...` and `CGO_ENABLED=0 go vet ./...` on Ubuntu, macOS, and Windows: pending.

## Constraints

- Leading `+` and `~` must remain anchored to the element matched by `:has()`.
- Descendant matching must not escape the following sibling subtree selected by the relative selector.
- Both positive and negative cases must remain covered.
