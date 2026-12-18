# Stage 369 — HTML namespace boundaries for disabled fieldset and datalist ancestry

## Goal

Ensure HTML disabled-fieldset inheritance and datalist constraint-validation barring only recognize actual HTML namespace ancestors. Foreign SVG / MathML elements named `fieldset` or `datalist` must not affect HTML controls nested at HTML integration points.

## Planned changes

- Restrict `isCSSDisabledByFieldset` ancestor discovery and first-legend handling to HTML namespace elements.
- Restrict `isCSSInsideDatalist` to HTML namespace datalist ancestors.
- Add colocated tests for HTML controls under foreign SVG / MathML lookalikes and positive controls for genuine HTML ancestors.

## Progress

- [x] Inspect fieldset disabled inheritance, first-legend exception, datalist candidate barring, and existing colocated tests.
- [x] Identify ancestor traversal that currently checks local tag names without namespace validation.
- [ ] Add narrow HTML namespace checks to the ancestor helpers.
- [ ] Add regressions in `css_disabled_state_test.go` and `css_validity_container_test.go`.
- [ ] Run focused/full Go tests and vet when a checked-out workspace is available.
- [ ] Verify exact-head CI on Ubuntu, Windows, and macOS; CI does not block Stage 370.
- [ ] Update plan, roadmap, and this record with exact commits and validation.

## Status

PLANNED; IMPLEMENTATION NOT YET COMMITTED.
