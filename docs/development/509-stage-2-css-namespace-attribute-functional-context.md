# Stage 509 — Propagate namespace context through nested attribute selectors

## Goal

Verify that stylesheet namespace bindings survive nested functional pseudo-classes when selectors contain namespace-qualified attributes, and that the default namespace applies to element type selectors but not unprefixed attributes.

## Changes

- Add a colocated integration test for xlink-qualified attributes inside :is(), :where(), :not(), and :nth-child(... of ...).
- Cover both a namespaced xlink href attribute and an unnamespaced href attribute.
- Assert the default namespace constrains unprefixed type selectors without changing the namespace semantics of [href].
- Keep coverage in root css_test.go beside css.go.

## Validation

- Exact-head Go CI is triggered by the Stage 509 commit; platform and CSS Fuzz outcomes will be recorded in the plan.
- The latest Stage 508 run [50439259612](https://github.com/jilieryuyi/go-headless/actions/runs/50439204282) is still validating the escaped var() fixture and malformed-token expectation changes.
- Local Go execution is not available through the connected GitHub interface.

## Status

TARGETED TESTS PASS; macOS/CSS Fuzz validation pending. CI failures do not block Stage 510.

- [x] Exact-head Go run [50439309846](https://github.com/jilieryuyi/go-headless/actions/runs/50439309846): Ubuntu and Windows passed; macOS remained queued at last check.
- [ ] CSS Fuzz run [50439309808](https://github.com/jilieryuyi/go-headless/actions/runs/50439309808) is still running.
