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
- [ ] Add a compact adjacent-comment/escape regression matrix.
- [ ] Fix any demonstrated production defect, if present.
- [ ] Run focused/full Go tests and vet where available.
- [ ] Inspect exact-commit Go and CSS Fuzz CI; failures or queue delays do not stop the next stage.
- [ ] Archive outcomes and update the roadmap.

## Status
PLANNED.
