# Stage 397 — CSS namespace bindings in functional and relative selectors

## Goal

Verify that stylesheet namespace bindings propagate consistently through nested selector functions and relative selector matching.

## Planned changes

- Cover namespace context in `:is()`, `:where()`, and `:not()`.
- Cover namespace context in `:has()` relative child selectors.
- Cover namespace context in `:nth-child(An+B of selector-list)`.
- Fix the Stage 396 fuzz workflow compile failure caused by a duplicate test function declaration.
- Keep all CSS tests colocated in root `css_test.go`.

## Progress

- [x] Inspect functional pseudo-class implementation and existing namespace-context propagation.
- [x] Inspect Stage 396 fuzz failure logs; root cause was duplicate declaration of `TestCSSNamespaceQualifiedAttributeSelectors` in `css_test.go`, not a fuzz-discovered crash.
- [x] Rename the newly added duplicate test to `TestCSSNamespaceWildcardAttributeSelectorMatrix`.
- [x] Add functional-selector integration coverage for `:where()`, `:is()`, `:has()`, and namespace-filtered `:nth-child(... of ...)` in `css_test.go`.
- [ ] Verify exact-head Go CI and CSS fuzz on the corrective commit; previous Stage 396 fuzz run [50417880416](https://github.com/jilieryuyi/go-headless/actions/runs/50417880416) failed at compile time due to the duplicate declaration. CI does not block Stage 398.
- [ ] Record focused namespace tests, `CGO_ENABLED=0 go test ./...`, and `CGO_ENABLED=0 go vet ./...` when execution evidence is available.

## Status

IMPLEMENTED; VALIDATION PENDING.
