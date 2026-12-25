# Stage 522 — Hexadecimal CSS escapes and optional-terminator boundaries

## Goal
Verify CSS hexadecimal escapes that decode to selector punctuation remain atomic through selector-list splitting and combinator tokenization, including the optional whitespace terminator.

## Scope
- Cover hexadecimal escapes for comma, parentheses, brackets, and combinator characters.
- Cover one-to-six-digit escapes and optional whitespace terminators without consuming the following identifier.
- Verify nested functional selector arguments and a following outer selector remain separated correctly.
- Keep all CSS regression tests in root `css_test.go`, beside the CSS implementation module tests.
- Change production code only when a focused regression demonstrates incorrect escape consumption.

## Progress
- [x] Reviewed recent simple-escape coverage from Stage 521.
- [x] Added hexadecimal escape coverage for comma, greater-than, parentheses, and brackets.
- [x] Added optional-terminator coverage proving escape whitespace is not treated as a descendant combinator.
- [x] Added nested `:is()` coverage proving escaped commas remain inside the outer selector branch.
- [x] No production-code defect was demonstrated; production code was left unchanged.
- [ ] Run focused/full Go tests and vet where available.
- [ ] Inspect exact-commit CI; queued/failed jobs do not block continued development.

## Status
IMPLEMENTED; VALIDATION PENDING.
