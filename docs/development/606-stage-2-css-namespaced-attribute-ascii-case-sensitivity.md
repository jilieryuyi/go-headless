# Stage 606 — Namespaced attribute ASCII case-sensitivity

**Status: PLANNED**

## Objective
Verify that namespace-qualified attribute matching preserves case-sensitive attribute names and applies the CSS `i` flag as ASCII-only case-insensitive value comparison, while `s` and the default remain sensitive.

## Plan
- [ ] Audit the existing namespace-qualified attribute matching branch and current flag handling.
- [ ] Add colocated tests in root `css_test.go` for ASCII case variants, non-ASCII case variants, explicit `i`/`s` flags, and case-sensitive namespaced attribute names.
- [ ] Assert original and parse/serialize/parse selectors preserve matching, specificity, and computed style.
- [ ] Change production behavior only if a reproducible standards-subset defect is demonstrated.
- [ ] Record focused/full tests, vet, and exact-head Go/CSS Fuzz CI; CI failure or queue delay does not block Stage 607.

## Constraints
- Work directly on `main`.
- Keep CSS tests together in root `css_test.go`.
- Update the aggregate plan and roadmap as progress changes.
