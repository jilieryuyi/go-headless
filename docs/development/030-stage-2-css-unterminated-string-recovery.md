# Stage 2 — Stylesheet recovery after unterminated strings

## Scope

Harden the CSS stylesheet block scanner when malformed quoted strings contain unescaped newlines. A malformed string must not hide subsequent block delimiters or valid rules.

## Findings and implementation

- Added `TestParseCSSRecoversAfterUnterminatedHeaderString` to ensure an invalid quoted selector header does not consume a following valid rule.
- Added `TestParseCSSRecoversAfterUnterminatedStringInRuleBody` to ensure a newline-terminated invalid string does not hide the rule's closing brace or later rules.
- Updated both `findCSSBlockStart` and `findCSSBlockEnd` to reset quote state at an unescaped CR/LF. Escaped bytes continue to be skipped by the existing escape handling.
- Kept all CSS parser tests in `css_test.go`.

## Changed files

- `css.go`
- `css_test.go`
- `docs/development/000-development-plan.md`
- `docs/roadmap.md`
- `docs/development/030-stage-2-css-unterminated-string-recovery.md`

## Verification

The first implementation `ea8ee87` reset quote state in the header scanner, but CI run `50092524182` showed both regressions still failing because `stripCSSComments` retained malformed quote state. Commit `b454905` reset that preprocessing state; the next run `50092680688` still failed because `findCSSBlockEnd` also needed newline recovery. Commit `6c1061d` fixed the body block scanner, and `a664a88` refined the malformed-header fixture so it models a discarded invalid rule followed by a valid rule. Exact-commit CI run `50092883774` is queued. No local Go test execution is claimed; this increment is not verified until the exact commit passes.

## Compatibility boundary

This is bounded parser recovery, not a complete CSS Syntax tokenizer or full error-recovery implementation.
