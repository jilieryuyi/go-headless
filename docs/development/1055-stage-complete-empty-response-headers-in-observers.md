# Stage 1055 — Preserve complete empty response headers in request observers

**Status: FIX AND END-TO-END REGRESSION COMMITTED; VALIDATION PENDING.**

## Problem

Stage 1054 made `resourceHTTPResponseSnapshot` preserve an intentionally empty final request header set when `ResponseRequestMetadataComplete` is true. However, the subsequent `resourceObserverRequest` fallback merged the original call-site headers whenever the response request header map was empty. The final `OnRequest` callback could therefore see headers that the redirect policy had deliberately removed.

## Changes

- [x] Pass the response-request metadata completeness flag through every resource observer normalization path.
- [x] Do not restore fallback request headers when response metadata is explicitly complete, even when the final header map is empty.
- [x] Preserve the existing fallback behavior for incomplete custom-fetcher metadata.
- [x] Extend the existing `emptyMetadataResourceFetcher` fixture and colocated `page_test.go` observer tests.
- [x] Add a direct helper regression proving explicitly complete empty headers are not filled from the fallback request.
- [x] Add an end-to-end navigation regression covering stylesheet, CSS @import, and image resource callbacks with complete, intentionally empty response headers; verify each response references the callback request.
- [x] Keep tests in `page_test.go`; no new test file.

## Validation

- [ ] Run focused observer and redirect tests repeatedly.
- [ ] Run focused tests with the race detector.
- [ ] Run `CGO_ENABLED=0 go test ./...`.
- [ ] Run `CGO_ENABLED=0 go vet ./...`.
- [ ] Verify exact-head Ubuntu, macOS, and Windows CI; repair any failures and continue.

## Compatibility

Custom fetchers that leave `ResponseRequestMetadataComplete` false retain the historical fallback. The new behavior applies only when the fetcher explicitly declares that its response request metadata is complete.
