# Stage 852 — Test262 default sta.js harness support

**Status: plan archived; implementation in progress**

## Goal

Add the small, pinned Test262 `sta.js` baseline required by ordinary test scripts, alongside Stage 851's baseline `assert.js`. Implement only the helpers present in the pinned upstream `sta.js` contract and keep raw tests free of all harness source.

## Upstream provenance

- Repository: https://github.com/tc39/test262
- Revision: `2d7b22ad527737bf5017469aacffb5fa7ba19c60`
- Source: `harness/sta.js`
- Preserve the upstream BSD notice and exact helper behavior in the project-maintained bounded subset.

## Scope and acceptance criteria

- [ ] Archive this plan before implementation.
- [ ] Inspect the pinned `harness/sta.js` source and current built-in include resolution.
- [ ] Add a project-maintained `sta.js` subset with `Test262Error`, `Test262Error.thrower`, and `$DONOTEVALUATE`.
- [ ] Load baseline `sta.js` before baseline `assert.js` for ordinary non-raw tests.
- [ ] Preserve caller-supplied `Includes["sta.js"]` precedence and avoid duplicate explicit loading.
- [ ] Keep raw tests free of both baseline files and reject raw tests declaring includes.
- [ ] Add colocated tests for constructor/call behavior, thrower, $DONOTEVALUATE, caller override, baseline order, and single evaluation.
- [ ] Update Test262 support documentation and pinned fixture notes.
- [ ] Run focused/full/race/vet checks where available and inspect exact-head Actions separately. CI does not block subsequent work.

## Design constraints

- Match only the exact pinned helper subset; do not claim the entire upstream `sta.js` harness or complete Test262 compatibility.
- Baseline order is `sta.js`, then `assert.js`, then explicit non-baseline includes.
- Caller-provided source overrides each corresponding built-in baseline.
- Do not change async/module/realm/agent support or the raw-test boundary.

## Verification record

GitHub source edits do not execute Go commands. Record only actual Go command output or completed exact-head Actions results. Queued workflows are not passes.
