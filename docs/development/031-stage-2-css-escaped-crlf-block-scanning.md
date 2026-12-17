# Stage 2 — Escaped CRLF handling in stylesheet scanners

## Scope

Ensure stylesheet block scanning consumes complete CSS escapes, particularly escaped CRLF line continuations inside quoted strings.

## Findings and implementation

- The block scanners previously skipped only the byte immediately after a backslash. For a backslash-CRLF sequence, the CR was skipped but LF was then treated as an unescaped newline, incorrectly terminating quote state.
- Updated `findCSSBlockStart` and `findCSSBlockEnd` to use the shared `consumeCSSEscape` routine, matching the escape handling already used by declaration and comment scanners.
- Added `TestParseCSSPreservesEscapedCRLFInsideStrings` to verify a `}` inside a string continued across escaped CRLF does not terminate its containing rule, and the following rule remains parseable.
- Added `TestFindCSSBlockStartPreservesEscapedCRLFInHeaderString` to verify braces inside a continued quoted header are ignored while finding the actual block opener.
- Kept CSS tests consolidated in `css_test.go`.

## Changed files

- `css.go`
- `css_test.go`
- `docs/development/000-development-plan.md`
- `docs/roadmap.md`
- `docs/development/031-stage-2-css-escaped-crlf-block-scanning.md`

## Verification

Previous recovery increment `a664a88` passed `go test ./...` and `go vet ./...` on Ubuntu and Windows in Actions run `50092883774`; macOS remained queued. This increment's code/test commits are `9653a4c` and `f89d2b8`. Exact-commit Actions run `50093177733`: Ubuntu `go test ./...` and `go vet ./...` passed; Windows is still setting up Go, and macOS remains queued. Cross-platform verification is therefore pending. No local Go test execution is claimed; this increment is not verified until CI completes successfully.

## Compatibility boundary

This change aligns block scanning with the existing CSS escape consumer; it does not imply complete CSS Syntax conformance.
