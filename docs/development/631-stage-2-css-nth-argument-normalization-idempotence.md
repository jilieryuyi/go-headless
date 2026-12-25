# Stage 631 — CSS nth argument normalization idempotence

**Status: IMPLEMENTED; GO TESTS/VET PASSED; CSS FUZZ PENDING**

## Goal
Ensure canonical normalization of valid CSS nth arguments is idempotent, including comments, selector-list serialization, nested functions, and complex selector filters.

## Plan
- [x] Added colocated regression tests in root `css_test.go`.
- [x] Covered canonical An+B forms and whitespace/comment variants.
- [x] Covered nested functional filters, quoted delimiters, and complex selector lists.
- [x] Asserted normalizing an already-normalized argument produces identical output.
- [x] Added `FuzzCSSNthArgumentNormalizationIdempotence` for accepted-input normalization stability.
- [ ] Inspect exact-head Go/vet/CSS Fuzz CI; failures or queue delays do not block Stage 632.

## Implementation
- Test commit: `0403990488580e5fb06a75412e33756181f06bd7`.
- No production change was required; this stage adds a deterministic invariant and fuzz target.
- Tests remain colocated in root `css_test.go`.

## Validation policy
CI failures and queue delays are recorded but do not block continued development.


## Validation update

- Go test and `go vet` passed on Ubuntu, Windows, and macOS in cumulative commit `52b3842b1a58f7f0b56df3103ded3171b196b249`; this commit includes this stage's tests and subsequent CSS test additions through Stage 634.
- CSS relative-selector fuzz workflow for that commit was still running at the last status check; no pass is claimed yet.
