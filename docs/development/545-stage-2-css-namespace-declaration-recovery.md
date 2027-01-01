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
- [x] Exact-head Go run [4698](https://github.com/jilieryuyi/go-headless/actions/runs/50445825867) was queued at last check.
- [x] Exact-head CSS Fuzz run [782](https://github.com/jilieryuyi/go-headless/actions/runs/50445825889) was queued at last check.
- [ ] Complete cross-platform and Fuzz validation; failures or queue delays do not block Stage 546.

## Acceptance
- Invalid declarations do not create a usable namespace binding.
- Repeated valid declarations have deterministic last-declaration behavior.
- Namespace matching is verified against distinct URI values.

- [x] Exact-head Go run [4733](https://github.com/jilieryuyi/go-headless/actions/runs/50446206126) was queued on Ubuntu, Windows, and macOS at last check.
- [x] Exact-head CSS Fuzz run [786](https://github.com/jilieryuyi/go-headless/actions/runs/50446206154) was in progress at last check.
- [ ] Complete cross-platform and Fuzz validation; failures/queue delays do not block the next stage.

## Status
IMPLEMENTED; VALIDATION PENDING.


## Latest exact-head CI
- Go run [4775](https://github.com/jilieryuyi/go-headless/actions/runs/50446746999): Ubuntu and Windows were running; macOS was queued at last check.
- CSS Fuzz run [795](https://github.com/jilieryuyi/go-headless/actions/runs/50446747010) was running at last check.
- Continue subsequent stages regardless of queue or failure.
