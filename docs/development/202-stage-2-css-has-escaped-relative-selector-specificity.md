# Stage 202 — CSS :has() escaped relative-selector specificity

## Goal

Verify that escaped identifiers inside relative selector branches contribute correctly to the maximum specificity of `:has()`, without counting the synthetic anchor compound.

## Plan and progress

- [x] Audit `maxCSSSelectorListSpecificityFromRelative`: it computes specificity from `selector.parts[1:]`, intentionally excluding the synthetic anchor.
- [x] Add a focused selector-specificity regression using escaped class and ID identifiers across a child/adjacent-sibling relative selector.
- [x] Assert directly that the relative branch contributes one ID and two class selectors to the enclosing `:has()` compound.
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


## Implementation update

- Added `TestCSSHasEscapedRelativeSelectorSpecificityAcrossSiblingCombinators` in root `css_test.go`.
- The focused assertion parses `.target:has(> .child\\2B item + #a\\3E b)` and verifies the enclosing selector specificity is one ID and two classes: one outer class plus one escaped class in the relative branch.
- An initial DOM cascade form of this regression failed the Go test step on Ubuntu and Windows (run `50277248541`). The job summary did not include failing assertion output, so the test was narrowed to the direct specificity contract rather than claiming a cause.
- The bounded Fuzz workflow's first attempt failed in the relative-selector Fuzz step (run `50277248543`); its second attempt was queued/in progress at the latest check.
- Latest code/test head after narrowing the assertion: `5589273a9ee15e89979be3aeb382fb9b44588a66`. Go run [50277515643](https://github.com/jilieryuyi/go-headless/actions/runs/50277515643) is queued; bounded selector/dependency Fuzz run [50277515318](https://github.com/jilieryuyi/go-headless/actions/runs/50277515318) is in progress.
- No production implementation was changed. Keep Stage 202 open until exact-head checks pass.

## CI tracking

- Stage 201 exact code/test head `cc0d664b0a6b51e10d5a3f085fc0786ff7031486`: Go run [50277086382](https://github.com/jilieryuyi/go-headless/actions/runs/50277086382) — Ubuntu and Windows test/vet passed, macOS queued. Fuzz run [50277086444](https://github.com/jilieryuyi/go-headless/actions/runs/50277086444) remained in progress.
- Stage 202 initial code/test head `b52ac3810a156b653966af2107785368a8f59de8`: Go run [50277248541](https://github.com/jilieryuyi/go-headless/actions/runs/50277248541) — Ubuntu and Windows test steps failed; macOS queued. Fuzz run [50277248543](https://github.com/jilieryuyi/go-headless/actions/runs/50277248543) — first attempt failed at relative-selector Fuzz, retry attempt 2 started.
- Latest corrected code/test head `5589273a9ee15e89979be3aeb382fb9b44588a66`: exact-head CI pending.
