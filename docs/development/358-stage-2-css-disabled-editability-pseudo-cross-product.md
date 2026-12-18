# Stage 358 — Disabledness and editability pseudo-class cross-product

## Goal

Audit and pin the relationship between Fieldset-derived disabledness (:enabled/:disabled) and editability (:read-only/:read-write) across nested first-Legend exceptions, explicit readonly attributes, and input types that do not support readonly.

## Existing coverage reviewed

- Stage 357 verifies nested Fieldset :enabled/:disabled behavior across five control families and Form Owner reassignment.
- TestCSSReadOnlyReadWriteDisabledFieldsetLegendException covers a single disabled Fieldset and text controls.
- TestCSSRequiredReadonlyDisabledAndValidityStatesRemainIndependent covers validity/disabled/readonly separation, but not nested Legend editability pseudo-class cross-products.

## Plan and progress

- [x] Refresh main HEAD, roadmap, disabled-state tests, and Actions.
- [x] Review matchesCSSStructuralPseudo and isCSSDisabledByFieldset.
- [x] Identify focused gap: nested Fieldset disabledness and read-only/read-write state asserted together, including readonly-inapplicable input types.
- [ ] Add a matrix to css_validity_container_test.go.
- [ ] Verify first-Legend exceptions permit editable text controls only when readonly is absent.
- [ ] Verify disabled controls are read-only even when their own Fieldset is inside a first Legend that is exempt at an inner level but not an outer level.
- [ ] Verify checkbox remains read-only while enabled because readonly does not apply to checkbox input types.
- [ ] Update stage record and roadmap; no production change without a demonstrated mismatch.
- [ ] Record local validation and exact-head Actions; CI remains non-blocking.

## Status

PLAN RECORDED; IMPLEMENTATION NOT STARTED.
