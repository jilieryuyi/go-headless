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
- [ ] Add HTML namespace guards to select / option / optgroup helpers.
- [ ] Add foreign-content and HTML integration-point regressions in `css_validity_container_test.go`.
- [ ] Run focused/full Go tests and vet when a checked-out workspace is available.
- [ ] Verify exact-head Ubuntu, Windows, and macOS CI; CI does not block Stage 372.
- [ ] Update plan, roadmap, and this record with exact commits and validation.

## Status

PLANNED; IMPLEMENTATION NOT YET COMMITTED.
