# Stage 779 — Page accessor synchronization and stale event suppression

**Status: implementation and colocated regression tests committed; CI pending**

## Scope

- Protect Page-owned committed-state reads (Document pointer retrieval, Title, URL, StatusCode, ResponseHeaders, HTML, Layout) with jsMu.
- Suppress OnChange notifications from documents that are no longer the committed active document, including delayed Eval notifications and retained old Document handles.
- Snapshot lifecycle callback lists under jsMu and invoke callbacks only after releasing it, preserving callback reentrancy.
- Add colocated page_test.go coverage for stale-document notifications and concurrent accessors during repeated navigation.

## Progress

- [x] Audit Page state accessors and event dispatch; identify unsynchronized reads and stale-document notification path.
- [x] Synchronize Document, Title, URL, StatusCode, ResponseHeaders, HTML, and Layout accessors under jsMu.
- [x] Suppress OnChange from replaced documents by checking active Document identity.
- [x] Synchronize OnLoad/OnChange/OnRequest registration and callback snapshots; invoke callbacks after releasing jsMu.
- [x] Add TestPageSuppressesOnChangeFromReplacedDocument.
- [x] Add TestPageAccessorsConcurrentWithNavigation.
- [x] Update master plan and roadmap.
- [ ] Check Actions and run local focused/race/full tests when an execution environment is available; CI does not block development.

## API boundary

Document() continues returning the existing mutable *Document API for compatibility. The lock protects the Page's retrieval of the current pointer, not arbitrary caller operations performed on a retained Document after the method returns. Stale-document notifications are suppressed, but callers remain responsible for coordinating direct concurrent mutation of retained DOM objects.


## Commits

- Implementation: 0cee45bf7d70fbcd460bcea9243f81fa16cc6932.
- Colocated tests: e48f23f3fade78edae9d7c0dbd21a48348de41e3.
- No local Go test/race/vet result is claimed; repository access is via GitHub connector.
