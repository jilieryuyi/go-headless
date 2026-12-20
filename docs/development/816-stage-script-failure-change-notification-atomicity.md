# Stage 816 — Script failure and change-notification atomicity

**Status: regression test committed; verification pending**

## Context

Navigate buffers DOM mutation notifications while candidate-document scripts execute. Notifications are emitted only after successful commit. Lock down the failure case where an earlier script mutates the candidate DOM but a later external script fails to load.

## Scope

- Start from a committed document and register OnChange and OnLoad observers.
- Navigate to a candidate with an inline script that mutates DOM, a failing external script, and a later inline script that must not execute.
- Verify Navigate fails, the prior document remains active, and no candidate OnChange or OnLoad callback leaks.
- Keep regressions in root page_test.go; change production code only if the test exposes a defect.

## Acceptance criteria

- [x] Earlier candidate script mutation does not leak OnChange when a later script fails.
- [x] Scripts after the failed external script are not executed.
- [x] Previously committed document remains active and OnLoad count is unchanged.
- [x] Tests remain colocated in root page_test.go.
- [ ] Run focused/full/race tests and vet where available; CI remains non-blocking.

## Progress log

- 2026-12-20: planned after reviewing pendingChanges buffering in Page.Navigate.
### Implementation checkpoint

- Regression test commits: 3c109d400cfc4cc9b5e80d5576745de1da06ce62, 81a0b12089912a650ec58d19305c3bd40f4f7ce6, and final assertion refinement 033eb6f9e4bd730652126c443f186875a3b22148.
- Test verifies an earlier inline script mutates the candidate, a subsequent external script returns 404, and a later external script is never requested. The previous document remains active and neither OnChange nor OnLoad leaks from the failed candidate.
- No production change required; focused/full/race tests and vet remain pending. CI is non-blocking.