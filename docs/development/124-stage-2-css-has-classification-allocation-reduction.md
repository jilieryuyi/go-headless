# Stage 124 — Reduce CSS `:has()` branch-classification allocations

## Plan

Stage 123 introduced allocation-reporting benchmarks for negative descendant queries with one and eight relative-selector branches. The current matcher builds two filtered selector slices for every anchor. Replace those temporary slices with a single classification pass and region-aware filtering over the original selector list.

- Preserve the early determination of whether descendant and sibling regions are relevant.
- Preserve general-sibling detection and adjacent-only filtering.
- Avoid allocating descendant/sibling selector slices per anchor.
- Keep all CSS regression tests and benchmarks together in root `css_test.go`.
- Validate behavior and use Stage 123 benchmarks to assess the result; do not claim a measured speedup until benchmark output is available.

## Implementation

- Updated `matchesCSSHas` in `css.go` to compute three booleans in one pass: descendant-region availability, sibling-region availability, and general-sibling requirement.
- Removed per-call `descendantSelectors` and `siblingSelectors` allocations.
- Updated candidate-region matching to filter the original selector slice by its leading combinator.
- Preserved the rule that leading `+` branches are skipped in non-adjacent following-sibling subtrees.

## Verification

- Pending exact-head `CGO_ENABLED=0 go test ./...`, `CGO_ENABLED=0 go vet ./...`, and Stage 123 benchmark execution.
- Cross-platform CI must pass before this stage is marked complete.
- Compare one-branch and eight-branch `-benchmem` output against the Stage 123 baseline commit `54e7498e2c6a60a59eae7ecc501a33c9f03e0acc` before making quantitative performance claims.

## Files changed

- `css.go`
- `docs/development/124-stage-2-css-has-classification-allocation-reduction.md`
- `docs/roadmap.md`
- `docs/development/000-development-plan.md`

## Follow-up

If allocations are reduced but runtime regresses for large selector lists, consider a small-list fast path only after benchmark evidence. Keep matching semantics and traversal bounds as hard constraints.
