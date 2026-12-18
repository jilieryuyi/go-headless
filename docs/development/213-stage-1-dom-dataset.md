# Stage 213 — DOMStringMap and Element dataset

## Goal

Expose HTML `data-*` attributes through a live `Element.Dataset()` view with the camelCase name conversion defined for `DOMStringMap`.

## Plan and progress

- [x] Audit the current attribute APIs and confirm they support arbitrary valid `data-*` attributes.
- [x] Add root `document_test.go` tests for data-attribute name conversion, live reflection, key enumeration, deletion, and invalid property names.
- [x] Implement `DOMStringMap` and `Element.Dataset()`.
- [x] Preserve attribute order when enumerating keys and ignore non-`data-*` attributes.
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


## Implementation update

- Added `Element.Dataset() *DOMStringMap` as a live view of the element's `data-*` attributes.
- Added `Get`, `Has`, `Set`, `Delete`, and ordered `Keys`.
- Implemented the camelCase conversion in both directions, including preservation of double-hyphen cases and rejection of ambiguous property names.
- Namespaced attributes and ordinary non-`data-*` attributes are ignored.
- Added four tests in root `document_test.go` for conversion, live updates, key order, deletion, invalid names, and invalid receivers.
- Test commit: `7b693f1f93914949847baffce69a4c133ddb78b5`.
- Implementation commit: `ff607bb94e1053167b287e65a9d9644acad760fc`.
- Initial exact implementation-head run [50282069023](https://github.com/jilieryuyi/go-headless/actions/runs/50282069023) exposed missing validation for dataset property names containing ASCII whitespace; Ubuntu and Windows failed the corresponding regression, while macOS remained queued.
- Fixed by validating the fully converted `data-*` attribute name with the existing HTML attribute-name validator (commit `20211c87a5bc34284fa7a6e6d2223d5cf62c0353`). Exact-fix Go CI run [50282196173](https://github.com/jilieryuyi/go-headless/actions/runs/50282196173): Ubuntu and Windows full tests/vet passed; macOS remains queued.
