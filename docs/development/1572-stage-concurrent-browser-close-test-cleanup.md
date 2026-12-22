# Stage 1572 — Concurrent Browser.Close test cleanup

Date: 2026-12-23

## Reported failure

The user reported a package timeout in `TestBrowserConcurrentCloseWaitsForCleanup`. The supplied goroutine dump was truncated.

## Investigation

The existing regression test deliberately holds `page.jsMu` while a goroutine calls `Browser.Close`. Browser.Close marks the browser closed, then calls Page.Close; Page.Close cancels navigation and closes the Runtime owner before waiting to acquire `page.jsMu`. A second Browser.Close waits on the first close's completion channel.

The test manually released the held lock on selected paths, but had no failure-safe deferred release. An unexpected early exit could therefore strand Browser.Close cleanup and turn the original assertion failure into a package timeout. The truncated stack is insufficient to conclude that production Browser/Page close synchronization is defective.

## Change

In the existing `page_test.go` test:

- Register `defer browser.Close()` before acquiring `page.jsMu`.
- Add a `sync.Once`-guarded `unlockPage` helper.
- Defer `unlockPage` after acquiring the lock, so LIFO cleanup releases the lock before Browser.Close.
- Route every explicit unlock path through the same idempotent helper.

No production code changed. No new test file was created.

## Status

| Item | Status | Progress |
|---|---|---:|
| Make concurrent Browser.Close test cleanup safe on early exits | Implemented; local validation pending | 100% implementation |
| Run focused and full Go tests | Pending user local run | 0% validation |

## Commits

- Test cleanup: `1bed0aaaa62fb491150ca30e31a43dc77260e0e8`
- Idempotent unlock paths: `3dcb93a4233c2d64c0c0ce9d18f768eb115809e8`
- Development plan: `18b1baed51a34eaff1bfe62ab5a5961e25ca9dc6`
- Bugfix log: `9a6aa3b99601c8f4ad6d305e02d147c717afa538`
- Roadmap: `990ce821883be3963c4a1b73a9efb8994f335482`

CI is intentionally ignored. Local Go tests have not been run from this GitHub editing environment.
