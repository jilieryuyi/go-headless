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

Implementation commit: `ea8ee87`. The GitHub Actions run was not yet discoverable when this record was created. No local Go test execution is claimed. Exact-commit CI must pass before this increment is considered verified.

## Compatibility boundary

This is bounded parser recovery, not a complete CSS Syntax tokenizer or full error-recovery implementation.
