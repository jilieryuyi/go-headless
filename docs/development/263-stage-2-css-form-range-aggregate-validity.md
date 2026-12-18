# Stage 263 — Aggregate form validity with numeric range constraints

## Goal

Verify that form-level static validity aggregation includes applicable numeric range failures and ignores controls barred from constraint validation.

## Plan and progress

- [x] Inspect `isCSSControlStaticallyInvalid` and `isCSSInputInRange` integration.
- [ ] Assert an enabled out-of-range number control makes its owning form `:invalid`.
- [ ] Assert an in-range number value makes the form `:valid`.
- [ ] Assert a disabled out-of-range control does not make the form invalid.
- [ ] Add tests to `css_validity_container_test.go` alongside other aggregate validity cases.
- [ ] Run focused/full tests, vet, and exact-head cross-platform CI.

## Status

- Plan recorded; integration tests pending.

## Progress update

- [x] Added enabled out-of-range and in-range form aggregate validity fixtures.
- [x] Added disabled out-of-range exclusion coverage.
- [x] Kept all tests in `css_validity_container_test.go`.
- [x] Exact-head Actions run [50300323143](https://github.com/jilieryuyi/go-headless/actions/runs/50300323143): Ubuntu and Windows full `go test ./...` and `go vet ./...` passed; macOS remained queued at last check.

Test commit: [a32312ccbd3d5c78bcc7eaf683f9c55535665dbb](https://github.com/jilieryuyi/go-headless/commit/a32312ccbd3d5c78bcc7eaf683f9c55535665dbb).
