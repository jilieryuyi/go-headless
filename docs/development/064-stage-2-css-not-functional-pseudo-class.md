# Stage 064 — CSS :not() functional pseudo-class

## Goal

Add negation matching for a single compound selector, with CSS-compatible specificity behavior for the supported selector subset.

## Implementation

- Parse a balanced functional pseudo-class argument.
- Support one compound argument containing tag, ID, class, attribute, and supported structural pseudo-classes.
- Reject empty arguments, selector lists, and combinators rather than partially interpreting them.
- Match an element only when it does not match the argument.
- Compute `:not()` specificity from its argument instead of adding pseudo-class specificity.

## Regression coverage

Added `TestCSSNotPseudoClass` to the shared `css_test.go`. It covers compound arguments, ID/class/attribute/structural matching, malformed and unsupported argument forms, and cascade specificity.

## Verification

The first Stage 063 CI run exposed an incorrect expected result in the `:nth-last-of-type(2n)` test fixture. The test was corrected to use the odd reverse-position formula where the second paragraph is expected. A new CI run for the corrected head is pending. Stages 060, 061, and 062 have completed successfully on all three operating systems.

## Follow-up

Consider adding `:is()` and `:where()` with selector-list parsing and their distinct specificity rules.
