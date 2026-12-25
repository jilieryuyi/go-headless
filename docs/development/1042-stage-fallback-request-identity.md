
# Stage 1042 — Preserve fallback request identity for incomplete response snapshots

**Status: fix and regression test committed; runtime validation and exact-head CI pending.**

## Findings

A custom ResourceFetcher may provide a non-nil `Response.Request` whose URL is nil. The notification path previously treated any non-nil response request as authoritative, replacing a valid request assembled by the navigation/resource call site. This could expose a nil URL to OnRequest callbacks even though the caller knew the requested resource URL.

## Changes

- [x] Only prefer `Response.Request` when its URL is present.
- [x] Keep the call-site request as fallback when response request identity is incomplete.
- [x] Add `TestPageOnRequestRetainsFallbackWhenResponseRequestURLIsMissing`.
- [x] Reuse page_test.go; no new test file.
- [ ] Verify incomplete request metadata across document, stylesheet, image, and CSS import paths.
- [ ] Run focused navigation and request observer tests repeatedly and under the race detector.
- [ ] Run `CGO_ENABLED=0 go test ./...` and `CGO_ENABLED=0 go vet ./...`.
- [ ] Verify exact-head Ubuntu, macOS, and Windows CI; repair failures and continue.

## Change record

- Fix: ee4ce3310f9148e7d3a1a387eef79e61ae3e2014.
- Regression test: 538f1751dbbe5c0b4d7007b18fc7ae73f158f535.

## Next increments

- Audit request identity when both FinalURL and ResourceRequest.URL are absent.
- Review redirect-aware request URL semantics and empty-but-non-nil header behavior.
- Recheck Actions status; queued jobs are not validation results.
