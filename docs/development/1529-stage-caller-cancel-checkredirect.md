# Stage 1529 — caller cancellation while CheckRedirect is active

## Problem

The regression fixture blocked synchronously inside the user-supplied `http.Client.CheckRedirect` callback using a separate test channel. That callback is invoked from `http.Client.Do`; the fixture did not observe the request context, so cancellation was not the mechanism that released it. If the test exited early, the navigation goroutine could remain blocked in the callback and hold up cleanup.

## Change

- Updated `TestPageCallerCancellationDuringRedirectCallbackPreservesCommittedState` in the existing `page_test.go`.
- The callback now waits for `req.Context().Done()` and returns `req.Context().Err()`, directly exercising context cancellation through the redirect callback.
- Added deferred browser and context cleanup.
- Preserved assertions that the committed Document, URL, title, status, headers, callbacks, and JavaScript Runtime are unchanged.
- No production change and no new test file.

## Status

- [x] Regression fixture updated.
- [ ] Focused local test passed.
- [ ] Full local test suite passed.
- [x] Development plan and roadmap updated.
- CI is intentionally ignored.

## Validation

```sh
go test ./... -run '^TestPageCallerCancellationDuringRedirectCallbackPreservesCommittedState$' -count=1 -v
go test ./... -count=1 -v -timeout 10s
```
