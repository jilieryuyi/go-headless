# Stage 534 — Comment-aware selector specificity and cascade precedence

## Goal
Verify CSS comments do not change selector specificity or cascade precedence beyond their defined token-removal behavior, including nested functional pseudo-classes.

## Scope
- Compare specificity for selectors with comments adjacent to compound-selector boundaries against their comment-free equivalents.
- Verify :is(), :where(), :not(), and :has() argument specificity remains correct after comment removal.
- Add stylesheet cascade cases where equal-specificity rules are ordered by source order and higher-specificity functional selectors override lower-specificity rules.
- Verify comment-like text in quoted attribute and :lang() strings remains literal.
- Keep tests in root css_test.go; change production code only for a demonstrated defect.

## Progress
- [x] Inspected selectorSpecificity, maxCSSSelectorListSpecificity, and existing functional-selector cascade tests.
- [x] Added specificity equivalence tests for compound comments and nested `:is()`, `:where()`, `:not()`, and `:has()` arguments.
- [x] Added stylesheet cascade coverage for equal-specificity source-order behavior.
- [x] Verified a comment-bearing `:has()` selector retains its higher specificity and wins the cascade.
- [x] No production-code defect demonstrated; production code remains unchanged.
- [ ] Run focused/full Go tests and vet; exact-commit workflow lookup is pending.
- [ ] Inspect exact-commit Go and CSS Fuzz CI; failures/queue delays do not block Stage 535.

## Status
IMPLEMENTED; VALIDATION PENDING.
