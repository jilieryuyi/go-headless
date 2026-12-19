# Stage 543 — Escaped namespace URI payloads and quoted-comment preservation

## Goal
Exercise CSS escape decoding in namespace URI payloads when comment-like bytes and URL-token delimiters are adjacent, ensuring quoted and unquoted URI paths remain distinct.

## Scope
- Cover escaped punctuation in unquoted `url()` namespace payloads adjacent to comments.
- Cover comment-like bytes inside quoted namespace URI strings containing escapes; they must remain literal string data.
- Cover escaped closing-parenthesis characters inside URL payloads without ending the `url()` function early.
- Verify subsequent namespace-qualified selector matching and ensure malformed cases do not panic.
- Keep tests in root `css_test.go`; change production code only for a demonstrated regression.

## Progress
- [x] Inspected existing namespace URL escape and quoted URI comment coverage.
- [x] Added unquoted URL escape cases for slash and escaped closing parenthesis adjacent to comments.
- [x] Added quoted URI coverage proving comment-like bytes remain literal after escape decoding.
- [ ] Fix a production defect only if the new regression proves one.
- [x] Exact-head Go run [4675](https://github.com/jilieryuyi/go-headless/actions/runs/50445621236) failed only on the Stage 541 escape-terminator fixture; no Stage 543-specific failure was reported.
- [x] Exact-head CSS Fuzz run [778](https://github.com/jilieryuyi/go-headless/actions/runs/50445621187) was in progress at last check.
- [ ] Revalidate after the Stage 541 fixture correction; failures or queue delays do not block Stage 544.

## Acceptance
- Valid URI payloads decode to their expected namespace URI.
- Comment markers inside quoted strings remain literal.
- Escaped URL delimiters remain payload characters and do not terminate the function.
- Invalid input remains bounded and panic-free.

## Status
IMPLEMENTED; VALIDATION PENDING.
