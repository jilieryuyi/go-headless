# Stage 531 — CSS comments in :lang() language ranges

## Goal
Ensure CSS comments are removed before parsing `:lang()` language ranges while comment-like text inside quoted language strings remains literal.

## Scope
- Cover comments inside unquoted language identifiers where removal joins identifier fragments.
- Cover comments around comma-separated language ranges without inventing or removing required separators.
- Preserve comment-like text inside quoted language strings.
- Reject empty language-range members created by comment-only branches.
- Keep tests in root `css_test.go`; change production code only for demonstrated defects.

## Progress
- [x] Inspected `parseCSSLanguageRanges`; it currently decodes raw branches without removing comments.
- [ ] Add language-range comment-boundary regression cases.
- [ ] Fix any demonstrated production defect, if present.
- [ ] Run focused/full Go tests and vet.
- [ ] Inspect exact-commit Go and CSS Fuzz CI; failures/queue delays do not block Stage 532.
- [ ] Archive outcomes and update roadmap.

## Status
PLANNED.
