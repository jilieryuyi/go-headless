# Stage 168 — CSS escaped custom-property names in var()

## Goal

Resolve CSS escapes in custom-property names passed to `var()`, using the same decoded identifier semantics already used for declaration property names. Dependency scanning must emit decoded names so references match the computed custom-property map.

## Audit findings

- CSS declaration parsing decodes escaped property identifiers before storing them.
- `isValidCSSCustomPropertyName` currently validates the raw `var()` argument and rejects valid escaped dashed identifiers.
- `resolveCSSVariables` currently looks up the raw argument, so escaped references cannot match decoded declaration keys.
- `cssCustomPropertyReferences` currently reports raw names, which can miss dependency edges for escaped references.

## Plan

1. Add regressions for hexadecimal escapes, optional whitespace terminators, simple escapes, Unicode code points, and dependency scanning.
2. Decode the raw `var()` custom-property name with `decodeCSSIdentifier`.
3. Validate the decoded value as a custom property name and use that decoded name for lookup and dependency references.
4. Keep all CSS tests in root `css_test.go`; run tests/vet and bounded CSS Fuzz. CI queue/failure is non-blocking.

## Progress

- [x] Confirmed declaration parsing already decodes CSS property identifiers.
- [x] Added hexadecimal escape, optional terminator, simple escape, Unicode code point, and dependency scanning regressions in root `css_test.go` (test commits `baf08b68`, `2c983cda`).
- [x] Added `decodeCSSCustomPropertyName`; `var()` validation, custom-property lookup, and dependency references now use decoded dashed-ident names (production commit `6c94a36a`).
- [x] Corrected production head `c5973191`: Ubuntu and Windows tests/vet passed in run `50258227894`.
- [ ] macOS remains queued in `50258227894`.
- [x] Bounded CSS Fuzz passed on corrected production head in run `50258228053`.
- [x] CI caught a compatibility regression where the generic decoded-property validator admitted a leading digit after `--`; restored the existing custom-property name restriction in `c5973191`.
