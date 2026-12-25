# Stage 063 — CSS nth-of-type positional formulas

## Goal

Extend structural selectors to count only siblings with the same element type.

## Implementation

- Add `:nth-of-type()` and `:nth-last-of-type()`.
- Reuse the validated An+B formula parser and matcher from Stage 062.
- Count only element siblings whose tag name matches the current element, case-insensitively.
- Preserve reverse indexing for `:nth-last-of-type()`.

## Regression coverage

Added `TestCSSNthOfTypePseudoClasses` to the shared `css_test.go`. The fixture interleaves paragraphs with other element types and checks odd positions, fixed positions, reverse positions, and computed-style application.

## Verification

GitHub Actions validation for this stage is pending. Stage 062 currently has Ubuntu and Windows running/completed status to be refreshed; macOS is queued. Stages 060 and 061 also still have queued macOS jobs and are not marked fully accepted.

## Follow-up

After CI passes, consider the functional `:not()` pseudo-class and selector-list argument parsing.
