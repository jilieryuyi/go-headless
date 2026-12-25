# Stage 599 — Attribute value string round-trips

## Goal
Verify CSS attribute value serialization safely quotes and escapes arbitrary valid string content while preserving matching semantics.

## Scope
- Embedded single/double quotes and backslashes.
- Newline and control-character handling.
- NUL/replacement-character behavior.
- Non-ASCII text and Unicode escapes.
- Keep tests in root `css_test.go`; production changes require a demonstrated round-trip regression.

## Progress
- [x] Reviewed canonical serialization for CSS string quoting and escape preservation.
- [x] Archived this plan before implementation.
- [ ] Add and validate string-content round-trip cases.
- [ ] Fix serialization only if a demonstrated regression exists.
- [ ] Record focused/full Go, vet, and exact-head Go/CSS Fuzz CI results. CI failures or queue delays do not block Stage 600.

## Acceptance
- Serialized strings reparse to the same decoded attribute value.
- Quotes, backslashes, controls, and Unicode do not corrupt selector boundaries.
- Matching and specificity remain stable across round trips.

## Status
IMPLEMENTED; VALIDATION PENDING.


## CI snapshot
- Go [50452845697](https://github.com/jilieryuyi/go-headless/actions/runs/50452845697): queued.
- CSS relative-selector Fuzz [50452845709](https://github.com/jilieryuyi/go-headless/actions/runs/50452845709): queued.
- Exact-head validation remains pending; CI delay does not block Stage 600.
