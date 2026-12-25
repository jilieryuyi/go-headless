# Stage 1803 — Escaped unary not in nested media conditions

## Goal

Apply CSS identifier escape decoding consistently to unary `not` inside parenthesized Media Queries Level 4 conditions. The top-level modifier support from Stage 1802 did not yet cover nested condition parsing, runtime-value availability checks, or evaluation.

## Implementation

- Reuse `cssMediaLeadingIdentifier` when recognizing nested unary `not`.
- Apply the same decoded token in syntax validation, runtime-value availability validation, and condition evaluation.
- Preserve the rule that negation cannot turn an unavailable viewport value into a match.
- Extend `TestCSSViewportMediaTypeWithNestedConditions` in the existing `page_pipeline_test.go`; no new test file.

## Progress

- [x] Decode nested unary `not` as a CSS identifier.
- [x] Keep syntax validation and runtime-value validation consistent with evaluation.
- [x] Cover escaped nested `not` with matching, non-matching, and unavailable viewport values.
- [x] Record Stage 1802 full-suite pass reported by the user.
- [x] User reported `go test ./... -count=1 -v -timeout 300s` passed after this stage.
- [x] Commit directly to `main`; CI ignored.

## Verification

User-reported validation: `go test ./... -count=1 -v -timeout 300s` — all tests passed (2026-12-23).

```powershell
go test . -run '^TestCSSViewportMediaTypeWithNestedConditions$' -count=50 -v -timeout 180s
go test ./... -count=1 -v -timeout 300s
```
