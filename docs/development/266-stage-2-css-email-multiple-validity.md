# Stage 266 — Multiple-value email constraint validation

## Goal

Model the static `type=email multiple` constraint: each comma-separated address must be non-empty and individually valid, with surrounding ASCII whitespace ignored for each address.

## Plan and progress

- [x] Audit the current email check; it validates a single string and does not split `multiple` values.
- [ ] Parse comma-separated values when `multiple` is present.
- [ ] Reject empty members and malformed addresses while retaining single-value behavior.
- [ ] Add colocated control and aggregate form tests in `css_validity_container_test.go`.
- [ ] Run focused/full tests, vet, and exact-head cross-platform CI.

## Status

- Plan recorded; implementation pending.

## Progress update

- [x] Added comma-separated parsing for `type=email multiple`.
- [x] Trimmed surrounding ASCII whitespace on each list member and reject empty/malformed members.
- [x] Kept single-email mode separate and reject comma-separated values when `multiple` is absent.
- [x] Added colocated control and form-aggregate regressions in `css_validity_container_test.go`.
- [x] Exact-head Actions run [50301369205](https://github.com/jilieryuyi/go-headless/actions/runs/50301369205): Ubuntu and Windows `go test ./...` and `go vet ./...` passed.
- [ ] macOS remains queued at last check.

Implementation commits: [e90f0d0f81545f57d24285cc2783ad78344d0960](https://github.com/jilieryuyi/go-headless/commit/e90f0d0f81545f57d24285cc2783ad78344d0960), [42024e5a7f1ac844cc2ce0165b5b5c27c7819231](https://github.com/jilieryuyi/go-headless/commit/42024e5a7f1ac844cc2ce0165b5b5c27c7819231).
Test commit: [2c7ffb85a28d473d75124b7b3b14040aa2302543](https://github.com/jilieryuyi/go-headless/commit/2c7ffb85a28d473d75124b7b3b14040aa2302543).
