# Stage 549 — Default namespace propagation through nested nth-child filters

## Goal
Verify a stylesheet's default element namespace is consistently propagated through `:nth-child()` / `:nth-last-child()` `of` selector lists, including nested functional pseudo-classes.

## Scope
- Exercise `:nth-child(2 of :is(rect))` with HTML and foreign-namespace siblings interleaved.
- Exercise `:nth-last-child(1 of :where(rect))` to cover reverse counting and nested functional filters.
- Verify default element namespace filtering applies to type selectors in the `of` clause, while attribute-only filters remain namespace-agnostic as required.
- Keep all CSS regressions in root `css_test.go`; change production code only if a test demonstrates a defect.

## Progress
- [x] Inspected `matchesCSSNthPseudo` and confirmed namespace/default-namespace context is copied into `of` selector candidates.
- [x] Added stylesheet-level cases with interleaved HTML and SVG siblings for nested `:is()` / `:where()` filters.
- [x] Added an attribute-only `of` filter control proving it counts matching attributes across namespaces.
- [x] No production-code defect demonstrated; existing default namespace propagation is retained.
- [ ] Run focused/full Go tests and vet; inspect exact-head Go and CSS Fuzz runs.
- [ ] Continue Stage 550 regardless of CI queue/failure.

## Acceptance
- Nested `:is()` / `:where()` filters inherit the stylesheet default namespace.
- HTML siblings do not contribute to the index of unprefixed type selectors when a default namespace is active.
- Attribute-only filters do not accidentally inherit the element default namespace.

## Status
IMPLEMENTED; VALIDATION PENDING.

## Source correction
The newly added Go test initially contained an escaped raw-string delimiter from the write payload. It was corrected in a follow-up commit before CI validation.


## Latest exact-head CI
- Go run [4775](https://github.com/jilieryuyi/go-headless/actions/runs/50446746999): Ubuntu and Windows were running; macOS was queued at last check.
- CSS Fuzz run [795](https://github.com/jilieryuyi/go-headless/actions/runs/50446747010) was running at last check.
- Continue subsequent stages regardless of queue or failure.
