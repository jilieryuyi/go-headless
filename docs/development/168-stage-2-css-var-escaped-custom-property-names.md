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
- [ ] Add escaped custom-property name and dependency regressions in root `css_test.go`.
- [ ] Align `var()` validation, lookup, and dependency scanning with decoded names.
- [ ] Validate exact production head and record platform/Fuzz results.
