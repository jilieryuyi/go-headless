# Stage 272 — Range input value sanitization for range pseudo-classes

## Goal

Align static `:in-range` / `:out-of-range` matching for `input[type=range]` with the HTML range value sanitization algorithm. Unlike number inputs, range controls always have a numeric value: absent, empty, or malformed values resolve to the default, and values outside valid bounds are clamped.

## Plan and progress

- [x] Audit the current raw-attribute range matcher and identify the mismatch with range control value semantics.
- [ ] Compute default minimum/maximum (0 and 100) and the midpoint default, or minimum when maximum is below minimum.
- [ ] Sanitize missing/empty/invalid values to the default and clamp values to valid bounds.
- [ ] Preserve number input behavior.
- [ ] Add colocated `css_test.go` coverage for default/custom bounds, malformed and empty values, clamping, reversed bounds, and validity composition.
- [ ] Run focused/full tests, vet, and exact-head cross-platform CI.

## Standards references

- [HTML Standard — Range state](https://html.spec.whatwg.org/multipage/input.html#range-state-(type=range)).
- [MDN — input type=range value and validation](https://developer.mozilla.org/en-US/docs/Web/HTML/Reference/Elements/input/range).

## Status

- Plan recorded; implementation pending.
