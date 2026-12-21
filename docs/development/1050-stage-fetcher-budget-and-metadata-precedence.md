# Stage 1050 — Custom fetcher budget accounting and metadata precedence

**Status: fixture correction, regression assertion, and roadmap committed; execution and exact-head CI validation pending.**

## Finding and correction

Reviewing the Stage 1048 integration fixture exposed a compile-time defect: its ResourceBudget parameter was unnamed while the body attempted to call `budget.Reserve`. The fixture now names the parameter and reserves the response-body bytes before retaining them, matching the ResourceFetcher contract.

## Regression coverage

- [x] Preserve non-empty `Response.Request.Header` as authoritative metadata.
- [x] Assert that fallback `ResourceRequest.Header` values are not merged into a non-empty response-request header map.
- [x] Keep coverage in the existing `page_test.go` file.
- [ ] Run focused snapshot and resource observer tests repeatedly.
- [ ] Run focused tests under the race detector.
- [ ] Run `CGO_ENABLED=0 go test ./...`.
- [ ] Run `CGO_ENABLED=0 go vet ./...`.
- [ ] Verify Ubuntu, macOS, and Windows CI for the latest main HEAD; queued workflows are not passes.

## Follow-up

After compilation and CI verification, continue auditing redirect metadata and document/subresource request snapshot precedence.
