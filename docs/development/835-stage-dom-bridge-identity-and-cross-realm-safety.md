# Stage 835 — DOM bridge identity and cross-Realm reference safety

**Status: implementation and regression tests committed; execution/CI verification pending**

## Goal

Define and test the host-reference boundary between a Page's Document, jsDOMBridge, and its JavaScript Runtime. Keep ECMAScript objects realm-local and prevent a bridge from accepting host objects it did not create.

## Source audit

- jsDOMBridge owns two identity maps: DOM node -> JS object and JS object -> Element.
- elementValue caches the JS wrapper by underlying x/net/html node, preserving wrapper identity within one bridge.
- elementFromValue resolves only objects present in that bridge's reverse map; ordinary objects and foreign wrappers are not accepted as Elements.
- A fresh navigation creates a fresh Runtime and bridge. A prior bridge is no longer reachable from Page, although retained Go references to its Document remain valid independently.
- Current host callbacks close over their bridge and document. There are no browser timers/event listeners yet, so asynchronous host callback teardown is not yet a supported contract.
- The maps are strong references while the bridge is reachable. They do not themselves create a leak once the bridge/runtime/document graph becomes unreachable; Go's tracing GC can collect cycles.

## Work items

- [x] Audit bridge identity maps and reverse lookup behavior.
- [x] Add Page.Eval regression coverage that repeated lookups of one DOM node return the same JS object (strict equality) across document and element query APIs.
- [x] Add coverage that child traversal and lookup reuse the same wrapper object.
- [x] Add direct bridge-level coverage that plain and foreign-Runtime objects are rejected as Element references.
- [ ] Document current lifetime boundary and defer async callback disposal until those APIs exist.
- [ ] Run focused tests, full tests, vet, race and CGO-disabled checks; record exact-head CI separately.

## Constraints

- Keep Page.Eval tests in root page_test.go; bridge-internal tests in javascript_test.go beside javascript.go.
- Do not share goja.Value or goja.Object between Runtime instances.
- Do not use finalizers or forced GC as correctness mechanisms.
- Do not add public Page.Close or Runtime disposal APIs without a separate lifecycle contract.

## Acceptance

Within a bridge, one DOM node has one stable JS wrapper identity. A bridge accepts only wrappers it created, and foreign/plain objects cannot be silently treated as DOM Elements.
