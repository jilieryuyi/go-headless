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

The first implementation commit `ea8ee87` reset quote state in the block scanners but CI run `50092524182` showed both regression tests still failing: `stripCSSComments` retained the unterminated quote and hid subsequent delimiters before block scanning. Commit `b454905` fixes the preprocessing scanner to terminate malformed strings at unescaped CR/LF as well. Exact-commit CI for `b454905` is pending. No local Go test execution is claimed; this increment is not verified until CI passes.

## Compatibility boundary

This is bounded parser recovery, not a complete CSS Syntax tokenizer or full error-recovery implementation.
