# Stage 087 — CSS var() resolver fuzz coverage

## Goal

Exercise the CSS custom-property resolver with malformed, nested, quoted, and cyclic inputs to detect panics and nondeterministic behavior.

## Changes

- Add Go fuzz target `FuzzCSSVarResolverMalformedInput` in root `css_test.go`, keeping CSS tests together.
- Seed missing variables, empty and malformed fallbacks, nested functions, quoted commas, escaped/quoted text, and custom-property cycles.
- Bound fuzz input length to keep individual test cases practical.
- Assert deterministic resolver results and exercise recursive custom-property resolution.

## Verification

The Stage 086 exact-head workflow passed on Ubuntu, macOS, and Windows (GitHub Actions run 50207814863). Stage 087 requires its own exact-head cross-platform test and vet run before acceptance.

## Scope

This fuzz target is a robustness smoke test, not a proof of complete CSS Syntax conformance or exhaustive parser correctness.
