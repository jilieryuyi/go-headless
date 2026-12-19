# Stage 769 — Page lifecycle, DOM change and request hooks

**Status: PLANNED — implementation in progress**

## Context

The current Page navigation path performs an HTTP GET, buffers and parses HTML5, then publishes the resulting Document. The project has no JavaScript runtime yet. This stage introduces observable lifecycle and network/DOM hooks without claiming script execution that does not exist. When a JS runtime is added, the load-complete boundary must move after its execution phase.

## Acceptance criteria

- [ ] Page.OnLoad(func(*Page)) registers a callback invoked after a successful navigation has installed the parsed document and the current script phase (currently unsupported/no-op) has completed.
- [ ] Page.OnChange(func(*Document)) registers a callback for document-tree mutations; mutations made through public Element APIs notify the owning Page/Document.
- [ ] Callback dispatch is deterministic, supports multiple registrations, and does not invoke callbacks while holding internal mutation locks.
- [ ] WithOnRequest(func(*http.Request, *http.Response)) (or an equivalent documented public registration API) observes navigation requests and responses.
- [ ] The response body supplied to the hook is readable; after the hook returns the navigation parser can still read the complete original body, even if the hook consumed or closed its copy.
- [ ] Add colocated tests in page_test.go and document_test.go; do not create a separate tests directory.
- [ ] Document callback timing, mutation coverage, body ownership, current JS limitation, and architecture in README / architecture docs.
- [ ] Run focused tests, CGO_ENABLED=0 go test ./..., and CGO_ENABLED=0 go vet ./...; record exact-head Actions status without blocking subsequent work.

## Implementation sequence

1. [x] Inspect current main head, Page/Browser/Document APIs, architecture and existing colocated tests.
2. [x] Archive this incremental plan before implementation.
3. [ ] Define callback ownership and event timing, keeping the public API consistent with Browser/Page ownership.
4. [ ] Implement OnLoad and test callback timing, repeated navigation and callback registration.
5. [ ] Implement OnChange for public DOM mutation methods and test attribute, text and tree mutations.
6. [ ] Implement OnRequest with an isolated/replayable response body and test callback body consumption/closure.
7. [ ] Update README architecture overview and detailed architecture pipeline.
8. [ ] Run focused/full Go tests and vet; trigger/inspect CI; update this record, master plan and roadmap.

## Design constraints

- The current implementation has no JavaScript runtime. OnLoad therefore fires after HTML parsing and the no-op script phase; it must not be documented as evidence that scripts execute.
- Network callback response bodies are hook-owned snapshots. The navigation path retains its own buffered bytes and must not depend on the hook leaving its reader untouched.
- DOM change notification applies to mutations performed through this package's public DOM methods. Direct mutation of inaccessible internal x/net/html nodes is not supported.
- Callback panics must not corrupt internal state; decide and document whether they propagate or are isolated before finalizing the API.
- Preserve existing Page.Navigate error semantics and HTTP response metadata.

## Progress

- [x] Baseline HEAD verified: 10fd9c070e4c84bb1b40331357428322b9af927a.
- [x] Existing test placement confirmed: page_test.go, document_test.go.
- [ ] Implementation and verification pending.
