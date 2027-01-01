# Stage 107 — `:has()` general-sibling backtracking regression

## Goal

Lock down right-to-left backtracking for a relative selector whose general-sibling combinator has multiple candidate siblings, where the nearest candidate cannot satisfy the preceding adjacent-sibling compound but an earlier candidate can.

## Plan

1. Build a relative selector with a direct-child anchor path, an adjacent-sibling constraint, and a trailing general-sibling constraint.
2. Place two matching intermediate siblings before the target: the nearest one must fail the adjacent-sibling condition, while the earlier one must satisfy it.
3. Assert the `:has()` match through computed-style cascade precedence.
4. Keep the regression in the root `css_test.go` with the other CSS selector tests.
5. Verify the exact resulting commit with `CGO_ENABLED=0 go test ./...` and `CGO_ENABLED=0 go vet ./...` on Ubuntu, macOS, and Windows.

## Changes

- Added `TestCSSHasGeneralSiblingBacktracksAcrossRelativeCompounds`.
- The fixture uses `:has(> .outer + .middle ~ .target)` and confirms matching backtracks past a nearer `.middle` that cannot satisfy the adjacent-sibling relation.

## Verification

- Test change commit: `950b66b4051b1f9f93571d87dcf35d243f71b881`.
- Exact-head three-platform CI: pending.
- No production implementation changes in this stage; this stage adds focused regression coverage for the existing relative-selector matcher.

## Constraints and follow-up

- Keep CSS tests consolidated in root `css_test.go`.
- The assertion covers this bounded general-sibling backtracking case; it does not claim complete Selectors Level 4 conformance.
- If the exact-head CI exposes a matcher defect, fix it in a follow-up commit, then verify that corrected head on all three platforms before acceptance.
