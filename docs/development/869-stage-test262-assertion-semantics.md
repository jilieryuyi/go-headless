# Stage 869 — Align core Test262 assertion semantics

**Status: implementation and colocated regressions committed; focused/full/race/vet and exact-head CI verification pending.**

## Context

The project-maintained `assert.js` baseline is intentionally bounded, but several existing behaviors differ from the pinned upstream Test262 harness in observable ways: callable `assert` accepts truthy non-booleans, `assert.throws` accepts subclasses through `instanceof`, and `assert.compareArray` accepts primitive inputs. These differences can make a harness assertion pass or fail differently from upstream.

## Scope and acceptance criteria

- [x] Require `mustBeTrue === true` for callable `assert`.
- [x] Require `assert.throws` to match a non-null thrown object's exact `constructor`.
- [x] Keep `assert.throwsInstanceOf` as the explicit prototype-chain assertion extension.
- [x] Reject primitive arguments in `assert.compareArray`; compare array-like length and SameValue elements.
- [x] Expose bounded global `compareArray`, `compareArray.format`, `isNegativeZero`, and `isPrimitive` helpers.
- [x] Add success, mismatch, subclass, and utility regressions in `js/test262_assert_test.go`.
- [ ] Run `go test ./js/...`, `CGO_ENABLED=0 go test ./...`, `go test -race ./js/...`, and `go vet ./...`; record exact-head Actions independently.

## Files

- `js/test262_assert.go`
- `js/test262_assert_test.go`
- `js/test262/README.md`
- `docs/development/000-development-plan.md`
- `docs/roadmap.md`

## Verification progress

- Implementation commit: `aa4a3f3ee68dfd9c97c555328e1d3ec4be426c4b`.
- Colocated regression commit: `659217db3fb6a24629a9f91b2dad3c9d5e46b05e`.
- Follow-up source delimiter correction: `c467bdb9f58cbf8f9000a222a39966bf9ec10de4`.
- Exact-head Actions run [50694156895](https://github.com/jilieryuyi/go-headless/actions/runs/50694156895) targets `c467bdb9f58cbf8f9000a222a39966bf9ec10de4`; all Ubuntu, macOS, and Windows jobs are currently **queued**.
- No local Go execution is available in this GitHub-only editing session. Focused/full/race/vet success is not claimed.

## Design constraints

- Do not import or vendor the full upstream harness in this increment.
- Preserve caller-provided `assert.js` precedence and raw-test isolation.
- Keep the project-specific `throwsValue` and `throwsInstanceOf` helpers distinct from upstream-style `throws`.
- Do not claim full Test262 compatibility.
- CI failure or queueing is recorded evidence, never a gate for the next planned increment.
