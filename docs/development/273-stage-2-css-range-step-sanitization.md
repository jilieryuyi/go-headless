# Stage 273 — Range input step-value sanitization

## Goal

Align range-input step mismatch with HTML's range value sanitization. Number inputs continue to report step mismatch; range inputs are rounded to the nearest step-aligned value within their bounds when such a value exists, preferring the greater value on exact ties.

## Plan and progress

- [x] Audit `isCSSInputStepMismatch` and identify raw range-value mismatch handling as inconsistent with the range state algorithm.
- [ ] Preserve exact rational arithmetic and number-input behavior.
- [ ] Derive the range step base and nearest in-bounds step-aligned value.
- [ ] Prefer the candidate nearest positive infinity when two are equally close.
- [ ] Keep mismatch only if no aligned value exists within the effective bounds.
- [ ] Add colocated tests in `css_validity_container_test.go`.
- [ ] Run focused/full tests, vet, and exact-head cross-platform CI.

## Standards reference

- [HTML Standard — Range state and step mismatch sanitization](https://html.spec.whatwg.org/multipage/input.html#range-state-(type=range)).

## Status

- Plan recorded; implementation pending.
