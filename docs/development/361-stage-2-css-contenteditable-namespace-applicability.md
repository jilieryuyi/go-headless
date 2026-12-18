# Stage 361 — Contenteditable attribute namespace applicability

## Goal

Ensure the HTML `contenteditable` global attribute only affects elements in the HTML namespace, while inherited editability from an HTML editing host remains effective through foreign-content descendants.

## Standards finding

The HTML Standard defines global attributes for HTML elements and explicitly says elements from namespaces not defined as having those attributes must not be considered to have them. The current `isCSSContentEditable` scanned every element namespace and incorrectly treated a literal `contenteditable` attribute on SVG/MathML nodes as an HTML editing-state declaration.

Reference: https://html.spec.whatwg.org/multipage/dom.html#global-attributes and https://html.spec.whatwg.org/multipage/interaction.html#the-contenteditable-content-attribute.

## Changes

- Updated `isCSSContentEditable` to inspect `contenteditable` attributes only on HTML-namespace ancestors (`Namespace == ""`). It continues walking ancestors, so foreign-content descendants still inherit an HTML editing host's state.
- Added `TestCSSContentEditableAttributesAreScopedToHTMLNamespace`; Stage 362 moved it into `css_editability_test.go` so editability tests remain colocated, and corrected the standalone foreign-element `:read-write` expectation.
- The regression covers standalone SVG and MathML nodes with literal `contenteditable=true/false` attributes, plus SVG/MathML descendants inside an HTML editing host where foreign attributes must not override inherited editability.

## Plan and progress

- [x] Refresh main, roadmap, implementation, related tests, and Actions.
- [x] Confirm namespace restriction in the HTML Standard.
- [x] Add SVG and MathML standalone foreign-attribute regression tests (now colocated in `css_editability_test.go`).
- [x] Verify foreign-content descendants still inherit from an HTML editing host and their foreign attributes do not override that inherited state.
- [x] Restrict attribute interpretation to HTML-namespace ancestors in `isCSSContentEditable`.
- [x] Update stage record and roadmap.
- [ ] Local Go tests/vet unavailable in this session; exact-head Actions pending.

## Validation

- Local `go test ./...` and `go vet ./...` were not run because no local Go workspace is available.
- Exact-head GitHub Actions will be checked; CI remains non-blocking.

## Status

PRODUCTION FIX AND REGRESSION TESTS COMMITTED; VALIDATION PENDING.
