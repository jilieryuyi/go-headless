# Stage 202 — CSS :has() escaped relative-selector specificity

## Goal

Verify that escaped identifiers inside relative selector branches contribute correctly to the maximum specificity of `:has()`, without counting the synthetic anchor compound.

## Plan and progress

- [x] Audit `maxCSSSelectorListSpecificityFromRelative`: it computes specificity from `selector.parts[1:]`, intentionally excluding the synthetic anchor.
- [ ] Add a DOM cascade regression using escaped class and ID identifiers across a child/adjacent-sibling relative selector.
- [ ] Assert that the relative branch contributes its ID and class specificity to the enclosing `:has()` selector.
- [ ] Run focused/full tests, vet, three-platform CI, and bounded selector Fuzz; record exact-head results and continue independently of CI state.

## Constraints

- Keep all selector tests in root `css_test.go`; no separate test file for this module.
- Do not change specificity implementation unless the regression demonstrates a defect.
- Keep Stage 201 matching verification and Stage 202 specificity verification independently tracked.
- CI failures or queued jobs do not block the next planned development step.

## Initial audit

The current implementation deliberately removes the synthetic anchor compound before calculating relative selector specificity. Existing coverage checks escaped ID specificity in a direct-child `:has()` selector, but not the combination of an escaped class, escaped ID, and sibling combinator in one relative branch. The planned cascade test makes the expected specificity observable against a competing ID selector.

## Verification

Pending implementation and exact-head CI.
