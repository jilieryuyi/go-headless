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

## Progress update

- [x] `isCSSConstraintValidationCandidate` now bars every input with a `readonly` attribute, regardless of whether the input type supports readonly behavior.
- [x] Kept `isCSSInputReadonlyApplicable` limited to the readonly-capable types for `:read-only` / `:read-write` matching.
- [x] Updated candidate tests: readonly date/number/range/color/checkbox inputs are barred; editable date/number controls remain candidates.
- [x] Exact-head run [50305764688](https://github.com/jilieryuyi/go-headless/actions/runs/50305764688): Ubuntu and Windows full tests and vet passed; macOS remained queued at last check.

Implementation commit: [215b74d7570e5924491bede1ca9d12c2e5e09362](https://github.com/jilieryuyi/go-headless/commit/215b74d7570e5924491bede1ca9d12c2e5e09362).
Test commits: [54ef2c26405619dc11e0c77857a16781f2b7fd51](https://github.com/jilieryuyi/go-headless/commit/54ef2c26405619dc11e0c77857a16781f2b7fd51), [606b94be2ad1547c6bd154cd4cad6a6e94a213d7](https://github.com/jilieryuyi/go-headless/commit/606b94be2ad1547c6bd154cd4cad6a6e94a213d7).

## CI update

- [x] Exact-head run [50305764688](https://github.com/jilieryuyi/go-headless/actions/runs/50305764688): Ubuntu full tests and vet passed.
- [x] Windows full tests and vet subsequently passed.
- [ ] macOS remained queued at last check.
