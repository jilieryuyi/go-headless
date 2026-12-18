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
- [x] Add HTML namespace guards to `cssRadioFormOwner`, `isCSSSubmitButton`, and explicit/ancestor form-owner resolution in `css.go` (`87db796`).
- [x] Add colocated foreign form-owner, foreign submitter, and radio-group peer regressions in `css_default_state_test.go` (`053a107`).
- [ ] Run focused/full Go tests and vet when a checked-out workspace is available.
- [x] Exact-head run [50328530343](https://github.com/jilieryuyi/go-headless/actions/runs/50328530343): Ubuntu and Windows both passed `go test ./...` and `go vet ./...`; macOS remains queued. CI does not block Stage 371.
- [ ] Update plan, roadmap, and this record with exact commits and validation.

## Status

## Commits

- Implementation: `87db796bf658076cd3e1fef1b9f8b91b13305e73`.
- Regression tests: `053a107927751d17e7218f9e643342e3ea42d9a9`.

## Validation

- Exact-head run [50328530343](https://github.com/jilieryuyi/go-headless/actions/runs/50328530343) is running on Ubuntu/Windows and queued on macOS; results pending.

## Status

IMPLEMENTATION AND COLOCATED REGRESSION TESTS COMMITTED; Ubuntu/Windows test and vet checks passed in run `50328530343`; macOS remains queued.
