# Stage 1048 — Validate empty custom-fetcher metadata across resource kinds

**Status: regression test and roadmap committed; execution and exact-head CI validation pending.**

## Coverage

- A page-level custom ResourceFetcher supplies valid response URLs but allocated-empty response request headers and no method.
- The navigation includes an external stylesheet, a nested CSS `@import`, and an image.
- OnRequest verifies GET recovery, resource-specific Accept headers, and response.Request identity for every callback.
- Fetcher records resource kinds to ensure the test actually traverses stylesheet, CSS-import, and image branches.
- All regression coverage is kept in page_test.go; no additional test file is introduced.

## Validation still required

- [ ] Run the focused test and repeat it to detect ordering/flakiness.
- [ ] Run the focused test with the race detector.
- [ ] Run CGO_ENABLED=0 go test ./....
- [ ] Run CGO_ENABLED=0 go vet ./....
- [ ] Confirm Ubuntu, macOS, and Windows workflows for the exact main HEAD; queued workflows are not passes.

## Follow-up

If runtime validation exposes a mismatch, fix the production path and retain the regression test. Then review response-request metadata behavior for redirect final URLs and response-owned headers.
