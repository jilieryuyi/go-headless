# Stage 085 — CSS var() substitution and fallback

## Goal

Add a bounded implementation of CSS custom-property substitution for the existing computed-style subset.

## Implementation

- Resolve `var(--name)` references in custom-property values and ordinary supported declarations.
- Support nested variable references and fallback arguments.
- Detect recursive custom-property cycles; a fallback at the call site may recover from an invalid reference.
- Treat a custom property whose resolved token stream is invalid as absent.
- When an ordinary declaration contains an unresolved var() and has no valid fallback, treat the declaration as unset (inherit for inherited properties, initial for non-inherited properties).
- Add regression tests for inherited variables, overrides, nested references, missing variables, fallbacks, and cycles.
- Keep CSS tests in root `css_test.go`.

## Scope

This is a focused subset. Full CSS tokenization, registered custom properties, CSS-wide keyword token edge cases, and complete invalid-at-computed-value-time cascade rollback are not claimed.

## Verification

The exact-head GitHub Actions run is authoritative for `CGO_ENABLED=0 go test ./...` and `CGO_ENABLED=0 go vet ./...` on Ubuntu, macOS, and Windows. This stage remains pending until all three jobs pass.


## CI follow-up

A regression expectation was corrected: an invalid `color: var(--missing)` declaration computes as unset, so the inherited parent color remains in effect. The correction is covered by the existing CSS test suite.
