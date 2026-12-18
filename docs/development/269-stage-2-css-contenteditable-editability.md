# Stage 269 — Contenteditable `:read-write` / `:read-only` boundaries

## Goal

Extend static editability matching beyond form controls to contenteditable elements, including inherited editing state and nested explicit boundaries.

## Plan and progress

- [x] Audit the current matcher; input/textarea state is covered, contenteditable inheritance is not.
- [ ] Resolve empty/true/plaintext-only as editable and false as a boundary.
- [ ] Let invalid contenteditable values inherit from the nearest ancestor with a valid value.
- [ ] Preserve input/textarea readonly and disabled behavior.
- [ ] Add colocated tests in `css_editability_test.go`.
- [ ] Run focused/full tests, vet, and exact-head cross-platform CI.

## Status

- Plan recorded; implementation pending.
