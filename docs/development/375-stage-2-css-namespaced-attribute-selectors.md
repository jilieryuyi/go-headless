# Stage 375 — CSS namespace-qualified attribute selectors

## Goal

Implement namespace-aware CSS attribute selectors without regressing existing attribute operators, escaped names, or HTML / foreign-content attribute-name matching.

## Audit findings

- `parseCSSAttributeSelector` currently parses one unqualified attribute name and treats `|=` as the dash-match operator.
- `matchesCSSAttributeSelector` has no stylesheet namespace context and currently compares decoded attribute names without an explicit namespace constraint.
- `x/net/html` represents namespaced attributes through `xhtml.Attribute.Namespace`; HTML foreign-content parsing may use conventional namespace labels such as `xlink` / `xml`, so URI-to-node-namespace handling must be explicit and tested rather than assumed.
- Stage 374's selector parser now recognizes a namespace pipe only in a leading type-selector name. Attribute selector parsing must handle namespace pipes inside brackets without confusing them with `|=`.

## Planned changes

- Extend attribute-selector parsing to distinguish `prefix|attr`, `*|attr`, and `|attr` from the `|=` operator.
- Resolve prefixes using the containing stylesheet rule's namespace snapshot; unresolved prefixes must not match.
- Define matching semantics for no-namespace attributes, wildcard namespaces, and known `x/net/html` namespace labels; preserve support for direct DOM nodes whose attribute namespace is stored as a URI.
- Keep unqualified attribute selectors in the no-namespace attribute namespace; default element namespaces must not implicitly qualify attributes.
- Propagate stylesheet namespace context into attribute selectors nested in `:not()`, `:is()`, `:where()`, and `:has()`.
- Add colocated tests in `css_test.go` for namespace-qualified attributes, mixed namespace elements, `|=` coexistence, escaped pipes, and HTML / SVG / MathML cases.
- Run exact-head Go CI and CSS fuzzing; CI failures or queued jobs do not block Stage 376.

## Progress

- [x] Audit existing attribute parser and matcher.
- [x] Define and implement attribute namespace parsing and resolution (23f2ad0, scanner correction 6ff8c5e).
- [x] Add colocated namespace-qualified attribute selector regressions in css_test.go (d559024).
- [ ] Verify exact-head cross-platform Go CI and CSS fuzzing.
- [ ] Update plan, roadmap, and this record with exact commits and validation.

## Status

IN PROGRESS; namespace-qualified attribute selector parsing and matching are committed. Exact-head Go CI is running.


## Substage 375A — attribute namespace parsing and matching

- Parse and normalize prefix|attr, *|attr, and |attr independently from the existing |= dash-match operator.
- Resolve explicit prefixes against the stylesheet rule's namespace snapshot; unqualified and explicit-empty attribute selectors match no-namespace attributes, while wildcard prefixes match any attribute namespace.
- Map the conventional xlink, xml, and xmlns labels used by x/net/html to their standard namespace URIs, while also accepting exact URI values on direct DOM attributes.
- Keep escaped pipes as part of ordinary attribute names and preserve existing attribute value operators.
- Add colocated tests for namespace aliases, wildcard/no-namespace behavior, value matching, |= coexistence, and escaped attribute-name pipes (d559024).
- Exact-head Go CI run 50333553461 is in progress; Stage 374 corrected Go CI 50332867030 passed Ubuntu and Windows, macOS remains queued; CSS fuzz run 50332867179 is still in progress.


## Follow-up validation

- Stage 375 namespace attribute tests and Stage 374 specificity regression tests are both included in the latest exact-head Go run `50334161437` (Ubuntu / Windows running, macOS queued) and CSS fuzz run `50334161575`.


## Validation update

- Exact-head Go CI `50333939912`: Ubuntu and Windows passed `go test ./...` and `go vet ./...`; macOS remains queued.
- CSS fuzz `50333940193` completed successfully.
- Latest combined run after namespace ordering and specificity follow-ups: Go `50334611631`, CSS fuzz `50334611617`.


- Latest validation update: Go run `50334611631` passed Ubuntu and Windows; macOS remains queued. CSS fuzz run `50334611617` remains in progress.
