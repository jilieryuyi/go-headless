# Stage 614 — Forgiving :where() recovery with invalid UTF-8

**Status: IMPLEMENTED; VALIDATION PENDING**

## Goal
Verify `:where()` uses forgiving selector-list recovery for invalid UTF-8 branches and retains its zero-specificity semantics.

## Changes
- Added `TestCSSWhereForgivesInvalidUTF8BranchesWithoutAddingSpecificity` in root `css_test.go`.
- Constructed an invalid UTF-8 branch using a byte sequence.
- Verified the valid `.valid` branch remains matchable after invalid-branch recovery.
- Asserted `:where()` contributes zero specificity.
- Verified a normal class rule wins the cascade over the recovered `:where()` rule.
- No production code was changed; the increment is focused regression coverage.

## Files
- `css_test.go` — colocated CSS functional-selector tests.

## Validation
- Test commit: `85b80c070421c01ca5ad89eed99105d5ae64fc1d`.
- Exact-head Go tests/vet and CSS Fuzz status: pending inspection.
- Local Go execution is not available through the GitHub repository interface; no local success is claimed.
- Continue development regardless of CI queue/failure.

## Handoff
Proceed to Stage 615 while the exact-head CI runs; update validation markers when the Go and CSS Fuzz results complete.
