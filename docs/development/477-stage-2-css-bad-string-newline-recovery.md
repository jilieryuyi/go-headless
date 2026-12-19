# Stage 477 — Resume var() scanning after CSS bad-string newlines

## Goal

Align top-level var() token discovery and substitution with CSS string-token behavior: an unescaped newline ends a bad-string token, so scanning must resume after the newline instead of treating the rest of the value as quoted text.

## Planned changes

- Audit quoted-string loops in dependency discovery, function detection, and runtime substitution.
- Add regression cases where an unescaped LF/CR/form-feed ends a bad string before a valid var() reference.
- Verify escaped newline continuations remain part of the string and do not expose var()-looking text.
- Keep tests in root `css_test.go`; modify implementation only where the regression demonstrates incorrect token-boundary handling.
- Record test-head CI; CI does not block Stage 478.

## Progress

- [ ] Audit top-level quote scanners for CSS bad-string newline behavior.
- [ ] Add LF/CR/form-feed and escaped-newline regression tests in root `css_test.go`.
- [ ] Fix dependency discovery, function detection, and substitution to resume after bad strings.
- [ ] Record exact test-head CI and update roadmap.

## Status

PLANNED.
