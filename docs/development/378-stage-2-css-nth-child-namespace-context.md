# Stage 378 — CSS namespace context in :nth-child() selector filters

## Goal

Ensure stylesheet namespace bindings are applied consistently to selectors inside the `of <selector-list>` clause of `:nth-child()` and `:nth-last-child()`.

## Audit findings

- Top-level selectors and the nested selector lists in `:not()`, `:is()`, `:where()`, and `:has()` receive stylesheet namespace context.
- `matchesCSSCompoundWithNamespaces` currently calls `matchesCSSNthPseudo` without forwarding the namespace map or default namespace.
- `matchesCSSNthPseudo` parses the `of` filter list and matches each sibling using selectors with empty namespace context.
- Therefore a filter such as `svg|rect` inside `:nth-child(1 of svg|rect)` cannot resolve the stylesheet's `svg` prefix, even though the same selector works at top level.
- Existing nth-child tests are colocated in root `css_test.go`; new coverage will be added there.

## Planned changes

- Pass namespace bindings and default namespace context from compound matching into nth pseudo matching.
- Apply that context to every parsed selector in the nth-child filter list before sibling matching.
- Cover both `:nth-child()` and `:nth-last-child()` with mixed HTML/SVG siblings and a stylesheet-style prefix map.
- Cover default-namespace behavior in an nth-child filter so unprefixed type selectors use the stylesheet default namespace.
- Preserve existing formula parsing, filter ordering, and specificity behavior.
- Run focused/full Go tests, vet, and CSS fuzzing; queued or failing CI will not block Stage 379.

## Progress

- [x] Audit nth-child filter matching and identify missing namespace propagation.
- [x] Thread namespace context through nth pseudo matching (`593f246`).
- [x] Add colocated mixed-namespace and default-namespace regression tests in `css_test.go` (`db77d56`).
- [ ] Verify focused/full tests, vet, exact-head CI, and CSS fuzzing. Go run [50414316870](https://github.com/jilieryuyi/go-headless/actions/runs/50414316870) and CSS fuzz run [50414316858](https://github.com/jilieryuyi/go-headless/actions/runs/50414316858) exposed three stale direct test-helper calls after the signature change. Fixed all three in `44df228`; fresh validation is pending.
- [ ] Update plan, roadmap, and this record with commits and validation.

## Status

IMPLEMENTATION AND COLOCATED REGRESSION TESTS COMMITTED; initial CI failure was a compile-time test-helper signature mismatch, fixed in `44df228`; fresh validation pending. Stage 377 validation remains independently tracked.
