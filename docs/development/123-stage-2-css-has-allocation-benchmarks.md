# Stage 123 — Measure CSS `:has()` candidate traversal allocations

## Plan

The recent `:has()` traversal stages reduced unnecessary candidate visits and reused the explicit DFS stack. Before attempting another optimization, establish a repeatable allocation baseline for the remaining per-anchor bookkeeping.

- Add focused benchmarks for a negative descendant query with one relative-selector branch and with eight branches.
- Keep benchmark code beside CSS tests in the root `css_test.go`.
- Build and parse the DOM and relative selectors outside the timed loop.
- Report allocations so later changes can be compared without conflating parser setup.
- Do not change matching behavior or optimize based on unmeasured assumptions.

## Implementation

- Added `BenchmarkCSSHasCandidateTraversalAllocations` to `css_test.go`.
- The benchmark exercises a 32-region candidate tree and negative matches, forcing traversal to exhaust the candidate region.
- Added one-branch and eight-branch cases to expose selector-list bookkeeping costs.
- DOM construction and selector parsing occur before timing; each sub-benchmark reports allocations.

## Verification

- Pending exact-head `CGO_ENABLED=0 go test ./...`, `CGO_ENABLED=0 go vet ./...`, and benchmark execution.
- Cross-platform CI must pass before this stage is marked complete.

## Files changed

- `css_test.go`
- `docs/development/123-stage-2-css-has-allocation-benchmarks.md`
- `docs/roadmap.md`
- `docs/development/000-development-plan.md`

## Follow-up

Use benchmark results to decide whether selector branch classification should be redesigned. Preserve the current correctness and bounded-traversal regressions regardless of the performance outcome.
