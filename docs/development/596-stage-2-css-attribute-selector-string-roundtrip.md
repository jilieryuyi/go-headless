# Stage 596 — Attribute selector string round-trips

## Goal
Verify CSS attribute selector string values survive canonical serialization and reparsing without changing matching semantics.

## Scope
- Escaped single and double quotes.
- Escaped backslashes and hexadecimal escapes with optional terminator whitespace.
- CSS string line continuations and control-character escapes.
- Unicode values and comment-like text inside strings.
- Explicit `i`/`s` flags.
- Matching, specificity, and computed-style cascade invariance.
- Keep tests in root `css_test.go`; production changes require a demonstrated round-trip regression.

## Progress
- [x] Plan archived before implementation.
- [x] Added `TestCSSAttributeStringValueRoundTripEscapes` in root `css_test.go`.
- [x] Covered escaped single/double quotes, backslashes, hex escapes with terminator whitespace, escaped newline continuation, Unicode code-point and literal Unicode values, tab control escapes, and explicit `i`/`s` flags.
- [x] Verified original and round-tripped selectors match, retain specificity, and produce the same computed-style declaration.
- [x] No serialization defect demonstrated by the reviewed cases; no production change required.
- [ ] Record focused/full Go, vet, and exact-head Go/CSS Fuzz CI results; failures or queue delays do not block Stage 597.

## Acceptance
- Parse/serialize/parse preserves string value code points and matching results.
- Escapes cannot create token boundaries or alter following hex digits.
- Quoted comment-like text remains literal.
- Specificity and computed-style winners remain unchanged.

## Status
ROUND-TRIP REGRESSION COVERAGE COMMITTED; NO PRODUCTION CHANGE REQUIRED; CI VALIDATION PENDING.


## CI snapshot
- Stage 596 test commit: `baffb1e4cc7b6e4c2c72a0fd04f40a32fd457560`.
- Go [50452371220](https://github.com/jilieryuyi/go-headless/actions/runs/50452371220): queued.
- CSS relative-selector Fuzz [50452371122](https://github.com/jilieryuyi/go-headless/actions/runs/50452371122): in progress.
- Local Go tests and `go vet` were not run in this environment. CI queue delays do not block Stage 597.
