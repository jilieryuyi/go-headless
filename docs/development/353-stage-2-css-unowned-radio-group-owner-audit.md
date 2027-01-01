# Stage 353 — Unowned radio-group membership and Form Owner isolation audit

## Goal

Audit the HTML radio-group rule that controls with no Form Owner can group with other unowned controls in the same tree, while remaining separate from same-name controls owned by a Form. Identify focused missing coverage without repeating the explicit-owner and name-case tests from Stages 350–352.

## Plan and progress

- [x] Refresh main HEAD and confirm Stages 349–352 are recorded.
- [x] Review cssRadioFormOwner and radio-group validity traversal.
- [x] Check existing tests: covered explicit Form Owner partitions, but no direct same-name unowned peer pairing was found.
- [x] Confirm implementation compares nil Form Owner pointers, allowing unowned controls to group with other unowned controls.
- [x] Add a focused test proving same-name unowned radios share requiredness and checkedness.
- [x] Add a same-name Form-owned radio proving a nil-owner radio cannot borrow its checkedness.
- [x] Keep the regression in css_validity_container_test.go; no production change was needed.
- [ ] Run local Go tests/vet; no local Go workspace is available in this session.
- [ ] Record exact-head GitHub Actions; CI does not gate subsequent work.

## Changes

Added TestCSSRequiredRadioGroupsIncludeUnownedPeersButNotFormOwnedPeers. A checked unowned radio satisfies a same-name required unowned radio. A checked unowned radio does not satisfy a required radio explicitly owned by a Form with the same name; the Form aggregate remains invalid.

## Validation

- Local go test ./... and go vet ./...: not run because no local Go workspace is available.
- GitHub Actions: follow up against the exact test commit; CI remains non-blocking.

## Status

REGRESSION TEST COMMITTED; VALIDATION PENDING.
