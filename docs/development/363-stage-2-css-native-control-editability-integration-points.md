# Stage 363 — Native form-control editability at foreign-content HTML integration points

## Goal

Ensure native HTML input and textarea editability rules remain authoritative when those controls are parsed inside SVG and MathML HTML integration points.

## Plan

- [ ] Audit input/textarea namespace and editability behavior at SVG `foreignObject` and MathML `annotation-xml`.
- [ ] Add colocated tests in `css_editability_test.go` for editable, readonly, and disabled native controls.
- [ ] Verify contenteditable ancestors do not override native control editability.
- [ ] Run focused/full tests and vet when a local Go workspace is available; inspect exact-head Actions independently.
- [ ] Update development plan, roadmap, and this record.

## Status

PLAN RECORDED; IMPLEMENTATION NOT STARTED.
