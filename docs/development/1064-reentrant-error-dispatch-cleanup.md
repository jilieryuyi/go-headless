# Stage 1064 — Stop superseded error dispatch and release snapshots

**Status: COLOCATED REGRESSION COMMITTED; VALIDATION PENDING.**

## Scope

- [x] Add a regression to existing `page_test.go` for navigation supersession during OnRequestError dispatch.
- [x] Verify the first error handler runs and a later handler is skipped after the navigation sequence changes.
- [x] Verify the active OnRequest and OnRequestError replayable request snapshots are closed on the early-return path.
- [x] Preserve the original request body's ownership.
- [x] Reuse the existing integration regression for actual reentrant navigation (`TestPageOnRequestErrorHandlerReentrantNavigationStopsStaleDispatch`); no duplicate server scenario or new test file.

## Validation

- [ ] Run focused observer lifecycle and reentrant-navigation tests repeatedly.
- [ ] Run focused tests under the race detector.
- [ ] Run `CGO_ENABLED=0 go test ./...` and `CGO_ENABLED=0 go vet ./...`.
- [ ] Verify exact-head Ubuntu, macOS, and Windows CI; repair failures and continue.

## Notes

The added unit regression changes the navigation sequence from inside the first error callback, deterministically exercising the dispatch early-return cleanup. The existing integration regression continues to cover real nested `Page.Navigate` behavior and stale-handler suppression.
