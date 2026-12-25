# Stage 371 — HTML namespace boundaries for select option state and validity

## Goal

Ensure select/option/optgroup state and required-select validity calculations only interpret HTML namespace elements. Foreign SVG / MathML elements named select, option, or optgroup must not influence HTML option collection, placeholder-label selection, disabled-option fallback, or checked/default pseudo-classes. Preserve HTML integration-point behavior.

## Planned changes

- Restrict select display-size and placeholder-option helpers to HTML namespace select/option nodes.
- Restrict option disabled inheritance to HTML option and optgroup nodes.
- Make option collection interpret only HTML namespace select/datalist/option/optgroup nodes while continuing traversal through foreign wrappers so HTML integration-point descendants remain discoverable.
- Add colocated SVG / MathML negative tests and HTML integration-point positive controls in `css_validity_container_test.go`.
- Audit the existing `:checked`, `:default`, and `:disabled` applicability guards for option nodes.

## Progress

- [x] Inspect select option collection, placeholder detection, disabled inheritance, and required-select validity evaluation.
- [x] Identify local-name-only traversal and parent checks in select helpers.
- [x] Add HTML namespace guards to select display-size, placeholder-option, option-disabled, and option-collection helpers in `css.go` (`58fb38e`).
- [x] Add SVG / MathML foreign option, HTML integration-point option, foreign optgroup inheritance, and option pseudo-state regressions in `css_validity_container_test.go` (`ca5a227`, `a4dd56b`, `a0a447c`).
- [ ] Run focused/full Go tests and vet when a checked-out workspace is available.
- [x] Exact-head run [50330362981](https://github.com/jilieryuyi/go-headless/actions/runs/50330362981): Ubuntu and Windows passed `go test ./...` and `go vet ./...`; macOS remains queued. CI does not block Stage 372.
- [x] Update plan, roadmap, and this record with exact commits and validation; CI results will be appended when available.

## Validation notes

- Initial run [50329674636](https://github.com/jilieryuyi/go-headless/actions/runs/50329674636) failed six assertions because the HTML parser did not construct the intended foreign option descendants inside select elements. The test was corrected to construct explicit namespace-aware DOM nodes directly (`f07f285`), while retaining parser-based pseudo-class coverage separately.
- Corrected exact-head run [50330362981](https://github.com/jilieryuyi/go-headless/actions/runs/50330362981) includes the direct namespace-aware DOM fixtures; Ubuntu and Windows passed tests and vet, while macOS remains queued.

## Status

IMPLEMENTATION AND COLOCATED REGRESSION TESTS COMMITTED; INITIAL FIXTURE FAILURE CORRECTED; EXACT-HEAD CI IN PROGRESS.
