# Stage 1057 — Preserve complete HTTP response request snapshots

**Status: IMPLEMENTATION AND COLOCATED REGRESSION COMMITTED; VALIDATION PENDING.**

## Problem

`HTTPResourceLoader.Fetch` marked response request metadata complete but rebuilt `Response.Request` using only Method, URL, and Header. Other fields on the actual response-producing `http.Request` (such as Host, protocol metadata, Close, ContentLength, and TransferEncoding) were silently discarded. This contradicted the full-metadata contract clarified in Stage 1056.

## Changes

- [x] Clone the complete response-producing request with the shared request snapshot helper.
- [x] Continue replacing the cloned URL with the canonical final response URL.
- [x] Preserve isolation for mutable request metadata.
- [x] Add a focused custom RoundTripper regression covering Host, protocol, Close, ContentLength, TransferEncoding, headers, final URL, and clone isolation.
- [x] Keep loader tests in the existing `page_pipeline_test.go`; no new test file.

## Validation

- [ ] Run the new loader snapshot regression and related redirect tests repeatedly.
- [ ] Run focused tests with the race detector.
- [ ] Run `CGO_ENABLED=0 go test ./...` and `CGO_ENABLED=0 go vet ./...`.
- [ ] Verify exact-head Ubuntu, macOS, and Windows CI; repair failures and continue.

## Compatibility

The original `ResourceResponse.Request` remains the call-site request snapshot. Only `Response.Request` now faithfully preserves the complete request that produced the response.
