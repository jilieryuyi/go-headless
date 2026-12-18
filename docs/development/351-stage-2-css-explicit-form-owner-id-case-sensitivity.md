# Stage 351 — Explicit Form Owner ID case-sensitivity regression

## Goal

Pin exact ID matching when resolving the explicit form attribute for submitter ownership. A case-mismatched form value must not silently resolve a differently cased Form ID or fall back to an ancestor Form.

## Plan and progress

- [x] Confirm Stage 350 regression and roadmap updates are committed.
- [x] Review cssRadioFormOwner explicit form attribute lookup; ID comparison is exact.
- [x] Review existing tests for empty explicit owner, duplicate IDs, and earlier non-Form ID collisions.
- [ ] Add a focused :default regression for a case-mismatched explicit form reference in css_default_state_test.go.
- [ ] Verify the unresolved explicit owner does not inherit the ancestor Form as its owner.
- [ ] Verify a normal ancestor-owned submitter remains the ancestor Form's default.
- [ ] Update stage record and roadmap after implementation.
- [ ] Record local validation availability and exact-head Actions; CI does not gate subsequent work.

## Status

PLAN RECORDED; IMPLEMENTATION NOT STARTED.
