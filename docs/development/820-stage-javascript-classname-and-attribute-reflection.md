# Stage 820 — JavaScript className and attribute reflection

**Status: planned**

## Scope

- Expose `Element.classList` as a live DOMTokenList-like object backed by the same element class attribute.
- Keep `className`, `getAttribute('class')`, `setAttribute('class', ...)`, and `classList` operations synchronized in both directions.
- Verify id/class attribute changes are immediately visible to document and element selector APIs.
- Preserve HTML attribute-name case normalization and values; reject invalid names without silently reporting success from JavaScript.
- Keep all Page/JavaScript integration tests in root page_test.go.

## Acceptance criteria

- [ ] classList is stable/live for repeated access to one element and reflects className changes.
- [ ] Mutations through classList reflect in className and getAttribute.
- [ ] id/class changes immediately affect Go and JavaScript queries.
- [ ] Invalid setAttribute names surface a JavaScript exception rather than being silently ignored.
- [ ] Tests run where available; CI remains non-blocking.

## Progress log

- 2026-12-20: source audit found JavaScript element bridge exposes `className` but no `classList`; setAttribute currently discards validation errors. Go query methods evaluate the current tree on every call, so no selector cache invalidation is required.
