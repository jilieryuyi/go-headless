# Stage 118 — Bound adjacent-sibling `:has()` traversal

## Goal

Avoid traversing every following sibling subtree when the relative-selector list contains only adjacent-sibling branches.

## Changes

- Detect whether any relative-selector branch starts with the general-sibling combinator (`~`).
- When no general-sibling branch exists, inspect only the immediate next element sibling subtree.
- Continue scanning all following sibling subtrees when a general-sibling branch is present.
- Extend the leading-sibling regression to prove that an adjacent-sibling branch does not match a later sibling separated by a gap.
- Keep all CSS regression tests in root `css_test.go`.

## Verification

- Implementation commit: `6ecc0d572644ddc88000978034d81e663417fc5a`.
- Regression test commit: `ddc966f80cc4efafda2c62b42a9e7dcaf0e3e9e7`.
- Exact-head `CGO_ENABLED=0 go test ./...` and `CGO_ENABLED=0 go vet ./...` on Ubuntu, macOS, and Windows: pending.

## Constraints

- General-sibling branches must still inspect all following sibling subtrees.
- Adjacent-sibling branches must inspect only the immediate next element sibling.
- Mixed `+` and `~` selector lists must retain general-sibling coverage.
