# Stage 1056 — Respect complete empty response request methods

**Status: IMPLEMENTATION AND COLOCATED REGRESSION COMMITTED; VALIDATION PENDING.**

## Problem

Stage 1054 originally documented `ResponseRequestMetadataComplete` around complete response request headers. Stage 1055 enforced that contract for empty headers, but both response snapshot normalization and observer normalization still filled an empty method from the original request. This stage extends the documented contract consistently to all request metadata, including Method. That could misreport the response-producing request when a custom fetcher explicitly supplied a complete request whose empty method has the standard net/http GET semantics.

## Changes

- [x] Gate snapshot method fallback on `!ResponseRequestMetadataComplete`.
- [x] Gate observer method fallback on the same completeness marker.
- [x] Preserve legacy method fallback for custom fetchers with incomplete metadata.
- [x] Extend existing `page_test.go` table/subtests to assert complete empty method metadata is not overwritten.
- [x] Keep tests colocated; no new test file.

## Validation

- [ ] Run focused resource snapshot and observer tests repeatedly.
- [ ] Run focused tests with the race detector.
- [ ] Run `CGO_ENABLED=0 go test ./...` and `CGO_ENABLED=0 go vet ./...`.
- [ ] Verify exact-head Ubuntu, macOS, and Windows CI; repair failures and continue.

## Compatibility

The zero-value false marker retains existing custom-fetcher behavior. Only fetchers explicitly declaring complete response request metadata receive the stricter no-fallback behavior.
