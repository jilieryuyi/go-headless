# Stage 127 — Validate CSS `:has()` memo-cache benchmark paths

## Plan

Review found that the original Stage 126 negative descendant selector did not reliably populate enough memo states to exercise the map-promotion path. Correct the benchmark so it deliberately explores many failed general-sibling candidates before finding a matching branch.

- Use a leading-child/general-sibling relative selector with a real target.
- Use four filler siblings for the inline-cache case and 32 for the map-promotion case.
- Assert the selector matches before timing so an invalid fixture cannot produce misleading numbers.
- Keep DOM construction, parsing, and validation outside the timed loop.
- Record the earlier CI compile failure and its correction transparently.

## Implementation

- Reworked `BenchmarkCSSHasRelativeMemoCacheAllocations` in root `css_test.go`.
- The selector is `> .group ~ .item .middle > .target`.
- The fixture places a matching `.group`, then several non-matching `.item` siblings, then a target-bearing `.item`.
- The shallow case has four filler siblings; the deep case has 32, forcing the matcher to consider many memo states while scanning preceding siblings.
- Added an untimed positive assertion before starting the benchmark timer.
- Appended a correction note to the Stage 126 record.

## Verification

- Pending exact-head CI for Ubuntu, macOS, and Windows.
- Pending execution of `go test -run '^$' -bench 'CSSHasRelativeMemoCacheAllocations' -benchmem`.
- The benchmark fixture is designed to drive the intended code path; measured allocation counts and timings are still required before drawing performance conclusions.

## Files changed

- `css_test.go`
- `docs/development/126-stage-2-css-has-memo-cache-benchmarks.md`
- `docs/development/127-stage-2-css-has-memo-benchmark-path-validation.md`
- `docs/roadmap.md`
- `docs/development/000-development-plan.md`

## Follow-up

After exact-head CI passes, collect benchmark output and compare the shallow and deep paths. Adjust the inline capacity only if the measurements justify it.
