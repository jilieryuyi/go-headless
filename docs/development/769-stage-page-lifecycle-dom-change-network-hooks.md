# Stage 769 — Page lifecycle, DOM change and request hooks

**Status: IMPLEMENTED — exact-head CI pending**

## Context

The current Page navigation path performs an HTTP GET, buffers and parses HTML5, then publishes the resulting Document. The project has no JavaScript runtime yet. This stage introduces observable lifecycle and network/DOM hooks without claiming script execution that does not exist. When a JS runtime is added, the load-complete boundary must move after its execution phase.

## Acceptance criteria

- [x] Page.OnLoad(func(*Page)) registers a callback invoked after a successful navigation has installed the parsed document and the current script phase (currently unsupported/no-op) has completed.
- [x] Page.OnChange(func(*Document)) registers a callback for document-tree mutations; mutations made through public Element APIs notify the owning Page/Document.
- [x] Callback dispatch is deterministic, supports multiple registrations, and does not invoke callbacks while holding internal mutation locks.
- [x] Page.OnRequest(func(*http.Request, *http.Response)) observes navigation requests and responses.
- [x] The response body supplied to the hook is readable; after the hook returns the navigation parser can still read the complete original body, even if the hook consumed or closed its copy.
- [x] Add colocated tests in page_test.go and document_test.go; do not create a separate tests directory.
- [x] Document callback timing, mutation coverage, body ownership, current JS limitation, and architecture in README / architecture docs.
- [ ] Run focused tests, CGO_ENABLED=0 go test ./..., and CGO_ENABLED=0 go vet ./...; record exact-head Actions status without blocking subsequent work.

## Implementation sequence

1. [x] Inspect current main head, Page/Browser/Document APIs, architecture and existing colocated tests.
2. [x] Archive this incremental plan before implementation.
3. [x] Define callback ownership and event timing on Page.
4. [x] Implement OnLoad and test callback timing and callback registration.
5. [x] Implement OnChange for public DOM mutation methods and test attribute, text and tree mutations.
6. [x] Implement OnRequest with an isolated/replayable response body and test callback body consumption/closure.
7. [x] Update README architecture overview and detailed architecture pipeline.
8. [ ] Run focused/full Go tests and vet; trigger/inspect CI; update this record, master plan and roadmap.

## Design constraints

- The current implementation has no JavaScript runtime. OnLoad therefore fires after HTML parsing and the no-op script phase; it must not be documented as evidence that scripts execute.
- Network callback response bodies are hook-owned snapshots. The navigation path retains its own buffered bytes and must not depend on the hook leaving its reader untouched.
- DOM change notification applies to mutations performed through this package's public DOM methods. Direct mutation of inaccessible internal x/net/html nodes is not supported.
- Callback panics propagate to the caller. State changes are committed before OnLoad/OnChange dispatch; OnRequest runs before parsing, so a panic aborts navigation while the response body is still closed by defer.
- Preserve existing Page.Navigate error semantics and HTTP response metadata.

## Progress

- [x] Baseline HEAD verified: 10fd9c070e4c84bb1b40331357428322b9af927a.
- [x] Existing test placement confirmed: page_test.go, document_test.go.
- [x] Implementation and colocated regression tests committed.\n- [ ] Exact-head Go Test/Vet and cross-platform Actions verification pending.
