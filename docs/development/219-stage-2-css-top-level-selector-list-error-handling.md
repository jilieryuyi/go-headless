# Stage 219 — Unforgiving top-level CSS selector lists

## Goal

Make stylesheet rule selectors and top-level selector queries reject the entire selector list when any branch is invalid, while preserving forgiving selector-list behavior inside :is() and :where().

## Plan and progress

- [x] Audit selector-list parsing and its use in stylesheet rules, ComputedStyle matching, and functional pseudo-classes.
- [ ] Add root `css_test.go` coverage for invalid middle/trailing branches, unsupported pseudo-classes, and forgiving :is()/:where().
- [ ] Apply the existing unforgiving selector-list parser to stylesheet rule headers.
- [ ] Apply the same strict parsing to top-level `findCSSMatch` selectors.
- [ ] Verify focused/full tests, vet, and cross-platform CI.

## API and parsing contract

- A top-level selector list is valid only when every comma-separated branch is non-empty and parses as exactly one selector.
- An invalid branch invalidates the whole stylesheet rule selector list; no valid sibling branch from that rule is retained.
- An invalid top-level selector query matches nothing.
- :is() and :where() retain their forgiving-list behavior.
- :not() and :has() retain their existing unforgiving semantics.
- Tests remain in root `css_test.go`.
- CI failures or queue delays do not block subsequent development, but validation remains explicitly pending.
