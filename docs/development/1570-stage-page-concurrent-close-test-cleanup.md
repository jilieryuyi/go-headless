# Stage 1570 — Concurrent Page.Close regression cleanup safety

Date: 2026-12-23

## Reported failure

The user reported that:

```text
go test ./... -count=1 -v -timeout 10s
TestPageConcurrentCloseWaitsForCleanup
panic: test timed out
```

The supplied goroutine dump was truncated, so it did not establish a production deadlock.

## Source inspection

The test deliberately acquires `page.jsMu`, starts the first `Page.Close` in a goroutine, waits for `page.closed`, starts a second concurrent `Page.Close`, and only then releases the lock.

The test registered `defer browser.Close()` before acquiring `page.jsMu`. Go executes deferred calls in reverse order. If the test exits unexpectedly while still holding the lock, deferred `Browser.Close` calls `Page.Close` and waits for the first close operation, while that operation is waiting for the held `page.jsMu`. This cleanup cycle can mask the original failure as a package timeout.

## Change

In the existing `page_test.go` test:

- Added a `sync.Once`-guarded `unlockState` closure immediately after acquiring `page.jsMu`.
- Registered `defer unlockState()` before starting either close goroutine.
- Reused the closure for normal unlock and explicit early-failure paths.
- The lock is therefore released before the earlier-registered deferred `browser.Close()` runs, including when the test exits early.

No production locking code changed. No new test file was created.

## Status

| Item | Status | Progress |
|---|---|---:|
| Make Page.Close regression lock cleanup safe on all test exits | Implemented; local validation pending | 100% implementation |
| Run focused test and full Go suite | Pending user local run | 0% validation |

## Commit

- Test fix: `9ab103c82499edd3af8b39ec761f480515435624`
- Development plan: `57d9f8b8219231f9d629f3e0253180f513a36147`
- Bugfix log: `11fc71fec7446d4358190ed5eec050a2d2f7cb9f`
- Roadmap: `0ec7a1b19d52e27de4c31b102d7f20cffcc7890d`

CI is intentionally ignored. Local Go test validation has not been run from this GitHub editing environment.
