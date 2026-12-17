# Stage 2 — Escaped comment delimiters and quoted-string scanning

## Scope

Verify that escaped quotes and escaped comment delimiters do not cause the CSS comment preprocessor to enter or leave string/comment state incorrectly.

## Changes

- Added `TestParseCSSDeclarationsKeepsCommentMarkersAfterEscapedQuote`: an escaped quote inside a quoted value must not end the string, and the `/* ... */` text following it must remain literal content.
- Added `TestParseCSSDeclarationsKeepsEscapedCommentDelimiters`: escaped slash/star characters in a custom property value must not be interpreted as a comment opener.
- Kept all CSS parser tests in `css_test.go`; production behavior is unchanged because the shared escape consumer already handles these sequences.

## Changed files

- `css_test.go`
- `docs/development/000-development-plan.md`
- `docs/roadmap.md`
- `docs/development/032-stage-2-css-escaped-comment-delimiters.md`

## Verification

Previous escaped-CRLF increment `f89d2b8` passed `go test ./...` and `go vet ./...` on Ubuntu and Windows in Actions run `50093177733`; macOS remained queued. The current regression-test commit is `fad98eb`; exact-commit CI has not yet been returned. No local Go test execution is claimed. This increment remains pending CI verification.

## Compatibility boundary

This increment adds regression coverage for comment/string state handling and does not expand the supported CSS property/value grammar.
