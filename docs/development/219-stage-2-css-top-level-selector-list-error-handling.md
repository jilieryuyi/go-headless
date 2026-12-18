# Stage 219 — Unforgiving top-level CSS selector lists

## Goal

Make stylesheet rule selectors and top-level selector queries reject the entire selector list when any branch is invalid, while preserving forgiving selector-list behavior inside :is() and :where().

## Plan and progress

- [x] Audit selector-list parsing and its use in stylesheet rules, ComputedStyle matching, and functional pseudo-classes.
- [x] Add root `css_test.go` coverage for invalid middle/trailing branches, unsupported pseudo-classes, and forgiving :is()/:where().
- [x] Apply the existing unforgiving selector-list parser to stylesheet rule headers.
- [x] Apply the same strict parsing to top-level `findCSSMatch` selectors.
- [ ] Verify focused/full tests, vet, and cross-platform CI.

## API and parsing contract

- A top-level selector list is valid only when every comma-separated branch is non-empty and parses as exactly one selector.
- An invalid branch invalidates the whole stylesheet rule selector list; no valid sibling branch from that rule is retained.
- An invalid top-level selector query matches nothing.
- :is() and :where() retain their forgiving-list behavior.
- :not() and :has() retain their existing unforgiving semantics.
- Tests remain in root `css_test.go`.
- CI failures or queue delays do not block subsequent development, but validation remains explicitly pending.


## Implementation update

- Reused `parseCSSUnforgivingSelectorList` for stylesheet rule headers and top-level selector matching.
- A malformed, empty, or unsupported top-level branch now invalidates the entire selector list.
- `:is()` and `:where()` continue using forgiving selector-list parsing; `:not()` and `:has()` retain their existing unforgiving behavior.
- Added three tests in root `css_test.go` covering invalid middle/empty branches, unsupported pseudo-classes, invalid combinators, valid lists, and forgiving functional pseudo-classes.
- Test commit: `4687b027abb8decbab27640cf11ecbf74e13b240`.
- Implementation commit: `ad4ca19c07bdde9999cfff0a0378b77f39d211be`.
- The test-only commit CI run [50284304259](https://github.com/jilieryuyi/go-headless/actions/runs/50284304259) failed as expected because the implementation had not yet been applied; the failures directly exercised the new strict-list expectations.
- Exact implementation-head Go CI run [50284326485](https://github.com/jilieryuyi/go-headless/actions/runs/50284326485): Ubuntu/Windows running; macOS queued. Validation is not yet complete.
