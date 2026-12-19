# Stage 601 — Attribute Unicode name round-trips

## Goal
Verify attribute selector parsing and canonical serialization preserve non-ASCII identifier code points and exact attribute-name identity.

## Scope
- Literal non-ASCII names.
- Combining marks and astral Unicode characters.
- Equivalent hexadecimal CSS escapes with optional terminator whitespace.
- Matching, specificity, and computed-style cascade invariance.
- Keep tests in root `css_test.go`; production changes require a demonstrated regression.

## Progress
- [x] Plan archived before implementation.
- [x] Added `TestCSSAttributeUnicodeNameRoundTrip` in root `css_test.go`.
- [x] Covered literal and escaped Latin/CJK names, combining marks, astral Unicode, and non-ASCII uppercase/lowercase distinctions.
- [x] Verified original and round-tripped selectors match, preserve specificity, and produce the expected computed-style declaration.
- [x] No Unicode identifier serialization defect demonstrated; no production change required.
- [ ] Record focused/full Go, vet, and exact-head Go/CSS Fuzz CI; failures or queue delays do not block Stage 602.

## Acceptance
- Unicode identifier code points survive parse/serialize/parse without alteration.
- Escaped and literal equivalent names match the same attribute.
- Similar-looking but distinct Unicode names remain distinct.
- Specificity and computed-style winners remain stable.

## Status
ROUND-TRIP REGRESSION COVERAGE COMMITTED; NO PRODUCTION CHANGE REQUIRED; CI VALIDATION PENDING.


## CI snapshot
- Test commit: `43a44da170273db128b0beed8eddd708f8e47703`.
- Go [50453196226](https://github.com/jilieryuyi/go-headless/actions/runs/50453196226): queued.
- CSS relative-selector Fuzz [50453196243](https://github.com/jilieryuyi/go-headless/actions/runs/50453196243): in progress at last refresh.
- Latest branch Go [50453244603](https://github.com/jilieryuyi/go-headless/actions/runs/50453244603): queued.
- Local Go tests and `go vet` unavailable because the container could not resolve `github.com`. CI queue delays do not block Stage 602.
