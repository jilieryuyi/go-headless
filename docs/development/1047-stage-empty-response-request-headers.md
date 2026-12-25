# Stage 1047 — Recover call-site headers from empty response request metadata

**Status: implementation, regression coverage, and roadmap committed; runtime validation and exact-head CI pending.**

## Finding

A custom ResourceFetcher can provide a valid effective response URL and method while leaving Response.Request.Header as an allocated but empty map. Treating only a nil map as missing metadata drops known request headers such as Accept from OnRequest snapshots.

## Changes

- [x] When response-request headers are empty and fallback headers exist, clone the fallback headers.
- [x] Keep non-empty response-request headers authoritative.
- [x] Keep fetcher-owned request header maps unchanged.
- [x] Cover nil and allocated-empty response header maps, plus explicit response metadata, in page_test.go.
- [x] Reuse the existing observer test group; no new test file.
- [ ] Run focused observer tests repeatedly and under the race detector.
- [ ] Run CGO_ENABLED=0 go test ./... and CGO_ENABLED=0 go vet ./....
- [ ] Verify exact-head Ubuntu, macOS, and Windows CI; repair failures and continue.

## Next increments

- Exercise custom ResourceFetcher metadata end-to-end through stylesheet, image, and CSS-import navigation paths.
- Review whether empty method and empty header handling is consistent for document and subresource observers.
- Keep CI queue state distinct from actual pass/fail results.
