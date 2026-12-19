# Stage 782 — Suppress stale OnRequest callback batches

**Status: implementation and colocated regression test committed; CI pending**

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
- [x] Add generation-aware OnRequest dispatch; check latest navigation intent before dispatch and before every callback.
- [x] Add TestPageOnRequestNavigationStopsStaleCallbackBatch in root page_test.go.
- [x] Update master plan and roadmap.
- [ ] Check exact-head Actions; local Go test/race/vet are not available through this GitHub connector execution path. CI does not block further work.

## Locking contract

Use navMu only for a short generation comparison and jsMu only for callback snapshotting. Invoke callbacks with neither lock held.


## Commits

- Implementation: 3d6b9f604319f7497c73a77dcc7b440d52891f97.
- Colocated regression test: 8dc05a80905335ec9e92af4d8b7141336d92f239.
- No local Go test/race/vet result is claimed.
