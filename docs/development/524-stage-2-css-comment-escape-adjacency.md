# Stage 524 — Selector comment boundaries adjacent to CSS escapes

## Goal
Strengthen selector-tokenizer coverage where real CSS comments touch escaped slash/star characters, hexadecimal escape terminators, quoted attribute strings, and nested functional selector branches.

## Scope
- Verify escaped slash and star characters do not start or end comments.
- Verify actual comments adjacent to simple and hexadecimal escapes are removed without inserting whitespace or consuming the escaped identifier.
- Verify comment-like text inside quoted attribute values remains literal when escapes precede or follow it.
- Verify nested functional selector commas remain nested when comments and escapes are adjacent.
- Keep all CSS regression tests in root `css_test.go`, adjacent to existing selector-tokenizer tests.
- Modify `css.go` only if a focused test demonstrates a real behavior defect.

## Progress
- [x] Reviewed existing selector comment, string, escape, and nested-list tests.
- [x] Added adjacent escaped slash/star, actual comment, six-digit escape, and optional-terminator regression cases.
- [x] Added nested `:is()` coverage with escaped commas and comment-like quoted attribute content.
- [x] No production-code defect was demonstrated; production code was left unchanged.
- [x] Initial Go and CSS Fuzz runs on test commit `7018b9f` both exposed the same Go string-literal quoting error in the nested quoted-string fixture (`css_test.go:15310`).
- [x] Corrected the fixture quoting on `main` in commit `61e8972`; the corrected commit triggered Go run 4508 and CSS Fuzz run 741.
- [ ] Verify Go/Fuzz outcomes for corrected code; validation remains pending.

## Status
IMPLEMENTED; VALIDATION PENDING.
