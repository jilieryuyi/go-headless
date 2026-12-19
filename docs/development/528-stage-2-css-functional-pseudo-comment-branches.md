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
- [ ] Run focused/full Go tests and vet; exact-commit CI lookup is pending.
- [ ] Inspect exact-commit Go and CSS Fuzz CI; CI failure/queue delays do not block Stage 529.

## Status
IMPLEMENTED; VALIDATION PENDING.
