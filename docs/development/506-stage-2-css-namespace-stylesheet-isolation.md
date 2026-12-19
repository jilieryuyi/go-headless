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
- [x] Go [50437478202](https://github.com/jilieryuyi/go-headless/actions/runs/50437478202) still reports a concentrated namespace failure group: URL-function escaped names/lookalikes, leading-hyphen prefixes, prefix/default binding isolation, malformed/empty stylesheet contamination, SVG/MathML matching, and namespace-aware cascade ordering.
- [ ] Add minimal parser and stylesheet-isolation regressions.
- [ ] Implement the smallest namespace parser/scope correction.
- [ ] Record exact-head Go/CSS Fuzz results.

## Status

PLANNED.
