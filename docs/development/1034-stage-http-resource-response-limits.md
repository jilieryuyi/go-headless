# Stage 1034 — HTTP resource response limit boundaries

**Status: regression committed; runtime validation and exact-head CI pending.**

## Review

The HTTP loader checks the per-response byte ceiling before reserving and appending each read chunk. A response that crosses the ceiling must not be returned partially, and the chunk that crosses the limit must not be charged to either the child or parent budget. Existing coverage tested generic limit failure but did not pin the exact-boundary and rejected-chunk accounting behavior.

## Changes

- [x] Add exact-limit and one-byte-over-limit cases to the existing HTTPResourceLoader tests in page_pipeline_test.go.
- [x] Verify exact-limit response success and matching child/parent accounting.
- [x] Verify an oversized response returns no partial ResourceResponse and leaves the rejected chunk uncharged.
- [x] Reuse the existing test file; no new test file.
- [ ] Run focused HTTPResourceLoader and ResourceBudget tests repeatedly and under the race detector.
- [ ] Run CGO_ENABLED=0 go test ./... and CGO_ENABLED=0 go vet ./....
- [ ] Verify exact-head Ubuntu, macOS, and Windows CI; repair failures and continue.

## Change record

- Test commit: b270ad42a55ec2a17dcca8b8c2e6157835423a17.
- No production change was necessary; the tests lock down the current check-reserve-append ordering and clarify its observable accounting contract.

## Next increments

- Audit custom ResourceFetcher implementations and ensure test doubles conform to cancellation, per-response limit, and chunk-reservation requirements.
- Recheck queued Actions runs; do not infer success from queued jobs.
