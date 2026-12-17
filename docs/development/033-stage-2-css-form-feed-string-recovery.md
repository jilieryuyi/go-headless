# Stage 2 — Form-feed string recovery

## Scope

Align malformed CSS string recovery with the CSS newline set by treating form feed (`\f`) like CR and LF in scanner state transitions.

## Findings and implementation

- `stripCSSComments`, `findCSSBlockStart`, and `findCSSBlockEnd` previously reset malformed quoted-string state on CR/LF only. The declaration splitter also needed the same recovery boundary.
- Updated all three scanners to also reset on form feed, preventing an invalid string from hiding subsequent comments or stylesheet block delimiters.
- Updated `splitCSS` to split malformed declarations at form feed just as it does for CR/LF, allowing later declarations in the same rule to recover.
- Added `TestParseCSSDeclarationsRecoversAfterUnterminatedStringAtFormFeed` and `TestParseCSSRecoversAfterUnterminatedFormFeedStrings`; the latter verifies both recovery of a later declaration and parsing of the following rule.
- All CSS regression tests remain in `css_test.go`.

## Changed files

- `css.go`
- `css_test.go`
- `docs/development/000-development-plan.md`
- `docs/roadmap.md`
- `docs/development/033-stage-2-css-form-feed-string-recovery.md`

## Verification

The preceding escaped-comment regression increment passed Ubuntu and Windows `go test ./...` and `go vet ./...` in Actions run `50093791104`; macOS remained queued. The first CI run `50094045156` caught two incomplete recovery paths: declaration splitting did not treat form feed as a boundary, and the initial stylesheet fixture did not contain a valid declaration after the malformed string. Updated `splitCSS` and strengthened the fixture in commit `f31d412`. Exact-commit Actions run `50094240356` for `f31d412` is active: Ubuntu `go test ./...` and `go vet ./...` passed; Windows is setting up Go and macOS is queued. Cross-platform verification remains pending. No local Go test execution is claimed.

## Compatibility boundary

This is scanner recovery behavior for invalid strings; it does not claim full CSS Syntax conformance.
