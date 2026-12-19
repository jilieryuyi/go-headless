# Stage 517 — Reject unterminated comments in relative selector tokenization

## Goal

Ensure CSS selector tokenization rejects an unterminated comment instead of silently accepting the selector prefix that precedes it.

## Scope and decisions

- Add focused regression tests for relative selectors and nested functional selectors with unterminated comments.
- Preserve valid comments at selector boundaries and inside compound selectors.
- Fix tokenizer/parser behavior only where the regression test demonstrates acceptance of malformed input.
- Keep all CSS tests in root css_test.go beside css.go.
- CI failures or delays do not block Stage 518.

## Verification

- Run focused/full Go tests and vet when local execution is available.
- Track exact-head Go matrix and CSS selector fuzz workflow.

## Status

PLANNED.

- [ ] Add unterminated-comment rejection tests.
- [ ] Verify valid comments remain accepted.
- [ ] Fix tokenizer if malformed selector prefixes are currently accepted.
- [ ] Record exact-head CI outcomes.
