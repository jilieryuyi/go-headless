# Stage 357 — Nested Fieldset disabled-state pseudo-class ownership audit

## Goal

Pin the interaction of :enabled/:disabled with nested disabled Fieldsets, first-Legend exceptions, control families, and explicit Form Owner reassignment. Keep disabled-state matching independent from Form ownership and constraint-validation aggregation.

## Existing coverage reviewed

- TestCSSDisabledPseudoClassApplicabilityAndFieldsetLegendBoundary covers basic disabled Fieldset and nested Fieldset descendants.
- TestCSSReadOnlyReadWriteDisabledFieldsetLegendException covers the first-Legend exception for text controls.
- TestCSSDisabledFieldsetCheckboxesRespectExplicitFormOwners covers checkbox validity and Form Owner reassignment, but not the disabled-state pseudo-class matrix.
- TestCSSRequiredRadioGroupsRespectNestedDisabledFieldsetLegendExceptions covers nested radio validity, but not :enabled/:disabled selectors.

## Changes

Added TestCSSDisabledStatePseudoClassesRespectNestedFieldsetLegendAndFormOwners in css_validity_container_test.go. It covers text input, checkbox, radio, textarea, and select controls with explicit Form Owner reassignment inside nested disabled Fieldsets. It verifies that controls inside the first Legend of both disabled Fieldsets remain enabled when both exception paths apply; controls after the inner Legend remain disabled; and an inner first-Legend control is still disabled when its containing outer Fieldset's first-Legend exception does not apply. Form Owner reassignment does not alter disabledness.

## Plan and progress

- [x] Refresh main HEAD, roadmap, tests, and queued Actions.
- [x] Review isCSSDisabledByFieldset ancestor traversal and first-Legend branch logic.
- [x] Identify cross-family :enabled/:disabled coverage gap with explicit Form Owner reassignment.
- [x] Add the regression matrix in css_validity_container_test.go.
- [x] Verify first-Legend exceptions across nested disabled Fieldsets and control families.
- [x] Verify later-Legend and non-Legend branches remain disabled.
- [x] Verify Form Owner changes do not alter disabledness.
- [x] No production change was indicated by the focused audit.
- [ ] Local Go tests/vet unavailable in this session; exact-head Actions pending.

## Validation

- Local `go test ./...` and `go vet ./...` were not run because no local Go workspace is available.
- Exact-head GitHub Actions will be checked; CI remains non-blocking.

## Status

REGRESSION TEST COMMITTED; VALIDATION PENDING.
