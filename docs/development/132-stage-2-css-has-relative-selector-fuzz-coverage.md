# Stage 132 — Fuzz CSS `:has()` relative-selector matching

## Plan

The existing CSS fuzz target exercises stylesheet declarations and ordinary selector parsing, but does not drive the dedicated relative-selector parser and matcher used by `:has()`. Add a focused fuzz target that validates deterministic, panic-free matching for accepted relative selector lists against a small fixed DOM.

## Implementation

- Added `FuzzCSSHasRelativeSelectorNoPanic` to root `css_test.go`.
- Seeded leading child, descendant, adjacent-sibling, and general-sibling selectors, mixed selector lists, malformed combinators, nested functional syntax, and empty input.
- Parse relative selector lists before matching; malformed inputs are rejected by the parser and do not enter the matcher.
- Run each accepted selector list twice against the same anchor and assert deterministic results.
- Bound fuzz input to 64 KiB to keep individual fuzz cases manageable.
- Kept all CSS tests and fuzz targets together in root `css_test.go`.

## Verification

- Source commit: `e5eefb32904bd034080665b3c02513317eb4b8dc`.
- GitHub Actions run [50218843117](https://github.com/jilieryuyi/go-headless/actions/runs/50218843117) ran against the source commit: Ubuntu and Windows test/vet jobs completed successfully; macOS remained queued at the latest inspection.
- The CI workflow runs `CGO_ENABLED=0 go test ./...` and `CGO_ENABLED=0 go vet ./...` on all three operating systems. Ordinary tests execute the fuzz seed corpus; extended fuzzing still requires an explicit fuzz run.
- The follow-up documentation commit also triggered run [50218907256](https://github.com/jilieryuyi/go-headless/actions/runs/50218907256); its current status is not used as a substitute for the source-commit run.
- No performance or standards-conformance claim is made.

## Follow-up

Run `CGO_ENABLED=0 go test ./...` and `CGO_ENABLED=0 go vet ./...` on the exact commit across supported CI platforms. If the seed corpus passes, run a bounded fuzz session for `FuzzCSSHasRelativeSelectorNoPanic` and record any minimized regression cases in `css_test.go`.

## CI snapshot

GitHub Actions run [50218843117](https://github.com/jilieryuyi/go-headless/actions/runs/50218843117) was created for the source commit. At the latest inspection, Ubuntu and Windows jobs were in progress and macOS was queued. No platform is marked passed until its job completes successfully.

## Latest CI check

At the latest recheck, run 50218843117 still showed Ubuntu and Windows successful and macOS queued. The same macOS queue condition remains on the earlier Stage 131 run 50218408462; neither run is considered fully green until macOS completes.

## Bounded fuzz automation

Added `.github/workflows/css-has-fuzz.yml` in commit `e49a8be84980fba93a66b00ca9881e59b723bff0`.

- Runs on pushes and pull requests that change the CSS matcher/test or Go module inputs, and supports manual dispatch.
- Uses Go 1.23.x with `CGO_ENABLED=0` and `GOMAXPROCS=2`.
- Executes the dedicated fuzz target for 30 seconds with a five-minute job timeout.
- This workflow commit has been pushed; its run result must be checked before treating extended fuzzing as passed.

## Workflow execution status

The bounded fuzz workflow was automatically started by the workflow-file push: [run 50219070471](https://github.com/jilieryuyi/go-headless/actions/runs/50219070471). Checkout and Go setup completed; the 30-second fuzz step was still running at the latest inspection. Do not treat this as a pass until the run completes successfully.

The regular CI run for the source commit, [50218843117](https://github.com/jilieryuyi/go-headless/actions/runs/50218843117), still has successful Ubuntu and Windows jobs while macOS remains queued.

## Nested functional-selector seed

Extended the fuzz seed corpus in commit `be7776392b0263c9edb0d2de3daaf83e17d0d7ba` with a nested `:has(:has(:has(.target)))` case. This drives recursive functional-pseudo matching from the relative-selector path, complementing the existing single-level nested functional seed. The new source commit triggers the path-filtered bounded fuzz workflow again; its result remains pending until Actions completes.

## Completed bounded fuzz run

The first bounded run, [50219070471](https://github.com/jilieryuyi/go-headless/actions/runs/50219070471), completed successfully. Its dedicated 30-second fuzz step and job both report success. No crash or minimized regression was reported by the workflow.

The added nested functional-pseudo seed is covered by a second run, [50219224645](https://github.com/jilieryuyi/go-headless/actions/runs/50219224645), which was still in progress at the latest check. The successful first run does not substitute for verification of that newer source commit.

## Seed validity correction

A review of `normalizeCSSCompound` confirmed that nested `:has()` is intentionally rejected by `containsCSSHasPseudo`, consistent with the selector grammar. Therefore the earlier three-level nested-`:has()` seed did **not** reach recursive matching and was not a valid recursive-matcher test. Replaced it in commit `0a522c11ba4e68f7daafaaf01c8ee6a01078747e` with the valid nested functional selector `:is(:is(.target))`, which exercises nested functional-selector parsing/matching without violating the `:has()` restriction. The follow-up workflow for the prior seed must not be counted as meaningful recursive-matching coverage; the new source commit triggers fresh CI and fuzz verification.

## Explicit nested-functional matcher regression test

Added `TestCSSHasRelativeNestedIsFunctionalSelector` in root `css_test.go` (commit `435aa7a4f48872f95427698656c820aa08a0f0e2`). Unlike a fuzz seed alone, this test explicitly asserts that `:is(:is(.target))` is accepted and that `:has()` matching returns the expected positive and negative results on separate anchors. The new commit triggers fresh regular CI and bounded fuzz runs.

## Follow-up bounded fuzz result

The corrected nested-functional-selector source commit's bounded fuzz run, [50219426245](https://github.com/jilieryuyi/go-headless/actions/runs/50219426245), completed successfully. The 30-second fuzz step and job both report success. This verifies the valid `:is(:is(.target))` seed; it does not validate the earlier rejected nested-`:has()` input.
