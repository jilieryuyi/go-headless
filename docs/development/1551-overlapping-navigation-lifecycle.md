# Stage 1551 — Overlapping committed navigations and stale lifecycle suppression

## Audit

A navigation publishes its new Document and Runtime owner under `navMu`, then releases the lock before closing the previous Runtime owner. This permits a second navigation to commit while the first navigation is still waiting for the owner that preceded it to shut down.

The current implementation checks the active Document, generation, and Runtime owner after parser-time change callbacks and around lifecycle dispatch. In the reviewed ordering, those checks prevent the older navigation from dispatching lifecycle work after the newer navigation has replaced it. Both Navigate calls retain success once their respective commits have occurred.

## Regression coverage

Added `TestPageNewerNavigationCommitRetiresOlderPostCommitLifecycle` to existing `page_test.go`.

The test:
1. Navigates to an initial document and holds a request on its Runtime owner.
2. Starts navigation A and waits until A publishes its new owner; A is now blocked closing the held initial owner.
3. Commits navigation B before releasing the initial owner.
4. Releases the initial owner and verifies A still returns success.
5. Verifies B remains the active Document, only B emits OnLoad, and A's intermediate Runtime owner is closed.

No production change was justified by this source audit.

## Checklist

- [x] Record user-reported Stage 1550 full-suite success without rerunning.
- [x] Audit concurrent commit and previous-owner shutdown ordering.
- [x] Add deterministic overlap regression in existing `page_test.go`.
- [x] Verify the existing active-realm guard covers the stale lifecycle path by source inspection.
- [x] User reported the full `go test ./... -count=1 -v -timeout 300s` suite passed after the test-fixture compile fix; this includes the Stage 1551 regression test.
- [x] No new test file.
- [x] Ignore CI completely.

## Commit

- `c8b190d92177e3219763af2cfc4190b95d7a827e` — add overlapping navigation lifecycle regression.

## Validation

The user subsequently reported a full-suite pass on the corrected main branch. This run includes the Stage 1551 regression test.


## Follow-up — Stage 1552 compile-error repair

The user reported a compiler error at `page_test.go:8497:48`. The HTML fixture in Stage 1550 had an unescaped quoted attribute inside a Go double-quoted string. It is now a raw string literal. No production code changed. Commit: `1fbe5ea1d49fb874f4fceb8d7e5026f735e58202`. Compilation was not run in this editing session; await the next user-run result.


## Stage 1554 — Browser.Close / Page.Close cross-cleanup review

The close-path review found no evidence of a lock-order cycle or a registry race in the current implementation. Browser.Close snapshots the page set and releases `browser.mu` before closing pages; Page.Close publishes its idempotent close state under `navMu`, releases it before waiting for the Runtime owner and `jsMu`, and only later removes itself from the registry. Added `TestBrowserCloseWaitsForConcurrentPageClose` to cover the previously missing overlap where Page.Close is paused in state cleanup while Browser.Close joins it.

The user reported a full-suite pass after the Stage 1551 regression test and fixture correction. No production code was changed. Test commits: `4e85602a13ee16316309ad7038f1e9e36c3db512` (regression test), `196e730064af9b0204a81bfe971603edcd0a9103` (deferred Browser cleanup safeguard).


## Stage 1555 — Browser.Close during an active navigation

The lifecycle review traced cancellation from Browser.Close through Page.Close to the navigation context. Navigate publishes its cancellation function while holding `navMu`; Page.Close invalidates the navigation sequence and calls the cancel function after releasing the mutex. The candidate owns any uncommitted Runtime owner and its deferred cleanup closes that owner when Navigate exits. The commit path checks both sequence and context before publishing a candidate. No production-code defect was established.

Added `TestBrowserCloseCancelsInFlightNavigation` in the existing `page_test.go`. It verifies cancellation reaches the HTTP request, Navigate exits, the browser page registry is empty, and repeated Page.Close is safe. The user's full-suite pass was reported before this test was added; the new test awaits local validation. No Go tests were run in this editing session.

Commit: `51fce2ad87425c8d419c5df3a0d76dfd11975099`.
