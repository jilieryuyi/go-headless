# Stage 229 — CSS :default pseudo-class

## Goal

Add static matching for default checked controls, selected options, and a form's default submit button.

## Plan and progress

- [x] Audit existing checked-state matching and selector normalization.
- [x] Add root css_test.go coverage for checked checkbox/radio, selected option, first submit button, and negative cases.
- [x] Implement :default for checkbox/radio with checked attribute and option with selected attribute.
- [x] Identify the first submit-capable button/input in an ancestor form as that form's default submit button.
- [x] Add composition tests with :required, :enabled, :disabled, and :not().
- [ ] Verify focused/full tests, vet, and exact-head cross-platform CI.

## Scope and limitations

- Submit button association is limited to ancestor form ownership; explicit form= ownership and controls outside the form subtree are not modeled.
- For options, explicit selected attributes are modeled; implicit selectedness when a single-select has no selected option is not inferred.
- For checkbox/radio, default checkedness is based on the checked content attribute, not runtime checkedness.
- All CSS tests remain in root css_test.go.

## Verification

- Implementation, tests, and CI: pending. CI queue/failure does not block independent work.
