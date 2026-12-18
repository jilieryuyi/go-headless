# Stage 278 — Separate `:required` / `:optional` from constraint-validation candidacy

## Goal

Keep the requiredness pseudo-classes independent from constraint-validation candidacy. A readonly or disabled control can still be a required control for selector matching even though it is barred from constraint validation. Likewise, a control whose type supports `required` and lacks the attribute is optional even if readonly or disabled. Types for which `required` does not apply match neither pseudo-class.

## Plan and progress

- [x] Audit confirmed the matcher should use `isCSSRequiredAttributeApplicable` and the attribute-presence bit, not `isCSSConstraintValidationCandidate`.
- [ ] Add tests for readonly-required and disabled-required controls matching `:required` but neither `:valid` nor `:invalid`.
- [ ] Add tests for readonly/disabled controls without `required` matching `:optional`.
- [ ] Verify range/color/hidden/button-like inputs match neither pseudo-class.
- [ ] Run focused/full tests, vet, and exact-head cross-platform CI.

## Standards references

- [HTML Standard — matching HTML elements using selectors](https://html.spec.whatwg.org/multipage/semantics-other.html#selector-required).
- [MDN — required attribute](https://developer.mozilla.org/en-US/docs/Web/HTML/Reference/Attributes/required).

## Status

- Plan recorded; regression tests pending.
