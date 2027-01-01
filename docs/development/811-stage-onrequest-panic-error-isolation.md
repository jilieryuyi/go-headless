# Stage 811 — OnRequest callback panic reporting and isolation

**Status: implementation and regression tests committed; verification pending**

## Context

OnRequest callbacks execute synchronously before the candidate document commits. A panic currently escapes notifyRequest immediately, aborting remaining observers and unwinding Navigate. Silently swallowing panics would make failures invisible and would change behavior for existing users.

## Contract

- Add an opt-in OnRequestError callback receiving the request snapshot and an error describing a recovered OnRequest callback panic.
- When at least one OnRequestError handler is registered for the dispatch, recover a panic from an OnRequest observer, report it to the registered error handlers, and continue with later observers unless navigation was superseded.
- When no error handler is registered, preserve existing behavior by re-panicking the original panic value.
- Panics in OnRequestError handlers are not silently swallowed; they propagate as ordinary callback panics.
- Error handlers are snapshotted at dispatch start, matching OnRequest registration semantics.

## Scope

- Add Page registration storage and `OnRequestError(func(*http.Request, error))`.
- Add a narrow panic-to-error wrapper around each OnRequest callback.
- Add colocated tests for opt-in reporting/continuation, default panic propagation, and error-handler snapshot behavior.
- Keep tests in root page_test.go.

## Acceptance criteria

- [x] Callback panic is reported with request context and callback dispatch continues when error handler exists.
- [x] Navigate preserves existing panic propagation when no error handler exists.
- [x] Error handlers registered during dispatch only apply to the next dispatch.
- [x] Error-handler panics are not swallowed.
- [ ] Run focused/full/race tests and vet where available; CI remains non-blocking.

## Progress log

- 2026-12-20: planned after confirming notifyRequest invokes callbacks synchronously before document commit.
### Implementation checkpoint

- Implementation commit: de8a0ba76aa4f6ca95ec2c912afb319c2277f7f7 (`page.go`).
- Regression test commit: 0adb3ad712b1e32047b9a2f4099bc2f624bd671b (`page_test.go`).
- Added `Page.OnRequestError`. Error handlers are snapshotted at dispatch start. With at least one handler, observer panics are converted to contextual errors and later observers continue; without handlers, the original panic value is re-thrown. Panics in error handlers propagate.
- Focused/full/race tests and vet remain pending; CI is not a development gate.