# Stage 812 — Reentrant navigation during OnRequest error reporting

**Status: implementation and regression test committed; verification pending**

## Context

Stage 811 introduced OnRequestError handlers and snapshots them at dispatch start. The main observer loop checks the navigation generation before each observer, but multiple error handlers for one observer currently execute without an intervening generation check. If an error handler starts a newer navigation, remaining error handlers for the superseded request should not run.

## Scope

- Add a deterministic regression where the first OnRequestError handler starts a newer navigation.
- Verify remaining error handlers for the old request are skipped.
- Verify remaining OnRequest observers for the old response are skipped.
- Verify the nested navigation succeeds and the outer navigation reports superseded.
- Keep tests in root page_test.go; make the smallest production change.

## Acceptance criteria

- [x] Navigation generation is checked before each error handler.
- [x] A reentrant error handler supersedes the old dispatch immediately.
- [x] Later old-request error handlers and observers do not execute.
- [x] New navigation commits and outer Navigate reports superseded.
- [ ] Run focused/full/race tests and vet where available; CI remains non-blocking.

## Progress log

- 2026-12-20: planned after reviewing the Stage 811 error-handler loop for reentrant navigation behavior.
### Implementation checkpoint

- Implementation commit: 9f32cf17d48ac57025a9b6009b53ae36743b190e (`page.go`).
- Regression test commit: 9736c53b9361cbe41c4069dc169b02963d1018ce (`page_test.go`).
- notifyRequest now rechecks navigation generation before every OnRequestError handler and returns immediately when an earlier handler starts a newer navigation.
- Focused/full/race tests and vet remain pending; CI is not a development gate.