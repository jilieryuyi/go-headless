# Stage 062 — CSS nth-child positional formulas

## Goal

Extend the supported structural selector subset with positional An+B matching, including reverse indexing.

## Implementation

- Add `:nth-child()` and `:nth-last-child()`.
- Accept positive/negative integer positions, `odd`, `even`, and An+B expressions.
- Normalize optional whitespace in formula arguments.
- Keep pseudo-class argument groups intact during selector tokenization.
- Reject incomplete or malformed formulas rather than matching them accidentally.

## Regression coverage

Added `TestCSSNthChildPseudoClasses` to `css_test.go`. It covers odd/even, spaced An+B, negative coefficients, fixed positions, reverse positions, malformed expressions, and computed-style application.

## Verification

GitHub Actions validation for the current exact head is pending. Stage 061's latest run had Ubuntu and Windows passing while macOS remained queued; Stage 060 macOS was also still queued at the last check. These stages remain unaccepted until their required matrix completes.

## Follow-up

Consider `:nth-of-type()` and `:nth-last-of-type()` as the next focused selector extension after this stage passes CI.
