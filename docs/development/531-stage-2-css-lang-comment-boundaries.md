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
- [x] Final Stage 531 Go run [4568](https://github.com/jilieryuyi/go-headless/actions/runs/50442982460) was queued at last check; CSS Fuzz run [756](https://github.com/jilieryuyi/go-headless/actions/runs/50442982484) was in progress.
- [ ] Complete cross-platform and Fuzz validation; run vet where available.
- [ ] Inspect exact-commit Go and CSS Fuzz CI; failures/queue delays do not block Stage 532.

## Status
IMPLEMENTED; VALIDATION PENDING.
