# Stage 611 — Escaped selector identifiers through functional round-trips

**Status: IMPLEMENTED; VALIDATION PENDING**

## Changes
- Added \`TestCSSFunctionalEscapedIdentifierRoundTrip\` in root \`css_test.go\`.
- Covered escaped colon, parentheses, hash, brackets, dot, comma, combinators, slash, and asterisk in one class identifier.
- Exercised the identifier directly inside \`:has()\`, nested \`:is()\`, and nested \`:not()\`.
- Asserted matching, parse/serialize/parse stability, specificity, and computed-style cascade.
- No new production change was required; Stage 610's serializer marker expansion is exercised end-to-end.

## Validation
- Test commit: \`4f464e50e84493dde655f31ed6a2a08967e76a4b\`.
- Exact-head Go run [50455901197](https://github.com/jilieryuyi/go-headless/actions/runs/50455901197): queued at inspection.
- CSS Fuzz run [50455901245](https://github.com/jilieryuyi/go-headless/actions/runs/50455901245): in progress at inspection.
- Prior Stage 610 Go run [50455667373](https://github.com/jilieryuyi/go-headless/actions/runs/50455667373): Ubuntu and Windows passed; macOS remained queued.
- Prior CSS Fuzz run [50455667447](https://github.com/jilieryuyi/go-headless/actions/runs/50455667447): in progress at inspection.

## Handoff
Continue Stage 612 while CI runs; do not mark final validation complete until the exact-head matrix and Fuzz result are available.
