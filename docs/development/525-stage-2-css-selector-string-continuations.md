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
- [x] Added LF and CRLF coverage for both single- and double-quoted attribute values.
- [x] Verified commas, brackets, and parentheses after continuations remain quoted data through list splitting and tokenization.
- [x] Added rejection cases for unescaped LF and CRLF inside quoted selectors.
- [x] No production-code defect was demonstrated; production code was left unchanged.
- [x] The first Go run 4511 inherited the Stage 524 incorrect expectation and failed there before evaluating the new cases.
- [x] Latest combined Go run 4519 includes Stage 525; Ubuntu has passed so far, Windows is running and macOS is queued. CSS Fuzz run 745 is running.
- [ ] Complete cross-platform and Fuzz validation.

## Status
IMPLEMENTED; VALIDATION PENDING.
