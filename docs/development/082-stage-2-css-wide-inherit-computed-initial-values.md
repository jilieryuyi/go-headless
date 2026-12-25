# Stage 082 — CSS-wide inherit uses parent computed initial values

## Goal

Make CSS-wide `inherit` resolve against the parent's computed value when the parent has no explicit declaration, including modeled non-inherited properties.

## Implementation

- Initialize each element's computed-style map from the supported `initialCSSValues` table.
- Override the initial `display` value with the existing tag-specific default.
- Keep inherited properties copied from the parent's computed style and let explicit declarations override those values.
- Add regression coverage for both explicit parent values and parent initial values across margin, padding, opacity, position, and overflow.
- Keep all CSS tests in the existing root `css_test.go`.

## Verification

The exact-head GitHub Actions run is authoritative for `CGO_ENABLED=0 go test ./...` and `CGO_ENABLED=0 go vet ./...` on Ubuntu, macOS, and Windows. This stage remains pending until all three jobs pass.
