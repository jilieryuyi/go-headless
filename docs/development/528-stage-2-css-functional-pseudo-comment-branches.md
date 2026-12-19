# Stage 528 — Comment-only members in functional pseudo-class arguments

## Goal
Verify comment-only members are discarded in forgiving `:is()` and `:where()` arguments, but invalidate unforgiving `:not()` arguments.

## Scope
- Cover middle and trailing comment-only members in `:is()` and `:where()`.
- Cover comment-only members in `:not()` at leading, middle, and trailing positions.
- Cover nested forgiving pseudo-classes inside `:is()`.
- Assert normalized output for valid forgiving arguments and rejection for invalid unforgiving arguments.
- Keep all tests in root `css_test.go`; change production code only if a focused test proves a defect.

## Progress
- [x] Inspected functional pseudo-class normalization and the forgiving/unforgiving parser call sites.
- [x] Added `:is()` and `:where()` middle/trailing comment-only member tests; valid branches are preserved after normalization.
- [x] Added nested forgiving `:is()` coverage.
- [x] Added valid comment-separator and invalid leading/middle/trailing empty-member tests for unforgiving `:not()`.
- [x] No production-code defect demonstrated; production code remains unchanged.
- [x] Exact-commit Go run [4534](https://github.com/jilieryuyi/go-headless/actions/runs/50442362746) was queued at last check.
- [x] Exact-commit CSS Fuzz run [747](https://github.com/jilieryuyi/go-headless/actions/runs/50442362691) was in progress at last check.
- [ ] Complete Go cross-platform and CSS Fuzz validation; run vet where available.

## Status
IMPLEMENTED; VALIDATION PENDING.
