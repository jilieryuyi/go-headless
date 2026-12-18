# Stage 226 — CSS form-state pseudo-class composition

## Goal

Add integration regressions proving that required/optional and enabled/disabled pseudo-classes compose correctly with inherited disabled states and `:not()`.

## Plan and progress

- [x] Audit existing form-state pseudo-class and functional-selector matching paths.
- [x] Add colocated root `css_test.go` integration coverage for first-legend, fieldset, optgroup, and ordinary enabled controls.
- [x] Cover positive and negative combinations using `:not(:enabled)` and `:not(:disabled)`.
- [ ] Run focused/full tests, vet, and exact-head cross-platform CI.

## Scope

- This stage adds integration regression coverage; it does not change matching semantics.
- All CSS tests remain together in root `css_test.go`.
- Any discovered matcher defect will be fixed in a follow-up implementation commit and recorded here.

## Verification

- Test commit: pending.
- CI: pending and non-blocking for subsequent independent work.
