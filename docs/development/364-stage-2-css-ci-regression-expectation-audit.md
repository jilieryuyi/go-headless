# Stage 364 — CSS disabled-state and constraint-validity CI regression audit

## Goal

Resolve the known full-suite CI failures without masking implementation defects: audit the failed assertions against the existing CSS pseudo-class applicability and HTML form-control rules, correct only demonstrably stale or contradictory fixtures, and keep tests beside their CSS module.

## Findings and changes

- Corrected option pseudo-class fixtures: a disabled `select` or disabled ancestor `fieldset` does not make each descendant `option` / `optgroup` itself match `:disabled`; an option's own disabled attribute or a disabled containing optgroup controls that state.
- Corrected constraint-validation fixtures: readonly text inputs and textareas are barred from constraint validation and match neither `:valid` nor `:invalid`; readonly is inapplicable to range inputs, which remain candidates.
- Corrected radio/form aggregate fixtures where a form-owned required radio group made the form invalid, and where disabled controls were incorrectly expected to match validity pseudo-classes.
- Corrected the number step-mismatch fixture by specifying `min="0"`; without a valid min, the value content attribute supplies the step base.
- Added the missing external checked radio peer fixture for the satisfied explicit form-owner group.
- No production change was made: the audited CSS helpers already express the intended applicability boundaries.
- Kept all changes in the existing `css_disabled_state_test.go` and `css_validity_container_test.go` module test files.

## Plan and progress

- [x] Refresh main, plan, roadmap, relevant CSS implementation and test modules.
- [x] Inspect Ubuntu and Windows failure logs from Actions run [50324928876](https://github.com/jilieryuyi/go-headless/actions/runs/50324928876).
- [x] Identify the failed assertions and compare them with the current disabled-state / validity helper behavior.
- [x] Correct the stale disabled-option and constraint-validity test expectations.
- [x] Keep tests colocated with their CSS modules.
- [x] Commit the test corrections on `main`.
- [x] Update the development plan, roadmap, and this stage record.
- [ ] Run focused/full tests and vet on a local Go workspace (not available in this execution environment).
- [x] Validate the exact corrected code head on Ubuntu and Windows: Actions run [50325663574](https://github.com/jilieryuyi/go-headless/actions/runs/50325663574) passed `go test ./...` and `go vet ./...` on both platforms.
- [ ] macOS remains queued in run [50325663574](https://github.com/jilieryuyi/go-headless/actions/runs/50325663574); continue development while it runs.

## Commits

- Disabled-option expectations: `58ef75492a7df44da0377265a0f6b3372f8ddd6b`.
- Constraint-validity expectations: `b486f0f1e5cc2cca3bfb260fe6594df88147caac`.

## Validation

- Prior run [50324928876](https://github.com/jilieryuyi/go-headless/actions/runs/50324928876) checked code head `366b70a519bab707e526f8ff854d63643b2d1352`: Ubuntu and Windows failed in disabled-option / validity assertions; macOS was queued.
- Corrected code head `b486f0f1e5cc2cca3bfb260fe6594df88147caac` passed `go test ./...` and `go vet ./...` on Ubuntu and Windows in run [50325663574](https://github.com/jilieryuyi/go-headless/actions/runs/50325663574). macOS is still queued, so the stage remains open pending three-platform validation.

## Status

TEST EXPECTATIONS CORRECTED AND COMMITTED; EXACT-HEAD CROSS-PLATFORM VALIDATION PENDING.
