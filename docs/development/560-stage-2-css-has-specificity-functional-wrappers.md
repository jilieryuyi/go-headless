# Stage 560 — `:has()` specificity through functional wrappers

## Goal
Verify specificity from nested `:has()` pseudo-classes propagates correctly through outer functional pseudo-classes.

## Scope
- `:is()` and `:not()` preserve the maximum argument specificity.
- `:where()` zeroes all nested specificity.
- `:nth-child(... of ...)` adds its own pseudo-class contribution plus the maximum `of` selector specificity.
- Keep CSS regressions in root `css_test.go`; modify production code only when a test demonstrates a defect.

## Progress
- [x] Inspected `cssCompoundSpecificity` handling of `:is()`, `:not()`, `:where()`, and `:nth-child(... of ...)`.
- [x] Archived this plan before implementation.
- [x] Added `TestCSSHasSpecificityThroughFunctionalWrappers` in root `css_test.go` for `:is()`, `:not()`, `:where()`, and `:nth-child(... of ...)`.
- [x] No production-code change indicated by source inspection; exact-head CI validation is pending.
- [ ] Record focused/full Go, vet, and exact-head Go/CSS Fuzz CI results. CI failures or queue delays do not block Stage 561.

## Acceptance
- `:is()` and `:not()` propagate nested `:has()` specificity.
- `:where()` contributes zero, including nested `:has()`.
- `:nth-child(... of ...)` combines its class-level contribution with the maximum `of` selector specificity.

## Status
IMPLEMENTED; VALIDATION PENDING.


## CI snapshot
- Go run [50448743486](https://github.com/jilieryuyi/go-headless/actions/runs/50448743486): queued.
- CSS relative-selector Fuzz run [50448743485](https://github.com/jilieryuyi/go-headless/actions/runs/50448743485): queued.
- CI queue/failure does not block Stage 561.
