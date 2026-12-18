# Stage 212 — DOMTokenList and Element classList

## Goal

Provide a small, standards-oriented DOMTokenList API through `Element.ClassList()`, allowing callers to inspect and mutate the HTML `class` attribute as an ordered set of tokens.

## Plan and progress

- [x] Audit the current Element attribute API and confirm there is no existing class-list abstraction.
- [x] Add colocated root `document_test.go` coverage for token parsing, ordered-set semantics, add/remove/toggle/replace, value reflection, invalid tokens, and invalid receivers.
- [x] Implement `DOMTokenList` and `Element.ClassList()`.
- [x] Validate all mutation tokens before changing the underlying attribute, so invalid multi-token operations are atomic.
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


## Implementation update

- Added `Element.ClassList() *DOMTokenList` as a live view of the element's `class` attribute.
- Added `Value`, `SetValue`, `Length`, `Item`, `Contains`, `Add`, `Remove`, `Toggle`, and `Replace`.
- Token parsing uses HTML ASCII whitespace only and deduplicates tokens in first-seen order.
- Multi-token mutations validate all tokens before changing the attribute.
- Added five focused tests in root `document_test.go` for live reflection, ordered-set behavior, mutation semantics, invalid-token atomicity, ASCII whitespace, and invalid receivers.
- Test commits: `44e57fc0f731eee77116faadbbc565bf1a301ee2`, `eba10e609ca84b9865c5b3eb4d0ce388902f0d15`.
- Implementation commit: `12ea9b6560e85af8c155ef49392e6ca370d00506`.
- Initial CI runs [50281562680](https://github.com/jilieryuyi/go-headless/actions/runs/50281562680) and [50281582044](https://github.com/jilieryuyi/go-headless/actions/runs/50281582044) tested intermediate commits where tests landed before the implementation; Ubuntu failed at compile time because `ClassList` was not yet present. These runs do not validate the final implementation commit.
- Exact implementation-containing Go CI run [50281765856](https://github.com/jilieryuyi/go-headless/actions/runs/50281765856): Ubuntu tests and vet passed; Windows setup/test is in progress and macOS remains queued.
