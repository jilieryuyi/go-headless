# Stage 1046 — Isolate OnRequest snapshots between callbacks

**Status: regression coverage and roadmap committed; runtime validation and exact-head CI pending.**

## Review

Each OnRequest callback is intended to receive its own request and response snapshots. The implementation clones request metadata, response headers/trailers, and response body readers before invoking each callback. This stage adds a regression that protects that isolation contract from future refactors.

## Changes

- [x] Verify each callback receives a distinct request snapshot and response snapshot.
- [x] Verify response.Request points to the same request snapshot passed as the callback's request.
- [x] Mutate the first callback's URL, request headers, response headers, and trailers; verify the next callback sees original values.
- [x] Read the response body in both callbacks and verify each sees the complete original bytes.
- [x] Verify callback mutations do not alter the source request or response.
- [x] Keep coverage in page_test.go; no new test file.
- [ ] Run focused OnRequest/navigation observer tests repeatedly and under the race detector.
- [ ] Run CGO_ENABLED=0 go test ./... and CGO_ENABLED=0 go vet ./....
- [ ] Verify exact-head Ubuntu, macOS, and Windows CI; repair failures and continue.

## Next increments

- Add end-to-end custom ResourceFetcher cases for incomplete metadata across stylesheet, image, and CSS-import dispatch.
- Inspect response snapshot behavior for unusual optional fields and nil/empty metadata.
- Continue tracking the Actions queue; queued jobs are not validation results.
