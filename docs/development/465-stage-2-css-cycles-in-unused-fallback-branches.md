# Stage 465 — CSS dependency cycles hidden in unused fallbacks

## Goal

Verify that custom-property cycle detection includes references nested in fallback branches even when the primary var() reference would successfully resolve at runtime. The dependency graph must follow CSS custom-property dependency semantics, not only the branch selected during substitution.

## Planned changes

- Audit `cssCustomPropertyReferences` traversal of nested fallback function bodies and compare it with runtime fallback short-circuiting.
- Add a case where `--a` has a valid primary reference but its unused nested fallback references `--b`, while `--b` references `--a`; both must be cycle-invalid and recover inherited computed values.
- Add a control proving a nested fallback reference that does not close a cycle does not invalidate the property.
- Add a deeper nested fallback path to ensure dependency extraction does not stop at the first nested function.
- Keep tests in root `css_test.go`; modify `css.go` only if a focused regression demonstrates a defect.
- Run focused/full tests and vet where possible; record exact test-head CI. CI does not block Stage 466.

## Progress

- [x] Audit `cssCustomPropertyReferences`: after recognizing an outer `var()`, scanning resumes at its body start, so nested fallback `var()` functions are also visited even when runtime substitution short-circuits on a valid primary.
- [x] Add `TestCSSCustomPropertyCyclesIncludeUnusedNestedFallbackReferences` in root `css_test.go`, covering a cycle reachable only through an unused fallback, a second cycle behind a deeper nested fallback, and a successful non-cyclic nested fallback.
- [x] No implementation change indicated by source audit; dependency extraction deliberately traverses nested fallback branches independently of runtime fallback selection.
- [ ] Focused/full tests and `go vet` not independently executable through the available GitHub connector; awaiting GitHub Actions.
- [x] Test commit `22292cf134259d7e3498816254edc3ba21fb7764` checked; workflow runs: CSS has relative-selector fuzz queued [50428297248](https://github.com/jilieryuyi/go-headless/actions/runs/50428297248); Go queued [50428297229](https://github.com/jilieryuyi/go-headless/actions/runs/50428297229).

## Status

IMPLEMENTED; VALIDATION PENDING.
