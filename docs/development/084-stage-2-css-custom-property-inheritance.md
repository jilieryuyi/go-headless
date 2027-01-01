# Stage 084 — CSS custom property inheritance

## Goal

Implement the CSS inheritance behavior for custom properties in the computed-style subset, without claiming support for `var()` substitution.

## Implementation

- Treat properties whose names begin with `--` as inherited by default.
- Copy inherited custom-property values from the parent into the child's computed map.
- Resolve `inherit` and `unset` from the parent's computed custom-property value.
- Represent the guaranteed-invalid initial value of a custom property as absence from the computed map.
- Add regression coverage for inherited values, child overrides, missing parent values, and the `initial` / `unset` keywords.
- Keep CSS tests in root `css_test.go`.

## Scope

Custom-property inheritance is supported. Token substitution through `var()`, fallback parsing, and cycle detection remain outside this stage.

## Verification

The exact-head GitHub Actions run is authoritative for `CGO_ENABLED=0 go test ./...` and `CGO_ENABLED=0 go vet ./...` on Ubuntu, macOS, and Windows. This stage remains pending until all three jobs pass.
