# Stage 394 — CSS namespace URL-token validation matrix

## Goal

Harden regression coverage for the unquoted URL-token path used by CSS `@namespace`, especially escaped delimiters versus raw forbidden characters.

## Planned changes

- Add valid escaped-whitespace and escaped-delimiter cases for unquoted namespace URL tokens.
- Reject raw internal whitespace, quotes, parentheses, and control characters.
- Keep parser regression tests beside the CSS implementation in root `css_test.go`.
- Preserve deterministic namespace fuzzing and record Stage 393 CI status without waiting for it.

## Progress

- [x] Inspect `decodeCSSURLToken` and `parseCSSNamespaceAtRule` validation boundaries.
- [x] Add focused valid/invalid URL-token regression cases in `css_test.go` (escaped whitespace/parentheses accepted; raw whitespace, quotes, parentheses, and control bytes rejected).
- [ ] Run focused namespace tests, `CGO_ENABLED=0 go test ./...`, and `CGO_ENABLED=0 go vet ./...`; exact-head Go CI run [50417333237](https://github.com/jilieryuyi/go-headless/actions/runs/50417333237) is queued.
- [x] Record the prior namespace fuzz result: Stage 393 fuzz run [50416967310](https://github.com/jilieryuyi/go-headless/actions/runs/50416967310) completed successfully.
- [ ] Record exact-head Linux/macOS/Windows CI; Stage 394 Go run [50417333237](https://github.com/jilieryuyi/go-headless/actions/runs/50417333237) is queued. CI does not block Stage 395.

## Status

TESTS IMPLEMENTED; VALIDATION PENDING.
