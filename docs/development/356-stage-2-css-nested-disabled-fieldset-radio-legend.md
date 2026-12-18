# Stage 356 — Nested disabled Fieldset Legend radio requiredness regression

## Goal

Add radio-specific coverage for nested disabled Fieldset first-Legend exceptions. Existing nested Fieldset tests cover text controls and checkbox controls, while existing radio disabled-member tests do not combine radio groups with nested first-Legend ancestry.

## Plan and progress

- [x] Confirm Stage 355 Fieldset/radio aggregate audit is complete.
- [x] Review isCSSDisabledByFieldset first-Legend ancestor traversal.
- [x] Confirm existing nested disabled Fieldset Legend regressions do not use radio controls.
- [ ] Add nested Fieldset radio requiredness cases in css_validity_container_test.go.
- [ ] Verify a radio in the first Legend of each applicable disabled Fieldset remains a validation candidate.
- [ ] Verify a checked peer in a separate Form Owner cannot satisfy that radio group.
- [ ] Verify an eligible same-owner checked peer satisfies requiredness without changing Fieldset aggregate scoping.
- [ ] Update stage record and roadmap after implementation.
- [ ] Record local validation availability and exact-head Actions; CI does not gate subsequent work.

## Status

PLAN RECORDED; IMPLEMENTATION NOT STARTED.
