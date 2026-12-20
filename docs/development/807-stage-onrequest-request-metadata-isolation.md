# Stage 807 — OnRequest request metadata isolation

**Status: planned**

## Context

Stage 805 and 806 isolated mutable response metadata between OnRequest observers. Request.Clone already isolates URL, Header, and Trailer, but other mutable request metadata can remain shared: TransferEncoding is a slice, while Form and PostForm contain maps and value slices. An observer can mutate these fields and affect later observers.

## Scope

- Extend per-observer request snapshots to independently copy TransferEncoding, Form, and PostForm.
- Preserve request context and callback ordering; do not attempt to clone the live request Body or context.
- Add root page_test.go regression coverage proving observer-to-observer and original-request isolation.
- Keep all Page tests beside page.go.

## Acceptance criteria

- [ ] First observer mutates request TransferEncoding, Form, and PostForm; second observer sees original values.
- [ ] The original request retained by the RoundTripper remains unchanged.
- [ ] URL, Header, and Trailer isolation from Request.Clone remains intact.
- [ ] Run focused/full/race tests and vet where available; record exact-head CI, but do not block subsequent work on queued/failed/missing CI.

## Non-goals

- No cloning of request Body streams or Context cancellation/deadline semantics.
- No change to redirects, navigation lifecycle, or public callback signatures.

## Progress log

- 2026-12-20: planned after auditing notifyRequest. Request.Clone covers URL, Header, and Trailer, but TransferEncoding, Form, and PostForm are shallow-copied.