# Stage 227 — CSS :placeholder-shown pseudo-class

## Goal

Add static HTML matching for `:placeholder-shown` on supported input types and textarea elements.

## Plan and progress

- [x] Audit the selector normalization and form-state pseudo-class matching path.
- [x] Add colocated tests for empty/filled controls, placeholder presence, supported input types, and unsupported elements.
- [x] Implement static attribute/content-backed matching for input and textarea.
- [x] Add composition tests with `:required`, `:disabled`, and `:not()`.
- [ ] Run focused/full tests, vet, and exact-head cross-platform CI.

## Scope and limitations

- Supported input types: text (including omitted type), search, url, tel, email, and password.
- A missing or empty input value is treated as empty; a non-empty value suppresses the match.
- Textarea is considered empty when it has no non-empty text child.
- This is a static markup approximation; runtime value edits and browser autofill state are not modeled.
- All CSS regression tests remain in root `css_test.go`.

## Verification

- Implementation and test commits: pending.
- CI: pending; delays/failures do not block independent work.

## Implementation and CI update

- Implementation commit: [`1b1e3eba73ee3ed7a01da29eb1de17de879023eb`](https://github.com/jilieryuyi/go-headless/commit/1b1e3eba73ee3ed7a01da29eb1de17de879023eb).
- Regression tests: [`294addc94480956fdb672db2df2b93d81d4346ea`](https://github.com/jilieryuyi/go-headless/commit/294addc94480956fdb672db2df2b93d81d4346ea).
- Roadmap update: `bae0c6e987668b6fd8522f9665afcb12a1f8a964`; master-plan update: `396db5e8a64c8c7d40be305114dcdf18e6d81b99`.
- Go CI for implementation head [run `50287532139`](https://github.com/jilieryuyi/go-headless/actions/runs/50287532139): Ubuntu tests passed; Ubuntu vet was in progress; Windows was in progress; macOS queued.
- CSS fuzz [run `50287531972`](https://github.com/jilieryuyi/go-headless/actions/runs/50287531972) was in progress.
- Exact test-head Go run [`50287542422`](https://github.com/jilieryuyi/go-headless/actions/runs/50287542422) was in progress on Ubuntu/Windows and queued on macOS; fuzz run `50287542426` was in progress.
- Latest documentation-head Go run [`50287564506`](https://github.com/jilieryuyi/go-headless/actions/runs/50287564506) was in progress on Ubuntu/Windows and queued on macOS.
- No CI failure is reported here; queued/in-progress jobs are not counted as passing. Stage remains validation-pending.
