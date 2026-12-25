# Stage 130 — Compare positive and negative CSS `:has()` memo paths

## Plan

Stage 129 added sibling-count sweeps around the eight-entry inline cache. This stage separates successful and unsuccessful relative-selector searches so benchmark results can distinguish the cost of finding a qualifying leading sibling from exhausting the candidate region.

- Run the same sibling-count sweep for both positive and negative outcomes.
- Keep DOM construction, selector parsing, and expected-result validation outside timed iterations.
- Report allocations for every sub-benchmark.
- Preserve production cache behavior until measured results justify a change.

## Implementation

- Expanded `BenchmarkCSSHasRelativeMemoCacheAllocations` into positive and negative sub-benchmark groups.
- Both groups cover 4, 6, 7, 8, 9, 16, 32, and 64 preceding sibling candidates.
- Positive fixtures contain a qualifying `.group`; negative fixtures omit it while retaining the same target structure.
- Each fixture validates the expected `:has()` result before starting the timer.
- The benchmark loop checks the expected result on every iteration.
- All CSS tests and benchmarks remain together in root `css_test.go`.
- No production matcher or inline-cache capacity changes were made.

## Verification

- GitHub Actions was triggered by the source commit; the latest exact-head run is pending at the time of recording.
- The dedicated manual benchmark workflow has not yet produced an artifact. No timing or allocation improvements are claimed.

## Follow-up

Collect the benchmark artifact and compare positive/negative `ns/op`, `B/op`, and `allocs/op` across the eight sibling counts. Interpret sibling counts as fixture sizes, not an assertion that each fixture creates exactly that many memo states.
