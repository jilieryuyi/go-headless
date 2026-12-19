# Stage 390 — CSS namespace URL function token-boundary fuzz coverage

## Goal

Exercise the namespace at-rule parser against valid, escaped, malformed, and lookalike URL-function spellings, ensuring parsing remains deterministic and panic-free.

## Scope

- Keep the fuzz target and seed corpus in root `css_test.go`, beside the CSS implementation.
- Exercise `parseCSSNamespaceAtRule` directly; this stage does not broaden CSS namespace feature claims.
- Seed literal and escaped `url` names, mixed-case names, identifier lookalikes, malformed escapes, quoted and unquoted URI payloads, and unmatched delimiters.
- Assert deterministic parser results for repeated evaluation of each input.
- Run focused/full tests and vet; record exact-head CI and fuzz status without allowing queued or failed CI to block Stage 391.

## Progress

- [x] Audit current namespace URL function tokenization and Stage 389 regression coverage.
- [x] Add `FuzzCSSNamespaceAtRuleDeterminism` with repeated-result checks in `css_test.go` (commit `267d3c9`).
- [x] Add representative valid and invalid seeds (`0de20c7`).
- [x] Inspect Stage 389 exact-head CI failure: run `50416180702` failed Go tests on Ubuntu and Windows; failures exposed URL functions being consumed as namespace prefixes and trailing semicolons not being stripped for direct parser calls.
- [x] Correct namespace URI-vs-prefix dispatch and semicolon handling (`a83136b`).
- [ ] Run focused tests, `CGO_ENABLED=0 go test ./...`, and `CGO_ENABLED=0 go vet ./...` for correction head `a83136b65c33cf3e12a652bf93d06f5903ecb4f4`.
- [ ] Record exact-head cross-platform CI and update the plan and roadmap; Go run `50416411408` and CSS fuzz run `50416411411` are queued.

## Status

FUZZ TARGET AND SEEDS COMMITTED; parser correction committed (`a83136b65c33cf3e12a652bf93d06f5903ecb4f4`). Exact-head Go CI and CSS fuzz are queued; validation pending.
