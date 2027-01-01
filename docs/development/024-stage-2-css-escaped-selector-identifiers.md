# Stage 2 — CSS escaped selector identifiers

## Scope

Support CSS escapes in the currently implemented tag, ID, and class selector subset.

## Implementation

- Tokenize selector whitespace and combinators without splitting escaped characters.
- Consume complete simple and hexadecimal escapes, including optional whitespace terminators.
- Decode escaped tag, ID, and class names before matching.
- Keep unsupported attribute and pseudo selectors rejected.
- Preserve descendant, child, adjacent-sibling, and general-sibling behavior.

## Tests and organization

- Added escaped punctuation, escaped whitespace, hexadecimal escape, and malformed escape cases to `css_test.go`.
- CSS regression tests remain consolidated in that file.

## Changed files

- `css.go`
- `css_test.go`
- `docs/development/000-development-plan.md`
- `docs/roadmap.md`
- `docs/development/024-stage-2-css-escaped-selector-identifiers.md`

## Verification

GitHub Actions is the execution source for cross-platform Go tests and vet. No local test execution is claimed.

## Limitations

This is not a complete Selectors tokenizer. Attribute selectors, pseudo selectors, namespaces, selector nesting, and full CSS Syntax behavior remain unsupported.
