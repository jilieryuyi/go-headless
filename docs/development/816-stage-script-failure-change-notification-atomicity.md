# Stage 816 — Script failure and change-notification atomicity

**Status: planned**

## Context

Navigate buffers DOM mutation notifications while candidate-document scripts execute. Notifications are emitted only after successful commit. Lock down the failure case where an earlier script mutates the candidate DOM but a later external script fails to load.

## Scope

- Start from a committed document and register OnChange and OnLoad observers.
- Navigate to a candidate with an inline script that mutates DOM, a failing external script, and a later inline script that must not execute.
- Verify Navigate fails, the prior document remains active, and no candidate OnChange or OnLoad callback leaks.
- Keep regressions in root page_test.go; change production code only if the test exposes a defect.

## Acceptance criteria

- [ ] Earlier candidate script mutation does not leak OnChange when a later script fails.
- [ ] Scripts after the failed external script are not executed.
- [ ] Previously committed document remains active and OnLoad count is unchanged.
- [ ] Tests remain colocated in root page_test.go.
- [ ] Run focused/full/race tests and vet where available; CI remains non-blocking.

## Progress log

- 2026-12-20: planned after reviewing pendingChanges buffering in Page.Navigate.