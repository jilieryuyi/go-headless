# Stage 782 — Suppress stale OnRequest callback batches

**Status: plan created; implementation in progress**

## Problem

Navigation requests receive a monotonically increasing navigation sequence, but OnRequest dispatch currently snapshots callbacks and invokes them without checking whether that navigation has already been superseded. An early OnRequest callback can synchronously navigate again, yet later callbacks from the older request still receive its event.

## Design

- Pass the navigation sequence into the navigation's OnRequest dispatch.
- Check that the sequence is still the latest navigation intent before dispatch and before each callback.
- Never hold navMu or jsMu while invoking user callbacks.
- Keep request/response snapshots isolated as currently implemented.
- Add a colocated regression test where the first OnRequest callback starts a replacement navigation and the second callback must not receive the stale request event.

## Progress

- [x] Confirm Navigate assigns a generation but notifyRequest currently does not use it.
- [ ] Add generation-aware OnRequest dispatch for navigation requests.
- [ ] Add reentrant-navigation regression coverage in root page_test.go.
- [ ] Update master plan and roadmap.
- [ ] Check exact-head Actions; local Go test/race/vet are not available through this GitHub connector execution path. CI does not block further work.

## Locking contract

Use navMu only for a short generation comparison and jsMu only for callback snapshotting. Invoke callbacks with neither lock held.
