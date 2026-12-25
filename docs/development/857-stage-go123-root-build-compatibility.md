# Stage 857 — Restore root-package Go 1.23 build compatibility

**Status: compile blockers patched; exact-head verification pending**

## Context

Stage 856 repaired the malformed declaration in `page_test.go`, but its follow-up Actions run exposed additional root-package compile failures on Go 1.23.12. The `js` package and its subpackages pass independently.

The Ubuntu job for Actions run [50689083969](https://github.com/jilieryuyi/go-headless/actions/runs/50689083969), checking out `7f15323a54295f309ce748ad175cc4bccfe73325`, reports:
- `x509.Certificate.Clone` is unavailable in the declared Go 1.23 toolchain.
- `multipart.FileHeader.Header.Clone` is unavailable in this toolchain/type context.
- The imported JS package declares package name `goja`, but `javascript_test.go` refers to it as `js`.
- `multipart.Form.Value` is a plain `map[string][]string`; three new Page tests incorrectly call `.Get` on it.

## Goals and acceptance criteria

- [x] Archive this plan before code changes.
- [x] Keep the project compatible with its declared Go 1.23 baseline; do not silently raise the minimum Go version to hide the errors.
- [x] Replace unavailable clone methods with Go 1.23-compatible copies: clone HTTP headers explicitly and reparse TLS certificate DER with `x509.ParseCertificate` (fallback copies synthetic certificate slices).
- [x] Alias the in-repo JS engine import as `js` in the root bridge test.
- [x] Correct multipart form-value assertions to use the actual map type; preserve `url.Values.Get` where the field is a `url.Values`.
- [x] Keep Page tests in root `page_test.go` and JS bridge tests in root `javascript_test.go`, beside their implementation modules.
- [x] Update the Stage 856 record, master plan, and roadmap; exact-head CI is pending.
- [ ] Verify `CGO_ENABLED=0 go test ./...` and `CGO_ENABLED=0 go vet ./...` on exact follow-up CI head. CI is non-blocking.

## Constraints

- Do not change Page request callback semantics or weaken snapshot isolation.
- Do not move tests to unrelated packages.
- Do not claim CI success until exact-head test and vet complete.
- Continue further independent work if a platform remains queued or fails.

## Progress

- Base HEAD: `7f15323a54295f309ce748ad175cc4bccfe73325`.
- Fix commits: `afc6def2fc7dcf5b039a046ff419270d74d6aded` (Go 1.23 header/certificate APIs), `afebed9b67028628879f5a3a1ded83db19edafc0` (JS package import alias), `2d9069a94e1d3bcb4806e6761c554797f83cf31c` (multipart map assertions), `c81fe9e9cd092d435a9413d259f47bc0db78e0c7` (DER-based certificate cloning), `72720382ca6f5e55efff8d2f8264ad5c445eb51d` (duplicate import cleanup), and `ad06756af8c6efbfacdea099d869ced0be75ec3a` (preserve `textproto.MIMEHeader` assignment type).
- Actions run [50689083969](https://github.com/jilieryuyi/go-headless/actions/runs/50689083969): Ubuntu test failed at compile time with the listed Go API, import alias, and multipart map errors; the JS engine package and subpackages passed. Windows and macOS were still running when inspected.
- Follow-up Actions run [50689260216](https://github.com/jilieryuyi/go-headless/actions/runs/50689260216) failed on all three platforms with one remaining compile error: assigning an `http.Header` to `textproto.MIMEHeader`. The type conversion was corrected in `ad06756af8c6efbfacdea099d869ced0be75ec3a`.
- Earlier intermediate run [50689233215](https://github.com/jilieryuyi/go-headless/actions/runs/50689233215) checked out `c81fe9e9cd092d435a9413d259f47bc0db78e0c7` and is superseded.
- Final Stage 857 code head: `ad06756af8c6efbfacdea099d869ced0be75ec3a`. Actions run [50689429797](https://github.com/jilieryuyi/go-headless/actions/runs/50689429797) compiled the root package successfully, then failed in the existing CSS `:dir(auto)` tests; the `js` packages passed. Full test/vet validation remains pending and the CSS failures are tracked in Stage 859. No local Go toolchain is available in this editing workflow. No local Go toolchain is available in this editing workflow.
