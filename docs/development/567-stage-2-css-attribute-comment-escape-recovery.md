# Stage 567 — Attribute comment escape and malformed-comment recovery

## Goal
Verify comment removal distinguishes real CSS comments from escaped delimiters and rejects unterminated comments without accepting truncated selectors.

## Scope
- Escaped slash/star sequences inside attribute identifiers are not treated as comment delimiters.
- Unterminated comments inside attribute selectors fail safely.
- Keep tests in root `css_test.go`; production changes require a demonstrated defect.

## Progress
- [x] Reviewed `removeCSSComments` escape handling and selector tokenizer behavior for unterminated comments.
- [x] Archived this plan before implementation.
- [ ] Add and validate escaped-delimiter and malformed-comment cases.
- [ ] Fix production behavior only if a regression demonstrates a defect.
- [ ] Record focused/full Go, vet, and exact-head Go/CSS Fuzz CI results. CI failures or queue delays do not block Stage 568.

## Acceptance
- Escaped slash/star sequences remain part of an attribute identifier.
- Unterminated comments do not produce a valid selector.

## Status
PLANNED; IMPLEMENTATION IN PROGRESS.
