# Stage 275 — Numeric range applicability requires a valid bound

## Goal

For number inputs, CSS `:in-range` and `:out-of-range` only apply when the control has a valid numeric minimum or maximum. A malformed `min`/`max` content attribute does not establish a range limitation. Range inputs retain their built-in default bounds.

## Plan and progress

- [x] Audit `isCSSInputInRange` and identify the distinction between attribute presence and a successfully parsed numeric bound.
- [ ] Determine number-input applicability from valid parsed min/max values.
- [ ] Preserve range input default bounds and applicability.
- [ ] Add colocated tests for malformed-only bounds, mixed bounds, absent bounds, and range defaults.
- [ ] Run focused/full tests, vet, and exact-head cross-platform CI.

## Standards reference

- [HTML Standard — range limitations and min/max parsing](https://html.spec.whatwg.org/multipage/input.html#concept-input-min). 
- [HTML Standard — `:in-range` pseudo-class](https://html.spec.whatwg.org/multipage/semantics-other.html#selector-in-range).

## Status

- Plan recorded; implementation pending.
