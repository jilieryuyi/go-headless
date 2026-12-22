# Stage 1550 — Page.Close racing after navigation commit

## Problem

Navigation publishes the candidate Document and Runtime owner while holding `navMu`, releases the lock, and only then waits for the previous Runtime owner to finish shutting down. If Page.Close runs during that wait, it closes the newly published owner. Before the fix, Navigate could then try to dispatch the load event on the closed owner and return an error even though the navigation had already committed.

## Changes

- Added `Page.navigationOwnerIsActive` to check that the Page is open and that Document, generation, and Runtime owner still match the committed navigation.
- Re-check active ownership after parser-time change callbacks, after lifecycle dispatch errors, and before notifying Page load.
- If Page.Close or a newer navigation retires the committed realm, suppress further lifecycle work and preserve the already-committed Navigate success result.
- Added `TestPageCloseAfterNavigationCommitDoesNotFailCommittedNavigation` in existing `page_test.go`. The test blocks a request on the old Runtime owner to hold navigation after publication, closes the Page, then releases the old owner.

## Checklist

- [x] Trace the commit and previous-owner shutdown ordering.
- [x] Identify the post-commit Page.Close race.
- [x] Implement active Document/generation/owner checks.
- [x] Add deterministic regression coverage in the existing Page test file.
- [x] Record the prior user-reported full-suite pass without rerunning it.
- [x] User reported `go test ./... -count=1 -v -timeout 300s` passed after the production fix and regression were added.
- [x] Ignore CI completely.

## Commits

- `9492f91cd252972ad197fb4d98d3b0c0ab46d147` — production fix.
- `38dee785917c9c5025b3ec26ab18a89d739097eb` — initial regression test.
- `0f0866b7160ee4ce174e910b4bc4660ab032de84` — assert committed document identity.

## Validation

The user subsequently reported the full local suite passed after the Stage 1550 changes. The command was not repeated.
