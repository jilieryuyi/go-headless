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
