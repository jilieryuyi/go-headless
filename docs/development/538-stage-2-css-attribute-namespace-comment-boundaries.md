# Stage 538 — Comment boundaries in namespace-qualified attribute selectors

## Goal
Verify CSS comments adjacent to namespace separators in attribute selectors preserve qualified-name tokenization and namespace matching.

## Scope
- Cover comments between a namespace prefix and `|`, and between `|` and the local attribute name.
- Cover explicit empty, named, and wildcard namespace prefixes.
- Verify comments do not alter escaped literal pipes in attribute names.
- Exercise selector parsing, namespace binding resolution, and stylesheet cascade.
- Keep tests in root css_test.go; change production code only for a demonstrated defect.

## Progress
- [x] Inspected existing qualified, wildcard, empty, and escaped-pipe attribute namespace tests.
- [x] Added direct matching cases for comments before and after namespace separators.
- [x] Covered named, wildcard, and explicit empty namespace selectors.
- [x] Covered escaped literal pipes in unqualified attribute names.
- [x] Added computed-style cascade assertions for the matching namespaced attribute rules.
- [x] Kept all regression coverage in root `css_test.go`; no production defect has been demonstrated.
- [x] Corrected the explicit-empty-namespace fixture to retain an unqualified `href`, matching the existing selector contract.
- [x] Run 4628 exposed an adjacent pre-existing namespace fixture accidentally missing its unqualified `href`; restored that fixture in commit `b6b74bb`.
- [x] Exact-head Go run [4635](https://github.com/jilieryuyi/go-headless/actions/runs/50444909881): Ubuntu and Windows passed; macOS remained queued.
- [x] Exact-head CSS Fuzz run [770](https://github.com/jilieryuyi/go-headless/actions/runs/50444909800) was still running at last check.
- [ ] Complete macOS and CSS Fuzz validation; failures/queue delays do not block Stage 539.

## Status
IMPLEMENTED; VALIDATION PENDING.
