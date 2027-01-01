# Stage 461 — CSS cycle membership and dependent fallbacks

## Goal

Verify that cycle detection invalidates only custom properties that participate in a dependency cycle. Properties that merely depend on a cyclic property are not themselves cycle members and may recover through their own fallback.

## Planned changes

- Audit cycle-member extraction in `findCSSCustomPropertyCycles` and subsequent resolution of non-cycle dependents.
- Add a three-node graph where `--a` and `--b` form a cycle while `--dependent` references `--a` with a valid fallback.
- Verify the two cycle members restore inherited computed values, while the dependent property resolves through its fallback.
- Add a control where the dependent has no fallback and therefore becomes invalid and restores its inherited value.
- Add a disconnected acyclic custom property to ensure unrelated graph components remain unaffected.
- Keep tests in root `css_test.go`; modify `css.go` only if a focused regression demonstrates a defect.
- Run focused/full tests and vet where possible; record exact test-head CI. CI does not block Stage 462.

## Progress

- [ ] Audit cycle-member classification and resolution of downstream dependents.
- [x] Add `TestCSSCustomPropertyCycleMembersAndDependentFallbacks` in root `css_test.go`, covering a cyclic pair, a dependent with fallback, a dependent without fallback, inherited-value recovery, and an independent acyclic declaration.
- [x] No implementation change indicated by audit; existing cycle membership extraction distinguishes cycle members from downstream dependents.
- [ ] Focused/full tests and `go vet` not independently executable through the available GitHub connector; awaiting GitHub Actions.
- [x] Test commit `925c680ab632f35d393ca3b97e2c8b27201713d0` checked; workflow runs: CSS has relative-selector fuzz queued [50427935846](https://github.com/jilieryuyi/go-headless/actions/runs/50427935846); Go queued [50427935764](https://github.com/jilieryuyi/go-headless/actions/runs/50427935764).

## Status

IMPLEMENTED; VALIDATION PENDING.
