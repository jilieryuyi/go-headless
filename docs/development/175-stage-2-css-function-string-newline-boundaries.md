# Stage 175 — CSS function string newline boundaries

## Goal

Make the shared CSS function-end scanner reject malformed quoted strings that contain unescaped CSS newlines, while preserving valid escaped line continuations.

## Audit finding

The findCSSFunctionEnd scanner consumed escapes before quote handling, correctly preserving escaped LF/CRLF continuations. However, while inside a quoted string it only looked for the closing quote and did not reject unescaped LF, CR, or form feed. A later quote could therefore make malformed input appear to have a valid function boundary. The scanner is shared by CSS variable substitution and custom-property dependency scanning, so the fix belongs at this shared boundary.

## Plan

1. Add direct regression cases in root css_test.go for unescaped LF, CR, and form feed.
2. Add positive cases for escaped LF and CRLF continuations.
3. Reject an unescaped newline while the scanner is inside a quoted string.
4. Run focused Go tests, full CGO-disabled tests/vet, and bounded CSS Fuzz; record exact-head platform status without blocking further work.

## Progress

- [x] Audit shared scanner string handling.
- [x] Add direct regression tests in root css_test.go; tests remain beside the root CSS implementation.
- [x] Update findCSSFunctionEnd to reject unescaped LF, CR, and form feed inside quoted strings.
- [x] Preserve escaped LF and CRLF handling through consumeCSSEscape.
- [ ] Verify exact production/test head in CI and record outcomes.

## Changed files

- css.go
- css_test.go
- docs/development/000-development-plan.md
- docs/development/174-stage-2-css-function-boundary-delimiter-pairing.md
- docs/roadmap.md

## Verification

Pending exact-head Go CI and bounded CSS Fuzz. Do not mark this stage complete until relevant checks finish successfully.
