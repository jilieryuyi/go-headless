# Stage 083 — CSS-wide inherit for expanded longhand properties

## Goal

Ensure CSS-wide `inherit` resolves correctly for the longhand properties produced by supported shorthands, both when the parent has explicit shorthand declarations and when the parent only has computed initial values.

## Implementation

- Added initial values for margin and padding sides.
- Added initial values for overflow-x and overflow-y.
- Added regression cases for parent shorthand expansion and the no-declaration initial-value path.
- Kept the tests in root `css_test.go`, alongside all CSS module coverage.

## Verification

The exact-head GitHub Actions run is authoritative for `CGO_ENABLED=0 go test ./...` and `CGO_ENABLED=0 go vet ./...` on Ubuntu, macOS, and Windows. This stage remains pending until all three jobs pass.
