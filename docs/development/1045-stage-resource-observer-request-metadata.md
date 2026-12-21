# Stage 1045 — Preserve method and headers in redirect-aware observer requests

**Status: implementation and regression coverage committed; runtime validation and exact-head CI pending.**

## Finding

Stage 1044 preserved the known URL when a custom fetcher supplied a response request with a missing URL. A related incomplete-metadata case remained: a response request can have a valid redirected URL while omitting its method and headers. Selecting that request wholesale would discard the method and request headers already known at the resource call site.

## Changes

- [x] Keep the response request's URL when it identifies the effective response URL.
- [x] Fill a missing response-request method from the call-site request.
- [x] Fill a nil response-request header map from a cloned call-site header map.
- [x] Preserve explicit response-request method and headers.
- [x] Clone the selected request before merging metadata so the fetcher-owned request is not mutated.
- [x] Add focused regression tests in page_test.go; no new test file.
- [ ] Run focused observer/navigation/resource tests repeatedly and under the race detector.
- [ ] Run CGO_ENABLED=0 go test ./... and CGO_ENABLED=0 go vet ./....
- [ ] Verify exact-head Ubuntu, macOS, and Windows CI; repair failures and continue.

## Next increments

- Exercise incomplete request metadata end-to-end for stylesheet, image, and CSS-import fetches.
- Audit request-body and other optional request metadata without weakening redirect identity.
- Recheck Actions status; queued jobs are not validation results.
