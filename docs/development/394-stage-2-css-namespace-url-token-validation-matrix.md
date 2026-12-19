# Stage 394 — CSS namespace URL-token validation matrix

## Goal

Harden regression coverage for the unquoted URL-token path used by CSS `@namespace`, especially escaped delimiters versus raw forbidden characters.

## Planned changes

- Add valid escaped-whitespace and escaped-delimiter cases for unquoted namespace URL tokens.
- Reject raw internal whitespace, quotes, parentheses, control characters, and malformed escapes.
- Keep parser regression tests beside the CSS implementation in root `css_test.go`.
- Preserve deterministic namespace fuzzing and record Stage 393 CI status without waiting for it.

## Progress

- [x] Inspect `decodeCSSURLToken` and `parseCSSNamespaceAtRule` validation boundaries.
- [ ] Add focused valid/invalid URL-token regression cases in `css_test.go`.
- [ ] Run focused namespace tests, `CGO_ENABLED=0 go test ./...`, and `CGO_ENABLED=0 go vet ./...` where execution is available.
- [ ] Record exact-head Linux/macOS/Windows CI and namespace fuzz results; queued/failed CI does not block the next increment.

## Status

PLAN RECORDED; IMPLEMENTATION IN PROGRESS.
