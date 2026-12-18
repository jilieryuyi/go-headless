# Stage 361 — Contenteditable attribute namespace applicability

## Goal

Ensure the HTML `contenteditable` global attribute only affects elements in the HTML namespace, while inherited editability from an HTML editing host remains effective through foreign-content descendants.

## Standards finding

The HTML Standard defines global attributes for HTML elements and explicitly says elements from namespaces not defined as having those attributes must not be considered to have them. The current `isCSSContentEditable` scans every element namespace and therefore incorrectly treats a literal `contenteditable` attribute on SVG/MathML nodes as an HTML editing-state declaration.

Reference: https://html.spec.whatwg.org/multipage/dom.html#global-attributes (namespace applicability); https://html.spec.whatwg.org/multipage/interaction.html#the-contenteditable-content-attribute.

## Plan and progress

- [x] Refresh main, roadmap, implementation, related tests, and Actions.
- [x] Confirm namespace restriction in the HTML Standard.
- [ ] Add SVG and MathML standalone foreign-attribute regression tests.
- [ ] Verify foreign-content descendants still inherit from an HTML editing host and their foreign attributes do not override that inherited state.
- [ ] Restrict attribute interpretation to HTML-namespace ancestors in `isCSSContentEditable`.
- [ ] Update stage record and roadmap; record local validation and exact-head Actions.

## Status

PLAN RECORDED; IMPLEMENTATION NOT STARTED.
