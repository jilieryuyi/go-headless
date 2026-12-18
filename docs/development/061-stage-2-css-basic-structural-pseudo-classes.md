# Stage 061 — Basic CSS structural pseudo-classes

## Goal

Add a focused set of structural pseudo-classes to the existing selector subset without introducing a general pseudo-class parser.

## Implementation

- Support `:root`, `:empty`, `:first-child`, `:last-child`, and `:only-child`.
- Support the corresponding `*-of-type` first, last, and only variants.
- Count supported pseudo-classes in the class/attribute specificity tier.
- Keep matching bounded to element siblings and the current DOM tree.

## Regression coverage

Added `TestCSSStructuralPseudoClasses` in `css_test.go`, covering root, empty, child positions, of-type positions, invalid pseudo-class names, and computed-style application.

## Verification

Exact-head GitHub Actions validation is pending. Stage 059 and Stage 060 macOS jobs were still queued at the last check; do not mark those stages accepted until their full platform matrices complete.

## Follow-up

Consider `:nth-child()` only after the basic structural pseudo-class behavior is validated.
