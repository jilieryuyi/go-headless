# Stage 352 — Case-sensitive explicit Form Owner radio-group partition regression

## Goal

Verify radio-group membership uses the exact resolved Form Owner when the form attribute references an ID with different letter casing. A checked radio owned by a real Form must not satisfy a required radio whose explicit owner reference is unresolved.

## Plan and progress

- [x] Confirm Stage 351 explicit Form Owner ID case-sensitivity regression is committed.
- [x] Review existing radio-group tests for Form Owner partitioning; existing coverage uses distinct owner IDs, not case-only ID differences.
- [x] Add a focused radio validity regression to css_validity_container_test.go.
- [x] Verify a checked radio owned by Form ID CaseOwner does not satisfy a required radio with form=caseowner.
- [x] Verify the actual Form's checked radio group remains valid and its aggregate validity is independent.
- [x] Keep the regression in the existing CSS validity-container module; no production change was needed.
- [ ] Run local Go tests/vet; no local Go workspace is available in this session.
- [ ] Record exact-head GitHub Actions; CI does not gate subsequent work.

## Changes

Added TestCSSRadioGroupsRespectCaseSensitiveExplicitFormOwnerIDs. It pairs a checked radio explicitly owned by CaseOwner with a required radio whose form attribute is caseowner. The checked member does not satisfy the unresolved-owner radio, while the real Form remains valid.

## Validation

- Local go test ./... and go vet ./...: not run because no local Go workspace is available.
- GitHub Actions: follow up against the exact test commit; CI remains non-blocking.

## Status

REGRESSION TEST COMMITTED; VALIDATION PENDING.
