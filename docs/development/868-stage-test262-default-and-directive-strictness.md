# Stage 868 — Preserve default and directive strictness semantics

**Status: regression tests committed; exact-head verification pending**

## Context

Stage 867 added direct execution regressions for the Test262 `onlyStrict` and `noStrict` flags. Its acceptance criteria explicitly leave the default script mode unchanged. The executor compiles with strict mode disabled unless `onlyStrict` is present, while JavaScript's own `"use strict"` directive must continue to activate strict semantics. These boundaries deserve independent regression coverage so a future executor refactor cannot accidentally make all Test262 scripts strict or suppress source directives.

## Goals and acceptance criteria

- [x] Add a regression proving a Test262 script without strictness flags retains ordinary sloppy-script `this` binding.
- [x] Add a regression proving a source-level `"use strict"` directive still enforces strict `this` binding when no Test262 strictness flag is present.
- [x] Keep the tests beside the JS Test262 executor in the `js` package.
- [ ] Do not change executor behavior unless a regression exposes a defect.
- [ ] Record focused test and exact-head CI evidence; queued/failed CI does not block the next stage.

## Progress

- Regression tests: `js/test262_executor_strictness_test.go` committed in `8442c0d54ba4ba762191d1b888d29002c9789d4a`.
- Production executor unchanged.
- Local focused test execution was not available in this GitHub-only editing session; no local pass is claimed.
- GitHub Actions run [50693508631](https://github.com/jilieryuyi/go-headless/actions/runs/50693508631) for the test commit is **queued**; combined status currently has no completed checks.

## Implementation outline

1. Archive this plan and register Stage 868 in the master plan and roadmap.
2. Add focused executor tests in `js/test262_executor_strictness_test.go`.
3. Run the focused Go package tests if an execution environment is available; otherwise record the limitation honestly.
4. Update this record and roadmap with the exact commit and CI state.

## Constraints

- Do not automatically inject strict mode into tests without `onlyStrict`.
- Do not strip or rewrite source directive prologues.
- Do not claim full Test262 strict-mode conformance from these narrow mode-selection regressions.
- Keep working directly on `main`; do not create a feature branch.
