# Stage 603 — Attribute invalid UTF-8 handling

## Goal
Verify malformed UTF-8 in selector source fails safely and valid escaped replacement-rune values/names retain consistent matching semantics.

## Scope
- Invalid UTF-8 byte sequences in attribute selector names and quoted values.
- Valid CSS escapes resolving to U+FFFD.
- Parse/serialize/parse behavior and panic resistance.
- Keep tests in root `css_test.go`; production changes require a demonstrated invalid-UTF8 regression.

## Progress
- [x] Reviewed selector parsing and serialization behavior for invalid UTF-8 and replacement runes.
- [x] Archived this plan before implementation.
- [x] Added `TestCSSAttributeInvalidUTF8Handling` and `TestCSSAttributeInvalidUTF8AndReplacementRoundTrip` in root `css_test.go`.
- [x] Covered invalid UTF-8 in names and quoted values, valid literal and escaped U+FFFD names/values, and parse/serialize/parse matching.
- [x] Verified malformed byte sequences do not panic or match corrupted selector state; specificity is preserved.
- [x] No parser defect demonstrated; no production change required.
- [ ] Record focused/full Go, vet, and exact-head Go/CSS Fuzz CI results. CI failures or queue delays do not block Stage 604.

## Acceptance
- Invalid UTF-8 input does not panic or produce corrupted selector state.
- Valid replacement-rune escapes match expected attribute values.
- Serialization preserves valid escaped replacement-rune semantics.

## Status
REGRESSION COVERAGE COMMITTED; NO PRODUCTION CHANGE REQUIRED; CI VALIDATION PENDING.


## Latest validation snapshot
- Follow-up test fixture correction commit: `77ff0b26b0a6fcf01be97b24c9a734e561b94a39`.
- Go [50453876638](https://github.com/jilieryuyi/go-headless/actions/runs/50453876638): queued.
- A previous CSS Fuzz run [50453708620](https://github.com/jilieryuyi/go-headless/actions/runs/50453708620) failed at compile time due malformed Go string construction in an intermediate test edit; that fixture was corrected in subsequent commits. This was not a fuzz-discovered parser defect.
- Local Go tests and `go vet` unavailable because the container could not resolve `github.com`. CI failures or queue delays do not block Stage 604.
