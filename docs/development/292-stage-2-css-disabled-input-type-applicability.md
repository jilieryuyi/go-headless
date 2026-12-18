# Stage 292 — Disabled-state input-type applicability matrix

## Goal

Lock down that `:enabled` and `:disabled` apply to every input type, including missing, empty, and unknown type values, without conflating input-type applicability with constraint-validation or readonly applicability.

## Plan and progress

- [x] Inspect the `:enabled` / `:disabled` matcher and confirm it gates by the input element, not by input type.
- [x] Review existing disabled-state and input-type test coverage.
- [ ] Add a colocated input-type matrix to `css_disabled_state_test.go`.
- [ ] Cover direct disabled attributes and disabled-fieldset inheritance for representative input types.
- [ ] Cover missing, empty, and unknown type fallback without treating these as non-input elements.
- [ ] Run focused/full CGO-disabled tests and vet; record exact-head cross-platform CI independently.
- [ ] Update roadmap and stage record with implementation and verification evidence.

## Scope

Static HTML attribute state only. Runtime IDL property changes and form submission behavior remain out of scope. Tests stay beside the CSS pseudo-class implementation in the repository root.

## Status

PLANNED. No implementation or validation is claimed yet. CI queue/failure does not block the next development increment.
