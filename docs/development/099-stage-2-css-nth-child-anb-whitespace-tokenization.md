# Stage 099 — CSS An+B whitespace token boundaries

## Goal

Normalize whitespace in `:nth-child()` and related An+B formulas according to the CSS token grammar, instead of deleting every ASCII space.

## Changes

- Add `normalizeCSSNthFormula` to canonicalize whitespace around the optional sign and offset following `n`.
- Accept CSS whitespace characters (space, tab, CR, LF, and form feed) in permitted positions.
- Reject whitespace inside the coefficient before `n`, and reject a missing offset after a sign.
- Keep the existing An+B validator as the final canonical-form check.
- Add regression coverage for all CSS whitespace characters and invalid token boundaries in root `css_test.go`.

## Validation

- Exact-head GitHub Actions Run `50210953524` passed on Ubuntu, macOS, and Windows, including `CGO_ENABLED=0 go test ./...` and `CGO_ENABLED=0 go vet ./...`.
