# Stage 813 — Isolate request snapshots between OnRequestError handlers

**Status: implementation and regression test committed; verification pending**

## Context

Stage 811 snapshots the OnRequestError handler list, but currently passes the same request pointer to every error handler for a single observer panic. The first handler can mutate URL, Header, form maps, or multipart metadata seen by later handlers. This is inconsistent with the per-observer isolation contract.

## Scope

- Reuse a single request snapshot-copy helper for OnRequest observers and OnRequestError handlers.
- Give every error handler an independent request snapshot, including URL, Header, TransferEncoding, Form, PostForm, and MultipartForm metadata.
- Preserve the documented shared multipart temporary-file ownership caveat.
- Add colocated tests proving error-handler mutations do not leak to later handlers or the original request.

## Acceptance criteria

- [x] Each OnRequestError handler receives an independent request pointer and mutable metadata.
- [x] URL, Header, form values, and multipart metadata mutations are isolated.
- [x] Existing OnRequest snapshot behavior remains unchanged.
- [ ] Keep tests in root page_test.go.
- [ ] Run focused/full/race tests and vet where available; CI remains non-blocking.

## Progress log

- 2026-12-20: planned after reviewing the Stage 811 error-handler loop and finding that all error handlers share one request snapshot.
### Implementation checkpoint

- Implementation commit: 9f1de2f9246b8a0fc84ca8f1e6dc61e887950354 (`page.go`).
- Regression test commit: 59432055d34a78b8e2fb72ee6eda40158d562221 (`page_test.go`).
- Added `cloneRequestSnapshot` and use it for both OnRequest observers and each OnRequestError handler. Tests cover URL, Header, TransferEncoding, Form, PostForm, and MultipartForm.Value isolation.
- Focused/full/race tests and vet remain pending; CI is not a development gate.