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
- [ ] Await local validation of the Stage 1551 regression test.
- [x] No new test file.
- [x] Ignore CI completely.

## Commit

- `c8b190d92177e3219763af2cfc4190b95d7a827e` — add overlapping navigation lifecycle regression.

## Validation

The Stage 1550 full-suite pass was reported by the user and recorded in Stage 1550. The new Stage 1551 test has not yet been run locally.
