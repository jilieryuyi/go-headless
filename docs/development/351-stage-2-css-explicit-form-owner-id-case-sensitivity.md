# Stage 351 — Explicit Form Owner ID case-sensitivity regression

## Goal

Pin exact ID matching when resolving the explicit form attribute for submitter ownership. A case-mismatched form value must not silently resolve a differently cased Form ID or fall back to an ancestor Form.

## Plan and progress

- [x] Confirm Stage 350 regression and roadmap updates are committed.
- [x] Review cssRadioFormOwner explicit form attribute lookup; ID comparison is exact.
- [x] Review existing tests for empty explicit owner, duplicate IDs, and earlier non-Form ID collisions.
- [x] Add a focused :default regression for a case-mismatched explicit form reference in css_default_state_test.go.
- [x] Verify the unresolved explicit owner does not inherit the ancestor Form as its owner.
- [x] Verify a normal ancestor-owned submitter remains the ancestor Form's default.
- [x] Keep the regression in the existing CSS default-state test module; no production change was needed.
- [ ] Run local Go tests/vet; no local Go workspace is available in this session.
- [ ] Record exact-head Actions; CI does not gate subsequent work.

## Changes

Added TestCSSDefaultSubmitterExplicitFormOwnerIDIsCaseSensitive. A button with form=casesensitiveowner does not resolve a Form whose ID is CaseSensitiveOwner, and it does not fall back to its ancestor Form. The normal ancestor-owned submit button remains the default submitter.

## Validation

- Local go test ./... and go vet ./...: not run because no local Go workspace is available.
- GitHub Actions: follow up against the exact test commit; CI remains non-blocking.

## Status

REGRESSION TEST COMMITTED; VALIDATION PENDING.
