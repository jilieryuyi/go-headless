# Stage 1802 — Escaped CSS media-query modifiers

## Goal

Recognize valid CSS escapes in the leading `not` and `only` media-query modifiers. These keywords are CSS identifiers and must be interpreted after CSS escape decoding, just like media-type identifiers.

## Implementation

- Add a small helper that decodes the first identifier token and returns the remaining query text.
- Use the decoded token for top-level `not` and `only` modifier recognition.
- Preserve existing rejection of repeated/nested modifiers, feature-only `only`, malformed escapes, and unknown media types.
- Extend the existing media-query table in `page_pipeline_test.go`; do not create a new test file.

## Progress

- [x] Decode leading media-query modifier identifiers.
- [x] Recognize escaped `not` and `only` spellings.
- [x] Cover matching and non-matching media types, repeated modifiers, and malformed escapes.
- [x] Record the previous Stage 1801 full-suite pass reported by the user.
- [x] User reported `go test ./... -count=1 -v -timeout 300s` passed after this stage.
- [x] Commit directly to `main`; CI ignored.

## Verification

User-reported validation: `go test ./... -count=1 -v -timeout 300s` — all tests passed (2026-12-23).

```powershell
go test . -run '^TestStylesheetMediaAppliesHandlesOnlyAndNotModifiers$' -count=50 -v -timeout 180s
go test ./... -count=1 -v -timeout 300s
```
