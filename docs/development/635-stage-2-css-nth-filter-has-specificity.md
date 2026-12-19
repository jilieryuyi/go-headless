# Stage 635 — Maximum specificity of :has() branches inside nth filters

**Status: IMPLEMENTED; VALIDATION PENDING**

## Goal
Verify a nested `:has()` filter contributes the maximum specificity of its relative selector list to the containing nth-child selector, including non-matching branches.

## Plan
- [x] Added `TestCSSNthFilterNestedHasUsesMaximumRelativeSpecificity` in root `css_test.go`.
- [x] Used a matching class branch alongside a non-matching ID branch.
- [x] Asserted the nth-filter selector matches the target and wins the cascade by maximum relative specificity.
- [x] Covered selector specificity directly and after serialization round-trip.
- [ ] Inspect exact-head Go/vet/CSS Fuzz CI; failures or queue delays do not block Stage 636.

## Implementation
- Test commit: `0483c7ccf2d974e3375bc052d680fe5b60ceb19b`.
- No production change was required; the test locks in the existing maximum-branch specificity behavior.
- Tests remain colocated in root `css_test.go`.

## Validation policy
CI failures and queue delays are recorded but do not block continued development.


## Validation update

- Go tests and `go vet` passed on Ubuntu, Windows, and macOS for test commit `0483c7ccf2d974e3375bc052d680fe5b60ceb19b` (workflow run `50458488025`).
- CSS relative-selector fuzz workflow for this commit was still running at the last status check.
