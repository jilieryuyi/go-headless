# Stage 1061 — Close observer-owned request and response bodies

**Status: IMPLEMENTATION AND REGRESSION COMMITTED; VALIDATION PENDING.**

## Findings and changes

- [x] Close each OnRequest response-body snapshot after its callback, including when the callback panics.
- [x] Close a request-body snapshot only when GetBody supplied an independent reader. The non-replayable shallow-copy fallback must not be closed by observer cleanup because it may still be the caller's stream.
- [x] Close the independent request snapshot passed to each OnRequestError callback, including if that callback panics.
- [x] Preserve the source Body when GetBody returns an error or nil instead of a fresh reader, with a colocated regression.
- [x] Add a colocated regression in `page_test.go` verifying request-body cleanup after an OnRequest panic and cleanup of the error-observer snapshot.
- [x] Keep tests in existing files; no new test file.

## Validation

- [ ] Run focused OnRequest and request-snapshot tests.
- [ ] Run focused tests under the race detector.
- [ ] Run `CGO_ENABLED=0 go test ./...` and `CGO_ENABLED=0 go vet ./...`.
- [ ] Verify exact-head Ubuntu, macOS, and Windows CI; repair failures and continue.

## Ownership boundary

Cleanup intentionally does not close a request Body when GetBody is absent. In that case cloneRequestSnapshot follows net/http's shallow-copy semantics, and closing the snapshot could close the original stream. Multipart temporary-file ownership remains unchanged; observer snapshots must not call RemoveAll on shared backing storage.
