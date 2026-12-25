# Stage 1052 — Do not resurrect credentials stripped on cross-origin redirects

**Status: production changes, regression test, and roadmap committed; runtime validation pending.**

## Finding

The HTTP client strips sensitive headers such as Authorization when a redirect crosses host boundaries. The loader correctly snapshots the final request, but observer normalization treated an empty final request Header as missing metadata and restored the original ResourceRequest headers. When Authorization was the only header, this could expose a credential that net/http had deliberately removed.

## Changes

- [x] Add ResourceResponse.ResponseRequestMetadataComplete to distinguish an intentionally empty final request header set from absent custom-fetcher metadata.
- [x] Set the marker when HTTPResourceLoader receives a concrete final resp.Request.
- [x] Only apply the legacy ResourceRequest.Header fallback when the marker is false.
- [x] Add a regression test redirecting between 127.0.0.1 and localhost and verify Authorization is absent from the final request and observer snapshot but remains in the original resource request metadata.
- [ ] Run focused redirect and snapshot tests repeatedly.
- [ ] Run focused tests under the race detector.
- [ ] Run CGO_ENABLED=0 go test ./... and CGO_ENABLED=0 go vet ./....
- [ ] Verify exact-head Ubuntu, macOS, and Windows CI; queued workflows are not passes.

## Follow-up

Review other sensitive redirect headers and confirm that custom ResourceFetcher implementations can accurately signal complete final-request metadata when they provide a response request snapshot.
