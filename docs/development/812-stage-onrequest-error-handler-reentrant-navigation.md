# Stage 812 — Reentrant navigation during OnRequest error reporting

**Status: planned**

## Context

Stage 811 introduced OnRequestError handlers and snapshots them at dispatch start. The main observer loop checks the navigation generation before each observer, but multiple error handlers for one observer currently execute without an intervening generation check. If an error handler starts a newer navigation, remaining error handlers for the superseded request should not run.

## Scope

- Add a deterministic regression where the first OnRequestError handler starts a newer navigation.
- Verify remaining error handlers for the old request are skipped.
- Verify remaining OnRequest observers for the old response are skipped.
- Verify the nested navigation succeeds and the outer navigation reports superseded.
- Keep tests in root page_test.go; make the smallest production change.

## Acceptance criteria

- [ ] Navigation generation is checked before each error handler.
- [ ] A reentrant error handler supersedes the old dispatch immediately.
- [ ] Later old-request error handlers and observers do not execute.
- [ ] New navigation commits and outer Navigate reports superseded.
- [ ] Run focused/full/race tests and vet where available; CI remains non-blocking.

## Progress log

- 2026-12-20: planned after reviewing the Stage 811 error-handler loop for reentrant navigation behavior.