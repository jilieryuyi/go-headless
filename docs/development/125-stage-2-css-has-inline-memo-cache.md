# Stage 125 — Inline memo cache for CSS `:has()` relative matching

## Plan

The relative-selector matcher currently allocates a memo map for every candidate whenever a selector uses descendant or general-sibling backtracking. Most matching attempts explore only a small number of distinct `(node, compound-index)` states.

- Add a small fixed-capacity memo cache for common cases.
- Promote to a map when the number of distinct states exceeds the inline capacity.
- Preserve memoized positive and negative results and the existing recursive backtracking semantics.
- Add a regression that exercises both cache promotion and a negative match.
- Keep CSS tests and benchmarks in root `css_test.go`.
- Validate with exact-head tests, vet, and allocation benchmarks before claiming a performance improvement.

## Implementation

- Added an eight-entry inline state/value cache in `matchesCSSRelativeSelector`.
- The cache stores both negative and positive match results.
- On the ninth distinct state, the matcher creates a map, migrates inline entries, and continues memoization there.
- Added `TestCSSHasMemoCachePromotesAfterInlineCapacity`, covering a many-sibling positive match and a negative control.

## Verification

- Pending exact-head `CGO_ENABLED=0 go test ./...` and `CGO_ENABLED=0 go vet ./...`.
- Pending `BenchmarkCSSHasCandidateTraversalAllocations -benchmem` on the exact head.
- Compare with the Stage 123 baseline commit `54e7498e2c6a60a59eae7ecc501a33c9f03e0acc`; do not claim reduced allocations or faster execution until measured.
- Cross-platform CI must pass before marking the stage complete.

## Files changed

- `css.go`
- `css_test.go`
- `docs/development/125-stage-2-css-has-inline-memo-cache.md`
- `docs/roadmap.md`
- `docs/development/000-development-plan.md`

## Follow-up

If benchmarks show the inline scan is slower for selectors that regularly exceed eight states, revisit the capacity or use a benchmark-supported promotion threshold. Do not remove memoization for branching combinators without a separate complexity analysis.
