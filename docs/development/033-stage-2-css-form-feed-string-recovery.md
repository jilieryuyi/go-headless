# Stage 2 — Form-feed string recovery

## Scope

Align malformed CSS string recovery with the CSS newline set by treating form feed (`\f`) like CR and LF in scanner state transitions.

## Findings and implementation

- `stripCSSComments`, `findCSSBlockStart`, and `findCSSBlockEnd` previously reset malformed quoted-string state on CR/LF only.
- Updated all three scanners to also reset on form feed, preventing an invalid string from hiding subsequent comments or stylesheet block delimiters.
- Added `TestParseCSSDeclarationsRecoversAfterUnterminatedStringAtFormFeed` and `TestParseCSSRecoversAfterUnterminatedFormFeedStrings`.
- All CSS regression tests remain in `css_test.go`.

## Changed files

- `css.go`
- `css_test.go`
- `docs/development/000-development-plan.md`
- `docs/roadmap.md`
- `docs/development/033-stage-2-css-form-feed-string-recovery.md`

## Verification

The preceding escaped-comment regression increment passed Ubuntu and Windows `go test ./...` and `go vet ./...` in Actions run `50093791104`; macOS remained queued. This form-feed fix and its tests are new and await their own CI run. No local Go test execution is claimed.

## Compatibility boundary

This is scanner recovery behavior for invalid strings; it does not claim full CSS Syntax conformance.
