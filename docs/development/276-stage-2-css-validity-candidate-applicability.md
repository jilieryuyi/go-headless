# Stage 276 — `:valid` applicability for controls barred from constraint validation

## Goal

Align the CSS validity pseudo-classes with the HTML definition: `:valid` matches candidates for constraint validation that satisfy their constraints; `:invalid` matches candidates that fail them. Controls barred from constraint validation match neither pseudo-class. This is distinct from candidate controls that have no constraints, which are valid.

## Plan and progress

- [x] Audit found `isCSSPseudoClassMatch` returns `:valid` for non-candidate form controls, contrary to the candidate-only definition.
- [ ] Return false for both pseudo-classes when a form control is barred from constraint validation.
- [ ] Preserve aggregate form/fieldset behavior and candidate controls with no constraints.
- [ ] Add colocated tests for disabled, readonly, hidden, datalist, and first-legend cases.
- [ ] Run focused/full tests, vet, and exact-head cross-platform CI.

## Standards references

- [HTML Standard — `:valid` and `:invalid`](https://html.spec.whatwg.org/multipage/semantics-other.html#selector-valid).
- [Selectors Level 4 — validity pseudo-classes](https://drafts.csswg.org/selectors-4/#validity-pseudos).

## Status

- Plan recorded; implementation pending.
