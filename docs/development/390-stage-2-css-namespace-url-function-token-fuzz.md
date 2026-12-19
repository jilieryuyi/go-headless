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
- [ ] Run focused tests, `CGO_ENABLED=0 go test ./...`, and `CGO_ENABLED=0 go vet ./...` for latest main HEAD `0de20c728e36ed64490af420a9383e2811ee6597`.
- [ ] Record exact-head cross-platform CI and update the plan and roadmap.

## Status

FUZZ TARGET AND SEEDS COMMITTED (`267d3c91a40ab51dab5f7c1c7799490dfc23d467`); test and CI verification pending. Stage 389 exact-head CI remains independently tracked.
