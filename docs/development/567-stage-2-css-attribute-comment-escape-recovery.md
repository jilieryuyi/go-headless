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
- [x] Added `TestCSSAttributeCommentEscapeAndMalformedRecovery` in root `css_test.go`.
- [x] Covered escaped slash/star sequences in attribute names and rejection of unterminated comments.
- [x] No additional production change indicated; current escape handling and tokenizer recovery satisfy the tested cases.
- [ ] Record focused/full Go, vet, and exact-head Go/CSS Fuzz CI results. CI failures or queue delays do not block Stage 568.

## Acceptance
- Escaped slash/star sequences remain part of an attribute identifier.
- Unterminated comments do not produce a valid selector.

## Status
IMPLEMENTED; VALIDATION PENDING.


## CI snapshot
- Go [50449446847](https://github.com/jilieryuyi/go-headless/actions/runs/50449446847): queued.
- CSS relative-selector Fuzz [50449446884](https://github.com/jilieryuyi/go-headless/actions/runs/50449446884): queued.
- Exact-head validation remains pending; CI delay does not block Stage 568.
