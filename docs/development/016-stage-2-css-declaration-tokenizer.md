# Stage 2 — CSS declaration delimiter scanning

## Scope

Improve the bounded declaration scanner so top-level separators are not confused with characters inside CSS component values.

## Implementation

- Replace the first-colon lookup with a scanner that ignores colons inside quoted strings, comments, parentheses, brackets, and braces.
- Extend declaration splitting to respect escaped delimiters and nested parentheses, brackets, and braces.
- Ignore semicolons and colons inside CSS comments while retaining the original value text.
- Keep the implementation deliberately bounded; this is not a complete CSS Syntax tokenizer and does not decode escaped identifiers or normalize comments.

## Tests and file organization

- Added regression tests to `css_test.go`, keeping all CSS module tests together.
- Cover quoted semicolons/colons, data URLs, brace/bracket component values, escaped semicolons, and comment-contained delimiters.
- Existing parser fuzz target remains colocated in `css_test.go`.

## Changed files

- `css.go`
- `css_test.go`
- `docs/development/000-development-plan.md`
- `docs/roadmap.md`
- `docs/development/016-stage-2-css-declaration-tokenizer.md`

## Verification

- Changes have been committed to `main`.
- CI for the latest code/test commit has not yet been verified; no local Go test result is claimed.

## Next step

Improve malformed declaration recovery and comment handling, add focused tests in `css_test.go`, then verify CGO-disabled tests and vet on Linux, macOS, and Windows.
