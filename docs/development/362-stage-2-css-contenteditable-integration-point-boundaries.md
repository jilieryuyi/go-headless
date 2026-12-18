# Stage 362 — Contenteditable across foreign-content HTML integration points

## Goal

Validate that CSS `:read-only` / `:read-write` contenteditable matching follows HTML namespace semantics across SVG and MathML HTML integration points.

## Plan

- [ ] Audit SVG `foreignObject` and MathML `annotation-xml` integration-point behavior in the HTML parser.
- [ ] Add focused tests in `css_editability_test.go` for HTML descendants and their editing-state boundaries.
- [ ] Confirm foreign namespace attributes do not become HTML global attributes.
- [ ] Confirm inherited HTML editing state crosses foreign-content descendants without foreign attributes overriding it.
- [ ] Run focused/full tests and vet when a local Go workspace is available; inspect exact-head Actions independently.
- [ ] Update the development plan and roadmap with results.

## Status

PLAN RECORDED; IMPLEMENTATION NOT STARTED.
