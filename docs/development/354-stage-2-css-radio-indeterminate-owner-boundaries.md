# Stage 354 — Radio :indeterminate state across owned and unowned groups

## Goal

Audit the radio-button `:indeterminate` pseudo-class against group membership rules. Pin the behavior for unowned same-name groups and ensure a checked peer in a different Form Owner does not clear indeterminacy.

## Plan and progress

- [x] Confirm Stage 353 unowned radio-group validity regression is committed.
- [x] Inspect matchesCSSStructuralPseudo and isCSSRadioGroupIndeterminate.
- [x] Confirm no focused radio :indeterminate regression tests existed in css_default_state_test.go.
- [x] Add cases for an unowned same-name group with no checked member and with a checked member.
- [x] Add same-name groups partitioned by Form Owner and verify checkedness does not leak.
- [x] Add missing/empty-name cases to pin non-membership in radio groups.
- [x] Keep tests in css_default_state_test.go; no production change was needed.
- [ ] Run local Go tests/vet; no local Go workspace is available in this session.
- [ ] Record exact-head GitHub Actions; CI does not gate subsequent work.

## Changes

Added TestCSSRadioIndeterminateStateRespectsGroupMembershipAndFormOwners. It verifies unowned same-name radios are indeterminate until one is checked; a checked radio owned by a different Form does not clear the target group's indeterminate state; radios with missing or empty names do not match :indeterminate.

## Validation

- Local go test ./... and go vet ./...: not run because no local Go workspace is available.
- GitHub Actions: follow up against the exact test commit; CI remains non-blocking.

## Status

REGRESSION TEST COMMITTED; VALIDATION PENDING.
