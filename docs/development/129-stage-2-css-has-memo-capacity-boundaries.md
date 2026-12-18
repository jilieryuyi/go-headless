# Stage 129 — Measure CSS `:has()` memo-cache capacity boundaries

## Plan

Stage 128 provides a repeatable benchmark workflow. Before changing the production cache capacity, expand the benchmark around the current eight-entry inline-cache boundary and add correctness coverage on both sides of the transition.

- Benchmark sibling counts 4, 6, 7, 8, 9, 16, 32, and 64.
- Keep document construction, selector parsing, and fixture validation outside timed iterations.
- Add positive and negative correctness cases around the boundary.
- Keep the production capacity unchanged until benchmark results are available.
- Record exact-head CI state without treating queued jobs as passing.

## Implementation

- Expanded `BenchmarkCSSHasRelativeMemoCacheAllocations` in root `css_test.go` to eight sibling-count sub-benchmarks.
- Added `TestCSSHasMemoCacheInlineCapacityBoundaries` for sibling counts 0, 4, 6, 7, 8, 9, and 16.
- Each correctness subtest checks both a matching anchor with a preceding `.group` and a non-matching anchor without one.
- All tests for this CSS module remain together in root `css_test.go`.
- No production matcher behavior or cache capacity was changed.

## Verification

- Exact-head GitHub Actions was triggered by the test-file commit; results are pending.
- The dedicated benchmark workflow is available through Actions > CSS :has() benchmarks > Run workflow.
- No benchmark output has been collected yet; capacity decisions remain deferred.

## Files changed

- `css_test.go`
- `docs/development/129-stage-2-css-has-memo-capacity-boundaries.md`
- `docs/roadmap.md`
- `docs/development/000-development-plan.md`

## Follow-up

Run the dedicated benchmark workflow and compare the repeated `ns/op`, `B/op`, and `allocs/op` samples around the eight-state transition. Only then decide whether the inline capacity should change.
