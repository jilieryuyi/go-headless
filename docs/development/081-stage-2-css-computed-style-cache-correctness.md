# Stage 081 — CSS computed-style cache correctness

## Goal

Add focused invariants for the per-query ancestor cache introduced in Stage 080.

## Tests

Added `TestCSSComputedStyleCacheReusesAncestorsWithoutMutation` in root `css_test.go`. It verifies:
- Parent computed values are stable across repeated cache lookups.
- Child-specific declarations override inherited values only in the child's result.
- Inherited values from multiple properties remain correct.
- Computing a child does not mutate the already cached parent map.
- The cache contains the computed ancestor chain and target.

No production change was required; this stage strengthens the correctness contract around the memoization implementation.

## Verification

The commit's CI run is authoritative for cross-platform `CGO_ENABLED=0 go test ./...` and `CGO_ENABLED=0 go vet ./...` status.
