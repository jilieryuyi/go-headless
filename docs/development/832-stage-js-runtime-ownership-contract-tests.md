# Stage 832 — Runtime ownership contract tests

**Status: focused contract tests committed; local execution and CI verification pending**

## Goal

Turn the first two runtime ownership invariants into executable tests without changing the imported engine API: independent Runtime instances have independent globals, and a single Runtime preserves globals across sequential executions.

## Work items

- [x] Add isolated-runtime global-state regression coverage in `js/runtime_ownership_test.go`.
- [x] Add sequential-execution persistence coverage in the same JS package test file.
- [ ] Run the focused ownership tests and complete `go test ./js/...`.
- [ ] Run `CGO_ENABLED=0 go test ./...`, race tests, and `go vet ./...`.
- [ ] Inspect exact-head GitHub Actions; queued or failed CI does not block the next stage.

## Design constraints

- Do not claim that Runtime is safe for concurrent use; these tests assert isolation and sequential persistence only.
- Keep tests beside the `js/` engine implementation.
- Preserve Page-level serialization and the transactional navigation/runtime commit behavior.
- Do not add browser task scheduling or alter Promise job semantics in this stage.

## Acceptance

Both tests pass on the exact commit; no API compatibility changes; the test file remains colocated under `js/`.
