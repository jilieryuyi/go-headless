# Stage 098 — Guard unsupported CSS cascade rollback keywords

## Goal

Do not expose `revert` or `revert-layer` as literal computed values when the current cascade model cannot represent origin rollback or cascade-layer rollback.

## Findings

- The current CSS model collects author style rules and inline declarations but does not model user/author/UA cascade origins.
- It also skips at-rules and does not model cascade layers or their ordering.
- Correct `revert` and `revert-layer` behavior therefore cannot be derived from the available cascade metadata. Treating either token as an ordinary value would be incorrect.

## Changes

- Detect the standalone CSS-wide keywords `revert` and `revert-layer` after stripping `!important`.
- Skip these unsupported declarations during declaration parsing so lower supported declarations remain eligible and computed styles never leak the rollback keyword as a value.
- Apply the guard to ordinary properties and custom properties, including inline style parsing.
- Add regressions for stylesheet declarations, inline declarations, inherited custom properties, case-insensitive `revert`, and preserving lower supported declarations.
- Keep CSS tests in root `css_test.go`.

## Explicit limitation

This stage does not implement origin rollback or cascade-layer rollback. Proper support requires modeling cascade origins and layer ordering. Until then, these declarations are deliberately ignored rather than approximated with `initial` or `inherit`.

## Verification

- Exact-head GitHub Actions Run `50210684646` passed on Ubuntu, macOS, and Windows, including `CGO_ENABLED=0 go test ./...` and `CGO_ENABLED=0 go vet ./...`.


## CI feedback

- Initial regression run 50210578922 exposed a test-fixture mistake: the inline `revert` declaration was on an element without a lower-precedence supported color declaration, so the modeled initial `black` was correct. The fixture now declares `color: maroon` on that same element before applying the inline rollback token. Production behavior was not changed for this correction.
