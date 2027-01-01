# Stage 1571 — Redirect final-response cancellation test cleanup

Date: 2026-12-23

## Reported failure

The user reported a package timeout in:

`TestPageRedirectFinalResponseCancellationPreservesCommittedState`

The supplied goroutine stack was truncated and did not establish a production deadlock.

## Source inspection

The regression intentionally leaves the final HTTP response body open while the handler waits for the request context to be canceled. If cancellation does not arrive, or an earlier assertion exits the test, deferred Browser/server teardown can wait for the blocked handler and mask the original failure as a package timeout.

## Change

In the existing `page_test.go` test:

- Added a `sync.Once`-guarded explicit release channel for the final-response handler.
- Kept request-context cancellation as the normal behavior being tested.
- Deferred caller-context cancellation.
- Registered handler release after `Browser.Close`, so it runs before Browser teardown; the final HTTP server closes after that.
- Explicit timeout branches release the handler before failing.

This is test-harness hardening, not a proven production navigation fix. No production code changed and no new test file was created.

## Status

| Item | Status | Progress |
|---|---|---:|
| Prevent blocked final-response handler from stranding test teardown | Implemented; local validation pending | 100% implementation |
| Run focused and full Go tests | Pending user local run | 0% validation |

## Commits

- Test fix: `905da7d1144e247d23e89eb6853f6c7ea518f323`
- Cleanup ordering: `10c6ce4d92044c1f249d925d823f8917928a1436`
- Development plan: `228c19d81e9d7bedacded63d7392119c4a11ae57`
- Bugfix log: `fce40a88353b892700ff0a429bdee5b71ad9dafa`
- Roadmap: `b7c5b8c0db860a6cf080884ae68178ba10c25c94`

CI is intentionally ignored. Local Go test validation has not been run from this GitHub editing environment.
