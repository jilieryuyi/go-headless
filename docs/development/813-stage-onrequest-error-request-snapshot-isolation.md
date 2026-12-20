# Stage 813 — Isolate request snapshots between OnRequestError handlers

**Status: planned**

## Context

Stage 811 snapshots the OnRequestError handler list, but currently passes the same request pointer to every error handler for a single observer panic. The first handler can mutate URL, Header, form maps, or multipart metadata seen by later handlers. This is inconsistent with the per-observer isolation contract.

## Scope

- Reuse a single request snapshot-copy helper for OnRequest observers and OnRequestError handlers.
- Give every error handler an independent request snapshot, including URL, Header, TransferEncoding, Form, PostForm, and MultipartForm metadata.
- Preserve the documented shared multipart temporary-file ownership caveat.
- Add colocated tests proving error-handler mutations do not leak to later handlers or the original request.

## Acceptance criteria

- [ ] Each OnRequestError handler receives an independent request pointer and mutable metadata.
- [ ] URL, Header, form values, and multipart metadata mutations are isolated.
- [ ] Existing OnRequest snapshot behavior remains unchanged.
- [ ] Keep tests in root page_test.go.
- [ ] Run focused/full/race tests and vet where available; CI remains non-blocking.

## Progress log

- 2026-12-20: planned after reviewing the Stage 811 error-handler loop and finding that all error handlers share one request snapshot.