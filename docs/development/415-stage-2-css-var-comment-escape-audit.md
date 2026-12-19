# Stage 415 — CSS var() comment-removal and escape regression audit

## Goal

Harden the new comment-removal path with tests proving that comment-like text inside strings and escaped characters is preserved, while genuine comments are removed. Correct the escaped-identifier fixture added in Stage 414 so it exercises one CSS hexadecimal escape rather than a doubled backslash.

## Planned changes

- Correct Stage 414's raw-string fixture to use a single CSS escape introducer.
- Test comment-like text inside quoted fallback strings remains literal and does not become a dependency.
- Test escaped slash sequences are not mistaken for comment openers.
- Test genuine comments around nested fallback functions are removed without changing dependency extraction.
- Keep tests in root `css_test.go`; modify implementation only if a regression exposes a defect.

## Progress

- [x] Audit found Stage 414's escaped-name fixture contained two literal backslashes, so it did not accurately test a CSS hex escape.
- [ ] Correct the fixture and add lexical-preservation regressions.
- [ ] Record final Go CI and CSS fuzz status independently. CI does not block Stage 416.

## Status

PLANNED.
