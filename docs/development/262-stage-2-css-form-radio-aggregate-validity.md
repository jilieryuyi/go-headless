# Stage 262 — Aggregate form validity with required radio groups

## Goal

Verify that form-level `:valid` / `:invalid` aggregation composes correctly with required radio-group validity and static form ownership.

## Plan and progress

- [x] Inspect the aggregate form traversal and radio-group missing-value calculation.
- [ ] Assert an unchecked required radio group makes its owning form `:invalid`.
- [ ] Assert a checked member makes all members and the owning form valid.
- [ ] Cover an external `form`-associated member satisfying the group.
- [ ] Cover distinct form owners so a checked radio in another form cannot satisfy the first form's group.
- [ ] Add regressions to `css_validity_container_test.go` alongside Stage 258/259 aggregate tests.
- [ ] Run focused/full tests, vet, and exact-head cross-platform CI.

## Status

- Plan recorded; integration tests pending.

## Progress update

- [x] Added unchecked/checked required-radio group integration coverage for form aggregate validity.
- [x] Added external `form` association and cross-form isolation coverage in `css_validity_container_test.go`.
- [x] Exact-head Actions run [50300198037](https://github.com/jilieryuyi/go-headless/actions/runs/50300198037): Ubuntu and Windows full `go test ./...` and `go vet ./...` passed; macOS remained queued at last check.

Implementation/test commit: [323628a4e9890891f7773961004a4b19c511d82e](https://github.com/jilieryuyi/go-headless/commit/323628a4e9890891f7773961004a4b19c511d82e).
