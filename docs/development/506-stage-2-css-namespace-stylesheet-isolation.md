# Stage 506 — Isolate CSS namespace parsing and stylesheet environments

## Goal

Address the large, coherent namespace-related CI failure group. Correct @namespace prefix and URL-function token parsing, then ensure namespace bindings are scoped to each embedded stylesheet so malformed/empty sheets or earlier bindings cannot contaminate later sheets or cascade order.

## Planned changes

- Audit @namespace parsing, CSS function-name decoding, and stylesheet collection in parseCSS / collectCSSRules.
- Reproduce one escaped url() function-name case and one cross-stylesheet prefix-isolation case.
- Validate namespace prefixes, including leading-hyphen and escaped-prefix edge cases.
- Keep namespace bindings local to each stylesheet while preserving global cascade source order across sheets.
- Keep tests in root css_test.go, beside css.go.
- Track exact-head Go and CSS Fuzz CI; failures do not block Stage 507.

## Progress

- [x] Stage 504 deferred property-specific grammar validation for structurally valid var() declarations.
- [x] Stage 505 fixed namespace prefix escape terminators and corrected escaped URL-function fixtures.
- [x] Confirmed `collectCSSRules` invokes `parseCSS` independently for each style element, so prefix/default namespace maps remain stylesheet-local while `baseOrder` carries global cascade order.
- [x] Confirmed `:not()` selector lists remain unforgiving at parse time; adjusted the namespace functional-list regression to expect malformed `:not()` branches to be rejected while forgiving `:is()` / `:where()` remain accepted.
- [x] Updated namespace isolation tests to assert initial black/transparent values rather than treating modeled initial values as selector matches.
- [x] Go [50438696144](https://github.com/jilieryuyi/go-headless/actions/runs/50438696144) no longer reports stylesheet namespace isolation, SVG/MathML cross-match, or namespace functional-selector failures. The remaining failures are unrelated comment/var tests.

## Status

TARGETED NAMESPACE ISOLATION AND SELECTOR REGRESSIONS PASS.
