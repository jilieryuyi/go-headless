# Stage 1063 — Isolate request bodies across error observers

**Status: COLOCATED REGRESSION COMMITTED; VALIDATION PENDING.**

## Scope

- [x] Add a regression in existing `page_test.go` for multiple OnRequestError handlers.
- [x] Have the first handler read and close its request body.
- [x] Verify the next handler can still read the complete replayable body.
- [x] Verify observer-owned request-body readers are released after dispatch.
- [x] Keep the tests in the existing page test file.

## Validation

- [ ] Run focused observer lifecycle tests repeatedly and under the race detector.
- [ ] Run `CGO_ENABLED=0 go test ./...` and `CGO_ENABLED=0 go vet ./...`.
- [ ] Verify exact-head Ubuntu, macOS, and Windows CI; repair failures and continue.

## Notes

This stage verifies the existing per-handler `cloneRequestSnapshot` behavior. It does not change the documented shallow-copy fallback when `GetBody` cannot provide an independent stream.
