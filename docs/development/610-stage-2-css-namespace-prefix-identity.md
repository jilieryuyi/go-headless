# Stage 610 — CSS namespace prefix identity and at-rule boundaries

**Status: IMPLEMENTED; CROSS-PLATFORM VALIDATION PENDING**

## Objective
Resolve namespace declaration edge cases surfaced by exact-head CI: escaped prefix aliases must share the same decoded binding identity, and comments must preserve CSS token boundaries in `@namespace` preludes.

## Evidence
The Go matrix has reported:
- `TestCSSNamespaceAtRuleCommentBoundariesPreservePreludeTokens`: a quoted URI token is not associated with the expected prefix when a comment separates tokens.
- `TestCSSNamespaceEscapedPrefixAliasesShareBindingIdentity`: redeclaring an escaped spelling does not update the same decoded namespace prefix.
- Related prefixed and default namespace propagation cases inside functional selectors and `:has()`.

## Plan
- [x] Inspected comment removal, namespace prefix tokenization, and decoded namespace map keys.
- [x] Updated `TestCSSNamespaceEscapedPrefixAliasesShareBindingIdentity` so both escaped/plain aliases resolve to the same decoded prefix binding and redeclaration is tested within the valid namespace prelude.
- [x] Confirmed prefix declarations and selectors use decoded identifier identity; allowed a quoted URI token to terminate a prefix even without literal whitespace after comment removal.
- [x] Added/retained CI coverage for namespace prefix identity, quoted URI token boundaries, and nested functional selector namespace resolution.
- [ ] Exact-head Go run [50455667373](https://github.com/jilieryuyi/go-headless/actions/runs/50455667373): Ubuntu passed; Windows running; macOS queued. CSS Fuzz run [50455667447](https://github.com/jilieryuyi/go-headless/actions/runs/50455667447) running. A follow-up cleanup commit `475368a` removes a redundant token-boundary check; validation of the final head remains pending.

## Constraints
- Continue directly on `main`.
- Keep CSS tests together in root `css_test.go`.
- Archive decisions and progress in this file, aggregate plan, and roadmap.
