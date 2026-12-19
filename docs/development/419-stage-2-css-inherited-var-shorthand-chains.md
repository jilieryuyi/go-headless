# Stage 419 — CSS inherited custom-property chains in shorthand substitution

## Goal

Verify that variable-backed shorthand expansion consumes the final computed custom-property value across multi-hop references and inheritance, and that a locally invalid winning custom property follows the established inherited/invalid recovery rules without disturbing competing longhands.

## Planned changes

- Test a two-hop custom-property chain feeding a box-model shorthand.
- Test a child consuming a parent-defined chain through inheritance.
- Test a child-local invalid winning custom property and a shorthand fallback.
- Test independent longhand cascade against the expanded shorthand.
- Keep tests in root `css_test.go`; modify implementation only for a reproduced defect.

## Progress

- [x] Reviewed custom-property resolution order, cycle invalidation, and deferred shorthand expansion in `css.go`.
- [x] Add `TestCSSVarBackedShorthandResolvesMultiHopAndInheritedCustomPropertyChains` in root `css_test.go` (`cbc2aa4`), covering parent-inherited two-hop references, local two-hop references with longhand competition, and invalid local dependency recovery through shorthand fallback.
- [x] Source audit found the resolver canonicalizes custom-property chains before deferred shorthand expansion; no implementation defect was demonstrated, so no speculative code change was made.
- [ ] Go CI [50421797231](https://github.com/jilieryuyi/go-headless/actions/runs/50421797231) and CSS fuzz [50421797215](https://github.com/jilieryuyi/go-headless/actions/runs/50421797215) are queued for test commit `cbc2aa4`. Local Go tests/vet have not been run. CI does not block Stage 420.

## Status

IMPLEMENTED; VALIDATION PENDING.
