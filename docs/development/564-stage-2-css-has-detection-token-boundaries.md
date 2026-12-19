# Stage 564 — `:has()` detection token boundaries

## Goal
Ensure nested-`:has()` detection recognizes actual pseudo-class tokens rather than text that merely resembles one inside attribute strings or escaped identifiers.

## Scope
- Quoted attribute values containing `:has(` are ordinary string content.
- Escaped identifier punctuation resembling a `:has()` token is not a pseudo-class.
- Confirm the resulting relative selectors remain parseable and matchable.
- Keep CSS tests in root `css_test.go`; production changes require a demonstrated defect.

## Progress
- [x] Reviewed `containsCSSHasPseudo` handling of escapes, comments, and attribute-value strings.
- [x] Archived this plan before implementation.
- [ ] Add and validate token-boundary regression cases.
- [ ] Fix production behavior only if a regression demonstrates a defect.
- [ ] Record focused/full Go, vet, and exact-head Go/CSS Fuzz CI results. CI failures or queue delays do not block Stage 565.

## Acceptance
- Attribute string content resembling `:has()` does not invalidate an outer `:has()`.
- Escaped identifier content resembling `:has()` does not invalidate an outer `:has()`.
- Both selectors still match their intended elements.

## Status
PLANNED; IMPLEMENTATION IN PROGRESS.
