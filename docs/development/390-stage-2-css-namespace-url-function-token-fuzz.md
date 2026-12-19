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
- [ ] Add a namespace-at-rule fuzz target with deterministic result checks in `css_test.go`.
- [ ] Add representative valid and invalid seeds.
- [ ] Run focused tests, `CGO_ENABLED=0 go test ./...`, and `CGO_ENABLED=0 go vet ./...`.
- [ ] Record exact-head cross-platform CI and update the plan and roadmap.

## Status

PLANNED; implementation not started. Stage 389 exact-head CI remains independently tracked.
