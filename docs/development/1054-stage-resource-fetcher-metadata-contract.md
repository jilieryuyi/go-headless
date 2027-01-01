# Stage 1054 — ResourceFetcher response-request metadata contract

**Status: contract documentation, regression coverage, and roadmap committed; runtime validation pending.**

## Changes

- [x] Document that ResourceFetcher implementations set ResponseRequestMetadataComplete when Response.Request is the complete request that produced the response.
- [x] Explain that an intentionally empty final Header is meaningful and must not be restored from the original resource request.
- [x] Preserve zero-value compatibility: custom fetchers that do not provide complete response-request metadata retain the historical fallback.
- [x] Add a direct regression test proving a complete empty response-request Header remains empty in observer snapshots.
- [x] Keep fallback and non-empty-header precedence tests grouped in page_test.go.

## Validation still required

- [ ] Run focused response snapshot and redirect tests.
- [ ] Run focused tests with the race detector.
- [ ] Run CGO_ENABLED=0 go test ./....
- [ ] Run CGO_ENABLED=0 go vet ./....
- [ ] Verify exact-head Ubuntu, macOS, and Windows CI. Queued workflows are not passes.

## Compatibility note

The new ResourceResponse field is additive and its false zero value preserves prior custom-fetcher behavior. Implementations that know the actual final response-producing request should opt in by setting the completeness marker, even when its Header is empty.
