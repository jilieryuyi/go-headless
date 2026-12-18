# Stage 190 — CSS declaration colon scanning with malformed delimiter rejection

## Goal

Ensure declaration-colon lookahead rejects crossed or unmatched closing delimiters before the top-level colon, while continuing to ignore colons inside strings, comments, escapes, and balanced component values.

## Plan and progress

- [x] Audit `findCSSDeclarationColon` and identify that mismatched closing delimiters are silently ignored during property-prefix scanning.
- [x] Reject unmatched or crossed closing delimiters before the declaration colon.
- [x] Add direct scanner regression cases for balanced nested values, comment/string/escape colons, and malformed closers in root `css_test.go`.
- [x] Add parser-level regressions proving malformed property prefixes do not swallow or invent declarations.
- [ ] Run focused tests, `CGO_ENABLED=0 go test ./...`, and `CGO_ENABLED=0 go vet ./...`.
- [ ] Record exact-head Ubuntu/macOS/Windows CI and bounded CSS fuzz outcomes; CI failures or queues do not stop subsequent stages.

## Implementation

- Updated `findCSSDeclarationColon` to reject unmatched and crossed closing delimiters before the top-level declaration colon.
- Kept balanced parentheses/brackets/braces, quoted strings, CSS comments, and escaped characters protected from colon detection.
- Added direct scanner tests, parser-level malformed-prefix recovery coverage, and deterministic Fuzz seeds in root `css_test.go`.

## Verification

- Scanner implementation commit: `c1696eabf5178ff9c2510a7c72a3e2203618f8a5`.
- Regression tests and fuzz-seed commit / exact code-test head: `a9edba860e131838c157fc8578bc72c41fcd0aa8`.
- GitHub Actions had not yet published an exact-head run at the time of this record.
- Local Go test/vet execution is unavailable in this GitHub-only editing session. Keep focused/full tests, vet, three-platform CI, and bounded CSS Fuzz open.
