# Stage 211 — Context-aware Element innerHTML

## Goal

Expose fragment-level HTML inspection and replacement on `Element`, complementing the existing outer-element `HTML()` and text-only `SetTextContent()` APIs.

## Plan and progress

- [x] Inspect the current `Element` API and confirm `HTML()` serializes the element itself.
- [x] Confirm the project already depends on `golang.org/x/net/html`, which provides context-aware `ParseFragment`.
- [ ] Add colocated tests in root `document_test.go` for fragment serialization, context-sensitive parsing, replacement semantics, and invalid receivers.
- [ ] Implement `InnerHTML()` and `SetInnerHTML(string)` using the element as the HTML fragment parsing context.
- [ ] Ensure parsing completes before existing children are mutated.
- [ ] Verify focused/full tests, vet, and cross-platform CI.

## Compatibility and safety

- `HTML()` remains the outerHTML-like serializer; its behavior is unchanged.
- `InnerHTML()` serializes only child nodes.
- `SetInnerHTML()` parses markup in the receiving element's context, then replaces only that element's children.
- Existing `SetTextContent()` remains the safe text-only mutation API.
- Keep DOM tests in root `document_test.go`.
- CI failures or queue delays do not block later development, but validation remains explicitly pending.
