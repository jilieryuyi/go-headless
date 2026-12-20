# Stage 852 — Test262 default sta.js harness support

**Status: implementation and colocated tests committed; verification pending**

## Goal

Add the small, pinned Test262 `sta.js` baseline required by ordinary test scripts, alongside Stage 851's baseline `assert.js`. Implement only the helpers present in the pinned upstream `sta.js` contract and keep raw tests free of all harness source.

## Upstream provenance

- Repository: https://github.com/tc39/test262
- Revision: `2d7b22ad527737bf5017469aacffb5fa7ba19c60`
- Source: `harness/sta.js`
- Preserve the upstream BSD notice and exact helper behavior in the project-maintained bounded subset.

## Scope and acceptance criteria

- [x] Archive this plan before implementation.
- [x] Inspect the pinned `harness/sta.js` source and current built-in include resolution.
- [x] Add a project-maintained `sta.js` subset with `Test262Error`, `Test262Error.thrower`, and `$DONOTEVALUATE`.
- [x] Load baseline `sta.js` before baseline `assert.js` for ordinary non-raw tests.
- [x] Preserve caller-supplied `Includes["sta.js"]` precedence and avoid duplicate explicit loading.
- [x] Keep raw tests free of both baseline files and reject raw tests declaring includes.
- [x] Add colocated tests for constructor/call behavior, thrower, $DONOTEVALUATE, caller override, baseline order, and single evaluation.
- [x] Update Test262 support documentation and pinned fixture notes.
- [ ] Run focused/full/race/vet checks where available and inspect exact-head Actions separately. CI does not block subsequent work.

## Design constraints

- Match only the exact pinned helper subset; do not claim the entire upstream `sta.js` harness or complete Test262 compatibility.
- Baseline order is `sta.js`, then `assert.js`, then explicit non-baseline includes.
- Caller-provided source overrides each corresponding built-in baseline.
- Do not change async/module/realm/agent support or the raw-test boundary.

## Verification record

GitHub source edits do not execute Go commands. Record only actual Go command output or completed exact-head Actions results. Queued workflows are not passes.


## Implementation progress

- [x] Added the pinned `sta.js` helper subset with its BSD notice.
- [x] Ordinary tests load `sta.js` before `assert.js`.
- [x] Caller-provided `sta.js` overrides the built-in source; explicit baseline includes are not evaluated twice.
- [x] Added colocated tests for `Test262Error`, `thrower`, `$DONOTEVALUATE`, caller override, ordering, and duplicate suppression.
- [x] Updated Test262 and fixture documentation.

## Verification record

GitHub source edits do not execute Go commands. Local `go test`, `go test -race`, and `go vet` have not been run in this environment.

- Exact tested HEAD: `9d1643a1812feb287ee87bafe6a8d0217fe749de`.
- Exact-head Go Actions run: [50589838997](https://github.com/jilieryuyi/go-headless/actions/runs/50589838997), status `queued`, conclusion `null`.
- Verification remains pending. A queued workflow is not a pass and does not block independent subsequent work.
