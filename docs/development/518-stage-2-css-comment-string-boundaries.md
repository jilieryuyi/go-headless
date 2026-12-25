# Stage 518 — Comment markers inside selector strings and nested blocks

## Goal

Lock down selector tokenizer behavior when comment-like bytes occur in quoted attribute values, escaped identifiers, and nested functional blocks.

## Scope

- Verify comment openers inside quoted attribute values are preserved as literal data.
- Verify escaped slash/star sequences are not mistaken for comment delimiters.
- Verify real comments are consumed inside nested functional blocks without splitting the surrounding selector token.
- Verify comment removal does not invent whitespace or merge/split tokens incorrectly.
- Keep regression tests in root css_test.go beside css.go.
- Change production code only if a failing regression proves a tokenizer defect.
- CI failures or delays do not block Stage 519.

## Verification

- Run focused/full Go tests and vet where available.
- Track exact-head Go matrix and CSS selector fuzz workflow.

## Status

IMPLEMENTED; VALIDATION PENDING.

- [x] Add quoted attribute-string cases containing `/*` and `*/`.
- [x] Add escaped identifier delimiter case (`\\2f\\2a`).
- [x] Add nested functional block and comment-adjacency cases, verifying comments are removed without inserting whitespace.
- [x] Existing tokenizer behavior passed code inspection; no production change was justified.
- [x] Triggered exact-head Go [50440927941](https://github.com/jilieryuyi/go-headless/actions/runs/50440927941) and CSS Fuzz [50440928026](https://github.com/jilieryuyi/go-headless/actions/runs/50440928026) for test commit `853a046929d0d09268e7babb13dd23f4f38ea453`; both queued at last check.
