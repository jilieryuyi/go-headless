# Stage 857 — Restore root-package Go 1.23 build compatibility

**Status: plan archived; implementation in progress**

## Context

Stage 856 repaired the malformed declaration in `page_test.go`, but its follow-up Actions run exposed additional root-package compile failures on Go 1.23.12. The `js` package and its subpackages pass independently.

The Ubuntu job for Actions run [50689083969](https://github.com/jilieryuyi/go-headless/actions/runs/50689083969), checking out `7f15323a54295f309ce748ad175cc4bccfe73325`, reports:
- `x509.Certificate.Clone` is unavailable in the declared Go 1.23 toolchain.
- `multipart.FileHeader.Header.Clone` is unavailable in this toolchain/type context.
- The imported JS package declares package name `goja`, but `javascript_test.go` refers to it as `js`.
- `multipart.Form.Value` is a plain `map[string][]string`; three new Page tests incorrectly call `.Get` on it.

## Goals and acceptance criteria

- [x] Archive this plan before code changes.
- [ ] Keep the project compatible with its declared Go 1.23 baseline; do not silently raise the minimum Go version to hide the errors.
- [ ] Replace unavailable clone methods with explicit, safe copies of mutable certificate/header fields.
- [ ] Alias the in-repo JS engine import as `js` in the root bridge test.
- [ ] Correct multipart form-value assertions to use the actual map type; preserve `url.Values.Get` where the field is a `url.Values`.
- [ ] Keep Page tests in root `page_test.go` and JS bridge tests in root `javascript_test.go`, beside their implementation modules.
- [ ] Update the Stage 856 record, master plan, and roadmap with exact CI evidence.
- [ ] Verify `CGO_ENABLED=0 go test ./...` and `CGO_ENABLED=0 go vet ./...` on exact follow-up CI head. CI is non-blocking.

## Constraints

- Do not change Page request callback semantics or weaken snapshot isolation.
- Do not move tests to unrelated packages.
- Do not claim CI success until exact-head test and vet complete.
- Continue further independent work if a platform remains queued or fails.

## Progress

- Base HEAD: `7f15323a54295f309ce748ad175cc4bccfe73325`.
- Actions run [50689083969](https://github.com/jilieryuyi/go-headless/actions/runs/50689083969): Ubuntu test failed at compile time with the errors listed above; the JS engine package and subpackages passed. Windows and macOS were still running when inspected.
