# Stage 368 — HTML namespace applicability for aggregate form validity pseudo-classes

## Goal

Ensure `:valid` and `:invalid` only apply aggregate form / fieldset validity semantics to HTML namespace elements. Foreign SVG / MathML elements with local names `form` or `fieldset` must not be treated as HTML form containers. Preserve real HTML form and fieldset behavior at HTML integration points.

## Planned changes

- Add an HTML namespace guard before aggregate form/fieldset validity evaluation.
- Add colocated tests in `css_validity_container_test.go` for SVG / MathML foreign lookalikes and HTML controls/containers at integration points.
- Avoid changing form-control validity behavior already guarded by `isCSSFormControl`.

## Progress

- [x] Refresh `main` and inspect aggregate validity matching and existing validity-container tests.
- [x] Identify that the form/fieldset aggregate branch dispatches by local tag name before namespace validation.
- [ ] Add the narrow namespace guard in `css.go`.
- [ ] Add foreign-content negative tests and HTML integration-point positive controls in `css_validity_container_test.go`.
- [ ] Run focused/full Go tests and vet when a checked-out workspace is available.
- [ ] Verify exact-head CI on Ubuntu, Windows, and macOS; CI does not block Stage 369.
- [ ] Update plan, roadmap, and this record with exact commits and validation.

## Status

PLANNED; IMPLEMENTATION NOT YET COMMITTED.
