# Stage 590 — Namespaced attribute operators

## Goal
Verify attribute matching operators are constrained to the selected namespace when multiple attributes share the same local name.

## Scope
- Exact (`=`), token (`~=`), language-prefix (`|=`), prefix (`^=`), suffix (`$=`), and substring (`*=`) operators.
- Named, wildcard, and empty namespace selectors.
- Ensure no operator cross-matches same-local-name attributes from another namespace.
- Keep tests in root `css_test.go`; production changes require a demonstrated defect.

## Progress
- [x] Reviewed attribute operator matching and namespace filtering behavior.
- [x] Added `TestCSSNamespacedAttributeValueOperators` to root `css_test.go`.
- [x] Covered all six operators against the xlink-namespaced `data` attribute.
- [x] Covered wildcard namespace token matching and empty-namespace exact matching on a separate unnamespaced attribute sharing the same local name.
- [x] Covered negative exact-value cases proving named namespace selectors do not cross-match same-local-name attributes in other namespaces.
- [x] Asserted computed-style declarations for each positive case.
- [x] The wildcard multi-attribute case exposed an implementation defect: matching returned false at the first same-local-name attribute whose value failed, without checking later namespace-eligible attributes.
- [x] Fixed the matcher to continue scanning eligible attributes until one value matches; production fix commit: `a5bb398d114cc364fe6988239ee956140e0d3062`.
- [x] Test commit: `ad9b47552b501836bba1af7b64e26039469a68d4`.
- [ ] Record exact-head Go/CSS Fuzz CI completion and local focused/full Go tests plus vet when an execution environment is available. CI failures/queue delays do not block Stage 591.

## Acceptance
- Operators inspect only attributes permitted by the selector's namespace prefix.
- Wildcard namespace can match any matching local-name attribute.
- Empty namespace matches only unnamespaced attributes.
- Matching flags and operator semantics remain unchanged.

## Status
REGRESSION TEST AND PRODUCTION FIX COMMITTED; CI/LOCAL TEST VALIDATION PENDING.


## CI snapshot
- Go [50451385695](https://github.com/jilieryuyi/go-headless/actions/runs/50451385695): queued.
- CSS relative-selector Fuzz [50451385722](https://github.com/jilieryuyi/go-headless/actions/runs/50451385722): queued.
- Exact-head validation remains pending; CI delay does not block Stage 591.
