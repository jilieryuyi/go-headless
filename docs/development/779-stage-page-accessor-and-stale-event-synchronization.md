# Stage 779 — Page accessor synchronization and stale event suppression

**Status: plan created; implementation in progress**

## Scope

- Protect Page-owned committed-state reads (Document pointer retrieval, Title, URL, StatusCode, ResponseHeaders, HTML, Layout) with jsMu.
- Suppress OnChange notifications from documents that are no longer the committed active document, including delayed Eval notifications and retained old Document handles.
- Snapshot lifecycle callback lists under jsMu and invoke callbacks only after releasing it, preserving callback reentrancy.
- Add colocated page_test.go coverage for stale-document notifications and concurrent accessors during repeated navigation.

## Progress

- [x] Audit Page state accessors and event dispatch; identify unsynchronized reads and stale-document notification path.
- [ ] Synchronize Page-owned state accessors.
- [ ] Suppress stale-document OnChange delivery.
- [ ] Synchronize callback registration/snapshot without invoking callbacks under jsMu.
- [ ] Add stale-document mutation regression test.
- [ ] Add concurrent accessor/navigation regression coverage.
- [ ] Update master plan and roadmap.
- [ ] Check Actions and run local focused/race/full tests when an execution environment is available; CI does not block development.

## API boundary

Document() continues returning the existing mutable *Document API for compatibility. The lock protects the Page's retrieval of the current pointer, not arbitrary caller operations performed on a retained Document after the method returns. Stale-document notifications are suppressed, but callers remain responsible for coordinating direct concurrent mutation of retained DOM objects.
