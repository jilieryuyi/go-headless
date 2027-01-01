# Stage 126 — Benchmark CSS `:has()` memo-cache promotion

## Plan

Stage 125 introduced an eight-entry inline cache that promotes to a map for larger backtracking searches. Add focused benchmarks to distinguish cases that remain within the inline cache from cases that exceed its capacity.

- Benchmark a short descendant-backtracking chain that stays within the inline cache.
- Benchmark a deeper chain that forces map promotion.
- Build the DOM and parse selectors outside the timed loop.
- Report allocations and keep benchmarks in root `css_test.go`.
- Use measurements to decide whether the inline cache should be retained or adjusted.

## Implementation

- Added `BenchmarkCSSHasRelativeMemoCacheAllocations`.
- The `inline-cache` case uses a shallow nested DOM.
- The `map-promotion` case uses a deeper nested DOM to explore more than eight memo states.
- Both cases use the same negative relative selector and exclude setup from the timed loop.

## Verification

- Pending exact-head `CGO_ENABLED=0 go test ./...` and `CGO_ENABLED=0 go vet ./...`.
- Pending `go test -run '^$' -bench 'CSSHas(RelativeMemoCache|CandidateTraversal)Allocations' -benchmem`.
- Compare with the Stage 123 baseline and Stage 125 implementation; do not infer results from benchmark names alone.
- Cross-platform CI must pass before marking this stage complete.

## Files changed

- `css_test.go`
- `docs/development/126-stage-2-css-has-memo-cache-benchmarks.md`
- `docs/roadmap.md`
- `docs/development/000-development-plan.md`

## Follow-up

If shallow cases still allocate, inspect escape analysis and closure behavior before changing the cache. If deep cases regress materially, tune the promotion threshold only with benchmark evidence.


## Benchmark review correction

A review of the initial benchmark setup found that the original `.missing .target` selector did not create enough matching memo states to exercise the map-promotion path. The benchmark was corrected in Stage 127 to use a leading-child/general-sibling relative selector with multiple preceding non-matching siblings. The shallow case uses four filler siblings; the deep case uses 32. A one-time untimed assertion verifies that the selector matches before timing begins.
