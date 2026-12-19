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
- [x] Added LF and CRLF line-continuation cases inside quoted `:lang()` arguments.
- [x] Added hexadecimal escape coverage for a language-range hyphen.
- [x] Exercised direct selector matching and stylesheet computed-style application.
- [x] No production-code defect demonstrated; `decodeCSSString` and tokenizer behavior passed the new cases on Ubuntu.
- [x] Exact-commit Go run [4592](https://github.com/jilieryuyi/go-headless/actions/runs/50443604708): Ubuntu passed; Windows was running and macOS queued at last check.
- [x] Exact-commit CSS Fuzz run [760](https://github.com/jilieryuyi/go-headless/actions/runs/50443604767) was queued at last check.
- [ ] Complete cross-platform and Fuzz validation; failures/queue delays do not block Stage 536.

## Status
IMPLEMENTED; VALIDATION PENDING.
