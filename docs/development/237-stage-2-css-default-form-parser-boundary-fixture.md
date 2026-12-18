# Stage 237 — CSS default button parsed-form boundary fixture

## Goal

Align the nested-form default-button regression with the actual HTML5 parser tree produced from malformed nested form markup.

## Plan and progress

- [x] Inspect Stage 235 CI logs and isolate the remaining :default assertion.
- [x] Confirm the HTML5 parser ignores a nested form start tag rather than preserving a nested form element in this malformed input.
- [x] Correct the fixture expectation: the first submit-capable button in the parsed outer form remains the sole default button.
- [x] Reconcile the assertion list after CI exposed an inverted expectation; #outer-default is positive and #outer-later is negative.
- [x] Keep the test in root css_test.go and retain explicit independent-form coverage.
- [x] Ubuntu and Windows passed tests/vet on the previous fixture revision, exposing the inverted expectation.
- [ ] Re-run CI on corrected fixture commit bf9b8d79128111f0858767e0b90fec0fc741bbcb; macOS result on prior run remains queued.

## Scope and limitations

- Test correction only; do not change the HTML5 parser or imply support for invalid nested form ownership.
- Explicit form= ownership and the complete HTML form-owner algorithm remain out of scope.
- CI failures remain validation feedback and do not stop development.

## Baseline

- Stage 235 CI run 50289233933 failed on Ubuntu and Windows after the numeric range composition assertion was resolved; the remaining failure was the outer-default nested-form fixture expectation.
- The same run still used the pre-Stage-236 checked fixtures because its source commit preceded the fixture correction.

## Commits

- Plan: a393862855d6ecc71b00f54c8a5f6db85704a929.
- Test correction: 85dc645b012ee11c005cf054f05c410962ed296b.
- Verification: run 50289453012; Ubuntu passed, Windows in progress, macOS queued.
