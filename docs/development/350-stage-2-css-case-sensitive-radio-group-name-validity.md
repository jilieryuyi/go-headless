# Stage 350 — Case-sensitive radio-group name validity regression

## Goal

Pin exact, case-sensitive radio name matching for required radio-group validity and aggregate Form validity. Keep all cases beside the existing CSS validity-container tests.

## Plan and progress

- [x] Confirm Stage 349 audit and current main head.
- [x] Add required radio controls whose names differ only by case to css_validity_container_test.go.
- [x] Verify a checked radio in a differently cased name group does not satisfy another group's required member.
- [x] Verify checking a member in the exact matching group makes that group valid.
- [x] Verify Form aggregate validity follows the two independent groups.
- [x] Keep the regression in the existing CSS validity-container test module; no production change was needed.
- [ ] Run local Go tests/vet; no local Go workspace is available in this session.
- [ ] Record exact-head GitHub Actions; CI does not gate subsequent work.

## Changes

Added TestCSSRequiredRadioGroupsMatchNamesCaseSensitively. The test pairs a required radio named Choice with a checked radio named choice and verifies that the differently cased name does not satisfy requiredness. A second Form verifies that an exactly matching checked peer satisfies its required group.

## Validation

- Local go test ./... and go vet ./...: not run because no local Go workspace is available.
- GitHub Actions: follow up against the exact test commit; CI remains non-blocking.

## Status

REGRESSION TEST COMMITTED; VALIDATION PENDING.
