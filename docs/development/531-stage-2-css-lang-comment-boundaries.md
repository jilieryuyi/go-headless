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
- [x] Added rejection tests for comment-only range members and quoted comment-like bytes.
- [x] Added end-to-end `parseSelectorList` coverage for unquoted comment removal and quoted-string preservation.
- [x] Fixed the demonstrated tokenizer defect: quote tracking now applies inside functional pseudo-class arguments, not only attribute selectors.
- [x] Made language-range parsing remove comments with the quote/escape-aware shared helper.
- [ ] Run focused/full Go tests and vet; exact-commit CI lookup for final test commit is pending.
- [ ] Inspect exact-commit Go and CSS Fuzz CI; failures/queue delays do not block Stage 532.

## Status
IMPLEMENTED; VALIDATION PENDING.
