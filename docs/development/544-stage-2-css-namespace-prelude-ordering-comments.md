# Stage 544 — Namespace prelude ordering across comment-bearing at-rules

## Goal
Verify comment removal does not change the stylesheet prelude state machine for `@import`, `@namespace`, and other at-rules.

## Scope
- Confirm a comment-separated `@import` remains in the import prelude and permits a subsequent namespace declaration.
- Confirm a non-ignored block at-rule before `@namespace` closes the namespace prelude even when comments occur in its header.
- Confirm namespace declarations remain stylesheet-local and only valid prelude declarations affect qualified selectors.
- Keep all CSS regressions in root `css_test.go`; change production code only if a test demonstrates incorrect behavior.

## Progress
- [x] Inspected `parseCSS` prelude state transitions for charset, import, namespace, and block at-rules.
- [x] Added a comment-separated `@import` followed by a valid `@namespace` declaration.
- [x] Added a comment-bearing block at-rule case proving later namespace declarations are ignored.
- [ ] Fix a production defect only if demonstrated.
- [x] Exact-head Go run [4698](https://github.com/jilieryuyi/go-headless/actions/runs/50445825867) was queued at last check.
- [x] Exact-head CSS Fuzz run [782](https://github.com/jilieryuyi/go-headless/actions/runs/50445825889) was queued at last check.
- [ ] Complete cross-platform and Fuzz validation; failures or queue delays do not block Stage 545.

## Acceptance
- Valid imports followed by namespace declarations bind the expected namespace.
- Namespace declarations after a disallowed block at-rule are ignored.
- Existing rules and stylesheet-local bindings remain deterministic.

## Status
IMPLEMENTED; VALIDATION PENDING.
