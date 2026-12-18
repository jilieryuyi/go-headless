# Stage 128 — Add a repeatable CSS `:has()` benchmark workflow

## Plan

Provide a dedicated, manually triggered GitHub Actions workflow for collecting allocation and timing data from the memo-cache benchmark. Keep benchmarks out of the normal cross-platform test matrix so routine CI remains focused and predictable.

- Add a `workflow_dispatch` workflow on Ubuntu with the repository's Go 1.23 toolchain.
- Run the memo-cache benchmark with `-benchmem` and five repetitions.
- Preserve the raw output as a downloadable workflow artifact.
- Keep the benchmark run separate from the normal test/vet workflow.
- Document how to launch and interpret the run; do not claim performance improvements before results exist.

## Implementation

- Added `.github/workflows/css-has-benchmarks.yml`.
- The workflow runs `go test -run '^$' -bench '^BenchmarkCSSHasRelativeMemoCacheAllocations$' -benchmem -count=5`.
- Uses `CGO_ENABLED=0` to align with the project's normal CI configuration.
- Uploads `css-has-memo-benchmarks.txt` as the `css-has-memo-benchmarks` artifact.

## Verification

- The workflow is manually triggered and has not yet been executed.
- Normal CI at the Stage 127 HEAD has Ubuntu and Windows tests/vet successful; macOS remains queued in the latest observed run.
- Benchmark numbers and allocation counts remain pending. The workflow is the repeatable mechanism for collecting them.

## How to run

1. Open the repository's Actions tab.
2. Select **CSS :has() benchmarks**.
3. Choose **Run workflow** on the `main` branch.
4. Download the `css-has-memo-benchmarks` artifact after the run completes.
5. Compare all five samples for both `inline-cache` and `map-promotion`; avoid conclusions based on a single timing sample.

## Follow-up

Use the collected output to decide whether the inline memo capacity of eight entries is appropriate. Any capacity change must be accompanied by correctness tests and before/after benchmark evidence.
