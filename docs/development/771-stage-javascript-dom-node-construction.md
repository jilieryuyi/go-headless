# Stage 771 — JavaScript DOM node construction and tree operations

**Status: PLANNED — implementation not started**

## Context

Stage 770 added a page-owned Goja runtime, classic inline/external script execution, and an initial DOM bridge. Scripts can inspect and mutate existing nodes, but cannot yet create new elements and attach/remove them through JavaScript. This limits common page initialization patterns.

## Acceptance criteria

- [ ] Add Document.CreateElement with HTML tag-name normalization and validation.
- [ ] Add Element.RemoveChild and enforce that tree operations only attach nodes owned by the same Document.
- [ ] Expose document.createElement, element.appendChild, element.removeChild, and element.remove to JavaScript.
- [ ] Preserve wrapper identity for each DOM element within a runtime.
- [ ] JS tree mutations must use existing public DOM methods and emit Page.OnChange notifications.
- [ ] Add colocated tests in document_test.go for creation, validation, same-document ownership, append/remove and notifications.
- [ ] Add colocated tests in page_test.go proving inline scripts can create and attach elements before OnLoad.
- [ ] Document the supported DOM construction subset and remaining unsupported Node/TextNode APIs.
- [ ] Run focused tests, CGO_ENABLED=0 go test ./..., and go vet ./...; record exact-head CI without blocking the next increment.

## Implementation sequence

1. [x] Inspect current Element insertion validation, DOM ownership, and JavaScript bridge.
2. [x] Archive this plan and update master plan / roadmap before implementation.
3. [ ] Implement Document.CreateElement and Element.RemoveChild with strict same-document checks.
4. [ ] Expose create/append/remove operations in the JS DOM bridge.
5. [ ] Add colocated Document and Page tests for DOM construction and OnLoad ordering.
6. [ ] Update README and architecture documentation.
7. [ ] Verify Go 1.23 / CGO-disabled tests and vet; CI failures or queue delays do not block further work.

## Constraints

- Keep the public API small and Go-native.
- Only element nodes are supported in this increment; TextNode creation, DocumentFragment, event dispatch, and the full Node interface remain future work.
- Moving an element between documents is rejected rather than silently adopting it.
- Preserve cycle prevention and mutation notifications.
