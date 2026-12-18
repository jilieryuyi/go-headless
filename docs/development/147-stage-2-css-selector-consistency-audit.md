# Stage 147 — CSS selector consistency and malformed-input audit

## Goal

Audit consistency between the public selector parsing/matching path and the `:has()` relative-selector path, with emphasis on malformed attribute boundaries and nested functional selectors.

## Planned work

- [ ] Compare acceptance/rejection behavior for the same compound selector through `parseSelectorList` and `parseCSSRelativeSelectorList`.
- [ ] Add regression cases for malformed brackets, quotes, escapes, duplicate operators, and trailing tokens in nested `:is()`, `:where()`, and `:not()`.
- [ ] Verify forgiving-list behavior for `:is()` and `:where()` versus strict behavior for `:not()`.
- [ ] Verify serialization/parse round trips preserve escaped attribute names and values.
- [ ] Add any discovered cases to the existing CSS Fuzz seed corpus in root `css_test.go`.
- [ ] Change production code only when a concrete mismatch is reproduced by a colocated regression test.
- [ ] Run focused tests, `CGO_ENABLED=0 go test ./...`, `CGO_ENABLED=0 go vet ./...`, cross-platform CI, and bounded Fuzz.

## Implementation constraints

- Keep CSS selector tests and fuzz seeds in root `css_test.go`.
- Preserve the current documented compatibility scope; do not claim full browser CSS conformance.
- Keep this stage independent from unrelated CSS declaration/computed-style work.

## Progress

<badge color="warning">IMPLEMENTED — VERIFICATION PENDING</badge> Added ordinary/relative parser consistency tests and nested malformed functional-selector regressions in root `css_test.go`; expanded the existing Fuzz seed corpus. Implementation commit: `8efad539eaa07cf0b442b839cd9bbf2248e4e138`. Exact-head cross-platform test/vet is running in [run 50245657655](https://github.com/jilieryuyi/go-headless/actions/runs/50245657655).


## CI feedback and correction

The first Stage 147 CI run [50245657655](https://github.com/jilieryuyi/go-headless/actions/runs/50245657655) identified incorrect expectations in two test cases, not a production parser defect. The tests had treated invalid alternatives inside `:where()` as fatal, but `:where()` uses forgiving selector-list parsing. Corrected the expectation to accept a valid remaining branch and changed the malformed nested case to have no valid alternatives. Correction commit: `e6e550cdcebd295dbd1d78e653ec65052cc1ef6d`.

The Stage 147 code remains test-only so far; no production behavior was changed. Exact-head CI must pass before expanding the audit.
