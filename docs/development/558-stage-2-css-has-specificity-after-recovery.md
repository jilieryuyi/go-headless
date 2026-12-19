# Stage 558 — :has() specificity after invalid-branch recovery

## Goal
Verify selector specificity is computed from the surviving valid relative-selector branches of `:has()`, and discarded invalid branches cannot inflate specificity.

## Scope
- Compare a valid class branch against an invalid ID-bearing branch.
- Reverse branch order and require identical specificity.
- Verify surviving valid branches still contribute their own type/class specificity.
- Keep CSS regression tests in root `css_test.go`; change production code only if tests demonstrate a defect.

## Progress
- [x] Inspected `maxCSSSelectorListSpecificityFromRelative`; it reuses `parseCSSRelativeSelectorList`.
- [x] Added `TestCSSHasSpecificityIgnoresDiscardedInvalidBranches` with invalid ID-bearing branches in both list orders.
- [x] No production-code defect demonstrated; relative specificity already reuses the corrected forgiving parser.
- [ ] Run focused/full Go tests and vet; inspect exact-head Go and CSS Fuzz runs.
- [ ] Continue Stage 559 regardless of CI queue/failure.

## Acceptance
- Invalid branches contribute no specificity.
- Reordering valid/invalid branches does not change specificity.
- Valid branches retain their normal specificity contribution.

## Status
IMPLEMENTED; VALIDATION PENDING.

## Source correction
- [x] Corrected Go test CSS source separators before CI validation.
