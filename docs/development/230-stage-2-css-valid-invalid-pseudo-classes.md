# Stage 230 — CSS :valid / :invalid pseudo-classes

## Goal

Add bounded static constraint-validation pseudo-class matching for form controls.

## Plan and progress

- [x] Audit form-state normalization and existing required/disabled handling.
- [x] Fix Stage 229 submit/image default-button boolean precedence and preserve regression coverage.
- [x] Add root css_test.go coverage for required empty/non-empty values, email/url syntax, textarea and select.
- [x] Implement static validity matching for supported input/select/textarea controls.
- [x] Add composition coverage with :required, :disabled, and :not().
- [ ] Verify focused/full tests, vet, and exact-head cross-platform CI.

## Scope and limitations

- This is a bounded static approximation, not a full WHATWG constraint-validation implementation.
- Required controls are checked using markup attributes/content; select validity recognizes explicitly selected, non-disabled options.
- Email validation checks only a basic single-address shape; URL validation checks for a scheme delimiter.
- Pattern, length, numeric range, step mismatch, radio-group requiredness, custom validity, runtime values, and form= ownership are not modeled.
- Disabled controls and readonly text-like inputs are barred from constraint validation in this model.
- All CSS tests remain in root css_test.go.

## Verification

- Implementation, tests, and CI: pending. CI delays/failures do not block independent work.
