# Stage 326 — Radio-group validity with disabled members and aggregate owners

## Goal

Verify that radio-group checkedness and constraint-validation barredness interact consistently. Disabled members are individually excluded from validity pseudo-classes, while a checked member in the same radio group may satisfy an enabled required member. Form-owner and fieldset aggregate boundaries must remain distinct.

## Plan and progress

- [x] Review radio grouping by tree root, name, and form owner, plus disabled-control validation candidacy.
- [ ] Add colocated tests in `css_validity_container_test.go` for disabled checked peers in a required radio group.
- [ ] Verify an enabled required radio is satisfied by a checked disabled peer in the same group.
- [ ] Verify the disabled peer itself matches neither `:valid` nor `:invalid`.
- [ ] Verify a disabled required radio does not independently poison unrelated form aggregates when its enabled group peer is checked.
- [ ] Verify a same-name radio with a different form owner cannot satisfy the required group.
- [ ] Run focused/full Go tests and `go vet` when a checked-out Go workspace is available.
- [ ] Record exact-head GitHub Actions results independently; CI does not gate Stage 327.

## Status

PLAN RECORDED; IMPLEMENTATION NOT STARTED.
