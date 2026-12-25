# Stage 1049 — Recover request headers during response snapshot normalization

**Status: implementation, regression test, and roadmap committed; execution and exact-head CI validation pending.**

## Finding

The observer path has two normalization boundaries. Stage 1047 repaired the final observer-request merge, but `resourceHTTPResponseSnapshot` still copied `ResourceResponse.Request.Header` only when the nested `net/http` response request header map was nil. An allocated-empty map could therefore suppress known headers supplied by the resource fetcher itself before the later observer fallback.

## Changes

- [x] Recover headers from `ResourceResponse.Request.Header` when the nested response request header map is nil or empty.
- [x] Preserve non-empty nested response-request headers as authoritative.
- [x] Clone recovered headers so callbacks cannot mutate fetcher-owned metadata.
- [x] Add a focused regression test in the existing `page_test.go` observer/snapshot group.
- [x] Assert response headers, trailers, and transfer-encoding metadata remain preserved.
- [ ] Run focused snapshot and observer tests repeatedly and under the race detector.
- [ ] Run `CGO_ENABLED=0 go test ./...`.
- [ ] Run `CGO_ENABLED=0 go vet ./...`.
- [ ] Verify Ubuntu, macOS, and Windows CI for the exact main HEAD; queued workflows are not passes.

## Next

Review the remaining request snapshot fields and ensure fallback precedence is consistent between ResourceRequest, net/http Response.Request, and call-site request metadata.
