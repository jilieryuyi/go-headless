# Stage 212 — DOMTokenList and Element classList

## Goal

Provide a small, standards-oriented DOMTokenList API through `Element.ClassList()`, allowing callers to inspect and mutate the HTML `class` attribute as an ordered set of tokens.

## Plan and progress

- [x] Audit the current Element attribute API and confirm there is no existing class-list abstraction.
- [ ] Add colocated root `document_test.go` coverage for token parsing, ordered-set semantics, add/remove/toggle/replace, value reflection, invalid tokens, and invalid receivers.
- [ ] Implement `DOMTokenList` and `Element.ClassList()`.
- [ ] Validate all mutation tokens before changing the underlying attribute, so invalid multi-token operations are atomic.
- [ ] Verify focused/full tests, vet, and cross-platform CI.

## API contract

- `Element.ClassList()` returns a live token-list view backed by the element's `class` attribute.
- Tokens are separated only by HTML ASCII whitespace; Unicode whitespace is not a separator.
- The list behaves as an ordered set; duplicate tokens are not exposed as separate entries.
- `Add`, `Remove`, `Toggle`, and `Replace` validate tokens and update the element's actual attribute.
- Empty tokens and tokens containing ASCII whitespace are rejected.
- `Value` and `SetValue` reflect the underlying class attribute.
- DOM tests remain in root `document_test.go`.
- CI failures or queue delays do not block subsequent development, but validation remains explicitly pending.
