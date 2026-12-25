# Stage 088 — CSS custom-property name validation

## Goal

Reject malformed custom-property references before lookup, rather than accepting arbitrary text after the `--` prefix as a variable name.

## Changes

- Add `isValidCSSCustomPropertyName` for the supported unescaped dashed-ident subset.
- Reject empty names, digit-starting names, whitespace, and punctuation.
- Preserve support for ASCII letters, digits after the first name character, hyphens, underscores, and non-ASCII bytes.
- Keep CSS tests together in root `css_test.go`.

## Verification

Stage 087 passed exact-head CI on Ubuntu, macOS, and Windows (GitHub Actions run 50208014973). Stage 088 requires its own exact-head cross-platform test and vet run before acceptance.

## Scope

This validator deliberately does not decode CSS escapes or claim full CSS Syntax identifier conformance.
