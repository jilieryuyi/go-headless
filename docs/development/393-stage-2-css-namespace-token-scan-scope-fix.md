# Stage 393 — Correct namespace token-scan variable scopes

## Goal

Correct the variable declarations and reuse in the two namespace URL-function token scans.

## Audit findings

- The first scan must declare `functionEnd`, `isFunctionName`, and `functionName` before they are used to distinguish a URL function from a namespace prefix.
- The second scan occurs in the same function scope and must reuse those variables.
- Stage 391 changed the first scan to assignment rather than the second scan. Fuzz run [50416606528](https://github.com/jilieryuyi/go-headless/actions/runs/50416606528) exposed undefined variables at compile time.

## Planned changes

- Restore `:=` in the first scan.
- Use `=` in the second scan.
- Preserve Stage 391's colocated URL-function token-boundary regression tests.

## Progress

- [x] Inspect exact-head Stage 391 fuzz failure and compiler diagnostics.
- [x] Restore first-scan declarations and second-scan assignments.
- [ ] Run focused namespace tests, `CGO_ENABLED=0 go test ./...`, and `CGO_ENABLED=0 go vet ./...`.
- [ ] Verify exact-head CI on Ubuntu, macOS, and Windows; Go matrix run [50416967337](https://github.com/jilieryuyi/go-headless/actions/runs/50416967337) is queued.
- [x] Verify namespace fuzz execution; run [50416967310](https://github.com/jilieryuyi/go-headless/actions/runs/50416967310) completed successfully.

## Status

PARSER SCOPE CORRECTION COMMITTED; VALIDATION PENDING. CI failures or queue delays do not block Stage 394.
