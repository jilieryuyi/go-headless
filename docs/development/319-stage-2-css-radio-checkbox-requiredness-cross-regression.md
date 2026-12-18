# Stage 319 — Required radio-group and checkbox validity cross-regression

## Goal

Cross-check the distinct requiredness models for radio groups and checkboxes. A required radio member makes its same-name group value-missing until any member in the same tree root and form-owner group is checked; a checked checkbox satisfies only itself. Group names are case-sensitive, empty names do not form a group, and form ownership partitions radio groups.

## Plan and progress

- [x] Inspect `isCSSRadioGroupMissingValue`, form-owner partitioning, and checkbox checkedness.
- [ ] Add colocated tests in `css_validity_container_test.go` for a required radio and non-required same-group peer, including checked peer satisfaction.
- [ ] Verify case-sensitive names and empty-name radios do not accidentally share requiredness.
- [ ] Verify same-name radios with distinct form owners do not share checkedness.
- [ ] Compare two required checkboxes to confirm checking one never satisfies the other.
- [ ] Assert relevant form and fieldset aggregate states.
- [ ] Run focused/full Go tests and `go vet` when a checked-out Go workspace is available.
- [ ] Record exact-head GitHub Actions results independently; CI does not gate Stage 320.

## Status

PLAN RECORDED; IMPLEMENTATION NOT STARTED.
