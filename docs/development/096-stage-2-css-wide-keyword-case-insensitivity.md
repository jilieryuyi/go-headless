# Stage 096 — Match CSS-wide keywords case-insensitively

## Goal

Recognize the CSS-wide keywords `inherit`, `initial`, and `unset` without depending on their ASCII letter casing, while preserving the case of ordinary custom-property token values.

## Changes

- Replace exact string matching in `applyCSSWideValue` with case-insensitive keyword comparisons.
- Preserve ordinary custom-property values verbatim; e.g. `--tone: TeAl` remains `TeAl`.
- Add computed-style regressions for mixed-case `inherit`, `unset`, and `initial` on ordinary and custom properties.
- Verify custom-property `initial` remains guaranteed-invalid (absent), while inherited/unset custom properties inherit their parent's computed value.
- Keep CSS tests in root `css_test.go`.

## Verification

- Stage 096 exact-head `CGO_ENABLED=0 go test ./...` and `CGO_ENABLED=0 go vet ./...` on Ubuntu, macOS, and Windows are pending.

## Prior-stage verification

- Stage 095 exact-head tests and vet passed on Ubuntu, macOS, and Windows (Run 50209998244).
