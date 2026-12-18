# Stage 131 — Isolate CSS `:has()` relative-selector memo allocations

## Plan

The Stage 130 benchmark exercises the complete `matchesCSSHas` path, which also creates and uses the candidate traversal stack. To make memo-cache allocation behavior easier to interpret, add a second benchmark that calls the relative-selector matcher directly with a preselected anchor and candidate.

- Retain the end-to-end benchmark as an integration measurement.
- Add a direct relative-selector benchmark with identical positive/negative fixtures and sibling-count sweep.
- Keep parsing and DOM construction outside timed iterations.
- Run both benchmark families in the dedicated workflow.
- Do not infer a cache-capacity change without collected benchmark output.

## Implementation

- Added `BenchmarkCSSHasRelativeMemoCacheOnly` to root `css_test.go`.
- The new benchmark calls `matchesCSSRelativeSelector` directly, bypassing the outer candidate traversal stack.
- It uses the same positive and negative fixture matrix at 4, 6, 7, 8, 9, 16, 32, and 64 preceding siblings.
- Setup validates the exact relative selector result before timing; each timed iteration checks the expected result.
- Updated `.github/workflows/css-has-benchmarks.yml` to run both `BenchmarkCSSHasRelativeMemoCacheAllocations` and `BenchmarkCSSHasRelativeMemoCacheOnly`, retaining five samples and `-benchmem`.
- All CSS test and benchmark code remains in root `css_test.go`.

## Verification

- GitHub Actions was triggered by the source and workflow commits; exact-head status is pending.
- The benchmark workflow remains manually triggered and has not yet produced results in this stage.
- No performance improvement or allocation reduction is claimed.

## Interpretation

Compare the direct benchmark with the end-to-end benchmark:
- Direct benchmark approximates the relative-selector matching and memo-cache cost.
- End-to-end benchmark includes candidate traversal and region handling.
- The difference is informative but is not a mathematically exact subtraction of traversal overhead, because runtime allocation and compiler effects may interact.

## Follow-up

Run the manual benchmark workflow, retain the artifact, and compare repeated `ns/op`, `B/op`, and `allocs/op` results. Use the direct benchmark to assess memo-cache behavior and the end-to-end benchmark to confirm whole-path impact.

## Workflow correction

The first workflow-command edit malformed the benchmark filter, and GitHub rejected the affected workflow runs before jobs were created. The workflow file was then rewritten in full and re-fetched to verify the exact command:

`go test -run '^$' -bench '^BenchmarkCSSHasRelativeMemoCache(Allocations|Only)$' -benchmem -count=5`

The correction is committed separately. The failed workflow-validation runs are not treated as test failures of the Go code; the corrected workflow still requires a fresh successful CI validation and a manual benchmark run.


## CI follow-up

The corrected workflow commit `0e5444ecb393782971f909b4dcc67bdf7570331a` has an associated CI run [50218408462](https://github.com/jilieryuyi/go-headless/actions/runs/50218408462). Ubuntu and Windows test/vet jobs completed successfully. The macOS job remained queued at the latest inspection, so cross-platform acceptance is still open.

The repository integration does not expose a GitHub Actions `workflow_dispatch` operation. The dedicated benchmark workflow was verified from the committed YAML, but it was not triggered from this session and no benchmark artifact or allocation numbers are available. Keep the inline memo capacity unchanged until an actual run is collected.
