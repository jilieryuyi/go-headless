# Stage 402 — CSS namespace isolation across embedded stylesheets

## Goal

Validate stylesheet-local namespace environments through document-level rule collection and the public computed-style cascade. Existing parser tests exercise isolated parse calls; this stage verifies multiple real `<style>` elements in one document.

## Planned changes

- Verify identical namespace prefixes in separate style elements bind independently.
- Verify rules from later style elements retain their own namespace maps and still participate in source-order cascade.
- Verify empty, comment-only, and malformed style elements do not leak namespace state or corrupt following stylesheets.
- Verify default namespace declarations are isolated per style element.
- Verify rule ordering remains stable across stylesheet boundaries.
- Keep CSS regression tests in root `css_test.go`.

## Progress

- [x] Audit `collectCSSRules`: each style element is parsed with a fresh `parseCSS` call; accumulated rule count supplies source order.
- [x] Add four document-level tests in root `css_test.go` (`c876be5`): prefix isolation, default namespace isolation, cross-stylesheet cascade order, and malformed/empty stylesheet recovery.
- [x] No integration defect was exposed by the regression design; `collectCSSRules` already starts an independent parser environment per style element while continuing global rule order.
- [ ] Record exact-head Go CI, CSS fuzz, full tests, and vet. Go CI [50419077683](https://github.com/jilieryuyi/go-headless/actions/runs/50419077683) is queued; CSS fuzz [50419077722](https://github.com/jilieryuyi/go-headless/actions/runs/50419077722) is in progress. Full tests and vet have not been independently run. CI does not block Stage 403.

## Status

IMPLEMENTED; VALIDATION PENDING.
