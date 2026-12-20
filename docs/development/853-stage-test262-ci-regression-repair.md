# Stage 853 — Test262 harness baseline and migrated-engine CI regression repair

**Status: plan archived; implementation in progress; exact-head verification pending**

## Goal

Repair the CI regressions exposed after Stage 852 while preserving the project-owned `js/` engine and the Test262 baseline contract. Keep tests beside the module they exercise.

## Scope and acceptance criteria

- [x] Archive this stage plan before implementation.
- [x] Inspect exact `main` HEAD, Stage 851/852 records, and exact-head CI logs.
- [ ] Replace stale external `github.com/dop251/goja` test import with the in-repository `js` package.
- [ ] Align assertion tests with Stage 851's implicit non-raw `assert.js` baseline.
- [ ] Correct missing-include regression fixture to use a non-baseline include.
- [ ] Correct runtime-negative assertion to check the structured expected-error result.
- [ ] Normalize the single line ending after Test262 frontmatter so the JavaScript body starts at the first source line; cover LF and CRLF.
- [ ] Keep all Test262 tests in `js/*_test.go` beside the Test262 implementation.
- [ ] Update roadmap and master plan with CI findings, repair progress, and next stage.
- [ ] Inspect exact-head CI; failed/queued checks do not block further implementation.

## Evidence and diagnosis

Exact starting HEAD: `4ca9b500615b4f613124a2bde77534748e8c4afb`.

Exact-head Actions run: [50589859989](https://github.com/jilieryuyi/go-headless/actions/runs/50589859989). Linux, macOS, and Windows all failed in `go test ./...`; vet was skipped. The Linux log identified:
- root package setup failure because `document_test.go` still imports removed external module `github.com/dop251/goja`;
- stale tests asserting that baseline `assert.js` is not implicit / should be unavailable, contrary to Stage 851;
- a runtime-negative test expecting the old reason text although the matcher correctly reports the actual error instance;
- frontmatter extraction retaining the newline immediately after `---*/`, contrary to the parser test's source-body contract.

These are independent repair targets; CI failure is recorded evidence, not a reason to pause development.

## Design constraints

- Do not restore an external Goja dependency. The project-maintained engine remains `github.com/jilieryuyi/go-headless/js`.
- Keep the Stage 851/852 ordinary-test baseline order (`sta.js`, then `assert.js`); raw tests receive neither.
- Do not mark exact-head CI as passing until all required jobs complete successfully.
- Keep parser behavior explicit and test LF and CRLF without trimming meaningful JavaScript whitespace beyond the one delimiter-adjacent line ending.

## Implementation progress

- [x] Stage plan and failure evidence archived.
- [ ] Code and regression tests.
- [ ] Roadmap/master-plan synchronization.
- [ ] Exact-head CI follow-up and verification record.

## Verification record

No local Go command has been run in this environment. The starting exact-head CI run failed on all three operating systems; details are linked above. Verification of this stage remains pending.
