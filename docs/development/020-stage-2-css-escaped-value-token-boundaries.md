# Stage 2 — CSS escaped value token boundaries

## Scope

Make declaration scanning consume complete CSS escapes rather than treating a backslash as escaping exactly one following byte.

## Implementation

- Added `consumeCSSEscape` to consume simple escapes, one-to-six-digit hexadecimal escapes, and the optional whitespace terminator.
- Treat escaped CRLF as one continuation sequence.
- Updated declaration-colon detection, declaration splitting, component-closer scanning, and comment normalization to skip complete escape sequences.
- Preserve the original escaped bytes when normalizing comments inside quoted strings.
- Keep declaration values in their original textual form; this increment improves token boundaries and does not implement CSS value computation or full token serialization.

## Tests and organization

- Added coverage for a quoted string containing an escaped CRLF followed by another declaration.
- Added coverage for hexadecimal escapes and semicolons inside quoted values.
- All CSS regression tests remain in `css_test.go`.

## Changed files

- `css.go`
- `css_test.go`
- `docs/development/000-development-plan.md`
- `docs/roadmap.md`
- `docs/development/020-stage-2-css-escaped-value-token-boundaries.md`

## Verification

- Code change: `880f8ea`; scanner preservation fix: `db13540`.
- Regression tests and fixture correction: `dde7c1d`, `b0e8382`, `28554e1`.
- CI run #90 for the exact code/test commit `28554e1`: Ubuntu test and vet passed; Windows test and vet passed; macOS was still queued at the latest check.
- This increment is not marked fully verified until macOS completes successfully.

## Next step

Check the latest cross-platform CI run, fix any failures, then continue with bounded CSS value-token validation. Full CSS Syntax tokenization remains out of scope.
