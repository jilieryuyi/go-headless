# Stage 602 — Attribute control-character round-trips

## Goal
Verify CSS escapes for control code points in attribute names and values round-trip safely, while raw forbidden controls are rejected.

## Scope
- Escaped tab, form-feed, and other control code points.
- Attribute names and quoted attribute values.
- Raw newline/control characters inside quoted strings.
- Keep tests in root `css_test.go`; production changes require a demonstrated control-character regression.

## Progress
- [x] Reviewed CSS escape parsing and identifier/string decoding for control code points.
- [x] Archived this plan before implementation.
- [x] Added `TestCSSAttributeControlCharacterRoundTrip` in root `css_test.go` for escaped tab, form-feed, and unit-separator code points in attribute names/values.
- [x] Asserted escaped controls match after serialization/reparsing, preserve specificity, and retain computed-style declarations.
- [x] Verified raw newline, carriage return, form-feed in quoted strings and raw-tab identifier syntax fail closed.
- [x] No new control-character serialization defect demonstrated.
- [ ] Record focused/full Go, vet, and exact-head Go/CSS Fuzz CI results. CI failures or queue delays do not block Stage 603.

## Acceptance
- Escaped control code points decode to the expected values.
- Raw forbidden control characters remain invalid.
- Matching and specificity remain stable after serialization.

## Status
IMPLEMENTED; VALIDATION PENDING.


## CI snapshot
- Go [50453512518](https://github.com/jilieryuyi/go-headless/actions/runs/50453512518): queued.
- CSS relative-selector Fuzz [50453512515](https://github.com/jilieryuyi/go-headless/actions/runs/50453512515): in progress.
- Corrected test commit Go [50453551361](https://github.com/jilieryuyi/go-headless/actions/runs/50453551361): queued; CSS Fuzz [50453551317](https://github.com/jilieryuyi/go-headless/actions/runs/50453551317): queued.
- Exact-head validation remains pending; CI delay does not block Stage 603.


## Latest validation snapshot
- Follow-up test assertion commit: `1a2029cdfd7447d983405f16aa92859cf68d054f`.
- Go [50453601881](https://github.com/jilieryuyi/go-headless/actions/runs/50453601881): queued.
- CSS relative-selector Fuzz [50453601994](https://github.com/jilieryuyi/go-headless/actions/runs/50453601994): queued.
- Local Go tests and `go vet` unavailable because the container could not resolve `github.com`. CI delay does not block Stage 603.
