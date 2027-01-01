# Stage 611 — Escaped selector identifiers through functional round-trips

**Status: IMPLEMENTED; UBUNTU PASSED; WINDOWS/MACOS/FUZZ PENDING**

## Changes
- Added \`TestCSSFunctionalEscapedIdentifierRoundTrip\` in root \`css_test.go\`.
- Covered escaped colon, parentheses, hash, brackets, dot, comma, combinators, slash, and asterisk in one class identifier.
- Exercised the identifier directly inside \`:has()\`, nested \`:is()\`, and nested \`:not()\`.
- Asserted matching, parse/serialize/parse stability, specificity, and computed-style cascade.
- No new production change was required; Stage 610's serializer marker expansion is exercised end-to-end.

## Validation
- Test commit: \`4f464e50e84493dde655f31ed6a2a08967e76a4b\`.
- Go run [50456234870](https://github.com/jilieryuyi/go-headless/actions/runs/50456234870): Ubuntu passed; Windows running; macOS queued.
- CSS Fuzz run [50456234925](https://github.com/jilieryuyi/go-headless/actions/runs/50456234925): in progress.
- The initial failures were test-fixture errors: the pseudo-like leading colon was not escaped, and the `:not()` branch excluded the only candidate. Both fixtures were corrected without production changes.
- Prior Stage 610 Go run [50455667373](https://github.com/jilieryuyi/go-headless/actions/runs/50455667373): Ubuntu and Windows passed; macOS remained queued.
- Prior CSS Fuzz run [50455667447](https://github.com/jilieryuyi/go-headless/actions/runs/50455667447): in progress at inspection.

## Handoff
Continue Stage 612 while CI runs; do not mark final validation complete until the exact-head matrix and Fuzz result are available.
