# Stage 580 — Attribute selector round-trip normalization

## Goal
Verify attribute selector parse/serialize/parse cycles preserve escaped names, namespace prefixes, quoted values, and matching flags.

## Scope
- Escaped attribute-name delimiters and namespace prefixes.
- Quoted values with escaped delimiters and comment-like text.
- `i` and `s` matching flags.
- Keep tests in root `css_test.go`; production changes require a demonstrated defect.

## Progress
- [x] Reviewed attribute selector normalization and serialization helpers.
- [x] Archived this plan before implementation.
- [x] Added `TestCSSAttributeSelectorRoundTripNormalization` in root `css_test.go` for escaped attribute names, quoted values, matching flags, and namespace-qualified attributes.
- [x] Asserted parse/serialize/parse preserves matching and specificity for unqualified selectors and matching for namespaced selectors.
- [x] No production change indicated; existing canonical serialization and parsing preserve these cases.
- [ ] Record focused/full Go, vet, and exact-head Go/CSS Fuzz CI results. CI failures or queue delays do not block Stage 581.

## Acceptance
- Canonical serialization reparses to equivalent selector semantics.
- Escaped names, namespace prefixes, values, and flags are preserved.
- Matching and specificity remain stable across the round trip.

## Status
IMPLEMENTED; VALIDATION PENDING.


## CI snapshot
- Go [50450425963](https://github.com/jilieryuyi/go-headless/actions/runs/50450425963): queued.
- CSS relative-selector Fuzz [50450425991](https://github.com/jilieryuyi/go-headless/actions/runs/50450425991): queued.
- Exact-head validation remains pending; CI delay does not block Stage 581.
