# Stage 116 — Fast-path linear `:has()` relative selectors

## Goal

Avoid memoization overhead for relative selectors whose combinators do not branch.

## Changes

- Detect relative selectors containing only child (`>`) and adjacent-sibling (`+`) combinators.
- Match these selectors iteratively from the candidate back toward the anchor.
- Skip memo-map allocation and recursive backtracking for this deterministic path.
- Keep descendant and general-sibling selectors on the memoized matcher.
- Add positive and negative coverage for mixed child/adjacent-sibling chains in root `css_test.go`.

## Verification

- Implementation commit: `d041b759dce10671c49aecd249f16748d741f8c3`.
- Regression test commit: `ac5c5a3d962b837071e421ff7934371985f56c84`.
- Exact-head `CGO_ENABLED=0 go test ./...` and `CGO_ENABLED=0 go vet ./...` on Ubuntu, macOS, and Windows: pending.

## Constraints

- The deterministic path is used only when every combinator is `>` or `+`.
- Descendant and general-sibling backtracking retains memoized matching.
- The anchor must still be the exact node reached after consuming all relative compounds.
- CSS regression tests remain consolidated in root `css_test.go`.
