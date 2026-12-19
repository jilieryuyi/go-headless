# Stage 450 — CSS custom-property cycles through fallback dependencies

## Goal

Strengthen regression coverage for custom-property dependency cycles whose references occur inside nested `var()` fallback arguments. Verify that cycle invalidation is isolated to participating properties, inherited computed values are restored where available, and consumers can use their own fallback.

## Planned changes

- Audit `cssCustomPropertyReferences`, `findCSSCustomPropertyCycles`, and custom-property inheritance recovery before changing implementation.
- Add focused cases for a self-cycle reachable only through a nested fallback and a mutual cycle whose edges occur in fallback arguments.
- Verify cyclic local declarations recover inherited custom-property values without invalidating unrelated custom properties.
- Verify an ordinary property consuming an invalid cyclic custom property can use its own `var()` fallback.
- Keep all tests in root `css_test.go`; modify `css.go` only when a focused regression demonstrates a defect.
- Run focused tests, full tests, and `go vet` when execution is available; record exact results. Check CI on the exact test commit.
- CI failures, queued jobs, or unavailable local execution do not block the next development stage.

## Progress

- [x] Audit `cssCustomPropertyReferences`, `findCSSCustomPropertyCycles`, and `computeNodeStyleCached`: references are collected recursively through fallback arguments; detected cycle members are removed before resolution and restore inherited computed custom-property values when present. No implementation defect was established by inspection.
- [x] Add `TestCSSCustomPropertyCyclesThroughFallbackDependencies` in root `css_test.go`, covering nested-fallback self-cycle, mutual fallback-only cycle, inherited recovery, unrelated custom-property resolution, and consumer fallback for an unseeded cycle.
- [x] No `css.go` change: current graph traversal and recovery path appear to implement the covered semantics; retain implementation unchanged unless CI reveals a failing regression.
- [ ] Focused/full tests and `go vet` not independently executable through the available GitHub connector; the initial lookup was empty, but subsequent refresh found Go CI queued and CSS fuzz CI running.
- [x] Checked exact test commit `49977ac63ac56a5da9ad306f297af17d1030852e`; GitHub Actions now reports [Go 50426817590](https://github.com/jilieryuyi/go-headless/actions/runs/50426817590) queued and [CSS fuzz 50426817651](https://github.com/jilieryuyi/go-headless/actions/runs/50426817651) in progress. Validation remains pending.

## Status

PLANNED.

## Status

IMPLEMENTED; VALIDATION PENDING.
