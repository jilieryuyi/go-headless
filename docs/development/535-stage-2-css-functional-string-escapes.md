# Stage 535 — CSS string escapes and line continuations in functional selectors

## Goal
Verify quoted CSS strings inside functional pseudo-class arguments correctly decode escapes and LF/CRLF line continuations through selector parsing and runtime matching.

## Scope
- Cover LF and CRLF line continuations in quoted :lang() language ranges.
- Cover hexadecimal escapes that decode to language-range separators.
- Verify escaped comment delimiters and comment-like string contents remain literal data.
- Exercise both direct selector matching and stylesheet cascade application.
- Keep tests in root css_test.go; modify production code only for a demonstrated defect.

## Progress
- [x] Inspected tokenizeCSSSelector, decodeCSSString, parseCSSLanguageRanges, and existing attribute-string continuation tests.
- [ ] Add functional-string escape and continuation regression cases.
- [ ] Fix any demonstrated production defect, if present.
- [ ] Run focused/full Go tests and vet.
- [ ] Inspect exact-commit Go and CSS Fuzz CI; failures/queue delays do not block Stage 536.
- [ ] Archive outcomes and update roadmap.

## Status
PLANNED.
