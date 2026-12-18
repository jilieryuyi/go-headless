# Stage 262 — Aggregate form validity with required radio groups

## Goal

Verify that form-level `:valid` / `:invalid` aggregation composes correctly with required radio-group validity and static form ownership.

## Plan and progress

- [x] Inspect the aggregate form traversal and radio-group missing-value calculation.
- [ ] Assert an unchecked required radio group makes its owning form `:invalid`.
- [ ] Assert a checked member makes all members and the owning form valid.
- [ ] Cover an external `form`-associated member satisfying the group.
- [ ] Cover distinct form owners so a checked radio in another form cannot satisfy the first form's group.
- [ ] Add regressions to `css_validity_container_test.go` alongside Stage 258/259 aggregate tests.
- [ ] Run focused/full tests, vet, and exact-head cross-platform CI.

## Status

- Plan recorded; integration tests pending.
