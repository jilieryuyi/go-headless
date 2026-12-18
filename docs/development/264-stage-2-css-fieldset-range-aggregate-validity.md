# Stage 264 — Aggregate fieldset validity with nested range controls

## Goal

Verify fieldset aggregate validity across nested fieldsets and disabled-fieldset candidate boundaries when numeric range constraints are present.

## Plan and progress

- [x] Inspect descendant aggregation and `isCSSDisabledByFieldset` candidate handling.
- [ ] Assert an out-of-range descendant invalidates both inner and outer fieldsets.
- [ ] Assert disabled out-of-range descendants are excluded from aggregate invalidity.
- [ ] Assert an out-of-range control in the first legend remains a candidate inside a disabled fieldset.
- [ ] Add tests to `css_validity_container_test.go`.
- [ ] Run focused/full tests, vet, and exact-head cross-platform CI.

## Status

- Plan recorded; integration tests pending.
