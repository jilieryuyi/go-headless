# Stage 232 — CSS form-state pseudo-class consistency

## Goal

Align :valid and :invalid behavior for controls barred from constraint validation, and add cross-pseudo-class regression coverage.

## Plan and progress

- [x] Audit validity applicability against disabled, readonly, and inherited-disabled states.
- [x] Add css_test.go regression cases for disabled, readonly, fieldset-inherited disabled, and genuinely invalid controls.
- [x] Make barred input/select/textarea controls match :valid but never :invalid.
- [x] Preserve non-form elements and buttons as outside this validity pseudo-class subset.
- [ ] Verify focused/full tests, vet, and exact-head cross-platform CI.

## Scope and limitations

- The implementation remains a static markup approximation.
- Disabled controls, readonly text-like inputs, and controls disabled by fieldset inheritance are treated as barred from constraint validation: they match :valid and do not match :invalid.
- Only input, select, and textarea participate in this modeled validity pseudo-class behavior.
- This stage does not expand email/url syntax checks or model runtime value changes, custom validity, or complete WHATWG constraint validation.
- All CSS tests remain in root css_test.go.

## Verification

- Implementation, tests, and CI: pending. CI delays/failures do not block independent work.
