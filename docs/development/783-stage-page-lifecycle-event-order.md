# Stage 783 — Define and test Page lifecycle event ordering

**Status: plan created; implementation in progress**

## Contract to establish

For a navigation that remains current and successfully commits:

1. OnRequest is dispatched after the HTTP response is received and before document parsing/script execution completes.
2. Inline-script DOM mutations are buffered while the candidate document is prepared.
3. The candidate document and page metadata are committed atomically before lifecycle DOM-change notifications.
4. Buffered OnChange notifications are dispatched after commit and before OnLoad.
5. OnLoad is dispatched only while its document remains the active document.

For a navigation that fails before commit (request, body read, parse, or script execution failure), the active document and committed metadata remain unchanged; OnLoad and OnChange for the failed candidate are not dispatched. A navigation superseded before commit does not commit or dispatch candidate OnChange/OnLoad. OnRequest may already have fired if the response was received before supersession.

## Progress

- [x] Inspect Navigate implementation and confirm actual lifecycle sequence.
- [ ] Add a deterministic event-order test covering OnRequest, script mutation OnChange, and OnLoad.
- [ ] Add a failed-navigation test confirming active document and committed metadata remain unchanged and no load/change event is emitted.
- [ ] Document callback order, failure semantics, and reentrancy behavior in API docs.
- [ ] Update master plan and roadmap.
- [ ] Check exact-head Actions. Local Go tests/race/vet unavailable through current connector path; CI does not block further development.

## Reentrancy and locking

Callbacks execute without Page internal mutexes held. A callback may start another navigation; generation/document guards suppress remaining callbacks belonging to superseded work. OnRequest can be observed for a navigation that is later superseded because it is emitted when the response arrives, before candidate preparation/commit.
