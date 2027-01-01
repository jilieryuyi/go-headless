# Stage 189 — CSS declaration recovery with comments inside property names

## Goal

Make malformed-declaration recovery lookahead apply CSS comment-removal semantics throughout the property token, not only before its first character.

## Plan and progress

- [x] Audit `looksLikeCSSDeclaration` and identify comments inside/beside the property token as a missed recovery case.
- [x] Ignore complete comments anywhere before the declaration colon while preserving CSS comment-removal token joining.
- [x] Add positive and negative lookahead tests and an end-to-end splitter recovery test in root `css_test.go`.
- [x] Add deterministic fuzz seeds for comments embedded in and following property names.
- [ ] Run focused tests, `CGO_ENABLED=0 go test ./...`, and `CGO_ENABLED=0 go vet ./...`.
- [ ] Record exact-head Ubuntu/macOS/Windows CI and bounded CSS fuzz outcomes; continue development if CI is queued or fails.

## Implementation

- Reworked `looksLikeCSSDeclaration` to scan the property token while skipping complete comments anywhere before its colon.
- Comment removal does not synthesize whitespace: `back/**/ground` is recognized as `background`; comments after a property name are also ignored.
- Added direct positive/negative lookahead cases, end-to-end malformed-component recovery cases, and declaration-scanner fuzz seeds in root `css_test.go`.

## Verification

- Code commit: `042cd3391301f6db770fb38f4fdfbe29bcd5946c`.
- Test commit / exact code-test head: `089f4b7989d32162c843b5046c7189f489a179f7`.
- - Go CI [50268868282](https://github.com/jilieryuyi/go-headless/actions/runs/50268868282): Ubuntu and Windows running; macOS queued at last check.
- Bounded CSS Fuzz [50268868231](https://github.com/jilieryuyi/go-headless/actions/runs/50268868231): running at last check.
- Local test execution is unavailable in this GitHub-only editing session. Keep Go tests/vet and bounded CSS Fuzz open until exact-head Actions results are available.
