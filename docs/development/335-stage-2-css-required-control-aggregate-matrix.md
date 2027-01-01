# Stage 335 — Required Select, Checkbox, and Radio aggregate regression matrix

## Goal

Exercise all three requiredness models in one aggregate: Select placeholder selection, independent Checkbox checkedness, and Radio group checkedness. Verify that satisfying one model cannot satisfy another and that Form / Fieldset aggregate validity tracks the remaining invalid controls.

## Plan and progress

- [x] Review existing Select placeholder, Checkbox requiredness, Radio group, and mixed aggregate tests.
- [x] Add colocated tests in `css_validity_container_test.go` with valid and invalid mixed-control forms.
- [x] Verify empty required Select placeholder remains invalid until a non-placeholder option is selected.
- [x] Verify required Checkbox is satisfied only by its own checkedness.
- [x] Verify required Radio members share checkedness only within their same-name, same-owner group.
- [x] Verify Form and Fieldset aggregate validity reflects all remaining invalid controls and becomes valid when all three requiredness models are satisfied.
- [ ] Run focused/full Go tests and `go vet` when a checked-out Go workspace is available.
- [ ] Record exact-head GitHub Actions status; CI does not gate Stage 336.

## Status

PLAN RECORDED; REGRESSION TESTS COMMITTED; VALIDATION PENDING.
