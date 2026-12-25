# Stage 849 — Runtime negative-test Error identity

**Status: runtime Error identity implementation and documentation committed; verification pending**

## Goal

Make Test262 runtime-negative assertions validate the actual JavaScript Error constructor/instance relationship instead of matching formatted exception text. Keep parse-negative classification separate because parser diagnostics are not JavaScript Error objects.

## Scope and acceptance criteria

- [x] Inspect Runtime `Exception.Value()`, Error constructors, and current executor behavior.
- [x] Archive this plan before implementation.
- [x] Add a runtime-only matcher that requires a JavaScript `*Exception` carrying an object instance of the requested built-in Error constructor.
- [x] Accept subclasses through ordinary prototype-chain `instanceof` semantics.
- [x] Reject primitives, arbitrary objects with spoofed `name` fields, wrong Error types, Go errors, and missing exceptions.
- [x] Keep parse-negative matching separate and unchanged pending structured parser diagnostics.
- [x] Add colocated executor tests in `js/test262_executor_test.go`.
- [x] Document the distinction between parse diagnostic matching and runtime Error identity.
- [ ] Update master plan and roadmap with progress and explicit verification status.
- [ ] Run focused/full/race/vet checks where execution is available; inspect exact-head CI independently.

## Design constraints

- Use the thrown `Exception.Value()` and its owning Runtime's built-in constructor object.
- Do not stringify or execute user JavaScript while classifying a runtime exception.
- Runtime negative type matching follows constructor instance semantics, so a subclass of the requested type is accepted.
- Parser errors remain compiler diagnostics and are not fabricated into runtime Error instances.
- This stage does not add new Error built-ins, full Error subclass semantics, realms, or complete Test262 negative coverage.

## Verification record

GitHub source edits do not execute Go commands. Only actual Go command output or completed exact-head Actions runs can close verification.


## Verification update

- Implementation source and colocated tests are committed on `main`; latest observed branch HEAD before this verification note: `1bbb054900ebdfd0bae21d0cda191ae665c6f71b`.
- Exact-head Go Actions run: [50583832187](https://github.com/jilieryuyi/go-headless/actions/runs/50583832187), status `queued`, conclusion `null`.
- Local `go test`, `go test -race`, and `go vet` have not been executed in this environment.
- Verification remains open. A queued workflow is not a pass; subsequent independent development is not blocked.
