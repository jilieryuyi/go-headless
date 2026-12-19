# Stage 542 — Escaped @namespace at-rule and URL-function comment boundaries

## Goal
Verify comment removal preserves CSS tokenization when an escaped `@namespace` at-rule keyword or escaped/unescaped `url()` function identifier is adjacent to a comment.

## Scope
- Cover a hexadecimal escape in the `@namespace` keyword with its required whitespace terminator before a comment.
- Cover comments between the `url` function identifier and its opening parenthesis.
- Cover an escaped `url` function identifier followed by a comment.
- Verify namespace-qualified selectors bind to the decoded URI after parsing.
- Keep all CSS regressions in root `css_test.go`; modify production code only if a failing regression demonstrates a defect.

## Progress
- [x] Added escaped at-rule keyword coverage.
- [x] Added comment-separated `url()` function-name coverage.
- [x] Added escaped URL function identifier coverage.
- [x] Kept tests beside the CSS implementation in root `css_test.go`.
- [ ] Run focused/full Go tests and vet.
- [ ] Inspect exact-head Go and CSS Fuzz CI; failures or queue delays do not block Stage 543.

## Acceptance
- Each valid stylesheet produces exactly one CSS rule.
- Each rule's namespace-qualified selector matches an element with the expected namespace URI.
- No whitespace is synthesized or removed beyond CSS comment and escape-token semantics.

## Status
IMPLEMENTED; VALIDATION PENDING.
