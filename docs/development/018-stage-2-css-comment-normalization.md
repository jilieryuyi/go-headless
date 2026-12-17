# Stage 2 — CSS declaration comment normalization

## Scope

Normalize CSS comments before parsing declaration separators and property names.

## Implementation

- `parseCSSDeclarations` now calls the shared comment stripper before splitting declarations and locating colons.
- Comments are replaced with whitespace, preventing adjacent tokens from being merged.
- Comment-like sequences inside quoted strings remain unchanged.
- An unterminated comment consumes the rest of the declaration source; declarations inside it are not parsed.
- This remains a bounded tokenizer improvement, not full CSS Syntax conformance.

## Tests and organization

- Updated the existing comment-boundary expectation in `css_test.go` to assert comment removal.
- Added tests for comments inside property names and before colons.
- Added a test proving comment markers inside strings are preserved.
- Added a test proving unterminated comments hide subsequent declarations.
- All CSS tests remain in `css_test.go`.

## Verification

- Code commit: `0d72302`.
- Test commit: `d73538c`.
- CI for the exact code/test commit must complete before marking this increment verified.
- No local test or vet result is claimed.

## Next step

Continue with escaped identifier/token boundaries and malformed comment edge cases, then rerun the cross-platform CI matrix.
