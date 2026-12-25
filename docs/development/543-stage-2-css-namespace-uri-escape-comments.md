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
- [x] Exact-head Go run [4698](https://github.com/jilieryuyi/go-headless/actions/runs/50445825867) was queued at last check after the Stage 541 fixture correction.
- [x] Exact-head CSS Fuzz run [782](https://github.com/jilieryuyi/go-headless/actions/runs/50445825889) was queued at last check.
- [ ] Complete cross-platform and Fuzz validation; failures or queue delays do not block Stage 544.

## Acceptance
- Valid URI payloads decode to their expected namespace URI.
- Comment markers inside quoted strings remain literal.
- Escaped URL delimiters remain payload characters and do not terminate the function.
- Invalid input remains bounded and panic-free.

- [x] Exact-head Go run [4733](https://github.com/jilieryuyi/go-headless/actions/runs/50446206126) was queued on Ubuntu, Windows, and macOS at last check.
- [x] Exact-head CSS Fuzz run [786](https://github.com/jilieryuyi/go-headless/actions/runs/50446206154) was in progress at last check.
- [ ] Complete cross-platform and Fuzz validation; failures/queue delays do not block the next stage.

## Status
IMPLEMENTED; VALIDATION PENDING.


## Latest exact-head CI
- Go run [4775](https://github.com/jilieryuyi/go-headless/actions/runs/50446746999): Ubuntu and Windows were running; macOS was queued at last check.
- CSS Fuzz run [795](https://github.com/jilieryuyi/go-headless/actions/runs/50446747010) was running at last check.
- Continue subsequent stages regardless of queue or failure.
