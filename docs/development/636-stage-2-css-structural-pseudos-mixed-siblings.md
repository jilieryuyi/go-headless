# Stage 636 — Structural sibling pseudo-classes with mixed node siblings

**Status: PLANNED**

## Goal
Lock down the element-only sibling semantics of `:first-child`, `:last-child`, `:only-child`, and their `of-type` counterparts when text and comment nodes are interleaved, including use inside `:has()` and functional selector lists.

## Plan
- [ ] Add colocated regression tests in root `css_test.go`.
- [ ] Construct sibling lists containing text nodes, comments, different element types, and repeated same-type elements.
- [ ] Assert first/last/only child and first/last/only of-type ignore non-element siblings.
- [ ] Cover structural pseudos nested in `:has()`, `:is()`, and `:where()`.
- [ ] Assert selector specificity, serialization round-trip, and computed-style application.
- [ ] Inspect exact-head Go/vet/CSS Fuzz CI; failures or queue delays do not block Stage 637.

## Validation policy
CI failures and queue delays are recorded but do not block continued development.
