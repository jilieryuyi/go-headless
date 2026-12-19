# Stage 545 — Invalid and repeated namespace declaration recovery

## Goal
Verify invalid namespace declarations do not create partial prefix bindings and repeated valid declarations resolve deterministically.

## Scope
- Add a malformed but semicolon-terminated `@namespace` declaration with trailing tokens and verify it does not bind its prefix.
- Add repeated valid declarations for the same prefix, including comment adjacency, and verify the final binding is used by subsequent selectors.
- Keep tests in root `css_test.go`; change production code only if behavior violates the intended CSS parsing/recovery contract.

## Progress
- [x] Inspected namespace binding updates and invalid-declaration handling in `parseCSS` / `parseCSSNamespaceAtRule`.
- [x] Added a malformed declaration with trailing tokens and verified it does not bind the prefix.
- [x] Added repeated valid prefix declarations with a comment boundary and verified the final URI wins.
- [x] No production-code defect demonstrated; existing namespace map replacement and invalid-declaration handling are retained.
- [ ] Run focused/full Go tests and vet.
- [ ] Inspect exact-head Go and CSS Fuzz runs; failures or queue delays do not block Stage 546.

## Acceptance
- Invalid declarations do not create a usable namespace binding.
- Repeated valid declarations have deterministic last-declaration behavior.
- Namespace matching is verified against distinct URI values.

## Status
IMPLEMENTED; VALIDATION PENDING.
