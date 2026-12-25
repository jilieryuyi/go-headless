# Stage 521 — Escaped structural delimiters and malformed nested selector recovery

## Goal
Extend CSS selector parser regression coverage for escaped structural characters and malformed nested blocks, ensuring escaped punctuation remains part of identifiers and malformed branches do not corrupt following selector-list branches.

## Scope
- Cover escaped opening/closing parentheses and brackets, escaped combinators, and escaped braces/commas in selector identifiers.
- Exercise nested functional selector lists containing escaped delimiters alongside a following valid outer selector.
- Verify crossed/mismatched delimiters are rejected by selector tokenization/function parsing without consuming a later outer branch.
- Keep all CSS regression tests in root `css_test.go`, adjacent to existing CSS selector tests.
- Change `css.go` only when a focused regression demonstrates a production defect.
- Run focused/full Go tests and vet when available; inspect exact-commit CI independently.

## Progress
- [x] Inspected Stage 520 implementation and current parser/tokenizer behavior.
- [x] Added a regression matrix for escaped comma, parentheses, brackets, braces, and combinators in identifiers.
- [x] Added crossed/mismatched nested-delimiter rejection cases.
- [x] Added tokenization coverage proving an escaped combinator stays in the identifier while a real combinator remains structural.
- [x] Kept all CSS tests in root `css_test.go` beside the CSS module tests.
- [x] No production-code defect was demonstrated; production code was left unchanged.
- [x] Inspected CI failure on run 50441386431: Go compilation stopped at a malformed escaped-comma fuzz seed (`css_test.go:3612`); corrected the seed on main.
- [x] A subsequent CI attempt exposed a pre-existing malformed, redundant selector fixture at `css_test.go:4090`; removed the malformed redundant initializer and restored the remaining selector construction as a short declaration (`:=`).
- [ ] Re-run focused/full Go tests and vet on the corrected HEAD; validation remains pending.
- [ ] Inspect exact-commit CI; failures or queued jobs do not stop subsequent stages.

## Status
IMPLEMENTED; VALIDATION PENDING.
