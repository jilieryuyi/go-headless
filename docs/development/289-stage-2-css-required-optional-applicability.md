# Stage 289 — Required/optional applicability and barred-control boundaries

## Goal

Expand regression coverage for the distinction between `:required` / `:optional` applicability and constraint-validation candidacy (`:valid` / `:invalid`). Verify supported input types, fallback types, select/textarea, and disabled/readonly barriers without conflating the selector families.

## Plan and progress

- [x] Audit `isCSSRequiredAttributeApplicable` and `isCSSConstraintValidationCandidate`.
- [x] Review existing tests for readonly, disabled, hidden/button, range/color, and required/optional independence.
- [x] Add a table-driven applicability matrix for input types, including empty and unknown type fallback.
- [x] Add textarea/select required/optional and readonly/disabled validity-barrier coverage.
- [x] Verify form aggregate validity ignores barred controls but includes eligible required controls.
- [ ] Run focused/full CGO-disabled tests, vet, and exact-head cross-platform CI.

## Scope

Static HTML attributes only. This stage does not model runtime form-control state changes.

## Status

- Added `TestCSSRequiredOptionalApplicabilityAcrossInputTypeFallbacks` and `TestCSSRequiredOptionalTextareaSelectAndBarredValidityBoundaries` to `css_validity_container_test.go`.
- CI exposed readonly textarea incorrectly participating in constraint validation; fixed `isCSSConstraintValidationCandidate` in `css.go`.
- Test commit: [2b37c895](https://github.com/jilieryuyi/go-headless/commit/2b37c89529fb6f4597ab6f063c9b426377b9e194).
- Implementation fix: [24bd7562](https://github.com/jilieryuyi/go-headless/commit/24bd75626d8a3c66485b04320bf2404e1c9e2f81).
- The initial run [50310953511](https://github.com/jilieryuyi/go-headless/actions/runs/50310953511) failed on two findings: hidden input was incorrectly expected to match `:optional`, and readonly textarea was incorrectly treated as a validity candidate.
- Removed the invalid hidden-input expectation; corrected readonly textarea candidate gating.
- Added isolated regression `TestCSSReadonlyTextareaIsBarredFromConstraintValidation`.
- Corrective commits: [2b37c895](https://github.com/jilieryuyi/go-headless/commit/2b37c89529fb6f4597ab6f063c9b426377b9e194), [24bd7562](https://github.com/jilieryuyi/go-headless/commit/24bd75626d8a3c66485b04320bf2404e1c9e2f81), [64313fe9](https://github.com/jilieryuyi/go-headless/commit/64313fe9993167f4aac549d923983a6d3703c488).
- No workflow run is currently associated with the corrective implementation/test commits; exact-head CI remains unverified.
