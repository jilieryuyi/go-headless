# Stage 805 — OnRequest response snapshot isolation

**Status: implementation committed; exact-head verification pending**

## Context

Stage 804 added coverage proving that each OnRequest observer receives an independently readable response body. The implementation already clones the request, response headers, and body reader, but the response snapshot is initially a shallow struct copy. Mutable reference fields can therefore remain shared between observers and the retained transport response.

## Scope

- Deep-copy mutable response metadata that is safe and relevant to the public snapshot contract, beginning with Trailer and TransferEncoding.
- Preserve independent request, header, and body snapshots for every observer.
- Ensure mutations made by one observer do not leak into later observers or the navigation's retained response.
- Keep Page regression tests beside Page implementation in root page_test.go.

## Acceptance criteria

- [x] Add a regression test in page_test.go where the first observer mutates response Trailer and TransferEncoding and a later observer sees the original values.
- [x] Verify each observer still receives an independently readable body.
- [x] Clone mutable response metadata in page.go for each callback.
- [ ] Run focused Page tests, CGO_ENABLED=0 go test ./..., CGO_ENABLED=0 go test -race ./..., and CGO_ENABLED=0 go vet ./... where execution is available.
- [ ] Record exact-head Actions results without blocking the next stage; do not claim validation while runs are queued or failed.

## Non-goals

- No change to HTTP navigation semantics, callback ordering, redirects, or public API signatures.
- No claim of complete browser compatibility.

## Progress log

- 2026-12-20: plan created after auditing main at b7a35c7189f853e31ebeaf794abc95124fb88e04; Stage 804 body-reader isolation exists, while response Trailer and TransferEncoding are not yet independently copied.
### Implementation checkpoint

- Test commit: 33d54c2d473e50480cfb909b8bd6ffa19d13639b (root page_test.go).
- Implementation commit: 367543003e5ac8c29a72193aeab53343da6752f0 (page.go).
- The response snapshot now clones Trailer via Header.Clone and copies TransferEncoding into a fresh slice for each observer.
- Exact-head workflow lookup for 367543003e5ac8c29a72193aeab53343da6752f0 returned no runs; combined status has no checks. This is not a passing result. Local Go test/race/vet execution has not been performed in this environment.
- Continue to subsequent work without treating missing CI as a development gate.