# Stage 1043 — Reject request notifications without a resource URL

**Status: guard and regression coverage committed; runtime validation and exact-head CI pending.**

## Findings

The request observer boundary could receive a non-nil `http.Request` whose URL was nil. This can happen with incomplete custom fetcher metadata when both the caller request and response snapshot lack a URL. A callback cannot reliably identify which resource the event describes, so emitting such an event is misleading.

## Changes

- [x] Allow a valid `Response.Request.URL` to recover an incomplete caller request.
- [x] Return without invoking observers when neither request provides a URL.
- [x] Add `TestPageOnRequestRejectsMissingRequestURL` covering recovery and the both-missing case.
- [x] Reuse page_test.go; no new test file.
- [ ] Verify document, stylesheet, image, and CSS-import event paths with malformed custom fetcher metadata.
- [ ] Run focused request observer/navigation tests repeatedly and under the race detector.
- [ ] Run `CGO_ENABLED=0 go test ./...` and `CGO_ENABLED=0 go vet ./...`.
- [ ] Verify exact-head Ubuntu, macOS, and Windows CI; repair failures and continue.

## Change record

- Guard: 5acaaa76428f632b4b35008520dcd2afe96dabad.
- Regression test: 13289a068ee1c3aa847d00f2c78229710f9bde3a.

## Next increments

- Audit how incomplete request identity is surfaced to callers outside OnRequest.
- Check whether custom fetcher responses with missing FinalURL should consistently fall back to ResourceRequest.URL.
- Recheck Actions status; queued jobs are not validation results.
