# Stage 775 — Expose element-tree navigation properties to JavaScript

**Status: IMPLEMENTED — exact-head CI pending**

## Context

The Go DOM already provides `ParentElement`, `FirstElementChild`, `LastElementChild`, `NextElementSibling`, `PreviousElementSibling`, and `Children`. The Goja bridge currently exposes only the `children` accessor, leaving common element-tree navigation unavailable to page scripts.

## Acceptance criteria

- [x] Expose read-only `parentElement`, `firstElementChild`, `lastElementChild`, `nextElementSibling`, and `previousElementSibling` accessors.
- [x] Expose read-only `childElementCount` derived from the existing element-only `Children` API.
- [x] Return JavaScript `null` when an element relationship does not exist.
- [x] Reuse the existing wrapper cache so equivalent paths return strictly identical JavaScript objects.
- [x] Add integration coverage in `page_test.go` for parent/child/sibling relationships, text/comment node skipping, null boundaries, and wrapper identity.
- [x] Update the roadmap and this plan with implementation and exact-head CI status.

## Implementation sequence

1. [x] Inspect the current `main` head and confirm the existing Go DOM relationship APIs.
2. [x] Archive this incremental plan before implementation.
3. [x] Add the JavaScript accessors using existing DOM methods only.
4. [x] Add colocated page-script integration tests.
5. [x] Update roadmap and verification records.

## Constraints

- Work directly on `main`; do not create a feature branch.
- Keep page/script integration tests in `page_test.go`.
- Do not add a second DOM traversal implementation in the JavaScript bridge.
- CI queue delays or failures must not block subsequent development increments.

## Progress

- Baseline: `main` at `d28389b664d8f5bfbaf8420e448f7c0b0c8fb310`.
- Existing Go methods are implemented in `document.go`; this stage is a bridge-surface increment.

- Implemented in `javascript.go`: read-only parent/child/sibling element navigation and element-child count, all backed by existing Go DOM APIs and wrapper identity caching.
- Added `TestPageJavaScriptElementTreeNavigation` to `page_test.go`, covering relationships, non-element sibling skipping, null boundaries, child counts, and strict wrapper identity.
- Implementation commits: `0df02ed2e5edc5ccdcccce0f6154bdf7de81375b`, `7dee2ff4b8327ab31f81a2bd2e6688ee6e08e94b`.
- Exact-head CI has not yet been confirmed; queued/failed CI does not block the next increment.
