# Stage 277 — `readonly` attribute always bars input constraint validation

## Goal

The HTML Standard states that an input with a `readonly` attribute is barred from constraint validation even when the attribute does not apply to that input type. This is separate from readonly editability and `:read-only` / `:read-write` state matching, which remain limited to readonly-capable controls.

## Plan and progress

- [x] Audit found `isCSSConstraintValidationCandidate` only bars readonly when `isCSSInputReadonlyApplicable` returns true, contrary to the standard's unconditional input readonly barring rule.
- [ ] Bar every input with a `readonly` attribute from constraint validation.
- [ ] Preserve the narrower readonly applicability predicate for editability pseudo-classes.
- [ ] Update and extend colocated tests for range, color, checkbox, and ordinary readonly inputs.
- [ ] Run focused/full tests, vet, and exact-head cross-platform CI.

## Standards reference

- [HTML Standard — readonly attribute](https://html.spec.whatwg.org/multipage/input.html#attr-input-readonly): an input with the attribute is barred from constraint validation even when readonly does not apply.

## Status

- Plan recorded; implementation pending.
