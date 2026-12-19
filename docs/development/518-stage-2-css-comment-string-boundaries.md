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

PLANNED.

- [ ] Add quoted-string and escaped-delimiter tokenizer tests.
- [ ] Add nested function and comment adjacency cases.
- [ ] Fix production code only if demonstrated necessary.
- [ ] Record exact-head CI outcomes.
