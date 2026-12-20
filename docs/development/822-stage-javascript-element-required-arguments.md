# Stage 822 — JavaScript Element method required-argument semantics

**Status: implementation and regression tests committed; verification pending**

## Context

Stage 821 corrected required-argument handling for JavaScript DOMTokenList methods. The same bridge pattern exists on Element methods: absent arguments are currently converted through Goja's Argument accessor and can be interpreted as the literal string "undefined" or a null-like node instead of producing a JavaScript TypeError.

## Scope

- Require one argument for appendChild, removeChild, getAttribute, hasAttribute, removeAttribute, querySelector, querySelectorAll, getElementsByTagName, and getElementsByClassName.
- Require two arguments for setAttribute.
- Keep zero-argument Element.remove() valid.
- Throw TypeError before invoking the underlying DOM operation.
- Add Page.Eval regressions in root page_test.go.

## Acceptance criteria

- [ ] Missing required arguments produce JavaScript TypeError for each bridged Element method.
- [ ] Rejected calls do not create attributes, mutate the DOM, or emit OnChange.
- [ ] Valid remove() and normal method calls retain current behavior.
- [ ] Tests stay beside Page/JavaScript integration code in root page_test.go.
- [ ] Record test and exact-head CI outcomes without blocking subsequent development.

## Execution plan

1. Reuse the Stage 821 bridge-local argument guard for Element methods.
2. Add table-driven JavaScript integration coverage for missing-argument boundaries and no-mutation behavior.
3. Run focused/full/race tests and vet where available; inspect exact-head Actions independently.
4. Update stage, master plan, and roadmap checkpoints.

## Progress log

- 2026-12-20: Audited `javascript.go`; Element bridge methods currently read required parameters without checking call arity. `Element.remove()` is intentionally argument-free.


## Implementation checkpoint

- Regression tests: [ea63f67](https://github.com/jilieryuyi/go-headless/commit/ea63f67ca2fc1685633ec13b09972e6b9307e517) in root page_test.go.
- JavaScript bridge fix: [1623469](https://github.com/jilieryuyi/go-headless/commit/162346959f953918d655dc20b396be66946b9515) in javascript.go.
- Tests cover missing arguments for all scoped Element methods, no mutation/notifications on rejected calls, and valid zero-argument Element.remove().
- Focused/full/race tests and vet have not yet been run locally; exact-head Actions verification pending. CI remains non-blocking.


### Follow-up

- Improved the shared argument-error message formatting using fmt.Sprintf; commit [8b52092](https://github.com/jilieryuyi/go-headless/commit/8b52092677695225c53cd111629865f3f003d84f).
