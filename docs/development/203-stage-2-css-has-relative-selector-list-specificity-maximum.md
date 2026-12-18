# Stage 203 — CSS :has() relative-selector list specificity maximum

## Goal

Verify that :has() specificity is the lexicographic maximum across all valid relative-selector branches, independent of branch order, and that only authored branch compounds contribute (the synthetic anchor remains excluded).

## Plan and progress

- [x] Inspect `parseCSSRelativeSelectorList` and `maxCSSSelectorListSpecificityFromRelative`; the latter explicitly removes the synthetic anchor before computing each branch's specificity.
- [ ] Add focused multi-branch specificity regressions, including escaped identifiers and reversed branch order, in root `css_test.go`.
- [ ] Run focused/full Go tests and vet, exact-head three-platform CI, and bounded selector Fuzz.
- [ ] Record exact code/test head and CI outcomes; keep this stage open until its own validation completes.

## Constraints

- Keep all CSS selector tests and Fuzz seeds together in root `css_test.go`; implementation remains in `css.go`.
- Do not change production behavior unless the new assertions demonstrate a defect.
- Preserve the current bounded selector support and forgiving/unforgiving parsing distinctions.
- CI failures or queued jobs are recorded but do not block unrelated development.

## Initial audit

Stage 202 covers one relative branch containing an escaped class and ID across child/adjacent-sibling combinators. The implementation parses the relative-selector list, removes the synthetic anchor compound from each branch, then selects the maximum specificity tuple. Multi-branch ordering and the interaction between escaped identifiers and branch maximum selection are not yet directly asserted.

## Verification

Pending regression implementation and exact-head CI.
