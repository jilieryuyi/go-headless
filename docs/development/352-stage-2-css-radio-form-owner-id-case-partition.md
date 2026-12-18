# Stage 352 — Case-sensitive explicit Form Owner radio-group partition regression

## Goal

Verify radio-group membership uses the exact resolved Form Owner when the form attribute references an ID with different letter casing. A checked radio owned by a real Form must not satisfy a required radio whose explicit owner reference is unresolved.

## Plan and progress

- [x] Confirm Stage 351 explicit Form Owner ID case-sensitivity regression is committed.
- [x] Review existing radio-group tests for Form Owner partitioning; existing coverage uses distinct owner IDs, not case-only ID differences.
- [ ] Add a focused radio validity regression to css_validity_container_test.go.
- [ ] Verify a checked radio owned by Form ID Owner does not satisfy a required radio with form=owner.
- [ ] Verify the actual Form's checked radio group remains valid and its aggregate validity is independent.
- [ ] Update this record and roadmap after implementation.
- [ ] Record local validation availability and exact-head Actions; CI does not gate subsequent work.

## Status

PLAN RECORDED; IMPLEMENTATION NOT STARTED.
