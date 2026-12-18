# Stage 213 — DOMStringMap and Element dataset

## Goal

Expose HTML `data-*` attributes through a live `Element.Dataset()` view with the camelCase name conversion defined for `DOMStringMap`.

## Plan and progress

- [x] Audit the current attribute APIs and confirm they support arbitrary valid `data-*` attributes.
- [ ] Add root `document_test.go` tests for data-attribute name conversion, live reflection, key enumeration, deletion, and invalid property names.
- [ ] Implement `DOMStringMap` and `Element.Dataset()`.
- [ ] Preserve attribute order when enumerating keys and ignore non-`data-*` attributes.
- [ ] Verify focused/full tests, vet, and cross-platform CI.

## API contract

- `Element.Dataset()` returns a live view of the element's `data-*` attributes.
- `Get`, `Set`, `Delete`, `Has`, and `Keys` operate on dataset property names.
- `data-foo-bar` maps to `fooBar`; uppercase ASCII letters in property names map to hyphen-plus-lowercase in attribute names.
- A property name containing a hyphen immediately followed by lowercase ASCII is rejected because the conversion is ambiguous.
- Empty dataset property names are rejected.
- Keys preserve underlying attribute order; non-data attributes and namespaced attributes are ignored.
- Dataset tests remain in root `document_test.go`.
- CI failures or queue delays do not block subsequent development, but validation remains explicitly pending.
