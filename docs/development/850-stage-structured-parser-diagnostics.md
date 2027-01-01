# Stage 850 — Structured parser diagnostic classification for Test262

**Status: bounded structured SyntaxError matching implemented and documented; verification pending**

## Goal

Reduce reliance on formatted compiler error strings when classifying Test262 parse-negative tests. Determine whether the parser/compiler already exposes stable diagnostic categories; if not, introduce a bounded internal diagnostic representation without changing public error text.

## Scope and acceptance criteria

- [x] Archive the plan before implementation.
- [x] Inspect parser/compiler error construction and existing public error formatting constraints.
- [x] Reuse the existing concrete `*CompilerSyntaxError` diagnostic type for syntax diagnostics; no new parser-wide enum was needed.
- [x] Preserve current public error formatting and wrapping behavior.
- [x] Route Test262 parse-negative matching through structured diagnostic types; only `SyntaxError` is currently recognized.
- [x] Keep unclassified diagnostics unmatched; never infer a specific error kind from arbitrary source text.
- [x] Add Test262 executor tests in `js/test262_executor_test.go`.
- [x] Document unsupported diagnostic categories and avoid claiming full parse-negative conformance.
- [ ] Run focused/full/race/vet checks where available; inspect exact-head CI separately. CI does not block subsequent work.

## Out of scope

- Rewriting the parser error model wholesale.
- Full ECMAScript early-error coverage.
- Runtime Error identity changes (covered by Stage 849).
- Converting arbitrary Go errors or runtime exceptions into parse diagnostics.

## Verification

Record actual local command output and exact-head Actions state. A queued workflow is not a pass.


## Verification update

- Implementation code and colocated tests are committed on `main`; implementation head before this verification note: `cb79bf9d3a51e94bb7b98740a2b599b66f6b1428`.
- Exact-head Go Actions run: [50583970143](https://github.com/jilieryuyi/go-headless/actions/runs/50583970143), status `queued`, conclusion `null`.
- Local `go test`, `go test -race`, and `go vet` have not been executed in this environment.
- Verification remains open. Queued CI does not block further independent work.
