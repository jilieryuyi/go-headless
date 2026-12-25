# Stage 2 — Escaped tag selectors and selector-list recovery

## Scope

Extend regression coverage for escaped CSS type selectors, escaped delimiters in selector lists, malformed branches, and specificity behavior for the supported selector grammar.

## Implementation and findings

- Added escaped type-selector coverage using simple and hexadecimal CSS escapes.
- Added selector-list coverage where a comma is escaped inside an identifier and where one malformed branch must not suppress a later valid branch.
- Added malformed trailing-escape cases.
- Added a computed-style cascade fixture proving ID specificity wins over class and type selectors, and that an escaped type selector participates in the expected compound match.
- Kept all CSS tests in the module's single `css_test.go` file.

## Changed files

- `css_test.go`
- `docs/development/000-development-plan.md`
- `docs/roadmap.md`
- `docs/development/026-stage-2-css-selector-list-and-specificity.md`

## Verification

The initial CI run for `ce5c208` caught a test-fixture issue: raw Go string literals contained two backslashes, so the selector parser correctly saw an escaped backslash rather than a CSS escape. Corrected the fixtures in `02b7b6d` to use one literal backslash. CI for the corrected test commit must finish on Linux, macOS, and Windows before the increment is marked verified. No local test execution is claimed.

## Compatibility boundary

The tests cover the current type/ID/class selector subset and existing combinators only. Attribute selectors, pseudo selectors, namespaces, and complete Selectors conformance remain out of scope.
