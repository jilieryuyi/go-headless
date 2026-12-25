# Stage 078 — CSS inheritance and CSS-wide keyword semantics

## Findings

The previous implementation removed values for `initial`, and removed non-inherited values for `unset`. That made supported computed properties disappear instead of resolving to their CSS initial values. Inherited `unset` also relied implicitly on the prefilled inherited-value map.

## Changes

- Added a focused initial-value table for CSS properties whose defaults are modeled by this package.
- `initial` now restores the modeled initial value.
- `unset` now explicitly resolves inherited properties from the parent and non-inherited properties from the initial-value table.
- Unknown properties remain absent rather than inventing a value.

## Tests

Added `TestCSSWideKeywordsInitialAndUnset` to root `css_test.go`, covering `initial`, inherited and non-inherited `unset`, explicit `inherit`, and descendant inheritance after a parent resolves `initial`.

## Verification

CI must pass `CGO_ENABLED=0 go test ./...` and `CGO_ENABLED=0 go vet ./...` on Ubuntu, macOS, and Windows.
