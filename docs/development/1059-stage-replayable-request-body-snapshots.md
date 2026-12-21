# Stage 1059 — Isolate replayable request snapshot bodies

**Status: IMPLEMENTATION AND COLOCATED REGRESSION COMMITTED; VALIDATION PENDING.**

## Findings

`http.Request.Clone` intentionally shallow-copies Body. Request bodies are streams and cannot be generically duplicated without consuming the source. When `GetBody` is available, however, net/http provides the supported way to create a fresh reader.

## Changes

- [x] Update `cloneRequestSnapshot` to call `GetBody` and use the returned independent reader when it succeeds.
- [x] Preserve the existing shallow-copy behavior when `GetBody` is absent or returns an error; the helper has no error return channel and must not consume the original stream.
- [x] Add a regression for GetBody failure, proving the fallback does not consume the original stream.
- [x] Add `TestCloneRequestSnapshotUsesGetBodyForIndependentReader` to the existing `page_pipeline_test.go`.
- [x] Verify two observer snapshots receive separate readers and reading them does not consume the original request body.
- [x] Keep all coverage in the existing test file.

## Validation

- [ ] Run focused request snapshot tests repeatedly.
- [ ] Run focused tests under the race detector.
- [ ] Run `CGO_ENABLED=0 go test ./...` and `CGO_ENABLED=0 go vet ./...`.
- [ ] Verify exact-head Ubuntu, macOS, and Windows CI; repair failures and continue.

## Limitation

Non-replayable request bodies remain shared according to the standard library's shallow-copy semantics. The helper does not drain, rewind, or otherwise mutate those streams. A future API that needs stronger guarantees should surface cloning errors explicitly rather than silently consuming request data.
