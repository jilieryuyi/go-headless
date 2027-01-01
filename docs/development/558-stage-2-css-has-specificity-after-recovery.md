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
- [ ] CSS relative-selector Fuzz remains in progress on test commit `5abb8265f274aacf8cdb469d06575e1e0dd79a7f` ([50448100421](https://github.com/jilieryuyi/go-headless/actions/runs/50448100421)).
- [ ] Go CI is queued ([50448100397](https://github.com/jilieryuyi/go-headless/actions/runs/50448100397)); stage validation pending.
- [ ] Continue Stage 559 regardless of CI queue/failure.

## Acceptance
- Invalid branches contribute no specificity.
- Reordering valid/invalid branches does not change specificity.
- Valid branches retain their normal specificity contribution.

## Status
IMPLEMENTED; VALIDATION PENDING.

## Source correction
- [x] Corrected Go test CSS source separators before CI validation.
