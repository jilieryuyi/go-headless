# Stage 820 — JavaScript className and attribute reflection

**Status: implementation and regression tests committed; verification pending**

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


## Implementation checkpoint

- JavaScript bridge commit: 4cd04ef637a23ba3892a94086395cef2b04f5fd1.
- Integration tests: 72e654b2da6e9b2f075128105ed4171b4dfb47c6 and selector-subset adjustment 4d9dfaab8c22191b7bd9defe9cd9bb4b4551abcb.
- `classList` exposes add/remove/contains/toggle/replace/item/value/length and is cached per element bridge object. `setAttribute` and reflected property setters now propagate validation errors to JavaScript.
- Verification pending; CI remains non-blocking.

- Follow-up compatibility fix: `classList.toggle(token, undefined)` now treats `undefined` as an omitted force argument, with regression coverage in commit 0a8bc4b23509fec81382b0600a3adefd4446c88b.
