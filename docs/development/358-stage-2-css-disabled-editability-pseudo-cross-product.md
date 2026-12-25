# Stage 358 — Disabledness and editability pseudo-class cross-product

## Goal

Audit and pin the relationship between Fieldset-derived disabledness (:enabled/:disabled) and editability (:read-only/:read-write) across nested first-Legend exceptions, explicit readonly attributes, and input types that do not support readonly.

## Existing coverage reviewed

- Stage 357 verifies nested Fieldset :enabled/:disabled behavior across five control families and Form Owner reassignment.
- TestCSSReadOnlyReadWriteDisabledFieldsetLegendException covers a single disabled Fieldset and text controls.
- TestCSSRequiredReadonlyDisabledAndValidityStatesRemainIndependent covers validity/disabled/readonly separation, but not nested Legend editability pseudo-class cross-products.

## Changes

Added TestCSSDisabledAndEditabilityPseudoClassesComposeAcrossNestedFieldsets in css_validity_container_test.go. It verifies that text controls in nested first Legends are enabled and read-write when not readonly; an explicit readonly text input remains enabled but read-only; a checkbox in the same exception path is enabled but read-only because readonly does not apply to checkbox inputs; and controls beyond an inner first Legend, or inside an inner first Legend that is outside the outer first-Legend exception, remain disabled and read-only.

## Plan and progress

- [x] Refresh main HEAD, roadmap, disabled-state tests, and Actions.
- [x] Review matchesCSSStructuralPseudo and isCSSDisabledByFieldset.
- [x] Identify nested disabledness/editability cross-product gap.
- [x] Add matrix to css_validity_container_test.go.
- [x] Verify first-Legend exceptions permit editable text controls only when readonly is absent.
- [x] Verify explicit readonly text input remains enabled but read-only.
- [x] Verify checkbox remains read-only while enabled because readonly does not apply to checkbox input types.
- [x] Verify disabled controls remain read-only across inner/outer Legend boundaries.
- [x] No production change was indicated by the focused audit.
- [ ] Local Go tests/vet unavailable in this session; exact-head Actions pending.

## Validation

- Local `go test ./...` and `go vet ./...` were not run because no local Go workspace is available.
- Exact-head GitHub Actions will be checked; CI remains non-blocking.

## Status

REGRESSION TEST COMMITTED; VALIDATION PENDING.
