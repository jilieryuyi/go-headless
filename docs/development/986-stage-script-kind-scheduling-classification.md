# Stage 986 — Script kind and scheduling classification baseline

## Goal

Make parser-discovered script metadata precise enough for the incremental navigation scheduler to make execution decisions without inferring intent from raw attributes later.

## Implementation

- Preserve the existing script kind classification for classic, module, and unsupported/data-block types.
- Preserve parser-blocking as the default for classic scripts.
- Classify classic async scripts as asynchronous and classic defer scripts as deferred.
- Correct module scheduling metadata: module scripts are deferred by default, while an explicit async attribute takes precedence.
- Keep resource request order aligned with script document order.

## Regression coverage

All tests remain in page_pipeline_test.go.

- Verify inline classic scripts default to parser-blocking.
- Verify external classic async and defer scripts retain their respective scheduling.
- Verify external module scripts are deferred by default.
- Verify data-block script types remain non-executable/unsupported records and do not create external fetches.
- Verify external script resource order matches document order.

## Remaining scheduler work

- Module execution remains unsupported by the current JavaScript executor; classification must not be confused with execution support.
- The existing execution path still serializes all classic scripts and does not implement true async/defer timing.
- The incremental scheduler must bind each yielded script node to its discovered ScriptRecord, fetch external sources through the shared ResourceFetcher and navigation ResourceBudget, and only then decide whether to pause, queue, or execute.
- Stylesheets encountered before a parser-blocking script must gate its execution; later stylesheets must not retroactively block earlier scripts.

## Acceptance criteria

- [x] Represent classic/module/unsupported script kinds.
- [x] Represent parser-blocking/async/defer scheduling for classic scripts.
- [x] Treat module scripts as deferred by default, with async precedence.
- [x] Add colocated classification and document-order regressions.
- [ ] Implement per-script stylesheet blocking checkpoints.
- [ ] Implement bounded external classic-script loading at parser pause boundaries.
- [ ] Integrate parser session and candidate navigation transactionally.
- [ ] Validate with focused/full tests, vet, race, CGO-disabled checks, and Linux/macOS/Windows CI.

## Validation status

Changes are committed directly to main. Exact-head Actions run is queued; see [the latest workflow runs](https://github.com/jilieryuyi/go-headless/actions). No test result is claimed.
