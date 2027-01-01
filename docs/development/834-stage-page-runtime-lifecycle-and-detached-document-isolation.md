# Stage 834 — Page Runtime lifecycle and detached-document isolation

**Status: lifecycle regression test committed; local execution and CI verification pending**

## Goal

Lock down the lifecycle boundary when a successful navigation replaces a Page's active Document, Runtime, and DOM bridge. This increment intentionally tests observable ownership semantics before adding a public Page.Close API or engine teardown hooks.

## Source audit

- Each successful navigation creates a fresh Runtime and jsDOMBridge.
- Navigation commits document/runtime/bridge together under Page.jsMu.
- Failed candidate navigation leaves the active triplet unchanged.
- Document mutation hooks are rebound to Page.notifyChange after commit.
- Page.notifyChange checks document identity, so a detached document should not notify observers for the active page.
- Eval exports JS values while holding Page.jsMu; public callers receive Go values, not live goja.Value handles.
- Browser.Close currently owns HTTP transport cleanup; Page has no public Close method. Do not invent a disposal API without a clear contract.

## Work items

- [x] Audit Page, Runtime, bridge creation and navigation commit boundaries.
- [x] Confirm successful navigation allocates a new Runtime and bridge; failed navigation preserves the active triplet (existing regression coverage).
- [x] Add a regression test that retains the old Document across navigation, mutates it, and proves active-page OnChange observers are not notified.
- [x] Assert detached-document mutation cannot alter the new active document.
- [x] Assert active document mutations still notify normally after replacement.
- [ ] Run focused lifecycle tests and full test/vet/CGO-disabled/race validation; record exact-head CI separately.

## Constraints

- Keep Page lifecycle integration tests in `page_test.go`, beside Page implementation.
- Do not expose Runtime or live engine objects through public APIs.
- Do not add a public Close method or force GC as a correctness mechanism in this stage.
- Preserve the transactional navigation commit and per-Page Runtime serialization.

## Acceptance

A detached prior Document remains an independently usable Go document object, but its mutations cannot affect the active page or emit active-page change notifications. The active document remains fully functional.
