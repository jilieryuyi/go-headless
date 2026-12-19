# Stage 780 — Suppress stale OnLoad dispatch after reentrant navigation

**Status: implementation and colocated regression tests committed; CI pending**

## Problem

Navigate commits a document, releases locks, dispatches pending OnChange notifications, then snapshots and invokes OnLoad callbacks. An OnChange callback can synchronously navigate to another URL. The original Navigate then currently dispatches OnLoad for a document that is no longer active. Similarly, an OnLoad callback can itself navigate, after which later callbacks in the same snapshot should not be delivered for the superseded document.

## Design

- Centralize OnLoad dispatch in notifyLoad(document).
- Before dispatch and before each callback, verify under jsMu that the target document is still the active committed document.
- Snapshot callbacks under jsMu, but invoke them after unlocking to preserve reentrancy.
- Stop dispatching the old document's remaining callbacks as soon as a callback replaces it.
- Add a deterministic page_test.go test where an OnChange callback navigates to a replacement page; only the replacement page's OnLoad should be observed.

## Progress

- [x] Inspect Navigate ordering and confirm callbacks can re-enter Navigate after commit.
- [x] Add active-document guarded OnLoad dispatch and stop a callback batch after reentrant replacement.
- [x] Add TestPageOnChangeNavigationSuppressesStaleOnLoad.
- [x] Add TestPageOnLoadNavigationStopsStaleCallbackBatch.
- [x] Update master development plan and roadmap.
- [ ] Check exact-head Actions; local Go tests/race/vet are unavailable through the current GitHub-only execution path. CI status must not block subsequent work.

## Locking contract

jsMu is held only while checking active document identity and copying callback slices. User callbacks always execute without jsMu held.


## Commits

- Implementation: 7702ed58d78179c3461f6857de14f17fd894c3b9.
- Colocated tests: 8c222f77c1553f21807e512a6e00f32b644da0a8.
- No local Go test/race/vet result is claimed.
