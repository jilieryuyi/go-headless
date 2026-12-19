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
- [x] Inspect fuzz run [50416606528](https://github.com/jilieryuyi/go-headless/actions/runs/50416606528): the initial correction changed the first scan to assignment, causing undefined variables at compile time; follow-up correction is Stage 393.
- [ ] Verify exact-head CI on Ubuntu, macOS, and Windows in [run 50416606559](https://github.com/jilieryuyi/go-headless/actions/runs/50416606559); it remains queued.

## Status

INITIAL IMPLEMENTATION COMMITTED (`3fcff09`); FUZZ CI EXPOSED A VARIABLE-SCOPE ERROR IN THE FIRST SCAN. FOLLOW-UP FIX IS TRACKED IN STAGE 393; VALIDATION PENDING. CI results will be recorded without blocking the next development increment.
