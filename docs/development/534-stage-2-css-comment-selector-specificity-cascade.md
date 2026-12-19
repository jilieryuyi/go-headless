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
- [ ] Add comment-aware specificity equivalence and cascade regression tests.
- [ ] Fix any demonstrated production defect, if present.
- [ ] Run focused/full Go tests and vet.
- [ ] Inspect exact-commit Go and CSS Fuzz CI; failures/queue delays do not block Stage 535.
- [ ] Archive outcomes and update roadmap.

## Status
PLANNED.
