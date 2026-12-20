# Stage 823 — JavaScript Document method required-argument semantics

**Status: planned; implementation not started**

## Context

Stages 821–822 added explicit required-argument checks to DOMTokenList and Element bridge methods. The Document bridge in `javascript.go` has the same unchecked argument access for createElement and query/lookup methods.

## Scope

- Require one argument for createElement, getElementById, querySelector, querySelectorAll, getElementsByTagName, and getElementsByClassName.
- Throw JavaScript TypeError before invoking the Go DOM API.
- Keep the Document title property setter semantics unchanged.
- Add Page.Eval regressions in root page_test.go; verify no DOM changes or notifications on rejected calls.

## Acceptance criteria

- [ ] All scoped Document methods throw TypeError when their required argument is omitted.
- [ ] Missing arguments do not create or mutate elements and do not emit OnChange.
- [ ] Valid document lookup and createElement calls remain functional.
- [ ] Tests remain colocated in root page_test.go.
- [ ] Exact-head CI and local validation are recorded independently; CI does not gate further work.

## Execution plan

1. Reuse the bridge-local required-argument helper in jsDOMBridge.install.
2. Add Page.Eval integration coverage for all six methods and valid createElement behavior.
3. Run focused/full/race tests and vet where available; inspect exact-head Actions.
4. Update stage, master plan, and roadmap checkpoints.

## Progress log

- 2026-12-20: Audited Document bridge; six methods read required arguments without checking call arity. The title property setter is intentionally outside this method-arity scope.
