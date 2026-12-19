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
- [x] Added tests for comments joining unquoted language identifiers and comments around comma-separated ranges.
- [x] Added rejection tests for comment-only range members.
- [x] Verified quoted comment-like bytes remain literal and invalid rather than being stripped into a valid range.
- [x] Fixed the demonstrated defect by removing comments before language-range parsing with the quote/escape-aware shared helper.
- [ ] Run focused/full Go tests and vet; exact-commit CI lookup is pending.
- [ ] Inspect exact-commit Go and CSS Fuzz CI; failures/queue delays do not block Stage 532.

## Status
IMPLEMENTED; VALIDATION PENDING.
