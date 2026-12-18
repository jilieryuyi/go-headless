# Stage 288 — Required select placeholder and default-selection boundaries

## Goal

Lock down static `:valid` / `:invalid` behavior for required select controls, especially the placeholder-label option definition and the interaction with default selection, explicit selectedness, display size, multiple selection, and optgroup nesting.

## Plan and progress

- [x] Audit `isCSSSelectPlaceholderOption`, `cssSelectOptions`, `isCSSSelectDisplaySizeOne`, and required-select validity evaluation.
- [x] Confirm there is no dedicated regression matrix for these select validity boundaries in `css_validity_container_test.go`.
- [ ] Add colocated tests for direct first-child placeholder options versus options inside optgroups.
- [ ] Cover implicit default selection and explicit selected-option precedence.
- [ ] Cover `multiple` and `size` applicability so placeholder-label treatment is not over-applied.
- [ ] Cover nested optgroup traversal boundaries and aggregate form validity.
- [ ] Run focused/full CGO-disabled tests, vet, and exact-head cross-platform CI.

## Scope

Static parsed markup only. This stage does not model dynamic selectedness changes made by script or user interaction.

## Status

- Plan recorded; regression tests pending.
