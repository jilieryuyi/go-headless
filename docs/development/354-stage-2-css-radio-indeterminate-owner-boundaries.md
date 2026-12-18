# Stage 354 — Radio :indeterminate state across owned and unowned groups

## Goal

Audit the radio-button `:indeterminate` pseudo-class against group membership rules. Pin the behavior for unowned same-name groups and ensure a checked peer in a different Form Owner does not clear indeterminacy.

## Plan and progress

- [x] Confirm Stage 353 unowned radio-group validity regression is committed.
- [x] Inspect matchesCSSStructuralPseudo and isCSSRadioGroupIndeterminate.
- [x] Confirm no focused radio :indeterminate regression tests exist in css_default_state_test.go.
- [ ] Add cases for an unowned same-name group with no checked member and with a checked member.
- [ ] Add same-name groups partitioned by Form Owner and verify checkedness does not leak.
- [ ] Add missing/empty-name cases to pin non-membership in radio groups.
- [ ] Update stage record and roadmap after implementation.
- [ ] Record local validation availability and exact-head Actions; CI does not gate subsequent work.

## Status

PLAN RECORDED; IMPLEMENTATION NOT STARTED.
