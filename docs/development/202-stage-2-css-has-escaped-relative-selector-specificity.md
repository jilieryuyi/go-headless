# Stage 202 — CSS :has() escaped relative-selector specificity

## Goal

Verify that escaped identifiers inside relative selector branches contribute correctly to the maximum specificity of `:has()`, without counting the synthetic anchor compound.

## Plan and progress

- [x] Audit `maxCSSSelectorListSpecificityFromRelative`: it computes specificity from `selector.parts[1:]`, intentionally excluding the synthetic anchor.
- [x] Add a DOM cascade regression using escaped class and ID identifiers across a child/adjacent-sibling relative selector.
- [x] Assert that the relative branch contributes its ID and class specificity to the enclosing `:has()` selector.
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
- The test compares an ID-only declaration with a class + `:has()` declaration whose relative branch contains an escaped class and escaped ID joined by child/adjacent-sibling combinators.
- Expected cascade winner is the `:has()` rule because its relative branch contributes one ID and one additional class specificity beyond the outer class.
- Corrected the Go interpreted-string fixture to pass one CSS escape introducer at runtime. Latest code/test head: `b52ac3810a156b653966af2107785368a8f59de8`.
- No production code changed; this stage adds coverage for the existing relative-specificity contract.

## CI tracking

- Stage 201 code/test head `cc0d664b0a6b51e10d5a3f085fc0786ff7031486`: Go run [50277086382](https://github.com/jilieryuyi/go-headless/actions/runs/50277086382) — Ubuntu test/vet passed; Windows test/vet passed with job cleanup in progress; macOS queued. Bounded selector/dependency Fuzz run [50277086444](https://github.com/jilieryuyi/go-headless/actions/runs/50277086444) in progress.
- Exact-head Go run [50277248541](https://github.com/jilieryuyi/go-headless/actions/runs/50277248541): Ubuntu and Windows jobs in progress, macOS queued. Bounded selector/dependency Fuzz run [50277248543](https://github.com/jilieryuyi/go-headless/actions/runs/50277248543) failed in its first attempt at the relative-selector Fuzz step (later fuzz steps skipped). GitHub Actions failed-job retry attempt 2 was queued. The run's job summary does not expose the failing input; inspect retry output before deciding whether a code/test fix is needed.
- Stage 201 remains open: exact-head Go run [50277086382](https://github.com/jilieryuyi/go-headless/actions/runs/50277086382) has Ubuntu/Windows test and vet successful, macOS queued; bounded Fuzz run [50277086444](https://github.com/jilieryuyi/go-headless/actions/runs/50277086444) still in progress.
