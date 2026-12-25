# Stage 515 — Namespace-qualified attribute filters inside structural :has() candidates

## Goal

Verify that attribute namespace bindings remain intact when attribute selectors are evaluated inside :nth-child(of ...) filters that themselves occur in :has() relative selectors.

## Scope and decisions

- Add regression tests beside css.go in root css_test.go.
- Cover xlink-qualified attributes inside direct and nested :is() / :not() filter lists.
- Distinguish xlink, unnamespaced, and unrelated-namespace attributes with the same local attribute name.
- Verify positive and negative :has() matches and sibling filter positions.
- Add specificity assertions for the nested selector composition.
- Modify production code only if a focused test demonstrates a defect.
- CI failures or delays do not block Stage 516.

## Verification

- Run focused/full Go tests and vet when local execution is available.
- Track exact-head Go matrix and CSS selector fuzz workflow.

## Status

IMPLEMENTED; VALIDATION PENDING.

- [x] Add :has() + :nth-child(of [namespace|attribute]) regression tests in root css_test.go.
- [x] Cover direct [xlink|href], nested :is() and :not() filters, and distinguish xlink, unnamespaced, and unrelated attribute namespaces.
- [x] Verify positive/negative matching, sibling filter positions, and composed specificity.
- [ ] Run focused/full Go tests and vet where available.
- [x] Triggered exact-head Go [50440296072](https://github.com/jilieryuyi/go-headless/actions/runs/50440296072) for test commit `48d96829d0adbb1dcef9fb14d4cd9b9a04654aef`; Ubuntu passed; Windows in progress and macOS queued at last check. Await remaining platform results.
