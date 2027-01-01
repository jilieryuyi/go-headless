# Stage 517 — Preserve EOF comment semantics in selector tokenization

## Goal

Ensure selector tokenization follows CSS comment consumption semantics: a comment that reaches EOF consumes the remainder of the input without invalidating an otherwise complete selector prefix. Unclosed functional blocks must still be rejected.

## Scope and decisions

- Add focused regression tests for EOF comments in direct and relative selectors.
- Preserve valid comments at selector boundaries and inside compound selectors.
- Distinguish an EOF-terminated comment from an unclosed selector function/block.
- Do not change the established CSS comment behavior without a demonstrated specification defect.
- Keep all CSS tests in root css_test.go beside css.go.
- CI failures or delays do not block Stage 518.

## Verification

- Run focused/full Go tests and vet when local execution is available.
- Track exact-head Go matrix and CSS selector fuzz workflow.

## Status

IMPLEMENTED; VALIDATION PENDING.

- [x] Add EOF comment tests for simple and relative selectors.
- [x] Verify valid leading, inter-combinator, trailing, and adjacent-compound comments.
- [x] Verify unclosed functional blocks remain rejected.
- [x] Reverted the incorrect tokenizer rejection change; retained EOF comment consumption semantics.
- [x] Triggered exact-head Go [50440763241](https://github.com/jilieryuyi/go-headless/actions/runs/50440763241) and CSS Fuzz [50440763137](https://github.com/jilieryuyi/go-headless/actions/runs/50440763137) for test commit `7eef377f8b2361c6096a8821acdd2dbf51f65549`; Ubuntu passed, Windows in progress, macOS queued, and CSS Fuzz in progress at last check.
