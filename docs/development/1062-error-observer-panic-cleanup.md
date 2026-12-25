# Stage 1062 — Verify error-observer panic cleanup

**Status: COLOCATED REGRESSION COMMITTED; VALIDATION PENDING.**

## Scope

- [x] Add a regression to existing `page_test.go` for an OnRequest panic followed by an OnRequestError panic.
- [x] Verify the error observer receives an independent replayable request-body reader, not the original request body.
- [x] Verify both observer-owned request-body readers are closed when the error observer panics and that the original panic value propagates.
- [x] Keep related observer lifecycle tests together; no new test file.

## Validation

- [ ] Run focused OnRequest panic and snapshot lifecycle tests repeatedly.
- [ ] Run focused tests under the race detector.
- [ ] Run `CGO_ENABLED=0 go test ./...` and `CGO_ENABLED=0 go vet ./...`.
- [ ] Verify exact-head Ubuntu, macOS, and Windows CI; repair failures and continue.

## Notes

The production cleanup path already uses a defer around each OnRequestError invocation. This stage adds direct regression coverage for its panic path; it does not change multipart backing-file ownership or the non-replayable request-body fallback.
