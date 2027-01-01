# Stage 115 — Reduce memoization bookkeeping for `:has()`

## Goal

Keep the backtracking cache introduced in Stage 114 while reducing its bookkeeping and map lookup overhead.

## Changes

- Replaced the parallel `visited` and boolean-result maps with one `map[matchState]uint8`.
- Encoded unseen, cached-negative, and cached-positive states as 0, 1, and 2 respectively.
- Kept the memo table scoped to a single relative-selector match.
- Retained Stage 114's mixed-combinator positive and negative regression coverage in root `css_test.go`.

## Verification

- Implementation commit: `8b822598a2d5d6283c68d768f7a8d7b30ef8c96e`.
- Exact-head three-platform `CGO_ENABLED=0 go test ./...` and `CGO_ENABLED=0 go vet ./...`: pending.

## Constraints

- Cached false must remain distinguishable from an unseen state.
- No memoized result may be shared across candidate matches, selector branches, or DOM mutations.
- CSS tests remain consolidated in root `css_test.go`.
