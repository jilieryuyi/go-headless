# Stage 079 — CSS cross-platform stability and boundary regressions

## Goal

Strengthen deterministic CSS parsing and inheritance coverage across supported operating systems.

## Changes

No production change was needed in this stage. Added tests to the existing root `css_test.go`:
- `TestCSSParsingIsStableAcrossLineEndingsAndWhitespace`: equivalent declarations are parsed consistently with LF, CRLF, tabs, and comments.
- `TestCSSInheritanceAcrossDeepDOMTree`: inherited color and font family remain available through a 96-level element tree.

## Verification

The workflow for this commit must pass `CGO_ENABLED=0 go test ./...` and `CGO_ENABLED=0 go vet ./...` on Ubuntu, macOS, and Windows. Stage 078's earlier run exposed a mistaken test expectation for `display: unset`; the corrected expectation is included on the main branch and its newer workflow is tracked separately.
