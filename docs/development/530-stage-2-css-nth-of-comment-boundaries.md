# Stage 530 — CSS comments around the An+B `of` clause

## Goal
Ensure comments are removed at the CSS token level before splitting `:nth-child()` / `:nth-last-child()` An+B formulas from their optional `of` selector list.

## Scope
- Verify comments between the formula and whitespace-delimited `of` keyword are removed without inserting whitespace.
- Verify comments inside selector compounds in the `of` list are removed.
- Verify comment-like text inside quoted attribute values is preserved.
- Verify comments without required token-separating whitespace do not accidentally create a standalone `of` keyword.
- Keep tests in root `css_test.go`; fix production code only if a test demonstrates a standards-consistent defect.

## Progress
- [x] Inspected `splitCSSNthOfArgument` and `normalizeCSSNthArgument`; the scanner currently sees raw comments.
- [ ] Add An+B / `of` comment-boundary regression cases.
- [ ] Fix any demonstrated production defect, if present.
- [ ] Run focused/full Go tests and vet.
- [ ] Inspect exact-commit Go and CSS Fuzz CI; failures/queue delays do not block Stage 531.
- [ ] Archive outcomes and update roadmap.

## Status
PLANNED.
