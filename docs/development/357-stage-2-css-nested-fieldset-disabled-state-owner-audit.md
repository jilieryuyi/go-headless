# Stage 357 — Nested Fieldset disabled-state pseudo-class ownership audit

## Goal

Pin the interaction of :enabled/:disabled with nested disabled Fieldsets, first-Legend exceptions, control families, and explicit Form Owner reassignment. Keep disabled-state matching independent from Form ownership and constraint-validation aggregation.

## Existing coverage reviewed

- TestCSSDisabledPseudoClassApplicabilityAndFieldsetLegendBoundary covers basic disabled Fieldset and nested Fieldset descendants.
- TestCSSReadOnlyReadWriteDisabledFieldsetLegendException covers the first-Legend exception for text controls.
- TestCSSDisabledFieldsetCheckboxesRespectExplicitFormOwners covers checkbox validity and Form Owner reassignment, but not the disabled-state pseudo-class matrix.
- TestCSSRequiredRadioGroupsRespectNestedDisabledFieldsetLegendExceptions covers nested radio validity, but not :enabled/:disabled selectors.

## Plan and progress

- [x] Refresh main HEAD, roadmap, tests, and queued Actions.
- [x] Review isCSSDisabledByFieldset ancestor traversal and first-Legend branch logic.
- [x] Identify a focused gap: cross-family :enabled/:disabled assertions for controls inside nested first Legends with explicit Form Owner reassignment.
- [ ] Add a regression matrix in the existing CSS disabled-state test module.
- [ ] Verify controls in first Legends remain enabled even when their Form Owner is external.
- [ ] Verify descendants in later Legends and non-Legend branches remain disabled across nested Fieldsets.
- [ ] Verify Form Owner changes do not alter disabledness.
- [ ] Update stage record and roadmap; run no duplicate or speculative production changes.
- [ ] Record local validation and exact-head CI status; CI remains non-blocking.

## Status

PLAN RECORDED; IMPLEMENTATION NOT STARTED.
