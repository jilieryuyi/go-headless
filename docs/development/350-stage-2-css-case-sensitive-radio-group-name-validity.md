# Stage 350 — Case-sensitive radio-group name validity regression

## Goal

Pin exact, case-sensitive radio name matching for required radio-group validity and aggregate Form validity. Keep all cases beside the existing CSS validity-container tests.

## Plan and progress

- [x] Confirm Stage 349 audit and current main head.
- [ ] Add required radio controls whose names differ only by case to css_validity_container_test.go.
- [ ] Verify a checked radio in a differently cased name group does not satisfy another group's required member.
- [ ] Verify checking a member in the exact matching group makes that group valid.
- [ ] Verify Form aggregate validity follows the two independent groups.
- [ ] Run local Go tests/vet if a workspace is available; otherwise record the limitation.
- [ ] Record exact-head GitHub Actions; CI does not gate subsequent work.

## Status

PLAN RECORDED; IMPLEMENTATION NOT STARTED.
