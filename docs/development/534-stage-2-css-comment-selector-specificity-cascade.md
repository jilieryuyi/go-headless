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
- [x] Exact-commit Go run [4587](https://github.com/jilieryuyi/go-headless/actions/runs/50443507816): Ubuntu and Windows passed; macOS remained queued at last check.
- [x] Exact-commit CSS Fuzz run [759](https://github.com/jilieryuyi/go-headless/actions/runs/50443507843) was in progress at last check.
- [ ] Complete macOS and CSS Fuzz validation.

## Status
IMPLEMENTED; VALIDATION PENDING.
