# Stage 568 — Explicit classic-script scheduling plan

## Audit findings

- Resource discovery already classifies classic scripts as parser-blocking, async, or defer and preserves document order.
- The current execution loop still fetches and executes every script synchronously in DOM order. The default Goja executor does not implement asynchronous fetch completion or defer scheduling.
- Stylesheets are loaded and parsed before script preparation/execution, providing a conservative CSS-before-script boundary.

## Implementation

- [x] Introduce an explicit execution-plan structure separating parser-blocking, async, and defer classic scripts.
- [x] Stable-sort by document order and preserve order within each scheduling class.
- [x] Add focused unit coverage proving grouping, ordering, and input-slice immutability.
- [ ] Wire parser-blocking execution into navigation's parse/resource lifecycle.
- [ ] Add async fetch-completion scheduling without concurrent Goja runtime access.
- [ ] Execute defer scripts after parsing in document order and add integration coverage.

## Verification

- Production commit: fed0ddea4ebbf807ea0a38ed30cda20419c983d3.
- Test commit: bc73e0b7d02d8782d9959d85c4d24af1be344853.
- CI pending; no local Go test execution is claimed.

## Follow-up correction

- [x] Fix the import formatting introduced with the scheduler helper in commit `afb85643d554e182241010e6d1ba946c9051c7c3`.
- [ ] Await CI for the corrected head; the earlier scheduler test run is not a passing validation result.
- [ ] The execution-plan helper is currently a tested planning primitive and is not yet wired into navigation. Actual async completion-order semantics and defer lifecycle remain unimplemented.
