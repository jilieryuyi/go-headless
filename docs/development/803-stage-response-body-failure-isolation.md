# Stage 803 — Response body read and size-limit failure isolation

**Status: regression tests committed; exact-head verification pending**

## Context

Stages 798–802 pin failures before response buffering and commit, including redirect cancellation, redirect-policy rejection, malformed/unsupported redirect targets, and transport connection failures. The next untested boundary in `Page.Navigate` is response-body consumption after `http.Client.Do` has returned a response but before `OnRequest`, parsing, script execution, and page commit.

## Goals and acceptance criteria

- [ ] Cover a response body whose `Read` returns partial bytes together with a non-EOF error after a response is received.
- [ ] Cover a response body exceeding the 16 MiB navigation limit.
- [ ] For both failures, preserve the previously committed Document identity, URL, title, status, headers, and persistent JavaScript Runtime.
- [ ] Verify failed candidates emit no OnRequest, OnChange, or OnLoad callbacks.
- [ ] Keep Page regression tests in root `page_test.go`, beside `page.go`.
- [ ] Change production code only if a regression test demonstrates an invariant violation.
- [ ] Record test and exact-head Actions status; CI queue/failure does not block the next stage.

## Implementation sequence

1. [x] Inspect current `Page.Navigate` response buffering and commit boundary.
2. [x] Archive this incremental plan before implementation.
3. [ ] Add deterministic failing-body and oversized-body regression tests.
4. [ ] Run focused tests if an execution environment is available; otherwise record that they were not run.
5. [ ] Fix production behavior only if a test demonstrates an invariant violation.
6. [ ] Update this archive, `docs/roadmap.md`, and exact-head CI status.

## Test design

- Use a small custom `http.RoundTripper`/response body that returns a deterministic sentinel read error, avoiding network timing.
- Use a local HTTP test server to return a body larger than the documented 16 MiB cap.
- Seed a stable page first, including response metadata and a persistent Runtime value.
- Count request/change/load callbacks and assert all remain zero for both failed candidates.
- Assert the original Document pointer and all committed metadata remain unchanged, and verify Eval still sees the baseline Runtime.

## Initial inspection

- `Page.Navigate` calls `io.ReadAll(io.LimitReader(resp.Body, maxDocumentBytes+1))` before `notifyRequest`, parsing, script execution, or commit.
- Read errors and over-limit bodies return before any page state mutation. No production defect is evident; tests should pin these invariants.
- Local Go test execution is not available through the current GitHub connector workflow; do not claim tests passed without execution.

## Progress log

- 2026-12-20: inspected `page.go`; plan archived before regression implementation.
- 2026-12-20: added `TestPageResponseBodyFailuresPreserveCommittedState` with deterministic partial-read-error and >16 MiB body subtests; kept all Page tests in root `page_test.go`.
- 2026-12-20: code-path inspection confirms both failures occur before `notifyRequest`, parsing, scripts, and commit. No production fix indicated.

## Completion and verification

- Regression test commits: [abf477e](https://github.com/jilieryuyi/go-headless/commit/abf477e467a01f72bbbf28d3d4325fd333cccc3c).
- Fixture metadata follow-up: [1232c57](https://github.com/jilieryuyi/go-headless/commit/1232c57b5dbd3f19db8d29ce6d8916286581ecec).
- Tests have not been executed locally; no passing result is claimed.
- Regression test Actions run [50572069961](https://github.com/jilieryuyi/go-headless/actions/runs/50572069961) is queued (run 7044); fixture follow-up run [50572083628](https://github.com/jilieryuyi/go-headless/actions/runs/50572083628) is queued (run 7045).
- Partial-read regression commit: [afc5aae](https://github.com/jilieryuyi/go-headless/commit/afc5aae2366a0f0c843625773fd7461e0be7cd82); exact-head Actions lookup pending.
- No workflow run was returned for roadmap commit [edde586](https://github.com/jilieryuyi/go-headless/commit/edde586873df4c28f9af172009042f1a43aaf3a4); this is not a passing result.
- CI queue/failure does not block Stage 804.

## Follow-up investigation — over-limit timeout after fixture reduction (2026-12-22)

- The test fixture now uses a 256-byte navigation limit and a 257-byte strings.Reader candidate body (commit eff27f7).
- Reinspection of the current HTTPResourceLoader.Fetch shows a 32 KiB read buffer and an immediate len(body)+n > maxBytes return before body append or budget reservation. The 257-byte body should fail on the first read.
- The fetch error returns from Page.Navigate before observer callbacks, parsing, script execution, or commit. navigationCandidate.close only cancels the candidate here; no candidate Runtime owner has been created.
- Conclusion: current source inspection does not explain a 10-second hang. No production code was changed without a demonstrated invariant violation. Exact root cause remains open.
- Required evidence: run only body_exceeds_navigation_limit with -timeout 30s, retain the entire output, and inspect the goroutine executing that subtest. The timeout alarm goroutine alone is insufficient.
## Third follow-up — phase-level timeout diagnostics (2026-12-22)

- Added verbose `t.Log` checkpoints around the stable navigation, Runtime seed, candidate navigation, and post-failure Runtime verification phases in the existing `page_test.go` regression. This is intended to identify where the named subtest stalls if the outer reporting layer truncates the timeout dump.
- Added a `ResponseBody` mode to `scripts/test-windows-d-drive.ps1` to run only the over-limit subtest with serialized package build, one repetition, and a 30-second timeout. The script preserves the full output at `D:\go-headless-responsebody.log` and pins temp/cache paths.
- Commits: `dc25551` (test checkpoints), `b2e1fc5` (focused runner mode).
- Execution on the user's Windows host remains pending; no test result is claimed. No production behavior changed.