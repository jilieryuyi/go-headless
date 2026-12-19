# Stage 391 — Correct CSS namespace URL function token rescan

## Goal

Correct the namespace at-rule parser's second URL-function token scan while preserving the Stage 390 URL-function-versus-prefix dispatch behavior.

## Audit findings

- `parseCSSNamespaceAtRule` scans the first token to distinguish a URL function from a namespace prefix.
- After consuming an optional prefix, it scans the remaining prelude again to decode a URL function or a quoted URI.
- The second scan repeated short declarations for variables already declared earlier in the same function scope. Reuse those variables with assignment.
- Regression tests belong beside the CSS implementation in root `css_test.go`.

## Planned changes

- Replace the second `:=` with assignment for `functionEnd`, `isFunctionName`, and `functionName`.
- Cover literal and escaped `url()`, prefixed URL and quoted URI forms, and lookalike rejection.
- Run focused tests, full tests, vet, and exact-head cross-platform CI.

## Progress

- [x] Inspect Stage 390 parser correction.
- [x] Correct the repeated short declaration in the second token scan.
- [x] Add URL-function token-boundary regression tests in `css_test.go`.
- [ ] Run focused namespace tests, `CGO_ENABLED=0 go test ./...`, and `CGO_ENABLED=0 go vet ./...`.
- [ ] Verify exact-head CI on Ubuntu, macOS, and Windows.

## Status

IMPLEMENTATION AND COLOCATED REGRESSION TESTS PREPARED; VALIDATION PENDING. CI results will be recorded without blocking the next development increment.
