# Stage 090 — Reject invalid UTF-8 custom-property names

## Goal

Align the `var()` custom-property reference validator with the CSS property-name parser by rejecting malformed UTF-8 rather than treating arbitrary high bytes as valid non-ASCII identifier characters.

## Findings

The declaration property-name path already validates UTF-8, but `isValidCSSCustomPropertyName` accepted every byte at or above `0x80`. A malformed byte sequence could therefore pass the `var()` reference-name check even though it is not a valid CSS identifier string.

## Changes

- Require `utf8.ValidString` before validating the supported unescaped dashed-ident subset.
- Add direct validator and resolver regressions using an invalid UTF-8 byte.
- Preserve valid non-ASCII custom-property names.
- Keep all CSS tests together in root `css_test.go`.

## Verification

- Stage 089 exact-head CI passed on Ubuntu, macOS, and Windows in [Actions run 50208422559](https://github.com/jilieryuyi/go-headless/actions/runs/50208422559).
- Stage 090 exact-head `CGO_ENABLED=0 go test ./...` and `CGO_ENABLED=0 go vet ./...` passed on Ubuntu, macOS, and Windows in [code CI run 50208598890](https://github.com/jilieryuyi/go-headless/actions/runs/50208598890) and [test CI run 50208604729](https://github.com/jilieryuyi/go-headless/actions/runs/50208604729).

## Scope

This is UTF-8 validation for the currently supported unescaped custom-property name subset. CSS escape decoding and full CSS Syntax conformance remain outside this increment.
