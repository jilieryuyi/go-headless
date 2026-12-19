# Stage 775 — Expose element-tree navigation properties to JavaScript

**Status: PLANNED**

## Context

The Go DOM already provides `ParentElement`, `FirstElementChild`, `LastElementChild`, `NextElementSibling`, `PreviousElementSibling`, and `Children`. The Goja bridge currently exposes only the `children` accessor, leaving common element-tree navigation unavailable to page scripts.

## Acceptance criteria

- [ ] Expose read-only `parentElement`, `firstElementChild`, `lastElementChild`, `nextElementSibling`, and `previousElementSibling` accessors.
- [ ] Expose read-only `childElementCount` derived from the existing element-only `Children` API.
- [ ] Return JavaScript `null` when an element relationship does not exist.
- [ ] Reuse the existing wrapper cache so equivalent paths return strictly identical JavaScript objects.
- [ ] Add integration coverage in `page_test.go` for parent/child/sibling relationships, text/comment node skipping, null boundaries, and wrapper identity.
- [ ] Update the roadmap and this plan with implementation and exact-head CI status.

## Implementation sequence

1. [x] Inspect the current `main` head and confirm the existing Go DOM relationship APIs.
2. [x] Archive this incremental plan before implementation.
3. [ ] Add the JavaScript accessors using existing DOM methods only.
4. [ ] Add colocated page-script integration tests.
5. [ ] Update roadmap and verification records.

## Constraints

- Work directly on `main`; do not create a feature branch.
- Keep page/script integration tests in `page_test.go`.
- Do not add a second DOM traversal implementation in the JavaScript bridge.
- CI queue delays or failures must not block subsequent development increments.

## Progress

- Baseline: `main` at `d28389b664d8f5bfbaf8420e448f7c0b0c8fb310`.
- Existing Go methods are implemented in `document.go`; this stage is a bridge-surface increment.
