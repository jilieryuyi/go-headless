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
- [x] Added regression tests for comments between An+B and `of`, comments around `of`, and comments joining filter compounds.
- [x] Verified comment-like text inside quoted attribute values remains literal.
- [x] Verified `2n/**/of` is not incorrectly treated as a whitespace-delimited `of` keyword.
- [x] Fixed the demonstrated defect by removing CSS comments before splitting the An+B argument; the shared helper preserves quoted strings and escaped delimiters.
- [x] Exact test/fix commit triggered Go run [4548](https://github.com/jilieryuyi/go-headless/actions/runs/50442584350): Ubuntu and Windows passed; macOS was queued at last check.
- [x] CSS Fuzz run [750](https://github.com/jilieryuyi/go-headless/actions/runs/50442584365) was in progress at last check.
- [ ] Complete macOS and Fuzz validation; run vet where available.

## Status
IMPLEMENTED; VALIDATION PENDING.
