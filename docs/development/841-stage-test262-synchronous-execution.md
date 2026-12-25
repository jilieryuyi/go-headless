# Stage 841 — Execute a bounded synchronous Test262 subset

**Status: implementation and colocated regression tests committed; local execution and exact-head CI verification pending**

## Goal

Move Test262 integration from metadata-only scheduling to a reproducible, deliberately bounded synchronous script executor. PASS is reserved for a successful execution or a correctly observed declared negative assertion.

## Work items

- [x] Archive this stage before implementation and identify unsupported host features explicitly.
- [x] Execute READY classic scripts with a fresh engine Runtime per case.
- [x] Apply `onlyStrict` and `noStrict` compilation modes.
- [x] Resolve declared harness includes from an explicit caller-provided source map; missing includes are UNSUPPORTED.
- [x] Validate expected parse-phase and runtime-phase error names; mismatches are FAIL.
- [x] Preserve pre-scheduled SKIP/UNSUPPORTED states without executing their source.
- [x] Keep engine implementation and tests together in `js/`.
- [ ] Run focused executor tests, `go test ./js/...`, `CGO_ENABLED=0 go test ./...`, race tests, and vet.
- [ ] Inspect exact-head Actions; CI failures or queued jobs do not block Stage 842.

## Explicit boundaries

- Async, module, and resolution-negative tests remain UNSUPPORTED.
- No implicit download or filesystem access for Test262 harness includes.
- No claim of full Test262 compatibility; unsupported/unexecuted cases are never counted as PASS.
- Test source and include source are executed in a fresh Runtime for each case.

## Changed files

- `js/test262_executor.go`
- `js/test262_executor_test.go`
- `js/test262/README.md`
- `docs/development/000-development-plan.md`
- `docs/roadmap.md`

## Verification

Local Go execution is not available through the repository editing connection. The focused/full/race/vet checks remain pending until GitHub Actions reports results for the exact implementation head. This does not block the next development increment.
