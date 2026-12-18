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

## Progress update

- [x] Changed `:valid` / `:invalid` matching to require constraint-validation candidacy; all barred controls now match neither pseudo-class.
- [x] Preserved aggregate form/fieldset validity evaluation.
- [x] Preserved `:valid` for enabled candidate controls without constraints.
- [x] Updated disabled-fieldset and first-legend regression expectations.
- [x] Added colocated tests for readonly, hidden, button-like, and non-applicable readonly-on-range controls; existing datalist descendant tests remain in place.
- [ ] Focused/full tests, vet, and exact-head cross-platform CI pending.

Implementation commit: [01960335c871027fc5fab45c6fadfccaf59d1e60](https://github.com/jilieryuyi/go-headless/commit/01960335c871027fc5fab45c6fadfccaf59d1e60).
Test commit: [6fe0bd2f03345a4d4054f3c234db8b9d3f29a67c](https://github.com/jilieryuyi/go-headless/commit/6fe0bd2f03345a4d4054f3c234db8b9d3f29a67c).
