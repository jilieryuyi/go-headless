# Stage 606 — Namespaced attribute ASCII case-sensitivity

**Status: IMPLEMENTED; VALIDATION PENDING**

## Objective
Verify that namespace-qualified attribute matching preserves case-sensitive attribute names and applies the CSS `i` flag as ASCII-only case-insensitive value comparison, while `s` and the default remain sensitive.

## Plan
- [x] Audited the existing namespace-qualified attribute matching branch: namespaced attribute names compare exactly, and the `i` flag folds ASCII value characters only.
- [x] Added `TestCSSNamespacedAttributeASCIICaseSensitivity` in root `css_test.go` for ASCII case variants, non-ASCII case variants, explicit `i`/`s` flags, and case-sensitive namespaced attribute names.
- [x] Asserted original and parse/serialize/parse selectors preserve matching, specificity, and computed style.
- [x] No defect demonstrated; existing ASCII-only behavior is preserved and no production code change was needed.
- [ ] Run focused/full Go tests and vet; inspect exact-head Go/CSS Fuzz CI for test commit `27209cb78d15998c6bd866eb41c3ed108fa823e1`. The commit-specific workflow query returned no runs and combined status has no completed checks at inspection; CI does not block Stage 607.

## Constraints
- Work directly on `main`.
- Keep CSS tests together in root `css_test.go`.
- Update the aggregate plan and roadmap as progress changes.
