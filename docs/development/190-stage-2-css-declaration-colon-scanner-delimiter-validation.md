# Stage 190 — CSS declaration colon scanning with malformed delimiter rejection

## Goal

Ensure declaration-colon lookahead rejects crossed or unmatched closing delimiters before the top-level colon, while continuing to ignore colons inside strings, comments, escapes, and balanced component values.

## Plan and progress

- [x] Audit `findCSSDeclarationColon` and identify that mismatched closing delimiters are silently ignored during property-prefix scanning.
- [ ] Reject unmatched or crossed closing delimiters before the declaration colon.
- [ ] Add direct scanner regression cases for balanced nested values, comment/string/escape colons, and malformed closers in root `css_test.go`.
- [ ] Add parser-level regressions proving malformed property prefixes do not swallow or invent declarations.
- [ ] Run focused tests, `CGO_ENABLED=0 go test ./...`, and `CGO_ENABLED=0 go vet ./...`.
- [ ] Record exact-head Ubuntu/macOS/Windows CI and bounded CSS fuzz outcomes; CI failures or queues do not stop subsequent stages.

## Implementation

Pending.

## Verification

Pending exact-head verification.
