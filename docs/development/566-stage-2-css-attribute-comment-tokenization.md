# Stage 566 — Attribute-selector comment tokenization

## Goal
Verify CSS comments are removed at attribute-selector token boundaries without altering quoted attribute values or escaped content.

## Scope
- Comments around attribute matcher/operator/value/flag boundaries.
- Literal comment-like text inside quoted attribute values remains literal.
- Case-sensitive and ASCII-insensitive matching continue to behave correctly.
- Keep CSS tests in root `css_test.go`; production changes require a demonstrated defect.

## Progress
- [x] Reviewed `removeCSSComments` and its preservation of quoted strings and CSS escapes.
- [x] Archived this plan before implementation.
- [ ] Add and validate boundary regression cases.
- [ ] Fix production behavior only if a regression demonstrates a defect.
- [ ] Record focused/full Go, vet, and exact-head Go/CSS Fuzz CI results. CI failures or queue delays do not block Stage 567.

## Acceptance
- Comments around an attribute matcher do not change the parsed selector.
- Comment-like text inside quoted values is preserved exactly.
- Attribute matching flags retain their expected semantics.

## Status
PLANNED; IMPLEMENTATION IN PROGRESS.
