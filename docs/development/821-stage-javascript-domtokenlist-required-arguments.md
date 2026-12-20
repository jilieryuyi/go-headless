# Stage 821 — JavaScript DOMTokenList required-argument semantics

**Status: planned; implementation not started**

## Context

Stage 820 exposed a live JavaScript `classList` facade over the Go DOMTokenList. The bridge currently converts missing JavaScript arguments through Goja's `Argument` accessors, which can turn omitted required arguments into ordinary string/number values instead of Web API-style argument errors.

## Scope

- Require the first argument for `classList.contains(token)`, `toggle(token[, force])`, and `item(index)`.
- Require both arguments for `classList.replace(token, newToken)`.
- Preserve the valid zero-argument behavior of variadic `add()` and `remove()`.
- Preserve `toggle(token, undefined)` as an omitted force argument.
- Raise JavaScript `TypeError` for missing required arguments before any DOM mutation.
- Add Page.Eval integration regressions in root `page_test.go`, beside the Page/JavaScript bridge tests.

## Acceptance criteria

- [ ] Missing required arguments produce a JavaScript TypeError.
- [ ] Missing arguments do not mutate the class attribute or emit DOM changes.
- [ ] Valid add/remove no-op calls remain accepted.
- [ ] Explicit undefined toggle force retains the Stage 820 follow-up behavior.
- [ ] Tests and implementation are committed; verification status is recorded honestly.

## Execution plan

1. Add a small bridge-local required-argument guard and apply it only to methods with required Web API parameters.
2. Add colocated integration tests for each required-argument boundary and no-mutation behavior.
3. Run focused and full tests plus race/vet when a Go execution environment is available; inspect exact-head Actions independently.
4. Update this plan, the master development plan, and roadmap with commit/verification results. CI queue/failure must not stop the next increment.

## Progress log

- 2026-12-20: Audited Stage 820 bridge in `javascript.go`; found `contains`, `toggle`, `replace`, and `item` read absent arguments without checking arity. `add` and `remove` are variadic and intentionally remain valid with zero arguments.
