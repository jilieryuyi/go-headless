# Stage 370 — HTML namespace boundaries for form ownership and default submitters

## Goal

Ensure static form-owner and default-submitter calculations only recognize HTML namespace forms and submit controls. Foreign SVG / MathML elements named `form`, `input`, or `button` must not become form owners, submitters, or radio-group peers for HTML controls.

## Planned changes

- Restrict form-owner lookup to HTML namespace controls and HTML namespace form elements.
- Restrict submit-button discovery to HTML namespace input/button elements.
- Exclude foreign-namespace radio lookalikes from radio-group checked-state scans.
- Add colocated regressions in `css_default_state_test.go` for foreign form ancestors, foreign submitters, and radio-group peers, preserving HTML integration-point behavior.

## Progress

- [x] Inspect `cssRadioFormOwner`, `isCSSSubmitButton`, `isCSSDefaultSubmitButton`, and radio-group scans.
- [x] Identify local-name-only form and submitter discovery that can cross namespace boundaries.
- [ ] Add HTML namespace guards to form-owner and submitter helpers.
- [ ] Add colocated foreign-content regressions and HTML integration-point positive controls.
- [ ] Run focused/full Go tests and vet when a checked-out workspace is available.
- [ ] Verify exact-head CI on Ubuntu, Windows, and macOS; CI does not block Stage 371.
- [ ] Update plan, roadmap, and this record with exact commits and validation.

## Status

PLANNED; IMPLEMENTATION NOT YET COMMITTED.
