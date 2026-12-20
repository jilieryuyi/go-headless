# Stage 850 — Structured parser diagnostic classification for Test262

**Status: plan archived; investigation in progress**

## Goal

Reduce reliance on formatted compiler error strings when classifying Test262 parse-negative tests. Determine whether the parser/compiler already exposes stable diagnostic categories; if not, introduce a bounded internal diagnostic representation without changing public error text.

## Scope and acceptance criteria

- [x] Archive the plan before implementation.
- [ ] Inspect parser/compiler error construction and all existing tests that depend on error text.
- [ ] Define an internal diagnostic kind for syntax/early errors only where the parser can classify them reliably.
- [ ] Preserve current public error formatting and wrapping behavior.
- [ ] Route Test262 parse-negative matching through structured diagnostic kinds when available.
- [ ] Keep a conservative fallback for unclassified parser errors; never infer a specific error kind from arbitrary source text.
- [ ] Add parser and Test262 executor tests in their owning `js/` module files.
- [ ] Document unsupported diagnostic categories and avoid claiming full parse-negative conformance.
- [ ] Run focused/full/race/vet checks where available; inspect exact-head CI separately. CI does not block subsequent work.

## Out of scope

- Rewriting the parser error model wholesale.
- Full ECMAScript early-error coverage.
- Runtime Error identity changes (covered by Stage 849).
- Converting arbitrary Go errors or runtime exceptions into parse diagnostics.

## Verification

Record actual local command output and exact-head Actions state. A queued workflow is not a pass.
