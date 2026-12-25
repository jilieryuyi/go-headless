# Stage 2 — CSS property-name validation

## Scope

Tighten the bounded CSS declaration parser's property-name validation without introducing a full CSS Syntax tokenizer.

## Implementation

- Validate ordinary property names using CSS-like identifier start and name-character rules.
- Accept leading underscore and non-ASCII identifier characters, along with vendor-prefixed properties.
- Keep custom properties in the `--*` form, including their distinct name-sequence handling.
- Reject empty names, a lone hyphen, numeric-leading ordinary names, whitespace/punctuation, and invalid UTF-8.
- Reject invalid UTF-8 before iterating so arbitrary byte input cannot cause unsafe slicing.

## Tests and file organization

- Added regression coverage to the existing `css_test.go`; no extra test file was created.
- Covered accepted standard/vendor/custom names, underscore and non-ASCII names, malformed names, and invalid UTF-8.
- Existing `FuzzParseCSSNoPanic` remains in `css_test.go` and continues to exercise declaration parsing.

## Changed files

- `css.go`
- `css_test.go`
- `docs/development/000-development-plan.md`
- `docs/roadmap.md`
- `docs/development/015-stage-2-css-property-names.md`

## Verification

- The latest code and test commits are on `main`.
- GitHub Actions for the previous parser-fuzz commit was queued when inspected.
- The CI run for this increment has not yet been verified. No local Go test or vet result is claimed.

## Next step

Run the full CGO-disabled test and vet workflow. Then continue with a bounded declaration-tokenizer/recovery increment, keeping all CSS tests in `css_test.go`.
