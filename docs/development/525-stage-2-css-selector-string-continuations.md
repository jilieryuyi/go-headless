# Stage 525 — Escaped line continuations in selector tokenization

## Goal
Verify LF and CRLF string continuations remain inside quoted attribute-selector values during generic selector tokenization and top-level selector-list splitting.

## Scope
- Cover escaped LF and CRLF inside both single- and double-quoted attribute values.
- Include commas, brackets, and parentheses after the continuation to ensure they remain string data.
- Verify unescaped newlines remain invalid in quoted selector strings.
- Keep tests in root `css_test.go` beside selector tokenizer and selector-list tests.
- Change production code only if the focused cases expose a defect.

## Progress
- [x] Reviewed existing relative-selector and declaration-string continuation coverage.
- [ ] Add direct generic tokenizer and selector-list regression tests for LF/CRLF.
- [ ] Fix any demonstrated production defect, if present.
- [ ] Run focused/full Go tests and vet.
- [ ] Inspect exact-commit CI; do not let failures or queued jobs block Stage 526.
- [ ] Archive outcomes and update the roadmap.

## Status
PLANNED.
