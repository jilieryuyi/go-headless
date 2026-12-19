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

IMPLEMENTED; VALIDATION PENDING.

- [x] Add unterminated-comment rejection tests for direct and nested selector tokenization.
- [x] Verify leading, inter-combinator, trailing, and adjacent compound comments remain accepted.
- [x] Confirmed the tokenizer silently accepted an unterminated comment after a valid prefix; changed that branch to return a parse failure.
- [x] Keep all CSS tests in root css_test.go beside css.go.
- [ ] Run focused/full Go tests and vet where available.
- [x] First CI attempt for implementation commit `f7666c72aa83f24f570f406d95b5804e31be8223` exposed a test-only compile error: an unused local in the valid-comment loop (`css_test.go`). Fixed the binding in `dfb3976ea915245932aac5be4e00dcb3e01f7f51`.
- [ ] Record exact-head Go and CSS Fuzz outcomes for the corrected test commit `dfb3976ea915245932aac5be4e00dcb3e01f7f51`.
