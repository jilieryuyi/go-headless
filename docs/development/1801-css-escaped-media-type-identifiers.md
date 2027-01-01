# Stage 1801 — Escaped CSS media-type identifiers

## Goal

Treat a media type as a CSS identifier rather than comparing its raw escaped source spelling with the supported media-type keywords.

## Implementation

- Decode the media-type token with the existing `decodeCSSIdentifier` implementation.
- Normalize the decoded identifier to lowercase before checking the supported media types and deprecated aliases.
- Keep malformed escapes invalid; unknown decoded media types continue to fail closed.
- Extend the existing media-query regression table in `page_pipeline_test.go`; no new test file.

## Progress

- [x] Decode valid CSS escapes in media-type identifiers.
- [x] Normalize decoded media types before matching.
- [x] Cover escaped `screen`, `print`, `all`, an escaped unknown type, and a malformed trailing escape.
- [x] User reported `go test ./... -count=1 -v -timeout 300s` passed after this stage's implementation.
- [x] Work committed directly to `main`; CI ignored.

## Verification

Run locally when convenient:

```powershell
go test . -run '^TestStylesheetMediaAppliesHandlesOnlyAndNotModifiers$' -count=50 -v -timeout 180s
go test ./... -count=1 -v -timeout 300s
```

User-reported validation: `go test ./... -count=1 -v -timeout 300s` — all tests passed (2026-12-23).
