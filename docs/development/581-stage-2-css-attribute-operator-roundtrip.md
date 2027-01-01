# Stage 581 — Attribute operator round-trip

## Goal
Verify canonical attribute selector serialization preserves operator tokens, quoted values, and optional matching flags across parse/serialize/parse cycles.

## Scope
- `~=`, `|=`, `^=`, `$=`, and `*=` operators.
- `i` and `s` flags.
- Empty-value edge cases remain rejected or non-matching as appropriate.
- Keep tests in root `css_test.go`; production changes require a demonstrated defect.

## Progress
- [x] Reviewed attribute operator serialization and matching flag normalization.
- [x] Archived this plan before implementation.
- [x] Added `TestCSSAttributeOperatorRoundTrip` in root `css_test.go` for all five attribute operators, `i`/`s` flags, and an empty substring case.
- [x] Asserted original and serialized/reparsed selectors preserve matching outcomes and specificity.
- [x] No production change indicated; current canonical serialization preserves operator/flag semantics.
- [ ] Record focused/full Go, vet, and exact-head Go/CSS Fuzz CI results. CI failures or queue delays do not block Stage 582.

## Acceptance
- Canonical serialization reparses to equivalent operator and flag semantics.
- Matching outcomes remain stable across round trips.
- Empty-value edge cases retain their current behavior.

## Status
IMPLEMENTED; VALIDATION PENDING.


## CI snapshot
- Go [50450504660](https://github.com/jilieryuyi/go-headless/actions/runs/50450504660): queued.
- CSS relative-selector Fuzz [50450504732](https://github.com/jilieryuyi/go-headless/actions/runs/50450504732): queued.
- Exact-head validation remains pending; CI delay does not block Stage 582.
