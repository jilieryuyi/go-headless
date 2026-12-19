# Stage 774 — Expose live DOM collection lookups to JavaScript

**Status: IMPLEMENTED — exact-head CI pending**

## Context

The Go DOM already implements `GetElementsByTagName` and `GetElementsByClassName`, but the Goja bridge currently exposes only `getElementById`, `querySelector`, `querySelectorAll`, and (on Document) `getElementsByTagName`. JavaScript therefore has an inconsistent subset: class-name collections are unavailable, and element-scoped tag/class lookups are missing.

## Acceptance criteria

- [x] Expose `document.getElementsByClassName` as an ordered array-like result using the bridge's existing element wrappers.
- [x] Expose `element.getElementsByTagName` and `element.getElementsByClassName`, excluding the receiver in accordance with the Go DOM API.
- [x] Keep lookup results in document order and preserve wrapper identity for repeated references.
- [x] Add JavaScript integration tests beside the other page/script lifecycle tests in `page_test.go`.
- [ ] Run focused tests, `CGO_ENABLED=0 go test ./...`, and `CGO_ENABLED=0 go vet ./...` where available; record exact-head CI separately.

## Implementation sequence

1. [x] Inspect the latest main head and existing Go DOM lookup APIs.
2. [x] Archive this incremental plan before implementation.
3. [ ] Add the missing bridge methods without changing the underlying DOM matching semantics.
4. [ ] Add colocated tests for document and element scopes, ordering, and empty results.
5. [ ] Update roadmap and record verification / CI status.

## Constraints

- Work directly on `main`; do not create a feature branch.
- Keep JavaScript page integration tests in `page_test.go`; keep same-module tests together.
- Reuse existing Go DOM APIs; do not introduce a second selector implementation.
- CI queue delays or failures must not block subsequent development increments.

## Progress

- Baseline: `main` at `c3a3a4a2781a8a22c479557fff4d35c9fb2e494e`.
- Stage 773 reconciled pinned Goja transitive requirements; exact-head CI was queued at last observation.
- Implemented the JavaScript bridge methods in `javascript.go` and added `TestPageJavaScriptDOMCollectionLookups` to `page_test.go`. Coverage checks document-wide and element-scoped lookups, document order, wrapper identity, and empty results. GitHub Actions for each incremental commit is queued; exact final-head verification is pending.

- Current implementation head: `4def97e990cb5e34d233160ccb4238a1f812f948`.
- Local Go toolchain execution is not available through the connected repository workflow; use exact-head Actions as the authoritative build/test signal.
