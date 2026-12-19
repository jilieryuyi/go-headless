# Stage 771 — JavaScript DOM node construction and tree operations

**Status: IMPLEMENTED — exact-head CI verification pending**

## Context

Stage 770 added a page-owned Goja runtime, classic inline/external script execution, and an initial DOM bridge. This stage extends that bridge with element construction and safe tree operations.

## Acceptance criteria

- [x] Add Document.CreateElement with HTML tag-name normalization and validation.
- [x] Add Element.RemoveChild and enforce that tree operations only attach nodes owned by the same Document.
- [x] Expose document.createElement, element.appendChild, element.removeChild, and element.remove to JavaScript.
- [x] Preserve wrapper identity for each DOM element within a runtime.
- [x] JS tree mutations use existing public DOM methods and emit Page.OnChange notifications.
- [x] Add colocated tests in document_test.go for creation, validation, same-document ownership, append/remove and notifications.
- [x] Add colocated tests in page_test.go proving inline scripts can create and attach elements before OnLoad.
- [x] Document the supported DOM construction subset and remaining unsupported Node/TextNode APIs.
- [ ] Run focused tests, CGO_ENABLED=0 go test ./..., and go vet ./...; record exact-head CI without blocking the next increment.

## Implementation sequence

1. [x] Inspect current Element insertion validation, DOM ownership, and JavaScript bridge.
2. [x] Archive this plan and update master plan / roadmap before implementation.
3. [x] Implement Document.CreateElement and Element.RemoveChild with strict same-document checks.
4. [x] Expose create/append/remove operations in the JS DOM bridge.
5. [x] Add colocated Document and Page tests for DOM construction and OnLoad ordering.
6. [ ] Update README and architecture documentation.
7. [ ] Verify Go 1.23 / CGO-disabled tests and vet; CI failures or queue delays do not block further work.

## Constraints

- Keep the public API small and Go-native.
- Only element nodes are supported in this increment; TextNode creation, DocumentFragment, event dispatch, and the full Node interface remain future work.
- Moving an element between documents is rejected rather than silently adopting it.
- Preserve cycle prevention and mutation notifications.

## Progress

- [x] Plan archived before implementation.
- [x] Implemented Document.CreateElement, Element.RemoveChild, and same-document checks for child insertion/removal.
- [x] Exposed document.createElement, appendChild, removeChild, remove, and live children snapshots to JavaScript.
- [x] Added tests for creation/validation/ownership, JS create/append/remove, OnChange notifications, and elements being available before OnLoad.
- [x] Updated README and architecture documentation.
- [ ] Exact implementation head `d9f8ff022b1ee48a4f68908d38a0fec56bb765d2`: Actions run [50502746442](https://github.com/jilieryuyi/go-headless/actions/runs/50502746442) queued.
- [ ] Go Test/Vet results pending on Ubuntu, macOS and Windows; this environment cannot run the Go toolchain locally.
