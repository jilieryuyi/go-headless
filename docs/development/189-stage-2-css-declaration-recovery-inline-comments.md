# Stage 189 — CSS declaration recovery with comments inside property names

## Goal

Make malformed-declaration recovery lookahead apply CSS comment-removal semantics throughout the property token, not only before its first character.

## Plan and progress

- [x] Audit `looksLikeCSSDeclaration` and identify comments inside/beside the property token as a missed recovery case.
- [ ] Ignore complete comments anywhere before the declaration colon while preserving CSS comment-removal token joining.
- [ ] Add positive and negative lookahead tests and an end-to-end splitter recovery test in root `css_test.go`.
- [ ] Add deterministic fuzz seeds for comments embedded in and following property names.
- [ ] Run focused tests, `CGO_ENABLED=0 go test ./...`, and `CGO_ENABLED=0 go vet ./...`.
- [ ] Record exact-head Ubuntu/macOS/Windows CI and bounded CSS fuzz outcomes; continue development if CI is queued or fails.

## Implementation

Pending.

## Verification

Pending exact-head verification.
