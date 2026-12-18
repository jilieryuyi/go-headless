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

<badge>PLANNED</badge> No implementation changes yet. Stage 146 exact-head CI is passing; its bounded Fuzz run is still being observed before closure.
