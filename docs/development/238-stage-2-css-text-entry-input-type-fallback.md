# Stage 238 — CSS text-entry input type fallback

## Goal

Align static :read-write and :placeholder-shown matching with the HTML input type state fallback: empty or unrecognized type values use the Text state rather than becoming unsupported controls.

## Plan and progress

- [x] Audit existing text-entry pseudo-class applicability and prior regression coverage.
- [x] Identify the gap: empty and invalid input type values are currently rejected by explicit allowlists.
- [ ] Add one shared helper that recognizes text-entry input types while preserving known non-text states.
- [ ] Add colocated css_test.go positive/negative tests for omitted, empty, and unknown type values, plus known non-text types.
- [ ] Run focused/full Go tests and vet; record exact-head cross-platform CI.

## Scope and limitations

- Static HTML attribute state only; runtime value changes and browser focus/editing state are not modeled.
- Do not broaden :read-write or :placeholder-shown to known non-text input types.
- Keep tests in root css_test.go beside the CSS implementation.
- CI failures remain feedback and do not block further development.

## Commits

- Plan: pending.
- Implementation and tests: pending.
- Verification: pending.
