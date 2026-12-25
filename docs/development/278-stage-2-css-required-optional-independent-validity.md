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

## Progress update

- [x] Added colocated regression coverage for readonly-required and disabled-required controls: both match `:required` while matching neither `:valid` nor `:invalid`.
- [x] Added readonly/disabled optional controls and checked `:optional` applicability independently of constraint validation.
- [x] Added negative cases for range, color, hidden, and button input types where `required` does not apply.
- [x] Added readonly textarea and disabled select coverage.
- [ ] Focused/full tests, vet, and exact-head cross-platform CI pending.

Test commit: [5a92a899bb3fea31d321f7aefcec9c167d24047c](https://github.com/jilieryuyi/go-headless/commit/5a92a899bb3fea31d321f7aefcec9c167d24047c).

## CI update

- [ ] Exact-head push run [50306217023](https://github.com/jilieryuyi/go-headless/actions/runs/50306217023) was queued at last check; validation is pending.

## CI update

- [x] Exact-head run [50306217023](https://github.com/jilieryuyi/go-headless/actions/runs/50306217023): Ubuntu and Windows full tests and vet passed.
- [ ] macOS remained queued at last check.
