# Stage 1051 — Preserve response-producing request metadata after redirects

**Status: production changes and regression test committed; roadmap/phase record and runtime validation pending.**

## Finding

A 302 redirect can change a POST request into a GET request. The HTTP loader previously built its response-request snapshot from the original request's method and headers, even though net/http exposes the final response-producing request through `Response.Request`. The later resource snapshot normalization also overwrote a non-empty response request method with the original resource method.

## Changes

- [x] Build the HTTP response request snapshot from `resp.Request` when available, preserving its final method and headers.
- [x] Retain the final URL in that snapshot.
- [x] Keep `ResourceResponse.Request` as the original resource request metadata.
- [x] During observer normalization, use the response request method when present and only fall back to the resource method when absent.
- [x] Add a 302 POST-to-GET regression test in the existing `page_pipeline_test.go`.
- [ ] Run focused redirect and snapshot tests repeatedly.
- [ ] Run focused tests under the race detector.
- [ ] Run `CGO_ENABLED=0 go test ./...` and `CGO_ENABLED=0 go vet ./...`.
- [ ] Verify exact-head Ubuntu, macOS, and Windows CI; queued workflows are not passes.

## Follow-up

Continue reviewing redirect header behavior for sensitive headers and cross-origin redirects, and ensure observer snapshots reflect the request actually used by net/http without overriding canonical resource response fields.
