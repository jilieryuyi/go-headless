# Stage 097 — Do not reinterpret CSS-wide keywords after var() substitution

## Goal

Apply CSS-wide keyword semantics to the authored declaration value, not to a token sequence that only becomes `inherit`, `initial`, or `unset` after custom-property substitution.

## Changes

- Handle authored ordinary-property CSS-wide keywords before attempting `var()` substitution.
- After substitution, treat a value consisting of a CSS-wide keyword as invalid at computed-value time; preserve the property's already-computed inherited or initial value.
- Keep custom-property token values intact. A custom property whose fallback resolves to the token `initial` remains available as that token stream, but using it as an ordinary property's value does not retroactively invoke the `initial` keyword.
- Add regressions for `var(--missing, inherit/initial/unset)`, a custom property carrying the `initial` token via fallback, and direct authored `inherit`/`initial`.
- Keep CSS tests in root `css_test.go`.

## Verification

- Stage 097 exact-head `CGO_ENABLED=0 go test ./...` and `CGO_ENABLED=0 go vet ./...` on Ubuntu, macOS, and Windows are pending.

## Related verification

- Stage 095 exact-head passed on Ubuntu, macOS, and Windows (Run 50209998244).
- Stage 096 exact-head Run 50210183883: Ubuntu and Windows passed; macOS was still running at the last check.
